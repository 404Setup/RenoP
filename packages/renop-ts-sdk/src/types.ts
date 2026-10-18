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

export interface ClientOptions {
    baseURL: string;
    token?: string;
    sessionId?: string;
    securityVerification?: string;
    headers?: Record<string, string>;
    fetch?: typeof globalThis.fetch;
    timeout?: number;
    credentials?: RequestCredentials;
}

export interface RequestOptions {
    headers?: Record<string, string>;
    signal?: AbortSignal;
    timeout?: number;
    securityVerification?: string;
    credentials?: RequestCredentials;
}

export type InferProto<C> = C extends {
    decode(reader: Uint8Array | { [k: string]: string | number | boolean | null | undefined | object }): infer T
} ? T : never;
