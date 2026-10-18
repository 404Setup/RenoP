/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {fetchProto, postProto} from './api.js';
import {TrafficQuotaStatus} from '@renop/proto';
import {createFieldRow, RenopDialog, runUIAction} from './components.js';
import {showAlert, showConfirm} from './alert.js';
import {t} from './i18n.js';
import {caughtErrorMessage, localizedResponseError} from './response-errors.js';
import {formatTimestamp} from './time.js';
import {writeClipboardText} from './clipboard.js';
import {getSharedSDK} from './sdk-client.js';
import {
    navigateToTrafficCardCreate,
    navigateToTrafficCardStatus,
    navigateToTrafficLogs,
} from './subpage-routes.js';

export interface TrafficToolsUI {
    fetchProto: typeof fetchProto;
    postProto: typeof postProto;
    TrafficQuotaStatus: typeof TrafficQuotaStatus;
    RenopDialog: typeof RenopDialog;
    createFieldRow: typeof createFieldRow;
    runUIAction: typeof runUIAction;
    showAlert: typeof showAlert;
    showConfirm: typeof showConfirm;
    t: typeof t;
    caughtErrorMessage: typeof caughtErrorMessage;
    localizedResponseError: typeof localizedResponseError;
    formatTimestamp: typeof formatTimestamp;
    writeClipboardText: typeof writeClipboardText;
    getTrafficLogs: (cursor?: string) => ReturnType<ReturnType<typeof getSharedSDK>['traffic']['getLogs']>;
    listResetCards: (all?: boolean) => ReturnType<ReturnType<typeof getSharedSDK>['traffic']['listResetCards']>;
    useResetCard: (id: string) => ReturnType<ReturnType<typeof getSharedSDK>['traffic']['useResetCard']>;
    claimCard: (code: string, commit?: boolean) => ReturnType<ReturnType<typeof getSharedSDK>['traffic']['claimCard']>;
    createResetCards: (req: Parameters<ReturnType<typeof getSharedSDK>['traffic']['createResetCards']>[0]) => ReturnType<ReturnType<typeof getSharedSDK>['traffic']['createResetCards']>;
}

const ui: TrafficToolsUI = {
    fetchProto, postProto, TrafficQuotaStatus, RenopDialog, createFieldRow, runUIAction,
    showAlert, showConfirm, t, caughtErrorMessage, localizedResponseError, formatTimestamp,
    writeClipboardText,
    getTrafficLogs: (cursor) => getSharedSDK().traffic.getLogs(cursor),
    listResetCards: (all) => getSharedSDK().traffic.listResetCards(all),
    useResetCard: (id) => getSharedSDK().traffic.useResetCard(id),
    claimCard: (code, commit) => getSharedSDK().traffic.claimCard(code, commit),
    createResetCards: (req) => getSharedSDK().traffic.createResetCards(req)
};

export async function openResetCards(onChanged?: () => void): Promise<void> {
    return (await import('./traffic-reset-cards.js')).openResetCards(ui, onChanged);
}

export async function openCreateResetCards(): Promise<void> {
    navigateToTrafficCardCreate();
}

export async function openAdminResetCards(cardId: string = ''): Promise<void> {
    navigateToTrafficCardStatus(cardId);
}

export async function openTrafficLogs(): Promise<void> {
    navigateToTrafficLogs();
}
