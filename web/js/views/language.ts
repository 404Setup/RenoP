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

/** Create the language component. */
export function renderLanguage(): HTMLElement {
    return el("div", {"class": "modal", "id": "language-modal", "style": "display: none;"},
        el("div", {"class": "modal-backdrop", "id": "language-backdrop"}),
        el("div", {"class": "modal-content language-modal-content", "style": "max-width: 580px;"},
            el("button", {
                "aria-label": "Close modal",
                "class": "close-btn",
                "data-i18n-aria-label": "modal.close",
                "id": "btn-close-language-modal"
            }, "× "),
            el("div", {"class": "modal-header"},
                el("h3", {"class": "modal-title", "data-i18n": "language.modalTitle"}, "Select Language"),
                el("p", {
                    "class": "modal-subtitle",
                    "data-i18n": "language.modalSubtitle"
                }, "Choose your preferred interface language")
            ),
            el("div", {"class": "modal-body"},
                el("div", {"class": "language-grid", "id": "language-grid"})
            )
        )
    );
}
