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
import {makeCustomSelect} from '@renop/ui/custom-select';
import {animateFieldsToggle, buildInput, createSection} from '../cfg-ui.js';
import {createFieldRow, createIcon, createToggleRow} from '../components.js';
import {t} from '../i18n.js';
import {apiRequest, decodeProtoResponse} from '../api.js';
import {IPDatabaseConfig} from '@renop/proto';
import {showAlert} from '../alert.js';
import {caughtErrorMessage, localizedResponseError} from '../response-errors.js';

/** Render the shared IP information service settings and MMDB upload. */
export function renderIPDatabaseSettings(container: HTMLElement, data: any, changed: () => void): void {
    const section = createSection(createIcon('network'), t('ipDatabase.title'), t('ipDatabase.description'));
    const fields = section.querySelector('.cfg-fields') as HTMLElement;

    const mmdbFields = el('div', {class: 'cfg-fields'});
    const apiFields = el('div', {class: 'cfg-fields'});

    function updateModeVisibility(selectedMode: string, animate = true) {
        const showMmdb = selectedMode === 'mmdb';
        const showApi = selectedMode === 'api';
        if (!animate) {
            mmdbFields.hidden = !showMmdb;
            mmdbFields.style.display = showMmdb ? '' : 'none';
            mmdbFields.inert = !showMmdb;
            (mmdbFields as any)._fieldsVisible = showMmdb;

            apiFields.hidden = !showApi;
            apiFields.style.display = showApi ? '' : 'none';
            apiFields.inert = !showApi;
            (apiFields as any)._fieldsVisible = showApi;
        } else {
            animateFieldsToggle(mmdbFields, showMmdb);
            animateFieldsToggle(apiFields, showApi);
        }
    }

    const mode = makeCustomSelect(['disabled', 'mmdb', 'api'].map(value => ({
        value,
        label: t(`ipDatabase.mode.${value}`)
    })),
        data.mode || 'disabled', value => {
            data.mode = value;
            updateModeVisibility(value, true);
            changed();
        });
    fields.append(createFieldRow(t('ipDatabase.mode'), '', mode));

    // MMDB mode fields: styled file upload picker
    const uploadInput = el('input', {type: 'file', accept: '.mmdb', hidden: true}) as HTMLInputElement;
    const uploadBtn = el('button', {
        type: 'button',
        class: 'pill-btn pill-btn--soft pill-btn--sm'
    }, createIcon('upload'), el('span', {}, t('ipDatabase.upload') || 'Upload MMDB'));
    const fileBadge = el('span', {class: `cfg-badge ${data.mmdb_filename ? 'cfg-badge--success' : ''}`}, data.mmdb_filename || t('common.none'));
    const pickerContainer = el('div', {
            style: {
                display: 'inline-flex',
                alignItems: 'center',
                gap: '0.75rem',
                flexWrap: 'wrap'
            }
        },
        uploadInput,
        uploadBtn,
        fileBadge
    );

    uploadBtn.addEventListener('click', () => uploadInput.click());
    uploadInput.addEventListener('change', async () => {
        const file = uploadInput.files?.[0];
        if (!file) return;
        (uploadBtn as HTMLButtonElement).disabled = true;
        try {
            const body = new FormData();
            body.append('file', file);
            const response = await apiRequest('/api/settings/ip-database/mmdb', {method: 'POST', body});
            if (!response.ok) throw await localizedResponseError(response, 'settings.saveFailed');
            const result = await decodeProtoResponse(response, IPDatabaseConfig);
            Object.assign(data, result);
            fileBadge.textContent = data.mmdb_filename || file.name;
            fileBadge.className = 'cfg-badge cfg-badge--success';
            changed();
            showAlert(t('settings.savedSuccess'), 'success');
        } catch (error) {
            showAlert(caughtErrorMessage(error as Error, 'settings.saveFailed'), 'error');
        } finally {
            (uploadBtn as HTMLButtonElement).disabled = false;
            uploadInput.value = '';
        }
    });
    mmdbFields.append(createFieldRow(t('ipDatabase.mmdb'), '', pickerContainer));

    // API mode fields
    for (const [key, type] of [['vendor', 'text'], ['api_endpoint', 'url'], ['api_key', 'password'], ['cache_ttl_seconds', 'number']]) {
        const input = buildInput(type, data[key] ?? '', '', event => {
            const target = event.target as HTMLInputElement;
            data[key] = type === 'number' ? Number(target.value) : target.value;
            changed();
        });
        if (type === 'password') input.autocomplete = 'new-password';
        if (type === 'number') {
            input.min = '1';
            input.max = '31536000';
        }
        apiFields.append(createFieldRow(t(`ipDatabase.${key}`), key === 'api_key' && data.api_key_configured ? t('ipDatabase.secretConfigured') : '', input));
    }
    apiFields.append(createToggleRow(t('ipDatabase.clearKey'), '', data.clear_api_key === true, checked => {
        data.clear_api_key = checked;
        changed();
    }));

    fields.append(mmdbFields, apiFields);
    updateModeVisibility(data.mode || 'disabled', false);

    container.append(el('div', {class: 'cfg-layout'}, section));
}
