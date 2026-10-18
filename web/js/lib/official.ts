/*
 * Copyright (C) 2026  404Setup.
 *
 * This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License along with this program. If not, see <https://www.gnu.org/licenses/>.
 */

import {protoObjectOptions, UpdateInfo} from '@renop/proto';
import {matchLocaleKey} from '@renop/ui/i18n-util';
import {assertOfficialUpdateURL, fetchOfficialUpdate} from './update-source.ts';

export const OFFICIAL_UPDATE_BASE = 'https://mvnc.pkg.one/update/renop';
export const OFFICIAL_INFO_PB_URL = `${OFFICIAL_UPDATE_BASE}/info.pb`;

export const GITHUB_REPO = '404Setup/RenoP';

const GH_HEADERS: HeadersInit = {
    Accept: 'application/vnd.github+json',
};

export interface PlatformOption {
    value: string;
    label: string;
}

export interface PlatformsConfig {
    os: PlatformOption[];
    arch: PlatformOption[];
}

export const PLATFORMS: PlatformsConfig = {
    os: [
        {value: 'windows', label: 'Windows'},
        {value: 'darwin', label: 'macOS'},
        {value: 'linux', label: 'Linux'},
        {value: 'freebsd', label: 'FreeBSD'},
        {value: 'netbsd', label: 'NetBSD'},
        {value: 'openbsd', label: 'OpenBSD'},
    ],
    arch: [
        {value: 'amd64', label: 'amd64 (x86_64)'},
        {value: 'arm64', label: 'arm64 (aarch64)'},
    ],
};

export const X64_VERSIONS: PlatformOption[] = [
    {value: 'amd64', label: 'v1'},
    {value: 'amd64v2', label: 'v2'},
    {value: 'amd64v3', label: 'v3'},
    {value: 'amd64v4', label: 'v4'},
];

export interface PlatformMatrix {
    windows: string[];
    darwin: string[];
    linux: string[];
    freebsd: string[];
    netbsd: string[];
    openbsd: string[];

    [key: string]: string[] | undefined;
}

export const PLATFORM_MATRIX: PlatformMatrix = {
    windows: ['amd64', 'arm64'],
    darwin: ['amd64', 'arm64'],
    linux: ['amd64', 'arm64'],
    freebsd: ['amd64', 'arm64'],
    netbsd: ['amd64'],
    openbsd: ['amd64', 'arm64'],
};

export function getArchOptionsForOs(os: string): PlatformOption[] {
    const allowed = PLATFORM_MATRIX[os];
    if (!allowed?.length) return [];
    const allow = new Set(allowed);
    return PLATFORMS.arch.filter((a) => allow.has(a.value));
}

export function isPlatformSupported(os: string, arch: string): boolean {
    if (!os || !arch) return false;
    const baseArch = arch.startsWith('amd64') ? 'amd64' : arch;
    return Boolean(PLATFORM_MATRIX[os]?.includes(baseArch));
}

export function normalizePlatform(os: string, arch: string): { os: string; arch: string } {
    const validOs = PLATFORMS.os.some((o) => o.value === os) ? os : 'linux';
    const arches = PLATFORM_MATRIX[validOs] || PLATFORM_MATRIX.linux;
    const baseArch = arch.startsWith('amd64') ? 'amd64' : arch;
    const validArch = arches.includes(baseArch) ? arch : (arches[0] || 'amd64');
    return {os: validOs, arch: validArch};
}

interface NavigatorWithUAData extends Navigator {
    userAgentData?: {
        architecture?: string;
    };
}

export function detectPlatform(): { os: string; arch: string } {
    const ua = navigator.userAgent || '';
    const platform = (navigator as NavigatorWithUAData).platform || '';
    let os = 'linux';
    if (/Win/i.test(platform) || /Windows/i.test(ua)) os = 'windows';
    else if (/Mac|iPhone|iPad/i.test(platform) || /Mac OS/i.test(ua)) os = 'darwin';
    else if (/FreeBSD/i.test(ua)) os = 'freebsd';
    else if (/NetBSD/i.test(ua)) os = 'netbsd';
    else if (/OpenBSD/i.test(ua)) os = 'openbsd';

    let arch = 'amd64';
    const uaArch = (navigator as NavigatorWithUAData).userAgentData?.architecture || '';
    if (/arm/i.test(uaArch) || /aarch64/i.test(ua)) arch = 'arm64';
    else if (/x86_64|x64|amd64/i.test(uaArch) || /x86_64|Win64|WOW64/i.test(ua)) arch = 'amd64';

    return normalizePlatform(os, arch);
}

