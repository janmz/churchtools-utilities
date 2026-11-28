/**
 * Text helpers: HTML escaping for template strings and folding of names
 * for comparisons (same rules as the Go package textnorm.FoldAlnum).
 */

const HTML_ESCAPES: Record<string, string> = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
};

/** Escapes text for use in HTML element content and quoted attributes. */
export function escapeHtml(value: string | number | null | undefined): string {
    return String(value ?? '').replace(/[&<>"']/g, (ch) => HTML_ESCAPES[ch] ?? ch);
}

const UMLAUTS: Record<string, string> = { ä: 'ae', ö: 'oe', ü: 'ue', ß: 'ss' };

/**
 * Folds a name for comparisons: lower case, German umlauts expanded,
 * other accents removed, only a–z and 0–9 kept ("Übung-A" → "uebunga").
 */
export function foldKey(value: string): string {
    return value
        .toLowerCase()
        .replace(/[äöüß]/g, (ch) => UMLAUTS[ch] ?? ch)
        .normalize('NFKD')
        .replace(/[^a-z0-9]/g, '');
}
