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

import {RenopClient} from './client.js';
import {InferProto, RequestOptions} from './types.js';
import {
    AccountIPBansResponse,
    type AccountIPBansResponseData,
    AccountSecurityResponse,
    BanAccountIPRequest,
    type BanAccountIPRequestData,
    EmailLoginRequest,
    LoginPublicKeyResponse,
    LoginRequest,
    MailReceipt,
    MFAChallengeResponse,
    MFAPasskeyBeginResponse,
    MFAPasskeyFinishRequest,
    MFAVerifyTOTPRequest,
    PasswordResetConfirmRequest,
    PasswordResetConfirmResponse,
    PasswordResetRequest,
    PasswordResetStatusResponse,
    SessionDetails,
    StatusOk,
    type StatusOkData,
    TOTPConfirmRequest,
    TOTPSetupResponse,
    UpdateMFASettingsRequest,
    UpdatePasswordRequest,
    UpdateUserProfileLocaleRequest,
    UserProfileLocaleResponse,
} from '@renop/proto';
import {SecurityVerificationRequest, SecurityVerificationResponse} from '@renop/proto/security';

async function encryptLoginPassword(password: string, publicKeySpkiB64: string): Promise<string> {
    const binary = atob(publicKeySpkiB64);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);

    const cryptoKey = await globalThis.crypto.subtle.importKey(
        'spki',
        bytes.buffer,
        {name: 'RSA-OAEP', hash: 'SHA-256'},
        false,
        ['encrypt']
    );

    const payload = JSON.stringify({secret: password, timestamp: Date.now()});
    const encoded = new TextEncoder().encode(payload);
    const ciphertext = await globalThis.crypto.subtle.encrypt(
        {name: 'RSA-OAEP'},
        cryptoKey,
        encoded
    );

    const cipherBytes = new Uint8Array(ciphertext);
    let cipherBinary = '';
    for (let i = 0; i < cipherBytes.byteLength; i++) {
        cipherBinary += String.fromCharCode(cipherBytes[i]);
    }
    return btoa(cipherBinary);
}

export class AuthModule {
    constructor(private readonly client: RenopClient) {
    }

    /**
     * Authenticate with a username and password. Automatically attempts RSA-OAEP password encryption
     * with the server's public key, falling back to plaintext transmission if encryption is unavailable.
     */
    async login(
        username: string,
        secret: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof SessionDetails>> {
        try {
            return await this.loginWithEncryption(username, secret, options);
        } catch {
            // Fallback to direct plaintext login
            const payload = {name: username, secret};
            const details = await this.client.requestProto(
                'POST',
                '/api/auth/login',
                payload,
                LoginRequest,
                SessionDetails,
                options
            );
            if (details?.session_token) {
                this.client.setSession(details.session_token);
            }
            return details;
        }
    }

    /**
     * Securely sign in by fetching the server's public key, encrypting the password with RSA-OAEP SHA-256,
     * and submitting the encrypted credential.
     */
    async loginWithEncryption(
        username: string,
        secret: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof SessionDetails>> {
        const pk = await this.getLoginPublicKey(options);
        if (!pk?.public_key) {
            throw new Error('Server returned empty login public key');
        }
        const encryptedSecret = await encryptLoginPassword(secret, pk.public_key);
        const payload = {name: username, encrypted_secret: encryptedSecret};
        const details = await this.client.requestProto(
            'POST',
            '/api/auth/login',
            payload,
            LoginRequest,
            SessionDetails,
            options
        );
        if (details?.session_token) {
            this.client.setSession(details.session_token);
        }
        return details;
    }

    /**
     * Retrieve the server's RSA public key for encrypted credential exchange.
     */
    async getLoginPublicKey(
        options?: RequestOptions
    ): Promise<InferProto<typeof LoginPublicKeyResponse>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/login/public-key',
            null,
            null,
            LoginPublicKeyResponse,
            options
        );
    }

