/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {byId, el} from '@renop/ui/dom';
import {morphElementHeight, prefersReducedMotion} from '@renop/ui/height-anim';
import {openModalWithAnim} from '@renop/ui/modal';
import {fetchProto, postProto, sendProto} from './api.js';
import {closeModalWithAnim} from './app-ui.js';
import {cachedIsLoggedIn, logout} from './auth.js';
import {showAlert, showConfirm} from './alert.js';
import {t} from './i18n.js';
import {createUserIdentity} from './components.js';
import {ClearMessagesResponse, MarkAllReadResponse, StatusOk, UnreadCountResponse, UserMessageList} from '@renop/proto';
import {timestampMilliseconds} from './time.js';
import {localizedResponseError} from './response-errors.js';

export interface UserMessage {
    id: string;
    kind?: string;
    title?: string;
    body?: string;
    severity?: 'info' | 'success' | 'warning' | 'error' | string;
    created_at?: number | string;
    read_at?: number | string | null;
    sender?: string | { username?: string; display_name?: string } | null;
    action_kind?: string;
    action_status?: 'pending' | 'accepted' | 'rejected' | string;
    acted_at?: number | null;

    [key: string]: unknown;
}

export type MessageActionHandler<T = any> = (message: T, decision: string) => Promise<boolean>;
export type MessageRenderer<T = any> = (message: T) => { title?: string; body?: string };

interface MessageListPayload {
    messages?: UserMessage[];
    unread_count?: number | string;
    next_cursor?: string;
}

interface MessageDialogResizePlan {
    dialog: HTMLElement;
    from: number;
    to: number;
    generation: number;
}

export const UNREAD_POLL_STAGE_INTERVALS_MS: readonly number[] = [
    60_000,
    120_000,
    300_000,
    600_000,
    1_200_000,
];

export interface UnreadPollState {
    stage: number;
    lastObservedCount: number | null;
    unchangedStreak: number;
    lastPollAt: number;
}

export function createUnreadPollState(now: number = Date.now()): UnreadPollState {
    return {
        stage: 0,
        lastObservedCount: null,
        unchangedStreak: 0,
        lastPollAt: now,
    };
}

export function getUnreadPollIntervalMs(stage: number): number {
    const maxStage = UNREAD_POLL_STAGE_INTERVALS_MS.length - 1;
    const clamped = Math.max(0, Math.min(maxStage, Math.trunc(stage) || 0));
    return UNREAD_POLL_STAGE_INTERVALS_MS[clamped];
}

export function advanceUnreadPollState(
    state: UnreadPollState,
    nextCount: number,
    fromPoll: boolean,
    now: number = Date.now()
): {changed: boolean; stageChanged: boolean} {
    const normalized = Math.max(0, Number.isFinite(nextCount) ? Math.floor(nextCount) : 0);
    const maxStage = UNREAD_POLL_STAGE_INTERVALS_MS.length - 1;
    const prevStage = Math.max(0, state.stage);

    if (fromPoll) {
        state.lastPollAt = now;
    }

    if (state.lastObservedCount === null) {
        state.lastObservedCount = normalized;
        state.unchangedStreak = fromPoll && normalized === 0 ? 1 : 0;
        state.stage = Math.max(0, Math.min(maxStage, state.stage));
        return {changed: false, stageChanged: state.stage !== prevStage};
    }

    if (normalized !== state.lastObservedCount) {
        state.lastObservedCount = normalized;
        state.unchangedStreak = 0;
        state.stage = 0;
        return {changed: true, stageChanged: state.stage !== prevStage};
    }

    if (!fromPoll) {
        return {changed: false, stageChanged: false};
    }

    state.unchangedStreak += 1;
    const threshold = state.stage === 0 ? 2 : 1;
    if (state.unchangedStreak >= threshold) {
        if (state.stage < maxStage) {
            state.stage = Math.min(maxStage, state.stage + 1);
        }
        state.unchangedStreak = 0;
    }
    return {changed: false, stageChanged: state.stage !== prevStage};
}

export function recoverUnreadPollStageOnNavigation(state: UnreadPollState): {
    prevStage: number;
    nextStage: number;
} {
    const prevStage = Math.max(0, state.stage);
    const nextStage = Math.max(0, prevStage - 1);
    state.stage = nextStage;
    state.unchangedStreak = 0;
    return {prevStage, nextStage};
}

const actionHandlers = new Map<string, MessageActionHandler>();
const messageRenderers = new Map<string, MessageRenderer>();
let messages: UserMessage[] = [];
let nextCursor = '';
let unreadCount = 0;
let pollTimer = 0;
let pollActive = false;
let pollInFlight = false;
let lastNavigationStepAt = 0;
const unreadPollState = createUnreadPollState(0);
let initialized = false;
let loading = false;
let prefetching = false;
let cachedInitialPage: MessageListPayload | null = null;
let clearingMessages = false;
let messageDialogHeightAnimation: Animation | null = null;
let messageDialogHeightGeneration = 0;

