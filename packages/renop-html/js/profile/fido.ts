/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {apiRequest, fetchProto} from '../api.ts';
import {byId, el} from '@renop/ui/dom';
import {createLoadingState} from '@renop/ui/loading';
import {showAlert, showConfirm, showPrompt} from '../alert.ts';
import {t} from '../i18n.ts';
import {formatTimestamp} from '../time.ts';
import {caughtErrorMessage, responseErrorMessage} from '../response-errors.ts';
import {morphElementHeight} from '@renop/ui/height-anim';
import {refreshAccountSecurity, securityChangesLocked} from '../account-security.ts';
import {passkeyErrorMessage, requestPasskeyRegistration} from '../fido-utils.ts';
import {FidoDeviceList} from '@renop/proto';
import type {FidoDevice} from './types.ts';

let profileFidoLoadSeq = 0;

export function bumpProfileFidoLoadSeq(): void {
    profileFidoLoadSeq += 1;
}

let fidoRegistrationAbort: AbortController | undefined;

/** Cancel registration when its page or dialog closes. */
export function cancelFidoRegistration(): void {
    fidoRegistrationAbort?.abort();
}

window.addEventListener('popstate', cancelFidoRegistration);
window.addEventListener('pagehide', cancelFidoRegistration);

export async function loadProfileFidoDevices(): Promise<void> {
    const listEl = byId('profile-fido-list');
    if (!listEl) return;

    const seq = ++profileFidoLoadSeq;
    void morphElementHeight(listEl, () => {
        listEl.replaceChildren(
            createLoadingState(t('fido.loading') || t('common.loading') || 'Loading...', 'sessions-loading')
        );
    }, {duration: 300});

    try {
        const {response, data} = await fetchProto('/api/auth/profile/fido', FidoDeviceList);
        if (seq !== profileFidoLoadSeq) return;

        if (!response.ok || !data) {
            await morphElementHeight(listEl, () => {
                listEl.replaceChildren(
                    el('div', {
                        style: {
                            padding: '1rem',
                            textAlign: 'center',
                            color: '#ef4444',
                        }
                    }, t('error.fidoLoadFailed') || 'Failed to load Passkeys')
                );
            }, {duration: 300});
            return;
        }
        const devices = (data.devices || []) as FidoDevice[];

        await morphElementHeight(listEl, () => {
            listEl.replaceChildren();
            if (!Array.isArray(devices) || devices.length === 0) {
                listEl.appendChild(el('div', {
                    style: {
                        opacity: '0.6',
                        fontSize: '0.85rem',
                        padding: '0.5rem 0',
                    }
                }, t('common.none')));
                return;
            }

            devices.forEach(dev => {
                const item = el('div', {
                    class: 'fido-device-item',
                    style: 'display: flex; align-items: center; justify-content: space-between; padding: 0.6rem 0.8rem; border: 1px solid var(--border-color, #e5e7eb); border-radius: 8px; margin-bottom: 0.5rem; background: var(--card-bg, #ffffff);'
                });

                const nameEl = el('span', {
                    style: 'font-weight: 600; font-size: 0.9rem;'
                }, dev.name || t('profile.fidoTitle'));

                const dateEl = el('span', {
                    style: 'font-size: 0.78rem; opacity: 0.65;'
                }, formatTimestamp(dev.created_at, {fallback: t('common.unknown')}));

                const info = el('div', {
                    style: 'display: flex; flex-direction: column; gap: 2px;'
                }, nameEl, dateEl);

                const delBtn = el('button', {
                    type: 'button',
                    class: 'pill-btn pill-btn--danger',
                    style: 'padding: 4px 10px; font-size: 0.8rem;',
                    disabled: securityChangesLocked(),
                    title: securityChangesLocked() ? t('profile.securityHold') : '',
                    'data-security-mutation': 'true'
                }, t('common.delete'));

                delBtn.addEventListener('click', async () => {
                    const confirmMsg = t('profile.confirmDeleteFido', {name: dev.name});
                    if (await showConfirm(confirmMsg)) {
                        try {
                            const delRes = await apiRequest(`/api/auth/profile/fido/${dev.id}`, {method: 'DELETE'});
                            if (delRes.ok) {
                                showAlert(t('profile.fidoDeleted'), 'success');
                                loadProfileFidoDevices();
                                void refreshAccountSecurity();
                            } else {
                                showAlert(await responseErrorMessage(delRes, 'error.fidoDeleteFailed'), 'error');
                            }
                        } catch (err) {
                            console.error('Failed to delete FIDO device', err);
                            showAlert(caughtErrorMessage(err, 'error.fidoDeleteFailed'), 'error');
                        }
                    }
                });

                item.appendChild(info);
                item.appendChild(delBtn);
                listEl.appendChild(item);
            });
        }, {duration: 300});
    } catch (err) {
        if (seq !== profileFidoLoadSeq) return;
        console.error('Failed to load FIDO devices:', err);
        await morphElementHeight(listEl, () => {
            listEl.replaceChildren(
                el('div', {
                    style: {
                        padding: '1rem',
                        textAlign: 'center',
                        color: '#ef4444',
                    }
                }, t('error.fidoLoadFailed'))
            );
        }, {duration: 300});
    }
}

/** Register a named Passkey from the account security dialog. */
export async function addFidoDevice(): Promise<void> {
    if (!window.PublicKeyCredential) {
        showAlert(t('login.fidoUnsupported'), 'error');
        return;
    }

    cancelFidoRegistration();
    const controller = new AbortController();
    fidoRegistrationAbort = controller;
    try {
        const deviceName = await showPrompt(t('profile.fidoPromptName'), 'YubiKey 5');
        controller.signal.throwIfAborted();
        if (!deviceName?.trim()) return;
        const beginRes = await apiRequest('/api/auth/profile/fido/register/begin', {
            method: 'POST', signal: controller.signal,
        });
        controller.signal.throwIfAborted();
        if (!beginRes.ok) {
            showAlert(await responseErrorMessage(beginRes, 'error.fidoBeginRegFailed'), 'error');
            return;
        }

        const {session_id, options} = await beginRes.json();
        controller.signal.throwIfAborted();
        const credentialJSON = await requestPasskeyRegistration(options, {
            signal: controller.signal, button: (byId('btn-add-fido-device') as HTMLElement | null) || undefined,
        });
        controller.signal.throwIfAborted();

        const finishRes = await apiRequest('/api/auth/profile/fido/register/finish', {
            method: 'POST',
            signal: controller.signal,
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({
                session_id,
                name: deviceName.trim(),
                credential: credentialJSON
            })
        });

        controller.signal.throwIfAborted();
        if (finishRes.ok) {
            showAlert(t('profile.fidoAdded'), 'success');
            loadProfileFidoDevices();
            void refreshAccountSecurity();
        } else {
            showAlert(await responseErrorMessage(finishRes, 'error.fidoRegFailed'), 'error');
        }
    } catch (err) {
        if (!controller.signal.aborted) showAlert(passkeyErrorMessage(err as Error), 'error');
    } finally {
        if (fidoRegistrationAbort === controller) fidoRegistrationAbort = undefined;
    }
}
