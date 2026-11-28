/**
 * Campus (Predigtort) resolution for multisite instances and grouping of
 * campus-bound service groups into categories.
 */
import { bySortKeyThenName, displayName, domainId, type Calendar, type Campus, type CtEvent, type ServiceGroup } from './serviceplan';
import { foldKey } from './text';

/** Campus shown for events whose calendar has no campus. */
export const NO_CAMPUS_ID = 0;

/** Resolved campus of an event. */
export interface CampusRef {
    id: number;
    name: string;
    short: string;
}

/**
 * Builds a resolver from event to campus: the event's calendar carries the
 * campusId; the calendar's campusName attribute is the fallback when the
 * user may not list that calendar.
 */
export function campusResolver(calendars: Calendar[], campuses: Campus[], noCampusName = 'Ohne Standort'): (event: CtEvent) => CampusRef {
    const campusById = new Map(campuses.map((c) => [c.id, c]));
    const campusByCalendar = new Map(calendars.map((cal) => [cal.id, cal.campusId ?? NO_CAMPUS_ID]));
    const campusByName = new Map(campuses.map((c) => [foldKey(displayName(c)), c]));

    const toRef = (campus: Campus): CampusRef => ({
        id: campus.id,
        name: displayName(campus),
        short: campus.shorty?.trim() || displayName(campus),
    });
    const none: CampusRef = { id: NO_CAMPUS_ID, name: noCampusName, short: noCampusName };

    return (event) => {
        const calendarId = domainId(event.calendar);
        const campusId = campusByCalendar.get(calendarId);
        if (campusId !== undefined) {
            const campus = campusById.get(campusId);
            return campus ? toRef(campus) : none;
        }
        const attrName = event.calendar?.domainAttributes?.campusName;
        if (typeof attrName === 'string' && attrName.trim() !== '') {
            const campus = campusByName.get(foldKey(attrName));
            return campus ? toRef(campus) : { id: NO_CAMPUS_ID, name: attrName.trim(), short: attrName.trim() };
        }
        return none;
    };
}

/**
 * A category the user selects: all service groups with the same (folded)
 * name across campuses, e.g. "Technik" of Standort A and "Technik" of Standort B.
 */
export interface ServiceCategory {
    key: string;
    name: string;
    groupIds: number[];
    campusIds: number[];
}

/**
 * Merges service groups with equal names into categories, ordered like
 * ChurchTools (sortKey, then name, of the first group of each category).
 */
export function buildCategories(groups: ServiceGroup[]): ServiceCategory[] {
    const sorted = [...groups].sort(bySortKeyThenName);
    const byKey = new Map<string, ServiceCategory>();
    for (const group of sorted) {
        const name = displayName(group).trim();
        const key = foldKey(name);
        let category = byKey.get(key);
        if (!category) {
            category = { key, name, groupIds: [], campusIds: [] };
            byKey.set(key, category);
        }
        category.groupIds.push(group.id);
        const campusId = group.campusId ?? NO_CAMPUS_ID;
        if (!category.campusIds.includes(campusId)) {
            category.campusIds.push(campusId);
        }
    }
    return [...byKey.values()];
}