/**
 * End stale message polling after the server rejects the browser session.
 */
async function stopForExpiredSession(response?: Response | null): Promise<boolean> {
    if (response?.status !== 401) return false;
    await logout('kicked');
    return true;
}

/**
 * Register a trusted handler for one typed message action.
 */
export function registerMessageActionHandler(kind: string, handler: MessageActionHandler): void {
    if (kind && typeof handler === 'function') {
        actionHandlers.set(kind, handler);
        renderMessages();
    }
}

/**
 * Register localized presentation for one server-defined message kind.
 */
export function registerMessageRenderer(kind: string, renderer: MessageRenderer): void {
    if (kind && typeof renderer === 'function') {
        messageRenderers.set(kind, renderer);
        renderMessages();
    }
}

/**
 * Initialize message-center controls and authentication-aware polling once.
 */
export function initMessageCenter(): void {
    if (initialized) return;
    initialized = true;
    byId('message-center-close')?.addEventListener('click', closeMessageCenter);
    byId('message-center-backdrop')?.addEventListener('click', closeMessageCenter);
    byId('message-mark-all-read')?.addEventListener('click', markAllRead);
    byId('message-clear-all')?.addEventListener('click', clearAllMessages);
    byId('message-center-list')?.addEventListener('click', handleMessageListClick);
    const triggerBtn = byId('message-center-btn');
    triggerBtn?.addEventListener('pointerenter', prefetchMessages, {passive: true});
    triggerBtn?.addEventListener('focus', prefetchMessages, {passive: true});
    const badgeBtn = byId('profile-message-unread-badge');
    badgeBtn?.addEventListener('pointerenter', prefetchMessages, {passive: true});
    const loadMore = byId('message-load-more') as HTMLElement | null;
    bindLoadMoreButton(loadMore);
    syncLoadMoreButton(loadMore);
    window.addEventListener('authChanged', handleAuthChanged as EventListener);
    window.addEventListener('languageChanged', handleLanguageChanged);
    window.addEventListener('appNavigation', handlePageNavigation);
    window.addEventListener('popstate', handlePageNavigation);
    if (cachedIsLoggedIn) {
        startPolling();
    }
}

/**
 * Prefetch the first message page quietly on hover or focus to eliminate perceived load latency.
 */
export async function prefetchMessages(): Promise<void> {
    if (!cachedIsLoggedIn || loading || prefetching || cachedInitialPage) return;
    prefetching = true;
    try {
        const {response, data: payload} = await fetchProto('/api/messages?limit=30', UserMessageList);
        if (response.ok && payload) {
            cachedInitialPage = payload as MessageListPayload;
            if ((payload as MessageListPayload).unread_count !== undefined) {
                setUnreadCount(Number((payload as MessageListPayload).unread_count) || 0);
            }
        }
    } catch {
        // Silent prefetch failure
    } finally {
        prefetching = false;
    }
}

/**
 * Open the modal and refresh its first page.
 */
export async function openMessageCenter(): Promise<void> {
    const modal = byId('message-center-modal');
    if (!modal || !cachedIsLoggedIn) return;
    openModalWithAnim(modal);
    if (cachedInitialPage && (!messages || messages.length === 0)) {
        const page = Array.isArray(cachedInitialPage?.messages) ? cachedInitialPage.messages : [];
        messages = page;
        nextCursor = page.length > 0 && typeof cachedInitialPage?.next_cursor === 'string' ? cachedInitialPage.next_cursor : '';
        setUnreadCount(Number(cachedInitialPage?.unread_count) || 0);
        renderMessages('', false, true);
    }
    await fetchMessages(true);
}

/**
 * Close the message-center modal with the shared animation.
 */
function closeMessageCenter(): void {
    const modal = byId('message-center-modal');
    if (modal) closeModalWithAnim(modal);
}

/**
 * Fetch a message page and update pagination state.
 */
async function fetchMessages(reset: boolean, requestedCursor: string = ''): Promise<void> {
    if (loading) return;
    if (!reset && !requestedCursor) return;
    loading = true;
    const loadingNode = byId('message-center-loading');
    const loadMore = byId('message-load-more') as HTMLElement | null;
    if (loadingNode && reset && messages.length === 0) loadingNode.hidden = false;
    if (loadMore) {
        loadMore.setAttribute('aria-busy', 'true');
        loadMore.classList.toggle('is-loading', !reset);
        syncLoadMoreButton(loadMore);
    }
    try {
        const cursor = reset ? '' : requestedCursor;
        const url = cursor ? `/api/messages?limit=30&cursor=${encodeURIComponent(cursor)}` : '/api/messages?limit=30';
        const {response, data: payload} = await fetchProto(url, UserMessageList);
        if (await stopForExpiredSession(response)) return;
        if (!response.ok) throw await localizedResponseError(response, 'messages.loadFailed');
        const typedPayload = payload as MessageListPayload | null;
        const page = Array.isArray(typedPayload?.messages) ? typedPayload.messages : [];
        let firstAddedMessageID = '';
        if (reset) {
            messages = page;
            cachedInitialPage = typedPayload;
        } else {
            firstAddedMessageID = appendUniqueMessagePage(page);
        }
        nextCursor = page.length > 0 && typeof typedPayload?.next_cursor === 'string' ? typedPayload.next_cursor : '';
        setUnreadCount(Number(typedPayload?.unread_count) || 0);
        renderMessages(firstAddedMessageID, true, reset);
    } catch (error) {
        console.error('Failed to load messages', error);
        showAlert(t('messages.loadFailed'), 'error');
    } finally {
        loading = false;
        if (loadingNode) loadingNode.hidden = true;
        if (loadMore) {
            loadMore.setAttribute('aria-busy', 'false');
            loadMore.classList.remove('is-loading');
            syncLoadMoreButton(loadMore);
        }
        updateMessageToolbarState();
    }
}

