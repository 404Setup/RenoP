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
import {ClientOptions, RequestOptions} from './types.js';
import {AuthModule} from './auth.js';
import {MessagesModule} from './messages.js';
import {RepositoriesModule} from './repos.js';
import {TokensModule} from './tokens.js';
import {TrafficModule} from './traffic.js';
import {SystemModule} from './system.js';
import {UsersModule} from './users.js';
import {SuperTeamsModule} from './super-teams.js';
import {TicketsModule} from './tickets.js';
import {AuditModule} from './audit.js';
import {GPGModule} from './gpg.js';
import {
    getOwnPublicationQuota,
    getPublicationQuotaSettings,
    getSuperTeamPublicationQuota,
    getUserPublicationQuota,
    setSuperTeamPublicationQuota,
    setUserPublicationQuota,
    updatePublicationQuotaSettings,
} from './quota.js';
import {getStatistics, getSystemStatistics, getUserStatistics,} from './statistics.js';
import type {PublicationQuotaConfigData, PublicationQuotaOverrideRequestData,} from '@renop/proto';

export * from './types.js';
export * from './errors.js';
export * from './client.js';
export * from './auth.js';
export * from './messages.js';
export * from './repos.js';
export * from './tokens.js';
export * from './traffic.js';
export * from './system.js';
export * from './users.js';
export * from './super-teams.js';
export * from './tickets.js';
export * from './audit.js';
export * from './gpg.js';
export * from './quota.js';
export * from './statistics.js';

export class RenopSDK extends RenopClient {
    readonly auth: AuthModule;
    readonly messages: MessagesModule;
    readonly repos: RepositoriesModule;
    readonly tokens: TokensModule;
    readonly traffic: TrafficModule;
    readonly system: SystemModule;
    readonly users: UsersModule;
    readonly superTeams: SuperTeamsModule;
    readonly tickets: TicketsModule;
    readonly audit: AuditModule;
    readonly gpg: GPGModule;

    readonly quota = {
        getOwn: (options?: RequestOptions) => getOwnPublicationQuota(this, options),
        getUser: (username: string, options?: RequestOptions) => getUserPublicationQuota(this, username, options),
        setUser: (username: string, req: PublicationQuotaOverrideRequestData, options?: RequestOptions) => setUserPublicationQuota(this, username, req, options),
        getSuperTeam: (prefix: string, options?: RequestOptions) => getSuperTeamPublicationQuota(this, prefix, options),
        setSuperTeam: (prefix: string, req: PublicationQuotaOverrideRequestData, options?: RequestOptions) => setSuperTeamPublicationQuota(this, prefix, req, options),
        getSettings: (options?: RequestOptions) => getPublicationQuotaSettings(this, options),
        updateSettings: (cfg: PublicationQuotaConfigData, options?: RequestOptions) => updatePublicationQuotaSettings(this, cfg, options),
    };

    readonly statistics = {
        get: (page?: number, limit?: number, options?: RequestOptions) => getStatistics(this, page, limit, options),
        getUser: (username: string, page?: number, limit?: number, options?: RequestOptions) => getUserStatistics(this, username, page, limit, options),
        getSystem: (page?: number, limit?: number, options?: RequestOptions) => getSystemStatistics(this, page, limit, options),
    };

    constructor(options: ClientOptions) {
        super(options);
        this.auth = new AuthModule(this);
        this.messages = new MessagesModule(this);
        this.repos = new RepositoriesModule(this);
        this.tokens = new TokensModule(this);
        this.traffic = new TrafficModule(this);
        this.system = new SystemModule(this);
        this.users = new UsersModule(this);
        this.superTeams = new SuperTeamsModule(this);
        this.tickets = new TicketsModule(this);
        this.audit = new AuditModule(this);
        this.gpg = new GPGModule(this);
    }
}

export function createRenopSDK(options: ClientOptions): RenopSDK {
    return new RenopSDK(options);
}

export default RenopSDK;
