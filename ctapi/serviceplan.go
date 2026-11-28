package ctapi

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ServiceGroup is a category of service roles (Dienstgruppe, e.g. "Technik").
// In multisite instances a group may belong to one campus (CampusID > 0).
type ServiceGroup struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	NameTranslated string `json:"nameTranslated"`
	CampusID       *int   `json:"campusId"`
	SortKey        int    `json:"sortKey"`
}

// DisplayName returns the translated name, falling back to the stored name.
func (g ServiceGroup) DisplayName() string {
	if strings.TrimSpace(g.NameTranslated) != "" {
		return g.NameTranslated
	}
	return g.Name
}

// Service is a reusable service role (Dienst, e.g. "Ton") of a service group.
type Service struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	NameTranslated string `json:"nameTranslated"`
	ServiceGroupID int    `json:"serviceGroupId"`
	SortKey        int    `json:"sortKey"`
	HidePersonName bool   `json:"hidePersonName"`
}

// DisplayName returns the translated name, falling back to the stored name.
func (s Service) DisplayName() string {
	if strings.TrimSpace(s.NameTranslated) != "" {
		return s.NameTranslated
	}
	return s.Name
}

// Calendar is a ChurchTools calendar; CampusID links it to a campus.
type Calendar struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	CampusID *int   `json:"campusId"`
	SortKey  int    `json:"sortKey"`
}

// DomainObject is the compact link representation ChurchTools embeds in
// other resources (calendar of an event, person of an assignment).
type DomainObject struct {
	Title            string         `json:"title"`
	DomainIdentifier string         `json:"domainIdentifier"`
	DomainType       string         `json:"domainType"`
	FrontendURL      string         `json:"frontendUrl"`
	DomainAttributes map[string]any `json:"domainAttributes"`
}

// ID returns the numeric domain identifier, or 0 when it is not numeric.
func (d *DomainObject) ID() int {
	if d == nil {
		return 0
	}
	id, err := strconv.Atoi(strings.TrimSpace(d.DomainIdentifier))
	if err != nil {
		return 0
	}
	return id
}

// Event is one occurrence in service planning.
type Event struct {
	ID            int            `json:"id"`
	Name          string         `json:"name"`
	StartDate     time.Time      `json:"startDate"`
	EndDate       time.Time      `json:"endDate"`
	IsCanceled    bool           `json:"isCanceled"`
	Calendar      *DomainObject  `json:"calendar"`
	EventServices []EventService `json:"eventServices"`
}

// EventService is one assignment record (slot) of a service in an event.
type EventService struct {
	ID         int           `json:"id"`
	ServiceID  int           `json:"serviceId"`
	Name       *string       `json:"name"`
	Person     *DomainObject `json:"person"`
	IsValid    bool          `json:"isValid"`
	IsAccepted bool          `json:"isAccepted"`
	Index      *int          `json:"index"`
}

// SlotState classifies an assignment for overviews.
type SlotState string

const (
	// SlotOpen: nobody is entered for the slot.
	SlotOpen SlotState = "open"
	// SlotRequested: a person was asked but has not confirmed yet.
	SlotRequested SlotState = "requested"
	// SlotConfirmed: the person confirmed (or was entered as confirmed).
	SlotConfirmed SlotState = "confirmed"
)

// State returns the slot state. Invalid records (superseded or declined)
// report ok=false and must be ignored.
func (s EventService) State() (state SlotState, ok bool) {
	if !s.IsValid {
		return "", false
	}
	if s.Person == nil && strings.TrimSpace(s.DisplayName()) == "" {
		return SlotOpen, true
	}
	if !s.IsAccepted {
		return SlotRequested, true
	}
	return SlotConfirmed, true
}

// DisplayName is the assigned person's name, or the free-text name of the
// slot when no person is linked.
func (s EventService) DisplayName() string {
	if s.Person != nil && strings.TrimSpace(s.Person.Title) != "" {
		return s.Person.Title
	}
	if s.Name != nil {
		return strings.TrimSpace(*s.Name)
	}
	return ""
}

// ListServiceGroups returns all service groups visible to the user.
func (c *Client) ListServiceGroups() ([]ServiceGroup, error) {
	items, err := c.fetchAPIList("/servicegroups", nil)
	if err != nil {
		return nil, fmt.Errorf("dienstgruppen laden: %w", err)
	}
	return decodeItems(items, "dienstgruppe", func(g ServiceGroup) bool { return g.ID > 0 })
}

// ListServices returns all services visible to the user.
func (c *Client) ListServices() ([]Service, error) {
	items, err := c.fetchAPIList("/services", nil)
	if err != nil {
		return nil, fmt.Errorf("dienste laden: %w", err)
	}
	return decodeItems(items, "dienst", func(s Service) bool { return s.ID > 0 })
}

// ListCalendars returns the calendars the user may access.
func (c *Client) ListCalendars() ([]Calendar, error) {
	items, err := c.fetchAPIList("/calendars", nil)
	if err != nil {
		return nil, fmt.Errorf("kalender laden: %w", err)
	}
	return decodeItems(items, "kalender", func(cal Calendar) bool { return cal.ID > 0 })
}

// maxEventRangeDays limits one /events request (range mode is unpaginated).
const maxEventRangeDays = 400

// ListEventsWithServices returns the events between from and to (dates,
// both inclusive) including their service assignments. Cancelled events are
// left out unless includeCanceled is set.
func (c *Client) ListEventsWithServices(from, to time.Time, includeCanceled bool) ([]Event, error) {
	from = truncateDay(from)
	to = truncateDay(to)
	if to.Before(from) {
		return nil, fmt.Errorf("zeitraum ungültig: %s liegt vor %s", to.Format(time.DateOnly), from.Format(time.DateOnly))
	}
	if to.Sub(from) > maxEventRangeDays*24*time.Hour {
		return nil, fmt.Errorf("zeitraum zu groß: höchstens %d Tage", maxEventRangeDays)
	}
	query := url.Values{
		"from":    {from.Format(time.DateOnly)},
		"to":      {to.Format(time.DateOnly)},
		"include": {"eventServices"},
	}
	if includeCanceled {
		query.Set("canceled", "true")
	}
	items, err := c.fetchAPIList("/events", query)
	if err != nil {
		return nil, fmt.Errorf("events laden: %w", err)
	}
	events, err := decodeItems(items, "event", func(e Event) bool { return e.ID > 0 })
	if err != nil {
		return nil, err
	}
	if includeCanceled {
		return events, nil
	}
	active := events[:0]
	for _, event := range events {
		if !event.IsCanceled {
			active = append(active, event)
		}
	}
	return active, nil
}

func truncateDay(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// decodeItems unmarshals list items and keeps those accepted by valid.
func decodeItems[T any](items []json.RawMessage, what string, valid func(T) bool) ([]T, error) {
	result := make([]T, 0, len(items))
	for _, item := range items {
		var value T
		if err := json.Unmarshal(item, &value); err != nil {
			return nil, fmt.Errorf("%s parsen: %w", what, err)
		}
		if valid(value) {
			result = append(result, value)
		}
	}
	return result, nil
}
