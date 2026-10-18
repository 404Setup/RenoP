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
import {createToggle} from '@renop/ui/toggle';
import {fetchProto, putProto} from './api.js';
import {PublicationQuotaOverrideRequest, PublicationQuotaStatus} from '@renop/proto';
import {showAlert} from './alert.js';
import {createIcon, RenopDialog, runButtonAction} from './components.js';
import {t} from './i18n.js';
import {caughtErrorMessage, localizedResponseError} from './response-errors.js';
import {formatBytes} from './browser/utils.js';

const mebibyte = 1024 * 1024;

export interface PublicationQuotaStatusData {
    files_used?: number | string;
    files_reserved?: number | string;
    bytes_used?: number | string;
    bytes_reserved?: number | string;
    publications_used?: number | string;
    publications_reserved?: number | string;
    file_limit?: number | string;
    byte_limit?: number | string;
    publication_limit?: number | string;
    unlimited?: boolean;
    period?: string;
    inherited?: boolean;
}

export interface PublicationQuotaPanelOptions {
    editable?: boolean;
    onEdit?: (() => void) | null;
}

export interface PublicationQuotaDialogOptions {
    ownerType: 'user' | 'super_team';
    ownerKey: string;
    onSaved?: ((saved: PublicationQuotaStatusData) => void) | null;
}

/**
 * Build the API path for one publication quota owner.
 */
function quotaURL(ownerType: 'user' | 'super_team', ownerKey: string): string {
    const segment = ownerType === 'super_team' ? 'super-teams' : 'users';
    return `/api/publication-quota/${segment}/${encodeURIComponent(ownerKey)}`;
}

/**
 * Return one localized quota period label.
 */
function periodLabel(period: string | undefined): string {
    return t(`publicationQuota.period.${period || 'month'}`);
}

/**
 * Create one compact usage metric.
 */
function quotaMetric(label: string, value: string, ratio: number): HTMLElement {
    const percent = Math.max(0, Math.min(100, ratio * 100));
    return el('div', {class: 'publication-quota-metric'},
        el('span', {class: 'publication-quota-metric-label'}, label),
        el('strong', {}, value),
        el('span', {class: 'publication-quota-track', 'aria-hidden': 'true'},
            el('span', {style: {width: `${percent}%`}})
        )
    );
}

/**
 * Render publication quota usage for a profile or global team.
 */
export function createPublicationQuotaPanel(
    status: PublicationQuotaStatusData | null | undefined,
    {editable = false, onEdit = null}: PublicationQuotaPanelOptions = {}
): HTMLElement | null {
    if (!status) return null;
    const files = Number(status.files_used || 0) + Number(status.files_reserved || 0);
    const bytes = Number(status.bytes_used || 0) + Number(status.bytes_reserved || 0);
    const publications = Number(status.publications_used || 0) + Number(status.publications_reserved || 0);
    const fileLimit = Math.max(0, Number(status.file_limit) || 0);
    const byteLimit = Math.max(0, Number(status.byte_limit) || 0);
    const publicationLimit = Math.max(0, Number(status.publication_limit) || 0);
    const headerActions = editable && typeof onEdit === 'function'
        ? el('button', {
            type: 'button', class: 'pill-btn pill-btn--soft pill-btn--sm', onclick: onEdit
        }, createIcon('edit'), el('span', {}, t('publicationQuota.adjust')))
        : null;
    const badge = status.unlimited
        ? el('span', {class: 'publication-quota-badge is-unlimited'}, t('publicationQuota.unlimited'))
        : el('span', {class: 'publication-quota-badge'}, periodLabel(status.period));
    return el('section', {class: 'publication-quota-panel'},
        el('header', {class: 'publication-quota-header'},
            el('div', {}, el('h3', {}, createIcon('database'), t('publicationQuota.title')),
                el('p', {}, t('publicationQuota.subtitle'))),
            el('div', {class: 'publication-quota-header-actions'}, badge, headerActions)
        ),
        status.unlimited ? el('div', {class: 'publication-quota-unlimited'},
            createIcon('success'), el('span', {}, t('publicationQuota.unlimitedHint'))
        ) : el('div', {class: 'publication-quota-grid'},
            quotaMetric(t('publicationQuota.files'), `${files} / ${fileLimit}`, fileLimit ? files / fileLimit : 1),
            quotaMetric(t('publicationQuota.storage'), `${formatBytes(bytes)} / ${formatBytes(byteLimit)}`,
                byteLimit ? bytes / byteLimit : 1),
            quotaMetric(t('publicationQuota.publications'), `${publications} / ${publicationLimit}`,
                publicationLimit ? publications / publicationLimit : 1)
        ),
        status.inherited ? el('small', {class: 'publication-quota-inherited'},
            t('publicationQuota.inherited')) : null
    );
}

/**
 * Open the administrator quota editor for one account or global team.
 */
