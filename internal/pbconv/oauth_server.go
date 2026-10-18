/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package pbconv

import (
	"renop/internal/config"
	"renop/internal/core"

	"github.com/404Setup/RenoP/pkg/pb"
)

func OAuthClientMessage(metadata *config.OAuthClientMetadata) *pb.OAuthClientMetadata {
	if metadata == nil {
		return nil
	}
	return &pb.OAuthClientMetadata{
		Name:         metadata.Name,
		Description:  metadata.Description,
		WebsiteUrl:   metadata.WebsiteURL,
		PrivacyUrl:   metadata.PrivacyURL,
		RedirectUris: metadata.RedirectURIs,
		Scopes:       metadata.Scopes,
		PublicClient: metadata.PublicClient,
	}
}

func OAuthClientFromMessage(metadata *pb.OAuthClientMetadata) config.OAuthClientMetadata {
	if metadata == nil {
		return config.OAuthClientMetadata{}
	}
	return config.OAuthClientMetadata{
		Name:         metadata.Name,
		Description:  metadata.Description,
		WebsiteURL:   metadata.WebsiteUrl,
		PrivacyURL:   metadata.PrivacyUrl,
		RedirectURIs: metadata.RedirectUris,
		Scopes:       metadata.Scopes,
		PublicClient: metadata.PublicClient,
	}
}

func OAuthApplicationMessage(application *core.OAuthApplication) *pb.OAuthApplication {
	if application == nil {
		return nil
	}
	return &pb.OAuthApplication{
		Id:               application.ID,
		OwnerId:          application.OwnerID,
		OwnerUsername:    application.OwnerUsername,
		OwnerNickname:    application.OwnerNickname,
		Revision:         application.Revision,
		Approved:         OAuthClientMessage(application.Approved),
		Pending:          OAuthClientMessage(application.Pending),
		Disabled:         application.Disabled,
		SecretConfigured: application.SecretHash != "",
		CreatedAt:        application.CreatedAt,
	}
}
