/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {matchLocaleKey} from '@renop/ui/i18n-util';

export function captchaLocale(value: string | null | undefined): string {
    const chinese = matchLocaleKey(value || '', ['zh-Hans', 'zh-Hant']);
    if (chinese) return chinese === 'zh-Hans' ? 'zh-CN' : 'zh-TW';
    return value === 'pt-PT' ? 'pt-PT' : String(value || 'en').split('-')[0];
}
