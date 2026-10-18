/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

/**
 * Conan C/C++ repository plugin inheriting MANAGED_NATIVE_BASE with upload helpers disabled.
 */

import {defineNativeRepositoryPlugin} from './native-base.ts';
import type {RepositoryPlugin} from './types.ts';

const engine: RepositoryPlugin = defineNativeRepositoryPlugin({
    id: 'conan',
    icon: 'repositoryConan',
    labelKey: 'repos.formatConan',
    descriptionKey: 'repos.formatConanDesc',
    features: {
        browserUpload: false,
        uploadHelpers: false,
    },
    disabledTags: {
        browserUpload: 'native-client-only',
        uploadHelpers: 'native-client-only',
    },
    buildSnippets: (_path: string, parts: readonly string[]) => ({
        snippets: {
            'native-client': `conan remote add "${parts[0] || ''}" "${window.location.origin}/${encodeURIComponent(parts[0] || '')}"\nconan cache sign "PACKAGE/*"\nconan upload "PACKAGE/*" --remote "${parts[0] || ''}" --confirm`,
        },
        titleKey: 'details.nativeTitle',
        subtitleKey: 'details.nativeSubtitle',
    }),
});

export default engine;