/**
 * Append a cursor page once per server-owned message ID.
 */
function appendUniqueMessagePage(page: UserMessage[]): string {
    const existingIDs = new Set<string>();
    for (const message of messages) existingIDs.add(String(message.id || ''));
    let firstAddedMessageID = '';
    for (const message of page) {
        const id = String(message.id || '');
        if (!id || existingIDs.has(id)) continue;
        if (!firstAddedMessageID) firstAddedMessageID = id;
        existingIDs.add(id);
        messages.push(message);
    }
    return firstAddedMessageID;
}

/**
 * Attach pagination directly to the stable button node.
 */
function bindLoadMoreButton(button: HTMLElement | null): void {
    if (!button || button.dataset.paginationBound === 'true') return;
    button.onclick = handleLoadMoreButtonClick;
    button.dataset.paginationBound = 'true';
}

/**
 * Synchronize message pagination visibility and disabled state.
 */
function syncLoadMoreButton(button: HTMLElement | null): void {
    if (!button) return;
    const hasMore = messages.length > 0 && nextCursor !== '';
    button.hidden = !hasMore;
    (button as HTMLButtonElement).disabled = loading || !hasMore;
    button.dataset.nextCursor = hasMore ? nextCursor : '';
    button.setAttribute('aria-disabled', String((button as HTMLButtonElement).disabled));
    bindLoadMoreButton(button);
}

/**
 * Load the cursor carried by the activated pagination button.
 */
function handleLoadMoreButtonClick(event: MouseEvent): void {
    event.preventDefault();
    const button = event.currentTarget as HTMLElement | null;
    if (!button || (button as HTMLButtonElement).disabled || button.hidden) return;
    void loadMoreMessages(button.dataset.nextCursor || '');
}

/**
 * Load the exact cursor stored on the visible pagination control.
 */
async function loadMoreMessages(cursor: string): Promise<void> {
    if (cursor && !loading) await fetchMessages(false, cursor);
}

/**
 * Render current message state using text-only DOM nodes.
 */
function renderMessages(focusMessageID: string = '', animateEntries: boolean = false, hideLoading: boolean = false): void {
    const body = byId('message-center-body');
    const list = byId('message-center-list');
    const empty = byId('message-center-empty');
    const loadMore = byId('message-load-more') as HTMLElement | null;
    if (!list || !empty || !loadMore) return;
    let focusedCard: HTMLElement | null = null;

    function mutateMessageDOM(): void {
        if (!list || !empty) return;
        if (hideLoading) {
            const loadingNode = byId('message-center-loading');
            if (loadingNode) loadingNode.hidden = true;
        }
        empty.hidden = messages.length !== 0;
        syncLoadMoreButton(loadMore);
        let startIndex = 0;
        if (focusMessageID) {
            for (let index = 0; index < messages.length; index++) {
                if (messages[index].id === focusMessageID) {
                    startIndex = index;
                    break;
                }
            }
        }
        const appendOnly = Boolean(focusMessageID) && startIndex > 0 && list.children.length === startIndex;
        if (!appendOnly) {
            list.innerHTML = '';
            startIndex = 0;
        }
        for (let index = startIndex; index < messages.length; index++) {
            const message = messages[index];
            const card = buildMessageCard(message);
            if (animateEntries) card.classList.add('is-entering');
            if (focusMessageID && message.id === focusMessageID) {
                focusedCard = card;
            }
            list.appendChild(card);
        }
    }

    const resize = morphElementHeight(body, mutateMessageDOM, {duration: 320});
    updateMessageToolbarState();
    if (focusedCard) void revealFocusedMessage(resize, focusedCard);
}

/**
 * Scroll a newly added message into view after the dialog body finishes resizing.
 */
async function revealFocusedMessage(resize: Promise<void>, card: HTMLElement): Promise<void> {
    await resize;
    if (card.isConnected) card.scrollIntoView({behavior: 'smooth', block: 'nearest'});
}

/**
 * Build one safe, interactive message card.
 */
