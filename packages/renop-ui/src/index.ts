/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export {
    THEME_MODES,
    type ResolvedTheme,
    type ThemeMode,
    applyTheme,
    bindThemeToggle,
    getCurrentThemeMode,
    getNextThemeMode,
    initTheme,
    normalizeThemeMode,
    playThemeTransition,
    resolveTheme,
} from './theme.ts';

export {
    collapseElement,
    expandElement,
    lockElementHeight,
    measureNaturalHeight,
    morphElementHeight,
    prefersReducedMotion,
} from './height-anim.ts';

export {
    byId,
    clear,
    css,
    debounce,
    delegate,
    el,
    escapeHtml,
    iconCheck,
    on,
    onReady,
    qs,
    qsa,
    retriggerClass,
    setBusy,
    setDisabled,
    setText,
    show,
    svg,
    throttle,
    toggleClasses,
} from './dom.ts';

export {
    makeCustomSelect,
} from './custom-select.ts';

export {
    RenopToggle,
    createToggle,
} from './toggle.ts';

export {
    createButton,
    runButtonAction,
} from './button.ts';

export {
    ICONS,
    RenopIcon,
    createIcon,
} from './icon.ts';

export {
    createLangButton,
    createNavControls,
    createNavDivider,
    createThemeToggle,
} from './nav-controls.ts';

export {
    RenopLangCard,
    createLangCard,
    defineLangCard,
    fillLangCardBody,
    langShortCode,
} from './lang-card.ts';

export {
    MODAL_ANIM,
    bindModalChrome,
    closeModalWithAnim,
    configureModalInert,
    isModalOpen,
    openModalWithAnim,
    updateModalInertState,
} from './modal.ts';

export {
    enableDragToScroll,
    smoothScrollToTop,
    wait,
} from './scroll.ts';

export {
    registerTabContainer,
    scrollTabIntoView,
    updateTabIndicator,
} from './tabs.ts';

export {
    animateLangButtonLabel,
    detectLanguage,
    interpolateMessage,
    matchLocaleKey,
    syncLangCardsActive,
    translateKey,
} from './i18n-util.ts';

export {
    EmptyState,
    createEmptyState,
} from './empty-state.ts';

export {
    Alert,
    createAlert,
} from './alert.ts';

export {
    Callout,
    createCallout,
} from './callout.ts';

export {
    StatCard,
    createStatCard,
} from './stat-card.ts';

export {
    Section,
    createSection,
} from './section.ts';

export {
    SubHeader,
    createSubHeader,
} from './sub-header.ts';

export {
    Card,
    createCard,
} from './card.ts';
