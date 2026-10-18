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
import {buildInput, createSection} from '../cfg-ui.js';
import {createCallout, createFieldRow, createIcon, createToggleRow} from '../components.js';
import {t} from '../i18n.js';
import {renderIndexSettings} from './index.js';

/**
 * Renders storage domain settings (path, Javadoc preview, size limits).
 * @param {HTMLElement} container - Form container element.
 * @param {object} data - StorageConfig fields.
 * @param {() => void} changed - Callback to notify settings change.
 * @returns {void}
 */
export function renderStorageSettings(container: HTMLElement, data: any, changed: () => void): void {
    const currentConfig = data;
    const wrap = el('div', {class: 'cfg-layout'});

    const storageSection = createSection(
        createIcon('storage'),
        t('settings.fileStorage'),
        t('settings.fileStorageDesc')
    );
    const fields = storageSection.querySelector('.cfg-fields') as HTMLElement;

    const pathInput = buildInput('text', data.storage_path, '/var/renop/storage', e => {
        currentConfig.storage_path = e.target.value;
        changed();
    });
    fields.appendChild(createFieldRow(t('settings.storagePath'), t('settings.storagePathHint'), pathInput));

    const callout = createCallout('info', t('settings.storagePathWarning'), 'info');
    storageSection.appendChild(callout);

    fields.appendChild(createToggleRow(
        t('settings.enableJavadocPreview'),
        t('settings.enableJavadocPreviewDesc'),
        data.enable_javadoc_preview === true,
        checked => {
            currentConfig.enable_javadoc_preview = checked;
            changed();
        }
    ));

    const javadocPathInput = buildInput('text', data.javadoc_extract_path || '', t('settings.javadocExtractPathHint'), e => {
        currentConfig.javadoc_extract_path = e.target.value;
        changed();
    });
    fields.appendChild(createFieldRow(t('settings.javadocExtractPath'), t('settings.javadocExtractPathHint'), javadocPathInput));

    const maxJavadocSizeInput = buildInput('number', data.max_javadoc_size_mb, '256', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1) return;
        currentConfig.max_javadoc_size_mb = Math.trunc(n);
        changed();
    });
    fields.appendChild(createFieldRow(t('settings.maxJavadocSize'), t('settings.maxJavadocSizeHint'), maxJavadocSizeInput));

    fields.appendChild(createToggleRow(
        t('settings.enableCargodocPreview'),
        t('settings.enableCargodocPreviewDesc'),
        data.enable_cargodoc_preview === true,
        checked => {
            currentConfig.enable_cargodoc_preview = checked;
            changed();
        }
    ));

    const cargodocPathInput = buildInput('text', data.cargodoc_extract_path || '', t('settings.cargodocExtractPathHint'), e => {
        currentConfig.cargodoc_extract_path = e.target.value;
        changed();
    });
    fields.appendChild(createFieldRow(t('settings.cargodocExtractPath'), t('settings.cargodocExtractPathHint'), cargodocPathInput));

    const maxCargodocSizeInput = buildInput('number', data.max_cargodoc_size_mb, '256', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1) return;
        currentConfig.max_cargodoc_size_mb = Math.trunc(n);
        changed();
    });
    fields.appendChild(createFieldRow(t('settings.maxCargodocSize'), t('settings.maxCargodocSizeHint'), maxCargodocSizeInput));

    wrap.appendChild(storageSection);
    container.appendChild(wrap);
    renderIndexSettings(container);
}
