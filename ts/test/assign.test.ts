import { describe, expect, it } from 'vitest';
import { assignServiceRequest, candidateEntries, loadServiceCandidates, type CtReader, type CtWriter, type EventService, type ServiceCandidate } from '../src/index';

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
