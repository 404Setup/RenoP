/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

const EASE_OUT_EXPO = 'cubic-bezier(0.16, 1, 0.3, 1)';

/** Animation CSS values and default close duration (ms). */
export const MODAL_ANIM = {
    openContent: `modalFadeIn 0.3s ${EASE_OUT_EXPO} forwards`,
    openBackdrop: 'backdropFadeIn 0.25s ease-out forwards',
    closeContent: `modalFadeOut 0.2s ${EASE_OUT_EXPO} forwards`,
    closeBackdrop: 'backdropFadeOut 0.2s ease-out forwards',
    /** Slightly shorter shell close used by product UI chrome. */
    closeContentFast: 'modalFadeOut 0.15s ease-out forwards',
    closeBackdropFast: 'backdropFadeOut 0.15s ease-out forwards',
    closeDurationMs: 180,
    closeDurationFastMs: 140,
};

export interface ModalInertConfig {
    modalIds: string[];
    rootSelectors: string[];
}

const inertConfig: ModalInertConfig = {
    modalIds: [],
    rootSelectors: ['#app', '.top-nav'],
};

export interface ConfigureModalInertOptions {
    modalIds?: string[];
    rootSelectors?: string[];
    installGlobal?: boolean;
}

export interface OpenModalOptions {
    display?: string;
    onOpen?: () => void;
}

export interface CloseModalOptions {
    durationMs?: number;
    fast?: boolean;
}

export interface BindModalChromeOptions {
    modal?: HTMLElement | null;
    openTriggers?: Array<HTMLElement | null | undefined>;
    closeTriggers?: Array<HTMLElement | null | undefined>;
    escape?: boolean;
    onOpen?: () => void;
    onClose?: () => void;
    fastClose?: boolean;
}

export interface ModalChromeController {
    open: () => void;
    close: () => void;
}

declare global {
    interface Window {
        updateModalInertState?: () => void;
    }
}

/**
 * Configure which modal ids and page roots participate in inert locking.
 * Optionally installs `window.updateModalInertState` for legacy call sites.
 */
export function configureModalInert({
                                        modalIds,
                                        rootSelectors,
                                        installGlobal = true,
                                    }: ConfigureModalInertOptions = {}): void {
    if (Array.isArray(modalIds)) inertConfig.modalIds = modalIds.slice();
    if (Array.isArray(rootSelectors)) inertConfig.rootSelectors = rootSelectors.slice();
    if (installGlobal && typeof window !== 'undefined') {
        window.updateModalInertState = updateModalInertState;
    }
}

/**
 * Set `inert` on configured page roots when any known modal is open.
 */
export function updateModalInertState(): void {
    const dynamicModals = Array.from(document.querySelectorAll<HTMLElement>('.modal'));
    const top = topOpenModal();
    const isAnyModalOpen = Boolean(top) || inertConfig.modalIds.some((id) => {
        const modalEl = document.getElementById(id);
        return isModalOpen(modalEl);
    });
    for (const sel of inertConfig.rootSelectors) {
        const rootEl = document.querySelector<HTMLElement>(sel);
        if (rootEl && rootEl.inert !== isAnyModalOpen) rootEl.inert = isAnyModalOpen;
    }
    for (const modal of dynamicModals) {
        modal.inert = isModalOpen(modal) && modal !== top;
    }
}

/** Return the last open modal, including dynamically mounted dialogs. */
export function topOpenModal(): HTMLElement | null {
    const modals = Array.from(document.querySelectorAll<HTMLElement>('.modal'));
    for (let i = modals.length - 1; i >= 0; i--) {
        if (isModalOpen(modals[i])) return modals[i];
    }
    return null;
}

/**
 * Notify host apps that modal open/close may change page inert state.
 */
function notifyInert(): void {
    if (typeof window !== 'undefined' && typeof window.updateModalInertState === 'function') {
        window.updateModalInertState();
    } else {
        updateModalInertState();
    }
}

