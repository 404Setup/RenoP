/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {el} from '@renop/ui/dom';

export interface RepositoryUserSuggestionsOptions {
    id: string;
    fetchUsers: (query: string) => Promise<string[]>;
    onError?: ((error: Error) => void) | null;
    searchDelay?: number;
    closeDelay?: number;
    maxResults?: number;
}

/**
 * Body-level, keyboard-accessible username autocomplete shared by repository teams.
 */
export class RepositoryUserSuggestions {
    readonly id: string;
    readonly fetchUsers: (query: string) => Promise<string[]>;
    readonly onError?: ((error: Error) => void) | null;
    readonly searchDelay: number;
    readonly closeDelay: number;
    readonly maxResults: number;

    input: HTMLInputElement | null = null;
    panel: HTMLElement | null = null;
    suggestions: string[] = [];
    activeIndex: number = -1;
    searchTimer: ReturnType<typeof setTimeout> | number = 0;
    closeTimer: ReturnType<typeof setTimeout> | number = 0;
    requestVersion: number = 0;

    constructor({
                    id,
                    fetchUsers,
                    onError = null,
                    searchDelay = 150,
                    closeDelay = 180,
                    maxResults = 8,
                }: RepositoryUserSuggestionsOptions) {
        if (!id || typeof fetchUsers !== 'function') {
            throw new TypeError('Repository user suggestions require an id and fetchUsers callback');
        }
        this.id = id;
        this.fetchUsers = fetchUsers;
        this.onError = onError;
        this.searchDelay = searchDelay;
        this.closeDelay = closeDelay;
        this.maxResults = maxResults;
        this.handleInput = this.handleInput.bind(this);
        this.handleKeydown = this.handleKeydown.bind(this);
        this.handlePanelClick = this.handlePanelClick.bind(this);
        this.handleDocumentClick = this.handleDocumentClick.bind(this);
        this.handleViewportChange = this.handleViewportChange.bind(this);
    }

    /**
     * Create or return the body-level listbox.
     */
    ensurePanel(): HTMLElement {
        if (this.panel?.isConnected) return this.panel;
        this.panel = el('div', {
            id: this.id,
            class: 'repository-user-suggestions',
            role: 'listbox',
            hidden: true,
        });
        this.panel.addEventListener('click', this.handlePanelClick);
        document.body.appendChild(this.panel);
        return this.panel;
    }

    /**
     * Attach autocomplete behavior to a newly rendered input.
     */
    attach(input: HTMLInputElement | null | undefined): void {
        this.detach();
        if (!(input instanceof HTMLInputElement)) return;
        this.input = input;
        input.setAttribute('role', 'combobox');
        input.setAttribute('aria-autocomplete', 'list');
        input.setAttribute('aria-controls', this.id);
        input.setAttribute('aria-expanded', 'false');
        input.addEventListener('input', this.handleInput);
        input.addEventListener('keydown', this.handleKeydown);
        document.addEventListener('click', this.handleDocumentClick);
        window.addEventListener('resize', this.handleViewportChange, {passive: true});
        window.addEventListener('scroll', this.handleViewportChange, {passive: true, capture: true});
    }

    /**
     * Detach from the current input and cancel stale asynchronous work.
     */
    detach(): void {
        this.requestVersion++;
        if (this.searchTimer) clearTimeout(this.searchTimer);
        this.searchTimer = 0;
        this.close(true);
        if (!this.input) return;
        this.input.removeEventListener('input', this.handleInput);
        this.input.removeEventListener('keydown', this.handleKeydown);
        this.input.removeAttribute('aria-activedescendant');
        document.removeEventListener('click', this.handleDocumentClick);
        window.removeEventListener('resize', this.handleViewportChange);
        window.removeEventListener('scroll', this.handleViewportChange, true);
        this.input = null;
    }

    /**
     * Debounce user search after input changes.
     */
    handleInput(event: Event): void {
        if (this.searchTimer) clearTimeout(this.searchTimer);
        this.searchTimer = 0;
        const version = ++this.requestVersion;
        const target = event.currentTarget as HTMLInputElement | null;
        const query = String(target?.value || '').trim();
        if (!query) {
            this.render([]);
            this.close(true);
            return;
        }
        this.searchTimer = setTimeout(() => {
            this.searchTimer = 0;
            void this.load(query, version);
        }, this.searchDelay);
    }

    /**
     * Load suggestions while rejecting stale responses.
     */
    async load(query: string, version: number): Promise<void> {
        try {
            const users = await this.fetchUsers(query);
            if (version !== this.requestVersion || String(this.input?.value || '').trim() !== query) return;
            this.render(Array.isArray(users) ? users : []);
        } catch (err) {
            const error = err as Error;
            if (typeof this.onError === 'function') this.onError(error);
            if (version === this.requestVersion) this.render([]);
        }
    }

