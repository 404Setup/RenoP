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
import {showAlert} from '../alert.js';
import {putProto} from '../api.js';
import {byId, el} from '@renop/ui/dom';
import {CreateAccessTokenRequest, CreateAccessTokenResponse} from '@renop/proto';
import {createIcon, RenopDialog, runButtonAction} from '../components.js';
import {
    attachPasswordStrength,
    confirmWeakPasswordIfNeeded,
    getPasswordLengthError,
    PasswordStrengthController
} from '../password-strength.js';
import {getUserProfile, invalidateUserProfiles} from '../user-profiles.js';
import {writeClipboardText} from '../clipboard.js';
import {responseErrorMessage} from '../response-errors.js';
import {morphElementHeight} from '@renop/ui/height-anim';
import {
    cancelUserPermissionLoad,
    populateUserPermissions,
    selectedUserPermissions,
    updateUserPermissionCount,
} from './permissions.js';

const userEditorIds = Object.freeze({
    modal: 'user-editor-modal',
    form: 'user-editor-form',
    originalName: 'user-original-name',
    username: 'user-name',
    nickname: 'user-nickname',
    password: 'user-password',
    title: 'user-editor-title',
    subtitle: 'user-editor-subtitle',
    close: 'user-editor-close',
    cancel: 'user-editor-cancel',
    submit: 'user-editor-submit',
});

let passwordStrengthController: PasswordStrengthController | null = null;
let usersRefreshHandler: ((() => void | Promise<void>)) | null = null;
let currentModalStep = 1;
let advanceModalStep: ((step: number, direction?: string) => void) | null = null;

export interface UserAccountLike {
    name?: string;
    permissions?: string[];
}

/**
 * Registers the callback used to refresh the users table after a successful save.
 * @param handler - Refresh callback.
 */
export function setUsersRefreshHandler(handler?: (() => void | Promise<void>) | null): void {
    usersRefreshHandler = typeof handler === 'function' ? handler : null;
}

/**
 * Invokes the registered users-table refresh callback.
 */
async function refreshUsersList(): Promise<void> {
    if (typeof usersRefreshHandler === 'function') await usersRefreshHandler();
}

interface UserFieldOptions {
    id: string;
    labelKey: string;
    hintKey: string;
    type: string;
    value?: string;
    placeholderKey: string;
    autocomplete?: string;
    required?: boolean;
}

/**
 * Creates one labeled input group with declarative localization attributes.
 */
function createUserField({
                             id,
                             labelKey,
                             hintKey,
                             type,
                             value,
                             placeholderKey,
                             autocomplete,
                             required = false
                         }: UserFieldOptions): {
    group: HTMLElement;
    input: HTMLInputElement;
} {
    const hintId = `${id}-hint`;
    const input = el('input', {
        id,
        type,
        value: value || '',
        autocomplete,
        required,
        class: 'user-editor-input',
        placeholder: t(placeholderKey),
        'data-i18n-placeholder': placeholderKey,
        'aria-describedby': hintId,
    }) as HTMLInputElement;
    const label = el('label', {htmlFor: id},
        el('span', {'data-i18n': labelKey}, t(labelKey)),
        el('span', {id: hintId, class: 'user-editor-field-hint', 'data-i18n': hintKey}, t(hintKey))
    );
    return {group: el('div', {class: 'form-group user-editor-field'}, label, input), input};
}

/**
 * Creates a semantic editor section with a shared title icon.
 */
function createUserSection(icon: string, titleKey: string, descriptionKey: string, children: Node[], modifier: string): HTMLElement {
    return el('section', {class: `user-editor-section user-editor-section--${modifier}`},
        el('div', {class: 'user-editor-section-header'},
            createIcon(icon, {class: 'user-editor-section-icon'}),
            el('div', {class: 'user-editor-section-heading'},
                el('h4', {class: 'user-editor-section-title', 'data-i18n': titleKey}, t(titleKey)),
                el('p', {class: 'user-editor-section-desc', 'data-i18n': descriptionKey}, t(descriptionKey))
            )
        ),
        ...children
    );
}

