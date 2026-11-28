package ctapi_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/janmz/churchtools-utilities/ctapi"
)

const eventsFixture = `{"data":[
 {"id":7,"name":"Gottesdienst","startDate":"2026-12-06T09:30:00Z","endDate":"2026-12-06T11:00:00Z","isCanceled":false,
  "calendar":{"title":"Gottesdienste Standort A","domainIdentifier":"12","domainType":"calendar","domainAttributes":{"campusName":"Standort A"}},
  "eventServices":[
   {"id":1,"serviceId":3,"name":null,"person":null,"isValid":true,"isAccepted":false},
   {"id":2,"serviceId":3,"name":null,"person":{"title":"Anna Beispiel","domainIdentifier":"55","domainType":"person"},"isValid":true,"isAccepted":false},
   {"id":3,"serviceId":4,"name":"Gastmusiker","person":null,"isValid":true,"isAccepted":true},
   {"id":4,"serviceId":4,"name":null,"person":{"title":"Alt","domainIdentifier":"9"},"isValid":false,"isAccepted":true}
  ]},
 {"id":8,"name":"Abgesagt","startDate":"2026-12-07T09:30:00Z","endDate":"2026-12-07T11:00:00Z","isCanceled":true,"eventServices":[]}
]}`

func TestListEventsWithServices(t *testing.T) {
	mux := http.NewServeMux()
	var query string
	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(eventsFixture))
	})
	client := newLoggedInClient(t, mux)

	from := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	events, err := client.ListEventsWithServices(from, to, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "from=2026-12-01") || !strings.Contains(query, "to=2026-12-31") || !strings.Contains(query, "include=eventServices") {
		t.Fatalf("query = %q", query)
	}
	if len(events) != 1 || events[0].ID != 7 {
		t.Fatalf("events = %+v (cancelled event must be dropped)", events)
	}
	if events[0].Calendar.ID() != 12 {
		t.Fatalf("calendar id = %d", events[0].Calendar.ID())
	}

	want := []struct {
		state ctapi.SlotState
		ok    bool
		name  string
	}{
		{ctapi.SlotOpen, true, ""},
		{ctapi.SlotRequested, true, "Anna Beispiel"},
		{ctapi.SlotConfirmed, true, "Gastmusiker"},
		{"", false, "Alt"},
	}
	for i, slot := range events[0].EventServices {
		state, ok := slot.State()
		if state != want[i].state || ok != want[i].ok || slot.DisplayName() != want[i].name {
			t.Errorf("slot %d: state %q ok %v name %q, want %+v", i, state, ok, slot.DisplayName(), want[i])
		}
	}
}

func TestListEventsWithServicesRejectsBadRange(t *testing.T) {
	client := ctapi.NewClient("http://localhost:1", "t", "", "")
	day := time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC)
	if _, err := client.ListEventsWithServices(day, day.AddDate(0, 0, -1), false); err == nil {
		t.Fatal("expected error for reversed range")
	}
	if _, err := client.ListEventsWithServices(day, day.AddDate(2, 0, 0), false); err == nil {
		t.Fatal("expected error for too large range")
	}
}

func TestListServiceGroupsAndServices(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/servicegroups", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":1,"name":"Technik","nameTranslated":"","campusId":2,"sortKey":1},{"id":0,"name":"kaputt"},{"id":2,"name":"Musik","nameTranslated":"Music","campusId":null}]}`))
	})
	mux.HandleFunc("/api/services", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":3,"name":"Ton","serviceGroupId":1}]}`))
	})
	mux.HandleFunc("/api/calendars", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":12,"name":"Standort A","campusId":2}]}`))
	})
	client := newLoggedInClient(t, mux)

	groups, err := client.ListServiceGroups()
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || groups[0].DisplayName() != "Technik" || groups[1].DisplayName() != "Music" || *groups[0].CampusID != 2 || groups[1].CampusID != nil {
		t.Fatalf("groups = %+v", groups)
	}
	services, err := client.ListServices()
	if err != nil || len(services) != 1 || services[0].ServiceGroupID != 1 {
		t.Fatalf("services = %+v, %v", services, err)
	}
	calendars, err := client.ListCalendars()
	if err != nil || len(calendars) != 1 || *calendars[0].CampusID != 2 {
		t.Fatalf("calendars = %+v, %v", calendars, err)
	}
}
