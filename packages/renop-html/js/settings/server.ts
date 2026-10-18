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
import {morphElementHeight} from '@renop/ui/height-anim';
import {makeCustomSelect} from '@renop/ui/custom-select';
import {buildInput, createSection, makeTagListInput} from '../cfg-ui.js';
import {createCallout, createFieldRow, createIcon, createToggleRow} from '../components.js';
import {t} from '../i18n.js';
import {
    formatClickHouseDsn,
    formatMysqlDsn,
    formatPostgresDsn,
    parseClickHouseDsn,
    parseMysqlDsn,
    parsePostgresDsn
} from './database-dsn.js';

/**
 * Renders server runtime settings (ports, SSL/TLS, limits, logs, database).
 * @param container - Form container element.
 * @param data - ServerConfig fields.
 * @param changed - Callback to notify settings change.
 * @returns {void}
 */
export function renderServerSettings(container: HTMLElement, data: any, changed: () => void): void {
    const currentConfig = data;
    const wrap = el('div', {class: 'cfg-layout'});

    const sslSection = createSection(
        createIcon('ssl'),
        t('settings.tlsSsl'),
        t('settings.tlsSslDesc')
    );
    const sslFields = sslSection.querySelector('.cfg-fields') as HTMLElement;

    sslFields.appendChild(createToggleRow(
        t('settings.enableSsl'),
        t('settings.enableSslDesc'),
        data.ssl_enabled === true,
        checked => {
            currentConfig.ssl_enabled = checked;
            changed();
        }
    ));

    const certInput = buildInput('text', data.ssl_cert_path, '/path/to/cert.pem', e => {
        currentConfig.ssl_cert_path = e.target.value;
        changed();
    });
    sslFields.appendChild(createFieldRow(t('settings.certPath'), t('settings.certPathHint'), certInput));

    const keyInput = buildInput('text', data.ssl_key_path, '/path/to/key.pem', e => {
        currentConfig.ssl_key_path = e.target.value;
        changed();
    });
    sslFields.appendChild(createFieldRow(t('settings.keyPath'), t('settings.keyPathHint'), keyInput));

    const perfSection = createSection(
        createIcon('performance'),
        t('settings.performance'),
        t('settings.performanceDesc')
    );
    const perfFields = perfSection.querySelector('.cfg-fields') as HTMLElement;

    const cacheInput = buildInput('number', data.file_cache_size_mb, '128', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 0) return;
        currentConfig.file_cache_size_mb = Math.trunc(n);
        changed();
    });
    perfFields.appendChild(createFieldRow(t('settings.fileCacheSize'), t('settings.fileCacheSizeHint'), cacheInput));

    const maxReqInput = buildInput('number', data.max_active_requests, '100', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1) return;
        currentConfig.max_active_requests = Math.trunc(n);
        changed();
    });
    perfFields.appendChild(createFieldRow(t('settings.maxActiveReq'), t('settings.maxActiveReqHint'), maxReqInput));

    const rawAvatarLimit = Number(data.avatar_max_size_bytes);
    const avatarLimitBytes = rawAvatarLimit && rawAvatarLimit !== 1048576 ? rawAvatarLimit : 8388608;
    const avatarLimitMiB = Math.round(avatarLimitBytes / 65536) / 16;
    const avatarLimitInput = buildInput('number', avatarLimitMiB, '8', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 0.0625 || n > 16) return;
        currentConfig.avatar_max_size_bytes = Math.round(n * 1048576);
        changed();
    });
    avatarLimitInput.min = '0.0625';
    avatarLimitInput.max = '16';
    avatarLimitInput.step = '0.0625';
    perfFields.appendChild(createFieldRow(
        t('settings.avatarMaxSize'), t('settings.avatarMaxSizeHint'), avatarLimitInput
    ));

    const targetFormatOptions = [
        {value: 'webp', label: 'WebP (Default)'},
        {value: 'avif', label: 'AVIF'},
        {value: 'jxl', label: 'JPEG XL (JXL)'},
        {value: 'apng', label: 'Animated PNG (APNG)'},
    ];
    const targetFormatSelect = makeCustomSelect(targetFormatOptions, currentConfig.avatar_target_format || 'webp', val => {
        currentConfig.avatar_target_format = val;
        changed();
    });
    perfFields.appendChild(createFieldRow(
        t('settings.avatarTargetFormat') || 'Avatar Target Format',
        t('settings.avatarTargetFormatHint') || 'Target format for converted avatars (default WebP).',
        targetFormatSelect
    ));

    const tierAMiB = Math.round(((Number(data.avatar_compression_tier_a) || 2495610) / 1048576) * 100) / 100;
    const tierAInput = buildInput('number', tierAMiB, '2.38', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n <= 0) return;
        currentConfig.avatar_compression_tier_a = Math.round(n * 1048576);
        changed();
    });
    tierAInput.min = '0.1';
    tierAInput.step = '0.01';
    perfFields.appendChild(createFieldRow(
        t('settings.avatarTierA') || 'Avatar Compression Tier A (MiB)',
        t('settings.avatarTierAHint') || 'Avatars larger than Tier A are compressed into Tier A (< 2.38 MiB).',
        tierAInput
    ));

    const tierBMiB = Math.round(((Number(data.avatar_compression_tier_b) || 1247805) / 1048576) * 100) / 100;
    const tierBInput = buildInput('number', tierBMiB, '1.18', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n <= 0) return;
        currentConfig.avatar_compression_tier_b = Math.round(n * 1048576);
        changed();
    });
    tierBInput.min = '0.05';
    tierBInput.step = '0.01';
    perfFields.appendChild(createFieldRow(
        t('settings.avatarTierB') || 'Avatar Compression Tier B (MiB)',
        t('settings.avatarTierBHint') || 'Avatars smaller than Tier A are compressed into Tier B (half of Tier A).',
        tierBInput
    ));

    perfFields.appendChild(createToggleRow(
        t('settings.debugMode'),
        t('settings.debugModeDesc'),
        data.debug_mode === true,
        checked => {
            currentConfig.debug_mode = checked;
            changed();
        }
    ));

    const netSection = createSection(
        createIcon('network'),
        t('settings.network'),
        t('settings.networkDesc'),
        {defaultCollapsed: false}
    );
    const netFields = netSection.querySelector('.cfg-fields') as HTMLElement;

    const hostInput = buildInput('text', data.host || '0.0.0.0', '0.0.0.0', e => {
        currentConfig.host = e.target.value;
        changed();
    });
    hostInput.required = true;
    netFields.appendChild(createFieldRow(t('settings.serverHost'), t('settings.serverHostHint'), hostInput));

    const portInput = buildInput('number', data.port || 3000, '3000', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1 || n > 65535) return;
        currentConfig.port = Math.trunc(n);
        changed();
    });
    portInput.required = true;
    portInput.min = '1';
    portInput.max = '65535';
    portInput.step = '1';
    netFields.appendChild(createFieldRow(t('settings.serverPort'), t('settings.serverPortHint'), portInput));

    const domainsValue = Array.isArray(data.domains) ? data.domains.join(', ') : '';
    const domainsInput = buildInput('text', domainsValue, 'e.g. mvnc.pkg.one, repo.example.com', e => {
        const raw = e.target.value.trim();
        currentConfig.domains = raw
            ? raw.split(',').map(s => s.trim()).filter(Boolean)
            : [];
        changed();
    });
    netFields.appendChild(createFieldRow(t('settings.domains'), t('settings.domainsHint'), domainsInput));

    const corsValue = Array.isArray(data.cors_origins) ? data.cors_origins.join(', ') : '';
    const corsInput = buildInput('text', corsValue, 'e.g. *.pkg.one, https://app.example.com, *', e => {
        const raw = e.target.value.trim();
        currentConfig.cors_origins = raw
            ? raw.split(',').map(s => s.trim()).filter(Boolean)
            : [];
        changed();
    });
    netFields.appendChild(createFieldRow(t('settings.corsOrigins'), t('settings.corsOriginsHint'), corsInput));

    const cdnInput = buildInput('text', data.cdn_ip_header, 'e.g. CF-Connecting-IP', e => {
        currentConfig.cdn_ip_header = e.target.value;
        changed();
    });
    netFields.appendChild(createFieldRow(t('settings.cdnIpHeader'), t('settings.cdnIpHeaderHint'), cdnInput));

    const proxiesValue = Array.isArray(data.trusted_proxies) ? data.trusted_proxies.join(', ') : '';
    const proxiesInput = buildInput('text', proxiesValue, 'e.g. 10.0.0.0/8, 172.16.0.1', e => {
        const raw = e.target.value.trim();
        currentConfig.trusted_proxies = raw
            ? raw.split(',').map(s => s.trim()).filter(Boolean)
            : [];
        changed();
    });
    netFields.appendChild(createFieldRow(t('settings.trustedProxies'), t('settings.trustedProxiesHint'), proxiesInput));

    netSection.appendChild(createCallout('info', t('settings.listenerRestart'), 'info'));
    wrap.appendChild(netSection);
    wrap.appendChild(sslSection);
    perfSection.appendChild(createCallout('info', t('settings.debugModeRestart'), 'info'));
    wrap.appendChild(perfSection);

    const gpgConfig = data.gpg || currentConfig.gpg || {key_servers: []};
    currentConfig.gpg = gpgConfig;
    const gpgSection = createSection(
        createIcon('fileKey'),
        t('settings.gpgTitle'),
        t('settings.gpgSubtitle'),
        {defaultCollapsed: true}
    );
    const gpgFields = gpgSection.querySelector('.cfg-fields') as HTMLElement;
    const keyServers = makeTagListInput({
        items: Array.isArray(gpgConfig.key_servers) ? gpgConfig.key_servers : [],
        type: 'allow',
        placeholder: 'https://keyserver.example',
        emptyText: t('settings.gpgKeyServersEmpty'),
        onChange: items => {
            currentConfig.gpg.key_servers = [...items];
            changed();
        }
    });
    gpgFields.appendChild(createFieldRow(
        t('settings.gpgKeyServers'),
        t('settings.gpgKeyServersHint'),
        keyServers
    ));
    wrap.appendChild(gpgSection);

    if (!currentConfig.audit_log) {
        currentConfig.audit_log = data.audit_log || {
            retention_days: 14,
            max_rows: 10000,
        };
    }

    const auditSection = createSection(
        createIcon('fileText'),
        t('settings.auditLogTitle') || 'Activity Log Settings',
        t('settings.auditLogSubtitle') || 'Configure log retention duration and maximum row limits.'
    );
    const auditFields = auditSection.querySelector('.cfg-fields') as HTMLElement;

    const retentionInput = buildInput('number', currentConfig.audit_log.retention_days || 14, '14', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1) return;
        currentConfig.audit_log.retention_days = Math.trunc(n);
        changed();
    });
    auditFields.appendChild(createFieldRow(t('settings.retentionDays') || 'Retention Days', t('settings.retentionDaysHint') || 'Number of days to keep activity logs (default: 14)', retentionInput));

    const maxRowsInput = buildInput('number', currentConfig.audit_log.max_rows || 10000, '10000', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 100) return;
        currentConfig.audit_log.max_rows = Math.trunc(n);
        changed();
    });
    auditFields.appendChild(createFieldRow(t('settings.maxRows') || 'Max Log Entries', t('settings.maxRowsHint') || 'Maximum number of activity log records to retain (default: 10000)', maxRowsInput));

    wrap.appendChild(auditSection);

    if (!currentConfig.database) {
        currentConfig.database = data.database || {
            driver: 'sqlite3',
            dsn: 'renop.db',
            max_open_conns: 25,
            max_idle_conns: 25,
            conn_max_lifetime_sec: 300,
        };
    }

    const dbSection = createSection(
        createIcon('storage'),
        t('settings.databaseTitle'),
        t('settings.databaseSubtitle')
    );
    const dbFields = dbSection.querySelector('.cfg-fields') as HTMLElement;

    const driverOptions = [
        {value: 'sqlite3', label: 'SQLite (sqlite3)'},
        {value: 'mysql', label: 'MySQL'},
        {value: 'postgres', label: 'PostgreSQL'},
        {value: 'clickhouse', label: 'ClickHouse'}
    ];

    const dsnContainer = el('div', {class: 'cfg-dsn-container'});

    function buildDsnFields(driver: string) {
        const fragment = document.createDocumentFragment();
        if (driver === 'clickhouse' || driver === 'ch') {
            const clickHouseParts = parseClickHouseDsn(currentConfig.database.dsn);
            const updateClickHouse = () => {
                currentConfig.database.dsn = formatClickHouseDsn(clickHouseParts);
                changed();
            };
            const hostInput = buildInput('text', clickHouseParts.host, '127.0.0.1', event => {
                clickHouseParts.host = event.target.value;
                updateClickHouse();
            });
            fragment.appendChild(createFieldRow(t('settings.dbHost'), t('settings.dbHostHint'), hostInput));
            const portInput = buildInput('number', clickHouseParts.port, '9000', event => {
                clickHouseParts.port = event.target.value;
                updateClickHouse();
            });
            fragment.appendChild(createFieldRow(t('settings.dbPort'), t('settings.dbPortHint'), portInput));
            const userInput = buildInput('text', clickHouseParts.user, 'default', event => {
                clickHouseParts.user = event.target.value;
                updateClickHouse();
            });
            fragment.appendChild(createFieldRow(t('settings.dbUser'), t('settings.dbUserHint'), userInput));
            const passInput = buildInput('password', clickHouseParts.password, '••••••••', event => {
                clickHouseParts.password = event.target.value;
                updateClickHouse();
            });
            fragment.appendChild(createFieldRow(t('settings.dbPassword'), t('settings.dbPasswordHint'), passInput));
            const dbNameInput = buildInput('text', clickHouseParts.database, 'default', event => {
                clickHouseParts.database = event.target.value;
                updateClickHouse();
            });
            fragment.appendChild(createFieldRow(t('settings.dbName'), t('settings.dbNameHint'), dbNameInput));
            const paramsInput = buildInput('text', clickHouseParts.params, 'secure=false&compress=lz4', event => {
                clickHouseParts.params = event.target.value;
                updateClickHouse();
            });
            fragment.appendChild(createFieldRow(t('settings.dbParams'), t('settings.dbParamsHint'), paramsInput));
        } else if (driver === 'postgres' || driver === 'postgresql' || driver === 'pgx' || driver === 'pg') {
            const pgParts = parsePostgresDsn(currentConfig.database.dsn);

            const updatePostgres = () => {
                currentConfig.database.dsn = formatPostgresDsn(pgParts);
                changed();
            };

            const hostInput = buildInput('text', pgParts.host, '127.0.0.1', e => {
                pgParts.host = e.target.value;
                updatePostgres();
            });
            fragment.appendChild(createFieldRow(t('settings.dbHost'), t('settings.dbHostHint'), hostInput));

            const portInput = buildInput('number', pgParts.port, '5432', e => {
                pgParts.port = e.target.value;
                updatePostgres();
            });
            fragment.appendChild(createFieldRow(t('settings.dbPort'), t('settings.dbPortHint'), portInput));

            const userInput = buildInput('text', pgParts.user, 'postgres', e => {
                pgParts.user = e.target.value;
                updatePostgres();
            });
            fragment.appendChild(createFieldRow(t('settings.dbUser'), t('settings.dbUserHint'), userInput));

            const passInput = buildInput('password', pgParts.password, '••••••••', e => {
                pgParts.password = e.target.value;
                updatePostgres();
            });
            fragment.appendChild(createFieldRow(t('settings.dbPassword'), t('settings.dbPasswordHint'), passInput));

            const dbNameInput = buildInput('text', pgParts.database, 'renop', e => {
                pgParts.database = e.target.value;
                updatePostgres();
            });
            fragment.appendChild(createFieldRow(t('settings.dbName'), t('settings.dbNameHint'), dbNameInput));

            const paramsInput = buildInput('text', pgParts.params, 'sslmode=disable', e => {
                pgParts.params = e.target.value;
                updatePostgres();
            });
            fragment.appendChild(createFieldRow(t('settings.dbParams'), t('settings.dbParamsHint'), paramsInput));
        } else if (driver === 'mysql') {
            const mysqlParts = parseMysqlDsn(currentConfig.database.dsn);

            const updateMysql = () => {
                currentConfig.database.dsn = formatMysqlDsn(mysqlParts);
                changed();
            };

            const hostInput = buildInput('text', mysqlParts.host, '127.0.0.1', e => {
                mysqlParts.host = e.target.value;
                updateMysql();
            });
            fragment.appendChild(createFieldRow(t('settings.dbHost'), t('settings.dbHostHint'), hostInput));

            const portInput = buildInput('number', mysqlParts.port, '3306', e => {
                mysqlParts.port = e.target.value;
                updateMysql();
            });
            fragment.appendChild(createFieldRow(t('settings.dbPort'), t('settings.dbPortHint'), portInput));

            const userInput = buildInput('text', mysqlParts.user, 'root', e => {
                mysqlParts.user = e.target.value;
                updateMysql();
            });
            fragment.appendChild(createFieldRow(t('settings.dbUser'), t('settings.dbUserHint'), userInput));

            const passInput = buildInput('password', mysqlParts.password, '••••••••', e => {
                mysqlParts.password = e.target.value;
                updateMysql();
            });
            fragment.appendChild(createFieldRow(t('settings.dbPassword'), t('settings.dbPasswordHint'), passInput));

            const dbNameInput = buildInput('text', mysqlParts.database, 'renop', e => {
                mysqlParts.database = e.target.value;
                updateMysql();
            });
            fragment.appendChild(createFieldRow(t('settings.dbName'), t('settings.dbNameHint'), dbNameInput));

            const paramsInput = buildInput('text', mysqlParts.params, 'charset=utf8mb4&parseTime=True&loc=Local', e => {
                mysqlParts.params = e.target.value;
                updateMysql();
            });
            fragment.appendChild(createFieldRow(t('settings.dbParams'), t('settings.dbParamsHint'), paramsInput));
        } else {
            const dsnInput = buildInput('text', currentConfig.database.dsn || 'renop.db', 'renop.db', e => {
                currentConfig.database.dsn = e.target.value;
                changed();
            });
            fragment.appendChild(createFieldRow(t('settings.dbDsn'), t('settings.dbDsnHint'), dsnInput));
        }
        return fragment;
    }

    function updateDsnUI(driver: string, animate = false) {
        const replace = () => dsnContainer.replaceChildren(buildDsnFields(driver));
        if (animate) void morphElementHeight(dsnContainer, replace, {duration: 280});
        else replace();
    }

    const driverSelect = makeCustomSelect(driverOptions, currentConfig.database.driver || 'sqlite3', val => {
        currentConfig.database.driver = val;
        if (val === 'mysql' && (!currentConfig.database.dsn || !currentConfig.database.dsn.includes('tcp('))) {
            currentConfig.database.dsn = formatMysqlDsn(parseMysqlDsn(''));
        } else if (val === 'postgres' && (!currentConfig.database.dsn || (!currentConfig.database.dsn.startsWith('postgres://') && !currentConfig.database.dsn.startsWith('postgresql://')))) {
            currentConfig.database.dsn = formatPostgresDsn(parsePostgresDsn(''));
        } else if (val === 'clickhouse' && (!currentConfig.database.dsn || !currentConfig.database.dsn.startsWith('clickhouse://'))) {
            currentConfig.database.dsn = formatClickHouseDsn(parseClickHouseDsn(''));
        } else if (val === 'sqlite3' && (!currentConfig.database.dsn || currentConfig.database.dsn.includes('tcp(') || currentConfig.database.dsn.startsWith('postgres://') || currentConfig.database.dsn.startsWith('postgresql://') || currentConfig.database.dsn.startsWith('clickhouse://'))) {
            currentConfig.database.dsn = 'renop.db';
        }
        updateDsnUI(val, true);
        changed();
    });
    dbFields.appendChild(createFieldRow(t('settings.dbDriver'), t('settings.dbDriverHint'), driverSelect));
    dbFields.appendChild(dsnContainer);

    updateDsnUI(currentConfig.database.driver || 'sqlite3');

    const maxOpenInput = buildInput('number', currentConfig.database.max_open_conns || 25, '25', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1) return;
        currentConfig.database.max_open_conns = Math.trunc(n);
        changed();
    });
    dbFields.appendChild(createFieldRow(t('settings.dbMaxOpenConns'), t('settings.dbMaxOpenConnsHint'), maxOpenInput));

    const maxIdleInput = buildInput('number', currentConfig.database.max_idle_conns || 25, '25', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1) return;
        currentConfig.database.max_idle_conns = Math.trunc(n);
        changed();
    });
    dbFields.appendChild(createFieldRow(t('settings.dbMaxIdleConns'), t('settings.dbMaxIdleConnsHint'), maxIdleInput));

    const lifetimeInput = buildInput('number', currentConfig.database.conn_max_lifetime_sec || 300, '300', e => {
        const n = Number(e.target.value);
        if (!Number.isFinite(n) || n < 1) return;
        currentConfig.database.conn_max_lifetime_sec = Math.trunc(n);
        changed();
    });
    dbFields.appendChild(createFieldRow(t('settings.dbConnMaxLifetime'), t('settings.dbConnMaxLifetimeHint'), lifetimeInput));

    wrap.appendChild(dbSection);
    container.appendChild(wrap);
}
