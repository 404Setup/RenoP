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
import {createSettingsGuide} from './documentation.ts';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {collapseElement, expandElement} from '@renop/ui/height-anim';
import {createJSONClient, fetchProto} from '../api.js';
import {MailReceipt, type MailReceiptData} from '@renop/proto';
import {buildInput, createSection, makeTagListInput} from '../cfg-ui.js';
import {
    createActionButton,
    createCallout,
    createFieldRow,
    createIcon,
    createSubHeader,
    createToggle,
    createToggleRow
} from '../components.js';
import {showAlert} from '../alert.js';
import {formatTimestamp} from '../time.js';
import {t} from '../i18n.js';
import {MAIL_STATUSES as STATUSES, mailStatusLabel} from '../mail-status.js';

const PROVIDERS: Record<string, string> = {
    smtp: 'SMTP',
    cloudflare: 'Cloudflare Email',
    graph: 'Microsoft Graph',
    ses: 'Amazon SES',
    resend: 'Resend',
    postmark: 'Postmark',
    sendgrid: 'SendGrid',
    mailgun: 'Mailgun',
    brevo: 'Brevo (Sendinblue)',
    aliyun: 'Aliyun DirectMail',
    tencent: 'Tencent Cloud SES',
    feishu: 'Feishu / Lark Mail'
};
const SECRET_KEYS = ['password', 'api_key', 'api_secret', 'session_token', 'client_secret', 'access_token', 'refresh_token'];

const requestJSON = createJSONClient<any, any>('/api/settings/mail', 'mail.requestFailed');

/** Build a button with shared async feedback and localized failures. */
function action(label: string, callback: (btn: HTMLButtonElement) => Promise<boolean | void> | boolean | void): HTMLButtonElement {
    return createActionButton(label, callback, {class: 'pill-btn pill-btn--soft', errorKey: 'mail.requestFailed'});
}

/** Apply provider defaults without retaining another provider's credentials. */
export function applyMailPreset(account: any, preset: any): void {
    const identity = Object.fromEntries(['id', 'name', 'enabled', 'from', 'from_name', 'scenes', 'quota', 'force_send', 'overage', 'balance_micros', 'fetch_balance']
        .filter(key => Object.hasOwn(account, key)).map(key => [key, account[key]]));
    if (account.pricing?.currency && account.pricing.currency !== preset.account.pricing?.currency) identity.balance_micros = null;
    for (const key of Object.keys(account)) delete account[key];
    Object.assign(account, structuredClone(preset.account), identity, {preset: preset.id});
}

/** Render recipient rules and keep the built-in list inactive in whitelist mode. */
export function renderMailRecipientPolicy(fields: HTMLElement, data: any, changed: () => void): void {
    const builtIn = createToggleRow(t('mail.disposableBlacklist'), t('mail.disposableBlacklistHint'),
        data.use_disposable_blacklist === true, (value: boolean) => {
            data.use_disposable_blacklist = value;
            changed();
        });
    const toggle = builtIn.querySelector('renop-toggle');
    const mode = makeCustomSelect(['blacklist', 'whitelist'].map(value => ({
        value,
        label: t(`mail.${value}`)
    })), data.list_mode, (value: string) => {
        data.list_mode = value;
        toggle?.toggleAttribute('disabled', value !== 'blacklist');
        changed();
    });
    mode.dataset.mailSelect = 'list_mode';
    mode.querySelector('button')?.setAttribute('aria-label', t('mail.list_mode'));
    toggle?.toggleAttribute('disabled', data.list_mode !== 'blacklist');
    fields.append(createFieldRow(t('mail.list_mode'), '', mode), builtIn,
        createFieldRow(t('mail.addresses'), t('mail.addressesHint'), makeTagListInput({
            items: data.addresses || [], placeholder: 'name@example.com, @example.com, .com',
            onChange: (values: string[]) => {
                data.addresses = values;
                changed();
            },
        })));
}

interface InputOptions {
    type?: string;
    hint?: string;
    min?: number;
    max?: number;
    scale?: number;
    optional?: boolean;
    label?: string;
}

