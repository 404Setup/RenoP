/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package main

import (
	"crypto/subtle"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"renop/pkg/apksign"

	"github.com/molecule-man/go-brrr"
)

const maxSignedExecutableBytes int64 = 512 << 20

func loadSigningSecret(envName, filePath string) ([]byte, error) {
	if trimmed := strings.TrimSpace(filePath); trimmed != "" {
		return os.ReadFile(trimmed)
	}
	if env := strings.TrimSpace(os.Getenv(envName)); env != "" {
		return []byte(env), nil
	}
	return nil, fmt.Errorf("specify a file path or set %s", envName)
}

func runSignRelease(arguments []string) error {
	flags := flag.NewFlagSet("sign-release", flag.ContinueOnError)
	executable := flags.String("executable", "", "Compiled executable to sign with an embedded APK v2 block")
	output := flags.String("output", "", "Optional output path (defaults to signing -executable in place)")
	keyFile := flags.String("key-file", "", "Optional path to signing private key PEM (or set RENOP_SIGNING_KEY)")
	certFile := flags.String("cert-file", "", "Optional path to signing X.509 certificate PEM (or set RENOP_SIGNING_CERT)")
	force := flags.Bool("force", false, "Replace an existing embedded signature block")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if strings.TrimSpace(*executable) == "" {
		return errors.New("sign-release requires -executable")
	}

	keyBytes, err := loadSigningSecret("RENOP_SIGNING_KEY", *keyFile)
	if err != nil {
		return fmt.Errorf("load signing key: %w", err)
	}
	certBytes, err := loadSigningSecret("RENOP_SIGNING_CERT", *certFile)
	if err != nil {
		return fmt.Errorf("load signing certificate: %w", err)
	}
	priv, err := apksign.ParsePrivateKeyPEM(keyBytes)
	if err != nil {
		return err
	}
	certs, err := apksign.ParseCertificatesPEM(certBytes)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, cert := range certs {
		if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
			return fmt.Errorf("%w: certificate %q valid [%s, %s]", apksign.ErrSignatureExpired, cert.Subject.CommonName,
				cert.NotBefore.UTC().Format(time.RFC3339), cert.NotAfter.UTC().Format(time.RFC3339))
		}
	}

	target := strings.TrimSpace(*output)
	if target == "" {
		target = *executable
	}
	if err := apksign.SignFile(*executable, target, priv, certs, *force); err != nil {
		return err
	}
	info, err := apksign.VerifyFile(target, now)
	if err != nil {
		return fmt.Errorf("post-sign verification failed: %w", err)
	}
	fmt.Printf("Signed executable %s (fingerprint=%s)\n", target, info.CertificateFingerprint())
	return nil
}

// validateReleaseSignature decompresses a .br release package to bounded temp storage
// and verifies the embedded APK v2 signature on the executable inside it.
func validateReleaseSignature(packagePath, goos, goarch string) error {
	_ = goos
	_ = goarch
	pkgFile, err := os.Open(packagePath)
	if err != nil {
		return fmt.Errorf("open release package: %w", err)
	}
	defer pkgFile.Close()

	reader := brrr.NewReader(pkgFile)
	defer reader.Close()

	tmp, err := os.CreateTemp("", "renop-verify-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()

	written, err := io.Copy(tmp, io.LimitReader(reader, maxSignedExecutableBytes+1))
	if err != nil {
		return fmt.Errorf("decompress release package %s: %w", packagePath, err)
	}
	if written > maxSignedExecutableBytes {
		return fmt.Errorf("release executable exceeds %d bytes", maxSignedExecutableBytes)
	}
	if err := reader.Close(); err != nil {
		return fmt.Errorf("finalize release package %s: %w", packagePath, err)
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	info, err := apksign.VerifyFile(tmpPath, time.Now())
	if err != nil {
		return fmt.Errorf("verify embedded signature for %s: %w", packagePath, err)
	}
	if expectedCertPEM := strings.TrimSpace(os.Getenv("RENOP_SIGNING_CERT")); expectedCertPEM != "" {
		expectedCerts, err := apksign.ParseCertificatesPEM([]byte(expectedCertPEM))
		if err != nil {
			return err
		}
		actualCerts := info.Signers[0].RawCertificates
		if len(expectedCerts) != len(actualCerts) {
			return apksign.ErrSignatureMismatch
		}
		for i := range expectedCerts {
			if len(expectedCerts[i].Raw) != len(actualCerts[i]) || subtle.ConstantTimeCompare(expectedCerts[i].Raw, actualCerts[i]) != 1 {
				return apksign.ErrSignatureMismatch
			}
		}
	}
	return nil
}
