/**
 * Calendar date helpers working in the browser's local time zone. ChurchTools
 * sends event times in UTC (Zulu); they are shown in local time and grouped
 * by local day, so an event at 23:30 UTC lands on the right local date.
 */

/** Local midnight of the given date. */
export function startOfDay(date: Date): Date {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate());
}

/** First day of the month of date (local). */
export function startOfMonth(date: Date): Date {
    return new Date(date.getFullYear(), date.getMonth(), 1);
}

/** Last day of the month of date (local midnight). */
export function endOfMonth(date: Date): Date {
    return new Date(date.getFullYear(), date.getMonth() + 1, 0);
}

/** Adds whole months, clamping to the first of the target month. */
export function addMonths(date: Date, months: number): Date {
    return new Date(date.getFullYear(), date.getMonth() + months, 1);
}

/** Adds days in local time (DST-safe, unlike adding milliseconds). */
export function addDays(date: Date, days: number): Date {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate() + days);
}

/** Local day key YYYY-MM-DD. */
export function dayKey(date: Date): string {
    const m = String(date.getMonth() + 1).padStart(2, '0');
    const d = String(date.getDate()).padStart(2, '0');
    return `${date.getFullYear()}-${m}-${d}`;
}

/**
 * Weeks of the month view containing `month`: full weeks starting on Monday,
 * from the week of the 1st to the week of the last day.
 */
export function monthGrid(month: Date): Date[][] {
    const first = startOfMonth(month);
    const last = endOfMonth(month);
    const offset = (first.getDay() + 6) % 7; // Monday = 0
    let day = addDays(first, -offset);
    const weeks: Date[][] = [];
    while (day <= last) {
        const week: Date[] = [];
        for (let i = 0; i < 7; i++) {
            week.push(day);
            day = addDays(day, 1);
        }
        weeks.push(week);
    }
    return weeks;
}

/** Formats a time as HH:MM in the given locale. */
export function formatTime(date: Date, locale = 'de-DE'): string {
    return date.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' });
}

/** Formats a date like "So., 06.12.2026". */
export function formatDayLong(date: Date, locale = 'de-DE'): string {
    return date.toLocaleDateString(locale, { weekday: 'short', day: '2-digit', month: '2-digit', year: 'numeric' });
}

/** Formats a month like "Dezember 2026". */
export function formatMonth(date: Date, locale = 'de-DE'): string {
    return date.toLocaleDateString(locale, { month: 'long', year: 'numeric' });
}
