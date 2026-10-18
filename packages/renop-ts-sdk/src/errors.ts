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

import {MFAChallengeResponse} from '@renop/proto';
import {InferProto} from './types.js';

export class RenopAPIError extends Error {
    readonly status: number;
    readonly code: string;
    readonly rawMessage: string;

    constructor(status: number, message: string, code: string = '') {
        super(code ? `[${status}] (${code}) ${message}` : `[${status}] ${message}`);
        this.name = 'RenopAPIError';
        this.status = status;
        this.code = code;
        this.rawMessage = message;
        Object.setPrototypeOf(this, new.target.prototype);
    }
}

export class RenopMFARequiredError extends RenopAPIError {
    readonly challenge?: InferProto<typeof MFAChallengeResponse>;

    constructor(status: number, message: string, challenge?: InferProto<typeof MFAChallengeResponse>) {
        super(status, message, 'MFA_REQUIRED');
        this.name = 'RenopMFARequiredError';
        this.challenge = challenge;
        Object.setPrototypeOf(this, new.target.prototype);
    }
}

export class RenopSecurityVerificationRequiredError extends RenopAPIError {
    constructor(status: number, message: string = 'Security verification is required') {
        super(status, message, 'SECURITY_VERIFICATION_REQUIRED');
        this.name = 'RenopSecurityVerificationRequiredError';
        Object.setPrototypeOf(this, new.target.prototype);
    }
}