/** Render global queue policy, provider accounts, previews, and delivery history. */
export function renderMailSettings(container: HTMLElement, data: any, changed: () => void): void {
    const wrap = el('div', {class: 'cfg-layout', id: 'settings-mail'});
    const section = createSection(createIcon('send'), t('mail.title'), t('mail.description'), {defaultCollapsed: true});
    const fields = section.querySelector<HTMLElement>('.cfg-fields');
    if (!fields) return;

    let presets: any[] = [];
    let scenes: string[] = [];
    let testReceipt: any = null;
    data.accounts ||= [];
    let testAccountID = data.accounts?.[0]?.id || '';
    const testStatus = el('div', {class: 'mail-status', role: 'status', 'aria-live': 'polite'});
    const previewContainer = el('div', {class: 'mail-padded'});
    let previewIframe: HTMLIFrameElement | null = null;
    const history = el('div', {class: 'mail-history', role: 'status'});
    let historyPage = 0, historyStatus = '', historyGeneration = 0, historyBusy = false;
    let previewScene = 'registration_verify';

    /** Add a bounded input and keep invalid edits visible to native validation. */
    function input(parent: HTMLElement, object: any, key: string, {
        type = 'text',
        hint = '',
        min,
        max,
        scale = 1,
        optional = false,
        label = key
    }: InputOptions = {}): HTMLInputElement {
        const value = object[key] == null ? '' : type === 'number' ? object[key] / scale : object[key];
        const control = buildInput(type, type === 'number' ? value : object[key] ?? '', '', event => {
            const raw = (event.target as HTMLInputElement).value;
            let next: any = raw;
            if (type === 'number') {
                next = optional && raw.trim() === '' ? null : Math.round(Number(raw) * scale);
                if (next !== null && (!Number.isSafeInteger(next) || (min != null && next < min) || (max != null && next > max))) {
                    control.setCustomValidity(t('mail.invalidNumber'));
                    changed();
                    return;
                }
            }
            control.setCustomValidity('');
            object[key] = next;
            changed();
        });
        if (type === 'number') {
            control.step = String(1 / scale);
            if (min != null) control.min = String(min / scale);
            if (max != null) control.max = String(max / scale);
        }
        control.dataset.mailField = key;
        control.setAttribute('aria-label', t(`mail.${label}`));
        if (type === 'email') control.required = true;
        if (type === 'password') control.autocomplete = 'new-password';
        if (type === 'text') control.maxLength = 1024;
        parent.appendChild(createFieldRow(t(`mail.${label}`), hint, control));
        return control;
    }

    /** Add one select using existing keyboard and focus behavior. */
    function select(parent: HTMLElement, object: any, key: string, values: any[], label = key, hint = ''): HTMLElement {
        const control = makeCustomSelect(values.map(value => typeof value === 'string' ? {
            value,
            label: t(`mail.${value}`)
        } : value), object[key], (value: string) => {
            object[key] = value;
            changed();
        });
        control.dataset.mailSelect = key;
        control.querySelector('button')?.setAttribute('aria-label', t(`mail.${label}`));
        parent.appendChild(createFieldRow(t(`mail.${label}`), hint, control));
        return control;
    }

    /** Render a duration as separately labelled count and unit controls. */
    function interval(parent: HTMLElement, value: any, label: string, units: string[], allowDisabled = false): void {
        const row = el('div', {class: 'mail-inline'});
        input(row, value, 'value', {type: 'number', min: allowDisabled ? undefined : 1, max: 31536000, label: 'count'});
        select(row, value, 'unit', units, 'unit');
        parent.appendChild(createFieldRow(t(`mail.${label}`), allowDisabled ? t(`mail.${label}Hint`) : '', row));
    }

    fields.appendChild(createToggleRow(t('mail.enabled'), '', data.enabled === true, (checked: boolean) => {
        data.enabled = checked;
        changed();
    }));
    input(fields, data, 'public_url', {hint: t('mail.publicURLHint')});
    input(fields, data, 'site_name');
    select(fields, data, 'template_style', ['card', 'compact', 'notice']);
    fields.appendChild(createFieldRow(t('mail.locale'), '', el('span', {}, t('mail.automaticLanguage'))));
    interval(fields, data.delay, 'delay', ['second', 'minute', 'hour'], true);
    interval(fields, data.calibration, 'calibration', ['minute', 'hour', 'day'], true);
    const rateConfigs: Array<[string, string[]]> = [['manual_rate', ['minute', 'hour', 'day']], ['account_rate', ['second', 'minute', 'hour', 'day']]];
    for (const [key, units] of rateConfigs) {
        input(fields, data[key], 'limit', {
            type: 'number',
            min: 1,
            max: 1000000,
            label: key,
            hint: t(`mail.${key}Hint`)
        });
        interval(fields, data[key].interval, key + 'Interval', units);
    }
    renderMailRecipientPolicy(fields, data, changed);

    const accountsSection = createSection(createIcon('send'), t('mail.accounts'), t('mail.routingHint'), {defaultCollapsed: true});
    const accountsFields = accountsSection.querySelector<HTMLElement>('.cfg-fields');
    if (!accountsFields) return;

    const accountsList = el('div', {class: 'cfg-service-stack', style: {marginTop: '1rem'}});
    const loadError = el('div', {class: 'mail-status', role: 'status'});
    const add = createActionButton(
        t('mail.addAccount'),
        async () => {
            if (data.accounts.length >= 64 || !presets.length) return;
            const preset = presets.find(value => value.id === 'smtp-custom') || presets[0];
            const id = Array.from(crypto.getRandomValues(new Uint32Array(4)), part => part.toString(16).padStart(8, '0')).join('');
            const account = {id, name: '', enabled: true, from: '', from_name: '', scenes: []};
            applyMailPreset(account, preset);
            data.accounts.push(account);
            changed();
            renderAccounts(account.id);
            const newCard = accountsList.querySelector<HTMLElement>(`[data-account-id="${account.id}"]`);
            if (newCard) void expandElement(newCard, {duration: 280});
            newCard?.querySelector<HTMLInputElement>('input')?.focus();
        },
        {icon: 'plus', class: 'pill-btn pill-btn--primary', errorKey: 'mail.requestFailed'}
    );
    add.disabled = true;

    const countBadge = el('span', {class: 'cfg-service-count-badge'}, `${data.accounts.length} / 64`);
    const toolbar = el('div', {class: 'cfg-service-toolbar'},
        el('div', {class: 'cfg-service-toolbar-left'},
            countBadge,
            createSettingsGuide('mail')
        ),
        add
    );
    accountsFields.append(toolbar, loadError, accountsList);

    const MAIL_PROVIDER_ICONS: Record<string, string> = {
        smtp: 'ssl',
        cloudflare: 'shield',
        graph: 'user',
        ses: 'cloud',
        resend: 'send',
        postmark: 'mail',
        sendgrid: 'send',
        mailgun: 'send',
        brevo: 'send',
        aliyun: 'cloud',
        tencent: 'network',
        feishu: 'send'
    };

    /** Display each account as its own collapsible section. */
    function renderAccounts(newId: string | null = null) {
        add.disabled = !presets.length || data.accounts.length >= 64;
        countBadge.textContent = `${data.accounts.length} / 64`;
        updateTestAccountOptions();

        const currentlyExpanded = new Set<string>();
        for (const child of Array.from(accountsList.children)) {
            const elChild = child as HTMLElement;
            if (elChild.dataset?.accountId && !elChild.classList.contains('is-collapsed')) {
                currentlyExpanded.add(elChild.dataset.accountId);
            }
        }
        if (newId) currentlyExpanded.add(newId);

        accountsList.replaceChildren();

        if (!data.accounts.length) {
            accountsList.appendChild(createCallout('info', t('mail.noAccounts')));
            return;
        }

        data.accounts.forEach((account: any) => {
            const isExpanded = newId ? account.id === newId : currentlyExpanded.has(account.id);
            const providerKey: string = account.provider || 'smtp';
            const providerIcon = MAIL_PROVIDER_ICONS[providerKey] || 'send';
            const accSection = createSection(
                createIcon(providerIcon),
                account.name || account.from || PROVIDERS[providerKey] || account.id,
                '',
                {defaultCollapsed: !isExpanded}
            );
            accSection.dataset.accountId = account.id;
            const accFields = accSection.querySelector<HTMLElement>('.cfg-fields');
            if (!accFields) return;

            const accTitle = accSection.querySelector('.cfg-section-title');
            const accSubtitle = accSection.querySelector('.cfg-section-subtitle');
            const iconDiv = accSection.querySelector<HTMLElement>('.cfg-section-icon');
            const chevron = accSection.querySelector('.cfg-section-chevron');

            let drawerToggle: (HTMLElement & { checked: boolean }) | null = null;
            let quickToggle: (HTMLElement & { checked: boolean }) | null = null;

            const updateHeader = () => {
                const currentProviderKey = account.provider || 'smtp';
                const providerName = PROVIDERS[currentProviderKey] || currentProviderKey.toUpperCase();
                const displayName = account.name || account.from || providerName;

                if (iconDiv) {
                    iconDiv.className = `cfg-section-icon is-${currentProviderKey}`;
                    iconDiv.replaceChildren(createIcon(MAIL_PROVIDER_ICONS[currentProviderKey] || 'send', {
                        width: 20,
                        height: 20
                    }));
                }

                if (accTitle) {
                    accTitle.replaceChildren(
                        el('div', {class: 'cfg-service-title-row'},
                            el('span', {class: 'cfg-service-title-text'}, displayName),
                            el('span', {class: 'cfg-service-pill'}, providerName),
                            el('span', {class: `cfg-service-status ${account.enabled ? 'is-active' : 'is-disabled'}`},
                                el('span', {class: 'cfg-service-status-dot'}),
                                account.enabled ? t('common.active') : t('common.inactive')
                            )
                        )
                    );
                }

                if (accSubtitle) {
                    const chips: Node[] = [];
                    if (account.from) {
                        chips.push(el('span', {class: 'cfg-service-chip'},
                            createIcon('send', {width: 12, height: 12}),
                            account.from
                        ));
                    }
                    if (currentProviderKey === 'smtp' && account.smtp_host) {
                        chips.push(el('span', {class: 'cfg-service-chip'},
                            createIcon('network', {width: 12, height: 12}),
                            account.smtp_host + (account.smtp_port ? `:${account.smtp_port}` : '')
                        ));
                    } else if (currentProviderKey !== 'smtp' && account.endpoint) {
                        chips.push(el('span', {class: 'cfg-service-chip'},
                            createIcon('network', {width: 12, height: 12}),
                            account.endpoint
                        ));
                    }
                    if (account.scenes && account.scenes.length > 0) {
                        const sceneText = account.scenes.includes('*')
                            ? t('mail.scene.all')
                            : `${account.scenes.length} ${t('mail.scenes') || 'scenes'}`;
                        chips.push(el('span', {class: 'cfg-service-chip is-accent'},
                            createIcon('compliance', {width: 12, height: 12}),
                            sceneText
                        ));
                    }
                    if (chips.length > 0) {
                        accSubtitle.replaceChildren(el('div', {class: 'cfg-service-meta-row'}, ...chips));
                    } else {
                        accSubtitle.textContent = '';
                    }
                }

                accSection.classList.toggle('cfg-service-card--active', Boolean(account.enabled));
                updateTestAccountOptions();
            };
            updateHeader();

            if (chevron) {
                quickToggle = createToggle(account.enabled === true, (checked: boolean) => {
                    account.enabled = checked;
                    if (drawerToggle) drawerToggle.checked = checked;
                    updateHeader();
                    changed();
                }) as HTMLElement & { checked: boolean };
                quickToggle.classList.add('cfg-service-quick-toggle');
                quickToggle.setAttribute('aria-label', t('mail.accountEnabled'));
                quickToggle.addEventListener('click', e => e.stopPropagation());
                chevron.before(quickToggle);
            }

            // Section 1: Basic & Provider Info
            accFields.appendChild(createSubHeader('user', t('mail.provider')));

            const nameInput = input(accFields, account, 'name');
            nameInput.addEventListener('input', updateHeader);

            const drawerToggleRow = createToggleRow(t('mail.accountEnabled'), '', account.enabled === true, (checked: boolean) => {
                account.enabled = checked;
                if (quickToggle) quickToggle.checked = checked;
                updateHeader();
                changed();
            });
            drawerToggle = drawerToggleRow.querySelector('renop-toggle') as (HTMLElement & { checked: boolean }) | null;
            accFields.appendChild(drawerToggleRow);

            const provider = makeCustomSelect(Object.entries(PROVIDERS).map(([value, label]) => ({
                value,
                label
            })), account.provider, (value: string) => {
                const preset = presets.find(item => item.account.provider === value);
                if (!preset) return;
                applyMailPreset(account, preset);
                if (data.clear_secrets) delete data.clear_secrets[account.id];
                if (data.secrets_configured) delete data.secrets_configured[account.id];
                changed();
                renderAccounts(account.id);
            });
            accFields.appendChild(createFieldRow(t('mail.provider'), '',
                el('div', {class: 'mail-inline'}, provider, createSettingsGuide(account.provider === 'smtp' ? 'mail' : 'mailPermissions'))));

            const choices = presets.filter(value => value.account.provider === account.provider);
            const picker = makeCustomSelect([{
                value: '',
                label: t('mail.custom')
            }, ...choices.map(value => ({value: value.id, label: value.name}))], account.preset || '', (id: string) => {
                const preset = choices.find(value => value.id === id);
                if (preset) {
                    const keepSecrets = account.provider !== 'smtp' || (account.smtp_host === preset.account.smtp_host && account.username === preset.account.username);
                    const secrets = keepSecrets ? Object.fromEntries(SECRET_KEYS.map(key => [key, account[key] || ''])) : {};
                    applyMailPreset(account, preset);
                    Object.assign(account, secrets);
                    if (!keepSecrets && data.secrets_configured) delete data.secrets_configured[account.id];
                } else account.preset = '';
                changed();
                renderAccounts(account.id);
            });
            accFields.appendChild(createFieldRow(t('mail.preset'), t('mail.presetHint'), picker));

            const preset = choices.find(value => value.id === account.preset);
            if (preset) {
                const capabilities = ['quota_api', 'balance_api', 'status_api', 'paid_overage'].map(key => t(`mail.${key}`) + ': ' + t(preset[key] ? 'common.yes' : 'common.no')).join(' · ');
                accFields.appendChild(el('p', {class: 'hint-text'}, capabilities));
                if (preset.price_source?.startsWith('https://')) accFields.appendChild(el('a', {
                    href: preset.price_source,
                    target: '_blank',
                    rel: 'noopener noreferrer'
                }, t('mail.priceSource') + ' · ' + preset.price_checked));
            }

            const fromInput = input(accFields, account, 'from', {type: 'email'});
            fromInput.addEventListener('input', updateHeader);
            input(accFields, account, 'from_name');

            // Section 2: Connection & Credentials
            accFields.appendChild(createSubHeader('ssl', t('mail.endpoint')));

            if (account.provider === 'smtp') {
                const hostInput = input(accFields, account, 'smtp_host');
                hostInput.addEventListener('input', updateHeader);
                const portInput = input(accFields, account, 'smtp_port', {type: 'number', min: 1, max: 65535});
                portInput.addEventListener('input', updateHeader);
                select(accFields, account, 'smtp_security', [{value: 'plain', label: 'SMTP'}, {
                    value: 'tls',
                    label: 'SMTP SSL/TLS'
                }, {value: 'starttls', label: 'STARTTLS'}]);
                input(accFields, account, 'username');
            } else {
                const endpointInput = input(accFields, account, 'endpoint');
                endpointInput.addEventListener('input', updateHeader);
            }

            if (['ses', 'aliyun', 'tencent'].includes(account.provider)) input(accFields, account, 'region');
            if (account.provider === 'tencent') input(accFields, account, 'tencent_template_id', {
                type: 'number',
                min: 0,
                max: Number.MAX_SAFE_INTEGER,
                hint: t('mail.tencentTemplateHint')
            });
            if (account.provider === 'cloudflare') input(accFields, account, 'account_id');
            if (['graph', 'feishu'].includes(account.provider)) input(accFields, account, 'mailbox', {hint: t('mail.mailboxHint')});
            if (['graph', 'smtp'].includes(account.provider)) input(accFields, account, 'tenant', {hint: t('mail.tenantHint')});
            if (['graph', 'gmail', 'feishu', 'smtp'].includes(account.provider)) input(accFields, account, 'client_id');

            const secrets = account.provider === 'smtp' ? ['password', 'client_secret', 'access_token', 'refresh_token']
                : ['graph', 'gmail', 'feishu'].includes(account.provider) ? ['client_secret', 'access_token', 'refresh_token']
                    : ['ses', 'aliyun', 'tencent'].includes(account.provider) ? ['api_key', 'api_secret', 'session_token'] : ['api_key'];

            for (const key of secrets) {
                const configured = data.secrets_configured?.[account.id]?.includes(key);
                input(accFields, account, key, {type: 'password', hint: configured ? t('mail.secretStored') : ''});
                if (configured) accFields.appendChild(createToggleRow(t('mail.clearSecret', {name: t(`mail.${key}`)}), '', data.clear_secrets?.[account.id]?.includes(key) || false, (checked: boolean) => {
                    data.clear_secrets ||= {};
                    const values = new Set(data.clear_secrets[account.id] || []);
                    if (checked) values.add(key); else values.delete(key);
                    data.clear_secrets[account.id] = [...values];
                    changed();
                }));
            }

            // Section 3: Delivery Scenes
            accFields.appendChild(createSubHeader('send', t('mail.scenes')));

            const scenesGrid = el('div', {class: 'mail-scenes-grid'});
            for (const scene of ['*', ...scenes]) {
                const isSelected = account.scenes?.includes(scene) || false;
                const checkbox = el('input', {type: 'checkbox', checked: isSelected}) as HTMLInputElement;
                const chip = el('label', {class: `mail-scene-chip ${isSelected ? 'is-selected' : ''}`},
                    checkbox,
                    el('span', {}, t(`mail.scene.${scene === '*' ? 'all' : scene}`))
                );
                checkbox.addEventListener('change', () => {
                    const values = new Set(account.scenes || []);
                    if (checkbox.checked) {
                        values.add(scene);
                        chip.classList.add('is-selected');
                    } else {
                        values.delete(scene);
                        chip.classList.remove('is-selected');
                    }
                    account.scenes = [...values];
                    updateHeader();
                    changed();
                });
                scenesGrid.appendChild(chip);
            }
            accFields.appendChild(createFieldRow(t('mail.scenes'), t('mail.routingHint'), scenesGrid));

            // Section 4: Quota & Pricing
            accFields.appendChild(createSubHeader('chartBar', t('mail.quota')));

            input(accFields, account.quota, 'limit', {
                type: 'number',
                max: 1000000000,
                label: 'quota',
                hint: t('mail.quotaHint')
            });
            select(accFields, account.quota, 'period', ['hour', 'day', 'week', 'month'], 'quotaPeriod');

            accFields.appendChild(createToggleRow(t('mail.force_send'), t('mail.forceHint'), account.force_send === true, (value: boolean) => {
                account.force_send = value;
                changed();
            }));

            input(accFields, account.overage, 'limit', {
                type: 'number',
                max: 1000000000,
                label: 'overage',
                hint: t('mail.overageHint')
            });
            select(accFields, account.overage, 'period', ['hour', 'day', 'week', 'month'], 'overagePeriod');

            input(accFields, account, 'balance_micros', {
                type: 'number',
                scale: 1000000,
                optional: true,
                min: -1e15,
                max: 1e15,
                hint: t('mail.balanceHint')
            });

            if (['aliyun', 'tencent'].includes(account.provider)) {
                accFields.appendChild(createToggleRow(t('mail.fetch_balance'), '', account.fetch_balance === true, (value: boolean) => {
                    account.fetch_balance = value;
                    changed();
                }));
                input(accFields, account, 'billing_endpoint');
            }

            input(accFields, account.pricing, 'currency');
            select(accFields, account.pricing, 'rounding', ['proportional', 'batch'], 'rounding', t('mail.pricingHint'));

            const tiers = el('div', {class: 'mail-tiers'});

            function renderTiers() {
                tiers.replaceChildren();
                account.pricing.tiers ||= [];
                account.pricing.tiers.forEach((tier: any, index: number) => {
                    const row = el('div', {class: 'mail-tier'});
                    input(row, tier, 'up_to', {type: 'number', min: 0, max: 1000000000, hint: t('mail.upToHint')});
                    input(row, tier, 'amount_micros', {type: 'number', min: 0, max: 1e12, scale: 1000000});
                    input(row, tier, 'batch_size', {type: 'number', min: 1, max: 1000000000});
                    row.appendChild(action(t('common.remove'), async () => {
                        account.pricing.tiers.splice(index, 1);
                        changed();
                        renderTiers();
                    }));
                    tiers.appendChild(row);
                });
                const addTier = action(t('mail.addTier'), async () => {
                    account.pricing.tiers.push({up_to: 0, amount_micros: 0, batch_size: 1});
                    changed();
                    renderTiers();
                });
                addTier.disabled = account.pricing.tiers.length >= 20;
                tiers.appendChild(addTier);
            }

            renderTiers();

            // Section 5: Operations & Status
            const accStatus = el('div', {class: 'mail-status', role: 'status'});
            let accStatusGen = 0;
            accFields.append(tiers, el('div', {
                class: 'mail-actions',
                style: {marginTop: '1.25rem', paddingTop: '1rem', borderTop: '1px solid var(--border-color)'}
            }, action(t('mail.refreshStatus'), async () => {
                const gen = ++accStatusGen;
                const value = await requestJSON('/accounts/' + encodeURIComponent(account.id));
                if (gen !== accStatusGen || !wrap.isConnected) return;
                accStatus.replaceChildren();
                for (const [key, amount] of [
                    ['attempts', value.attempts], ['charged', value.charged], ['remaining', value.remaining_quota], ['overage', value.remaining_overage],
                    ['balance_micros', value.balance_micros == null ? null : value.balance_micros / 1000000],
                    ['spent', (value.spent_micros || 0) / 1000000],
                    ['calibrationAt', formatTimestamp(value.calibration_at, {fallback: t('common.none')})],
                ]) accStatus.appendChild(el('p', {}, t(`mail.${key}`) + ': ' + (amount ?? t('common.unknown'))));
                if (value.calibration_error) accStatus.appendChild(el('p', {}, t('mail.calibrationFailed')));
            }), action(t('mail.removeAccount'), async () => {
                const showConfirm = (window as any).showConfirm;
                if (typeof showConfirm === 'function' && !(await showConfirm(t('common.delete') + ': ' + (account.name || account.from || account.id) + '?'))) return;
                await collapseElement(accSection, {duration: 240, marginTop: false});
                data.accounts.splice(data.accounts.indexOf(account), 1);
                if (data.clear_secrets) delete data.clear_secrets[account.id];
                changed();
                renderAccounts();
            })), accStatus);

            accountsList.appendChild(accSection);
        });
    }

    const operations = createSection(createIcon('send'), t('mail.delivery'), t('mail.savedOnly'), {defaultCollapsed: true});
    const operationFields = operations.querySelector<HTMLElement>('.cfg-fields');
    if (!operationFields) return;

    const testAccountRow = el('div', {class: 'mail-test-account'});

    function updateTestAccountOptions() {
        if (!data.accounts.length) {
            testAccountRow.replaceChildren(el('span', {class: 'hint-text'}, t('mail.noAccounts')));
            return;
        }
        if (!data.accounts.some((acc: any) => acc.id === testAccountID)) {
            testAccountID = data.accounts[0].id;
        }
        const picker = makeCustomSelect(data.accounts.map((acc: any) => ({
            value: acc.id,
            label: acc.name || acc.from || PROVIDERS[acc.provider] || acc.id
        })), testAccountID, (value: string) => {
            testAccountID = value;
        });
        testAccountRow.replaceChildren(picker);
    }

    operationFields.appendChild(createFieldRow(t('mail.accounts'), '', testAccountRow));

    const testTo = buildInput('email', '', 'name@example.com', () => {
    });
    testTo.required = true;
    testTo.dataset.mailTest = 'true';
    testTo.setAttribute('aria-label', t('mail.testTo'));
    operationFields.appendChild(createFieldRow(t('mail.testTo'), '', testTo));

    /** Refresh a test receipt by its private capability without exposing it in a URL. */
    async function updateTestStatus() {
        if (!testReceipt) return false;
        const receipt = testReceipt;
        const {
            response,
            data: job
        } = await fetchProto<MailReceiptData>('/api/auth/mail/' + encodeURIComponent(receipt.id), MailReceipt, {
            headers: {'X-Renop-Mail-Ticket': receipt.ticket},
            cache: 'no-store'
        });
        if (!response.ok || !job) throw new Error(t('mail.requestFailed'));
        if (testReceipt !== receipt || !wrap.isConnected) return false;
        testStatus.textContent = mailStatusLabel(job.status || '');
        return ['queued', 'sending', 'checking'].includes(job.status || '');
    }

    operationFields.append(el('div', {class: 'mail-actions'}, action(t('mail.sendTest'), async () => {
        if (!testTo.reportValidity()) return;
        if (!testAccountID) {
            showAlert(t('mail.noAccounts'), 'error');
            return;
        }
        const receipt = await requestJSON('/test', {
            method: 'POST',
            headers: {'Content-Type': 'application/json'},
            body: JSON.stringify({account_id: testAccountID, to: testTo.value.trim()})
        });
        testReceipt = receipt;
        testStatus.textContent = t('mail.status.queued');
        const until = Date.now() + 120000;
        while (Date.now() < until && wrap.isConnected && testReceipt === receipt) {
            await new Promise(resolve => setTimeout(resolve, 2500));
            if (!wrap.isConnected || testReceipt !== receipt) break;
            if (!await updateTestStatus()) break;
        }
    }), action(t('mail.refreshStatus'), updateTestStatus)), testStatus);
    const scenePicker = el('div', {class: 'mail-picker'});
    operationFields.append(createFieldRow(t('mail.scenes'), '', scenePicker), el('div', {class: 'mail-actions'}, action(t('mail.preview'), async () => {
        const value = await requestJSON('/templates/' + encodeURIComponent(previewScene) + '?style=' + encodeURIComponent(data.template_style));
        if (!wrap.isConnected) return;
        if (!previewIframe) {
            previewIframe = el('iframe', {
                class: 'mail-preview',
                title: t('mail.preview'),
                sandbox: 'allow-same-origin',
                referrerpolicy: 'no-referrer'
            }) as HTMLIFrameElement;
            previewContainer.replaceChildren(previewIframe);
        }
        previewIframe.srcdoc = value.html || '';
    })), previewContainer);
    const filter = makeCustomSelect([{value: '', label: t('mail.allStatuses')}, ...STATUSES.map(value => ({
        value,
        label: t(`mail.status.${value}`)
    }))], '', (value: string) => {
        historyStatus = value;
        historyPage = 0;
        void loadHistory();
    });
    const previous = action(t('common.prev'), async () => {
        historyPage--;
        await loadHistory();
    });
    const next = action(t('common.next'), async () => {
        historyPage++;
        await loadHistory();
    });
    previous.disabled = next.disabled = true;

    /** Load one bounded page; later filter requests supersede older responses. */
    async function loadHistory() {
        const generation = ++historyGeneration;
        historyBusy = true;
        previous.disabled = next.disabled = true;
        history.textContent = t('common.loading');
        try {
            const value = await requestJSON('/jobs?limit=20&offset=' + (historyPage * 20) + '&status=' + encodeURIComponent(historyStatus));
            if (generation !== historyGeneration || !wrap.isConnected) return;
            history.replaceChildren();
            if (!value.items.length) history.appendChild(el('p', {}, t('mail.noJobs')));
            for (const job of value.items) {
                history.appendChild(el('div', {class: 'mail-job'},
                    el('strong', {}, data.accounts.find((account: any) => account.id === job.account_id)?.name || job.account_id),
                    el('span', {}, t(`mail.scene.${job.scene}`)),
                    el('span', {}, mailStatusLabel(job.status)),
                    el('time', {}, formatTimestamp(job.created_at))));
            }
            history.appendChild(el('p', {}, t('common.pagination', {
                page: historyPage + 1,
                pages: Math.max(1, Math.ceil(value.total / 20)),
                total: value.total
            })));
            previous.disabled = historyPage === 0;
            next.disabled = (historyPage + 1) * 20 >= value.total || historyPage >= 500;
        } catch {
            if (generation === historyGeneration) history.textContent = t('mail.requestFailed');
        } finally {
            if (generation === historyGeneration) historyBusy = false;
        }
    }

    operationFields.append(createFieldRow(t('mail.allStatuses'), '', filter), el('div', {class: 'mail-actions'}, action(t('mail.refreshHistory'), async () => {
        if (!historyBusy) await loadHistory();
    })), history, el('div', {class: 'mail-actions'}, previous, next));
    wrap.addEventListener('mail-saved', () => {
        renderAccounts();
    });
    wrap.append(section, accountsSection, operations);
    container.appendChild(wrap);
    renderAccounts();
    void requestJSON('/presets').then((value: any) => {
        if (!wrap.isConnected) return;
        presets = value.presets || [];
        scenes = value.scenes || [];
        scenePicker.appendChild(makeCustomSelect(scenes.map(value => ({
            value,
            label: t(`mail.scene.${value}`)
        })), previewScene, (value: string) => {
            previewScene = value;
        }));
        renderAccounts();
    }).catch(() => {
        if (wrap.isConnected) loadError.textContent = t('mail.requestFailed');
    });
}
