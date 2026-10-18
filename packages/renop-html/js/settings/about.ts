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
import {createFieldRow, createIcon} from '../components.js';
import {t} from '../i18n.js';
import {getSharedSDK} from '../sdk-client.js';
import {bindOfflineUpdateButton} from '../offline-update-button.js';
import {showAlert, showConfirm} from '../alert.js';
import {caughtErrorMessage} from '../response-errors.js';

/** Render the About section displaying software, release, and build versions. */
export async function renderAboutSettings(container: HTMLElement): Promise<void> {
    const wrap = el('div', {class: 'cfg-layout'});

    const versionSection = el('section', {class: 'cfg-section'});
    versionSection.id = 'settings-about-version';

    const header = el('header', {class: 'cfg-section-header'},
        el('div', {class: 'cfg-section-title-wrap'},
            createIcon('info'),
            el('h3', {class: 'cfg-section-title'}, t('settings.aboutTitle') || 'About RenoP'),
            el('p', {class: 'cfg-section-desc'}, t('settings.aboutDesc') || 'Software version and system information.')
        )
    );

    const fields = el('div', {class: 'cfg-fields'});

    const softwareVerVal = el('code', {class: 'cfg-version-badge', id: 'about-software-version'}, '...');
    const releaseVerVal = el('code', {class: 'cfg-version-badge', id: 'about-release-version'}, '...');
    const buildVerVal = el('code', {class: 'cfg-version-badge', id: 'about-build-version'}, '...');

    fields.appendChild(createFieldRow(t('settings.releaseVersion'), t('settings.releaseVersionDesc'), releaseVerVal));
    fields.appendChild(createFieldRow(t('settings.buildVersion'), t('settings.buildVersionDesc'), buildVerVal));
    fields.appendChild(createFieldRow(t('settings.softwareVersion') || 'Software Version', t('settings.softwareVersionDesc') || 'Current commit hash', softwareVerVal));

    const checkBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--primary',
        id: 'btn-about-check-update'
    }, createIcon('download'), el('span', {}, t('dashboard.checkUpdate') || 'Check for Updates'));

    const updateStatusWrap = el('div', {class: 'about-update-status', style: 'margin-top: 0.5rem;'});
    bindOfflineUpdateButton(checkBtn);

    checkBtn.onclick = async () => {
        checkBtn.disabled = true;
        checkBtn.textContent = t('dashboard.checkingUpdate') || 'Checking...';
        try {
            const data = await getSharedSDK().system.checkUpdates();
            if (data && data.has_update) {
                updateStatusWrap.replaceChildren(
                    el('div', {
                            class: 'about-update-alert',
                            style: 'color: var(--primary); margin-top: 0.5rem; font-weight: 600;'
                        },
                        t('dashboard.hasNewVersion', {version: String(data.latest_version ?? "")}) || `New version available: ${data.latest_version}`
                    )
                );
                if (await showConfirm(t('dashboard.confirmDownload', {version: String(data.latest_version ?? "")}) || `Download update ${data.latest_version}?`)) {
                    await getSharedSDK().system.installUpdate();
                    showAlert(t('dashboard.downloadingBg') || 'Update download started', 'success');
                }
            } else {
                updateStatusWrap.replaceChildren(
                    el('div', {style: 'color: var(--muted); margin-top: 0.5rem;'},
                        t('updaterNotice.currentTitle') || 'RenoP is up to date.'
                    )
                );
            }
        } catch (e) {
            showAlert(caughtErrorMessage(e as Error, 'dashboard.checkUpdateFailed'), 'error');
        } finally {
            checkBtn.disabled = false;
            checkBtn.replaceChildren(createIcon('download'), el('span', {}, t('dashboard.checkUpdate') || 'Check for Updates'));
        }
    };

    fields.appendChild(createFieldRow(t('settings.updateCheck') || 'Update Check', '', el('div', {}, checkBtn, updateStatusWrap)));

    versionSection.appendChild(header);
    versionSection.appendChild(fields);
    wrap.appendChild(versionSection);
    container.replaceChildren(wrap);

    // Fetch version status
    try {
        const status = await getSharedSDK().system.getInstanceStatus();
        if (status) {
            softwareVerVal.textContent = status.software_version || status.version || 'dev';
            releaseVerVal.textContent = status.release_version || status.version || 'dev';
            buildVerVal.textContent = status.build_version || 'dev';
        }
    } catch {
        // Fallback
    }
}
