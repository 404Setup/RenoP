/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {postProto} from './api.js';
import {t} from './i18n.js';
import {LoginApprovalRequest} from '@renop/proto';

export interface ApprovalParameters {
    account: string;
    challenge: string;
}

const form = document.getElementById('login-approval-form') as HTMLFormElement | null;
const errorBox = document.getElementById('login-approval-error') as HTMLElement;
const resultBox = document.getElementById('login-approval-result') as HTMLElement;
const allowButton = document.getElementById('login-approval-allow') as HTMLButtonElement;
const denyButton = document.getElementById('login-approval-deny') as HTMLButtonElement;

let initialized = false;
let submitting = false;
let complete = false;
let pageGeneration = 0;
let activePage = false;

function approvalParameters(): ApprovalParameters {
    const hash = window.location.hash.startsWith('#') ? window.location.hash.slice(1) : window.location.hash;
    const parameters = new URLSearchParams(hash);
    return {account: parameters.get('account') || '', challenge: parameters.get('challenge') || ''};
}

function clearFragment(): void {
    window.history.replaceState(null, '', window.location.pathname + window.location.search);
}

function showError(message: string): void {
    errorBox.textContent = message;
    errorBox.hidden = false;
    resultBox.hidden = true;
}

async function submitApproval(allow: boolean): Promise<void> {
    if (submitting || complete) return;
    const generation = pageGeneration;
    const {account, challenge} = approvalParameters();
    if (!/^[^\s]{1,64}$/.test(account) || !/^[A-Za-z0-9_-]{43}$/.test(challenge)) {
        showError(t('loginApproval.invalid'));
        return;
    }
    submitting = true;
    allowButton.disabled = denyButton.disabled = true;
    try {
        let response: Response;
        try {
            ({response} = await postProto('/api/auth/login-approval', LoginApprovalRequest, {
                account,
                challenge,
                allow
            }));
        } catch {
            if (generation !== pageGeneration || !activePage) return;
            showError(t('loginApproval.failed'));
            return;
        }
        if (generation !== pageGeneration || !activePage) return;
        if (!response.ok) {
            showError(t(response.status === 400 ? 'loginApproval.invalid' : 'loginApproval.failed'));
            return;
        }
        complete = true;
        errorBox.hidden = true;
        resultBox.textContent = t('loginApproval.complete');
        resultBox.hidden = false;
        clearFragment();
    } finally {
        if (generation === pageGeneration) {
            submitting = false;
            allowButton.disabled = denyButton.disabled = complete;
        }
    }
}

export function updateLoginApprovalPage(active: boolean, entering = false): void {
    activePage = active;
    if (!active || entering) {
        pageGeneration++;
        submitting = false;
    }
    if (!active || (!entering && initialized)) return;
    initialized = true;
    complete = false;
    errorBox.hidden = true;
    resultBox.hidden = true;
    allowButton.disabled = false;
    denyButton.disabled = false;
    const {account, challenge} = approvalParameters();
    if (!/^[^\s]{1,64}$/.test(account) || !/^[A-Za-z0-9_-]{43}$/.test(challenge)) {
        showError(t('loginApproval.invalid'));
        allowButton.disabled = true;
        denyButton.disabled = true;
    }
}

allowButton?.addEventListener('click', () => void submitApproval(true));
denyButton?.addEventListener('click', () => void submitApproval(false));
form?.addEventListener('submit', event => event.preventDefault());