export function channelInfoUrl(channel: string): string {
    const seg = channel === 'nightly' || channel === 'preview' ? 'nightly' : 'stable';
    return `${OFFICIAL_UPDATE_BASE}/${seg}/info.json`;
}

export function packageDownloadUrl(
    channel: string,
    version: string,
    file: string,
    targetUrl?: string | null,
    downloadable: boolean = true
): string {
    if (targetUrl) return assertOfficialUpdateURL(targetUrl);
    if (![version, file].every(value => typeof value === 'string' && /^[A-Za-z0-9_+.-]+$/.test(value) && value !== '.' && value !== '..')) {
        throw new Error('untrusted_update_source');
    }
    const seg = channel === 'nightly' || channel === 'preview' ? 'nightly' : 'stable';
    if (downloadable === false) {
        const tag = version.startsWith('v') ? version : `v${version}`;
        return assertOfficialUpdateURL(`https://github.com/${GITHUB_REPO}/releases/download/${encodeURIComponent(tag)}/${encodeURIComponent(file)}`);
    }
    return assertOfficialUpdateURL(`${OFFICIAL_UPDATE_BASE}/${seg}/${encodeURIComponent(version)}/${encodeURIComponent(file)}`);
}

export interface ParsedTarget {
    os: string;
    arch: string;
    file: string;
    sha256: string;
    size: number;
    uncompressedSize: number;
    format: string;
    executable: string;
    downloadUrl: string;
}

export interface RawTarget {
    os?: string | null;
    arch?: string | null;
    file?: string | null;
    sha256?: string | null;
    size?: number | string | null;
    uncompressed_size?: number | string | null;
    uncompressedSize?: number | string | null;
    format?: string | null;
    executable?: string | null;
    download_url?: string | null;
    downloadUrl?: string | null;
}

export function parseTarget(t: RawTarget): ParsedTarget {
    return {
        os: String(t.os || ''),
        arch: String(t.arch || ''),
        file: String(t.file || ''),
        sha256: String(t.sha256 || ''),
        size: Number(t.size) || 0,
        uncompressedSize: Number(t.uncompressed_size || t.uncompressedSize) || 0,
        format: String(t.format || ''),
        executable: String(t.executable || ''),
        downloadUrl: String(t.download_url || t.downloadUrl || ''),
    };
}

export interface ReleaseItem {
    version: string;
    commit: string;
    buildVersion: string;
    previousCommit: string;
    channel: string;
    development: boolean;
    publishedAt: string;
    changelog: string;
    changelogs: Record<string, string>;
    downloadable: boolean;
    targets: ParsedTarget[];
}

export interface RawReleaseItem {
    version?: string | null;
    commit?: string | null;
    buildVersion?: string | null;
    build_version?: string | null;
    previousCommit?: string | null;
    previous_commit?: string | null;
    channel?: string | null;
    development?: boolean | null;
    publishedAt?: string | null;
    published_at?: string | null;
    changelog?: string | null;
    changelogs?: Record<string, string> | null;
    downloadable?: boolean | null;
    targets?: RawTarget[] | null;
    supported_targets?: RawTarget[] | null;
    supportedTargets?: RawTarget[] | null;
}

export function parseReleaseItem(r: RawReleaseItem, channelDefault: string): ReleaseItem {
    const rawTargets = Array.isArray(r.supportedTargets)
        ? r.supportedTargets
        : (Array.isArray(r.supported_targets)
            ? r.supported_targets
            : (Array.isArray(r.targets) ? r.targets : []));
    return {
        version: String(r.version || ''),
        commit: String(r.commit || ''),
        buildVersion: String(r.buildVersion || r.build_version || ''),
        previousCommit: String(r.previousCommit || r.previous_commit || ''),
        channel: String(r.channel || channelDefault),
        development: Boolean(r.development),
        publishedAt: String(r.publishedAt || r.published_at || ''),
        changelog: String(r.changelog || ''),
        changelogs: r.changelogs || {},
        downloadable: r.downloadable !== undefined ? Boolean(r.downloadable) : true,
        targets: rawTargets.map(parseTarget),
    };
}

