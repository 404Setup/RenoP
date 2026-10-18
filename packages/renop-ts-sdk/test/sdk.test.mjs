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

import test from 'node:test';
import assert from 'node:assert/strict';
import {
    createRenopSDK,
    RenopAPIError,
    RenopMFARequiredError,
    RenopSDK,
    RenopSecurityVerificationRequiredError,
} from '../dist/index.js';
import {
    AccountBanResponse,
    AccountBanStatus,
    AccountIPBansResponse,
    AccountRetirementStatus,
    AuditLogList,
    DownloadStatisticsPage,
    ErrorMessage,
    GpgKeyList,
    GpgReleaseList,
    InstanceStatus,
    LoginPublicKeyResponse,
    LoginRequest,
    MailReceipt,
    MFAChallengeResponse,
    MFAVerifyTOTPRequest,
    PasswordResetConfirmResponse,
    PasswordResetStatusResponse,
    PublicationQuotaConfig,
    PublicationQuotaStatus,
    RegistrationConfig,
    ResourceLockDto,
    ReviewFileListResponse,
    ReviewMessageDto,
    ReviewMessageListResponse,
    ReviewTaskDto,
    ReviewTaskListResponse,
    SessionDetails,
    StatusOk,
    SuperTeamConfig,
    SuperTeamDetailsResponse,
    SuperTeamEligibleResponse,
    SuperTeamLimitStatus,
    SuperTeamListResponse,
    SuperTeamResourcesResponse,
    SuperTeamUserSearchResponse,
    UserMessageList,
    UserPackageMembershipsResponse,
    UserProfileDto,
    UserSearchResponse,
    UserSuperTeamsResponse,
} from '@renop/proto';

test('RenopSDK initializes options and default modules', () => {
    assert.throws(() => new RenopSDK({}), /baseURL is required/);

    const sdk = createRenopSDK({
        baseURL: 'https://renop.test/api/',
        token: 'my-token',
        sessionId: 'my-session',
        securityVerification: 'sec-proof-1',
        headers: {'X-Custom-Client': 'unit-test'},
    });

    assert.equal(sdk.baseURL, 'https://renop.test/api');
    assert.equal(sdk.token, 'my-token');
    assert.equal(sdk.sessionId, 'my-session');
    assert.equal(sdk.securityVerification, 'sec-proof-1');
    assert.ok(sdk.auth);
    assert.ok(sdk.messages);
    assert.ok(sdk.repos);
    assert.ok(sdk.tokens);
    assert.ok(sdk.traffic);
    assert.ok(sdk.system);
    assert.ok(sdk.users);
});

test('RenopSDK performs protobuf requests and handles binary responses', async () => {
    const customFetch = async (url, init) => {
        assert.equal(init.headers.Accept, 'application/x-protobuf');
        assert.equal(init.headers.Authorization, 'Bearer api-secret-123');

        if (url.endsWith('/api/auth/me')) {
            const payload = SessionDetails.encode({
                user_id: 'user-42',
                session_token: 'session-token-abc',
            }).finish();

            return new Response(payload, {
                status: 200,
                headers: {'Content-Type': 'application/x-protobuf'},
            });
        }

        if (url.includes('/api/messages')) {
            const payload = UserMessageList.encode({
                messages: [{id: 'm-1', title: 'Hello', body: 'World'}],
                unread_count: 5,
            }).finish();

            return new Response(payload, {
                status: 200,
                headers: {'Content-Type': 'application/x-protobuf'},
            });
        }

        if (url.endsWith('/api/error')) {
            const payload = ErrorMessage.encode({
                error: 'Forbidden access to resource',
            }).finish();

            return new Response(payload, {
                status: 403,
                headers: {
                    'Content-Type': 'application/x-protobuf',
                    'X-Renop-Error-Code': 'IP_BANNED',
                },
            });
        }

        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        token: 'api-secret-123',
        fetch: customFetch,
    });

    // Test getMe
    const me = await sdk.auth.getMe();
    assert.equal(me.user_id, 'user-42');
    assert.equal(me.session_token, 'session-token-abc');

    // Test messages list
    const list = await sdk.messages.list(10, 'cursor-abc');
    assert.equal(list.messages.length, 1);
    assert.equal(list.messages[0].id, 'm-1');
    assert.equal(list.unread_count, 5);

    // Test error handling
    await assert.rejects(
        async () => {
            await sdk.requestProto('GET', '/api/error', null, null, StatusOk);
        },
        (err) => {
            assert.ok(err instanceof RenopAPIError);
            assert.equal(err.status, 403);
            assert.equal(err.code, 'IP_BANNED');
            assert.match(err.message, /Forbidden access to resource/);
            return true;
        }
    );
});

