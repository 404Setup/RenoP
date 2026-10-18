/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {closeModalWithAnim, topOpenModal} from '@renop/ui/modal';
import {t, translateError} from '../i18n.js';
import {el} from '@renop/ui/dom';
import {createIcon, ICONS} from './icon.js';

let dialogHeadingSequence = 0;

export interface DialogButtonConfig<T = string | boolean | null> {
    text?: string;
    className?: string;
    variant?: 'primary' | 'danger';
    id?: string;
    style?: Partial<CSSStyleDeclaration> | Record<string, string>;
    disabled?: boolean;
    type?: 'button' | 'submit' | 'reset';
    onClick?: (e: Event, dialog: RenopDialog<T>) => void;
}

export interface DialogFormConfig<T = string | boolean | null> {
    id?: string;
    className?: string;
    onSubmit?: (e: SubmitEvent, dialog: RenopDialog<T>) => void;
}

export interface RenopDialogOptions<T = string | boolean | null> {
    id?: string;
    backdropId?: string;
    className?: string;
    size?: string;
    maxWidth?: string;
    form?: DialogFormConfig<T>;
    closable?: boolean;
    closeBtnId?: string;
    title?: string | Node;
    subtitle?: string | Node;
    icon?: string | Node;
    iconClass?: string;
    headerClass?: string;
    headerStyle?: Partial<CSSStyleDeclaration> | Record<string, string>;
    titleClass?: string;
    titleStyle?: Partial<CSSStyleDeclaration> | Record<string, string>;
    titleId?: string;
    subtitleStyle?: Partial<CSSStyleDeclaration> | Record<string, string>;
    subtitleId?: string;
    centered?: boolean;
    glass?: boolean;
    frosted?: boolean;
    body?: string | Node | Array<string | Node> | ((container: HTMLElement) => void);
    bodyClass?: string;
    bodyStyle?: Partial<CSSStyleDeclaration> | Record<string, string>;
    footer?: DialogButtonConfig<T>[] | Node | ((container: HTMLElement) => void);
    footerClass?: string;
    footerStyle?: Partial<CSSStyleDeclaration> | Record<string, string>;
    destroyOnClose?: boolean;
    onClose?: (result?: T | false) => void;
}

declare global {
    interface Window {
        updateModalInertState?: () => void;
    }
}

/**
 * Modal dialog custom element with form, footer, and promise-based open/close.
 */
export class RenopDialog<T = string | boolean | null> extends HTMLElement {
    private _resolve: ((result: T | false) => void) | null = null;
    private _options: RenopDialogOptions<T> = {};
    private _backdrop: HTMLElement | null = null;
    private _modalContent: HTMLElement | null = null;
    private _isClosing: boolean = false;
    private _handleEsc: ((e: KeyboardEvent) => void) | null = null;
    private _returnFocus: HTMLElement | null = null;

    constructor() {
        super();
    }

    /**
     * Create or reuse a dialog, open it, and resolve when closed.
     */
    static show<T = string | boolean | null>(options: RenopDialogOptions<T> = {}): Promise<T | false> {
        return new Promise<T | false>((resolve) => {
            let dialog = options.id ? (document.getElementById(options.id) as RenopDialog<T> | null) : null;
            if (!dialog || !(dialog instanceof RenopDialog)) {
                dialog = document.createElement('renop-dialog') as RenopDialog<T>;
                if (options.id) dialog.id = options.id;
                document.body.appendChild(dialog);
            }
            dialog._resolve = resolve;
            dialog._options = options;
            dialog.buildUI();
            dialog.open();
        });
    }

