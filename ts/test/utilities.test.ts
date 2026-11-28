import { describe, expect, it } from 'vitest';
import {
    buildCategories,
    buildServiceCategories,
    campusResolver,
    categoryServiceIds,
    dayKey,
    escapeHtml,
    foldKey,
    loadEventsWithServices,
    monthGrid,
    readPref,
    servicePrefix,
    slotDisplayName,
    slotState,
    writePref,
    type CtEvent,
    type CtReader,
    type EventService,
    type QueryParams,
} from '../src/index';

const slot = (over: Partial<EventService>): EventService => ({
    id: 1,
    serviceId: 1,
    name: null,
    person: null,
    isValid: true,
    isAccepted: false,
    ...over,
});

describe('slotState', () => {
    it('classifies open, requested, confirmed and invalid slots', () => {
        expect(slotState(slot({}))).toBe('open');
        expect(slotState(slot({ name: '  ' }))).toBe('open');
        expect(slotState(slot({ person: { title: 'Anna', domainIdentifier: '5' } }))).toBe('requested');
        expect(slotState(slot({ name: 'Gast', isAccepted: true }))).toBe('confirmed');
        expect(slotState(slot({ person: { title: 'Alt', domainIdentifier: '9' }, isValid: false, isAccepted: true }))).toBeNull();
    });

    it('prefers the person title over the free-text name', () => {
        expect(slotDisplayName(slot({ name: 'frei', person: { title: 'Anna', domainIdentifier: '5' } }))).toBe('Anna');
        expect(slotDisplayName(slot({ name: ' Gast ' }))).toBe('Gast');
    });
});

describe('buildCategories', () => {
    it('merges equally named service groups across campuses', () => {
        const categories = buildCategories([
            { id: 1, name: 'Technik', campusId: 1, sortKey: 2 },
            { id: 2, name: 'Musik', campusId: null, sortKey: 1 },
            { id: 3, name: 'technik ', campusId: 2, sortKey: 5 },
            { id: 4, name: 'Tech', nameTranslated: 'Technik', campusId: 2, sortKey: 6 },
        ]);
        expect(categories.map((c) => c.name)).toEqual(['Musik', 'Technik']);
        expect(categories[1]).toMatchObject({ groupIds: [1, 3, 4], campusIds: [1, 2] });
        expect(categories[0]).toMatchObject({ kind: 'group', key: 'group:musik', campusIds: [0] });
    });
});

describe('servicePrefix', () => {
    it('keeps the first word and drops trailing separators', () => {
        expect(servicePrefix('Predigt A')).toBe('Predigt');
        expect(servicePrefix('  Predigt   Standort B ')).toBe('Predigt');
        expect(servicePrefix('Predigt: A')).toBe('Predigt');
        expect(servicePrefix('Predigt-A')).toBe('Predigt-A');
        expect(servicePrefix('Moderation')).toBe('Moderation');
    });
});

describe('buildServiceCategories', () => {
    const groups = [
        { id: 1, name: 'Verkündigung', campusId: 1, sortKey: 1 },
        { id: 2, name: 'Verkündigung', campusId: 2, sortKey: 1 },
    ];
    it('merges services by their first word across campuses and groups', () => {
        const categories = buildServiceCategories(
            [
                { id: 10, name: 'Predigt A', serviceGroupId: 1, sortKey: 1 },
                { id: 11, name: 'Moderation A', serviceGroupId: 1, sortKey: 2 },
                { id: 20, name: 'predigt Standort B', serviceGroupId: 2, sortKey: 1 },
                { id: 30, name: 'Predigt X', serviceGroupId: 99, sortKey: 1 },
            ],
            groups,
        );
        expect(categories.map((c) => c.key)).toEqual(['service:moderation', 'service:predigt']);
        expect(categories[1]).toMatchObject({ kind: 'service', name: 'Predigt', serviceIds: [10, 20, 30], groupIds: [1, 2, 99], campusIds: [1, 2] });
    });
    it('selects the services of a category', () => {
        const services = [
            { id: 10, name: 'Predigt A', serviceGroupId: 1, sortKey: 1 },
            { id: 11, name: 'Moderation A', serviceGroupId: 1, sortKey: 2 },
        ];
        const predigt = buildServiceCategories(services, groups).find((c) => c.name === 'Predigt');
        expect([...categoryServiceIds(predigt!, services)]).toEqual([10]);
        const [group] = buildCategories(groups);
        expect([...categoryServiceIds(group!, services)]).toEqual([10, 11]);
    });
});

