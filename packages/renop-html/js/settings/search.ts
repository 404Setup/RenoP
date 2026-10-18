/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {t} from 'renop-i18n';
import {retriggerClass} from '@renop/ui/dom';

function makeEl(tag: string, attrs: Record<string, any> = {}, ...children: any[]): HTMLElement {
    const node = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs)) {
        if (k === 'class') node.className = v;
        else if (k.startsWith('on') && typeof v === 'function') (node as any)[k] = v;
        else if (v != null) node.setAttribute(k, v);
    }
    for (const c of children) {
        if (c == null) continue;
        if (typeof c === 'string') node.appendChild(document.createTextNode(c));
        else node.appendChild(c);
    }
    return node;
}

export const SETTINGS_SEARCH_ENTRIES = Object.freeze([
    {
        group: 'service',
        groupLabel: 'settings.groupService',
        domain: 'ip_database',
        domainLabel: 'ipDatabase.title',
        section: 'ipDatabase.title',
        title: 'ipDatabase.mode',
        desc: 'ipDatabase.description',
        keywords: ['ip', 'mmdb', 'network', 'geo', 'proxy']
    },
    {
        group: 'service',
        groupLabel: 'settings.groupService',
        domain: 'traffic_limit',
        domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficLimit.enhancedTitle',
        title: 'trafficLimit.enhancedEnabled',
        desc: 'trafficLimit.enhancedDesc',
        keywords: ['traffic', 'risk', 'quota', 'penalty']
    },
    {
        group: 'service',
        groupLabel: 'settings.groupService',
        domain: 'traffic_limit',
        domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficCards.adminTitle',
        title: 'trafficCards.create',
        desc: 'trafficLogs.retention',
        keywords: ['card', 'reset', 'cdkey', 'log']
    },
    // Category: Service and network -> Server
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.domainServer', sectionDesc: 'settings.listenerRestart',
        title: 'settings.serverHost', desc: 'settings.serverHostHint',
        keywords: ['host', 'ip', 'bind', 'address']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.domainServer', sectionDesc: 'settings.listenerRestart',
        title: 'settings.serverPort', desc: 'settings.serverPortHint',
        keywords: ['port', 'http', 'listen']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.databaseTitle', sectionDesc: 'settings.databaseSubtitle',
        title: 'settings.dbDriver', desc: 'settings.dbDriverHint',
        keywords: ['database', 'sqlite', 'mysql', 'postgres', 'clickhouse']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.databaseTitle', sectionDesc: 'settings.databaseSubtitle',
        title: 'settings.dbHost', desc: 'settings.dbHostHint',
        keywords: ['database', 'host', 'address']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.databaseTitle', sectionDesc: 'settings.databaseSubtitle',
        title: 'settings.dbPort', desc: 'settings.dbPortHint',
        keywords: ['database', 'port']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.databaseTitle', sectionDesc: 'settings.databaseSubtitle',
        title: 'settings.dbUser', desc: 'settings.dbUserHint',
        keywords: ['database', 'user', 'username']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.databaseTitle', sectionDesc: 'settings.databaseSubtitle',
        title: 'settings.dbPassword', desc: 'settings.dbPasswordHint',
        keywords: ['database', 'password']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.databaseTitle', sectionDesc: 'settings.databaseSubtitle',
        title: 'settings.dbName', desc: 'settings.dbNameHint',
        keywords: ['database', 'name', 'schema']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.databaseTitle', sectionDesc: 'settings.databaseSubtitle',
        title: 'settings.dbDsn', desc: 'settings.dbDsnHint',
        keywords: ['sqlite', 'dsn', 'file']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.auditLogTitle', sectionDesc: 'settings.auditLogSubtitle',
        title: 'settings.retentionDays', desc: 'settings.retentionDaysHint',
        keywords: ['audit', 'log', 'retention', 'purge']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.auditLogTitle', sectionDesc: 'settings.auditLogSubtitle',
        title: 'settings.maxRows', desc: 'settings.maxRowsHint',
        keywords: ['audit', 'log', 'max', 'rows', 'limit']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.tlsSsl', sectionDesc: 'settings.tlsSslDesc',
        title: 'settings.enableSsl', desc: 'settings.enableSslDesc',
        keywords: ['ssl', 'tls', 'https', 'certificate', '证书', '加密']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.tlsSsl', sectionDesc: 'settings.tlsSslDesc',
        title: 'settings.certPath', desc: 'settings.certPathHint',
        keywords: ['ssl', 'cert', 'certificate', 'crt', 'pem', '证书路径']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.tlsSsl', sectionDesc: 'settings.tlsSslDesc',
        title: 'settings.keyPath', desc: 'settings.keyPathHint',
        keywords: ['ssl', 'key', 'private', 'pem', '私钥路径']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.performance', sectionDesc: 'settings.performanceDesc',
        title: 'settings.fileCacheSize', desc: 'settings.fileCacheSizeHint',
        keywords: ['cache', 'memory', 'performance', '缓存', '内存']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.performance', sectionDesc: 'settings.performanceDesc',
        title: 'settings.maxActiveReq', desc: 'settings.maxActiveReqHint',
        keywords: ['requests', 'concurrency', 'limits', '并发', '请求上限']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.performance', sectionDesc: 'settings.performanceDesc',
        title: 'settings.avatarMaxSize', desc: 'settings.avatarMaxSizeHint',
        keywords: ['avatar', 'photo', 'upload', 'size', '头像', '图片大小']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'server', domainLabel: 'settings.domainServer',
        section: 'settings.performance', sectionDesc: 'settings.performanceDesc',
        title: 'settings.debugMode', desc: 'settings.debugModeDesc',
        keywords: ['debug', 'pprof', 'dump', 'profile', '调试', '性能分析']
    },

    // Category: Service and network -> Proxy
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'proxy', domainLabel: 'settings.domainProxy',
        section: 'settings.proxyRoutingTitle', sectionDesc: 'settings.proxyRoutingSubtitle',
        title: 'settings.proxyActive', desc: 'settings.proxyActiveHint',
        keywords: ['proxy', 'outbound', 'http', 'https', 'socks5', '代理']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'proxy', domainLabel: 'settings.domainProxy',
        section: 'settings.proxyListTitle', sectionDesc: 'settings.proxyListSubtitle',
        title: 'settings.proxyAdd', desc: 'settings.proxyListSubtitle',
        keywords: ['proxy', 'outbound', 'node', 'server', '代理节点']
    },

    // Category: Service and network -> Traffic Limits
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'traffic_limit', domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficLimit.authenticatedTitle', sectionDesc: 'trafficLimit.authenticatedDesc',
        title: 'trafficLimit.hourlyLimit', desc: 'trafficLimit.hourlyEnabled',
        keywords: ['traffic', 'download', 'quota', 'hourly', 'bandwidth', 'limit', '流量', '下载配额']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'traffic_limit', domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficLimit.authenticatedTitle', sectionDesc: 'trafficLimit.authenticatedDesc',
        title: 'trafficLimit.dailyLimit', desc: 'trafficLimit.dailyEnabled',
        keywords: ['traffic', 'download', 'quota', 'daily', 'limit', '日流量']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'traffic_limit', domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficLimit.authenticatedTitle', sectionDesc: 'trafficLimit.authenticatedDesc',
        title: 'trafficLimit.monthlyLimit', desc: 'trafficLimit.monthlyEnabled',
        keywords: ['traffic', 'download', 'quota', 'monthly', 'limit', '月流量']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'traffic_limit', domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficLimit.authenticatedTitle', sectionDesc: 'trafficLimit.authenticatedDesc',
        title: 'trafficLimit.recoveryAmount', desc: 'trafficLimit.recoveryAmountDesc',
        keywords: ['traffic', 'recovery', 'rolling', 'increment', '恢复']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'traffic_limit', domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficLimit.unauthenticatedTitle', sectionDesc: 'trafficLimit.unauthenticatedDesc',
        title: 'trafficLimit.unauthenticatedTitle', desc: 'trafficLimit.unauthenticatedDesc',
        keywords: ['traffic', 'anonymous', 'ip', 'quota', '匿名', '未登录']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'traffic_limit', domainLabel: 'trafficLimit.settingsTitle',
        section: 'trafficLimit.multiThreadTitle', sectionDesc: 'trafficLimit.multiThreadDesc',
        title: 'trafficLimit.multiThreadMultiplier', desc: 'trafficLimit.multiThreadDesc',
        keywords: ['multi-thread', 'threads', 'multiplier', 'concurrency', '多线程']
    },

    // Category: Service and network -> Updates
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'updater', domainLabel: 'settings.domainUpdater',
        section: 'settings.updaterTitle', sectionDesc: 'settings.updaterSubtitle',
        title: 'settings.updateChannel', desc: 'settings.updateChannelHint',
        keywords: ['update', 'updater', 'channel', 'nightly', 'release', 'version', '升级', '更新', '通道']
    },
    {
        group: 'service', groupLabel: 'settings.groupService',
        domain: 'updater', domainLabel: 'settings.domainUpdater',
        section: 'settings.updaterTitle', sectionDesc: 'settings.updaterSubtitle',
        title: 'settings.updateMode', desc: 'settings.updateModeHint',
        keywords: ['update', 'updater', 'mode', 'manual', 'automatic', '模式']
    },

    // Category: Appearance and policies -> Frontend
    {
        group: 'frontend', groupLabel: 'settings.groupAppearance',
        domain: 'frontend', domainLabel: 'settings.domainFrontend',
        section: 'settings.identity', sectionDesc: 'settings.identityDesc',
        title: 'settings.titleLabel', desc: 'settings.titleHint',
        keywords: ['title', 'brand', 'name', '标题', '外观', '名称']
    },
    {
        group: 'frontend', groupLabel: 'settings.groupAppearance',
        domain: 'frontend', domainLabel: 'settings.domainFrontend',
        section: 'settings.identity', sectionDesc: 'settings.identityDesc',
        title: 'settings.descLabel', desc: 'settings.descHint',
        keywords: ['subtitle', 'description', '副标题', '描述']
    },
    {
        group: 'frontend', groupLabel: 'settings.groupAppearance',
        domain: 'frontend', domainLabel: 'settings.domainFrontend',
        section: 'settings.branding', sectionDesc: 'settings.brandingDesc',
        title: 'settings.orgLogo', desc: 'settings.orgLogoHint',
        keywords: ['logo', 'icon', 'image', '图标', '标志']
    },
    {
        group: 'frontend', groupLabel: 'settings.groupAppearance',
        domain: 'frontend', domainLabel: 'settings.domainFrontend',
        section: 'settings.typography', sectionDesc: 'settings.typographyDesc',
        title: 'settings.fontPreset', desc: 'settings.fontPresetHint',
        keywords: ['font', 'typography', '字体', '排版']
    },

    // Category: Appearance and policies -> Legal
    {
        group: 'frontend', groupLabel: 'settings.groupAppearance',
        domain: 'legal', domainLabel: 'legal.title',
        section: 'legal.title', sectionDesc: 'legal.settingsHint',
        title: 'legal.termsTitle', desc: 'legal.documentHint',
        keywords: ['legal', 'terms', 'service', 'privacy', '条款', '服务条款', '隐私']
    },
    {
        group: 'frontend', groupLabel: 'settings.groupAppearance',
        domain: 'legal', domainLabel: 'legal.title',
        section: 'legal.title', sectionDesc: 'legal.settingsHint',
        title: 'legal.cookieBanner', desc: 'legal.cookieBannerHint',
        keywords: ['legal', 'cookie', 'consent', 'banner', '提示', '隐私']
    },

    // Category: Accounts and sign-in -> Registration
    {
        group: 'identity', groupLabel: 'settings.groupIdentity',
        domain: 'registration', domainLabel: 'registration.settingsTitle',
        section: 'registration.settingsTitle', sectionDesc: 'registration.settingsHint',
        title: 'registration.enabled', desc: 'registration.settingsHint',
        keywords: ['registration', 'signup', 'register', 'account', '注册', '允许注册']
    },
    {
        group: 'identity', groupLabel: 'settings.groupIdentity',
        domain: 'registration', domainLabel: 'registration.settingsTitle',
        section: 'registration.settingsTitle', sectionDesc: 'registration.settingsHint',
        title: 'registration.defaultPermissions', desc: 'registration.defaultPermissionsHint',
        keywords: ['registration', 'permission', 'role', 'default', '权限', '默认权限']
    },

    // Category: Accounts and sign-in -> OAuth
    {
        group: 'identity', groupLabel: 'settings.groupIdentity',
        domain: 'oauth_providers', domainLabel: 'oauth.settingsTitle',
        section: 'oauth.settingsTitle', sectionDesc: 'oauth.settingsHint',
        title: 'oauth.provider', desc: 'oauth.providerHint',
        keywords: ['oauth', 'github', 'google', 'oidc', 'sso', 'login', '第三方登录', '身份验证']
    },
    {
        group: 'identity', groupLabel: 'settings.groupIdentity',
        domain: 'oauth_providers', domainLabel: 'oauth.settingsTitle',
        section: 'oauthServer.settings', sectionDesc: 'oauthServer.settingsHint',
        title: 'oauthServer.enable', desc: 'oauthServer.settingsHint',
        keywords: ['oauth', 'server', 'authorization', 'authorize', 'token', '授权服务器', '开放平台', '第三方接入']
    },
    {
        group: 'identity', groupLabel: 'settings.groupIdentity',
        domain: 'oauth_providers', domainLabel: 'oauth.settingsTitle',
        section: 'oauthServer.settings', sectionDesc: 'oauthServer.settingsHint',
        title: 'oauthServer.issuer', desc: 'oauthServer.issuerHint',
        keywords: ['issuer', 'url', 'origin', 'base', '签发方', '颁发者', '基础地址', '根地址', '公开地址', '域名']
    },

    // Category: Accounts and sign-in -> CAPTCHA
    {
        group: 'identity', groupLabel: 'settings.groupIdentity',
        domain: 'captcha', domainLabel: 'captcha.title',
        section: 'captcha.title', sectionDesc: 'captcha.settingsHint',
        title: 'captcha.provider', desc: 'captcha.settingsHint',
        keywords: ['captcha', 'turnstile', 'cloudflare', 'hcaptcha', 'recaptcha', '人机验证', '验证码']
    },
    {
        group: 'identity', groupLabel: 'settings.groupIdentity',
        domain: 'captcha', domainLabel: 'captcha.title',
        section: 'captcha.title', sectionDesc: 'captcha.settingsHint',
        title: 'captcha.scopes', desc: 'captcha.automationHint',
        keywords: ['captcha', 'scopes', 'security', 'protection', '验证范围']
    },

    // Category: Publishing -> Super Teams
    {
        group: 'publication', groupLabel: 'settings.groupPublication',
        domain: 'super_teams', domainLabel: 'superTeam.settingsTitle',
        section: 'superTeam.settingsTitle', sectionDesc: 'superTeam.subtitle',
        title: 'superTeam.createLimit', desc: 'superTeam.createLimitHint',
        keywords: ['team', 'superteam', 'organization', '团队']
    },

    // Category: Publishing -> Publication Quota
    {
        group: 'publication', groupLabel: 'settings.groupPublication',
        domain: 'publication_quota', domainLabel: 'publicationQuota.settingsTitle',
        section: 'publicationQuota.settingsTitle', sectionDesc: 'publicationQuota.settingsSubtitle',
        title: 'publicationQuota.publicationLimit', desc: 'publicationQuota.publicationLimitHint',
        keywords: ['quota', 'package', 'publish', 'upload', 'size', 'limit', '发布配额', '配额']
    },

    // Category: Publishing -> Maven Domains
    {
        group: 'publication', groupLabel: 'settings.groupPublication',
        domain: 'maven_domains', domainLabel: 'maven.healthSettings',
        section: 'maven.healthSettings', sectionDesc: 'maven.healthSettingsHint',
        title: 'maven.releasePeriod', desc: 'maven.healthSettingsHint',
        keywords: ['maven', 'java', 'domain', 'artifact', 'groupId', '发布领域', '健康状态']
    },

    // Category: Storage and cache -> Storage
    {
        group: 'storage', groupLabel: 'settings.groupStorage',
        domain: 'storage', domainLabel: 'settings.domainStorage',
        section: 'settings.fileStorage', sectionDesc: 'settings.fileStorageDesc',
        title: 'settings.storagePath', desc: 'settings.storagePathHint',
        keywords: ['storage', 'disk', 's3', 'path', 'directory', 'bucket', '存储', '存储路径']
    },
    {
        group: 'storage', groupLabel: 'settings.groupStorage',
        domain: 'storage', domainLabel: 'settings.domainStorage',
        section: 'settings.fileStorage', sectionDesc: 'settings.fileStorageDesc',
        title: 'settings.maxJavadocSize', desc: 'settings.maxJavadocSizeHint',
        keywords: ['storage', 'javadoc', 'size', 'limit', '文档大小']
    },

    // Category: Storage and cache -> Index
    {
        group: 'storage', groupLabel: 'settings.groupStorage',
        domain: 'index', domainLabel: 'settings.domainIndex',
        section: 'settings.domainIndex', sectionDesc: 'settings.indexCallout',
        title: 'settings.incrScan', desc: 'settings.incrScanDesc',
        keywords: ['index', 'rebuild', 'scan', 'optimize', 'diff', '增量扫描', '索引']
    },
    {
        group: 'storage', groupLabel: 'settings.groupStorage',
        domain: 'index', domainLabel: 'settings.domainIndex',
        section: 'settings.domainIndex', sectionDesc: 'settings.indexCallout',
        title: 'settings.fullRebuild', desc: 'settings.fullRebuildDesc',
        keywords: ['index', 'rebuild', 'scan', 'full', '全量重建', '索引']
    },

    // Category: Storage and cache -> Cache
    {
        group: 'storage', groupLabel: 'settings.groupStorage',
        domain: 'cache', domainLabel: 'cache.title',
        section: 'cache.title', sectionDesc: 'cache.restart',
        title: 'cache.mode', desc: 'cache.scope',
        keywords: ['cache', 'redis', 'valkey', 'memory', '缓存', '内存']
    },
    {
        group: 'storage', groupLabel: 'settings.groupStorage',
        domain: 'cache', domainLabel: 'cache.title',
        section: 'cache.title', sectionDesc: 'cache.restart',
        title: 'cache.address', desc: 'cache.restart',
        keywords: ['cache', 'redis', 'valkey', 'host', 'port', 'address', '地址']
    },

    // Category: Mail
    {
        group: 'mail', groupLabel: 'mail.title',
        domain: 'mail', domainLabel: 'mail.title',
        section: 'mail.title', sectionDesc: 'mail.description',
        title: 'mail.smtp_host', desc: 'mail.description',
        keywords: ['mail', 'smtp', 'email', 'sender', 'host', '邮件', '发信']
    },
    {
        group: 'mail', groupLabel: 'mail.title',
        domain: 'mail', domainLabel: 'mail.title',
        section: 'mail.title', sectionDesc: 'mail.description',
        title: 'mail.enabled', desc: 'mail.description',
        keywords: ['mail', 'email', 'service', 'enable', '邮件服务']
    },

    // Category: About
    {
        group: 'about', groupLabel: 'settings.groupAbout',
        domain: 'about', domainLabel: 'settings.groupAbout',
        section: 'settings.aboutTitle', sectionDesc: 'settings.aboutDesc',
        title: 'settings.releaseVersion', desc: 'settings.releaseVersionDesc',
        keywords: ['about', 'version', 'release', 'build', 'commit', '关于', '版本']
    },
    {
        group: 'about', groupLabel: 'settings.groupAbout',
        domain: 'about', domainLabel: 'settings.groupAbout',
        section: 'settings.aboutTitle', sectionDesc: 'settings.aboutDesc',
        title: 'settings.buildVersion', desc: 'settings.buildVersionDesc',
        keywords: ['build', 'annual', 'commit', '构建版本']
    },
    {
        group: 'about', groupLabel: 'settings.groupAbout',
        domain: 'about', domainLabel: 'settings.groupAbout',
        section: 'settings.aboutTitle', sectionDesc: 'settings.aboutDesc',
        title: 'settings.softwareVersion', desc: 'settings.softwareVersionDesc',
        keywords: ['software', 'commit', 'hash', '软件版本']
    },
    {
        group: 'about', groupLabel: 'settings.groupAbout',
        domain: 'about', domainLabel: 'settings.groupAbout',
        section: 'settings.aboutTitle', sectionDesc: 'settings.aboutDesc',
        title: 'settings.updateCheck', desc: 'dashboard.checkUpdate',
        keywords: ['update', 'check', 'upgrade', '检查更新']
    }
]);