export interface ParsedUpdateInfo {
    latestReleaseBuildVersion: string;
    latestReleaseIndex: number;
    latestNightlyBuildVersion: string;
    latestNightlyIndex: number;
    releases: ReleaseItem[];
}

let cachedUpdateInfo: ParsedUpdateInfo | null = null;
let updateInfoPromise: Promise<ParsedUpdateInfo> | null = null;

interface RawUpdateInfoObject {
    latest_release_build_version?: string;
    latestReleaseBuildVersion?: string;
    latest_release_index?: number;
    latestReleaseIndex?: number;
    latest_nightly_build_version?: string;
    latestNightlyBuildVersion?: string;
    latest_nightly_index?: number;
    latestNightlyIndex?: number;
    releases?: RawReleaseItem[];
}

export async function fetchUpdateInfo(): Promise<ParsedUpdateInfo> {
    if (cachedUpdateInfo) return cachedUpdateInfo;
    if (updateInfoPromise) return updateInfoPromise;

    updateInfoPromise = (async () => {
        const res = await fetchOfficialUpdate(OFFICIAL_INFO_PB_URL, {
            mode: 'cors',
            credentials: 'omit',
            headers: {Accept: 'application/x-protobuf, application/octet-stream'},
        });
        if (!res.ok) {
            throw new Error(`Failed to fetch ${OFFICIAL_INFO_PB_URL}: ${res.status}`);
        }
        const buffer = await res.arrayBuffer();
        const msg = UpdateInfo.decode(new Uint8Array(buffer));
        const obj = (UpdateInfo.toObject ? UpdateInfo.toObject(msg, protoObjectOptions) : msg) as unknown as RawUpdateInfoObject;
        const rawReleases = Array.isArray(obj.releases) ? obj.releases : [];
        const releases: ReleaseItem[] = rawReleases.map((r: RawReleaseItem) => parseReleaseItem(r, 'release'));
        const info: ParsedUpdateInfo = {
            latestReleaseBuildVersion: String(obj.latest_release_build_version || obj.latestReleaseBuildVersion || ''),
            latestReleaseIndex: Number(obj.latest_release_index ?? obj.latestReleaseIndex ?? -1),
            latestNightlyBuildVersion: String(obj.latest_nightly_build_version || obj.latestNightlyBuildVersion || ''),
            latestNightlyIndex: Number(obj.latest_nightly_index ?? obj.latestNightlyIndex ?? -1),
            releases,
        };
        cachedUpdateInfo = info;
        return info;
    })();

    try {
        return await updateInfoPromise;
    } finally {
        updateInfoPromise = null;
    }
}

export interface ChannelInfoResult {
    version: string;
    commit: string;
    buildVersion: string;
    channel: string;
    development: boolean;
    publishedAt: string;
    changelog: string;
    changelogs: Record<string, string>;
    downloadable: boolean;
    targets: ParsedTarget[];
    releases: ReleaseItem[];
}

export async function fetchChannelInfo(channel: string): Promise<ChannelInfoResult> {
    const isNightly = channel === 'nightly' || channel === 'preview';
    const targetChannel = isNightly ? 'nightly' : 'release';

    const info = await fetchUpdateInfo();
    const allReleases = info?.releases || [];
    let matched = allReleases.filter((r) => {
        const ch = (r.channel || '').toLowerCase();
        return isNightly ? ch === 'nightly' : (ch === 'release' || ch === 'stable');
    });

    if (!matched.length) {
        throw new Error(`No releases found for channel ${channel}`);
    }

    const fastIdx = isNightly ? info.latestNightlyIndex : info.latestReleaseIndex;
    if (fastIdx >= 0 && fastIdx < allReleases.length) {
        const candidate = allReleases[fastIdx];
        const ch = (candidate.channel || '').toLowerCase();
        const matchesChannel = isNightly ? ch === 'nightly' : (ch === 'release' || ch === 'stable');
        if (matchesChannel && matched[0] !== candidate) {
            matched = [candidate, ...matched.filter((r) => r !== candidate)];
        }
    }

    const first = matched[0];
    return {
        version: first.version,
        commit: first.commit,
        buildVersion: first.buildVersion || '',
        channel: first.channel || targetChannel,
        development: isNightly,
        publishedAt: first.publishedAt,
        changelog: first.changelog,
        changelogs: first.changelogs || {},
        downloadable: first.downloadable !== false,
        targets: first.targets || [],
        releases: matched,
    };
}

