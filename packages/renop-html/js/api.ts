/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {captchaFetch} from './captcha.js';
import {logout} from './auth.js';
import {protoObjectOptions} from '@renop/proto';
import {localizedResponseError} from './response-errors.js';

export interface ProtoDecoder<T> {
    decode: (reader: Uint8Array) => T;
    toObject?: (message: any, options?: any) => any;
}

export interface ProtoEncoder<T> {
    encode: (message: T) => { finish: () => Uint8Array };
}

export interface ProtoResult<T> {
    response: Response;
    data: T | null;
}

export interface AuthPolicy {
    logoutOnForbidden?: boolean;
}

export interface ApiRequestOptions extends RequestInit, AuthPolicy {
}

export interface JSONClientPolicy {
    publicRequest?: boolean;
    timeoutMS?: number;
    errorKeys?: Record<string, string>;
}

export interface JSONRequestOptions<T> extends RequestInit {
    json?: T;
}

export type JSONClient<T = Record<string, string | number | boolean | null>, R = Record<string, string | number | boolean | null>> = (
    path?: string,
    options?: JSONRequestOptions<T>,
) => Promise<R | null>;

/** MIME type for protobuf request/response bodies (must match backend). */
export const PROTO_CONTENT_TYPE = 'application/x-protobuf';

/**
 * Build auth headers for API requests.
 * Browser sessions use a server-managed HttpOnly cookie; the session secret
 * is kept out of localStorage so scripts cannot access it.
 */
export function getAuthHeaders(): Record<string, string> {
    return {};
}

function requestHeaders(headers?: HeadersInit): Record<string, string> {
    if (Array.isArray(headers)) return Object.fromEntries(headers);
    if (typeof Headers !== 'undefined' && headers instanceof Headers) return Object.fromEntries(headers.entries());
    if (headers && typeof (headers as Iterable<[string, string]>)[Symbol.iterator] === 'function') {
        return Object.fromEntries(headers as Iterable<[string, string]>);
    }
    return (headers as Record<string, string>) || {};
}

export function browserEnvironment(): { 'X-Renop-Display-Language': string; 'X-Renop-Languages': string } {
    const language = document.documentElement.lang || 'en-US';
    const languages = Array.from(navigator.languages || [navigator.language || language]).join(',');
    const value = new URLSearchParams({language, languages}).toString();
    document.cookie = `renop_environment=${value}; Path=/; SameSite=Lax${location.protocol === 'https:' ? '; Secure' : ''}`;
    return {'X-Renop-Display-Language': language, 'X-Renop-Languages': languages};
}

/**
 * Merge default fetch options so session cookies are always included.
 */
export function withCredentials(options: RequestInit = {}): RequestInit {
    const environment = browserEnvironment();
    return {
        credentials: 'include',
        cache: 'no-store',
        ...options,
        headers: {
            'Accept-Language': document.documentElement.lang || 'en-US',
            ...environment,
            ...getAuthHeaders(),
            ...requestHeaders(options.headers),
        },
    };
}

/**
 * Delegate authentication failures to the idempotent logout boundary.
 */
function handleAuthFailure(response: Response, policy: AuthPolicy = {}): void {
    const {logoutOnForbidden = false} = policy;
    if (response.status === 401 || (response.status === 403 && logoutOnForbidden)) {
        void logout('kicked');
        throw new Error('Unauthorized');
    }
}

async function requestWithVerification(url: string, options: RequestInit = {}): Promise<Response> {
    let opts = options;
    if (opts.body instanceof ArrayBuffer) {
        opts = {...opts, body: opts.body.slice(0)};
    } else if (ArrayBuffer.isView(opts.body)) {
        opts = {
            ...opts,
            body: new Uint8Array(opts.body.buffer, opts.body.byteOffset, opts.body.byteLength).slice(),
        };
    }
    let response = await captchaFetch(url, withCredentials(opts));
    if (response.status === 428 && response.headers.get('X-Renop-Error-Code') === 'SECURITY_VERIFICATION_REQUIRED') {
        const {requestSecurityVerification} = await import('./security-verification.js');
        const verification = await requestSecurityVerification(url, opts, {apiRequest, postProto});
        if (verification && !opts.signal?.aborted) {
            const headers = new Headers(opts.headers);
            headers.set('X-Renop-Security-Verification', typeof verification === 'string' ? verification : '');
            response = await captchaFetch(url, withCredentials({...opts, headers}));
        }
    }
    return response;
}

/**
 * Perform a fetch with credentials and handle auth failures.
 */
export async function apiRequest(
    url: string,
    options: RequestInit = {},
    authPolicy: AuthPolicy = {},
): Promise<Response> {
    const response = await requestWithVerification(url, options);
    handleAuthFailure(response, authPolicy);
    return response;
}

/**
 * Create a JSON endpoint client with shared credentials, CAPTCHA, encoding, and safe errors.
 * Public authentication flows retain their session when an entered credential is rejected.
 */
export function createJSONClient<
    T = Record<string, string | number | boolean | null>,
    R = Record<string, string | number | boolean | null>
