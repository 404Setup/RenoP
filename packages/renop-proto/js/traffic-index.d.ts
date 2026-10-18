/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import type {
    ProtoCodec,
    TrafficLogListData,
    TrafficResetCardActionResponseData,
    TrafficResetCardAssignRequestData,
    TrafficResetCardClaimData,
    TrafficResetCardData,
    TrafficResetCardListData,
    TrafficResetCardRequestData,
} from './proto-types.d.ts';

export type {
    ProtoCodec,
    TrafficLogListData,
    TrafficResetCardActionResponseData,
    TrafficResetCardAssignRequestData,
    TrafficResetCardClaimData,
    TrafficResetCardData,
    TrafficResetCardListData,
    TrafficResetCardRequestData,
};

export const TrafficLogList: ProtoCodec<TrafficLogListData>;
export const TrafficResetCard: ProtoCodec<TrafficResetCardData>;
export const TrafficResetCardList: ProtoCodec<TrafficResetCardListData>;
export const TrafficResetCardRequest: ProtoCodec<TrafficResetCardRequestData>;
export const TrafficResetCardClaim: ProtoCodec<TrafficResetCardClaimData>;
export const TrafficResetCardAssignRequest: ProtoCodec<TrafficResetCardAssignRequestData>;
export const TrafficResetCardActionResponse: ProtoCodec<TrafficResetCardActionResponseData>;
