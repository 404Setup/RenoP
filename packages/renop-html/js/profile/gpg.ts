/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {fetchProto} from '../api.ts';
import {getSharedSDK} from '../sdk-client.ts';
import {el} from '@renop/ui/dom';
import {createLoadingState} from '@renop/ui/loading';
import {createIcon, RenopDialog} from '../components.ts';
import {showAlert, showConfirm} from '../alert.ts';
import {t, translateKnownError} from '../i18n.ts';
import {formatTimestamp} from '../time.ts';
import {localizedResponseError} from '../response-errors.ts';
import {morphElementHeight} from '@renop/ui/height-anim';
import {GpgKeyList} from '@renop/proto';
import type {GPGKey, GPGRelease, GPGReleaseView, UserProfileData} from './types.ts';

/**
 * Format a GPG timestamp for the current locale.
 */
export function formatGPGDate(value: number | string | undefined | null): string {
    return formatTimestamp(value, {dateOnly: true, fallback: t('profile.gpgNoExpiry')});
}

/**
 * Load and render registered GPG keys inside the profile dialog.
 */
export async function loadProfileGPGKeys(
    list: HTMLElement,
    count: HTMLElement,
    input: HTMLInputElement | null,
    addButton: HTMLButtonElement | null,
    profile: UserProfileData
): Promise<void> {
    await morphElementHeight(list, () => {
        list.replaceChildren(createLoadingState(t('profile.gpgLoading'), 'sessions-loading'));
    }, {duration: 280});
    try {
        let data: { keys?: GPGKey[] } | null = null;
        if (profile.own_profile) {
            data = await getSharedSDK().gpg.listKeys();
        } else {
            const res = await fetchProto(`/api/auth/profile/gpg?username=${encodeURIComponent(profile.username)}`, GpgKeyList);
            if (!res.response.ok || !res.data) throw await localizedResponseError(res.response, 'profile.gpgLoadFailed');
            data = res.data;
        }
        const keys = Array.isArray(data?.keys) ? (data.keys as GPGKey[]) : [];
        count.textContent = t('profile.gpgKeyCount', {count: keys.length});
        if (input) input.disabled = keys.length >= 10;
        if (addButton) addButton.disabled = keys.length >= 10;
        await morphElementHeight(list, () => {
            list.replaceChildren();
            if (keys.length === 0) {
                list.appendChild(el('div', {class: 'gpg-key-empty'}, t('profile.gpgKeysEmpty')));
                return;
            }
            keys.forEach(key => {
                const identity = el('strong', {class: 'gpg-key-identity'}, key.primary_identity || t('profile.gpgUnknownIdentity'));
                const fingerprint = el('code', {class: 'gpg-key-fingerprint'}, key.fingerprint || '');
                const dates = el('span', {class: 'gpg-key-dates'},
                    t('profile.gpgKeyDates', {
                        added: formatGPGDate(key.added_at),
                        expires: formatGPGDate(key.key_expires_at)
                    })
                );
                let remove: HTMLButtonElement | null = null;
                if (profile.own_profile) {
                    remove = el('button', {
                        type: 'button',
                        class: 'file-action-btn file-action-btn--delete',
                        title: t('profile.gpgDeleteKey'),
                        ariaLabel: t('profile.gpgDeleteKey')
                    }, createIcon('delete')) as HTMLButtonElement;
                    remove.addEventListener('click', async () => {
                        if (!(await showConfirm(t('profile.gpgConfirmDelete')))) return;
                        try {
                            await getSharedSDK().gpg.deleteKey(key.fingerprint || '');
                            showAlert(t('profile.gpgDeleted'), 'success');
                            await loadProfileGPGKeys(list, count, input, addButton, profile);
                        } catch {
                            showAlert(t('profile.gpgDeleteFailed'), 'error');
                        }
                    });
                }
                list.appendChild(el('div', {class: 'gpg-key-item'},
                    el('div', {class: 'gpg-key-info'}, identity, fingerprint, dates),
                    remove
                ));
            });
        }, {duration: 300});
    } catch (error) {
        console.error('Failed to load GPG keys', error);
        await morphElementHeight(list, () => {
            list.replaceChildren(el('div', {class: 'gpg-key-error'}, t('profile.gpgLoadFailed')));
        }, {duration: 280});
    }
}

/**
 * Build the GPG key list and optional registration form.
 */
