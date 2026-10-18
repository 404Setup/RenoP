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
import {UserProfileDto} from '@renop/proto';
import {apiRequest} from './api.js';
import {showAlert} from './alert.js';
import {createIcon, runButtonAction} from './components.js';
import {t} from './i18n.js';
import {LocalizedResponseError} from './response-errors.js';
import {formatBytes} from './browser/utils.js';
import {renderProfileAvatar, syncUserProfile, type UserProfile} from './user-profiles.js';

const avatarErrorKeys: Readonly<Record<string, string>> = Object.freeze({
    avatar_too_large: 'profile.avatarTooLarge',
    avatar_invalid_type: 'profile.avatarInvalidType',
    avatar_dimensions: 'profile.avatarDimensions',
    avatar_transparent: 'profile.avatarTransparent',
    avatar_unsafe: 'profile.avatarUnsafe',
    publication_file_quota: 'publicationQuota.fileExceeded',
    publication_byte_quota: 'publicationQuota.byteExceeded',
    publication_quota_unavailable: 'profile.avatarSaveFailed',
    github_not_linked: 'profile.avatarGitHubNotLinked',
    avatar_download_failed: 'profile.avatarSyncFailed',
    avatar_storage_failed: 'profile.avatarSaveFailed',
});

export interface ProfileAvatarEditorOptions {
    onUpdated?: (profile: UserProfile) => void;
}

/**
 * Convert one avatar API failure into registered localized copy.
 * @param response - Failed avatar response.
 * @param fallbackKey - Fallback translation key.
 * @returns Safe localized failure.
 */
function avatarResponseError(response: Response, fallbackKey: string): LocalizedResponseError {
    const code = String(response.headers.get('X-Renop-Error-Code') || '').toLowerCase();
    return new LocalizedResponseError(t(avatarErrorKeys[code] || fallbackKey), response.status);
}

async function decodeProfile(response: Response): Promise<Partial<UserProfile>> {
    const buffer = await response.arrayBuffer();
    return UserProfileDto.decode(new Uint8Array(buffer)) as unknown as Partial<UserProfile>;
}

async function validateAvatarFile(file: File): Promise<string | null> {
    return new Promise(resolve => {
        const url = URL.createObjectURL(file);
        const img = new Image();
        img.onload = () => {
            URL.revokeObjectURL(url);
            if (img.naturalWidth < 256 || img.naturalHeight < 256) {
                resolve('profile.avatarDimensions');
                return;
            }
            try {
                const canvas = document.createElement('canvas');
                canvas.width = img.naturalWidth;
                canvas.height = img.naturalHeight;
                const ctx = canvas.getContext('2d', {willReadFrequently: true});
                if (!ctx) {
                    resolve(null);
                    return;
                }
                ctx.drawImage(img, 0, 0);
                const imgData = ctx.getImageData(0, 0, canvas.width, canvas.height);
                const data = imgData.data;
                for (let i = 3; i < data.length; i += 4) {
                    if (data[i] < 255) {
                        resolve('profile.avatarTransparent');
                        return;
                    }
                }
                resolve(null);
            } catch {
                resolve(null);
            }
        };
        img.onerror = () => {
            URL.revokeObjectURL(url);
            resolve(null);
        };
        img.src = url;
    });
}

/**
 * Build the own-profile avatar upload and GitHub synchronization controls.
 * @param initialProfile - Own profile response.
 * @param options - Update observer.
 * @returns Avatar editor.
 */