function buildMessageCard(message: UserMessage): HTMLElement {
    const presentation = messagePresentation(message);
    const card = el('article', {
        class: `message-card${message.read_at ? '' : ' is-unread'}`,
        'data-message-id': String(message.id || ''),
        'data-severity': String(message.severity || 'info')
    });
    const heading = el('div', {class: 'message-card-heading'},
        el('div', {class: 'message-card-title-row'},
            el('span', {class: 'message-severity-badge'}, messageSeverityLabel(message.severity)),
            el('h3', {class: 'message-card-title'}, presentation.title)
        )
    );
    if (!message.read_at) {
        heading.appendChild(el('span', {class: 'message-card-unread-dot', 'aria-label': t('messages.unread')}));
    }
    card.appendChild(heading);
    card.appendChild(el('p', {class: 'message-card-body'}, presentation.body));
    const sender = message.sender
        ? createUserIdentity(message.sender as string, {template: 'messages.from'})
        : el('span', {}, t('messages.system'));
    const messageMeta = el('span', {class: 'message-card-meta'}, sender);
    messageMeta.appendChild(document.createTextNode(` · ${formatMessageDate(message.created_at)}`));
    const footer = el('div', {class: 'message-card-footer'},
        messageMeta,
        buildMessageActions(message)
    );
    card.appendChild(footer);
    return card;
}

/**
 * Translate a message severity into the composer terminology.
 */
function messageSeverityLabel(severity?: string): string {
    switch (severity) {
        case 'success':
            return t('messages.severitySuccess');
        case 'warning':
            return t('messages.severityWarning');
        case 'error':
            return t('messages.severityError');
        default:
            return t('messages.severityInfo');
    }
}

/**
 * Resolve optional feature-specific text while retaining persisted fallback text.
 */
function messagePresentation(message: UserMessage): { title: string; body: string } {
    const renderer = message.kind ? messageRenderers.get(message.kind) : undefined;
    if (renderer) {
        const rendered = renderer(message) || {};
        return {
            title: String(rendered.title || message.title || ''),
            body: String(rendered.body || message.body || '')
        };
    }
    return {title: String(message.title || ''), body: String(message.body || '')};
}

/**
 * Build status and action controls for one message.
 */
function buildMessageActions(message: UserMessage): HTMLElement {
    const actions = el('div', {class: 'message-card-actions'});
    const pending = message.action_kind && message.action_status === 'pending';
    const handler = message.action_kind ? actionHandlers.get(message.action_kind) : undefined;
    if (pending && handler) {
        actions.appendChild(messageButton('reject', t('messages.reject'), 'pill-btn pill-btn--soft pill-btn--sm'));
        actions.appendChild(messageButton('accept', t('messages.accept'), 'pill-btn pill-btn--primary pill-btn--sm'));
    } else if (message.action_status) {
        actions.appendChild(el('span', {class: 'message-action-status'}, actionStatusLabel(message.action_status)));
    }
    if (!pending) {
        actions.appendChild(messageButton('delete', t('common.delete'), 'pill-btn pill-btn--danger pill-btn--sm'));
    }
    return actions;
}

/**
 * Create a delegated message operation button.
 */
function messageButton(operation: string, label: string, className: string): HTMLButtonElement {
    return el('button', {
        type: 'button',
        class: className,
        'data-message-operation': operation
    }, label) as HTMLButtonElement;
}

/**
 * Translate a terminal or pending action status.
 */
function actionStatusLabel(status: string): string {
    const key = `messages.action.${status}`;
    const translated = t(key);
    return translated === key ? status : translated;
}

/**
 * Format a millisecond timestamp in the active browser locale.
 */
function formatMessageDate(timestamp?: number | string | null): string {
    const value = timestampMilliseconds(timestamp || 0);
    if (!Number.isFinite(value) || value <= 0) return '';
    return new Intl.DateTimeFormat(undefined, {dateStyle: 'medium', timeStyle: 'short'}).format(new Date(value));
}

/**
 * Handle delegated read, delete, accept, and reject operations.
 */
async function handleMessageListClick(event: MouseEvent): Promise<void> {
    const target = event.target as HTMLElement | null;
    if (!target) return;
    const card = target.closest('.message-card') as HTMLElement | null;
    if (!card) return;
    const message = messages.find(candidate => candidate.id === card.dataset.messageId);
    if (!message) return;
    const operationButton = target.closest('[data-message-operation]') as HTMLElement | null;
    if (operationButton) {
        const operation = operationButton.dataset.messageOperation;
        if (operation === 'delete') {
            await deleteMessage(message);
        } else if (operation === 'accept' || operation === 'reject') {
            await executeMessageAction(message, operation);
        }
        return;
    }
    if (!message.read_at) await markMessageRead(message);
}

/**
 * Mark one message read and update local unread state.
 */
async function markMessageRead(message: UserMessage): Promise<void> {
    try {
        const {response} = await postProto(`/api/messages/${encodeURIComponent(message.id || '')}/read`, null, null, StatusOk);
        if (!response.ok) throw await localizedResponseError(response, 'messages.updateFailed');
        message.read_at = Date.now();
        setUnreadCount(Math.max(0, unreadCount - 1));
        renderMessages();
    } catch (error) {
        console.error('Failed to mark message read', error);
    }
}