/**
 * Validates and saves the current user editor form.
 */
async function handleUserSubmit(event: SubmitEvent, dialog: RenopDialog): Promise<void> {
    event.preventDefault();
    if (currentModalStep === 1) {
        if (typeof advanceModalStep === 'function') advanceModalStep(2, 'forward');
        return;
    }
    const originalName = (byId(userEditorIds.originalName) as HTMLInputElement | null)?.value.trim() || '';
    const username = (byId(userEditorIds.username) as HTMLInputElement | null)?.value.trim() || '';
    const nickname = (byId(userEditorIds.nickname) as HTMLInputElement | null)?.value.trim() || '';
    const password = (byId(userEditorIds.password) as HTMLInputElement | null)?.value || '';

    if ((!originalName || username.toLowerCase() !== originalName.toLowerCase()) &&
        !/^[A-Za-z0-9_]{4,18}$/.test(username)) {
        showAlert(t('profile.usernameHint'), 'error');
        byId(userEditorIds.username)?.focus();
        return;
    }
    if (Array.from(nickname).length > 36) {
        showAlert(t('profile.nicknameHint'), 'error');
        byId(userEditorIds.nickname)?.focus();
        return;
    }
    if (password) {
        const lengthError = getPasswordLengthError(password);
        if (lengthError) {
            showAlert(lengthError, 'error');
            byId(userEditorIds.password)?.focus();
            return;
        }
        if (!(await confirmWeakPasswordIfNeeded(password))) return;
    }

    const targetName = originalName || username;
    const payload: {
        permissions: string[];
        nickname: string;
        is_create?: boolean;
        new_name?: string;
        secret?: string
    } = {
        permissions: selectedUserPermissions(),
        nickname
    };
    if (!originalName) payload.is_create = true;
    if (username !== originalName) payload.new_name = username;
    if (password) payload.secret = password;

    const submitButton = byId(userEditorIds.submit) as HTMLButtonElement | null;
    await runButtonAction(submitButton, async () => {
        submitButton?.setAttribute('aria-busy', 'true');
        try {
            const {response, data} = await putProto(
                `/api/users/${encodeURIComponent(targetName)}`,
                CreateAccessTokenRequest,
                payload,
                CreateAccessTokenResponse
            );
            if (!response.ok || !data) {
                const message = response.status === 409
                    ? t('profile.usernameExists')
                    : (response.status === 429
                        ? t('profile.renameRateLimited')
                        : (response.status === 400
                            ? t('profile.identityInvalid')
                            : await responseErrorMessage(response, 'users.failedSaveUser')));
                showAlert(message, 'error');
                return;
            }

            const generatedPassword = data.secret && data.secret !== password ? data.secret : '';
            invalidateUserProfiles(originalName, username);
            dialog.close(true);
            if (generatedPassword) showGeneratedPasswordDialog(generatedPassword);
            else showAlert(t('users.userSavedSuccess'), 'success');
            await refreshUsersList();
        } catch (error) {
            console.error('Failed to save user', error);
            showAlert(t('users.failedSaveUser'), 'error');
        } finally {
            submitButton?.removeAttribute('aria-busy');
        }
    });
}

/**
 * Opens a create-user or edit-user dialog.
 * @param account - Existing account record, or null when creating.
 */