export function findTargetForPlatform(targets: ParsedTarget[] | null | undefined, os: string, arch: string): ParsedTarget | null {
    if (!targets?.length || !os || !arch) return null;
    const o = os.toLowerCase();
    const a = arch.toLowerCase();

    if (a.startsWith('amd64')) {
        let level = 1;
        if (a === 'amd64v4') level = 4;
        else if (a === 'amd64v3') level = 3;
        else if (a === 'amd64v2') level = 2;

        for (let l = level; l >= 1; l--) {
            const targetArch = l === 1 ? 'amd64' : `amd64v${l}`;
            for (const t of targets) {
                const tOS = String(t.os || '').toLowerCase();
                const tArch = String(t.arch || '').toLowerCase();
                if (tOS === o) {
                    if (l === 1) {
                        if (tArch === 'amd64' || tArch === 'amd64v1') return t;
                    } else {
                        if (tArch === targetArch) return t;
                    }
                }
            }
            for (const t of targets) {
                const tOS = String(t.os || '').toLowerCase();
                if (tOS !== o) continue;
                const file = String(t.file || '').toLowerCase();
                if (l === 1) {
                    if (file.includes(`${o}-amd64v1`) || (file.includes(`${o}-amd64`) && !file.includes('amd64v2') && !file.includes('amd64v3') && !file.includes('amd64v4'))) {
                        return t;
                    }
                } else {
                    if (file.includes(`${o}-${targetArch}`)) return t;
                }
            }
        }
        return null;
    }

    for (const t of targets) {
        if (String(t.os || '').toLowerCase() === o && String(t.arch || '').toLowerCase() === a) {
            return t;
        }
    }
    const marker = `${o}-${a}`;
    for (const t of targets) {
        if (String(t.file || '').toLowerCase().includes(marker)) return t;
    }
    return null;
}

export function commitSubject(message?: string): string {
    return (message || '').trim().split('\n')[0].trim();
}

export function isWebOnlyCommit(subject?: string): boolean {
    return commitSubject(subject).toLowerCase().startsWith('[web]');
}

export function localizedReleaseChangelog(release: Pick<ReleaseItem, 'changelog' | 'changelogs'> | {
    changelog?: string;
    changelogs?: Record<string, string>
}, language: string): string {
    const key = matchLocaleKey(language, release.changelogs || {});
    return (key && release.changelogs?.[key]) || release.changelog || '';
}

export interface ReleaseCardItem {
    id: string;
    tag: string;
    name: string;
    buildVersion: string;
    body: string;
    changelog: string;
    changelogs: Record<string, string>;
    publishedAt: string;
    commitSha: string;
    downloadable: boolean;
    targets: ParsedTarget[];
    version?: string;
    isLatest?: boolean;
}

export async function fetchStableReleases(lang?: string): Promise<ReleaseCardItem[]> {
    const info = await fetchChannelInfo('stable');
    return info.releases.map((rel, index) => {
        const ver = rel.version;
        const tag = ver.startsWith('v') ? ver : `v${ver}`;
        const downloadable = rel.downloadable !== undefined ? rel.downloadable : (index <= 1);
        const targets = (rel.targets || []).map((t) => {
            let downloadUrl = t.downloadUrl;
            if (!downloadUrl) {
                downloadUrl = packageDownloadUrl('stable', ver, t.file, null, downloadable);
            }
            return {...t, downloadUrl};
        });
        const localizedChangelog = localizedReleaseChangelog(rel, lang || '');
        return {
            id: ver,
            tag,
            name: ver,
            buildVersion: rel.buildVersion || '',
            body: localizedChangelog,
            changelog: rel.changelog || '',
            changelogs: rel.changelogs || {},
            publishedAt: rel.publishedAt,
            commitSha: rel.commit,
            downloadable,
            targets,
        };
    });
}

