# internal/api AGENTS.md

Repository browser REST/protobuf endpoints, search indexing queries, directory listings, and permission checks.

## Protocol API Adapter Registry (`protocols.go`)

API-layer format differences are encapsulated as `ProtocolAPIHandler` plugins registered in [`protocols.go`](protocols.go):

- **Core type:** `ProtocolAPIHandler` (`ID`, `Aliases`, `MountRoutes`, `AlwaysInvokeCanRead`, `CanRead`, `VisibleMetadataPaths`, `MetadataPathFilter`, `CustomDetailsRoot`, `CustomRepoStats`, `Search`, `CheckLatestFileLock`).
- **Registration & lookup:** `registerBuiltinProtocolAPIs()`, `registerProtocolAPI(handler)`, `lookupProtocolAPI(repo)`, and `mountProtocolAPIRoutes(router, state)` (called from [`routes.go`](routes.go)).
- **Dispatch consumers:** [`details.go`](details.go) (directory metadata visibility, custom roots/stats), [`search.go`](search.go) (package metadata search vs `searchFileTreeRepository`), [`versions.go`](versions.go) (`CheckLatestFileLock`), and [`routes.go`](routes.go) (protocol-owned API routes).

## Rules for Adding or Modifying API Protocol Behavior

1. **Register a `ProtocolAPIHandler` in `registerBuiltinProtocolAPIs()`** in [`protocols.go`](protocols.go) when a format needs custom route mounting (`MountRoutes`), package-level read ACL hooks (`CanRead` / `VisibleMetadataPaths` / `MetadataPathFilter`), custom root stats (`CustomDetailsRoot` / `CustomRepoStats`), ecosystem search (`Search`), or latest-version delete locks (`CheckLatestFileLock`).
2. **Inherit shared behavior:** Reuse shared helpers such as `nativeSearch` or `gitSearch` when formats share search semantics.
3. **Avoid format switches in handlers:** Keep [`details.go`](details.go), [`search.go`](search.go), [`versions.go`](versions.go), and [`routes.go`](routes.go) generic by delegating through `lookupProtocolAPI(repo)`.
4. **Update frontend contract assertions if moving symbols:** [`internal/service/frontend/html_test.go`](../service/frontend/html_test.go) (`TestMavenSearchUsesCatalogDomainResults`) inspects [`search.go`](search.go) and [`protocols.go`](protocols.go).

## Verification

```pwsh
go test -count=1 -p 1 ./internal/api/...
go test -count=1 ./internal/service/frontend -run TestMavenSearchUsesCatalogDomainResults
go vet ./...
```
