/**
 * Service assignment (Dienstplanung): candidates of a service in an event and
 * assigning a person to a slot.
 *
 * Writing creates a new assignment record in ChurchTools that is not yet
 * confirmed; ChurchTools then asks the person according to its own
 * notification workflow. The previous record of the slot is invalidated.
 */
import type { CtReader, CtWriter } from './client';
import { domainId, type DomainObject, type EventService } from './serviceplan';

/** One entry of GET /events/{eventId}/services/{serviceId}/candidates (fields used here). */
export interface ServiceCandidate {
    person: DomainObject;
    /** Absences overlapping the event; such persons are not offered. */
    absences?: unknown[] | null;
    /** Another valid assignment of the person on the same day (at most one is reported). */
    servicesOnSameDay?: Array<{ event?: DomainObject | null; eventService?: Partial<EventService> & { serviceName?: string | null } | null }> | null;
    /** Advisory suitability score of ChurchTools (higher is better). */
    score?: number | null;
}

/** Candidate prepared for display. */
export interface CandidateEntry {
    personId: number;
    name: string;
    /** Names of services the person already does on that day (empty: free). */
    busyWith: string[];
    score: number;
}

/**
 * Loads the persons ChurchTools offers for a service in an event: members of
 * the groups connected to the service, with absences and other services of
 * that day. Without the right to assign others, only the current user is
 * returned.
 */
export const loadServiceCandidates = (api: CtReader, eventId: number, serviceId: number): Promise<ServiceCandidate[]> =>
    api.get<ServiceCandidate[]>(`/events/${eventId}/services/${serviceId}/candidates`);

/**
 * Assigns a person to a slot (assignment record requestId) as "requested":
 * not confirmed yet, ChurchTools asks the person. Returns the new record.
 */
export const assignServiceRequest = (api: CtWriter, eventId: number, requestId: number, personId: number): Promise<EventService> =>
    api.put<EventService>(`/events/${eventId}/servicerequests/${requestId}`, { personId, isAccepted: false });

/** Display name of a candidate (title, else first and last name). */
function candidateName(person: DomainObject): string {
    const title = person.title?.trim();
    if (title) {
        return title;
    }
    const attrs = person.domainAttributes ?? {};
    return [attrs.firstName, attrs.lastName].filter((v): v is string => typeof v === 'string' && v.trim() !== '').join(' ');
}

/**
 * Prepares the candidates of a service for display:
 * - persons with an absence at the event are left out,
 * - `busyWith` names the services the person already does that day – from
 *   ChurchTools' same-day hint and from the valid records of this event
 *   (`eventServices`), service names via `serviceName`,
 * - free persons first, then by ChurchTools' score, then by name.
 */
export function candidateEntries(
    candidates: ServiceCandidate[],
    eventServices: EventService[],
    serviceName: (serviceId: number) => string,
): CandidateEntry[] {
    const inEvent = new Map<number, string[]>();
    for (const record of eventServices) {
        const personId = domainId(record.person);
        if (record.isValid && personId > 0) {
            inEvent.set(personId, [...(inEvent.get(personId) ?? []), serviceName(record.serviceId)]);
        }
    }
    const entries: CandidateEntry[] = [];
    for (const candidate of candidates) {
        const personId = domainId(candidate.person);
        if (personId <= 0 || (candidate.absences?.length ?? 0) > 0) {
            continue;
        }
        const busy = new Set(inEvent.get(personId) ?? []);
        for (const other of candidate.servicesOnSameDay ?? []) {
            const record = other.eventService;
            if (record && record.isValid !== false) {
                const name = record.serviceName?.trim() || (record.serviceId ? serviceName(record.serviceId) : '');
                if (name) {
                    busy.add(name);
                }
            }
        }
        entries.push({ personId, name: candidateName(candidate.person) || `Person ${personId}`, busyWith: [...busy], score: candidate.score ?? 0 });
    }
    return entries.sort(
        (a, b) => Number(a.busyWith.length > 0) - Number(b.busyWith.length > 0) || b.score - a.score || a.name.localeCompare(b.name, 'de'),
    );
}
