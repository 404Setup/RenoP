# packages/renop-i18n AGENTS.md

Frontend internationalization runtime and locale catalogs for RenoP.

## Overview

`renop-i18n` provides runtime localization, catalog loading, and string interpolation for the RenoP web frontend and
shared UI.
It supports 10 locales: `de-DE`, `en-US`, `es-ES`, `fr-FR`, `ja-JP`, `ko-KR`, `pt-PT`, `ru-RU`, `zh-Hans`, and
`zh-Hant`.

## Architecture & Subsystems

| Domain            | Files                           | Responsibilities                                                                                                                                                                                                                                                  |
|-------------------|---------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Runtime Engine    | `src/i18n.ts`, `src/types.d.ts` | Translation lookup `t()`, parameter interpolation, active locale resolution, fallback handling                                                                                                                                                                    |
| Catalog Index     | `js/i18n/catalog.generated.js`  | Generated static dictionary mapping namespace and locale keys to translation entries                                                                                                                                                                              |
| Locale Namespaces | `js/i18n/<locale>/*.js`         | Per-domain string dictionaries (`auth`, `browser`, `cargo`, `common`, `docker`, `legal`, `management`, `maven`, `messages`, `native`, `npm`, `oauth-server`, `profile`, `repository`, `review`, `settings`, `super-team`, `traffic-cards`, `update-verification`) |

## Operational Rules & Invariants

- **10-Locale Parity:** Every translation key and every interpolation token (`{param}`) defined in `en-US` must exist
  with identical naming in the other 9 locales.
- **Literal Preservation:** Ecosystem identifiers (e.g., package managers, CLI flags, protobuf field names) in
  translations must not be altered or localized incorrectly.
- **Script Consistency:** Do not mix Simplified Chinese (`zh-Hans`) and Traditional Chinese (`zh-Hant`) phrasing.
- **Build & Verification:** Any change to locale files or the runtime must be validated using `pnpm run check:i18n`.

## Verification Commands

- Validate parity across all 10 locales:
  ```pwsh
  pnpm run check:i18n
  ```
- Compile TypeScript definitions:
  ```pwsh
  pnpm --filter renop-i18n run build
  ```