    /**
     * Retrieve the active MFA challenge for the current login attempt.
     */
    async getMFAChallenge(
        options?: RequestOptions
    ): Promise<InferProto<typeof MFAChallengeResponse>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/mfa',
            null,
            null,
            MFAChallengeResponse,
            options
        );
    }

    /**
     * Verify a 6-digit TOTP code to complete second-factor authentication.
     */
    async verifyMFATOTP(
        code: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof SessionDetails>> {
        const details = await this.client.requestProto(
            'POST',
            '/api/auth/mfa/totp',
            {code},
            MFAVerifyTOTPRequest,
            SessionDetails,
            options
        );
        if (details?.session_token) {
            this.client.setSession(details.session_token);
        }
        return details;
    }

    /**
     * Cancel the active MFA login challenge.
     */
    async cancelMFAChallenge(options?: RequestOptions): Promise<void> {
        await this.client.requestProto('DELETE', '/api/auth/mfa', null, null, null, options);
    }

    /**
     * Initiate a Passkey second-factor assertion.
     */
    async beginMFAPasskey(
        options?: RequestOptions
    ): Promise<InferProto<typeof MFAPasskeyBeginResponse>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/mfa/passkey/begin',
            null,
            null,
            MFAPasskeyBeginResponse,
            options
        );
    }

    /**
     * Complete a Passkey second-factor challenge using the authenticator assertion.
     */
    async finishMFAPasskey(
        credential: Uint8Array | string,
        options?: RequestOptions
    ): Promise<InferProto<typeof SessionDetails>> {
        const credentialBytes = typeof credential === 'string'
            ? new TextEncoder().encode(credential)
            : credential;
        const details = await this.client.requestProto(
            'POST',
            '/api/auth/mfa/passkey/finish',
            {credential: credentialBytes},
            MFAPasskeyFinishRequest,
            SessionDetails,
            options
        );
        if (details?.session_token) {
            this.client.setSession(details.session_token);
        }
        return details;
    }

    /**
     * Retrieve private account security and MFA configuration.
     */
    async getProfileSecurity(
        options?: RequestOptions
    ): Promise<InferProto<typeof AccountSecurityResponse>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/profile/security',
            null,
            null,
            AccountSecurityResponse,
            options
        );
    }

    /**
     * Update multi-factor authentication settings.
     */
    async updateMFASettings(
        req: { totp_enabled?: boolean; passkey_second_factor?: boolean },
        options?: RequestOptions
    ): Promise<InferProto<typeof AccountSecurityResponse>> {
        return this.client.requestProto(
            'PUT',
            '/api/auth/profile/mfa',
            req,
            UpdateMFASettingsRequest,
            AccountSecurityResponse,
            options
        );
    }

    /**
     * Initiate new TOTP authenticator setup.
     */
    async beginTOTPSetup(
        options?: RequestOptions
    ): Promise<InferProto<typeof TOTPSetupResponse>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/mfa/totp/begin',
            null,
            null,
            TOTPSetupResponse,
            options
        );
    }

    /**
     * Confirm and activate a newly configured TOTP authenticator.
     */
    async confirmTOTPSetup(
        id: string,
        code: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof AccountSecurityResponse>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/mfa/totp/confirm',
            {id, code},
            TOTPConfirmRequest,
            AccountSecurityResponse,
            options
        );
    }

    /**
     * Change account password.
     */
    async updatePassword(
        req: { old_password?: string; new_password?: string },
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/password',
            req,
            UpdatePasswordRequest,
            StatusOk,
            options
        );
    }

    /**
     * Complete step-up security verification to unlock a sensitive action.
     */
    async verifySecurityMutation(
        req: {
            factor: string;
            totp_code?: string;
            challenge_id?: string;
            method: string;
            path: string;
            request_body?: Uint8Array
        },
        options?: RequestOptions
    ): Promise<InferProto<typeof SecurityVerificationResponse>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/profile/security/verify',
            req,
            SecurityVerificationRequest,
            SecurityVerificationResponse,
            options
        );
    }

    /**
     * Retrieve the user's preferred locale.
     */
    async getProfileLocale(
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileLocaleResponse>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/profile/locale',
            null,
            null,
            UserProfileLocaleResponse,
            options
        );
    }

    /**
     * Update the user's preferred locale.
     */
    async updateProfileLocale(
        locale: string,
        userId: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof UserProfileLocaleResponse>> {
        return this.client.requestProto(
            'PUT',
            '/api/auth/profile/locale',
            {locale, user_id: userId},
            UpdateUserProfileLocaleRequest,
            UserProfileLocaleResponse,
            options
        );
    }

    /**
     * Request a one-time login challenge via email.
     */
    async emailLoginChallenge(
        email: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof StatusOk>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/login/email/challenge',
            {email},
            EmailLoginRequest,
            StatusOk,
            options
        );
    }

    /**
     * Retrieve details of the current authenticated session.
     */
    async getMe(options?: RequestOptions): Promise<InferProto<typeof SessionDetails>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/me',
            null,
            null,
            SessionDetails,
            options
        );
    }

    /**
     * Log out and invalidate the current session.
     */
    async logout(options?: RequestOptions): Promise<InferProto<typeof StatusOk>> {
        const res = await this.client.requestProto(
            'POST',
            '/api/auth/logout',
            null,
            null,
            StatusOk,
            options
        );
        this.client.setSession(undefined);
        return res;
    }

    /**
     * Check whether password recovery via email is currently enabled.
     */
    async getPasswordResetStatus(
        options?: RequestOptions
    ): Promise<InferProto<typeof PasswordResetStatusResponse>> {
        return this.client.requestProto(
            'GET',
            '/api/auth/password-reset/status',
            null,
            null,
            PasswordResetStatusResponse,
            options
        );
    }

    /**
     * Request a password reset code sent to the registered email address.
     */
    async requestPasswordReset(
        email: string,
        options?: RequestOptions
    ): Promise<InferProto<typeof MailReceipt>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/password-reset/request',
            {email},
            PasswordResetRequest,
            MailReceipt,
            options
        );
    }

    /**
     * Confirm password reset with the emailed code and a new password.
     */
    async confirmPasswordReset(
        req: { email: string; code: string; new_password: string },
        options?: RequestOptions
    ): Promise<InferProto<typeof PasswordResetConfirmResponse>> {
        return this.client.requestProto(
            'POST',
            '/api/auth/password-reset/confirm',
            req,
            PasswordResetConfirmRequest,
            PasswordResetConfirmResponse,
            options
        );
    }

    /**
     * List IP addresses banned on the caller's account.
     */
    async listAccountIPBans(
        options?: RequestOptions
    ): Promise<AccountIPBansResponseData> {
        return this.client.requestProto<AccountIPBansResponseData>(
            'GET',
            '/api/auth/profile/ip-bans',
            null,
            null,
            AccountIPBansResponse,
            options
        );
    }

    /**
     * Ban a login IP address for the caller's account.
     */
    async banAccountIP(
        ip: string,
        username?: string,
        options?: RequestOptions
    ): Promise<StatusOkData> {
        const req: BanAccountIPRequestData = {ip, username: username || ''};
        return this.client.requestProto<StatusOkData, BanAccountIPRequestData>(
            'POST',
            '/api/auth/profile/ip-bans',
            req,
            BanAccountIPRequest,
            StatusOk,
            options
        );
    }

    /**
     * Unban a login IP address for the caller's account.
     */
    async unbanAccountIP(
        ip: string,
        options?: RequestOptions
    ): Promise<StatusOkData> {
        const params = new URLSearchParams({ip});
        return this.client.requestProto<StatusOkData>(
            'DELETE',
            `/api/auth/profile/ip-bans?${params.toString()}`,
            null,
            null,
            StatusOk,
            options
        );
    }

}
