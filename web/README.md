# RenoP website

Static official site for RenoP (no backend). Built with the same stack as the product UI: **pnpm + Rolldown +
lightningcss**.

## Develop

```powershell
pnpm install
pnpm --filter renop-web build
pnpm --filter renop-web preview
```

## Content and checks

`content/docs/en-US/` is the canonical documentation tree. Every supported locale keeps the same pages, headings,
examples and links. Change source Markdown and locale catalogs, then rebuild; do not edit `dist/` or generated catalogs.

`/docs` contains deployment and client guides. `/api` groups the endpoint reference by purpose; old `/docs/api/...`
bookmarks redirect without dropping queries or fragments. Both indexes search titles, descriptions and routes locally.
`js/lib/doc-navigation.js` owns API topics and search; it does not own endpoint schemas or permissions.

```powershell
pnpm run test:web
pnpm run check:i18n
pnpm run build:web
```

For optional browser contracts, set `RENOP_TEST_WEB_BROWSER_CDP` to a loopback Chromium debugger endpoint, then run
`node --test web/test/browser.test.mjs` from the repository root. The test serves the built site on a temporary loopback
port, opens its own isolated browser context and closes it afterward. Existing pages, cookies and drafts are untouched.
External metadata requests are blocked: this checks local rendering, keyboard controls and navigation, not production
signatures or upstream availability.

Git-mirror browser contracts use the same socket helper with `RENOP_TEST_GIT_BROWSER_CDP`:

```powershell
go test -count=1 -p 1 -run '^TestGitArtifactBrowserStreaming$' ./internal/service/storage
```

This covers GitHub/GitLab release and Actions responses with fixed-length, chunked and empty bodies over real TCP.
Optional `RENOP_TEST_GIT_GITHUB_ARTIFACT` and `RENOP_TEST_GIT_GITLAB_ARTIFACT` URLs add small, public HTTPS release
downloads from the corresponding official host. The tests compare browser bytes with a bounded direct upstream read,
use disposable SQLite data and never start the existing RenoP service or install the downloaded artifacts.

## License

- Source code: [LGPL-3.0-only](LICENSE) (UI code moved into [`@renop/ui`](../packages/renop-ui/) is relicensed under [MPL-2.0](../LICENSE))
- `content/docs/`, [`assets/openapi.yaml`](assets/openapi.yaml): [CC-BY-SA-4.0](https://creativecommons.org/licenses/by-sa/4.0/)
- Art assets (`svg/`, `assets/`): [MPL-2.0](../LICENSE)