>(
    base: string,
    errorKey: string,
    {publicRequest = false, timeoutMS = 0, errorKeys = {}}: JSONClientPolicy = {},
): JSONClient<T, R> {
    return async (path: string = '', {json, ...options}: JSONRequestOptions<T> = {}): Promise<R | null> => {
        let opts: RequestInit = options;
        if (json !== undefined) {
            opts = {
                ...opts,
                method: opts.method || 'POST',
                body: JSON.stringify(json),
                headers: {'Content-Type': 'application/json', ...requestHeaders(opts.headers)},
            };
        }
        if (timeoutMS > 0) {
            const timeout = AbortSignal.timeout(timeoutMS);
            const abortSignalAny = (AbortSignal as typeof AbortSignal & {
                any?: (signals: AbortSignal[]) => AbortSignal
            }).any;
            opts.signal = opts.signal && abortSignalAny ? abortSignalAny([opts.signal, timeout]) : timeout;
        }
        const response = publicRequest
            ? await captchaFetch(base + path, withCredentials(opts))
            : await apiRequest(base + path, opts);
        if (!response.ok) throw await localizedResponseError(response, errorKey, {}, errorKeys);
        return response.status === 204 ? null : ((await response.json()) as R);
    };
}

/**
 * Decode a protobuf response body into a plain object (snake_case fields).
 */
export async function decodeProtoResponse<T>(response: Response, MessageType: ProtoDecoder<T>): Promise<T> {
    if (response && typeof response.arrayBuffer === 'function') {
        const buf = new Uint8Array(await response.arrayBuffer());
        const message = MessageType.decode(buf);
        return MessageType.toObject ? MessageType.toObject(message, protoObjectOptions) : message;
    }
    if (response && typeof response.json === 'function') {
        return (await response.json()) as T;
    }
    throw new Error('Unsupported response body for protobuf decoding');
}

/**
 * GET (or other) a protobuf API endpoint and decode into a plain object.
 * Does not throw on non-OK status; caller checks response.ok.
 */
export async function fetchProto<T>(
    url: string,
    MessageType: ProtoDecoder<T>,
    options: ApiRequestOptions = {},
): Promise<ProtoResult<T>> {
    const {logoutOnForbidden, ...init} = options;
    const response = await captchaFetch(url, withCredentials({
        ...init,
        headers: {
            Accept: PROTO_CONTENT_TYPE,
            ...requestHeaders(init.headers),
        },
    }));
    if (!response.ok) {
        return {response, data: null};
    }
    const data = await decodeProtoResponse(response, MessageType);
    return {response, data};
}

/**
 * Send a protobuf request body and optionally decode a protobuf response.
 */
export async function sendProto<TRequest, TResponse>(
    url: string,
    method: string,
    RequestType: ProtoEncoder<TRequest> | null = null,
    requestPayload: TRequest | null = null,
    ResponseType: ProtoDecoder<TResponse> | null = null,
    options: ApiRequestOptions = {},
): Promise<ProtoResult<TResponse>> {
    const {logoutOnForbidden, ...init} = options;
    const headers: Record<string, string> = {
        Accept: PROTO_CONTENT_TYPE,
        ...requestHeaders(init.headers),
    };
    let body: Uint8Array | undefined;
    if (RequestType && requestPayload) {
        body = RequestType.encode(requestPayload).finish();
        headers['Content-Type'] = PROTO_CONTENT_TYPE;
    }
    const response = await requestWithVerification(url, {
        method,
        ...init,
        headers,
        body: body as BodyInit,
    });
    if (!response.ok || !ResponseType) {
        return {response, data: null};
    }
    const data = await decodeProtoResponse(response, ResponseType);
    return {response, data};
}

/**
 * POST a protobuf request body and optionally decode a protobuf response.
 */
export async function postProto<TRequest, TResponse>(
    url: string,
    RequestType: ProtoEncoder<TRequest> | null = null,
    requestPayload: TRequest | null = null,
    ResponseType: ProtoDecoder<TResponse> | null = null,
    options: ApiRequestOptions = {},
): Promise<ProtoResult<TResponse>> {
    return sendProto(url, 'POST', RequestType, requestPayload, ResponseType, options);
}

/**
 * PUT a protobuf request body and optionally decode a protobuf response.
 */
export async function putProto<TRequest, TResponse>(
    url: string,
    RequestType: ProtoEncoder<TRequest> | null = null,
    requestPayload: TRequest | null = null,
    ResponseType: ProtoDecoder<TResponse> | null = null,
    options: ApiRequestOptions = {},
): Promise<ProtoResult<TResponse>> {
    return sendProto(url, 'PUT', RequestType, requestPayload, ResponseType, options);
}

/**
 * DELETE with optional protobuf response.
 */
export async function deleteProto<TResponse = unknown>(
    url: string,
    ResponseType: ProtoDecoder<TResponse> | null = null,
    options: ApiRequestOptions = {},
): Promise<ProtoResult<TResponse>> {
    return sendProto(url, 'DELETE', null, null, ResponseType, options);
}