export function buildProfileGPGKeysBody(
    profile: UserProfileData = {username: '', own_profile: true},
    options: { inline?: boolean } = {}
): HTMLElement {
    let input: HTMLInputElement | null = null;
    let addButton: HTMLButtonElement | null = null;
    let form: HTMLElement | null = null;
    const count = el('span', {class: 'gpg-key-count gpg-key-count-pill'}, t('profile.gpgKeyCount', {count: 0}));
    const list = el('div', {class: 'gpg-key-list'});
    if (profile.own_profile) {
        input = el('input', {
            type: 'text',
            class: 'profile-input',
            placeholder: t('profile.gpgKeyPlaceholder'),
            autocomplete: 'off',
            spellcheck: 'false',
            maxlength: '66'
        }) as HTMLInputElement;
        addButton = el('button', {
            type: 'submit',
            class: 'pill-btn pill-btn--primary'
        }, createIcon('plus'), el('span', {}, t('profile.gpgAddKey'))) as HTMLButtonElement;
        form = el('form', {class: 'gpg-key-add-form', action: 'javascript:void(0);'}, input, addButton);
        form.addEventListener('submit', async (event: SubmitEvent) => {
            event.preventDefault();
            const reference = input!.value.trim().replace(/^0x/i, '').replace(/\s+/g, '');
            if (!/^(?:[0-9a-fA-F]{16}|[0-9a-fA-F]{40}|[0-9a-fA-F]{64})$/.test(reference)) {
                showAlert(t('profile.gpgInvalidKey'), 'error');
                return;
            }
            addButton!.disabled = true;
            try {
                await getSharedSDK().gpg.addKey({key_id: reference});
                input!.value = '';
                showAlert(t('profile.gpgAdded'), 'success');
                await loadProfileGPGKeys(list, count, input, addButton, profile);
            } catch (error) {
                console.error('Failed to register GPG key', error);
                showAlert(t('profile.gpgAddFailed'), 'error');
            } finally {
                if (!input!.disabled) addButton!.disabled = false;
            }
        });
    }
    const statusBar = el('div', {class: 'gpg-key-toolbar'}, count);
    const body = el('div', {
        class: `gpg-key-dialog-body${options.inline ? ' is-inline' : ''}`
    }, form, statusBar, list);
    void loadProfileGPGKeys(list, count, input, addButton, profile);
    return body;
}

/**
 * Open registered GPG keys with mutations available only on the own profile.
 */
export function openProfileGPGDialog(profile: UserProfileData = {username: '', own_profile: true}): void {
    const body = buildProfileGPGKeysBody(profile);
    void RenopDialog.show({
        id: 'profile-gpg-dialog',
        maxWidth: '680px',
        icon: 'fileKey',
        title: t('profile.gpgTitle'),
        subtitle: t(profile.own_profile ? 'profile.gpgDialogDesc' : 'profile.gpgDesc'),
        body,
        footer: [{
            text: t('common.close'),
            className: 'action-btn',
            onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(true)
        }]
    });
}

/**
 * Translate a durable publication status into a user-facing label.
 */
export function profileGPGReleaseStatusLabel(status?: string): string {
    const normalized = String(status || '').toLowerCase();
    return t(`profile.gpgReleaseStatus.${normalized}`) || normalized;
}

/**
 * Build one GPG publication-history row without injecting server text as HTML.
 */
export function createProfileGPGReleaseItem(release: GPGRelease): HTMLElement {
    const status = String(release.status || 'queued').toLowerCase();
    const statusBadge = el('span', {
        class: `gpg-release-status gpg-release-status--${status}`
    }, profileGPGReleaseStatusLabel(status));
    const artifact = el('code', {class: 'gpg-release-path'}, release.artifact_path || '');
    const repository = el('span', {class: 'gpg-release-meta-item'},
        t('profile.gpgReleaseRepository', {name: release.repository || ''})
    );
    const signing = el('span', {class: 'gpg-release-meta-item'},
        release.signed ? t('profile.gpgReleaseSigned') : t('profile.gpgReleaseUnsigned')
    );
    const created = el('span', {class: 'gpg-release-meta-item'},
        t('profile.gpgReleaseCreated', {date: formatGPGDate(release.created_at)})
    );
    const children: HTMLElement[] = [
        el('div', {class: 'gpg-release-item-header'}, artifact, statusBadge),
        el('div', {class: 'gpg-release-meta'}, repository, signing, created)
    ];
    if (status === 'failed' && release.failure_reason) {
        children.push(el('div', {class: 'gpg-release-failure'},
            translateKnownError(release.failure_reason) || t('profile.gpgFailure.generic')));
    }
    return el('div', {class: 'gpg-release-item'}, ...children);
}

/**
 * Fetch and render one page of the current user's GPG publication history.
 */
