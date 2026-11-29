/**
 * Connection helpers for ChurchTools extensions.
 *
 * Inside ChurchTools an extension runs under /ccm/<key>/ and shares the
 * session of the logged-in user: `window.settings.base_url` names the
 * instance and no credentials are needed. In local development (`vite dev`)
 * the requests go to a proxy of the dev server (same origin), which forwards
 * /api to the instance and logs in on the Node side; credentials never belong
 * into client code, because Vite inlines VITE_* values into the bundle.
 */
import { churchtoolsClient } from '@churchtools/churchtools-client';

/** Query parameters passed to the ChurchTools REST API. */
export type QueryParams = Record<string, string | number | boolean | string[] | number[] | undefined>;

/**
 * Minimal read interface of the ChurchTools client. Library functions take
 * this instead of the global client so they can be tested with fakes.
 */
export interface CtReader {
    /** GET a resource below /api and return its unwrapped `data` member. */
    get<T>(uri: string, params?: QueryParams): Promise<T>;
    /** GET all pages of a paginated list endpoint. */
    getAllPages<T>(uri: string, params?: QueryParams, resultsPerPage?: number): Promise<T[]>;
}

/** Writing part of the ChurchTools client (PUT below /api, with CSRF token). */
export interface CtWriter {
    put<T>(uri: string, data: Record<string, unknown>): Promise<T>;
}

/** Reading and writing client. */
export type CtClient = CtReader & CtWriter;

/** Options for {@link initChurchTools}. */
export interface InitOptions {
    /** Build mode (`import.meta.env.MODE`). */
    mode: string;
    /** Instance for development (`VITE_BASE_URL`); used for links to ChurchTools. */
    devBaseUrl?: string;
    /**
     * Development only: send API requests to the dev server's own origin,
     * whose proxy forwards /api to the instance. Ignored outside development.
     */
    devProxy?: boolean;
}

declare global {
    interface Window {
        settings?: { base_url?: string };
    }
}

/** Returns the ChurchTools base URL without trailing slash. */
export function resolveBaseUrl(devBaseUrl?: string): string {
    const fromCt = typeof window !== 'undefined' ? window.settings?.base_url : undefined;
    const url = (fromCt ?? devBaseUrl ?? '').trim();
    if (!url) {
        throw new Error('ChurchTools-Adresse unbekannt (window.settings.base_url bzw. VITE_BASE_URL fehlt).');
    }
    return url.replace(/\/+$/, '');
}

/**
 * Configures the global ChurchTools client. Returns it as {@link CtClient}
 * and the instance's base URL (for links into ChurchTools). With `devProxy`
 * in development the client talks to the dev server's origin instead.
 * Writing requests carry the CSRF token ChurchTools requires for the
 * browser session (loaded once from /api/csrftoken).
 */
export function initChurchTools(options: InitOptions): { api: CtClient; baseUrl: string } {
    const baseUrl = resolveBaseUrl(options.devBaseUrl);
    const viaProxy = options.mode === 'development' && options.devProxy === true && typeof window !== 'undefined';
    churchtoolsClient.setBaseUrl(viaProxy ? window.location.origin : baseUrl);
    churchtoolsClient.setLoadCSRFForAPI();
    return { api: churchtoolsClient, baseUrl };
}
