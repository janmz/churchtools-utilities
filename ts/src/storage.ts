/**
 * Small, failure-tolerant wrapper around localStorage for per-user UI
 * preferences (no personal data). Storage can be unavailable (private
 * mode, blocked site data); then defaults are returned and writes ignored.
 */

/** Reads a JSON value; returns fallback when missing, invalid or blocked. */
export function readPref<T>(key: string, fallback: T, validate?: (value: unknown) => value is T): T {
    try {
        const raw = globalThis.localStorage?.getItem(key);
        if (raw == null) {
            return fallback;
        }
        const value: unknown = JSON.parse(raw);
        if (validate && !validate(value)) {
            return fallback;
        }
        return value as T;
    } catch {
        return fallback;
    }
}

/** Writes a JSON value; errors are ignored (preferences are optional). */
export function writePref(key: string, value: unknown): void {
    try {
        globalThis.localStorage?.setItem(key, JSON.stringify(value));
    } catch {
        // Storage blocked or full – preferences simply are not remembered.
    }
}