export async function fetchStableRelease(lang?: string): Promise<ReleaseCardItem | undefined> {
    const list = await fetchStableReleases(lang);
    return list[0];
}

export async function fetchPreviewReleases(lang?: string): Promise<ReleaseCardItem[]> {
    const info = await fetchChannelInfo('nightly');
    const items = info.releases.slice(0, 100);
    return items.map((rel, index) => {
        const short = (rel.commit || rel.version || '').slice(0, 7) || rel.version;
        const name = rel.version.startsWith('nightly-') ? rel.version : `nightly-${short}`;
        const downloadable = rel.downloadable !== false;
        const targets = (rel.targets || []).map((t) => {
            let downloadUrl = t.downloadUrl;
            if (!downloadUrl) {
                downloadUrl = packageDownloadUrl('nightly', rel.version, t.file, null, downloadable);
            }
            return {...t, downloadUrl};
        });
        const localizedChangelog = localizedReleaseChangelog(rel, lang || '');
        return {
            id: rel.version,
            tag: name,
            name,
            buildVersion: rel.buildVersion || '',
            body: localizedChangelog,
            changelog: rel.changelog || '',
            changelogs: rel.changelogs || {},
            publishedAt: rel.publishedAt,
            commitSha: rel.commit,
            version: rel.version,
            downloadable,
            targets,
            isLatest: index === 0,
        };
    });
}

export async function fetchPreviewInfo(lang?: string): Promise<ReleaseCardItem | undefined> {
    const list = await fetchPreviewReleases(lang);
    return list[0];
}

export interface Contributor {
    id: number;
    login: string;
    avatarUrl: string;
    htmlUrl: string;
    contributions: number;
}

interface RawGitHubContributor {
    id: number;
    login: string;
    avatar_url: string;
    html_url: string;
    contributions?: number;
    type?: string;
}

export async function fetchContributors({perPage = 100, maxPages = 10} = {}): Promise<Contributor[]> {
    const all: Contributor[] = [];
    for (let page = 1; page <= maxPages; page += 1) {
        const res = await fetch(
            `https://api.github.com/repos/${GITHUB_REPO}/contributors?per_page=${perPage}&page=${page}&anon=0`,
            {headers: GH_HEADERS},
        );
        if (!res.ok) throw new Error(`GitHub contributors HTTP ${res.status}`);
        const batch = (await res.json()) as RawGitHubContributor[];
        if (!Array.isArray(batch) || !batch.length) break;
        for (const c of batch) {
            if (!c || c.type === 'Bot') continue;
            all.push({
                id: c.id,
                login: c.login,
                avatarUrl: c.avatar_url,
                htmlUrl: c.html_url,
                contributions: c.contributions || 0,
            });
        }
        if (batch.length < perPage) break;
    }
    return all;
}

export function formatDate(iso?: string, locale: string | string[] | undefined = undefined): string {
    if (!iso) return '';
    try {
        return new Date(iso).toLocaleString(locale, {
            year: 'numeric',
            month: 'short',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit',
        });
    } catch {
        return iso;
    }
}

export function triggerBrowserDownload(blobOrUrl: string | Blob, filename?: string): void {
    if (typeof blobOrUrl === 'string') {
        const a = document.createElement('a');
        a.href = blobOrUrl;
        a.rel = 'noopener';
        a.target = '_blank';
        a.download = filename || '';
        document.body.appendChild(a);
        a.click();
        a.remove();
        return;
    }
    const url = URL.createObjectURL(blobOrUrl);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename || 'download.zip';
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 30_000);
}

let cachedLatestUpdateTimestamp: number | null = null;