/**
 * Mark all visible and server-side messages read.
 */
async function markAllRead(): Promise<void> {
    try {
        const {response} = await postProto('/api/messages/read-all', null, null, MarkAllReadResponse);
        if (!response.ok) throw await localizedResponseError(response, 'messages.updateFailed');
        const now = Date.now();
        for (const message of messages) message.read_at = message.read_at || now;
        setUnreadCount(0);
        renderMessages();
    } catch (error) {
        console.error('Failed to mark all messages read', error);
        showAlert(t('messages.updateFailed'), 'error');
    }
}

/**
 * Clear every dismissible notification after explicit confirmation.
 */
async function clearAllMessages(): Promise<void> {
    if (clearingMessages || loading) return;
    clearingMessages = true;
    updateMessageToolbarState();
    try {
        const confirmed = await showConfirm(t('messages.clearAllConfirm'), {
            title: t('messages.clearAll'),
            confirmText: t('messages.clearAll'),
            danger: true
        });
        if (!confirmed) return;
        setClearMessagesBusy(true);
        const {response, data: payload} = await sendProto('/api/messages', 'DELETE', null, null, ClearMessagesResponse);
        if (!response.ok) throw await localizedResponseError(response, 'messages.clearFailed');
        await animateDismissibleMessagesOut();
        await fetchMessages(true);
        showAlert(t('messages.cleared', {
            count: Number((payload as {
                deleted?: number | string
            } | null)?.deleted) || 0
        }), 'success');
    } catch (error) {
        console.error('Failed to clear messages', error);
        showAlert(t('messages.clearFailed'), 'error');
    } finally {
        clearingMessages = false;
        setClearMessagesBusy(false);
        updateMessageToolbarState();
    }
}

/**
 * Toggle clear-all progress feedback without replacing its translated label.
 */
function setClearMessagesBusy(busy: boolean): void {
    const button = byId('message-clear-all');
    if (!button) return;
    button.classList.toggle('is-loading', busy);
    button.setAttribute('aria-busy', String(busy));
}

/**
 * Keep bulk message controls synchronized with loaded and server-side state.
 */
function updateMessageToolbarState(): void {
    const markAll = byId('message-mark-all-read') as HTMLButtonElement | null;
    const clearAll = byId('message-clear-all') as HTMLButtonElement | null;
    if (markAll) markAll.disabled = loading || unreadCount === 0;
    if (clearAll) clearAll.disabled = clearingMessages || loading || (messages.length === 0 && !nextCursor);
}

/**
 * Delete a non-pending message owned by the current user.
 */
async function deleteMessage(message: UserMessage): Promise<void> {
    try {
        const {response} = await sendProto(`/api/messages/${encodeURIComponent(message.id || '')}`, 'DELETE', null, null, StatusOk);
        if (!response.ok) throw await localizedResponseError(response, 'messages.deleteFailed');
        const remainingMessages: UserMessage[] = [];
        for (const candidate of messages) {
            if (candidate.id !== message.id) remainingMessages.push(candidate);
        }
        const card = findMessageCard(message.id || '');
        const showEmpty = remainingMessages.length === 0 && !nextCursor;
        const resizePlan = card ? prepareMessageRemovalDialogResize([card], showEmpty) : null;
        const empty = byId('message-center-empty');
        const emptyAnimation = showEmpty ? expandMessageEmptyState(empty, 220) : Promise.resolve();
        await Promise.all([
            collapseMessageCard(message.id || ''),
            emptyAnimation,
            animateMessageDialogResize(resizePlan, 220)
        ]);
        if (!message.read_at) setUnreadCount(Math.max(0, unreadCount - 1));
        messages = remainingMessages;
        card?.remove();
        syncMessageListControls();
        if (messages.length === 0 && nextCursor) await fetchMessages(true);
    } catch (error) {
        console.error('Failed to delete message', error);
        showAlert(t('messages.deleteFailed'), 'error');
    }
}

/**
 * Collapse and fade a message before removing it from local state.
 */
async function collapseMessageCard(messageID: string): Promise<void> {
    const card = findMessageCard(messageID);
    if (!card) return;
    card.classList.add('is-leaving');
    await collapseMessageCardElement(card, 220);
}

/**
 * Collapse a card's box and vertical padding together so no padding-height
 * plateau remains at the end of the exit animation.
 */
async function collapseMessageCardElement(card: HTMLElement, duration: number): Promise<void> {
    if (prefersReducedMotion() || typeof card.animate !== 'function') {
        card.hidden = true;
        card.style.display = 'none';
        return;
    }
    const computed = getComputedStyle(card);
    const animation = card.animate([
        {
            height: `${card.getBoundingClientRect().height}px`,
            paddingTop: computed.paddingTop,
            paddingBottom: computed.paddingBottom,
            borderBottomWidth: computed.borderBottomWidth,
            opacity: 1
        },
        {
            height: '0px',
            paddingTop: '0px',
            paddingBottom: '0px',
            borderBottomWidth: '0px',
            opacity: 0
        }
    ], {
        duration,
        easing: 'cubic-bezier(0.4, 0, 0.2, 1)',
        fill: 'both'
    });
    try {
        await animation.finished;
    } catch (error) {
        if ((error as Error)?.name !== 'AbortError') console.warn('Message card exit did not finish', error);
    }
    card.hidden = true;
    card.style.display = 'none';
    try {
        animation.cancel();
    } catch (error) {
        console.warn('Failed to release message card exit', error);
    }
}