/**
 * Whether a modal root is visible and not mid-close.
 */
export function isModalOpen(modal: HTMLElement | null | undefined): boolean {
    if (!modal) return false;
    if (modal.getAttribute('data-is-closing') === 'true') return false;
    const display = modal.style.display;
    return display !== 'none' && display !== '';
}

function modalParts(modal: HTMLElement): { backdrop: HTMLElement | null; content: HTMLElement | null } {
    const backdrop = modal.querySelector<HTMLElement>('.modal-backdrop');
    const content = modal.querySelector<HTMLElement>('.modal-content');
    return {backdrop, content};
}

/**
 * Open a modal with enter animations on backdrop + content when present.
 */
export function openModalWithAnim(
    modal: HTMLElement | null | undefined,
    {display = 'flex', onOpen}: OpenModalOptions = {},
): boolean {
    if (!modal || modal.getAttribute('data-is-closing') === 'true') return false;

    const {backdrop, content} = modalParts(modal);
    if (backdrop) backdrop.style.animation = MODAL_ANIM.openBackdrop;
    if (content) content.style.animation = MODAL_ANIM.openContent;

    modal.style.display = display;
    notifyInert();
    if (typeof onOpen === 'function') onOpen();
    return true;
}

/**
 * Close a modal with exit animations, then hide and optional callback.
 */
export function closeModalWithAnim(
    modal: HTMLElement | null | undefined,
    callback?: (() => void) | null,
    {durationMs, fast = false}: CloseModalOptions = {},
): void {
    if (!modal || modal.getAttribute('data-is-closing') === 'true') return;

    modal.setAttribute('data-is-closing', 'true');
    notifyInert();

    const {backdrop, content} = modalParts(modal);
    const contentAnim = fast ? MODAL_ANIM.closeContentFast : MODAL_ANIM.closeContent;
    const backdropAnim = fast ? MODAL_ANIM.closeBackdropFast : MODAL_ANIM.closeBackdrop;
    const waitTime = durationMs ?? (fast ? MODAL_ANIM.closeDurationFastMs : MODAL_ANIM.closeDurationMs);

    if (backdrop && content) {
        content.style.animation = contentAnim;
        backdrop.style.animation = backdropAnim;
    } else if (content && content !== modal) {
        content.style.animation = contentAnim;
        modal.style.animation = backdropAnim;
    } else {
        modal.style.animation = contentAnim;
    }

    setTimeout(() => {
        Object.assign(modal.style, {display: 'none', animation: '', transition: '', opacity: ''});
        modal.setAttribute('data-is-closing', 'false');
        if (backdrop) backdrop.style.animation = '';
        if (content && content !== modal) content.style.animation = '';
        notifyInert();
        if (typeof callback === 'function') callback();
    }, waitTime);
}

/**
 * Wire open/close controls for a simple modal (language picker, privacy, …).
 */
export function bindModalChrome({
                                    modal,
                                    openTriggers = [],
                                    closeTriggers = [],
                                    escape = true,
                                    onOpen,
                                    onClose,
                                    fastClose = false,
                                }: BindModalChromeOptions = {}): ModalChromeController | null {
    if (!modal) return null;

    const open = (): void => {
        openModalWithAnim(modal, {onOpen});
    };

    const close = (): void => {
        if (!isModalOpen(modal) && modal.style.display === 'none') return;
        closeModalWithAnim(modal, onClose, {fast: fastClose});
    };

    for (const trigger of openTriggers) {
        if (trigger) trigger.addEventListener('click', open);
    }
    for (const trigger of closeTriggers) {
        if (trigger) trigger.addEventListener('click', close);
    }

    if (escape) {
        document.addEventListener('keydown', (e: KeyboardEvent) => {
            if (e.key === 'Escape' && isModalOpen(modal) && modal.style.display === 'flex') {
                close();
            }
        });
    }

    return {open, close};
}