export async function openPublicationQuotaDialog({
                                                     ownerType,
                                                     ownerKey,
                                                     onSaved = null
                                                 }: PublicationQuotaDialogOptions): Promise<void> {
    let status: PublicationQuotaStatusData;
    try {
        const {response, data} = await fetchProto(quotaURL(ownerType, ownerKey), PublicationQuotaStatus);
        if (!response.ok || !data) throw await localizedResponseError(response, 'publicationQuota.loadFailed');
        status = data as PublicationQuotaStatusData;
    } catch (err) {
        const error = err as Error;
        showAlert(caughtErrorMessage(error, 'publicationQuota.loadFailed'), 'error');
        return;
    }

    let inherited = Boolean(status.inherited);
    let unlimited = Boolean(status.unlimited);
    let period = status.period || 'month';
    const fileInput = el('input', {
        class: 'profile-input',
        type: 'number',
        min: '0',
        max: '10000000',
        step: '1',
        value: String(status.file_limit ?? 600)
    }) as HTMLInputElement;
    const byteInput = el('input', {
        class: 'profile-input',
        type: 'number',
        min: '0',
        max: String(1 << 30),
        step: '1',
        value: String(Math.round(Number(status.byte_limit || 0) / mebibyte))
    }) as HTMLInputElement;
    const publicationInput = el('input', {
        class: 'profile-input',
        type: 'number',
        min: '0',
        max: '1000000',
        step: '1',
        value: String(status.publication_limit ?? 20)
    }) as HTMLInputElement;

    const activateOverride = (): void => {
        if (!inherited) return;
        inherited = false;
        if (inheritToggle) inheritToggle.checked = false;
    };

    const periodSelect = makeCustomSelect([
        {value: 'day', label: periodLabel('day')},
        {value: 'week', label: periodLabel('week')},
        {value: 'month', label: periodLabel('month')},
        {value: 'lifetime', label: periodLabel('lifetime')},
    ], period, (value: string) => {
        period = value;
        activateOverride();
    });

    const fields = el('div', {class: 'publication-quota-form-fields'},
        el('label', {}, el('span', {}, t('publicationQuota.filesLimit')), fileInput),
        el('label', {}, el('span', {}, t('publicationQuota.storageLimitMiB')), byteInput),
        el('label', {}, el('span', {}, t('publicationQuota.publicationLimit')), publicationInput),
        el('label', {}, el('span', {}, t('publicationQuota.period')), periodSelect)
    );

    const syncDisabled = (): void => {
        const disabled = unlimited;
        for (const input of [fileInput, byteInput, publicationInput]) input.disabled = disabled;
        periodSelect.classList.toggle('is-disabled', disabled);
        periodSelect.setAttribute('aria-disabled', String(disabled));
        const periodButton = periodSelect.querySelector('button') as HTMLButtonElement | null;
        if (periodButton) periodButton.disabled = disabled;
    };

    const inheritToggle = createToggle(inherited, (checked: boolean) => {
        inherited = checked;
        if (checked) {
            unlimited = false;
            unlimitedToggle.checked = false;
        }
        syncDisabled();
    }) as HTMLInputElement & HTMLElement;

    const unlimitedToggle = createToggle(unlimited, (checked: boolean) => {
        activateOverride();
        unlimited = checked;
        syncDisabled();
    }) as HTMLInputElement & HTMLElement;

    for (const input of [fileInput, byteInput, publicationInput]) {
        input.addEventListener('input', activateOverride);
    }
    syncDisabled();

    void RenopDialog.show({
        id: 'publication-quota-dialog',
        maxWidth: '620px',
        icon: 'database',
        title: t('publicationQuota.editTitle', {owner: ownerKey}),
        body: el('div', {class: 'publication-quota-form'},
            createPublicationQuotaPanel(status) as HTMLElement,
            el('div', {class: 'publication-quota-toggle-row'},
                el('span', {}, el('strong', {}, t('publicationQuota.useDefaults')),
                    el('small', {}, t('publicationQuota.useDefaultsHint'))), inheritToggle),
            el('div', {class: 'publication-quota-toggle-row'},
                el('span', {}, el('strong', {}, t('publicationQuota.unlimited')),
                    el('small', {}, t('publicationQuota.unlimitedAdminHint'))), unlimitedToggle),
            fields
        ),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<string | boolean | null>) => dialog.close(false)
            },
            {
                text: t('common.save'),
                className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<string | boolean | null>) => {
                    const target = event.currentTarget as HTMLElement | null;
                    if (!target) return;
                    void runButtonAction(target, async () => {
                        const fileLimit = Number(fileInput.value);
                        const byteLimitMiB = Number(byteInput.value);
                        const publicationLimit = Number(publicationInput.value);
                        if (!inherited && (!Number.isSafeInteger(fileLimit) || fileLimit < 0 ||
                            !Number.isSafeInteger(byteLimitMiB) || byteLimitMiB < 0 ||
                            !Number.isSafeInteger(publicationLimit) || publicationLimit < 0)) {
                            showAlert(t('publicationQuota.invalid'), 'error');
                            return;
                        }
                        const payload: Record<string, string | number | boolean> = inherited ? {} : {
                            file_limit: fileLimit,
                            byte_limit: byteLimitMiB * mebibyte,
                            publication_limit: publicationLimit,
                            period,
                            unlimited,
                        };
                        try {
                            const {
                                response,
                                data: saved
                            } = await putProto(quotaURL(ownerType, ownerKey), PublicationQuotaOverrideRequest, payload, PublicationQuotaStatus);
                            if (!response.ok || !saved) throw await localizedResponseError(response, 'publicationQuota.saveFailed');
                            dialog.close(true);
                            showAlert(t('publicationQuota.saved'), 'success');
                            if (typeof onSaved === 'function') onSaved(saved as PublicationQuotaStatusData);
                        } catch (err) {
                            const error = err as Error;
                            showAlert(caughtErrorMessage(error, 'publicationQuota.saveFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
}
