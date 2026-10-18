# packages/renop-html/js/repositories AGENTS.md

Modular settings UI panels for repository administration, split from [`../repositories.ts`](../repositories.ts).

## Module Layout

| Module                                       | Responsibilities                                                                                                      |
|----------------------------------------------|-----------------------------------------------------------------------------------------------------------------------|
| [`../repositories.ts`](../repositories.ts)   | Top-level state/loading orchestration (`initRepositories`, `renderRepositories`, `saveRepoSettings`, animations)      |
| [`repo-section.ts`](repo-section.ts)         | Per-repository settings accordion, visibility indicator, capability-driven toggles, and plugin hooks                  |
| [`policy-controls.ts`](policy-controls.ts)   | Download statistics toggle/reset, publication review policy selector, plugin-declared engine migration, proxy options |
| [`mirror-section.ts`](mirror-section.ts)     | Upstream mirror list and mirror cards driven by `format.mirror` and `artifactTemplate`                                |
| [`list-controls.ts`](list-controls.ts)       | Protocol filter toolbar and bounded pagination controls                                                               |
| [`storage-backends.ts`](storage-backends.ts) | S3 object storage subsection and Git upstream mirror policy subsection                                                |
| [`create-dialog.ts`](create-dialog.ts)       | Immutable format picker and repository creation modal calling `createRepositoryDraft`                                 |
| [`types.ts`](types.ts)                       | Shared TypeScript interfaces for settings state, mirrors, S3, Git policy, and proxies                                 |

## Operational Rules & Contracts

1. **No hardcoded format branches:** Never add `if (format.id === ...)` or `switch (format.protocol)` in UI panels.
   Render toggles, sections, mirror copy/placeholders, and migration controls through
   `hasRepositoryFeature(format, ...)`, `isRepositoryFeatureDisabled(format, ...)`, `format.mirror`, `format.migration`,
   and `format.renderSettingsFields` / `format.renderSettingsSections`.
2. **Expose disabled feature metadata:** Keep `section.dataset.protocol` and `section.dataset.disabledFeatures`
   (`getDisabledFeatureTags(format).join(',')`) accurate in [`repo-section.ts`](repo-section.ts).
3. **Avoid circular imports into `../repositories.ts`:** Submodules accept callbacks (`saveRepoSettings`,
   `getGlobalProxyConfig`, `onDeleted`, `onDenied`, `onMigrated`) instead of importing coordinator state.
4. **Preserve protected-route guard contract:** Keep `exitProtectedRouteOnDenial` and
   `response.status === 401) void logout('kicked')` directly in [`../repositories.ts`](../repositories.ts)
   (`test/protected-route.test.mjs` asserts this).
5. **Keep test & build outputs in sync:** Check `test/download-statistics.test.mjs`, `test/npm-registry.test.mjs`,
   `test/icon-catalog.test.mjs`, and `internal/service/frontend/html_test.go` when renaming UI helpers, and rebuild
   `internal/service/frontend/renop-html/` after frontend edits.

## Verification

```pwsh
pnpm --filter renop-html exec tsc --noEmit
pnpm run test:frontend
pnpm --filter renop-html run build
```
