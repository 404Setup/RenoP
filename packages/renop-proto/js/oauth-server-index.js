/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {renop} from './oauth-server.js';

const messages = renop.api.v1;
export const OAuthServerSettings = messages.OAuthServerSettings;
export const OAuthClientMetadata = messages.OAuthClientMetadata;
export const OAuthApplication = messages.OAuthApplication;
export const OAuthApplicationRequest = messages.OAuthApplicationRequest;
export const OAuthApplicationResult = messages.OAuthApplicationResult;
export const OAuthApplicationList = messages.OAuthApplicationList;
export const OAuthApplicationAction = messages.OAuthApplicationAction;
export const OAuthAuthorizationDetails = messages.OAuthAuthorizationDetails;
export const OAuthConsentRequest = messages.OAuthConsentRequest;
export const OAuthRedirect = messages.OAuthRedirect;
export const OAuthGrant = messages.OAuthGrant;
export const OAuthGrantList = messages.OAuthGrantList;