export async function fetchLatestUpdateTimestamp(): Promise<number | null> {
    if (cachedLatestUpdateTimestamp) return cachedLatestUpdateTimestamp;
    try {
        const info = await fetchUpdateInfo();
        if (info?.releases?.length) {
            let maxTs = 0;
            if (info.latestNightlyIndex >= 0 && info.releases[info.latestNightlyIndex]?.publishedAt) {
                const ts = new Date(info.releases[info.latestNightlyIndex].publishedAt).getTime();
                if (!Number.isNaN(ts) && ts > maxTs) maxTs = ts;
            }
            if (info.latestReleaseIndex >= 0 && info.releases[info.latestReleaseIndex]?.publishedAt) {
                const ts = new Date(info.releases[info.latestReleaseIndex].publishedAt).getTime();
                if (!Number.isNaN(ts) && ts > maxTs) maxTs = ts;
            }
            if (maxTs === 0 && info.releases[0]?.publishedAt) {
                const ts = new Date(info.releases[0].publishedAt).getTime();
                if (!Number.isNaN(ts) && ts > maxTs) maxTs = ts;
            }
            if (maxTs > 0) {
                cachedLatestUpdateTimestamp = maxTs;
                return maxTs;
            }
        }
    } catch {
        // Fallback below
    }
    try {
        const info = await fetchChannelInfo('nightly');
        if (info?.publishedAt) {
            const time = new Date(info.publishedAt).getTime();
            if (!Number.isNaN(time) && time > 0) {
                cachedLatestUpdateTimestamp = time;
                return time;
            }
        }
    } catch {
        // Fallback below
    }
    try {
        const info = await fetchChannelInfo('stable');
        if (info?.publishedAt) {
            const time = new Date(info.publishedAt).getTime();
            if (!Number.isNaN(time) && time > 0) {
                cachedLatestUpdateTimestamp = time;
                return time;
            }
        }
    } catch {
        // Fallback below
    }
    try {
        const res = await fetch(`https://api.github.com/repos/${GITHUB_REPO}/commits?per_page=1`, {
            headers: GH_HEADERS,
        });

        interface RawGitHubCommit {
            commit?: {
                committer?: { date?: string };
                author?: { date?: string };
            };
        }

        if (res.ok) {
            const commits = (await res.json()) as RawGitHubCommit[];
            const dateStr = commits?.[0]?.commit?.committer?.date || commits?.[0]?.commit?.author?.date;
            if (dateStr) {
                const time = new Date(dateStr).getTime();
                if (!Number.isNaN(time) && time > 0) {
                    cachedLatestUpdateTimestamp = time;
                    return time;
                }
            }
        }
    } catch {
        // Ignore
    }
    return null;
}

