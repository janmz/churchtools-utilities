import { describe, expect, it } from 'vitest';
import { assignServiceRequest, candidateEntries, loadGroupCandidates, loadServiceCandidates, type Absence, type CtReader, type CtWriter, type EventService, type ServiceCandidate } from '../src/index';

const person = (id: number, title: string) => ({ title, domainIdentifier: String(id), domainType: 'person' });
const record = (over: Partial<EventService>): EventService => ({ id: 1, serviceId: 10, name: null, person: null, isValid: true, isAccepted: false, ...over });
const names = new Map([
    [10, 'Predigt'],
    [11, 'Moderation'],
    [12, 'Ton'],
]);
const serviceName = (id: number) => names.get(id) ?? `Dienst ${id}`;

describe('candidateEntries', () => {
    const candidates: ServiceCandidate[] = [
        { person: person(1, 'Person A'), absences: [], servicesOnSameDay: [], score: 5 },
        { person: person(2, 'Person B'), absences: [{ id: 9 }], score: 50 },
        { person: person(3, 'Person C'), servicesOnSameDay: [{ eventService: { serviceId: 12, serviceName: 'Ton', isValid: true } }], score: 40 },
        { person: person(4, 'Person D'), score: 10 },
        { person: { title: '', domainIdentifier: '5', domainAttributes: { firstName: 'Max', lastName: 'Muster' } }, score: 10 },
        { person: { title: 'Verborgen', domainIdentifier: 'x' } },
        { person: person(6, 'Person F'), servicesOnSameDay: [{ eventService: { serviceId: 12, isValid: false } }] },
    ];

    it('drops absent and unidentifiable persons, marks busy ones and sorts free first by score', () => {
        const entries = candidateEntries(candidates, [record({ serviceId: 11, person: person(4, 'Person D') }), record({ serviceId: 10, person: person(6, 'Person F'), isValid: false })], serviceName);
        expect(entries.map((e) => [e.personId, e.name, e.busyWith])).toEqual([
            [5, 'Max Muster', []],
            [1, 'Person A', []],
            [6, 'Person F', []],
            [3, 'Person C', ['Ton']],
            [4, 'Person D', ['Moderation']],
        ]);
    });

    it('lists every service of the day once', () => {
        const [entry] = candidateEntries(
            [{ person: person(1, 'Person A'), servicesOnSameDay: [{ eventService: { serviceId: 11, isValid: true } }] }],
            [record({ serviceId: 11, person: person(1, 'Person A') }), record({ id: 2, serviceId: 10, person: person(1, 'Person A') })],
            serviceName,
        );
        expect(entry?.busyWith).toEqual(['Moderation', 'Predigt']);
    });

    it('for a target service: hides persons already in it and marks earlier declines', () => {
        const entries = candidateEntries(
            [
                { person: person(1, 'Person A') }, // already in Predigt (this event)
                { person: person(2, 'Person B') }, // declined Predigt before
                { person: person(3, 'Person C'), servicesOnSameDay: [{ event: { title: 'Gottesdienst', domainIdentifier: '7' }, eventService: { serviceId: 10, isValid: true } }] }, // hint = this assignment
                { person: person(4, 'Person D'), servicesOnSameDay: [{ event: { title: 'Gottesdienst', domainIdentifier: '8' }, eventService: { serviceId: 12, isValid: true } }] }, // other event
                { person: person(5, 'Person E') }, // replaced in Moderation (other service): not "declined"
                { person: person(6, 'Person F') }, // accepted earlier, then superseded: not "declined"
            ],
            [
                record({ id: 1, serviceId: 10, person: person(1, 'Person A'), isValid: true }),
                record({ id: 2, serviceId: 10, person: person(2, 'Person B'), isValid: false, isAccepted: false }),
                record({ id: 3, serviceId: 11, person: person(5, 'Person E'), isValid: false }),
                record({ id: 4, serviceId: 10, person: person(6, 'Person F'), isValid: false, isAccepted: true }),
            ],
            serviceName,
            { eventId: 7, serviceId: 10 },
        );
        expect(entries.map((e) => [e.name, e.declined, e.busyWith])).toEqual([
            ['Person B', true, []],
            ['Person E', false, []],
            ['Person F', false, []],
            ['Person D', false, ['Ton']],
        ]);
    });

    it('keeps the old behaviour without target', () => {
        const entries = candidateEntries([{ person: person(1, 'Person A') }], [record({ serviceId: 10, person: person(1, 'Person A') })], serviceName);
        expect(entries).toEqual([{ personId: 1, name: 'Person A', busyWith: ['Predigt'], declined: false, score: 0 }]);
    });
});

