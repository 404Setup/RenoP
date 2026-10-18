# packages/renop-ui AGENTS.md

Shared UI primitives, accessible DOM components, and stylesheets for RenoP.

## Overview

`@renop/ui` is a pure TypeScript, zero-framework UI library shared between the RenoP SPA (`packages/renop-html`) and
website (`web`).
All modules export directly from `src/*.ts` and ship companion modular stylesheets under `css/`.

## Architecture & Subsystems

| Domain             | Source Files                                                                                 | Stylesheets                                                                               | Responsibilities                                                                        |
|--------------------|----------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------|
| DOM & Animations   | `src/dom.ts`, `src/scroll.ts`, `src/height-anim.ts`                                          | `css/base.css`                                                                            | DOM creation helpers (`el`, `setAttributes`), scroll lock, accordion height transitions |
| Theme & Tokens     | `src/theme.ts`                                                                               | `css/tokens.css`, `css/theme.css`                                                         | Dark/light theme switcher, CSS custom properties, color palette                         |
| Overlays & Popups  | `src/modal.ts`, `src/disclosure.ts`, `src/alert.ts`                                          | `css/components/modal.css`                                                                | Accessible dialogs with focus trapping, confirmation popups, dropdown disclosures       |
| Form Controls      | `src/custom-select.ts`, `src/toggle.ts`, `src/button.ts`                                     | `css/components/custom-select.css`                                                        | Accessible select menus, custom switch toggles, loading buttons                         |
| Layout & Cards     | `src/card.ts`, `src/section.ts`, `src/sub-header.ts`, `src/stat-card.ts`, `src/meta-grid.ts` | `css/components/card.css`, `css/components/section.css`, `css/components/stat-card.css`   | Content containers, section headers, KPI stat cards, metric grids                       |
| Navigation         | `src/tabs.ts`, `src/pagination.ts`, `src/nav-controls.ts`, `src/lang-card.ts`                | `css/components/tabs.css`, `css/components/pagination.css`, `css/layout/nav-controls.css` | Tab bars, paginators, language selection cards, sticky navbars                          |
| Feedback           | `src/callout.ts`, `src/empty-state.ts`, `src/loading.ts`, `src/skeleton.ts`                  | `css/components/callout.css`, `css/components/empty-state.css`                            | Alert notices, empty lists, progress indicators, skeleton loaders                       |
| Localization Hooks | `src/i18n-util.ts`, `src/i18n-catalog.ts`, `src/i18n-startup.ts`                             | —                                                                                         | UI language formatting, catalog wiring, startup bootstrap                               |

## Operational Rules & Invariants

- **Pure TypeScript:** All source files must be `.ts` under `src/`. No `.js` files. Exports point to `./src/*.ts`.
- **Zero Framework:** Components generate native DOM nodes (`HTMLElement`) with standard event listeners. No virtual
  DOM.
- **Accessibility:** Modals and disclosures must support keyboard navigation (`Escape`, `ArrowUp`/`ArrowDown`), manage
  ARIA state (`aria-expanded`, `aria-hidden`), and restore previous focus.
- **Relative Imports:** All internal module imports must use explicit `.ts` extensions (e.g.,
  `import { ... } from './dom.ts'`).

## Verification Commands

- TypeScript typecheck:
  ```pwsh
  pnpm --filter @renop/ui exec tsc --noEmit
  ```
- Rebuild UI consumers:
  ```pwsh
  pnpm run build:ui-consumers
  ```
