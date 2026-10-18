# packages/renop-html/js/repository-engines AGENTS.md

Modular TypeScript plugin definitions for frontend repository protocols, capabilities, disabled-feature tags, snippets,
draft creation, and UI extension hooks.

## Plugin Architecture

- **Types & contract:** [`types.ts`](types.ts) defines `RepositoryFeatureKey`, `RepositoryDisabledTag`,
  `RepositoryMirrorConfig`, `RepositoryMigrationConfig`, `RepositorySettingsFieldContext`,
  `RepositorySettingsSectionContext`, `RepositoryPlugin`, `RepositoryPluginDefinition`, and `RepositoryPluginOverride`.
- **Core builders & feature guards:** [`plugin.ts`](plugin.ts) provides:
    - `BASE_REPOSITORY_FEATURES`, `BASE_REPOSITORY_DISABLED_TAGS`, `DEFAULT_MIRROR_CONFIG`
    - `defineRepositoryPlugin(def)` — creates a frozen plugin with synchronized `features`, `disabledTags`, and legacy
      compatibility booleans.
    - `extendRepositoryPlugin(parent, overrides)` — inherits a parent plugin's features, disabled tags, `mirror`
      defaults, `createDraft`, `migration`, and composes `renderSettingsFields` / `renderSettingsSections`. Enabling a
      feature (`features: { foo: true }`) automatically clears its inherited disabled tag; setting `disabledTags` forces
      the feature off.
    - `hasRepositoryFeature`, `isRepositoryFeatureDisabled`, `getDisabledFeatureTags`, `buildBaseRepositoryDraft`
- **Shared base templates:**
    - `MANAGED_NATIVE_BASE` / `defineNativeRepositoryPlugin` in [`native-base.ts`](native-base.ts) (used by `apk`,
      `apt`, `conda`, `rpm`, `conan`; `conda-native` further extends `conda`).
    - `GIT_MIRROR_BASE` / `defineGitMirrorPlugin` in [`git-base.ts`](git-base.ts) (used by `github`, `gitlab`).
    - `maven-classic` ([`maven-classic.ts`](maven-classic.ts)) extends `maven` ([`maven.ts`](maven.ts)) with
      `layout: 'classic', offered: false`.
- **Registry:** [`registry.ts`](registry.ts) registers all built-in plugins via `registerRepositoryPlugin` and exposes
  `getRepositoryPlugin`, `listRepositoryPlugins`, and `getRepositoryPluginCatalog`, re-exported through [
  `../repository-formats.ts`](../repository-formats.ts).

## Rules for Registering or Modifying a Frontend Plugin

1. **Always inherit and tag unsupported capabilities:** Never hand-build plain object literals. Use
   `defineRepositoryPlugin`, `defineNativeRepositoryPlugin`, `defineGitMirrorPlugin`, or `extendRepositoryPlugin`, and
   document unsupported features in `disabledTags` with a short machine-readable reason string.
2. **Declare protocol specifics on the plugin:** Put upstream mirror copy/placeholders in `mirror`, engine migration
   config in `migration`, initial creation fields in `createDraft`, extra inline fields in `renderSettingsFields`, and
   extra collapsible subsections (e.g., Git upstream) in `renderSettingsSections`.
3. **Keep modules DOM-free at import time:** Node unit tests ([
   `../../test/icon-catalog.test.mjs`](../../test/icon-catalog.test.mjs), [
   `../../test/repository-plugins.test.mjs`](../../test/repository-plugins.test.mjs)) import [
   `../repository-formats.ts`](../repository-formats.ts) directly without browser DOM globals. Never execute
   `document` / `window` lookups at module load or import browser page controllers here.
4. **Canonical icons & TypeScript-only:** Offered plugins must specify a unique canonical `icon: '...'` entry registered
   in `@renop/ui` icons (`icon-catalog.test.mjs` enforces this). Keep files strictly `.ts` with relative `.ts` imports
   so Node TS stripping works.
5. **Wire custom browser views separately:** If a protocol uses a custom browser page controller, register it in [
   `../browser/engines.ts`](../browser/engines.ts) with `registerRepositoryBrowserEngine`.

## Verification

```pwsh
pnpm --filter renop-html exec tsc --noEmit
pnpm run test:frontend
```
