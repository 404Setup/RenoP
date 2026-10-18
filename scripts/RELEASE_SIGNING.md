# Executable signing

RenoP uses an Android APK Signature Scheme v2-style signing block embedded directly at the end of
each compiled executable (`renop` / `renop.exe`). No detached `.br.sig` sidecar, `renop-signature.pb`
archive entry, or remote `key-status.pb` service is used.

## Tooling

Build or run the pure-Go signing tool in `cmd/renop-sign` (powered by `pkg/apksign`):

```powershell
# Generate a private key and self-signed X.509 code-signing certificate
go run ./cmd/renop-sign keygen -key signing.key.pem -cert signing.cert.pem -alg ecdsa -days 3650

# Sign an executable (in place or to -out)
go run ./cmd/renop-sign sign -in renop.exe -key signing.key.pem -cert signing.cert.pem

# Verify a signed executable (optionally checking an expected certificate)
go run ./cmd/renop-sign verify -in renop.exe -cert signing.cert.pem

# Inspect or export the embedded signing certificate
go run ./cmd/renop-sign info -in renop.exe -out-cert extracted.cert.pem

# Verify that a candidate update binary matches the current executable's signer
go run ./cmd/renop-sign compare -current renop-v1.exe -candidate renop-v2.exe
```

Supported key algorithms are `ecdsa` (P-256), `p384` (P-384), `ed25519`, and `rsa` (2048-bit,
RSA-PSS-SHA256).

## GitHub Actions configuration

Store the PKCS#8 private key PEM (or base64-encoded PEM) in the Actions secret `RENOP_SIGNING_KEY`
and the corresponding X.509 certificate PEM in the repository variable `RENOP_SIGNING_CERT`.
The workflow signs each compiled binary before Brotli compression, and assembly/validation
decompresses each `.br` package to verify its embedded signature and certificate match.

## Runtime verification flows

### Startup

1. Program starts (`app.Run`).
2. Checks whether the running executable contains an embedded APK Signing Block (`APK Sig Block 42`).
3. Verifies block format, strict parseability, X.509 certificate chain and validity window (not
   expired and not before `NotBefore`), signature over `signed_data`, and 1 MiB chunked payload
   digest.
4. Verification failure forces immediate exit with status code 1.
5. Verification success continues startup.

### Online and offline updates

1. Extracts the executable from the `.br` or `.zip` update package and validates OS/architecture
   consistency.
2. Extracts the embedded signing block from the candidate executable.
3. Confirms the candidate signing certificate chain matches the currently running executable.
4. Verifies the candidate executable against its extracted signature (format, parseability,
   certificate expiry, signature, and chunked payload digest).
5. Success allows installation/restart; failure deletes the temporary binary and refuses to apply
   or start it.
