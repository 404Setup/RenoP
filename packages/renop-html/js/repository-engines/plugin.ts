/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

import type {
    RepositoryDisabledTag,
    RepositoryDraftPayload,
    RepositoryFeatureKey,
    RepositoryMirrorConfig,
    RepositoryPlugin,
    RepositoryPluginDefinition,
    RepositoryPluginOverride,
} from './types.ts';

/**
 * Default capability matrix shared by standard repository protocol plugins.
 */
export const BASE_REPOSITORY_FEATURES: Readonly<Record<RepositoryFeatureKey, boolean>> = Object.freeze({
    browserUpload: true,
    redeployment: false,
    gpg: false,
    pnpr: false,
    signature: false,
    artifactTemplate: false,
    uploadHelpers: true,
    mirrors: true,
    publicationReview: false,
    downloadStatistics: true,
    snapshots: false,
    releaseRetention: false,
    versionLocks: false,
    layoutSwitching: false,
    managedNative: false,
    gitMirror: false,
});

/**
 * Default disabled-feature tags corresponding to BASE_REPOSITORY_FEATURES.
 */
export const BASE_REPOSITORY_DISABLED_TAGS: Readonly<Partial<Record<RepositoryFeatureKey, RepositoryDisabledTag>>> = Object.freeze({
    redeployment: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    gpg: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    pnpr: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    signature: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    artifactTemplate: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    publicationReview: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    snapshots: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    releaseRetention: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    versionLocks: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    layoutSwitching: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    managedNative: Object.freeze({ disabled: true, reason: 'protocol-default' }),
    gitMirror: Object.freeze({ disabled: true, reason: 'protocol-default' }),
});

/**
 * Default mirror field translation keys shared across mirror-capable protocols.
 */
export const DEFAULT_MIRROR_CONFIG: Readonly<RepositoryMirrorConfig> = Object.freeze({
    namePlaceholder: 'Maven Central',
    urlLabelKey: 'repos.mavenMirrorUrl',
    urlHintKey: 'repos.mavenMirrorUrlHint',
    urlPlaceholder: 'https://repo1.maven.org/maven2/',
    addRulePlaceholderKey: 'repos.addRulePlaceholder',
    emptyAllowListKey: 'repos.emptyAllowList',
    emptyDenyListKey: 'repos.emptyDenyList',
    allowListHintKey: 'repos.mirrorAllowListHint',
    denyListHintKey: 'repos.mirrorDenyListHint',
});

function normalizeDisabledTags(
    features: Record<RepositoryFeatureKey, boolean>,
    baseTags: Partial<Record<RepositoryFeatureKey, RepositoryDisabledTag>>,
    overrideTags?: Partial<Record<RepositoryFeatureKey, string | RepositoryDisabledTag>>,
): Readonly<Partial<Record<RepositoryFeatureKey, RepositoryDisabledTag>>> {
    const next: Partial<Record<RepositoryFeatureKey, RepositoryDisabledTag>> = { ...baseTags };

    for (const [key, value] of Object.entries(features) as Array<[RepositoryFeatureKey, boolean]>) {
        if (value) {
            delete next[key];
            continue;
        }
        const rawTag = overrideTags?.[key];
        if (typeof rawTag === 'string') {
            next[key] = Object.freeze({ disabled: true, reason: rawTag });
        } else if (rawTag && rawTag.disabled) {
            next[key] = Object.freeze({ disabled: true, ...(rawTag.reason ? { reason: rawTag.reason } : {}) });
        } else if (!next[key]) {
            next[key] = Object.freeze({ disabled: true, reason: 'unsupported' });
        }
    }

    if (overrideTags) {
        for (const [key, rawTag] of Object.entries(overrideTags) as Array<[RepositoryFeatureKey, string | RepositoryDisabledTag | undefined]>) {
            if (!rawTag) continue;
            if (typeof rawTag === 'string') {
                next[key] = Object.freeze({ disabled: true, reason: rawTag });
            } else {
                next[key] = Object.freeze({ disabled: true, ...(rawTag.reason ? { reason: rawTag.reason } : {}) });
            }
            features[key] = false;
        }
    }

    return Object.freeze(next);
}

function finalizePlugin(
    raw: Record<string, any>,
    features: Record<RepositoryFeatureKey, boolean>,
    disabledTags: Readonly<Partial<Record<RepositoryFeatureKey, RepositoryDisabledTag>>>,
): RepositoryPlugin {
    const frozenFeatures = Object.freeze(features);
    const plugin: RepositoryPlugin = {
        ...raw,
        id: String(raw.id),
        protocol: String(raw.protocol || raw.id),
        aliases: Object.freeze([...(raw.aliases || [])]),
        offered: raw.offered !== false,
        icon: String(raw.icon),
        labelKey: String(raw.labelKey),
        descriptionKey: String(raw.descriptionKey),
        features: frozenFeatures,
        disabledTags,
        supportsBrowserUpload: frozenFeatures.browserUpload,
        managedNative: frozenFeatures.managedNative,
        gitMirror: frozenFeatures.gitMirror,
        supportsRedeployment: frozenFeatures.redeployment,
        supportsGpg: frozenFeatures.gpg,
        supportsPnpr: frozenFeatures.pnpr,
        supportsSignature: frozenFeatures.signature,
        supportsArtifactTemplate: frozenFeatures.artifactTemplate,
        supportsUploadHelpers: frozenFeatures.uploadHelpers,
        supportsSnapshots: frozenFeatures.snapshots,
        supportsReleaseRetention: frozenFeatures.releaseRetention,
        supportsVersionLocks: frozenFeatures.versionLocks,
        supportsMirrors: frozenFeatures.mirrors,
        supportsPublicationReview: frozenFeatures.publicationReview,
        supportsDownloadStatistics: frozenFeatures.downloadStatistics,
        supportsLayoutSwitching: frozenFeatures.layoutSwitching,
        mirror: raw.mirror ? Object.freeze({ ...DEFAULT_MIRROR_CONFIG, ...raw.mirror }) : DEFAULT_MIRROR_CONFIG,
        migration: raw.migration ? Object.freeze({ ...raw.migration }) : undefined,
        snippetTabs: Object.freeze([...(raw.snippetTabs || [])]),
    };

    return Object.freeze(plugin);
}