    /**
     * Build modal structure from the current options object.
     */
    buildUI(): void {
        const opts = this._options;
        this.className = 'modal';
        this.style.display = 'none';
        this.innerHTML = '';
        this._isClosing = false;

        this._backdrop = el('div', {class: 'modal-backdrop'});
        if (opts.backdropId) this._backdrop.id = opts.backdropId;
        this.appendChild(this._backdrop);

        const modalClasses = ['modal-content'];
        if (opts.glass !== false && opts.frosted !== false) modalClasses.push('modal-glass');
        if (opts.className) modalClasses.push(...opts.className.split(' '));
        if (opts.size) modalClasses.push(`modal-${opts.size}`);

        const modalStyle: Record<string, string> = {};
        if (opts.maxWidth) modalStyle.maxWidth = opts.maxWidth;

        this._modalContent = el('div', {
            class: modalClasses.join(' '),
            style: modalStyle,
            role: 'dialog',
            'aria-modal': 'true',
        });

        let formOrWrapper: HTMLElement = this._modalContent;
        if (opts.form) {
            const formProps: Record<string, string> = {
                action: 'javascript:void(0);',
                class: opts.form.className || 'token-form-layout',
            };
            if (opts.form.id) formProps.id = opts.form.id;

            const form = el('form', formProps);
            if (opts.form.onSubmit) {
                const submitHandler = opts.form.onSubmit;
                form.addEventListener('submit', (e: Event) => submitHandler(e as SubmitEvent, this));
            }
            this._modalContent.appendChild(form);
            formOrWrapper = form;
        }

        if (opts.closable !== false) {
            const closeBtnProps: Record<string, string> = {
                class: 'close-btn',
                ariaLabel: t('modal.close') || 'Close',
            };
            if (opts.closeBtnId) closeBtnProps.id = opts.closeBtnId;

            const closeBtn = el('button', closeBtnProps);
            closeBtn.appendChild(createIcon('close'));
            closeBtn.onclick = (e: MouseEvent) => {
                e.preventDefault();
                e.stopPropagation();
                this.close(false);
            };
            this._modalContent.appendChild(closeBtn);
        }

        if (opts.title || opts.subtitle || opts.icon) {
            const headerClasses = ['modal-header'];
            if (opts.headerClass) headerClasses.push(...opts.headerClass.split(' '));
            if (opts.centered || (opts.titleStyle as Record<string, string> | undefined)?.justifyContent === 'center') {
                headerClasses.push('modal-header--center');
            }

            const header = el('div', {class: headerClasses.join(' ')});
            if (opts.headerStyle) Object.assign(header.style, opts.headerStyle);
            if (opts.closable === false) {
                header.style.paddingRight = '0';
            }

            const titleEl = el('h3', {class: opts.titleClass || 'modal-title token-form-title'});
            titleEl.id = this.id ? `${this.id}-heading` : `renop-dialog-heading-${++dialogHeadingSequence}`;
            this._modalContent.setAttribute('aria-labelledby', titleEl.id);
            if (opts.titleStyle) Object.assign(titleEl.style, opts.titleStyle);

            if (opts.icon) {
                if (typeof opts.icon === 'string' && (ICONS as Record<string, string>)[opts.icon]) {
                    titleEl.appendChild(createIcon(opts.icon, {class: opts.iconClass || 'token-form-title-icon'}));
                } else if (typeof opts.icon === 'string') {
                    const iconSpan = el('span', {class: 'modal-title-icon'});
                    iconSpan.innerHTML = opts.icon;
                    titleEl.appendChild(iconSpan);
                } else if (opts.icon instanceof Node) {
                    titleEl.appendChild(opts.icon);
                }
            }

            if (typeof opts.title === 'string') {
                const titleSpan = el('span', {}, translateError(opts.title));
                if (opts.titleId) titleSpan.id = opts.titleId;
                titleEl.appendChild(titleSpan);
            } else if (opts.title instanceof Node) {
                titleEl.appendChild(opts.title);
            }

            header.appendChild(titleEl);

            if (opts.subtitle) {
                const subProps: Record<string, string | Record<string, string>> = {class: 'modal-subtitle'};
                if (opts.subtitleId) subProps.id = opts.subtitleId;
                if (opts.subtitleStyle) subProps.style = opts.subtitleStyle as Record<string, string>;
                const sub = el('p', subProps,
                    typeof opts.subtitle === 'string' ? translateError(opts.subtitle) : ''
                );
                if (opts.subtitle instanceof Node) sub.appendChild(opts.subtitle);
                header.appendChild(sub);
            }

            formOrWrapper.appendChild(header);
        }

        const bodyEl = el('div', {class: opts.bodyClass || 'modal-body'});
        if (opts.bodyStyle) Object.assign(bodyEl.style, opts.bodyStyle);
        if (typeof opts.body === 'string') {
            bodyEl.innerHTML = opts.body;
        } else if (opts.body instanceof Node) {
            bodyEl.appendChild(opts.body);
        } else if (Array.isArray(opts.body)) {
            opts.body.forEach(item => {
                if (item instanceof Node) bodyEl.appendChild(item);
                else if (typeof item === 'string') bodyEl.appendChild(document.createTextNode(item));
            });
        } else if (typeof opts.body === 'function') {
            opts.body(bodyEl);
        }
        formOrWrapper.appendChild(bodyEl);

        if (opts.footer) {
            const footerClasses = [opts.footerClass || 'modal-footer'];
            if (opts.centered || (opts.footerStyle as Record<string, string> | undefined)?.justifyContent === 'center') {
                footerClasses.push('modal-footer--center');
            }
            const footerEl = el('div', {class: footerClasses.join(' ')});
            if (opts.footerStyle) Object.assign(footerEl.style, opts.footerStyle);
            if (Array.isArray(opts.footer)) {
                opts.footer.forEach(btnConfig => {
                    let btnClass = btnConfig.className;
                    if (!btnClass) {
                        if (btnConfig.variant === 'primary') {
                            btnClass = 'action-btn primary-btn';
                        } else if (btnConfig.variant === 'danger') {
                            btnClass = 'action-btn primary-btn btn-danger';
                        } else {
                            btnClass = 'action-btn';
                        }
                    }
                    const btnProps: Record<string, string | boolean | Record<string, string>> = {
                        type: btnConfig.type || 'button',
                        class: btnClass,
                    };
                    if (btnConfig.id) btnProps.id = btnConfig.id;
                    if (btnConfig.style) btnProps.style = btnConfig.style as Record<string, string>;
                    if (btnConfig.disabled) btnProps.disabled = true;

                    const btn = el('button', btnProps, translateError(btnConfig.text || ''));
                    if (btnConfig.onClick) {
                        const clickHandler = btnConfig.onClick;
                        btn.addEventListener('click', (e: MouseEvent) => clickHandler(e, this));
                    }
                    footerEl.appendChild(btn);
                });
            } else if (opts.footer instanceof Node) {
                footerEl.appendChild(opts.footer);
            } else if (typeof opts.footer === 'function') {
                opts.footer(footerEl);
            }
            formOrWrapper.appendChild(footerEl);
        }

        this.appendChild(this._modalContent);
    }

