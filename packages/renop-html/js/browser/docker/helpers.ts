/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import {formatRepositoryTimestamp} from '../repository-view.ts';
import type {DockerCatalogImage, OciDescriptor, OciPlatform, ParsedOciManifest} from './types.ts';

/**
 * Format an ISO or Unix epoch timestamp for Docker metadata tables.
 */
export function formatDockerTimestamp(value: number | string | null | undefined): string {
    return formatRepositoryTimestamp(value, {dateOnly: true});
}

/**
 * Compute UTF-8 byte length of a string (for 60-byte description cap enforcement).
 */
export function utf8ByteLength(text: string): number {
    return typeof TextEncoder !== 'undefined'
        ? new TextEncoder().encode(text).length
        : unescape(encodeURIComponent(text)).length;
}

/**
 * Truncate an OCI digest for compact badge display while keeping the algorithm prefix visible.
 */
export function shortenDockerDigest(digest: string, maxLength: number = 19): string {
    if (!digest) return '';
    return digest.length > maxLength ? `${digest.slice(0, maxLength)}…` : digest;
}

/**
 * Filter catalog container images case-insensitively by image name, description, publisher, or tag.
 */
export function filterDockerCatalogImages(
    images: readonly DockerCatalogImage[],
    query: string
): DockerCatalogImage[] {
    const needle = query.trim().toLowerCase();
    if (!needle) return [...images];
    return images.filter((img) => {
        const haystacks = [
            img.image_name,
            img.description,
            img.publisher,
            img.latest_tag,
        ];
        return haystacks.some(item => String(item || '').toLowerCase().includes(needle));
    });
}

/**
 * Build CLI snippet tabs for pulling, running, and optionally pushing a Docker/OCI image.
 */
export function buildDockerCommandTabs(
    host: string,
    repoName: string,
    imageName: string,
    tag: string,
    canPush: boolean
): Array<{id: string; label: string; command: string}> {
    const ref = `${host}/${repoName}/${imageName}:${tag}`;
    const tabs = [
        {id: 'docker-pull', label: 'docker pull', command: `docker pull ${ref}`},
        {id: 'docker-run', label: 'docker run', command: `docker run -d -p 8080:8080 ${ref}`},
    ];
    if (canPush) {
        tabs.push({id: 'docker-push', label: 'docker push', command: `docker push ${ref}`});
    }
    return tabs;
}

/**
 * Format an OCI platform object into e.g. `linux/amd64` or `linux/arm64/v8`.
 */
export function formatOciPlatform(platform?: OciPlatform | null): string {
    if (!platform) return 'unknown';
    const parts = [platform.os, platform.architecture, platform.variant].filter(Boolean);
    return parts.length > 0 ? parts.join('/') : 'unknown';
}

/**
 * Compact verbose OCI / Docker media types into readable badges.
 */
export function shortOciMediaType(mediaType?: string): string {
    if (!mediaType) return '-';
    return mediaType
        .replace(/^application\/vnd\.oci\.image\./, 'oci.')
        .replace(/^application\/vnd\.docker\.distribution\./, 'docker.')
        .replace(/^application\/vnd\.docker\.image\./, 'docker.')
        .replace(/^application\/vnd\.docker\.container\./, 'docker.');
}

function normalizeDescriptor(raw: unknown): OciDescriptor | null {
    if (!raw || typeof raw !== 'object') return null;
    const obj = raw as Record<string, unknown>;
    const platformRaw = obj.platform && typeof obj.platform === 'object'
        ? obj.platform as Record<string, unknown>
        : undefined;
    return {
        mediaType: typeof obj.mediaType === 'string' ? obj.mediaType : undefined,
        digest: typeof obj.digest === 'string' ? obj.digest : undefined,
        size: typeof obj.size === 'number' && Number.isFinite(obj.size) ? obj.size : undefined,
        platform: platformRaw ? {
            os: typeof platformRaw.os === 'string' ? platformRaw.os : undefined,
            architecture: typeof platformRaw.architecture === 'string' ? platformRaw.architecture : undefined,
            variant: typeof platformRaw.variant === 'string' ? platformRaw.variant : undefined,
        } : undefined,
    };
}

/**
 * Safely parse raw OCI/Docker manifest JSON into structured descriptors, layers, and platform entries.
 */
export function parseOciManifestJson(rawJson: string | undefined | null): ParsedOciManifest | null {
    if (!rawJson || !rawJson.trim()) return null;
    try {
        const parsed = JSON.parse(rawJson) as Record<string, unknown>;
        if (!parsed || typeof parsed !== 'object') return null;
        const layers = Array.isArray(parsed.layers)
            ? parsed.layers.map(normalizeDescriptor).filter(Boolean) as OciDescriptor[]
            : [];
        const manifests = Array.isArray(parsed.manifests)
            ? parsed.manifests.map(normalizeDescriptor).filter(Boolean) as OciDescriptor[]
            : [];
        return {
            schemaVersion: typeof parsed.schemaVersion === 'number' ? parsed.schemaVersion : undefined,
            mediaType: typeof parsed.mediaType === 'string' ? parsed.mediaType : undefined,
            artifactType: typeof parsed.artifactType === 'string' ? parsed.artifactType : undefined,
            config: normalizeDescriptor(parsed.config) ?? undefined,
            layers,
            manifests,
        };
    } catch {
        return null;
    }
}
