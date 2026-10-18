/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Command renop-sign is a pure-Go tool for generating code-signing certificates,
// signing RenoP executables using an Android APK v2-style signing block,
// extracting signature metadata, and verifying executable signatures.
package main

import (
	"crypto/subtle"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"renop/pkg/apksign"

	"github.com/goccy/go-json"
)

type signatureSummary struct {
	PayloadSize int64    `json:"payload_size"`
	BlockSize   uint64   `json:"block_size"`
	Subject     string   `json:"subject"`
	Issuer      string   `json:"issuer"`
	Serial      string   `json:"serial"`
	Fingerprint string   `json:"sha256_fingerprint"`
	NotBefore   string   `json:"not_before"`
	NotAfter    string   `json:"not_after"`
	Algorithms  []string `json:"algorithms"`
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return usageError()
	}
	switch args[0] {
	case "keygen":
		return runKeygen(args[1:])
	case "sign":
		return runSign(args[1:])
	case "verify":
		return runVerify(args[1:])
	case "info", "extract":
		return runInfo(args[1:])
	case "compare":
		return runCompare(args[1:])
	case "strip":
		return runStrip(args[1:])
	case "-h", "--help", "help":
		fmt.Println(usageText())
		return nil
	default:
		return fmt.Errorf("unknown command %q\n\n%s", args[0], usageText())
	}
}

func usageText() string {
	return `Usage: renop-sign <command> [options]

Commands:
  keygen   Generate a private key and self-signed X.509 code-signing certificate
  sign     Embed an APK v2-style signature block into an executable
  verify   Verify an executable's embedded signature block and certificate validity
  info     Inspect or export the embedded signing certificate from an executable
  compare  Verify that two signed executables share the same signing certificate
  strip    Remove an embedded signing block from an executable`
}

func usageError() error {
	return errors.New(usageText())
}

func runKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	keyOut := fs.String("key", "", "Output path for private key PEM")
	certOut := fs.String("cert", "", "Output path for X.509 certificate PEM")
	alg := fs.String("alg", "ecdsa", "Key algorithm (ecdsa, p384, ed25519, rsa)")
	cn := fs.String("cn", "RenoP Code Signing", "Certificate Common Name")
	days := fs.Int("days", 3650, "Certificate validity duration in days")
	force := fs.Bool("force", false, "Overwrite existing output files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*keyOut) == "" || strings.TrimSpace(*certOut) == "" {
		return errors.New("keygen requires -key and -cert")
	}
	if *days <= 0 {
		return errors.New("-days must be positive")
	}
	if !*force {
		for _, p := range []string{*keyOut, *certOut} {
			if _, err := os.Stat(p); err == nil {
				return fmt.Errorf("refusing to overwrite existing file %s (pass -force)", p)
			}
		}
	}

	_, cert, keyPEM, certPEM, err := apksign.GenerateSelfSignedCert(*alg, *cn, time.Now().UTC().Add(-time.Minute), time.Duration(*days)*24*time.Hour)
	if err != nil {
		return err
	}
	if err := writePEMFile(*keyOut, keyPEM, 0o600); err != nil {
		return err
	}
	if err := writePEMFile(*certOut, certPEM, 0o644); err != nil {
		return err
	}
	fmt.Printf("Generated %s signing certificate:\n  Key:  %s\n  Cert: %s\n  Subject: %s\n  Valid: %s .. %s\n",
		strings.ToLower(*alg), *keyOut, *certOut, cert.Subject.CommonName,
		cert.NotBefore.UTC().Format(time.RFC3339), cert.NotAfter.UTC().Format(time.RFC3339))
	return nil
}

func runSign(args []string) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	inPath := fs.String("in", "", "Input executable path")
	outPath := fs.String("out", "", "Output signed executable path (defaults to in-place)")
	keyPath := fs.String("key", "", "Private key PEM file (or set RENOP_SIGNING_KEY)")
	certPath := fs.String("cert", "", "Certificate PEM file (or set RENOP_SIGNING_CERT)")
	force := fs.Bool("force", false, "Re-sign if input already has a signing block")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*inPath) == "" {
		return errors.New("sign requires -in")
	}

	keyBytes, err := loadSecretOrFile("RENOP_SIGNING_KEY", *keyPath)
	if err != nil {
		return fmt.Errorf("load signing key: %w", err)
	}
	certBytes, err := loadSecretOrFile("RENOP_SIGNING_CERT", *certPath)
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

	target := *outPath
	if strings.TrimSpace(target) == "" {
		target = *inPath
	}
	if err := apksign.SignFile(*inPath, target, priv, certs, *force); err != nil {
		return err
	}
	info, err := apksign.VerifyFile(target, now)
	if err != nil {
		return fmt.Errorf("post-sign verification failed: %w", err)
	}
	fmt.Printf("Signed %s (fingerprint=%s, payload=%d bytes)\n", target, info.CertificateFingerprint(), info.PayloadSize)
	return nil
}

func runVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	inPath := fs.String("in", "", "Signed executable path")
	certPath := fs.String("cert", "", "Optional expected X.509 certificate PEM")
	asJSON := fs.Bool("json", false, "Emit verification summary as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	target := strings.TrimSpace(*inPath)
	if target == "" && fs.NArg() == 1 {
		target = fs.Arg(0)
	}
	if target == "" {
		return errors.New("verify requires -in <path>")
	}

	info, err := apksign.VerifyFile(target, time.Now())
	if err != nil {
		return err
	}
	if strings.TrimSpace(*certPath) != "" {
		certBytes, err := os.ReadFile(*certPath)
		if err != nil {
			return fmt.Errorf("read expected certificate: %w", err)
		}
		expectedCerts, err := apksign.ParseCertificatesPEM(certBytes)
		if err != nil {
			return err
		}
		if err := compareCertChain(expectedCerts, info.Signers[0].RawCertificates); err != nil {
			return err
		}
	}

	return printSummary(info, *asJSON)
}

func runInfo(args []string) error {
	fs := flag.NewFlagSet("info", flag.ContinueOnError)
	inPath := fs.String("in", "", "Signed executable path")
	outCert := fs.String("out-cert", "", "Optional path to write extracted certificate PEM")
	asJSON := fs.Bool("json", false, "Emit summary as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	target := strings.TrimSpace(*inPath)
	if target == "" && fs.NArg() == 1 {
		target = fs.Arg(0)
	}
	if target == "" {
		return errors.New("info requires -in <path>")
	}
	info, err := apksign.ExtractFromFile(target)
	if err != nil {
		return err
	}
	if strings.TrimSpace(*outCert) != "" {
		certPEM := apksign.EncodeCertificatesPEM(info.Signers[0].Certificates)
		if err := writePEMFile(*outCert, certPEM, 0o644); err != nil {
			return err
		}
	}
	return printSummary(info, *asJSON)
}

func runCompare(args []string) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	currentPath := fs.String("current", "", "Current signed executable path")
	candidatePath := fs.String("candidate", "", "Candidate signed executable path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*currentPath) == "" || strings.TrimSpace(*candidatePath) == "" {
		return errors.New("compare requires -current and -candidate")
	}
	info, err := apksign.VerifyUpdateFile(*currentPath, *candidatePath, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("Signatures match and candidate is valid (fingerprint=%s)\n", info.CertificateFingerprint())
	return nil
}

func runStrip(args []string) error {
	fs := flag.NewFlagSet("strip", flag.ContinueOnError)
	inPath := fs.String("in", "", "Signed executable path")
	outPath := fs.String("out", "", "Output unsigned executable path (defaults to in-place)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*inPath) == "" {
		return errors.New("strip requires -in")
	}
	return apksign.StripSignature(*inPath, *outPath)
}

func compareCertChain(expected []*x509.Certificate, actualDER [][]byte) error {
	if len(expected) == 0 || len(expected) != len(actualDER) {
		return apksign.ErrSignatureMismatch
	}
	for i := range expected {
		if len(expected[i].Raw) != len(actualDER[i]) || subtle.ConstantTimeCompare(expected[i].Raw, actualDER[i]) != 1 {
			return apksign.ErrSignatureMismatch
		}
	}
	return nil
}

func buildSummary(info *apksign.SignatureInfo) signatureSummary {
	cert := info.PrimaryCertificate()
	algs := make([]string, 0, len(info.Signers[0].Signatures))
	for _, sig := range info.Signers[0].Signatures {
		algs = append(algs, apksign.AlgorithmName(sig.Algorithm))
	}
	return signatureSummary{
		PayloadSize: info.PayloadSize,
		BlockSize:   info.BlockSize,
		Subject:     cert.Subject.String(),
		Issuer:      cert.Issuer.String(),
		Serial:      cert.SerialNumber.Text(16),
		Fingerprint: info.CertificateFingerprint(),
		NotBefore:   cert.NotBefore.UTC().Format(time.RFC3339),
		NotAfter:    cert.NotAfter.UTC().Format(time.RFC3339),
		Algorithms:  algs,
	}
}

func printSummary(info *apksign.SignatureInfo, asJSON bool) error {
	summary := buildSummary(info)
	if asJSON {
		data, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(data))
		return nil
	}
	fmt.Printf("Valid signature:\n  Subject:     %s\n  Issuer:      %s\n  Serial:      %s\n  Fingerprint: %s\n  Valid From:  %s\n  Valid Until: %s\n  Algorithms:  %s\n  Payload:     %d bytes\n  Block Size:  %d bytes\n",
		summary.Subject, summary.Issuer, summary.Serial, summary.Fingerprint,
		summary.NotBefore, summary.NotAfter, strings.Join(summary.Algorithms, ", "),
		summary.PayloadSize, summary.BlockSize)
	return nil
}

func loadSecretOrFile(envName, path string) ([]byte, error) {
	if trimmed := strings.TrimSpace(path); trimmed != "" {
		return os.ReadFile(trimmed)
	}
	if env := strings.TrimSpace(os.Getenv(envName)); env != "" {
		return []byte(env), nil
	}
	return nil, fmt.Errorf("specify a file path or set %s", envName)
}

func writePEMFile(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, perm)
}