/**
 * Reveal the empty state while its padding and height grow from zero.
 */
async function expandMessageEmptyState(empty: HTMLElement | null, duration: number): Promise<void> {
    if (!empty) return;
    empty.hidden = false;
    empty.style.display = 'block';
    empty.classList.add('is-visible');
    if (prefersReducedMotion() || typeof empty.animate !== 'function') return;
    const computed = getComputedStyle(empty);
    const targetHeight = empty.getBoundingClientRect().height;
    empty.style.overflow = 'hidden';
    const animation = empty.animate([
        {height: '0px', paddingTop: '0px', paddingBottom: '0px', opacity: 0},
        {
            height: `${targetHeight}px`,
            paddingTop: computed.paddingTop,
            paddingBottom: computed.paddingBottom,
            opacity: 1
        }
    ], {
        duration,
        easing: 'cubic-bezier(0.4, 0, 0.2, 1)',
        fill: 'both'
    });
    try {
        await animation.finished;
    } catch (error) {
        if ((error as Error)?.name !== 'AbortError') console.warn('Message empty state entry did not finish', error);
    }
    try {
        animation.cancel();
    } catch (error) {
        console.warn('Failed to release message empty state entry', error);
    }
    empty.style.display = '';
    empty.style.overflow = '';
}

/**
 * Find a rendered message card without interpolating an unescaped selector.
 */
function findMessageCard(messageID: string): HTMLElement | null {
    const escapedID = CSS.escape(String(messageID || ''));
    return document.querySelector(`.message-card[data-message-id="${escapedID}"]`);
}

/**
 * Identify workflow messages that cannot be dismissed yet.
 */
function isPendingActionMessage(message: UserMessage): boolean {
    return Boolean(message.action_kind) && message.action_status === 'pending';
}

/**
 * Animate all currently loaded dismissible notifications out together.
 */
async function animateDismissibleMessagesOut(): Promise<void> {
    const retainedMessages: UserMessage[] = [];
    const removableCards: HTMLElement[] = [];
    for (const message of messages) {
        if (isPendingActionMessage(message)) {
            retainedMessages.push(message);
            continue;
        }
        const card = findMessageCard(message.id || '');
        if (card) removableCards.push(card);
    }
    if (removableCards.length > 0) {
        const showEmpty = retainedMessages.length === 0;
        const resizePlan = prepareMessageRemovalDialogResize(removableCards, showEmpty);
        const animations: Promise<void>[] = [animateMessageDialogResize(resizePlan, 220)];
        const empty = byId('message-center-empty');
        if (showEmpty) animations.push(expandMessageEmptyState(empty, 220));
        for (const card of removableCards) {
            card.classList.add('is-leaving');
            animations.push(collapseMessageCardElement(card, 220));
        }
        await Promise.all(animations);
        for (const card of removableCards) card.remove();
    }
    messages = retainedMessages;
    nextCursor = '';
    syncMessageListControls();
}

/**
 * Update empty and pagination controls without rebuilding cards after an exit.
 */
function syncMessageListControls(): void {
    const empty = byId('message-center-empty');
    const loadMore = byId('message-load-more') as HTMLElement | null;
    if (empty) empty.hidden = messages.length !== 0;
    syncLoadMoreButton(loadMore);
    updateMessageToolbarState();
    window.dispatchEvent(new Event('messageUnreadChanged'));
}

/**
 * Restore an element's exact previous inline-style attribute.
 */
function restoreInlineStyle(element: HTMLElement, inlineStyle: string | null): void {
    if (inlineStyle === null) {
        element.removeAttribute('style');
    } else {
        element.setAttribute('style', inlineStyle);
    }
}

/**
 * Start a no-paint measurement transaction for the message dialog shell.
 */
function beginMessageDialogResize(): MessageDialogResizePlan | null {
    const dialog = document.querySelector('#message-center-modal .message-center-modal-content');
    if (!(dialog instanceof HTMLElement) || prefersReducedMotion() || typeof dialog.animate !== 'function') return null;
    const from = dialog.getBoundingClientRect().height;
    messageDialogHeightGeneration++;
    if (messageDialogHeightAnimation) {
        try {
            messageDialogHeightAnimation.cancel();
        } catch (error) {
            console.warn('Failed to cancel message dialog resize', error);
        }
        messageDialogHeightAnimation = null;
    }
    dialog.style.height = '';
    return {dialog, from, to: from, generation: messageDialogHeightGeneration};
}