describe('loadGroupCandidates', () => {
    it('lists active members once with their absences on that day', async () => {
        const calls: string[] = [];
        const members: Record<string, unknown[]> = {
            '/groups/1/members': [
                { personId: 1, person: person(1, 'Person A'), groupMemberStatus: 'active' },
                { personId: 2, person: person(2, 'Person B'), groupMemberStatus: 'active' },
                { personId: 3, person: person(3, 'Person C'), groupMemberStatus: 'requested' },
            ],
            '/groups/2/members': [{ personId: 2, person: person(2, 'Person B'), groupMemberStatus: 'active' }, { personId: 4, person: person(4, 'Person D') }],
        };
        const absences: Record<string, unknown[]> = {
            '/persons/2/absences': [{ startDate: '2026-12-01', endDate: '2026-12-10', startTime: null, endTime: null }],
            '/persons/4/absences': [{ startDate: '2026-12-07', endDate: '2026-12-07' }], // other day
        };
        const api: CtReader = {
            get: <T>(uri: string, params?: Record<string, unknown>) => {
                calls.push(`${uri}?${String(params?.from_date)}..${String(params?.to_date)}`);
                if (uri === '/persons/1/absences') return Promise.reject(new Error('403'));
                return Promise.resolve((absences[uri] ?? []) as T);
            },
            getAllPages: <T>(uri: string) => (uri === '/groups/9/members' ? Promise.reject(new Error('403')) : Promise.resolve((members[uri] ?? []) as T[])),
        };
        const cache = new Map<string, Promise<Absence[]>>();
        const result = await loadGroupCandidates(api, [1, 2, 9, 2], new Date(2026, 11, 6, 10), cache);
        expect(result.map((c) => [c.person.domainIdentifier, c.absences?.length])).toEqual([
            ['1', 0], // absences not readable: counts as present
            ['2', 1],
            ['4', 0],
        ]);
        expect(calls).toContain('/persons/2/absences?2026-12-06..2026-12-06');
        // Prepared like candidates of the endpoint: absent person left out.
        expect(candidateEntries(result, [], serviceName).map((e) => e.personId)).toEqual([1, 4]);
        // Cached per person and day.
        await loadGroupCandidates(api, [1], new Date(2026, 11, 6, 18), cache);
        expect(calls.filter((c) => c.startsWith('/persons/2/'))).toHaveLength(1);
    });
});

describe('service requests', () => {
    it('loads candidates and assigns as not yet confirmed', async () => {
        const calls: unknown[] = [];
        const api: CtReader & CtWriter = {
            get: <T>(uri: string) => {
                calls.push(['GET', uri]);
                return Promise.resolve([] as T);
            },
            getAllPages: <T>() => Promise.resolve([] as T[]),
            put: <T>(uri: string, data: Record<string, unknown>) => {
                calls.push(['PUT', uri, data]);
                return Promise.resolve(record({ id: 99 }) as T);
            },
        };
        await loadServiceCandidates(api, 7, 10);
        const created = await assignServiceRequest(api, 7, 55, 3);
        expect(created.id).toBe(99);
        expect(calls).toEqual([
            ['GET', '/events/7/services/10/candidates'],
            ['PUT', '/events/7/servicerequests/55', { personId: 3, isAccepted: false }],
        ]);
    });
});
