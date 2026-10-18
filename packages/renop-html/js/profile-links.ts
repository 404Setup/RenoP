/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from '@renop/ui/dom';
import {createIcon, createToggleRow} from './components.js';
import {t} from './i18n.js';
import type {UserProfileLinksData} from '@renop/proto';

export interface ProfileLinkProvider {
    name?: string;
    url?: string;
}

export interface ProfileLinks {
    website?: string;
    github?: string;
    discord?: string;
    custom_name?: string;
    custom_url?: string;
    providers?: ProfileLinkProvider[];
    visibility?: {
        github?: boolean;
        gitlab?: boolean;
    };
}

export interface PublicProfileLinksEditorOptions {
    boundProviders?: boolean;
}

export interface PublicProfileLinksEditor {
    element: HTMLElement;
    value: () => ProfileLinks | null;
}

export interface PackageResourceDescriptor {
    format?: string;
    repository?: string;
    name?: string;
}

/**
 * Build one safe external profile link.
 * @param label - Visible label.
 * @param href - Server-validated HTTP(S) URL.
 * @returns External link or null.
 */
function externalProfileLink(label: string, href: string | undefined): HTMLAnchorElement | null {
    if (!label || !href) return null;
    try {
        if (!['https:', 'http:'].includes(new URL(href).protocol)) return null;
    } catch {
        return null;
    }
    return el('a', {
        class: 'public-profile-link', href, target: '_blank', rel: 'noopener noreferrer nofollow'
    }, createIcon('network'), el('span', {}, label)) as HTMLAnchorElement;
}

/**
 * Render the non-empty public links shared by user and global-team profiles.
 * @param links - Public-link payload.
 * @returns Link collection or null.
 */
export function createPublicProfileLinks(links: ProfileLinks | UserProfileLinksData | null | undefined): HTMLElement | null {
    const items = [
        externalProfileLink(t('profile.linkWebsite'), links?.website),
        externalProfileLink(t('profile.linkGitHub'), links?.github),
        ...(links?.providers || []).map(provider => externalProfileLink(provider.name || '', provider.url)),
        externalProfileLink(t('profile.linkDiscord'), links?.discord),
        externalProfileLink(String(links?.custom_name || ''), links?.custom_url),
    ].filter((item): item is HTMLAnchorElement => Boolean(item));
    return items.length ? (el('div', {class: 'public-profile-links'}, ...items) as HTMLElement) : null;
}

/**
 * Build the shared public-link editor used by user and global-team profiles.
 * @param links - Existing public links.
 * @param options - Derive account provider links; teams keep their URL field.
 * @returns Editor and validated value reader.
 */
export function createPublicProfileLinksEditor(
    links: ProfileLinks | UserProfileLinksData | null | undefined,
    options: PublicProfileLinksEditorOptions = {}
): PublicProfileLinksEditor {
    const boundProviders = options.boundProviders === true;

    const input: (type: 'text' | 'url', value?: string, maxLength?: number) => HTMLInputElement = (type, value, maxLength = 2048) => el('input', {
        class: 'profile-input', type, value: value || '', maxlength: String(maxLength), autocomplete: 'url'
    }) as HTMLInputElement;

    const website = input('url', links?.website);
    const github = boundProviders ? null : input('url', links?.github);
    const visibility: { github: boolean; gitlab: boolean } = {
        github: links?.visibility?.github === true,
        gitlab: links?.visibility?.gitlab === true
    };
    const discord = input('url', links?.discord);
    const customName = input('text', links?.custom_name, 40);
    customName.autocomplete = 'off';
    const customURL = input('url', links?.custom_url);
    const inputs: HTMLInputElement[] = [website, github, discord, customName, customURL].filter((item): item is HTMLInputElement => Boolean(item));

    return {
        element: el('div', {class: 'profile-links-editor'},
            el('label', {}, el('span', {}, t('profile.linkWebsite')), website),
            github ? el('label', {}, el('span', {}, t('profile.linkGitHub')), github) : null,
            el('label', {}, el('span', {}, t('profile.linkDiscord')), discord),
            el('label', {}, el('span', {}, t('profile.customLinkName')), customName),
            el('label', {}, el('span', {}, t('profile.customLinkURL')), customURL),
            boundProviders ? el('div', {class: 'profile-provider-visibility'},
                el('p', {class: 'profile-section-desc'}, t('profile.providerLinksHint')),
                ...(['github', 'gitlab'] as const).map(provider => createToggleRow(
                    t(provider === 'github' ? 'profile.showGitHub' : 'profile.showGitLab'),
                    '', visibility[provider], value => {
                        visibility[provider] = value;
                    }
                ))) : null
        ) as HTMLElement,
        /** Validated link payload. */
        value(): ProfileLinks | null {
            if (inputs.some(field => !field.reportValidity())) return null;
            const value: ProfileLinks = {
                website: website.value.trim(),
                discord: discord.value.trim(),
                custom_name: customName.value.trim(),
                custom_url: customURL.value.trim()
            };
            if (github) value.github = github.value.trim();
            if (boundProviders) value.visibility = {...visibility};
            return Boolean(value.custom_name) === Boolean(value.custom_url) ? value : null;
        }
    };
}

/**
 * Build an internal link to one global-team public profile.
 * @param prefix - Immutable global-team prefix.
 * @returns Routed team link or null.
 */
export function createSuperTeamPublicLink(prefix: string): HTMLAnchorElement | null {
    prefix = String(prefix || '').trim().toLowerCase();
    if (!prefix) return null;
    const href = `/team/${encodeURIComponent(prefix)}`;
    const link = el('a', {
        class: 'super-team-public-link',
        href
    }, el('code', {}, prefix), createIcon('chevron')) as HTMLAnchorElement;
    link.addEventListener('click', event => {
        if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        if (window.location.pathname !== href || window.location.search || window.location.hash) {
            window.history.pushState(null, '', href);
        }
        window.dispatchEvent(new PopStateEvent('popstate'));
    });
    return link;
}

/**
 * Build the application route for one Maven domain or package resource.
 * @param resource - Format, repository, and resource name.
 * @returns Encoded application path.
 */
export function packageResourceTarget(resource: PackageResourceDescriptor | null | undefined): string {
    const name = String(resource?.name || '').split('/').filter(Boolean).map(encodeURIComponent).join('/');
    if (resource?.format === 'maven') return `/domain/${name}`;
    const repository = encodeURIComponent(String(resource?.repository || ''));
    if (resource?.format === 'cargo' || resource?.format === 'npm') return `/${repository}/packages/${name}`;
    return `/${repository}/${name}`;
}
