/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

export interface SnippetResult {
    snippets: Record<string, string>;
    titleKey?: string;
    subtitleKey?: string;
    artifact?: boolean;
}

export type RepositoryFeatureKey =
    | 'browserUpload'
    | 'redeployment'
    | 'gpg'
    | 'pnpr'
    | 'signature'
    | 'artifactTemplate'
    | 'uploadHelpers'
    | 'mirrors'
    | 'publicationReview'
    | 'downloadStatistics'
    | 'snapshots'
    | 'releaseRetention'
    | 'versionLocks'
    | 'layoutSwitching'
    | 'managedNative'
    | 'gitMirror';

export interface RepositoryDisabledTag {
    readonly disabled: true;
    readonly reason?: string;
}

export interface RepositoryMirrorConfig {
    namePlaceholder?: string;
    urlLabelKey?: string;
    urlHintKey?: string;
    urlPlaceholder?: string;
    addRulePlaceholderKey?: string;
    emptyAllowListKey?: string;
    emptyDenyListKey?: string;
    allowListHintKey?: string;
    denyListHintKey?: string;
    artifactPlaceholder?: string;
}

export interface RepositoryMigrationConfig {
    targetFormat: string;
    buttonKey: string;
    hintKey: string;
    confirmKey: string;
}

export type RepositoryDraftPayload = Record<string, any>;

export interface RepositorySettingsFieldContext {
    repo: Record<string, any>;
    grid: any;
    format: RepositoryPlugin;
    controlsDisabled: boolean;
    notifyChange: () => void;
    buildSelect: (options: Array<{ value: string; label: string }>, current: string, onChange: (value: string) => void) => any;
    buildField: (label: string, desc: string, control: any) => any;
    t: (key: string, params?: Record<string, any>) => string;
}

export interface RepositorySettingsSectionContext {
    repo: Record<string, any>;
    body: any;
    format: RepositoryPlugin;
    controlsDisabled: boolean;
    notifyChange: () => void;
    buildGitRepoSection: (repo: Record<string, any>, onChange: () => void, options?: { disabled?: boolean }) => any;
}

export interface RepositoryPlugin {
    id: string;
    protocol: string;
    parentId?: string;
    aliases?: readonly string[];
    offered?: boolean;
    layout?: string;
    icon: string;
    labelKey: string;
    descriptionKey: string;
    features: Readonly<Record<RepositoryFeatureKey, boolean>>;
    disabledTags: Readonly<Partial<Record<RepositoryFeatureKey, RepositoryDisabledTag>>>;
    alwaysAllowRedeployment?: boolean;
    disableDownloadStatistics?: boolean;
    mirror?: Readonly<RepositoryMirrorConfig>;
    migration?: Readonly<RepositoryMigrationConfig>;
    createDraft?: (name: string, plugin: RepositoryPlugin) => RepositoryDraftPayload;
    renderSettingsFields?: (ctx: RepositorySettingsFieldContext) => void;
    renderSettingsSections?: (ctx: RepositorySettingsSectionContext) => void;
    supportsBrowserUpload?: boolean;
    managedNative?: boolean;
    gitMirror?: boolean;
    supportsRedeployment?: boolean;
    supportsGpg?: boolean;
    supportsPnpr?: boolean;
    supportsSignature?: boolean;
    supportsArtifactTemplate?: boolean;
    supportsUploadHelpers?: boolean;
    supportsSnapshots?: boolean;
    supportsReleaseRetention?: boolean;
    supportsVersionLocks?: boolean;
    supportsMirrors?: boolean;
    supportsPublicationReview?: boolean;
    supportsDownloadStatistics?: boolean;
    supportsLayoutSwitching?: boolean;
    snippetTabs: readonly string[];
    buildSnippets?: (path: string, parts: string[]) => SnippetResult | Promise<SnippetResult> | null | undefined;

    [key: string]: any;
}

export type RepositoryEngine = RepositoryPlugin;

export interface RepositoryPluginDefinition {
    id: string;
    protocol?: string;
    aliases?: readonly string[];
    offered?: boolean;
    layout?: string;
    icon: string;
    labelKey: string;
    descriptionKey: string;
    features?: Partial<Record<RepositoryFeatureKey, boolean>>;
    disabledTags?: Partial<Record<RepositoryFeatureKey, string | RepositoryDisabledTag>>;
    alwaysAllowRedeployment?: boolean;
    disableDownloadStatistics?: boolean;
    mirror?: RepositoryMirrorConfig;
    migration?: RepositoryMigrationConfig;
    createDraft?: (name: string, plugin: RepositoryPlugin) => RepositoryDraftPayload;
    renderSettingsFields?: (ctx: RepositorySettingsFieldContext) => void;
    renderSettingsSections?: (ctx: RepositorySettingsSectionContext) => void;
    snippetTabs?: readonly string[];
    buildSnippets?: (path: string, parts: string[]) => SnippetResult | Promise<SnippetResult> | null | undefined;

    [key: string]: any;
}

export type RepositoryPluginOverride = Omit<Partial<RepositoryPluginDefinition>, 'id'> & {
    id: string;
};
