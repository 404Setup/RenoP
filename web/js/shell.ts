/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {el} from '@renop/ui/dom';
import {renderFooter} from './views/footer.ts';
import {renderLanguage} from './views/language.ts';
import {renderNavigation} from './views/navigation.ts';

/** Create the application shell before behavior modules initialize. */
export function renderShell(config: Record<string, string> = {}): HTMLElement[] {
    return [
        renderNavigation(),
        el('div', {id: 'app'}, el('main', {id: 'page-root'}), renderFooter()),
        renderLanguage(),
    ];
}

const mount = document.getElementById('app');
if (mount) {
    mount.replaceWith(...renderShell(mount.dataset as Record<string, string>));
}
