/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {getUserProfile, navigateToUserProfile, profileDisplayName, type UserProfile} from '../user-profiles.js';
import {t} from '../i18n.js';
import {createUserAvatar, RenopUserAvatar} from './user-avatar.js';
import {el} from '@renop/ui/dom';

/**
 * Nickname-first linked identity with shared profile loading and truncation.
 */
export class RenopUserIdentity extends HTMLElement {
    public _profile: UserProfile | null = null;

    static get observedAttributes(): string[] {
        return ['username', 'avatar', 'template', 'repo'];
    }

    connectedCallback(): void {
        this.render();
    }

    attributeChangedCallback(): void {
        if (this.isConnected) this.render();
    }

    render(): void {
        const username = String(this.getAttribute('username') || '').trim().toLowerCase();
        const version = String((Number(this.dataset.renderVersion) || 0) + 1);
        this.dataset.renderVersion = version;
        this.className = 'user-identity';
        this.replaceChildren();
        if (!username) return;
        const label = el('span', {
            class: 'user-identity-name is-loading'
        }, '…');

        const link = el('a', {
            class: 'user-identity-link',
            href: `/user/${encodeURIComponent(username)}`,
            onClick: (event: MouseEvent) => {
                if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
                event.preventDefault();
                navigateToUserProfile(username);
            }
        });

        if (this.hasAttribute('avatar')) link.appendChild(createUserAvatar('?'));
        link.appendChild(label);
        this.appendChild(link);
        void getUserProfile(username).then(profile => {
            if (!this.isConnected || this.dataset.renderVersion !== version) return;
            this.applyProfile(profile);
        }).catch(() => {
            if (!this.isConnected || this.dataset.renderVersion !== version) return;
            label.textContent = '—';
            label.classList.remove('is-loading');
        });
    }

    applyProfile(profile: UserProfile): void {
        this._profile = profile;
        const displayName = profileDisplayName(profile);
        const template = this.getAttribute('template') || '';
        const label = this.querySelector('.user-identity-name') as HTMLElement | null;
        if (label) {
            label.textContent = template ? t(template, {name: displayName}) : displayName;
            label.title = displayName;
            label.classList.remove('is-loading');
        }
        const avatar = this.querySelector('renop-user-avatar') as RenopUserAvatar | null;
        if (avatar) {
            avatar.setAttribute('name', displayName);
            avatar.setProfile(profile);
        }
    }
}

if (!customElements.get('renop-user-identity')) {
    customElements.define('renop-user-identity', RenopUserIdentity);
}

window.addEventListener('languageChanged', () => {
    document.querySelectorAll<RenopUserIdentity>('renop-user-identity').forEach(identity => {
        if (identity._profile) identity.applyProfile(identity._profile);
    });
});

window.addEventListener('userProfileChanged', (event: Event) => {
    const detail = event instanceof CustomEvent ? event.detail as {
        oldUsername?: string;
        username?: string;
        profile?: UserProfile
    } : null;
    const oldUsername = String(detail?.oldUsername || '').toLowerCase();
    const newUsername = String(detail?.username || '').toLowerCase();
    document.querySelectorAll<RenopUserIdentity>('renop-user-identity').forEach(identity => {
        if (oldUsername && identity.getAttribute('username') === oldUsername) {
            identity.setAttribute('username', newUsername);
        }
        if (identity.getAttribute('username') === newUsername && detail?.profile) identity.applyProfile(detail.profile);
    });
});

window.addEventListener('userProfilesInvalidated', (event: Event) => {
    const usernames = event instanceof CustomEvent ? (event.detail as { usernames?: string[] })?.usernames : null;
    if (!Array.isArray(usernames)) return;
    document.querySelectorAll<RenopUserIdentity>('renop-user-identity').forEach(identity => {
        if (usernames.includes(String(identity.getAttribute('username') || '').toLowerCase())) identity.render();
    });
});

export interface UserIdentityOptions {
    avatar?: boolean;
    template?: string;
    repo?: string;
}

/**
 * Create a nickname-first user identity element.
 */
export function createUserIdentity(username: string, {
    avatar = false,
    template = '',
    repo = ''
}: UserIdentityOptions = {}): HTMLElement {
    const attrs: Record<string, string> = {username: username || ''};
    if (avatar) attrs.avatar = '';
    if (template) attrs.template = template;
    if (repo) attrs.repo = repo;
    return el('renop-user-identity', attrs);
}
