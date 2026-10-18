# internal/config AGENTS.md

Configuration models and capability descriptors for RenoP repositories, upstream mirrors, and server subsystems.

## Repository Engine Registry (`repository_engine.go`)

Repository protocol capabilities live in the pure metadata catalog in [`repository_engine.go`](repository_engine.go),
independent of HTTP handlers and storage drivers:

- **Descriptor type:** `RepositoryEngine` (`ID`, `Protocol`, `Aliases`, plus boolean capability flags such as
  `PublicationReview`, `Redeployment`, `AlwaysAllowRedeployment`, `DisableDownloadStats`, `GPG`, `PNPR`, `Signature`,
  `ArtifactTemplate`, `ClearMirrorArtifactURL`, `PreservesMavenRestore`, `DisableMirrors`, `GitMirror`, `DirectUpload`,
  `NativeFileLayout`, `ManagedNative`, and `ValidateArtifactTemplate`).
- **Built-in registration:** `registerBuiltinRepositoryEngines()` registers all first-party engines during `init()`. Use
  `nativeFileEngine(...)` when adding a managed native format.
- **Public helpers:** `RegisterRepositoryEngine`, `LookupRepositoryEngine`, `ListRepositoryEngines`,
  `RepositoryEngine.AllowsMirrors()`, `RepositoryEngine.DefaultDownloadStatistics()`, and `(*Repository).Engine()`.

## How to Register or Modify a Repository Engine

1. **Add or adjust format constants & capabilities** in [`repository.go`](repository.go) and
   `registerBuiltinRepositoryEngines()` in [`repository_engine.go`](repository_engine.go).
2. **Drive config rules via engine flags:** Do not add hardcoded `switch repo.Format` or `if format == ...` branches
   in [`repository.go`](repository.go) or [`mirror.go`](mirror.go). Add an explicit capability flag or validator hook on
   `RepositoryEngine` (for example `ValidateArtifactTemplate` or `AlwaysAllowRedeployment`) and read it through
   `r.Engine()` or `LookupRepositoryEngine(...)`.
3. **Sync downstream layers:** When adding a new format ID, alias, or capability flag, also register the corresponding
   runtime hooks in [`internal/service/storage/AGENTS.md`](../service/storage/AGENTS.md), API handlers in [
   `internal/api/AGENTS.md`](../api/AGENTS.md), and frontend plugin descriptors in [
   `packages/renop-html/js/repository-engines/AGENTS.md`](../../packages/renop-html/js/repository-engines/AGENTS.md).

## Verification

```pwsh
go test -count=1 -p 1 ./internal/config/... ./internal/service/statistics/...
go vet ./...
```