/** Resolve localized text with raw key fallback. */
function resolveText(key?: string): string {
    if (!key) return '';
    const localized = t(key);
    return (localized && localized !== key) ? localized : key;
}

/**
 * Filter settings entries matching a search query.
 * @param {string} rawQuery - Search term.
 * @param {Array<string>} allowedDomains - Domains currently accessible by user.
 * @returns {Array<object>} Matching search results.
 */
export function searchSettings(rawQuery: string, allowedDomains?: readonly string[]): any[] {
    const query = String(rawQuery || '').trim().toLowerCase();
    if (!query) return [];

    const allowed = new Set(allowedDomains);
    allowed.add('about');

    const results = [];
    const seen = new Set();

    for (const entry of SETTINGS_SEARCH_ENTRIES) {
        if (!allowed.has(entry.domain)) continue;

        const groupText = resolveText(entry.groupLabel).toLowerCase();
        const domainText = resolveText(entry.domainLabel).toLowerCase();
        const sectionText = resolveText(entry.section).toLowerCase();
        const sectionDescText = resolveText(entry.sectionDesc).toLowerCase();
        const titleText = resolveText(entry.title).toLowerCase();
        const descText = resolveText(entry.desc).toLowerCase();
        const keywords = (entry.keywords || []).map(k => k.toLowerCase());

        let matched = false;
        let score = 0;

        if (titleText.includes(query) || (entry.title && entry.title.toLowerCase().includes(query))) {
            matched = true;
            score += 10;
        }
        if (sectionText.includes(query) || (entry.section && entry.section.toLowerCase().includes(query))) {
            matched = true;
            score += 8;
        }
        if (domainText.includes(query) || entry.domain.toLowerCase().includes(query) || (entry.domainLabel && entry.domainLabel.toLowerCase().includes(query))) {
            matched = true;
            score += 6;
        }
        if (groupText.includes(query) || entry.group.toLowerCase().includes(query) || (entry.groupLabel && entry.groupLabel.toLowerCase().includes(query))) {
            matched = true;
            score += 4;
        }
        if (descText.includes(query) || sectionDescText.includes(query)) {
            matched = true;
            score += 3;
        }
        if (keywords.some(k => k.includes(query))) {
            matched = true;
            score += 5;
        }

        if (matched) {
            const dedupeKey = `${entry.domain}:${entry.title || entry.section}`;
            if (!seen.has(dedupeKey)) {
                seen.add(dedupeKey);
                results.push({
                    entry,
                    score,
                    groupText: resolveText(entry.groupLabel),
                    domainText: resolveText(entry.domainLabel),
                    sectionText: resolveText(entry.section),
                    titleText: resolveText(entry.title),
                    descText: resolveText(entry.desc) || resolveText(entry.sectionDesc),
                });
            }
        }
    }

    results.sort((a, b) => b.score - a.score);
    return results;
}