/**
 * Measure the shell after selected cards disappear and the empty state settles.
 */
function prepareMessageRemovalDialogResize(cards: HTMLElement[], showEmpty: boolean): MessageDialogResizePlan | null {
    const empty = byId('message-center-empty');
    const list = byId('message-center-list');
    const cardSnapshots: { card: HTMLElement; hidden: boolean; style: string | null }[] = [];
    for (const card of cards) {
        cardSnapshots.push({card, hidden: Boolean(card.hidden), style: card.getAttribute('style')});
    }
    const emptyStyle = empty?.getAttribute('style') ?? null;
    const emptyHidden = empty?.hidden ?? true;
    const emptyVisible = Boolean(empty?.classList.contains('is-visible'));
    const listStyle = list?.getAttribute('style') ?? null;
    const removesWholeList = Boolean(list) && Boolean(cards.length === list?.children.length);
    const plan = beginMessageDialogResize();
    if (!plan) return null;
    for (const card of cards) {
        card.hidden = true;
        card.style.display = 'none';
    }
    if (list && removesWholeList) list.style.display = 'none';
    if (empty) {
        empty.hidden = !showEmpty;
        empty.style.display = showEmpty ? 'block' : 'none';
        empty.style.height = showEmpty ? 'auto' : '0px';
        empty.style.opacity = showEmpty ? '1' : '0';
        empty.classList.toggle('is-visible', showEmpty);
    }
    void plan.dialog.offsetHeight;
    plan.to = plan.dialog.getBoundingClientRect().height;
    for (const snapshot of cardSnapshots) {
        restoreInlineStyle(snapshot.card, snapshot.style);
        snapshot.card.hidden = snapshot.hidden;
    }
    if (list) restoreInlineStyle(list, listStyle);
    if (empty) {
        restoreInlineStyle(empty, emptyStyle);
        empty.hidden = emptyHidden;
        empty.classList.toggle('is-visible', emptyVisible);
    }
    plan.dialog.style.height = `${plan.from}px`;
    return plan;
}

/**
 * Resolve on the next painted animation frame.
 */
function waitForAnimationFrame(): Promise<void> {
    return new Promise(resolveOnAnimationFrame);
}

function resolveOnAnimationFrame(resolve: (value: void | PromiseLike<void>) => void): void {
    window.requestAnimationFrame(() => resolve());
}

/**
 * Animate a prepared dialog shell resize and then release its inline height.
 */
async function animateMessageDialogResize(plan: MessageDialogResizePlan | null, duration: number): Promise<void> {
    if (!plan) return;
    if (Math.abs(plan.from - plan.to) < 0.5) {
        if (plan.generation === messageDialogHeightGeneration) plan.dialog.style.height = '';
        return;
    }
    let animation: Animation;
    try {
        animation = plan.dialog.animate([
            {height: `${plan.from}px`},
            {height: `${plan.to}px`}
        ], {
            duration,
            easing: 'cubic-bezier(0.4, 0, 0.2, 1)',
            fill: 'forwards'
        });
    } catch (error) {
        console.warn('Failed to animate message dialog resize', error);
        if (plan.generation === messageDialogHeightGeneration) plan.dialog.style.height = '';
        return;
    }
    messageDialogHeightAnimation = animation;
    try {
        await animation.finished;
    } catch (error) {
        if ((error as Error)?.name !== 'AbortError') console.warn('Message dialog resize did not finish', error);
    }
    if (plan.generation !== messageDialogHeightGeneration) return;
    plan.dialog.style.height = `${plan.to}px`;
    messageDialogHeightAnimation = null;
    try {
        animation.cancel();
    } catch (error) {
        console.warn('Failed to release message dialog resize', error);
    }
    await waitForAnimationFrame();
    if (plan.generation === messageDialogHeightGeneration) plan.dialog.style.height = '';
}

/**
 * Delegate an action decision to its trusted feature module.
 */
async function executeMessageAction(message: UserMessage, decision: 'accept' | 'reject'): Promise<void> {
    const handler = message.action_kind ? actionHandlers.get(message.action_kind) : undefined;
    if (!handler) return;
    try {
        if (await handler(message, decision)) {
            message.action_status = decision === 'accept' ? 'accepted' : 'rejected';
            message.acted_at = Date.now();
            if (!message.read_at) {
                message.read_at = message.acted_at;
                setUnreadCount(Math.max(0, unreadCount - 1));
            }
            renderMessages();
        }
    } catch (error) {
        console.error('Failed to execute message action', error);
        showAlert(t('messages.actionFailed'), 'error');
    }
}

/**
 * Fetch and display only the unread badge count, advancing AFK backoff when unchanged.
 */
export async function refreshMessageUnreadCount(fromPoll: boolean = false): Promise<void> {
    if (!cachedIsLoggedIn) return;
    if (pollInFlight) return;
    pollInFlight = true;
    try {
        const {response, data: payload} = await fetchProto('/api/messages/unread-count', UnreadCountResponse);
        if (await stopForExpiredSession(response)) return;
        if (!response.ok || !payload) return;
        const count = Number((payload as { unread_count?: number | string }).unread_count) || 0;
        if (fromPoll) {
            setUnreadCountFromPoll(count);
        } else {
            setUnreadCount(count);
        }
    } catch (error) {
        console.error('Failed to refresh unread messages', error);
    } finally {
        pollInFlight = false;
    }
}

