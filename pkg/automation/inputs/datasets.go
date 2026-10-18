/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package inputs

type DomainSource struct {
	Repository string
	Commit     string
	Path       string
	SHA256     string
}

func DisposableSources() []DomainSource {
	return []DomainSource{
		{
			Repository: "disposable/disposable-email-domains",
			Commit:     "e4f846fdc7470c8ad127b54867ce2790bd4f9a45",
			Path:       "domains.txt",
			SHA256:     "c65415be8efc0802ba01d6382e0489df6df94ce1da674a3d00cf51284e6a1ed2",
		},
		{
			Repository: "disposable-email-domains/disposable-email-domains",
			Commit:     "8d5b14f53dff80842e841ee0ae14de2962cee66c",
			Path:       "disposable_email_blocklist.conf",
			SHA256:     "9e94123b0f0ebd77ef9cd7c6e7dd39bf7d3b981f618a6d20632647e2de20649b",
		},
	}
}