export function formatDurationTwoUnits(diffSeconds: number, lang: string = 'zh-Hans'): string {
    const s = Math.max(0, Math.floor(diffSeconds));
    const chineseLocale = matchLocaleKey(lang, ['zh-Hans', 'zh-Hant']);
    const isZh = Boolean(chineseLocale);
    const traditional = chineseLocale === 'zh-Hant';
    const isJa = lang.startsWith('ja');
    const isFr = lang.startsWith('fr');
    const isRu = lang.startsWith('ru');

    const YEAR = 365 * 86400;
    const MONTH = 30 * 86400;
    const DAY = 86400;
    const HOUR = 3600;
    const MINUTE = 60;

    let u1: { value: number; type: string };
    let u2: { value: number; type: string } = {value: 0, type: ''};

    if (s >= YEAR) {
        const years = Math.floor(s / YEAR);
        const rem = s % YEAR;
        const months = Math.floor(rem / MONTH);
        u1 = {value: years, type: 'year'};
        if (months > 0) {
            u2 = {value: months, type: 'month'};
        } else {
            const days = Math.floor(rem / DAY);
            if (days > 0) u2 = {value: days, type: 'day'};
        }
    } else if (s >= MONTH) {
        const months = Math.floor(s / MONTH);
        const rem = s % MONTH;
        const days = Math.floor(rem / DAY);
        u1 = {value: months, type: 'month'};
        if (days > 0) {
            u2 = {value: days, type: 'day'};
        } else {
            const hours = Math.floor(rem / HOUR);
            if (hours > 0) u2 = {value: hours, type: 'hour_short'};
        }
    } else if (s >= DAY) {
        const days = Math.floor(s / DAY);
        const rem = s % DAY;
        const hours = Math.floor(rem / HOUR);
        u1 = {value: days, type: 'day'};
        if (hours > 0) {
            u2 = {value: hours, type: 'hour_short'};
        } else {
            const mins = Math.floor(rem / MINUTE);
            if (mins > 0) u2 = {value: mins, type: 'minute_short'};
        }
    } else if (s >= HOUR) {
        const hours = Math.floor(s / HOUR);
        const rem = s % HOUR;
        const mins = Math.floor(rem / MINUTE);
        u1 = {value: hours, type: 'hour'};
        if (mins > 0) {
            u2 = {value: mins, type: 'minute_short'};
        } else {
            const secs = rem % MINUTE;
            if (secs > 0) u2 = {value: secs, type: 'second'};
        }
    } else if (s >= MINUTE) {
        const mins = Math.floor(s / MINUTE);
        const secs = s % MINUTE;
        u1 = {value: mins, type: 'minute'};
        if (secs > 0) u2 = {value: secs, type: 'second'};
    } else {
        u1 = {value: s, type: 'second'};
    }

    const formatZh = (val: number, type: string): string => {
        switch (type) {
            case 'year':
                return `${val}年`;
            case 'month':
                return `${val}${traditional ? '個' : '个'}月`;
            case 'day':
                return `${val}天`;
            case 'hour_short':
                return `${val}${traditional ? '時' : '时'}`;
            case 'hour':
                return `${val}${traditional ? '小時' : '小时'}`;
            case 'minute_short':
                return `${val}分`;
            case 'minute':
                return `${val}${traditional ? '分鐘' : '分钟'}`;
            case 'second':
                return `${val}秒`;
            default:
                return `${val}`;
        }
    };

    const formatJa = (val: number, type: string): string => {
        switch (type) {
            case 'year':
                return `${val}年`;
            case 'month':
                return `${val}ヶ月`;
            case 'day':
                return `${val}日`;
            case 'hour_short':
            case 'hour':
                return `${val}時間`;
            case 'minute_short':
            case 'minute':
                return `${val}分`;
            case 'second':
                return `${val}秒`;
            default:
                return `${val}`;
        }
    };

    const formatEn = (val: number, type: string): string => {
        const p = (singular: string, plural: string) => val === 1 ? `${val} ${singular}` : `${val} ${plural}`;
        switch (type) {
            case 'year':
                return p('year', 'years');
            case 'month':
                return p('month', 'months');
            case 'day':
                return p('day', 'days');
            case 'hour_short':
            case 'hour':
                return p('hour', 'hours');
            case 'minute_short':
            case 'minute':
                return p('minute', 'minutes');
            case 'second':
                return p('second', 'seconds');
            default:
                return `${val}`;
        }
    };

    const formatFr = (val: number, type: string): string => {
        const p = (singular: string, plural: string) => val <= 1 ? `${val} ${singular}` : `${val} ${plural}`;
        switch (type) {
            case 'year':
                return p('an', 'ans');
            case 'month':
                return `${val} mois`;
            case 'day':
                return p('jour', 'jours');
            case 'hour_short':
            case 'hour':
                return p('heure', 'heures');
            case 'minute_short':
            case 'minute':
                return p('minute', 'minutes');
            case 'second':
                return p('seconde', 'secondes');
            default:
                return `${val}`;
        }
    };

    const formatRu = (val: number, type: string): string => {
        switch (type) {
            case 'year':
                return `${val} г.`;
            case 'month':
                return `${val} мес.`;
            case 'day':
                return `${val} дн.`;
            case 'hour_short':
            case 'hour':
                return `${val} ч.`;
            case 'minute_short':
            case 'minute':
                return `${val} мин.`;
            case 'second':
                return `${val} сек.`;
            default:
                return `${val}`;
        }
    };

    if (isZh) {
        return u2.value > 0 ? `${formatZh(u1.value, u1.type)}${formatZh(u2.value, u2.type)}` : formatZh(u1.value, u1.type);
    }
    if (isJa) {
        return u2.value > 0 ? `${formatJa(u1.value, u1.type)} ${formatJa(u2.value, u2.type)}` : formatJa(u1.value, u1.type);
    }
    if (isFr) {
        return u2.value > 0 ? `${formatFr(u1.value, u1.type)} ${formatFr(u2.value, u2.type)}` : formatFr(u1.value, u1.type);
    }
    if (isRu) {
        return u2.value > 0 ? `${formatRu(u1.value, u1.type)} ${formatRu(u2.value, u2.type)}` : formatRu(u1.value, u1.type);
    }
    return u2.value > 0 ? `${formatEn(u1.value, u1.type)} ${formatEn(u2.value, u2.type)}` : formatEn(u1.value, u1.type);
}
