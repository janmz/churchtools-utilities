/**
 * Service planning (Dienstplanung) data access and classification.
 *
 * Mirrors the Go package ctapi (serviceplan.go) so CLI tools and extensions
 * interpret open positions the same way.
 */
import type { CtReader } from './client';
import { dayKey } from './dates';

/** Compact link object ChurchTools embeds in other resources. */
export interface DomainObject {
    title: string;
    domainIdentifier: string;
    domainType?: string;
    frontendUrl?: string;
    domainAttributes?: Record<string, unknown>;
}

/** Campus (Standort / Predigtort) of a multisite instance. */
export interface Campus {
    id: number;
    name: string;
    nameTranslated?: string;
    shorty?: string | null;
    sortKey?: number;
}

/** Category of service roles (Dienstgruppe), optionally bound to a campus. */
export interface ServiceGroup {
    id: number;
    name: string;
    nameTranslated?: string;
    campusId: number | null;
    sortKey: number;
}

/** Reusable service role (Dienst) of a service group. */
export interface Service {
    id: number;
    name: string;
    nameTranslated?: string;
    serviceGroupId: number;
    sortKey: number;
    hidePersonName?: boolean;
    /** Groups whose members are the candidates of this service. */
    groupIds?: number[] | null;
    /** ChurchTools only allows persons of these groups. */
    onlyAssignFromGroups?: boolean;
}

/** Calendar; campusId links its events to a campus. */
export interface Calendar {
    id: number;
    name: string;
    nameTranslated?: string;
    campusId: number | null;
    sortKey: number;
}

/** One assignment record (slot) of a service in an event. */
export interface EventService {
    id: number;
    serviceId: number;
    name: string | null;
    person: DomainObject | null;
    isValid: boolean;
    isAccepted: boolean;
    index?: number | null;
}

/** Occurrence in service planning. Dates are ISO strings in UTC. */
export interface CtEvent {
    id: number;
    name: string;
    startDate: string;
    endDate: string;
    isCanceled: boolean;
    calendar?: DomainObject | null;
    eventServices?: EventService[];
}

/** Open: nobody entered; requested: asked, not confirmed; confirmed. */
export type SlotState = 'open' | 'requested' | 'confirmed';

/** Display name of a ChurchTools object (translated name first). */
export function displayName(item: { name: string; nameTranslated?: string }): string {
    const translated = item.nameTranslated?.trim();
    return translated ? translated : item.name;
}

/** Name of the assigned person or the free-text name of the slot. */
export function slotDisplayName(slot: EventService): string {
    const title = slot.person?.title?.trim();
    if (title) {
        return title;
    }
    return slot.name?.trim() ?? '';
}

/**
 * Classifies a slot. Invalid records (superseded or declined) return null
 * and must be ignored.
 */
export function slotState(slot: EventService): SlotState | null {
    if (!slot.isValid) {
        return null;
    }
    if (!slot.person && slotDisplayName(slot) === '') {
        return 'open';
    }
    return slot.isAccepted ? 'confirmed' : 'requested';
}

/** Numeric ID of a domain object, or 0 if it has none. */
export function domainId(obj: DomainObject | null | undefined): number {
    const id = Number.parseInt(obj?.domainIdentifier ?? '', 10);
    return Number.isFinite(id) ? id : 0;
}

/** Sorts by sortKey, then by display name (ChurchTools list order). */
export function bySortKeyThenName<T extends { name: string; nameTranslated?: string; sortKey?: number }>(a: T, b: T): number {
    const diff = (a.sortKey ?? 0) - (b.sortKey ?? 0);
    return diff !== 0 ? diff : displayName(a).localeCompare(displayName(b), 'de');
}

/** Largest range of one /events request (range mode is unpaginated). */
export const MAX_EVENT_RANGE_DAYS = 400;

export const loadCampuses = (api: CtReader): Promise<Campus[]> => api.get<Campus[]>('/campuses');
export const loadServiceGroups = (api: CtReader): Promise<ServiceGroup[]> => api.get<ServiceGroup[]>('/servicegroups');
export const loadServices = (api: CtReader): Promise<Service[]> => api.get<Service[]>('/services');
export const loadCalendars = (api: CtReader): Promise<Calendar[]> => api.get<Calendar[]>('/calendars');

/**
 * Loads the events between from and to (local dates, both inclusive) with
 * their service assignments. Cancelled events are dropped.
 */
export async function loadEventsWithServices(api: CtReader, from: Date, to: Date): Promise<CtEvent[]> {
    const days = (to.getTime() - from.getTime()) / 86_400_000;
    if (days < 0) {
        throw new Error('Zeitraum ungültig: Ende liegt vor dem Beginn.');
    }
    if (days > MAX_EVENT_RANGE_DAYS) {
        throw new Error(`Zeitraum zu groß: höchstens ${MAX_EVENT_RANGE_DAYS} Tage.`);
    }
    const events = await api.get<CtEvent[]>('/events', {
        from: dayKey(from),
        to: dayKey(to),
        include: 'eventServices',
    });
    return (events ?? []).filter((event) => !event.isCanceled);
}
