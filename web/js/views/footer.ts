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

/** Create the footer component. */
export function renderFooter(): HTMLElement {
    return el("footer", {},
        el("div", {"id": "footer-links"},
            el("a", {
                "href": "https://github.com/404Setup/RenoP",
                "rel": "noopener noreferrer",
                "target": "_blank"
            }, "GitHub"),
            el("span", {"class": "separator"}, "·"),
            el("a", {"data-i18n": "nav.docs", "data-link": true, "href": "/docs"}, "Docs"),
            el("span", {"class": "separator"}, "·"),
            el("a", {"data-i18n": "nav.api", "data-link": true, "href": "/api"}, "API"),
            el("span", {"class": "separator"}, "·"),
            el("a", {"data-i18n": "nav.download", "data-link": true, "href": "/download"}, "Download"),
            el("span", {"class": "separator"}, "·"),
            el("a", {"data-i18n": "nav.contributors", "data-link": true, "href": "/contributors"}, "Contributors"),
            el("span", {"class": "separator"}, "·"),
            el("a", {
                "data-i18n": "nav.community",
                "href": "https://discord.gg/ANjjKxpGX9",
                "rel": "noopener noreferrer",
                "target": "_blank"
            }, "Community"),
            el("span", {"class": "separator"}, "·"),
            el("a", {
                "data-i18n": "nav.donate",
                "href": "https://www.patreon.com/tranic",
                "rel": "noopener noreferrer",
                "target": "_blank"
            }, "Donate")
        ),
        el("div", {"id": "footer-copyright"})
    );
}