/**
 * Defines a repository protocol plugin from BASE_REPOSITORY_FEATURES and explicit capability overrides/disabled tags.
 */
export function defineRepositoryPlugin(def: RepositoryPluginDefinition): RepositoryPlugin {
    const features: Record<RepositoryFeatureKey, boolean> = {
        ...BASE_REPOSITORY_FEATURES,
        ...(def.features || {}),
    };
    const disabledTags = normalizeDisabledTags(features, BASE_REPOSITORY_DISABLED_TAGS, def.disabledTags);
    return finalizePlugin(def, features, disabledTags);
}

/**
 * Creates a specialized repository plugin by inheriting an existing plugin's features, disabled tags, UI extensions, and hooks.
 */
export function extendRepositoryPlugin(parent: RepositoryPlugin, overrides: RepositoryPluginOverride): RepositoryPlugin {
    const mergedFeatures: Record<RepositoryFeatureKey, boolean> = {
        ...parent.features,
        ...(overrides.features || {}),
    };

    const parentTags: Partial<Record<RepositoryFeatureKey, RepositoryDisabledTag>> = { ...parent.disabledTags };
    if (overrides.features) {
        for (const [key, enabled] of Object.entries(overrides.features) as Array<[RepositoryFeatureKey, boolean | undefined]>) {
            if (enabled === true) {
                delete parentTags[key];
            }
        }
    }

    const disabledTags = normalizeDisabledTags(mergedFeatures, parentTags, overrides.disabledTags);
    const parentRenderFields = parent.renderSettingsFields;
    const childRenderFields = overrides.renderSettingsFields;
    const parentRenderSections = parent.renderSettingsSections;
    const childRenderSections = overrides.renderSettingsSections;

    const merged: Record<string, any> = {
        ...parent,
        ...overrides,
        parentId: parent.id,
        protocol: overrides.protocol || parent.protocol,
        aliases: overrides.aliases ?? [],
        mirror: overrides.mirror ? { ...(parent.mirror || DEFAULT_MIRROR_CONFIG), ...overrides.mirror } : parent.mirror,
        snippetTabs: overrides.snippetTabs ?? parent.snippetTabs,
        renderSettingsFields:
            parentRenderFields || childRenderFields
                ? (ctx: any) => {
                      parentRenderFields?.(ctx);
                      childRenderFields?.(ctx);
                  }
                : undefined,
        renderSettingsSections:
            parentRenderSections || childRenderSections
                ? (ctx: any) => {
                      parentRenderSections?.(ctx);
                      childRenderSections?.(ctx);
                  }
                : undefined,
    };

    return finalizePlugin(merged, mergedFeatures, disabledTags);
}

/**
 * Checks whether a repository plugin supports the requested capability feature.
 */
export function hasRepositoryFeature(plugin: Pick<RepositoryPlugin, 'features' | 'disabledTags'> | null | undefined, feature: RepositoryFeatureKey): boolean {
    if (!plugin) return false;
    if (plugin.disabledTags?.[feature]?.disabled) return false;
    return plugin.features?.[feature] === true;
}

/**
 * Checks whether a feature has an explicit disabled tag on the repository plugin.
 */
export function isRepositoryFeatureDisabled(plugin: Pick<RepositoryPlugin, 'features' | 'disabledTags'> | null | undefined, feature: RepositoryFeatureKey): boolean {
    if (!plugin) return true;
    return Boolean(plugin.disabledTags?.[feature]?.disabled) || plugin.features?.[feature] !== true;
}

/**
 * Returns the list of feature keys explicitly tagged as disabled for the plugin.
 */
export function getDisabledFeatureTags(plugin: Pick<RepositoryPlugin, 'disabledTags'> | null | undefined): RepositoryFeatureKey[] {
    if (!plugin?.disabledTags) return [];
    return Object.keys(plugin.disabledTags) as RepositoryFeatureKey[];
}

/**
 * Builds the baseline draft repository configuration shared across plugins.
 */
export function buildBaseRepositoryDraft(name: string, plugin: RepositoryPlugin): RepositoryDraftPayload {
    const draft: RepositoryDraftPayload = {
        name,
        format: plugin.id,
        visibility: 'PUBLIC',
    };
    if (hasRepositoryFeature(plugin, 'mirrors')) {
        draft.mirrors = [];
    }
    return draft;
}
