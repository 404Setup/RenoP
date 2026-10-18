---
title: Storage & Upload API
order: 10
category: API Reference
description: Direct repository operations and bounded resumable uploads
---

# Storage & Upload API

Direct storage routes apply to Maven, `files`, and managed native repositories. npm, Cargo, and Docker use their native
protocol APIs.
Every
mutation is checked against API-token scope, repository permission, repository format, and Maven-domain policy.

## Direct repository operations

The canonical path is `/{repo}/{path...}`. Reads support HTTP validators and byte ranges. `HIDDEN` repositories are
unlisted but exact paths remain readable; `PRIVATE` repositories require authorization.

### Download

- **Request**: `GET /{repo}/{path}` or `HEAD /{repo}/{path}`
- Missing local files may be resolved through an enabled mirror and streamed into the configured cache policy.

### Upload

- **Request**: `PUT /{repo}/{path}`
- **Auth**: API token with `repository:publish`, plus current write/domain permission; Basic does not accept account
  passwords.
- Maven accepts only valid coordinates and metadata under a verified domain. `files` accepts sanitized arbitrary paths
  and supports replacement.

### Delete

- **Request**: `DELETE /{repo}/{path}`
- **Auth**: API token with `repository:delete` or another allowed credential, plus current delete permission.

## Chunked resumable uploads

Chunked uploads use protobuf metadata and raw binary parts. The server owns the final destination, bounds part size and
session count, and deletes abandoned temporary files.

### Initialize

- **Path**: `POST /api/upload/chunked/`
- **Content-Type**: `application/x-protobuf` with binary `ChunkedUploadInitRequest`; JSON is not accepted.
- `purpose` is `storage` or `updater`. Storage `path` includes the repository name.

The following example shows decoded fields, not a JSON request. Success returns binary `ChunkedUploadInitResponse`
with `upload_id`, `chunk_size`, `chunk_count`, and `purpose`.

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### Upload a part

- **Path**: `PUT /api/upload/chunked/{upload_id}/{index}`
- **Content-Type**: `application/octet-stream`.
- Parts may run concurrently. Retrying an already accepted index is idempotent; a part with the wrong length is
  rejected.

### Complete or abort

- **Complete**: `POST /api/upload/chunked/{upload_id}/complete`
- **Abort**: `DELETE /api/upload/chunked/{upload_id}`
- Completion is single-winner. It verifies every part, rechecks authorization, and commits through the repository gate.

Success returns binary `ChunkedUploadCompleteResponse`; the following example shows decoded fields. Abort returns
`204 No Content`.

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

When Maven requires GPG, completion may return `202 Accepted` with a `release_id` while publication remains quarantined.
For `purpose=updater`, a verified candidate returns `ready_to_restart` without a repository path. Missing, invalid,
expired, or mismatched executable signatures return `400` with `signature_verification_failed` and reject the
candidate; inspect status via `GET /api/updater/status` and see [the updater API](./updater.md).

## Managed native resource API

These JSON endpoints manage APK, apt, Conan, Conda/Conda native, and rpm/yum publishing resources. Mutations require a
browser cookie session. Package clients still upload to their native paths, with repository token scopes intersected
with live resource permissions.

| Operation | Endpoint                                                                | Purpose                                                                                         |
|-----------|-------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------|
| `GET`     | `/api/native/repositories/{repo}/resources`                             | List resources; `name` selects details, with `limit` 1–100 and `offset` up to 10000.            |
| `POST`    | `/api/native/repositories/{repo}/resources`                             | Reserve a hosted resource with `{"name":"example"}`; requires repository publishing permission. |
| `PUT`     | `/api/native/repositories/{repo}/resources`                             | Update `name`, `description`, and public `signing_key`; requires L3.                            |
| `DELETE`  | `/api/native/repositories/{repo}/resources`                             | Release an empty resource identified by `name`; requires L4 and no pending reviews.             |
| `PUT`     | `/api/native/repositories/{repo}/resources/members`                     | Set `name`, `username`, and `level` (0–4, or -1 to remove); preserves the last L4 owner.        |
| `GET`     | `/api/native/repositories/{repo}/resources/key?name={name}`             | Download the publisher public key; unpublished-resource visibility still applies.               |
| `GET`     | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | Search at most eight visible usernames for the L3 permission editor.                            |

`new_packages` reviews the first publication, and `every_version` reviews each version. `202` means files remain hidden
pending signature completion or review; a review supplies `X-RenoP-Review-ID`. Native package filenames must match their
metadata. Generated indexes cannot be uploaded. APK and RPM require valid native signatures against the configured
public key. Conan requires the signing manifest generated by `scripts/conan/sign.py`. APT signs repository indexes;
Conda does not require extra detached signatures. See [repository configuration](/docs/configuration/repositories).

APT uploads validate the complete control and payload TAR streams, compression trailers and ar member boundaries.
Control archives retain a 64 MiB decoded budget, 4,096 entries and a 1 MiB control-file limit. Payloads have an 8 GiB
decoded budget and 100,000 entries; valid additional ar members after the payload remain supported.
Conda legacy bzip2 TARs are checked to EOF. A `.conda` container requires format-2 `metadata.json`, one information TAR
and one payload TAR; all ZIP members are read with checksum verification. Containers allow at most 16 flat members
and 8 GiB of member bytes. Information TARs allow 64 MiB and 4,096 entries; payload and legacy TARs allow 8 GiB and
100,000 entries. APK retains its independent signature/control gzip TAR fragments, while the final payload must be a
complete TAR with a valid gzip trailer. APK control fragments retain 64 MiB/4,096-entry limits; its payload allows
8 GiB/100,000 entries. Archive tails may contain zero padding, not hidden concatenated TARs. These checks precede
publication and do not replace native signature verification.

RPM admission reads the entire bounded CPIO payload, not only its metadata headers. It supports `070701`, `070702` and
`07070X`,
including stripped-file indexes and hard links, and verifies CPIO checksums and the required `TRAILER!!!` or stripped
terminator.
Plain, gzip, bzip2, XZ, legacy LZMA and Zstandard payloads have an 8 GiB decoded limit and at most `100000` entries;
decoder dictionaries are limited to 64 MiB.
Only zero padding may follow archive termination. Legacy LZMA has no checksum; format checks do not replace native
signature and raw-payload digest verification.
