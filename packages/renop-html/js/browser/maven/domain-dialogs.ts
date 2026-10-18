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
import {t} from '../../i18n.ts';
import {showAlert, showConfirm} from '../../alert.ts';
import {RenopDialog, runButtonAction} from '../../components.ts';
import {apiRequest} from '../../api.ts';
import {createSuperTeamBindingField} from '../../super-team-selector.ts';
import {caughtErrorMessage, localizedResponseError, responseErrorMessage} from '../../response-errors.ts';
import {SUPER_TEAM_ERROR_KEYS} from '../../super-team-errors.ts';
import type {MavenDomain} from './types.ts';

/**
 * Open the modal to register a new Maven namespace with optional super-team binding.
 * @param onCreated - Optional callback invoked with the created domain payload.
 */
export function openCreateDomainDialog(onCreated?: (created: MavenDomain) => void | Promise<void>): void {
    const input = el('input', {
        type: 'text', class: 'profile-input', maxlength: '253', autocomplete: 'off',
        placeholder: t('maven.domainPlaceholder')
    }) as HTMLInputElement;
    const hint = el('p', {class: 'maven-dialog-hint'}, t('maven.domainCreateHint'));
    const teamBinding = createSuperTeamBindingField();
    RenopDialog.show({
        id: 'maven-domain-create-dialog',
        maxWidth: '520px',
        icon: 'network',
        title: t('maven.createDomain'),
        subtitle: t('maven.createDomainSubtitle'),
        body: el('div', {class: 'maven-dialog-form'}, input,
            el('label', {}, el('span', {}, t('superTeam.domainOwner')), teamBinding.element,
                el('small', {}, t('superTeam.bindingHint'))), hint),
        footer: [
            {
                text: t('common.cancel'),
                className: 'action-btn',
                onClick: (_event: Event, dialog: RenopDialog<unknown>) => dialog.close(false)
            },
            {
                text: t('maven.createDomain'), className: 'action-btn primary-btn',
                onClick: async (event: Event, dialog: RenopDialog<unknown>) => {
                    const domain = input.value.trim().toLowerCase();
                    if (!domain) {
                        input.focus();
                        return;
                    }
                    const button = event.currentTarget as HTMLElement;
                    await runButtonAction(button, async () => {
                        try {
                            await teamBinding.ready;
                            const response = await apiRequest('/api/maven/domains', {
                                method: 'POST', headers: {'Content-Type': 'application/json'},
                                body: JSON.stringify({domain, super_team_prefix: teamBinding.value()})
                            });
                            if (!response.ok) {
                                const error = await localizedResponseError(
                                    response, 'maven.createDomainFailed', {}, SUPER_TEAM_ERROR_KEYS);
                                showAlert(caughtErrorMessage(error, 'maven.createDomainFailed'), 'error');
                                return;
                            }
                            const created = (await response.json()) as MavenDomain;
                            dialog.close(true);
                            showAlert(t(created.claim_status === 'pending'
                                ? 'maven.claimReviewSubmitted' : 'maven.domainCreated'), 'success');
                            if (typeof onCreated === 'function') await onCreated(created);
                        } catch (error) {
                            console.error('Failed to create Maven domain', error);
                            showAlert(caughtErrorMessage(error, 'maven.createDomainFailed'), 'error');
                        }
                    });
                }
            }
        ]
    });
    requestAnimationFrame(() => input.focus());
}

/**
 * Trigger immediate DNS/OAuth namespace verification check.
 */
export async function triggerDomainVerification(
    domain: MavenDomain,
    button: HTMLElement,
    onVerified: () => void | Promise<void>
): Promise<void> {
    await runButtonAction(button, async () => {
        const verifyResponse = await apiRequest(`/api/maven/domains/${encodeURIComponent(domain.domain)}/verify`, {method: 'POST'});
        if (!verifyResponse.ok) {
            showAlert(t(verifyResponse.status === 429 ? 'maven.verifyRateLimited' : 'maven.verifyFailed'), 'error');
            return;
        }
        const verified = await verifyResponse.json();
        showAlert(t(verified.claim_status === 'pending'
            ? 'maven.claimReviewSubmitted' : 'maven.verifySuccess'), 'success');
        await onVerified();
    });
}

/**
 * Staff-level administrative verification bypass for DNS/OAuth namespaces.
 */
export async function triggerForceVerification(
    domain: MavenDomain,
    button: HTMLElement,
    onVerified: () => void | Promise<void>
): Promise<void> {
    if (!(await showConfirm(t('maven.forceVerifyConfirm', {domain: domain.domain})))) return;
    await runButtonAction(button, async () => {
        const verifyResponse = await apiRequest(`/api/maven/domains/${encodeURIComponent(domain.domain)}/verify/force`, {method: 'POST'});
        if (!verifyResponse.ok) {
            showAlert(await responseErrorMessage(verifyResponse, 'maven.forceVerifyFailed'), 'error');
        } else {
            showAlert(t('maven.forceVerifySuccess'), 'success');
            await onVerified();
        }
    });
}

/**
 * Handle staff-level approval or rejection of released-namespace claims.
 */
export async function submitClaimDecision(
    domain: MavenDomain,
    decision: 'approved' | 'rejected',
    button: HTMLElement,
    onDecided: () => void | Promise<void>
): Promise<void> {
    const approve = decision === 'approved';
    if (!approve && !(await showConfirm(t('maven.claimRejectConfirm', {domain: domain.domain}), {danger: true}))) {
        return;
    }
    await runButtonAction(button, async () => {
        const reviewResponse = await apiRequest(
            `/api/maven/domains/${encodeURIComponent(domain.domain)}/claim`, {
                method: 'PUT', headers: {'Content-Type': 'application/json'},
                body: JSON.stringify({decision})
            });
        if (!reviewResponse.ok) {
            showAlert(await responseErrorMessage(reviewResponse, 'maven.claimReviewFailed'), 'error');
            return;
        }
        showAlert(t(approve ? 'maven.claimApproved' : 'maven.claimRejected'), 'success');
        await onDecided();
    });
}

/**
 * Close domain, reserving it for 31-day grace period before re-release.
 */
export async function submitCloseDomain(
    domain: MavenDomain,
    onClosed: () => void | Promise<void>
): Promise<void> {
    if (!(await showConfirm(t('maven.closeDomainConfirm', {domain: domain.domain}), {danger: true}))) {
        return;
    }
    const closeResponse = await apiRequest(
        `/api/maven/domains/${encodeURIComponent(domain.domain)}/close`, {method: 'POST'});
    if (!closeResponse.ok) {
        showAlert(await responseErrorMessage(closeResponse, 'maven.closeDomainFailed'), 'error');
    } else {
        showAlert(t('maven.domainClosedSuccess'), 'success');
        await onClosed();
    }
}

/**
 * Permanently delete domain without grace reservation (admin only).
 */
export async function submitForceDeleteDomain(
    domain: MavenDomain,
    onDeleted: () => void | Promise<void>
): Promise<void> {
    if (!(await showConfirm(t('maven.confirmForceRemoveDomain', {domain: domain.domain}), {danger: true}))) {
        return;
    }
    const deleteResponse = await apiRequest(
        `/api/maven/domains/${encodeURIComponent(domain.domain)}/force`, {method: 'DELETE'});
    if (!deleteResponse.ok) {
        showAlert(await responseErrorMessage(deleteResponse, 'maven.forceRemoveDomainFailed'), 'error');
    } else {
        showAlert(t('maven.forceRemoveDomainSuccess'), 'success');
        await onDeleted();
    }
}
