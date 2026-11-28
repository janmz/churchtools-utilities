/**
 * Campus (Predigtort) resolution for multisite instances and grouping of
 * campus-bound service groups or services into categories.
 */
import { bySortKeyThenName, displayName, domainId, type Calendar, type Campus, type CtEvent, type Service, type ServiceGroup } from './serviceplan';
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
 * A category the user selects, merged across campuses:
 * - kind "group": all service groups with the same (folded) name, e.g.
 *   "Technik" of Standort A and "Technik" of Standort B;
 * - kind "service": all services whose name starts with the same word, e.g.
 *   "Predigt A" and "Predigt Standort B" → "Predigt".
 * Keys carry the kind ("group:technik", "service:predigt"), so both kinds
 * can share one selection list.
 */
export interface ServiceCategory {
    kind: 'group' | 'service';
    key: string;
    name: string;
    groupIds: number[];
    /** Services of a "service" category (empty for "group": all services of its groups). */
    serviceIds: number[];
    campusIds: number[];
}

/** Key prefix of each category kind. */
export const CATEGORY_KEY_PREFIX = { group: 'group:', service: 'service:' } as const;

/**
 * Merges service groups with equal names into categories, ordered like
 * ChurchTools (sortKey, then name, of the first group of each category).
 */
export function buildCategories(groups: ServiceGroup[]): ServiceCategory[] {
    const sorted = [...groups].sort(bySortKeyThenName);
    const byKey = new Map<string, ServiceCategory>();
    for (const group of sorted) {
        const name = displayName(group).trim();
        const key = CATEGORY_KEY_PREFIX.group + foldKey(name);
        let category = byKey.get(key);
        if (!category) {
            category = { kind: 'group', key, name, groupIds: [], serviceIds: [], campusIds: [] };
            byKey.set(key, category);
        }
        category.groupIds.push(group.id);
        addCampus(category, group.campusId ?? NO_CAMPUS_ID);
    }
    return [...byKey.values()];
}

/**
 * First word of a service name, the part shared by all campuses: services are
 * named "<Dienst> <Kennung der Gemeinde>", e.g. "Predigt A" → "Predigt".
 * Trailing separators (":", ",", "-", …) are dropped.
 */
export function servicePrefix(name: string): string {
    const first = name.trim().split(/\s+/u)[0] ?? '';
    return first.replace(/[\p{P}\p{S}]+$/u, '') || first;
}

/**
 * Merges services with the same (folded) first word into categories, ordered
 * by key. groups supply the campus of each service; services of groups the
 * user cannot see are still included, but add no campus.
 */
export function buildServiceCategories(services: Service[], groups: ServiceGroup[]): ServiceCategory[] {
    const groupById = new Map(groups.map((g) => [g.id, g]));
    const byKey = new Map<string, ServiceCategory>();
    for (const service of [...services].sort(bySortKeyThenName)) {
        const name = servicePrefix(displayName(service));
        const folded = foldKey(name);
        if (folded === '') {
            continue;
        }
        const key = CATEGORY_KEY_PREFIX.service + folded;
        let category = byKey.get(key);
        if (!category) {
            category = { kind: 'service', key, name, groupIds: [], serviceIds: [], campusIds: [] };
            byKey.set(key, category);
        }
        category.serviceIds.push(service.id);
        if (!category.groupIds.includes(service.serviceGroupId)) {
            category.groupIds.push(service.serviceGroupId);
        }
        const group = groupById.get(service.serviceGroupId);
        if (group) {
            addCampus(category, group.campusId ?? NO_CAMPUS_ID);
        }
    }
    return [...byKey.values()].sort((a, b) => (a.key < b.key ? -1 : a.key > b.key ? 1 : 0));
}

/** Service IDs a category selects; for "group" all services of its groups. */
export function categoryServiceIds(category: ServiceCategory, services: Service[]): Set<number> {
    if (category.kind === 'service') {
        return new Set(category.serviceIds);
    }
    const groupIds = new Set(category.groupIds);
    return new Set(services.filter((s) => groupIds.has(s.serviceGroupId)).map((s) => s.id));
}

function addCampus(category: ServiceCategory, campusId: number): void {
    if (!category.campusIds.includes(campusId)) {
        category.campusIds.push(campusId);
    }
}
