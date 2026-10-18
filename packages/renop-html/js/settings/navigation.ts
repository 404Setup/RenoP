/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface SettingsGroup {
    readonly id: string;
    readonly label: string;
    readonly domains: readonly string[];
}

export interface MutableSettingsGroup {
    id: string;
    label: string;
    domains: string[];
}

// Group related settings without coupling their permissions, drafts or saves.
const groups: readonly SettingsGroup[] = Object.freeze([
    {id: 'frontend', label: 'settings.groupAppearance', domains: Object.freeze(['frontend', 'legal'])},
    {
        id: 'identity',
        label: 'settings.groupIdentity',
        domains: Object.freeze(['registration', 'oauth_providers', 'captcha'])
    },
    {
        id: 'publication',
        label: 'settings.groupPublication',
        domains: Object.freeze(['super_teams', 'publication_quota', 'maven_domains'])
    },
    {id: 'storage', label: 'settings.groupStorage', domains: Object.freeze(['storage', 'index', 'cache'])},
    {
        id: 'service',
        label: 'settings.groupService',
        domains: Object.freeze(['server', 'proxy', 'traffic_limit', 'ip_database', 'updater'])
    },
    {id: 'mail', label: 'mail.title', domains: Object.freeze(['mail'])},
    {id: 'about', label: 'settings.groupAbout', domains: Object.freeze(['about'])},
]);

/** Return only categories and pages permitted by the server's discovery response. */
export function settingsGroups(domains: readonly string[]): MutableSettingsGroup[] {
    const allowed = new Set(domains);
    return groups.map(group => ({...group, domains: group.domains.filter(domain => allowed.has(domain))}))
        .filter(group => group.domains.length > 0);
}

/** Select the category containing the current page. */
export function settingsGroupFor(domain: string, available: readonly MutableSettingsGroup[]): MutableSettingsGroup | undefined {
    return available.find(group => group.domains.includes(domain));
}
