/**
 * Service assignment (Dienstplanung): candidates of a service in an event and
 * assigning a person to a slot.
 *
 * Writing creates a new assignment record in ChurchTools that is not yet
 * confirmed; ChurchTools then asks the person according to its own
 * notification workflow. The previous record of the slot is invalidated.
 */
import type { CtReader, CtWriter } from './client';
import { dayKey } from './dates';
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
    /**
     * The person was asked for this service in this event before and did not
     * accept (the record is no longer valid); ChurchTools shows such names in
     * parentheses.
     */
    declined: boolean;
    score: number;
}

/** Service and event the candidates are listed for. */
export interface CandidateTarget {
    eventId: number;
    serviceId: number;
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
 * - with `target` (the service and event listed for): persons already in
 *   that service of that event are left out, and persons who were asked for
 *   it before and did not accept are marked `declined`,
 * - `busyWith` names the other services the person does that day – from
 *   ChurchTools' same-day hint and from the valid records of this event
 *   (`eventServices`), service names via `serviceName`,
 * - free persons first, then by ChurchTools' score, then by name.
 */
export function candidateEntries(
    candidates: ServiceCandidate[],
    eventServices: EventService[],
    serviceName: (serviceId: number) => string,
    target?: CandidateTarget,
): CandidateEntry[] {
    const inEvent = new Map<number, string[]>();
    const assigned = new Set<number>();
    const declined = new Set<number>();
    for (const record of eventServices) {
        const personId = domainId(record.person);
        if (personId <= 0) continue;
        const sameService = record.serviceId === target?.serviceId;
        if (record.isValid) {
            if (sameService) assigned.add(personId);
            else inEvent.set(personId, [...(inEvent.get(personId) ?? []), serviceName(record.serviceId)]);
        } else if (sameService && !record.isAccepted) {
            declined.add(personId);
        }
    }
    const entries: CandidateEntry[] = [];
    for (const candidate of candidates) {
        const personId = domainId(candidate.person);
        if (personId <= 0 || (candidate.absences?.length ?? 0) > 0 || assigned.has(personId)) {
            continue;
        }
        const busy = new Set(inEvent.get(personId) ?? []);
        let alreadyInService = false;
        for (const other of candidate.servicesOnSameDay ?? []) {
            const record = other.eventService;
            if (!record || record.isValid === false) continue;
            if (target && record.serviceId === target.serviceId && domainId(other.event) === target.eventId) {
                alreadyInService = true; // the same-day hint is this very assignment
                continue;
            }
            const name = record.serviceName?.trim() || (record.serviceId ? serviceName(record.serviceId) : '');
            if (name) {
                busy.add(name);
            }
        }
        if (alreadyInService) {
            continue;
        }
        entries.push({
            personId,
            name: candidateName(candidate.person) || `Person ${personId}`,
            busyWith: [...busy],
            declined: declined.has(personId),
            score: candidate.score ?? 0,
        });
    }
    return entries.sort(
        (a, b) => Number(a.busyWith.length > 0) - Number(b.busyWith.length > 0) || b.score - a.score || a.name.localeCompare(b.name, 'de'),
    );
}

/** Absence of a person (dates YYYY-MM-DD; times null for whole days). */
export interface Absence {
    startDate: string;
    endDate: string;
    startTime?: string | null;
    endTime?: string | null;
}

/** Member of a group (fields used here). */
export interface GroupMember {
    personId: number;
    person: DomainObject | null;
    groupMemberStatus?: string;
}

/** Runs `task` for all items with at most `limit` at a time. */
async function mapLimit<T, R>(items: T[], limit: number, task: (item: T) => Promise<R>): Promise<R[]> {
    const results: R[] = new Array<R>(items.length);
    let next = 0;
    const worker = async () => {
        while (next < items.length) {
            const index = next++;
            results[index] = await task(items[index] as T);
        }
    };
    await Promise.all(Array.from({ length: Math.min(limit, items.length) }, worker));
    return results;
}

/**
 * Candidates from group memberships instead of an event: the active members
 * of `groupIds` with their absences on `day` (local date), in the shape of
 * the candidates endpoint, so candidateEntries can prepare them. Used for
 * persons of other campuses, where no event of that service exists. Groups
 * that cannot be read are skipped; if a person's absences cannot be read,
 * the person counts as present. `absenceCache` (key "personId:YYYY-MM-DD")
 * avoids repeated requests. servicesOnSameDay stays empty (the caller knows
 * the day's events), score is 0.
 */
export async function loadGroupCandidates(
    api: CtReader,
    groupIds: number[],
    day: Date,
    absenceCache: Map<string, Promise<Absence[]>> = new Map(),
): Promise<ServiceCandidate[]> {
    const groups = await Promise.allSettled([...new Set(groupIds)].map((id) => api.getAllPages<GroupMember>(`/groups/${id}/members`)));
    const persons = new Map<number, DomainObject>();
    for (const result of groups) {
        if (result.status !== 'fulfilled') continue;
        for (const member of result.value) {
            const personId = member.personId || domainId(member.person);
            if (personId > 0 && member.person && (member.groupMemberStatus ?? 'active') === 'active' && !persons.has(personId)) {
                persons.set(personId, member.person);
            }
        }
    }
    const date = dayKey(day);
    return mapLimit([...persons.entries()], 6, async ([personId, person]) => {
        const key = `${personId}:${date}`;
        let pending = absenceCache.get(key);
        if (!pending) {
            // The date filter is needed: without it ChurchTools leaves out some absences.
            pending = api.get<Absence[]>(`/persons/${personId}/absences`, { from_date: date, to_date: date }).catch(() => []);
            absenceCache.set(key, pending);
        }
        const absences = (await pending).filter((a) => a.startDate <= date && a.endDate >= date);
        return { person, absences, servicesOnSameDay: [], score: 0 };
    });
}