export async function loadProfileGPGReleases(view: GPGReleaseView, showLoading: boolean = false): Promise<boolean> {
    if (view.loading) return view.hasActive;
    view.loading = true;
    if (showLoading) {
        await morphElementHeight(view.list, () => {
            view.list.replaceChildren(createLoadingState(t('profile.gpgReleasesLoading'), 'sessions-loading'));
        }, {duration: 240});
    }
    try {
        const data = await getSharedSDK().gpg.listReleases(view.limit, view.offset, view.username || undefined);
        const releases = Array.isArray(data.releases) ? (data.releases as GPGRelease[]) : [];
        const total = Number(data.total) || 0;
        view.hasActive = releases.some(release => release.status === 'queued' || release.status === 'validating');
        view.previous.disabled = view.offset <= 0;
        view.next.disabled = view.offset + view.limit >= total;
        if (total === 0) {
            view.summary.textContent = '';
        } else {
            view.summary.textContent = t('profile.gpgReleaseRange', {
                start: view.offset + 1,
                end: Math.min(view.offset + releases.length, total),
                total
            });
        }
        await morphElementHeight(view.list, () => {
            view.list.replaceChildren();
            if (releases.length === 0) {
                view.list.appendChild(el('div', {class: 'gpg-key-empty'}, t('profile.gpgReleasesEmpty')));
                return;
            }
            releases.forEach(release => view.list.appendChild(createProfileGPGReleaseItem(release)));
        }, {duration: 260});
        return view.hasActive;
    } catch (error) {
        console.error('Failed to load GPG releases', error);
        view.hasActive = false;
        await morphElementHeight(view.list, () => {
            view.list.replaceChildren(el('div', {class: 'gpg-key-error'}, t('profile.gpgReleasesLoadFailed')));
        }, {duration: 240});
        return false;
    } finally {
        view.loading = false;
    }
}

/**
 * Build the inline paginated GPG publication history body and return a stop hook for its poll timer.
 */
export function buildProfileGPGReleasesBody(
    profile: UserProfileData,
    options: { inline?: boolean } = {}
): { body: HTMLElement; stop: () => void } {
    const list = el('div', {class: 'gpg-release-list'});
    const summary = el('span', {class: 'gpg-release-summary'}, t('profile.gpgReleasesLoading'));
    const previous = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        title: t('common.prev'),
        ariaLabel: t('common.prev')
    }, createIcon('chevronLeft'), el('span', {}, t('common.prev'))) as HTMLButtonElement;
    const next = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        title: t('common.next'),
        ariaLabel: t('common.next')
    }, el('span', {}, t('common.next')), createIcon('chevronRight')) as HTMLButtonElement;
    const refresh = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm',
        title: t('profile.gpgReleasesRefresh'),
        ariaLabel: t('profile.gpgReleasesRefresh')
    }, createIcon('refresh'), el('span', {}, t('profile.gpgReleasesRefresh'))) as HTMLButtonElement;
    const view: GPGReleaseView = {
        list, summary, previous, next, offset: 0, limit: 20, loading: false, hasActive: true,
        username: profile.own_profile ? '' : profile.username
    };

    previous.addEventListener('click', () => {
        view.offset = Math.max(0, view.offset - view.limit);
        void loadProfileGPGReleases(view, true);
    });
    next.addEventListener('click', () => {
        view.offset += view.limit;
        void loadProfileGPGReleases(view, true);
    });
    refresh.addEventListener('click', () => void loadProfileGPGReleases(view, true));

    const controls = el('div', {class: 'gpg-release-controls'},
        summary,
        el('div', {class: 'gpg-release-actions'}, refresh, previous, next)
    );
    const body = el('div', {
        class: `gpg-release-dialog-body${options.inline ? ' is-inline' : ''}`
    }, controls, list);
    void loadProfileGPGReleases(view, true);
    const pollTimer = window.setInterval(() => {
        if (view.hasActive && document.body.contains(body)) void loadProfileGPGReleases(view, false);
    }, 2000);
    return {
        body,
        stop: () => window.clearInterval(pollTimer),
    };
}

/**
 * Open an authorized paginated GPG publication history and poll active records.
 */
export function openProfileGPGReleasesDialog(profile: UserProfileData): void {
    const {body, stop} = buildProfileGPGReleasesBody(profile);
    const closed = RenopDialog.show({
        id: 'profile-gpg-releases-dialog',
        maxWidth: '760px',
        icon: 'clock',
        title: t('profile.gpgReleasesTitle'),
        subtitle: t('profile.gpgReleasesDialogDesc'),
        body,
        footer: [{
            text: t('common.close'),
            className: 'action-btn',
            onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(true)
        }]
    });
    void closed.finally(stop);
}
