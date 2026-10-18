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
 * Conda native package channel plugin extending the base Conda plugin.
 */

import conda from './conda.ts';
import {buildNativeSnippets} from './native-snippets.ts';
import {extendRepositoryPlugin} from './plugin.ts';
import type {RepositoryPlugin} from './types.ts';

const engine: RepositoryPlugin = extendRepositoryPlugin(conda, {
    id: 'conda-native',
    protocol: 'conda-native',
    icon: 'repositoryCondaNative',
    labelKey: 'repos.formatCondaNative',
    descriptionKey: 'repos.formatCondaNativeDesc',
    buildSnippets: (_path: string, parts: readonly string[]) => buildNativeSnippets('conda-native', parts),
});

export default engine;