    /**
     * Render a bounded result list and open it when non-empty.
     */
    render(users: string[]): void {
        const panel = this.ensurePanel();
        this.suggestions = users.slice(0, this.maxResults).map(String);
        this.activeIndex = -1;
        panel.replaceChildren(...this.suggestions.map((username, index) => el('button', {
            id: `${this.id}-option-${index}`,
            type: 'button',
            role: 'option',
            class: 'repository-user-suggestion',
            'data-repository-user-suggestion': username,
            'aria-selected': 'false',
        }, username)));
        if (this.suggestions.length === 0) {
            this.close();
            return;
        }
        if (this.closeTimer) clearTimeout(this.closeTimer);
        this.closeTimer = 0;
        panel.hidden = false;
        panel.classList.remove('is-leaving');
        this.input?.setAttribute('aria-expanded', 'true');
        this.position();
        requestAnimationFrame(() => panel.classList.add('is-visible'));
    }

    /**
     * Position the fixed listbox below the input or above it when space is constrained.
     */
    position(): void {
        if (!(this.input instanceof HTMLInputElement) || !this.panel || this.panel.hidden) return;
        const rect = this.input.getBoundingClientRect();
        this.panel.style.left = `${Math.max(10, rect.left)}px`;
        this.panel.style.width = `${Math.max(0, Math.min(rect.width, window.innerWidth - 20))}px`;
        this.panel.style.top = `${rect.bottom + 6}px`;
        const height = this.panel.getBoundingClientRect().height;
        const opensUpward = rect.bottom + height + 12 > window.innerHeight && rect.top > height + 12;
        if (opensUpward) this.panel.style.top = `${rect.top - height - 6}px`;
        this.panel.classList.toggle('opens-upward', opensUpward);
    }

    /**
     * Close the listbox with an optional immediate teardown.
     */
    close(immediate: boolean = false): void {
        this.suggestions = [];
        this.activeIndex = -1;
        this.input?.setAttribute('aria-expanded', 'false');
        this.input?.removeAttribute('aria-activedescendant');
        if (!this.panel) return;
        if (this.closeTimer) clearTimeout(this.closeTimer);
        this.panel.classList.remove('is-visible');
        if (immediate || this.panel.hidden) {
            this.panel.hidden = true;
            this.panel.classList.remove('is-leaving', 'opens-upward');
            this.closeTimer = 0;
            return;
        }
        this.panel.classList.add('is-leaving');
        this.closeTimer = setTimeout(() => {
            if (this.panel) {
                this.panel.hidden = true;
                this.panel.classList.remove('is-leaving', 'opens-upward');
            }
            this.closeTimer = 0;
        }, this.closeDelay);
    }

    /**
     * Apply one username and return focus to the input.
     */
    apply(username: string): void {
        if (this.input instanceof HTMLInputElement) {
            this.input.value = username;
            this.input.focus();
        }
        this.close();
    }

    /**
     * Handle pointer selection from the body-level listbox.
     */
    handlePanelClick(event: MouseEvent): void {
        if (!this.panel || this.panel.hidden || !this.panel.classList.contains('is-visible')) return;
        const target = event.target as HTMLElement | null;
        const option = target?.closest('[data-repository-user-suggestion]') as HTMLElement | null;
        if (!option) return;
        this.apply(option.dataset.repositoryUserSuggestion || '');
    }

    /**
     * Support escape, arrow, and enter keys for the active listbox.
     */
    handleKeydown(event: KeyboardEvent): void {
        if (event.key === 'Escape') {
            this.close();
            return;
        }
        if (this.suggestions.length === 0) return;
        if (event.key === 'ArrowDown') {
            event.preventDefault();
            this.activeIndex = (this.activeIndex + 1) % this.suggestions.length;
        } else if (event.key === 'ArrowUp') {
            event.preventDefault();
            this.activeIndex = (this.activeIndex - 1 + this.suggestions.length) % this.suggestions.length;
        } else if (event.key === 'Enter' && this.activeIndex >= 0) {
            event.preventDefault();
            this.apply(this.suggestions[this.activeIndex]);
            return;
        } else {
            return;
        }
        const options = this.panel?.querySelectorAll('.repository-user-suggestion') || [];
        for (let index = 0; index < options.length; index++) {
            const active = index === this.activeIndex;
            const item = options[index] as HTMLElement;
            item.classList.toggle('is-active', active);
            item.setAttribute('aria-selected', active ? 'true' : 'false');
        }
        const activeOption = options[this.activeIndex] as HTMLElement | undefined;
        if (activeOption) this.input?.setAttribute('aria-activedescendant', activeOption.id);
    }

    /**
     * Close when a document click occurs outside the input and listbox.
     */
    handleDocumentClick(event: MouseEvent): void {
        const target = event.target as Node | null;
        if (this.input?.contains(target) || this.panel?.contains(target)) return;
        this.close();
    }

    /**
     * Reposition an open listbox after viewport movement.
     */
    handleViewportChange(): void {
        if (this.panel && !this.panel.hidden) this.position();
    }

    /**
     * Clear the active input after a successful invitation.
     */
    clear(): void {
        if (this.input instanceof HTMLInputElement) this.input.value = '';
        this.close();
    }

    /**
     * Permanently release listeners and the body-level panel.
     */
    destroy(): void {
        this.detach();
        this.panel?.removeEventListener('click', this.handlePanelClick);
        this.panel?.remove();
        this.panel = null;
    }
}