    /**
     * Show the dialog and wire Escape / backdrop dismiss handlers.
     */
    open(): void {
        this._returnFocus = document.activeElement as HTMLElement | null;
        this.style.display = 'flex';
        this.classList.add('visible');
        if (window.updateModalInertState) window.updateModalInertState();

        this._handleEsc = (e: KeyboardEvent) => {
            if (e.key === 'Escape' && topOpenModal() === this) {
                e.preventDefault();
                e.stopImmediatePropagation();
                if (this._options.closable !== false) this.close(false);
            }
        };
        document.addEventListener('keydown', this._handleEsc);
        requestAnimationFrame(() => {
            if (topOpenModal() === this) {
                const target = this.querySelector('input, textarea, button') as HTMLElement | null;
                target?.focus({preventScroll: true});
            }
        });

        if (this._backdrop) {
            this._backdrop.onclick = () => {
                if (this._options.closable !== false) this.close(false);
            };
        }
    }

    /**
     * Animate closed, optionally destroy, and resolve the open promise.
     */
    close(result: T | false = false): void {
        if (this._isClosing || this.dataset.isClosing === 'true') return;
        this._isClosing = true;
        if (this._handleEsc) {
            document.removeEventListener('keydown', this._handleEsc);
        }

        closeModalWithAnim(this, () => {
            this.classList.remove('visible');
            if (this._options.destroyOnClose !== false && this.parentNode) {
                this.parentNode.removeChild(this);
            }
            if (this._options.onClose) this._options.onClose(result);
            if (this._resolve) this._resolve(result);
            if (this._returnFocus?.isConnected && !this._returnFocus.closest('[inert]')) {
                this._returnFocus.focus({preventScroll: true});
            }
            this._isClosing = false;
        });
    }
}

if (!customElements.get('renop-dialog')) {
    customElements.define('renop-dialog', RenopDialog);
}
