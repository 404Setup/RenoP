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
    APITokenDetailsData,
    APITokenListData,
    APITokenRequestData,
    APITokenResultData,
    APITokenScopesData,
    APITokenStateData,
    APITokenTargetValuesData,
    ProtoCodec,
    SecurityPasskeyResponseData,
    SecurityVerificationRequestData,
    SecurityVerificationResponseData,
    StatusOkData,
} from './proto-types.d.ts';

export type {
    APITokenDetailsData,
    APITokenListData,
    APITokenRequestData,
    APITokenResultData,
    APITokenScopesData,
    APITokenStateData,
    APITokenTargetValuesData,
    ProtoCodec,
    SecurityPasskeyResponseData,
    SecurityVerificationRequestData,
    SecurityVerificationResponseData,
    StatusOkData,
};

export const APITokenRequest: ProtoCodec<APITokenRequestData>;
export const APITokenList: ProtoCodec<APITokenListData>;
export const APITokenResult: ProtoCodec<APITokenResultData>;
export const APITokenState: ProtoCodec<APITokenStateData>;
export const APITokenScopes: ProtoCodec<APITokenScopesData>;
export const SecurityVerificationRequest: ProtoCodec<SecurityVerificationRequestData>;
export const SecurityVerificationResponse: ProtoCodec<SecurityVerificationResponseData>;
export const SecurityPasskeyResponse: ProtoCodec<SecurityPasskeyResponseData>;
export const StatusOk: ProtoCodec<StatusOkData>;
