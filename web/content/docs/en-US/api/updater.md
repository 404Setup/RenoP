---
title: In-Place Updater API
order: 13
category: API Reference
description: Checking updates, channel switching, and applying updates
---

# In-Place Updater API

Online packages must originate from the official RenoP update host or GitHub release path, using canonical HTTPS URLs
and trusted redirects. Every RenoP executable carries an embedded Android APK Signature Scheme v2-style signing block
at the end of the binary. Both startup and updates validate that embedded signature directly against the executable
bytes; detached `.br.sig` sidecars and manual unverified-update bypasses are no longer used.

Updater mutations require a manager session or an API token with `admin:updates`. Failures return JSON and the stable
`X-Renop-Error-Code` header so clients can localize messages without displaying internal filesystem or network errors.
Successful status and mutation responses are binary protobuf `UpdateState` (`application/x-protobuf`). Use
`proto/api/v1/api.proto` from the deployed release.

## Read updater state

`GET /api/updater/status` returns protobuf `UpdateState`. The status is one of `idle`, `checking`, `available`,
`downloading`, `ready_to_restart`, `restarting`, `disabled`, or `error`. While an online installation is running, poll
this endpoint for progress. In containers, status remains readable, but updater mutations return `409` with
`container_managed`; replace the container through its runtime instead.

## Check the configured channel

`POST /api/updater/check?channel=release|nightly` returns binary `UpdateState`. The optional query overrides the current
channel for this request. The result includes version, download URL, package size, estimated disk space, release date,
release notes, commit SHA, and update availability. SHA-256 is validated internally; it is not a field in `UpdateState`.

## Start an online installation

`POST /api/updater/install` starts bounded background download, SHA-256 package verification, Brotli/ZIP extraction,
OS/architecture validation, and embedded signature verification (extracting the signature block from the candidate
executable, verifying that its signing certificate chain matches the running executable, and validating format,
certificate expiration, signature, and chunked payload digest). A successful response is a binary `UpdateState` snapshot;
it does not restart the process automatically.

## Install an offline package

`POST /api/updater/upload` accepts multipart field `file` or `package` containing a raw `.br` release package or legacy
`.zip` package. Large packages should use the chunked upload API with `purpose=updater`; complete the upload through
`POST /api/upload/chunked/{upload_id}/complete`.

Offline packages follow the exact same extraction, OS/architecture, signer consistency, and embedded signature checks as
online updates. Missing, invalid, expired, or mismatched executable signatures are rejected with `400` and
`signature_verification_failed`, and the staged temporary executable is removed.

## Restart

`POST /api/updater/restart` re-verifies the prepared executable against the running executable's signing certificate,
applies it when valid, and restarts RenoP. If verification fails, the pending binary is removed and the restart is
refused. The connection may close before the binary `UpdateState` with `status: "restarting"` reaches the client.

## Stable error codes

Updater failures may return `forbidden`, `insufficient_space`, `missing_file`, `install_busy`, `invalid_package`,
`incompatible_binary`, `signature_verification_failed`, `package_too_large`, `package_processing_failed`,
`check_failed`, `notification_failed`, `restart_failed`, or `container_managed` in `X-Renop-Error-Code`.
