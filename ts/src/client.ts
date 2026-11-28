/**
 * Connection helpers for ChurchTools extensions.
 *
 * Inside ChurchTools an extension runs under /ccm/<key>/ and shares the
 * session of the logged-in user: `window.settings.base_url` names the
 * instance and no credentials are needed. Only in local development
 * (`vite dev`) a login with VITE_USERNAME / VITE_PASSWORD is performed.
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

/** Options for {@link initChurchTools}. */
export interface InitOptions {
    /** Build mode (`import.meta.env.MODE`). */
    mode: string;
    /** Fallback base URL for development (`VITE_BASE_URL`). */
    devBaseUrl?: string;
    /** Development login (`VITE_USERNAME` / `VITE_PASSWORD`); ignored in production. */
    devUsername?: string;
    devPassword?: string;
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
 * Configures the global ChurchTools client and, in development mode only,
 * logs in with the given credentials. Returns the client as {@link CtReader}
 * and the base URL.
 */
export async function initChurchTools(options: InitOptions): Promise<{ api: CtReader; baseUrl: string }> {
    const baseUrl = resolveBaseUrl(options.devBaseUrl);
    churchtoolsClient.setBaseUrl(baseUrl);
    if (options.mode === 'development' && options.devUsername && options.devPassword) {
        await churchtoolsClient.post('/login', { username: options.devUsername, password: options.devPassword });
    }
    return { api: churchtoolsClient as unknown as CtReader, baseUrl };
}
