/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import './shell.ts';
import {initTheme} from '@renop/ui/theme';
import {initI18n, t, updatePageTranslations} from './i18n.ts';
import {initRouter, registerRoute, renderRoute} from './router.ts';
import {renderHome} from './pages/home.ts';
import {renderAPI} from './pages/api.ts';
import {invalidateDocsCache, renderDocs} from './pages/docs.ts';
import {renderDownload} from './pages/download.ts';
import {renderContributors} from './pages/contributors.ts';
import {onReady} from '@renop/ui/dom';

window.addEventListener('renop:themechange', (event: Event) => {
    const detail = (event as CustomEvent<{button?: HTMLElement | null; i18nKey?: string}>).detail;
    const btn = detail?.button || document.getElementById('theme-toggle');
    const key = detail?.i18nKey || btn?.getAttribute('data-i18n-title') || '';
    if (!btn || !key) return;
    const translated = t(key);
    if (translated && translated !== key) {
        btn.title = translated;
        btn.setAttribute('aria-label', translated);
    }
});

initTheme();
await initI18n();
updatePageTranslations();

/**
 * Fill the footer copyright line with the current year and translated notice.
 */
function updateCopyrightFooter(): void {
    const footerEl = document.getElementById('footer-copyright');
    if (!footerEl) return;
    const year = new Date().getFullYear();
    footerEl.innerHTML = '';
    const a = document.createElement('a');
    a.href = 'https://github.com/404Setup/RenoP';
    a.target = '_blank';
    a.rel = 'noopener noreferrer';
    a.textContent = 'RenoP';
    footerEl.append(a, document.createTextNode(` © ${year}. ${t('footer.copyright')}`));
}

registerRoute('/', renderHome);
registerRoute('/api', renderAPI);
registerRoute('/api/*', renderAPI);
registerRoute('/download', renderDownload);
registerRoute('/contributors', renderContributors);
registerRoute('/docs', renderDocs);
registerRoute('/docs/*', renderDocs);

initRouter();
updateCopyrightFooter();

window.addEventListener('languageChanged', async () => {
    updateCopyrightFooter();
    updatePageTranslations();
    invalidateDocsCache();
    await renderRoute();
});

onReady(renderRoute);