/**
 * Update the bell badge with a bounded display value and record unread count changes.
 */
function applyUnreadCountUpdate(count: number, fromPoll: boolean): void {
    unreadCount = Math.max(0, Number.isFinite(count) ? Math.floor(count) : 0);
    const {changed} = advanceUnreadPollState(unreadPollState, unreadCount, fromPoll, Date.now());
    const badges = [
        byId('message-unread-badge'),
        byId('profile-message-unread-badge'),
    ].filter(Boolean) as HTMLElement[];
    badges.forEach(badge => {
        badge.hidden = unreadCount === 0;
        badge.textContent = unreadCount > 99 ? '99+' : String(unreadCount);
    });
    updateMessageToolbarState();
    window.dispatchEvent(new Event('messageUnreadChanged'));
    if (changed && pollActive && !fromPoll) {
        scheduleNextPoll(getUnreadPollIntervalMs(unreadPollState.stage));
    }
}

function setUnreadCount(count: number): void {
    applyUnreadCountUpdate(count, false);
}

function setUnreadCountFromPoll(count: number): void {
    applyUnreadCountUpdate(count, true);
}

function scheduleNextPoll(delayMs: number = getUnreadPollIntervalMs(unreadPollState.stage)): void {
    if (pollTimer) {
        window.clearTimeout(pollTimer);
        pollTimer = 0;
    }
    if (!pollActive || !cachedIsLoggedIn) return;
    const boundedDelay = Math.max(1000, delayMs);
    pollTimer = window.setTimeout(async () => {
        pollTimer = 0;
        await refreshMessageUnreadCount(true);
        if (pollActive && cachedIsLoggedIn) {
            scheduleNextPoll(getUnreadPollIntervalMs(unreadPollState.stage));
        }
    }, boundedDelay);
}

/**
 * Step back one AFK polling stage on page navigation (never below stage 0).
 */
function handlePageNavigation(): void {
    if (!pollActive || !cachedIsLoggedIn) return;
    const now = Date.now();
    if (now - lastNavigationStepAt < 100) return;
    lastNavigationStepAt = now;

    const {prevStage, nextStage} = recoverUnreadPollStageOnNavigation(unreadPollState);
    if (nextStage === prevStage) return;

    const targetInterval = getUnreadPollIntervalMs(nextStage);
    const elapsed = unreadPollState.lastPollAt > 0 ? Math.max(0, now - unreadPollState.lastPollAt) : 0;
    if (elapsed >= targetInterval) {
        if (pollTimer) {
            window.clearTimeout(pollTimer);
            pollTimer = 0;
        }
        void refreshMessageUnreadCount(true).then(() => {
            if (pollActive && cachedIsLoggedIn) {
                scheduleNextPoll(getUnreadPollIntervalMs(unreadPollState.stage));
            }
        });
        return;
    }
    scheduleNextPoll(targetInterval - elapsed);
}

/**
 * Start unread polling with multi-stage AFK backoff and perform an immediate refresh if needed.
 */
function startPolling(initialUnread: number | null = null): void {
    stopPolling();
    pollActive = true;
    unreadPollState.stage = 0;
    unreadPollState.lastObservedCount = null;
    unreadPollState.unchangedStreak = 0;
    unreadPollState.lastPollAt = Date.now();
    if (typeof initialUnread === 'number' && Number.isFinite(initialUnread)) {
        setUnreadCount(initialUnread);
        scheduleNextPoll(getUnreadPollIntervalMs(unreadPollState.stage));
    } else {
        void refreshMessageUnreadCount(true).finally(() => {
            if (pollActive && cachedIsLoggedIn) {
                scheduleNextPoll(getUnreadPollIntervalMs(unreadPollState.stage));
            }
        });
    }
}

/**
 * Stop unread polling.
 */
function stopPolling(): void {
    pollActive = false;
    if (pollTimer) window.clearTimeout(pollTimer);
    pollTimer = 0;
    unreadPollState.stage = 0;
    unreadPollState.lastObservedCount = null;
    unreadPollState.unchangedStreak = 0;
    unreadPollState.lastPollAt = 0;
}

/**
 * React to login/logout state emitted by the auth module.
 */
function handleAuthChanged(event: CustomEvent<{ isLoggedIn?: boolean; unreadCount?: number }>): void {
    if (event.detail?.isLoggedIn) {
        startPolling(event.detail?.unreadCount ?? null);
    } else {
        stopPolling();
        messages = [];
        nextCursor = '';
        setUnreadCount(0);
        closeMessageCenter();
    }
}

/**
 * Re-render localized labels and feature message text.
 */
function handleLanguageChanged(): void {
    renderMessages();
}