/**
 * Initialize search UI event handling.
 * @param {Function} onSelect - Callback when user clicks a search result: (item) => void.
 * @param {Function} getAllowedDomains - Supplier of permitted domain keys.
 */
export function initSettingsSearch(onSelect: (item: any) => void, getAllowedDomains: () => string[]): void {
    const input = document.getElementById('settings-search-input') as HTMLInputElement | null;
    const resultsContainer = document.getElementById('settings-search-results');
    const navWrapper = document.getElementById('settings-nav-wrapper');

    if (!input || !resultsContainer || !navWrapper) return;

    input.addEventListener('input', () => {
        const query = input.value.trim();
        if (!query) {
            resultsContainer.style.display = 'none';
            resultsContainer.replaceChildren();
            navWrapper.style.display = '';
            retriggerClass(navWrapper, 'is-content-entering');
            return;
        }

        navWrapper.style.display = 'none';
        resultsContainer.style.display = 'flex';
        retriggerClass(resultsContainer, 'is-content-entering');

        const allowed = getAllowedDomains();
        const matches = searchSettings(query, allowed);

        if (matches.length === 0) {
            resultsContainer.replaceChildren(
                makeEl('div', {class: 'settings-search-empty'}, t('settings.noSearchResults') || 'No matching settings found')
            );
            return;
        }

        resultsContainer.replaceChildren(...matches.map(m => {
            const breadcrumb = [m.groupText, m.domainText, m.sectionText].filter(Boolean).join(' › ');
            const card = makeEl('button', {
                    type: 'button',
                    class: 'settings-search-item',
                    onclick: () => {
                        if (input) input.value = '';
                        resultsContainer.style.display = 'none';
                        resultsContainer.replaceChildren();
                        navWrapper.style.display = '';
                        retriggerClass(navWrapper, 'is-content-entering');
                        onSelect(m.entry);
                    }
                },
                makeEl('span', {class: 'settings-search-breadcrumb'}, breadcrumb),
                makeEl('span', {class: 'settings-search-title'}, m.titleText || m.sectionText),
                m.descText ? makeEl('span', {class: 'settings-search-desc'}, m.descText) : null
            );
            return card;
        }));
    });

    window.addEventListener('languageChanged', () => {
        if (input.value.trim() && resultsContainer.style.display !== 'none') {
            input.dispatchEvent(new Event('input'));
        }
    });
}
