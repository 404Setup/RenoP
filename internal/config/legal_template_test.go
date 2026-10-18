/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package config

import (
	"strings"
	"testing"
)

func TestDefaultLegalTemplatesDiscloseSecurityAndCopyrightProcedures(t *testing.T) {
	for _, text := range []string{"DMCA", "counter-notification", "designated agent", "Repeat Infringement", "safe harbor"} {
		if !strings.Contains(defaultLegalNotice, text) {
			t.Fatalf("missing copyright template requirement: %s", text)
		}
	}
	for _, text := range []string{"90 days", "30 days", "Europe", "fingerprints", "backup expiry"} {
		if !strings.Contains(defaultPrivacyPolicy, text) {
			t.Fatalf("missing privacy template requirement: %s", text)
		}
	}
}
