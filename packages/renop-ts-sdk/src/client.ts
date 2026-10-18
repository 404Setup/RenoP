/*
 *    Copyright 2026 404Setup
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

import {ClientOptions, RequestOptions} from './types.js';
import {RenopAPIError, RenopMFARequiredError, RenopSecurityVerificationRequiredError} from './errors.js';
import {
    ErrorMessage,
    MFAChallengeResponse,
    type MFAChallengeResponseData,
    type ProtoCodec,
    type ProtoWireValue,
} from '@renop/proto';

const PROTO_CONTENT_TYPE = 'application/x-protobuf';

export type ProtoBodyValue = string | number | boolean | null | undefined | Uint8Array | object;

export interface ProtoEncoder<Req> {
    encode(message: Req): { finish(): Uint8Array };
}

export interface ProtoDecoder<T> {
    decode(reader: Uint8Array, length?: number): T;

    toObject?(message: T, options?: Record<string, ProtoWireValue>): T;
}

export type {ProtoCodec};

export class RenopClient {
    readonly baseURL: string;
    token?: string;
    sessionId?: string;
    securityVerification?: string;
    credentials?: RequestCredentials;
    private readonly defaultHeaders: Record<string, string>;
    private readonly customFetch: typeof globalThis.fetch;
    private readonly defaultTimeout: number;

    constructor(options: ClientOptions) {
        if (!options?.baseURL) {
            throw new Error('baseURL is required to instantiate RenopClient');
        }
        this.baseURL = options.baseURL.replace(/\/+$/, '');
        this.token = options.token;
        this.sessionId = options.sessionId;
        this.securityVerification = options.securityVerification;
        this.credentials = options.credentials;
        this.defaultHeaders = {...options.headers};
        this.customFetch = options.fetch ?? globalThis.fetch.bind(globalThis);
        this.defaultTimeout = options.timeout ?? 30000;
    }

    setToken(token?: string): void {
        this.token = token;
    }

    setSession(sessionId?: string): void {
        this.sessionId = sessionId;
    }

    setSecurityVerification(verificationId?: string): void {
        this.securityVerification = verificationId;
    }

    clearSecurityVerification(): void {
        this.securityVerification = undefined;
    }

    async requestProto<T, Req = ProtoBodyValue>(
        method: string,
        path: string,
        body?: Req | Uint8Array | null,
        reqCodec?: ProtoEncoder<Req> | null,
        respCodec?: ProtoDecoder<T> | null,
        options?: RequestOptions
    ): Promise<T> {
        const url = `${this.baseURL}/${path.replace(/^\/+/, '')}`;
        const headers: Record<string, string> = {
            Accept: PROTO_CONTENT_TYPE,
            ...this.defaultHeaders,
            ...options?.headers,
        };

        if (this.token) {
            headers.Authorization = `Bearer ${this.token}`;
        } else if (this.sessionId) {
            headers.Authorization = `Session ${this.sessionId}`;
            headers.Cookie = `renop_session=${this.sessionId}`;
        }

        const verification = options?.securityVerification ?? this.securityVerification;
        if (verification) {
            headers['X-Renop-Security-Verification'] = verification;
        }

        let requestBody: Uint8Array | undefined;
        if (body !== undefined && body !== null) {
            headers['Content-Type'] = PROTO_CONTENT_TYPE;
            if (reqCodec && typeof reqCodec.encode === 'function') {
                requestBody = reqCodec.encode(body as Req).finish();
            } else if (body instanceof Uint8Array) {
                requestBody = body;
            } else {
                throw new Error('Missing reqCodec for non-binary request payload');
            }
        }

        const timeout = options?.timeout ?? this.defaultTimeout;
        const controller = new AbortController();
        let timeoutId: ReturnType<typeof setTimeout> | undefined;
        if (timeout > 0) {
            timeoutId = setTimeout(() => controller.abort(), timeout);
        }
        if (options?.signal) {
            options.signal.addEventListener('abort', () => controller.abort(), {once: true});
        }

        try {
            const response = await this.customFetch(url, {
                method,
                headers,
                credentials: options?.credentials ?? this.credentials ?? 'same-origin',
                body: requestBody as BodyInit,
                signal: controller.signal,
            });

            if (!response.ok) {
                const errorBuf = new Uint8Array(await response.arrayBuffer());
                const headerCode = response.headers.get('X-Renop-Error-Code') || '';
                let errorMessage = response.statusText;

                if (headerCode === 'MFA_REQUIRED') {
                    let challenge: MFAChallengeResponseData | Record<string, ProtoBodyValue> | undefined;
                    try {
                        const decoded = MFAChallengeResponse.decode(errorBuf);
                        if (MFAChallengeResponse.toObject) {
                            challenge = MFAChallengeResponse.toObject(decoded, {
                                defaults: true,
                                longs: String,
                                enums: String
                            });
                        } else {
                            challenge = decoded;
                        }
                    } catch {
                        // unmarshaling challenge failed, proceed with generic error
                    }
                    throw new RenopMFARequiredError(response.status, 'Second-factor authentication (MFA) required', challenge);
                }

                if (headerCode === 'SECURITY_VERIFICATION_REQUIRED') {
                    throw new RenopSecurityVerificationRequiredError(response.status, 'Security verification required for this action');
                }

                try {
                    const decoded = ErrorMessage.decode(errorBuf);
                    if (decoded && typeof (decoded as { error?: string }).error === 'string') {
                        errorMessage = (decoded as { error: string }).error;
                    }
                } catch {
                    const text = new TextDecoder().decode(errorBuf);
                    if (text) errorMessage = text;
                }
                throw new RenopAPIError(response.status, errorMessage, headerCode);
            }

            if (respCodec && typeof respCodec.decode === 'function') {
                const responseBuf = new Uint8Array(await response.arrayBuffer());
                const decoded = respCodec.decode(responseBuf);
                if (respCodec.toObject) {
                    return respCodec.toObject(decoded, {defaults: true, longs: String, enums: String}) as T;
                }
                return decoded;
            }

            return {} as T;
        } finally {
            if (timeoutId) clearTimeout(timeoutId);
        }
    }
}