export async function openUserModal(account: UserAccountLike | null = null): Promise<void> {
    const editing = Boolean(account && account.name);
    const profileRequest = editing && account?.name
        ? getUserProfile(account.name, {refresh: true}).catch(error => {
            console.error('Failed to load user profile for editing', error);
            return null;
        })
        : Promise.resolve(null);

    const username = createUserField({
        id: userEditorIds.username,
        labelKey: 'users.usernameLabel',
        hintKey: 'users.usernameHint',
        type: 'text',
        value: editing && account ? account.name : '',
        placeholderKey: 'users.usernamePlaceholder',
        autocomplete: 'username',
        required: true,
    });
    username.input.minLength = 4;
    username.input.maxLength = 18;

    const nickname = createUserField({
        id: userEditorIds.nickname,
        labelKey: 'profile.nicknameLabel',
        hintKey: 'profile.nicknameHint',
        type: 'text',
        value: '',
        placeholderKey: 'profile.nicknamePlaceholder',
        autocomplete: 'nickname',
    });
    nickname.input.addEventListener('input', () => {
        nickname.input.dataset.dirty = 'true';
    });

    const passwordHintKey = editing ? 'users.passwordEditHint' : 'users.passwordCreateHint';
    const password = createUserField({
        id: userEditorIds.password,
        labelKey: 'users.passwordLabel',
        hintKey: passwordHintKey,
        type: 'password',
        value: '',
        placeholderKey: 'users.passwordPlaceholder',
        autocomplete: 'new-password',
    });

    const identitySection = createUserSection(
        'identity',
        'users.accountSectionTitle',
        editing ? 'users.accountSectionEditDesc' : 'users.accountSectionCreateDesc',
        [el('div', {class: 'user-editor-fields'}, username.group, nickname.group, password.group)],
        'identity'
    );

    const permissionCount = el('span', {
        class: 'user-permission-count',
        id: 'user-permissions-count',
        'data-count': '0',
    }, t('users.rolesSelected', {count: 0}));
    const permissionsPanel = el('div', {class: 'roles-panel user-permissions-panel', id: 'user-permissions-grid'});
    const permissionsSection = createUserSection(
        'settings',
        'users.rolesLabel',
        'users.rolesSectionDesc',
        [permissionsPanel],
        'permissions'
    );
    permissionsSection.querySelector('.user-editor-section-header')?.appendChild(permissionCount);

    currentModalStep = 1;
    const step1 = el('div', {class: 'user-editor-step user-editor-step-1'}, identitySection);
    const step2 = el('div', {
        class: 'user-editor-step user-editor-step-2',
        style: {display: 'none'}
    }, permissionsSection);

    function validateStep1(): boolean {
        const originalName = (byId(userEditorIds.originalName) as HTMLInputElement | null)?.value.trim() || '';
        const usernameVal = (byId(userEditorIds.username) as HTMLInputElement | null)?.value.trim() || '';
        const nicknameVal = (byId(userEditorIds.nickname) as HTMLInputElement | null)?.value.trim() || '';
        const passwordVal = (byId(userEditorIds.password) as HTMLInputElement | null)?.value || '';

        if ((!originalName || usernameVal.toLowerCase() !== originalName.toLowerCase()) &&
            !/^[A-Za-z0-9_]{4,18}$/.test(usernameVal)) {
            showAlert(t('profile.usernameHint'), 'error');
            byId(userEditorIds.username)?.focus();
            return false;
        }
        if (Array.from(nicknameVal).length > 36) {
            showAlert(t('profile.nicknameHint'), 'error');
            byId(userEditorIds.nickname)?.focus();
            return false;
        }
        if (passwordVal) {
            const lengthError = getPasswordLengthError(passwordVal);
            if (lengthError) {
                showAlert(lengthError, 'error');
                byId(userEditorIds.password)?.focus();
                return false;
            }
        }
        return true;
    }

    const step1Tab = el('button', {
            type: 'button',
            class: 'user-editor-step-badge active',
            'aria-current': 'step',
            onClick: () => goToStep(1, 'backward'),
        },
        el('span', {class: 'user-editor-step-num'}, '1'),
        el('span', {'data-i18n': 'users.accountSectionTitle'}, t('users.accountSectionTitle'))
    );

    const stepConnector = el('div', {class: 'user-editor-step-connector'});

    const step2Tab = el('button', {
            type: 'button',
            class: 'user-editor-step-badge',
            onClick: () => goToStep(2, 'forward'),
        },
        el('span', {class: 'user-editor-step-num'}, '2'),
        el('span', {'data-i18n': 'users.rolesLabel'}, t('users.rolesLabel'))
    );

    const stepNav = el('nav', {
        class: 'user-editor-step-nav',
        'aria-label': 'Steps'
    }, step1Tab, stepConnector, step2Tab);

    function goToStep(step: number, _direction = 'forward') {
        if (step === currentModalStep) return;
        if (step === 2 && !validateStep1()) return;

        currentModalStep = step;
        const cancelBtn = byId(userEditorIds.cancel);
        const prevBtn = byId('user-editor-prev');
        const nextBtn = byId('user-editor-next');
        const submitBtn = byId(userEditorIds.submit);
        const modalContent = byId(userEditorIds.modal)?.querySelector('.modal-content')
            || document.querySelector(`#${userEditorIds.modal} .modal-content`);

        const mutate = () => {
            if (currentModalStep === 1) {
                step2.style.display = 'none';
                step1.style.display = 'block';
                step1.classList.remove('step-slide-forward', 'step-slide-backward');
                void step1.offsetWidth;
                step1.classList.add('step-slide-backward');

                step1Tab.classList.add('active');
                step1Tab.setAttribute('aria-current', 'step');
                step2Tab.classList.remove('active');
                step2Tab.removeAttribute('aria-current');

                if (cancelBtn) cancelBtn.style.display = '';
                if (prevBtn) prevBtn.style.display = 'none';
                if (nextBtn) nextBtn.style.display = '';
                if (submitBtn) submitBtn.style.display = 'none';
            } else {
                step1.style.display = 'none';
                step2.style.display = 'block';
                step2.classList.remove('step-slide-forward', 'step-slide-backward');
                void step2.offsetWidth;
                step2.classList.add('step-slide-forward');

                step2Tab.classList.add('active');
                step2Tab.setAttribute('aria-current', 'step');
                step1Tab.classList.remove('active');
                step1Tab.removeAttribute('aria-current');

                if (cancelBtn) cancelBtn.style.display = 'none';
                if (prevBtn) prevBtn.style.display = '';
                if (nextBtn) nextBtn.style.display = 'none';
                if (submitBtn) submitBtn.style.display = '';
            }
        };

        if (modalContent) {
            void morphElementHeight(modalContent as HTMLElement, mutate, {duration: 260});
        } else {
            mutate();
        }
    }

    advanceModalStep = goToStep;

    const body = el('div', {class: 'user-editor-body'},
        el('input', {
            type: 'hidden',
            id: userEditorIds.originalName,
            value: editing && account ? account.name : '',
        }),
        stepNav,
        step1,
        step2
    );

    void RenopDialog.show({
        id: userEditorIds.modal,
        className: 'user-editor-card',
        maxWidth: '920px',
        icon: editing ? 'edit' : 'userPlus',
        iconClass: 'user-editor-title-icon',
        title: editing ? t('users.editUserTitle') : t('users.createUserTitle'),
        titleId: userEditorIds.title,
        titleClass: 'modal-title user-editor-title',
        subtitle: t(editing ? 'users.accountSectionEditDesc' : 'users.accountSectionCreateDesc'),
        subtitleId: userEditorIds.subtitle,
        closeBtnId: userEditorIds.close,
        backdropId: 'user-editor-backdrop',
        form: {
            id: userEditorIds.form,
            className: 'user-editor-layout',
            onSubmit: handleUserSubmit,
        },
        bodyClass: 'modal-body user-editor-scroll',
        body,
        footerClass: 'modal-footer user-editor-footer',
        footer: [
            {
                text: t('users.cancelBtn'),
                className: 'action-btn',
                id: userEditorIds.cancel,
                onClick: (_event: Event, dialog: RenopDialog) => dialog.close(false),
            },
            {
                text: t('common.prev'),
                className: 'action-btn',
                id: 'user-editor-prev',
                style: {display: 'none'},
                onClick: () => goToStep(1, 'backward'),
            },
            {
                text: t('common.next'),
                className: 'action-btn primary-btn',
                id: 'user-editor-next',
                onClick: () => goToStep(2, 'forward'),
            },
            {
                text: t('users.saveBtn'),
                className: 'action-btn primary-btn',
                type: 'submit',
                id: userEditorIds.submit,
                style: {display: 'none'},
            },
        ],
        onClose: () => {
            cancelUserPermissionLoad();
            passwordStrengthController = null;
            advanceModalStep = null;
            currentModalStep = 1;
        },
    });

    passwordStrengthController = attachPasswordStrength(password.input);
    const initialPermissions = editing && account ? (account.permissions || []) : ['base'];
    requestAnimationFrame(() => username.input.isConnected && username.input.focus());
    const [, profile] = await Promise.all([
        populateUserPermissions(initialPermissions),
        profileRequest,
    ]);
    if (profile && nickname.input.isConnected && nickname.input.dataset.dirty !== 'true') {
        nickname.input.value = profile.nickname || '';
    } else if (editing && !profile && nickname.input.isConnected) {
        showAlert(t('profile.loadFailed'), 'error');
    }
}

