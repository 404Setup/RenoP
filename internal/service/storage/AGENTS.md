# internal/service/storage AGENTS.md

Modular storage protocol plugins, artifact HTTP dispatch (`/<repo>/*`), native package parsers, and S3/local
persistence.

## Storage Protocol Plugin Registry (`protocol.go` & `engines.go`)

Every storage format is registered as a [`Protocol`](protocol.go) plugin rather than dispatched via hardcoded format
switches:

- **Base builders to compose:**
    - `filesBaseProtocol(id)` ([`engines.go`](engines.go)) — baseline file read/write permission checks.
    - `managedNativeBaseProtocol(id, aliases...)` ([`native_publication.go`](native_publication.go)) — shared managed
      native package layout, upload validation, lock/review hooks, and `NativePackageParser` pipeline.
    - `gitMirrorProtocol(defaultProvider)` ([`engine_git.go`](engine_git.go)) — shared Git upstream release mirror
      handling.
- **Built-in protocol definitions:** Registered in `registerBuiltinProtocols()` in [`engines.go`](engines.go) from
  `engine_*.go` constructors (`mavenProtocol`, `filesProtocol`, `cargoProtocol`, `npmProtocol`, `dockerProtocol`,
  `condaProtocol`, `conanProtocol`, `apkProtocol`, `aptProtocol`, `rpmProtocol`, `gitMirrorProtocol`).
- **Late-bound / cross-package extension hooks:** External service packages that own protocol-specific HTTP routes or
  helpers (e.g., [`internal/service/maven/routes.go`](../maven/routes.go) via `maven.RegisterPlugin()`) extend an
  already-registered entry atomically with `UpdateProtocol(id, func(p *Protocol) { ... })` instead of creating import
  cycles.
- **Runtime lookup & dispatch helpers:**
    - `RegisterProtocol`, `UpdateProtocol`, `LookupProtocol`, `LookupProtocolByRepo`, `ListProtocols`
    - `SetupProtocolAPIRoutes`, `SetupProtocolPublicRoutes`, `NotifyProtocolSettingsSaved`
    - `CleanupProtocolMetadata`, `CleanupAllProtocolMetadata`

## Rules for Adding or Modifying a Protocol

1. **Compose, don't duplicate:** Start from `filesBaseProtocol`, `managedNativeBaseProtocol`, or `gitMirrorProtocol` (or
   copy/extend a sibling `engine_<format>.go`) and override only the hooks that differ.
2. **Keep `Protocol.Engine` aligned:** Set `Engine` fields (or let `RegisterProtocol` synchronize aliases with
   `config.RegisterRepositoryEngine`) so storage and config capabilities never drift.
3. **Use `LookupProtocolByRepo`:** Request handlers (`get.go`, `put.go`, `delete.go`, `mirror.go`, `native_upload.go`,
   `gpg_upload.go`, `publication_quota.go`, `publication_review.go`, `routes.go`) must invoke hooks from
   `LookupProtocolByRepo(repo)` rather than switching on format strings.
4. **Add cleanup & route hooks where needed:** Populate `MountAPIRoutes`, `MountPublicRoutes`, `OnSettingsSaved`, and
   `CleanupMetadata` on the `Protocol` struct so router setup (`internal/app/router.go`) and repository deletion
   automatically pick them up.
5. **Preserve storage invariants:** Keep remote/network I/O outside transaction locks and ensure staged writes/deletes
   remain atomic.

## Verification

```pwsh
go test -count=1 -p 1 ./internal/service/storage/... ./internal/service/maven/... ./internal/service/upload/... ./internal/service/settings/... ./internal/app/...
go vet ./...
```