describe('campusResolver', () => {
    const resolve = campusResolver(
        [{ id: 10, name: 'GD Standort A', campusId: 1, sortKey: 0 }, { id: 11, name: 'Allgemein', campusId: null, sortKey: 0 }],
        [{ id: 1, name: 'Standort A', shorty: 'A' }, { id: 2, name: 'Standort Ü' }],
    );
    const event = (calendar: CtEvent['calendar']): CtEvent => ({ id: 1, name: 'x', startDate: '', endDate: '', isCanceled: false, calendar });

    it('uses the campus of the calendar', () => {
        expect(resolve(event({ title: 'GD Standort A', domainIdentifier: '10' }))).toEqual({ id: 1, name: 'Standort A', short: 'A' });
    });
    it('falls back to the campusName attribute for unknown calendars', () => {
        expect(resolve(event({ title: 'X', domainIdentifier: '99', domainAttributes: { campusName: 'standort ü' } }))).toMatchObject({ id: 2, name: 'Standort Ü' });
    });
    it('reports calendars without campus', () => {
        expect(resolve(event({ title: 'Allgemein', domainIdentifier: '11' }))).toMatchObject({ id: 0, name: 'Ohne Standort' });
        expect(resolve(event(null))).toMatchObject({ id: 0 });
    });
});

describe('loadEventsWithServices', () => {
    it('queries the range with eventServices and drops cancelled events', async () => {
        let seen: QueryParams | undefined;
        const api: CtReader = {
            get: <T>(_uri: string, params?: QueryParams) => {
                seen = params;
                return Promise.resolve([
                    { id: 1, isCanceled: false },
                    { id: 2, isCanceled: true },
                ] as T);
            },
            getAllPages: () => Promise.reject(new Error('not used')),
        };
        const events = await loadEventsWithServices(api, new Date(2026, 11, 1), new Date(2026, 11, 31));
        expect(seen).toEqual({ from: '2026-12-01', to: '2026-12-31', include: 'eventServices' });
        expect(events.map((e) => e.id)).toEqual([1]);
    });

    it('rejects reversed and too large ranges', async () => {
        const api = {} as CtReader;
        await expect(loadEventsWithServices(api, new Date(2026, 1, 2), new Date(2026, 1, 1))).rejects.toThrow('Zeitraum');
        await expect(loadEventsWithServices(api, new Date(2026, 0, 1), new Date(2028, 0, 1))).rejects.toThrow('Zeitraum zu groß');
    });
});

describe('dates', () => {
    it('builds full Monday-based weeks for a month', () => {
        const weeks = monthGrid(new Date(2026, 11, 15)); // December 2026 starts on a Tuesday
        expect(weeks).toHaveLength(5);
        expect(dayKey(weeks[0]![0]!)).toBe('2026-11-30');
        expect(dayKey(weeks[4]![6]!)).toBe('2027-01-03');
        expect(weeks.every((w) => w.length === 7)).toBe(true);
    });
});

describe('text', () => {
    it('escapes HTML', () => {
        expect(escapeHtml(`<a href="x">'&'</a>`)).toBe('&lt;a href=&quot;x&quot;&gt;&#39;&amp;&#39;&lt;/a&gt;');
        expect(escapeHtml(null)).toBe('');
    });
    it('folds names like textnorm.FoldAlnum', () => {
        expect(foldKey('Übung-A')).toBe('uebunga');
        expect(foldKey('Café Straße 1')).toBe('cafestrasse1');
    });
});

describe('storage', () => {
    it('returns the fallback without localStorage', () => {
        writePref('k', 1);
        expect(readPref('k', 5)).toBe(5);
    });
});