/**
 * Opens the editor for one existing account.
 * @param account - Existing account record.
 */
export async function editUser(account: UserAccountLike): Promise<void> {
    await openUserModal(account);
}

/**
 * Shows an auto-generated password once with a copy action.
 * @param generatedPassword - Plaintext generated password returned by the server.
 */
function showGeneratedPasswordDialog(generatedPassword: string): void {
    const password = el('code', {class: 'user-generated-password', id: 'user-generated-password'}, generatedPassword);
    const copyButton = el('button', {
        type: 'button',
        id: 'user-generated-password-copy',
        class: 'action-btn user-generated-password-copy',
        onClick: async () => {
            try {
                await writeClipboardText(password.textContent || '');
                showAlert(t('prompt.copied'), 'success');
            } catch (error) {
                console.error('Failed to copy generated password', error);
            }
        },
    }, t('prompt.clickToCopy'));
    const body = el('div', {class: 'user-generated-password-dialog'},
        el('p', {class: 'user-generated-password-label', 'data-i18n': 'users.genPasswordLabel'},
            t('users.genPasswordLabel')),
        el('div', {class: 'user-generated-password-row'}, password, copyButton),
        el('p', {class: 'user-generated-password-warning', 'data-i18n': 'users.copySecretWarning'},
            t('users.copySecretWarning'))
    );
    void RenopDialog.show({
        id: 'user-password-result-modal',
        maxWidth: '500px',
        icon: 'success',
        title: t('users.userSavedSuccess'),
        closeBtnId: 'user-password-result-close',
        backdropId: 'user-password-result-backdrop',
        body,
        footer: [{
            text: t('common.ok'),
            className: 'action-btn primary-btn',
            id: 'user-password-result-confirm',
            onClick: (_event: Event, dialog: RenopDialog) => dialog.close(true),
        }],
    });
}

/**
 * Wires the create-user button to the user editor.
 */
export function initUsersModal(): void {
    byId('btn-create-user')?.addEventListener('click', () => void openUserModal());
}

if (typeof window !== 'undefined') {
    window.addEventListener('languageChanged', () => {
        const modal = byId(userEditorIds.modal);
        if (!modal || modal.style.display === 'none' || modal.style.display === '' || modal.dataset.isClosing === 'true') return;
        const editing = Boolean((byId(userEditorIds.originalName) as HTMLInputElement | null)?.value);
        const title = byId(userEditorIds.title);
        if (title) title.textContent = t(editing ? 'users.editUserTitle' : 'users.createUserTitle');
        const subtitle = byId(userEditorIds.subtitle);
        if (subtitle) subtitle.textContent = t(editing ? 'users.accountSectionEditDesc' : 'users.accountSectionCreateDesc');
        const cancel = byId(userEditorIds.cancel);
        const submit = byId(userEditorIds.submit);
        if (cancel) cancel.textContent = t('users.cancelBtn');
        if (submit) submit.textContent = t('users.saveBtn');
        const selected = selectedUserPermissions();
        void populateUserPermissions(selected).then(updateUserPermissionCount);
    });
}
