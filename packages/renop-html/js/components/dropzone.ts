/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from '../i18n.js';
import {el} from '@renop/ui/dom';
import {createIcon} from './icon.js';

export interface DropzoneOptions {
    title?: string;
    hint?: string;
    accept?: string;
    onSelect?: (file: File, files: FileList) => void;
}

/**
 * Drag-and-drop file picker custom element.
 */
export class RenopDropzone extends HTMLElement {
    private _initialized: boolean = false;
    private _fileInput: HTMLInputElement | null = null;

    static get observedAttributes(): string[] {
        return ['title', 'hint', 'accept'];
    }

    connectedCallback(): void {
        if (!this._initialized) {
            this.setupComponent();
            this._initialized = true;
        }
        this.render();
    }

    attributeChangedCallback(name: string, oldValue: string | null, newValue: string | null): void {
        if (oldValue !== newValue) {
            this.render();
        }
    }

    setupComponent(): void {
        this._fileInput = el('input', {
            type: 'file',
            style: 'display: none',
        }) as HTMLInputElement;

        this._fileInput.addEventListener('change', () => {
            if (this._fileInput?.files && this._fileInput.files.length > 0) {
                const file = this._fileInput.files[0];
                this.dispatchEvent(new CustomEvent('fileselect', {
                    detail: {file, files: this._fileInput.files},
                    bubbles: true,
                }));
                this._fileInput.value = '';
            }
        });

        this.addEventListener('click', (e: MouseEvent) => {
            const target = e.target as HTMLElement | null;
            if (target?.closest('button, input, a')) return;
            this._fileInput?.click();
        });

        this.addEventListener('keydown', (e: KeyboardEvent) => {
            if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                this._fileInput?.click();
            }
        });

        this.addEventListener('dragover', (e: DragEvent) => {
            e.preventDefault();
            e.stopPropagation();
            this.classList.add('dropzone--active');
            if (e.dataTransfer) {
                e.dataTransfer.dropEffect = 'copy';
            }
        });

        this.addEventListener('dragenter', (e: DragEvent) => {
            e.preventDefault();
            e.stopPropagation();
            this.classList.add('dropzone--active');
        });

        this.addEventListener('dragleave', (e: DragEvent) => {
            e.preventDefault();
            e.stopPropagation();
            if (e.relatedTarget && !this.contains(e.relatedTarget as Node)) {
                this.classList.remove('dropzone--active');
            }
        });

        this.addEventListener('drop', (e: DragEvent) => {
            e.preventDefault();
            e.stopPropagation();
            this.classList.remove('dropzone--active');
            if (e.dataTransfer?.files && e.dataTransfer.files.length > 0) {
                const file = e.dataTransfer.files[0];
                this.dispatchEvent(new CustomEvent('fileselect', {
                    detail: {file, files: e.dataTransfer.files},
                    bubbles: true,
                }));
            }
        });

        if (!this.getAttribute('tabindex')) {
            this.setAttribute('tabindex', '0');
        }
        if (!this.getAttribute('role')) {
            this.setAttribute('role', 'button');
        }
    }

    render(): void {
        if (!this._initialized) {
            this.setupComponent();
            this._initialized = true;
        }

        const titleText = this.getAttribute('title') || t('updater.dropzoneTitle') || 'Drop file here';
        const hintText = this.getAttribute('hint') || t('updater.dropzoneHint') || '';
        const acceptText = this.getAttribute('accept') || '';

        this.className = 'dropzone';

        if (this._fileInput) {
            if (acceptText) {
                this._fileInput.setAttribute('accept', acceptText);
            } else {
                this._fileInput.removeAttribute('accept');
            }
        }

        const iconEl = createIcon('upload', {class: 'dropzone-icon'});
        const titleEl = el('div', {class: 'dropzone-title'}, titleText);
        const hintEl = hintText ? el('div', {class: 'dropzone-hint'}, hintText) : null;

        this.innerHTML = '';
        if (this._fileInput) {
            this.appendChild(this._fileInput);
        }
        this.appendChild(iconEl);
        this.appendChild(titleEl);
        if (hintEl) {
            this.appendChild(hintEl);
        }
    }
}

if (!customElements.get('renop-dropzone')) {
    customElements.define('renop-dropzone', RenopDropzone);
}

/**
 * Create a file dropzone element.
 */
export function createDropzone({title, hint, accept, onSelect}: DropzoneOptions = {}): HTMLElement {
    const dz = el('renop-dropzone');
    if (title) dz.setAttribute('title', title);
    if (hint) dz.setAttribute('hint', hint);
    if (accept) dz.setAttribute('accept', accept);
    if (onSelect) {
        dz.addEventListener('fileselect', (e: Event) => {
            const custom = e as CustomEvent<{ file: File; files: FileList }>;
            onSelect(custom.detail.file, custom.detail.files);
        });
    }
    return dz;
}