export function createProfileAvatarEditor(
    initialProfile: UserProfile,
    options: ProfileAvatarEditorOptions = {}
): HTMLElement {
    let profile = initialProfile;
    let rawMax = Number(profile.avatar_max_size_bytes);
    if (!rawMax || rawMax <= 1048576) {
        rawMax = 8388608;
    }
    const maxBytes = rawMax;
    const preview = el('div', {class: 'profile-avatar-editor-preview', 'aria-hidden': 'true'});
    const input = el('input', {
        type: 'file', accept: 'image/png,image/jpeg,image/webp,image/gif,image/avif,image/jxl,image/apng', hidden: true,
    }) as HTMLInputElement;
    const uploadButton = el('button', {type: 'button', class: 'pill-btn pill-btn--primary'},
        createIcon('upload'), el('span', {}, t('profile.avatarUpload'))) as HTMLButtonElement;
    const isGitHubLinked = (p: UserProfile): boolean =>
        typeof p.github === 'object' ? p.github?.linked === true : Boolean(p.github_linked);

    const syncButton = el('button', {
        type: 'button', class: 'pill-btn pill-btn--soft', hidden: !isGitHubLinked(profile),
    }, createIcon('refresh'), el('span', {}, t('profile.avatarSyncGitHub'))) as HTMLButtonElement;
    const removeButton = el('button', {
        type: 'button', class: 'pill-btn pill-btn--ghost-danger', hidden: !profile.avatar_url,
    }, createIcon('delete'), el('span', {}, t('profile.avatarRemove'))) as HTMLButtonElement;

    /** Apply one authoritative profile response everywhere. */
    const applyUpdated = (updated: Partial<UserProfile>): void => {
        profile = {...profile, ...updated};
        renderProfileAvatar(preview, profile, {length: 1});
        removeButton.hidden = !profile.avatar_url;
        syncButton.hidden = !isGitHubLinked(profile);
        syncUserProfile(profile);
        if (typeof options.onUpdated === 'function') options.onUpdated(profile);
    };
    renderProfileAvatar(preview, profile, {length: 1});

    uploadButton.addEventListener('click', () => input.click());
    input.addEventListener('change', async () => {
        const file = input.files?.[0];
        input.value = '';
        if (!file) return;
        if (file.size > maxBytes) {
            showAlert(t('profile.avatarTooLarge'), 'error');
            return;
        }
        const validationError = await validateAvatarFile(file);
        if (validationError) {
            showAlert(t(validationError), 'error');
            return;
        }
        uploadButton.disabled = true;
        try {
            const response = await apiRequest('/api/auth/profile/avatar', {
                method: 'PUT', headers: {'Content-Type': file.type}, body: file,
            });
            if (!response.ok) throw avatarResponseError(response, 'profile.avatarSaveFailed');
            applyUpdated(await decodeProfile(response));
            showAlert(t('profile.avatarUpdated'), 'success');
        } catch (error) {
            showAlert(error instanceof LocalizedResponseError ? error.message : t('profile.avatarSaveFailed'), 'error');
        } finally {
            uploadButton.disabled = false;
        }
    });

    syncButton.addEventListener('click', event => void runButtonAction(event.currentTarget as HTMLElement, async () => {
        const response = await apiRequest('/api/auth/profile/avatar/github', {method: 'POST'});
        if (!response.ok) throw avatarResponseError(response, 'profile.avatarSyncFailed');
        applyUpdated(await decodeProfile(response));
        showAlert(t('profile.avatarUpdated'), 'success');
    }).catch(error => {
        showAlert(error instanceof LocalizedResponseError ? error.message : t('profile.avatarSyncFailed'), 'error');
    }));

    removeButton.addEventListener('click', event => void runButtonAction(event.currentTarget as HTMLElement, async () => {
        const response = await apiRequest('/api/auth/profile/avatar', {method: 'DELETE'});
        if (!response.ok) throw avatarResponseError(response, 'profile.avatarRemoveFailed');
        applyUpdated(await decodeProfile(response));
        showAlert(t('profile.avatarRemoved'), 'success');
    }).catch(error => {
        showAlert(error instanceof LocalizedResponseError ? error.message : t('profile.avatarRemoveFailed'), 'error');
    }));

    return el('div', {class: 'profile-avatar-editor'},
        preview,
        el('div', {class: 'profile-avatar-editor-copy'},
            el('strong', {}, t('profile.avatarTitle')),
            el('p', {}, t('profile.avatarRequirements', {size: formatBytes(maxBytes)})),
            el('div', {class: 'profile-avatar-editor-actions'}, uploadButton, syncButton, removeButton),
            input
        )
    );
}