test('RenopSDK handles MFA_REQUIRED error with challenge payload', async () => {
    const customFetch = async (url, init) => {
        if (url.endsWith('/api/auth/login')) {
            const mfaPayload = MFAChallengeResponse.encode({
                totp: true,
                passkey: true,
                expires_at: 1700000000,
            }).finish();

            return new Response(mfaPayload, {
                status: 401,
                headers: {
                    'Content-Type': 'application/x-protobuf',
                    'X-Renop-Error-Code': 'MFA_REQUIRED',
                },
            });
        }
        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    await assert.rejects(
        async () => {
            await sdk.auth.login('user1', 'plainpassword');
        },
        (err) => {
            assert.ok(err instanceof RenopMFARequiredError);
            assert.equal(err.status, 401);
            assert.equal(err.code, 'MFA_REQUIRED');
            assert.ok(err.challenge);
            assert.equal(err.challenge.totp, true);
            assert.equal(err.challenge.passkey, true);
            return true;
        }
    );
});

test('RenopSDK handles SECURITY_VERIFICATION_REQUIRED and transmits header', async () => {
    let sawVerificationHeader = '';
    const customFetch = async (url, init) => {
        sawVerificationHeader = init.headers['X-Renop-Security-Verification'] || '';
        if (!sawVerificationHeader) {
            return new Response(new Uint8Array(0), {
                status: 403,
                headers: {
                    'Content-Type': 'application/x-protobuf',
                    'X-Renop-Error-Code': 'SECURITY_VERIFICATION_REQUIRED',
                },
            });
        }
        return new Response(StatusOk.encode({status: 'ok'}).finish(), {
            status: 200,
            headers: {'Content-Type': 'application/x-protobuf'},
        });
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    // Initial call fails with security verification required
    await assert.rejects(
        async () => {
            await sdk.requestProto('POST', '/api/sensitive', null, null, StatusOk);
        },
        (err) => {
            assert.ok(err instanceof RenopSecurityVerificationRequiredError);
            assert.equal(err.status, 403);
            assert.equal(err.code, 'SECURITY_VERIFICATION_REQUIRED');
            return true;
        }
    );

    // Set verification proof and succeed
    sdk.setSecurityVerification('proof-abc-123');
    const res = await sdk.requestProto('POST', '/api/sensitive', null, null, StatusOk);
    assert.equal(res.status, 'ok');
    assert.equal(sawVerificationHeader, 'proof-abc-123');

    sdk.clearSecurityVerification();
    assert.equal(sdk.securityVerification, undefined);
});

test('RenopSDK loginWithEncryption encrypts credentials via RSA-OAEP', async () => {
    const keyPair = await globalThis.crypto.subtle.generateKey(
        {
            name: 'RSA-OAEP',
            modulusLength: 2048,
            publicExponent: new Uint8Array([1, 0, 1]),
            hash: 'SHA-256',
        },
        true,
        ['encrypt', 'decrypt']
    );

    const spkiBytes = await globalThis.crypto.subtle.exportKey('spki', keyPair.publicKey);
    const spkiB64 = Buffer.from(spkiBytes).toString('base64');

    let decryptedSecret = '';
    const customFetch = async (url, init) => {
        if (url.endsWith('/api/auth/login/public-key')) {
            const pubResp = LoginPublicKeyResponse.encode({
                public_key: spkiB64,
            }).finish();
            return new Response(pubResp, {
                status: 200,
                headers: {'Content-Type': 'application/x-protobuf'},
            });
        }

        if (url.endsWith('/api/auth/login')) {
            const decodedReq = LoginRequest.decode(new Uint8Array(init.body));
            assert.equal(decodedReq.name, 'alice');
            assert.ok(decodedReq.encrypted_secret);

            const cipherBytes = Buffer.from(decodedReq.encrypted_secret, 'base64');
            const decryptedBuf = await globalThis.crypto.subtle.decrypt(
                {name: 'RSA-OAEP'},
                keyPair.privateKey,
                cipherBytes
            );
            const parsed = JSON.parse(new TextDecoder().decode(decryptedBuf));
            decryptedSecret = parsed.secret;

            const session = SessionDetails.encode({
                user_id: 'alice-id',
                session_token: 'alice-session-token',
            }).finish();
            return new Response(session, {
                status: 200,
                headers: {'Content-Type': 'application/x-protobuf'},
            });
        }

        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    const details = await sdk.auth.loginWithEncryption('alice', 'super-secret-password-123');
    assert.equal(details.user_id, 'alice-id');
    assert.equal(sdk.sessionId, 'alice-session-token');
    assert.equal(decryptedSecret, 'super-secret-password-123');
});

test('RenopSDK verifyMFATOTP submits code and updates session', async () => {
    const customFetch = async (url, init) => {
        if (url.endsWith('/api/auth/mfa/totp')) {
            const req = MFAVerifyTOTPRequest.decode(new Uint8Array(init.body));
            assert.equal(req.code, '654321');

            const session = SessionDetails.encode({
                user_id: 'user-mfa',
                session_token: 'mfa-verified-session',
            }).finish();
            return new Response(session, {
                status: 200,
                headers: {'Content-Type': 'application/x-protobuf'},
            });
        }
        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    const session = await sdk.auth.verifyMFATOTP('654321');
    assert.equal(session.user_id, 'user-mfa');
    assert.equal(sdk.sessionId, 'mfa-verified-session');
});

test('RenopSDK system and users modules operate correctly', async () => {
    const customFetch = async (url, init) => {
        if (url.endsWith('/api/status/instance')) {
            return new Response(
                InstanceStatus.encode({
                    version: '1.2.3',
                    os: 'linux',
                    architecture: 'amd64',
                    development: false,
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/settings/registration')) {
            return new Response(
                RegistrationConfig.encode({
                    enabled: true,
                    ip_limit: 10,
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/auth/profile')) {
            return new Response(
                UserProfileDto.encode({
                    user_id: 'user-self',
                    username: 'admin',
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.includes('/api/messages/admin/users')) {
            return new Response(
                UserSearchResponse.encode({
                    users: ['search-user-1', 'search-user-2'],
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    const status = await sdk.system.getInstanceStatus();
    assert.equal(status.version, '1.2.3');
    assert.equal(status.os, 'linux');

    const reg = await sdk.system.getRegistrationSettings();
    assert.equal(reg.enabled, true);
    assert.equal(Number(reg.ip_limit), 10);

    const profile = await sdk.users.getOwnProfile();
    assert.equal(profile.username, 'admin');

    const users = await sdk.users.searchUsers('sea');
    assert.equal(users.users.length, 2);
    assert.equal(users.users[0], 'search-user-1');
});

test('RenopSDK performs publication-quota, statistics, and password-reset methods', async () => {
    const customFetch = async (url, init) => {
        assert.equal(init.headers.Accept, 'application/x-protobuf');

        if (url.endsWith('/api/publication-quota')) {
            return new Response(
                PublicationQuotaStatus.encode({
                    byte_limit: 1048576,
                    bytes_used: 524288,
                    owner_type: 'user',
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.includes('/api/publication-quota/users/alice')) {
            if (init.method === 'PUT') {
                return new Response(
                    PublicationQuotaStatus.encode({
                        byte_limit: 4194304,
                        owner_type: 'user',
                    }).finish(),
                    {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
                );
            }
            return new Response(
                PublicationQuotaStatus.encode({
                    byte_limit: 2097152,
                    owner_type: 'user',
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.includes('/api/publication-quota/super-teams/alpha')) {
            return new Response(
                PublicationQuotaStatus.encode({
                    byte_limit: 5242880,
                    owner_type: 'super_team',
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.includes('/api/statistics')) {
            return new Response(
                DownloadStatisticsPage.encode({
                    total: 100,
                    limit: 20,
                    records: [{repository: 'repo-1', package: 'pkg-1', count: 42}],
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/auth/password-reset/status')) {
            return new Response(
                PasswordResetStatusResponse.encode({enabled: true}).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/auth/password-reset/request')) {
            return new Response(
                MailReceipt.encode({id: 'job-abc', ticket: 'ticket-xyz', status: 'queued'}).finish(),
                {status: 202, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/auth/password-reset/confirm')) {
            return new Response(
                PasswordResetConfirmResponse.encode({status: 'ok', username: 'alice'}).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/settings/super-teams')) {
            return new Response(
                SuperTeamConfig.encode({create_limit: 15, join_limit: 25}).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/settings/publication-quota')) {
            return new Response(
                PublicationQuotaConfig.encode({byte_limit: 1048576, period: 'lifetime'}).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    // Quota
    const quota = await sdk.quota.getOwn();
    assert.equal(Number(quota.byte_limit), 1048576);

    const userQuota = await sdk.quota.getUser('alice');
    assert.equal(Number(userQuota.byte_limit), 2097152);

    const updatedUserQuota = await sdk.quota.setUser('alice', {byte_limit: 4194304});
    assert.equal(Number(updatedUserQuota.byte_limit), 4194304);

    const teamQuota = await sdk.quota.getSuperTeam('alpha');
    assert.equal(Number(teamQuota.byte_limit), 5242880);

    const quotaSettings = await sdk.quota.getSettings();
    assert.equal(Number(quotaSettings.byte_limit), 1048576);

    // Statistics
    const stats = await sdk.statistics.get(1, 20);
    assert.equal(stats.total, 100);
    assert.equal(stats.records.length, 1);
    assert.equal(stats.records[0].package, 'pkg-1');

    // Password reset
    const pwStatus = await sdk.auth.getPasswordResetStatus();
    assert.equal(pwStatus.enabled, true);

    const receipt = await sdk.auth.requestPasswordReset('alice@example.com');
    assert.equal(receipt.id, 'job-abc');
    assert.equal(receipt.ticket, 'ticket-xyz');

    const confirm = await sdk.auth.confirmPasswordReset({
        email: 'alice@example.com',
        code: '123456',
        new_password: 'new-secure-pass',
    });
    assert.equal(confirm.status, 'ok');
    assert.equal(confirm.username, 'alice');

    // Super teams
    const teamCfg = await sdk.system.getSuperTeamSettings();
    assert.equal(teamCfg.create_limit, 15);
    assert.equal(teamCfg.join_limit, 25);
});

test('RenopSDK performs account ban, retention, IP ban, and super team operations', async () => {
    const customFetch = async (url, init) => {
        if (url.endsWith('/api/users/bob/ban')) {
            if (init.method === 'GET') {
                return new Response(
                    AccountBanStatus.encode({
                        ban: {reason: 'Violation of rules', reason_code: 'spam'},
                        ip_count: 2,
                        protected_role: false,
                    }).finish(),
                    {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
                );
            }
            if (init.method === 'PUT') {
                return new Response(
                    AccountBanResponse.encode({
                        ban: {reason: 'Violation of rules', reason_code: 'spam'},
                    }).finish(),
                    {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
                );
            }
            if (init.method === 'DELETE') {
                return new Response(null, {status: 204});
            }
        }

        if (url.endsWith('/api/users/bob/retention')) {
            return new Response(
                AccountRetirementStatus.encode({
                    username: 'bob',
                    deleted_at: 100000,
                    email_release_at: 200000,
                    audit_purge_at: 300000,
                }).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        if (url.endsWith('/api/users/bob/retention/email') || url.endsWith('/api/users/bob/retention/audit')) {
            return new Response(null, {status: 204});
        }

        if (url.includes('/api/auth/profile/ip-bans')) {
            if (init.method === 'GET') {
                return new Response(
                    AccountIPBansResponse.encode({ips: ['192.168.1.1', '10.0.0.1']}).finish(),
                    {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
                );
            }
            if (init.method === 'POST') {
                return new Response(
                    StatusOk.encode({status: 'ok'}).finish(),
                    {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
                );
            }
            if (init.method === 'DELETE') {
                return new Response(
                    StatusOk.encode({status: 'ok'}).finish(),
                    {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
                );
            }
        }

        if (url.endsWith('/api/settings/super-teams') && init.method === 'PUT') {
            return new Response(
                SuperTeamConfig.encode({create_limit: 20, join_limit: 30}).finish(),
                {status: 200, headers: {'Content-Type': 'application/x-protobuf'}}
            );
        }

        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    // Ban
    const banStatus = await sdk.users.getAccountBanStatus('bob');
    assert.equal(banStatus.ban.reason, 'Violation of rules');
    assert.equal(banStatus.ip_count, 2);

    const banResp = await sdk.users.setAccountBan('bob', {reason: 'Violation of rules', reason_code: 'spam'});
    assert.equal(banResp.ban.reason_code, 'spam');

    await sdk.users.liftAccountBan('bob');

    // Retention
    const retention = await sdk.users.getAccountRetention('bob');
    assert.equal(retention.username, 'bob');
    assert.equal(Number(retention.deleted_at), 100000);

    await sdk.users.releaseAccountEmail('bob');
    await sdk.users.purgeAccountAudit('bob');

    // IP bans
    const ipBans = await sdk.auth.listAccountIPBans();
    assert.equal(ipBans.ips.length, 2);
    assert.equal(ipBans.ips[0], '192.168.1.1');

    const banIP = await sdk.auth.banAccountIP('10.0.0.2', 'bob');
    assert.equal(banIP.status, 'ok');

    const unbanIP = await sdk.auth.unbanAccountIP('10.0.0.2');
    assert.equal(unbanIP.status, 'ok');

    // Super teams update
    const updatedSuperTeams = await sdk.system.updateSuperTeamSettings({create_limit: 20, join_limit: 30});
    assert.equal(updatedSuperTeams.create_limit, 20);
    assert.equal(updatedSuperTeams.join_limit, 30);
});

test('RenopSDK superTeams module performs super team operations', async () => {
    const customFetch = async (url, init = {}) => {
        const protoHeaders = {'Content-Type': 'application/x-protobuf'};

        if (url.includes('/api/super-teams?limit=20&offset=0')) {
            return new Response(
                SuperTeamListResponse.encode({
                    teams: [{prefix: 'core-team', name: 'Core Team', role_level: 4}],
                    total: 1,
                    limit: 20,
                    offset: 0,
                    administrator: true,
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.endsWith('/api/super-teams/limits')) {
            return new Response(
                SuperTeamLimitStatus.encode({
                    create_limit: 10,
                    join_limit: 20,
                    created_count: 2,
                    joined_count: 5,
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.includes('/api/super-teams/eligible')) {
            return new Response(
                SuperTeamEligibleResponse.encode({
                    teams: [{prefix: 'core-team', name: 'Core Team', role_level: 4, member_count: 3}],
                    total: 1,
                    limit: 100,
                    offset: 0,
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.includes('/api/super-teams/core-team/users/search')) {
            return new Response(
                SuperTeamUserSearchResponse.encode({
                    users: ['alice', 'bobby'],
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.endsWith('/api/super-teams') && init.method === 'POST') {
            return new Response(
                SuperTeamDetailsResponse.encode({
                    team: {prefix: 'new-team', name: 'New Team', role_level: 4},
                    members: [{username: 'alice', level: 4, visible: true}],
                    administrator: true,
                    moderator: true,
                }).finish(),
                {status: 201, headers: protoHeaders}
            );
        }

        if (url.endsWith('/api/super-teams/core-team?manage=true')) {
            return new Response(
                SuperTeamDetailsResponse.encode({
                    team: {prefix: 'core-team', name: 'Core Team', role_level: 4},
                    members: [{username: 'alice', level: 4, visible: true}],
                    administrator: true,
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.includes('/api/super-teams/core-team/resources?format=cargo')) {
            return new Response(
                SuperTeamResourcesResponse.encode({
                    resources: [{format: 'cargo', repository: 'cargo-public', name: 'my-crate'}],
                    total: 1,
                    limit: 20,
                    offset: 0,
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.endsWith('/api/super-teams/core-team/locks') && init.method === 'POST') {
            return new Response(
                ResourceLockDto.encode({
                    format: 'cargo',
                    repository: 'cargo-public',
                    name: 'my-crate',
                    version: '1.0.0',
                    mode: 'RESERVED',
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.includes('/api/users/alice/super-teams')) {
            return new Response(
                UserSuperTeamsResponse.encode({
                    teams: [{prefix: 'core-team', name: 'Core Team', level: 4, visible: true}],
                    total: 1,
                    limit: 12,
                    offset: 0,
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        if (url.includes('/api/users/alice/memberships?format=cargo')) {
            return new Response(
                UserPackageMembershipsResponse.encode({
                    memberships: [{format: 'cargo', repository: 'cargo-public', name: 'my-crate', permission_level: 4}],
                }).finish(),
                {status: 200, headers: protoHeaders}
            );
        }

        return new Response(null, {status: 404});
    };

    const sdk = new RenopSDK({
        baseURL: 'https://renop.test',
        fetch: customFetch,
    });

    const list = await sdk.superTeams.listTeams();
    assert.equal(list.teams.length, 1);
    assert.equal(list.teams[0].prefix, 'core-team');

    const limits = await sdk.superTeams.getLimits();
    assert.equal(limits.create_limit, 10);
    assert.equal(limits.created_count, 2);

    const eligible = await sdk.superTeams.listEligible();
    assert.equal(eligible.teams.length, 1);

    const search = await sdk.superTeams.searchUsers('core-team', 'ali');
    assert.deepEqual(search.users, ['alice', 'bobby']);

    const created = await sdk.superTeams.createTeam({prefix: 'new-team', name: 'New Team'});
    assert.equal(created.team.prefix, 'new-team');

    const team = await sdk.superTeams.getTeam('core-team', true);
    assert.equal(team.team.prefix, 'core-team');

    const resources = await sdk.superTeams.listResources('core-team', 'cargo');
    assert.equal(resources.resources.length, 1);
    assert.equal(resources.resources[0].name, 'my-crate');

    const lock = await sdk.superTeams.acquireLock('core-team', {name: 'my-crate', version: '1.0.0', mode: 'RESERVED'});
    assert.equal(lock.name, 'my-crate');

    const userTeams = await sdk.superTeams.getUserSuperTeams('alice');
    assert.equal(userTeams.teams.length, 1);
    assert.equal(userTeams.teams[0].prefix, 'core-team');

    const userMemberships = await sdk.superTeams.getUserPackageMemberships('alice', 'cargo');
    assert.equal(userMemberships.memberships.length, 1);
    assert.equal(userMemberships.memberships[0].name, 'my-crate');
    assert.equal(userMemberships.memberships[0].permission_level, 4);
});

test('TicketsModule sends protobuf requests and decodes ticket and review endpoints', async () => {
    const routes = new Map();
    routes.set('GET /api/tickets?view=requested&status=open', {
        status: 200,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskListResponse.encode({
            tasks: [{id: 'task-1', title: 'Issue 1', status: 'open'}],
            total: 1,
            limit: 20,
            offset: 0,
        }).finish(),
    });
    routes.set('GET /api/tickets/task-1', {
        status: 200,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskDto.encode({id: 'task-1', title: 'Issue 1', status: 'open'}).finish(),
    });
    routes.set('POST /api/tickets', {
        status: 201,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskDto.encode({id: 'task-2', title: 'New Ticket', kind: 'feedback'}).finish(),
    });
    routes.set('POST /api/tickets/task-1/action', {
        status: 200,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskDto.encode({id: 'task-1', assignee: 'moderator1'}).finish(),
    });
    routes.set('POST /api/tickets/task-1/close', {
        status: 200,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskDto.encode({id: 'task-1', status: 'closed', outcome: 'resolved'}).finish(),
    });
    routes.set('DELETE /api/tickets/task-1', {
        status: 200,
        headers: {'content-type': 'application/json'},
        body: JSON.stringify({ok: true}),
    });
    routes.set('POST /api/tickets/super-team-transfers', {
        status: 201,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskDto.encode({id: 'task-3', kind: 'transfer'}).finish(),
    });
    routes.set('POST /api/tickets/maven-restorations', {
        status: 201,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskDto.encode({id: 'task-4', kind: 'maven_restore'}).finish(),
    });
    routes.set('POST /api/tickets/task-1/decision', {
        status: 200,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewTaskDto.encode({id: 'task-1', status: 'approved'}).finish(),
    });
    routes.set('GET /api/tickets/task-1/files', {
        status: 200,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewFileListResponse.encode({
            task_id: 'task-1',
            files: [{id: 'f-1', name: 'package.tgz', size: 1024}],
            total: 1,
        }).finish(),
    });
    routes.set('GET /api/tickets/task-1/messages?limit=10', {
        status: 200,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewMessageListResponse.encode({
            messages: [{id: 'm-1', body: 'Hello', author_name: 'alice'}],
        }).finish(),
    });
    routes.set('POST /api/tickets/task-1/messages', {
        status: 201,
        headers: {'content-type': 'application/x-protobuf'},
        body: ReviewMessageDto.encode({id: 'm-2', body: 'Reply', author_name: 'bob'}).finish(),
    });

    const fetch = async (url, init) => {
        const key = `${init?.method ?? 'GET'} ${url.replace('https://renop.test', '')}`;
        const matched = routes.get(key);
        assert.ok(matched, `Unexpected mock request: ${key}`);
        return {
            ok: matched.status >= 200 && matched.status < 300,
            status: matched.status,
            headers: new Headers(matched.headers),
            arrayBuffer: async () => matched.body.buffer.slice(matched.body.byteOffset, matched.body.byteOffset + matched.body.byteLength),
            text: async () => typeof matched.body === 'string' ? matched.body : new TextDecoder().decode(matched.body),
            json: async () => typeof matched.body === 'string' ? JSON.parse(matched.body) : JSON.parse(new TextDecoder().decode(matched.body)),
        };
    };

    const sdk = createRenopSDK({baseURL: 'https://renop.test', fetch});

    const list = await sdk.tickets.listTickets({view: 'requested', status: 'open'});
    assert.equal(list.tasks.length, 1);
    assert.equal(list.tasks[0].id, 'task-1');

    const ticket = await sdk.tickets.getTicket('task-1');
    assert.equal(ticket.id, 'task-1');

    const created = await sdk.tickets.createTicket({title: 'New Ticket', kind: 'feedback'});
    assert.equal(created.id, 'task-2');

    const transitioned = await sdk.tickets.transitionTicket('task-1', {action: 'claim'});
    assert.equal(transitioned.assignee, 'moderator1');

    const closed = await sdk.tickets.closeTicket('task-1', {action: 'close', outcome: 'resolved'});
    assert.equal(closed.status, 'closed');

    await sdk.tickets.cancelTicket('task-1');

    const transfer = await sdk.tickets.requestSuperTeamTransfer({
        resource_type: 'cargo',
        repository: 'cargo',
        resource_key: 'crate'
    });
    assert.equal(transfer.kind, 'transfer');

    const restore = await sdk.tickets.requestMavenRestoration({
        resource_type: 'maven_artifact',
        repository: 'releases',
        resource_key: 'com.restore:demo'
    });
    assert.equal(restore.kind, 'maven_restore');

    const decided = await sdk.tickets.decideTicket('task-1', {decision: 'approved'});
    assert.equal(decided.status, 'approved');

    const files = await sdk.tickets.listFiles('task-1');
    assert.equal(files.files.length, 1);
    assert.equal(files.files[0].name, 'package.tgz');

    const messages = await sdk.tickets.listMessages('task-1', {limit: 10});
    assert.equal(messages.messages.length, 1);
    assert.equal(messages.messages[0].body, 'Hello');

    const newMsg = await sdk.tickets.createMessage('task-1', {body: 'Reply'});
    assert.equal(newMsg.body, 'Reply');
});

test('RenopSDK performs audit log queries and mutations', async () => {
    const fetch = async (url, init) => {
        const u = new URL(url);
        if (u.pathname === '/api/auth/profile/audit-logs') {
            if (init.method === 'GET') {
                return {
                    ok: true,
                    status: 200,
                    headers: new Headers(),
                    arrayBuffer: async () => AuditLogList.encode({
                        logs: [{id: 1, action: 'login', username: 'alice'}],
                        total: 1,
                    }).finish()
                };
            } else if (init.method === 'DELETE') {
                return {
                    ok: true,
                    status: 200,
                    headers: new Headers(),
                    arrayBuffer: async () => StatusOk.encode({status: 'ok'}).finish()
                };
            }
        }
        if (u.pathname === '/api/auth/logs') {
            return {
                ok: true,
                status: 200,
                headers: new Headers(),
                arrayBuffer: async () => AuditLogList.encode({
                    logs: [{id: 2, action: 'ban', username: 'admin'}],
                    total: 1,
                }).finish()
            };
        }
        throw new Error(`Unhandled URL: ${url}`);
    };

    const sdk = createRenopSDK({baseURL: 'https://renop.test', fetch});
    const selfLogs = await sdk.audit.getSelfAuditLogs(1, 10);
    assert.equal(selfLogs.logs.length, 1);
    assert.equal(selfLogs.logs[0].action, 'login');

    const globalLogs = await sdk.audit.getGlobalAuditLogs(1, 10);
    assert.equal(globalLogs.logs.length, 1);
    assert.equal(globalLogs.logs[0].action, 'ban');

    const del = await sdk.audit.deleteSelfAuditLogs();
    assert.equal(del.status, 'ok');
});

test('RenopSDK performs GPG key and release operations', async () => {
    const fetch = async (url, init) => {
        const u = new URL(url);
        if (u.pathname === '/api/auth/profile/gpg') {
            if (init.method === 'GET') {
                return {
                    ok: true,
                    status: 200,
                    headers: new Headers(),
                    arrayBuffer: async () => GpgKeyList.encode({
                        keys: [{key_id: 'KEY123', fingerprint: 'FP123'}]
                    }).finish()
                };
            } else if (init.method === 'POST') {
                return {
                    ok: true,
                    status: 200,
                    headers: new Headers(),
                    arrayBuffer: async () => StatusOk.encode({status: 'ok'}).finish()
                };
            }
        }
        if (u.pathname === '/api/auth/profile/gpg/FP123' && init.method === 'DELETE') {
            return {
                ok: true,
                status: 200,
                headers: new Headers(),
                arrayBuffer: async () => StatusOk.encode({status: 'ok'}).finish()
            };
        }
        if (u.pathname === '/api/auth/profile/gpg/releases') {
            return {
                ok: true,
                status: 200,
                headers: new Headers(),
                arrayBuffer: async () => GpgReleaseList.encode({
                    releases: [{repository: 'maven', artifact_path: 'pkg'}]
                }).finish()
            };
        }
        throw new Error(`Unhandled URL: ${url}`);
    };

    const sdk = createRenopSDK({baseURL: 'https://renop.test', fetch});
    const keys = await sdk.gpg.listKeys();
    assert.equal(keys.keys.length, 1);
    assert.equal(keys.keys[0].key_id, 'KEY123');

    const add = await sdk.gpg.addKey({key_id: 'KEY123'});
    assert.equal(add.status, 'ok');

    const del = await sdk.gpg.deleteKey('FP123');
    assert.equal(del.status, 'ok');

    const releases = await sdk.gpg.listReleases(10, 0);
    assert.equal(releases.releases.length, 1);
});

test('RenopSDK updates profile and avatar', async () => {
    const fetch = async (url, init) => {
        const u = new URL(url);
        if (u.pathname === '/api/auth/profile' && init.method === 'PUT') {
            return {
                ok: true,
                status: 200,
                headers: new Headers(),
                arrayBuffer: async () => UserProfileDto.encode({
                    username: 'alice',
                    nickname: 'Alice Updated',
                }).finish()
            };
        }
        if (u.pathname === '/api/auth/profile/privacy' && init.method === 'PUT') {
            return {
                ok: true,
                status: 200,
                headers: new Headers(),
                arrayBuffer: async () => UserProfileDto.encode({
                    username: 'alice',
                    private: true,
                }).finish()
            };
        }
        if (u.pathname === '/api/auth/profile/avatar' && init.method === 'DELETE') {
            return {
                ok: true,
                status: 200,
                headers: new Headers(),
                arrayBuffer: async () => UserProfileDto.encode({
                    username: 'alice',
                    avatar_url: '',
                }).finish()
            };
        }
        throw new Error(`Unhandled URL: ${url}`);
    };

    const sdk = createRenopSDK({baseURL: 'https://renop.test', fetch});
    const updated = await sdk.users.updateProfile({nickname: 'Alice Updated'});
    assert.equal(updated.nickname, 'Alice Updated');

    const priv = await sdk.users.updateProfilePrivacy({private: true});
    assert.equal(priv.private, true);

    const rem = await sdk.users.deleteOwnAvatar();
    assert.equal(rem.avatar_url, '');
});
