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
    OAuthApplicationActionData,
    OAuthApplicationData,
    OAuthApplicationListData,
    OAuthApplicationRequestData,
    OAuthApplicationResultData,
    OAuthAuthorizationDetailsData,
    OAuthClientMetadataData,
    OAuthConsentRequestData,
    OAuthGrantData,
    OAuthGrantListData,
    OAuthRedirectData,
    OAuthServerSettingsData,
    ProtoCodec,
} from './proto-types.d.ts';

export const OAuthServerSettings: ProtoCodec<OAuthServerSettingsData>;
export const OAuthClientMetadata: ProtoCodec<OAuthClientMetadataData>;
export const OAuthApplication: ProtoCodec<OAuthApplicationData>;
export const OAuthApplicationRequest: ProtoCodec<OAuthApplicationRequestData>;
export const OAuthApplicationResult: ProtoCodec<OAuthApplicationResultData>;
export const OAuthApplicationList: ProtoCodec<OAuthApplicationListData>;
export const OAuthApplicationAction: ProtoCodec<OAuthApplicationActionData>;
export const OAuthAuthorizationDetails: ProtoCodec<OAuthAuthorizationDetailsData>;
export const OAuthConsentRequest: ProtoCodec<OAuthConsentRequestData>;
export const OAuthRedirect: ProtoCodec<OAuthRedirectData>;
export const OAuthGrant: ProtoCodec<OAuthGrantData>;
export const OAuthGrantList: ProtoCodec<OAuthGrantListData>;
