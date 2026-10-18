# Security Policy

## Supported Versions

Security fixes are applied to the latest stable release and the `main` branch. We do not maintain separate backport
branches for older major or minor releases. Operators running self-hosted RenoP instances should upgrade to the current
release.

| Version               | Supported |
|-----------------------|-----------|
| Latest stable release | Yes       |
| `main` (nightly)      | Yes       |
| Older releases        | No        |

## Reporting a Vulnerability

**Do not report security vulnerabilities in public GitHub issues, discussions, or pull requests.**

Report suspected vulnerabilities privately
through [GitHub Security Advisories](https://github.com/404Setup/RenoP/security/advisories/new).

To help us reproduce and triage the issue quickly, include:

- The affected RenoP version or commit hash.
- The component, package protocol (Maven, Cargo, npm, Docker/OCI, Conan, Conda, APK, apt, rpm, generic files),
  authentication flow, or database backend involved.
- Any required non-default configuration (for example, specific repository permissions, proxy settings, or OAuth
  providers).
- Minimal, step-by-step reproduction instructions, a proof-of-concept request/script, and the actual vs. expected
  behavior.
- A brief assessment of the practical impact (what an attacker can read, modify, or bypass, and what privileges they
  need beforehand).

### Report Quality Requirements

- Verify the vulnerability against a real RenoP build before submitting.
- Do not submit raw output from automated vulnerability scanners or unverified, AI-generated security reports without a
  working proof of concept. Reports lacking a concrete, reproducible exploit path will be closed as invalid.

## Out of Scope

The following are generally considered deployment or operator configuration issues rather than vulnerabilities in RenoP:

- Instances exposed to the internet without TLS, reverse-proxy rate limiting, or the hardening steps in
  the [production checklist](https://renop.pkg.one/docs/deployment/production-checklist).
- Behavior specific to `--demo` or `--demo-temp` modes, which are explicitly designed for non-production demonstration
  environments.
- Denial of service requiring sustained high-volume traffic from already-authenticated administrative or publishing
  accounts within their configured quotas.
- Missing HTTP headers or scanner warnings that do not lead to a demonstrable exploit given RenoP's Content Security
  Policy, binary protobuf control transport, and origin checks.

## Disclosure Process

1. **Acknowledgment:** We review private advisory submissions and aim to confirm receipt within 5 business days.
2. **Triage and Remediation:** Once reproduced, we develop and verify a fix privately. We may ask follow-up questions in
   the advisory thread if reproduction depends on specific environment details.
3. **Release and Advisory:** After a patched release is published, we publish the security advisory and credit the
   reporter (unless anonymity is requested). Please allow time for a fix to be released before disclosing details
   publicly.
