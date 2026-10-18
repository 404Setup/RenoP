/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package apksign

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/MoeForge/moego/base64"
)

// GenerateSelfSignedCert generates a new keypair and self-signed X.509 code-signing certificate.
// Supported algorithms: "ecdsa" (P-256), "ed25519", "rsa" (2048-bit).
func GenerateSelfSignedCert(alg, commonName string, validFrom time.Time, validFor time.Duration) (crypto.Signer, *x509.Certificate, []byte, []byte, error) {
	if validFor <= 0 {
		return nil, nil, nil, nil, errors.New("certificate validity duration must be positive")
	}
	if strings.TrimSpace(commonName) == "" {
		commonName = "RenoP Code Signing"
	}

	var priv crypto.Signer
	var err error
	switch strings.ToLower(strings.TrimSpace(alg)) {
	case "", "ecdsa", "p256":
		priv, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case "p384":
		priv, err = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	case "ed25519":
		_, priv, err = ed25519.GenerateKey(rand.Reader)
	case "rsa":
		priv, err = rsa.GenerateKey(rand.Reader, 2048)
	default:
		return nil, nil, nil, nil, fmt.Errorf("unsupported key algorithm %q (want ecdsa, ed25519, or rsa)", alg)
	}
	if err != nil {
		return nil, nil, nil, nil, err
	}

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if serial.Sign() == 0 {
		serial = big.NewInt(1)
	}

	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:   commonName,
			Organization: []string{"RenoP"},
		},
		NotBefore:             validFrom.UTC(),
		NotAfter:              validFrom.UTC().Add(validFor),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning},
		BasicConstraintsValid: true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, priv.Public(), priv)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, nil, nil, nil, err
	}

	keyPEM, err := EncodePrivateKeyPEM(priv)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	certPEM := EncodeCertificatesPEM([]*x509.Certificate{cert})
	return priv, cert, keyPEM, certPEM, nil
}

// EncodePrivateKeyPEM encodes a private signing key as a PKCS#8 PEM block.
func EncodePrivateKeyPEM(priv crypto.Signer) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil
}

// EncodeCertificatesPEM encodes one or more X.509 certificates as PEM blocks.
func EncodeCertificatesPEM(certs []*x509.Certificate) []byte {
	var out bytes.Buffer
	for _, cert := range certs {
		if cert == nil {
			continue
		}
		_ = pem.Encode(&out, &pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
	}
	return out.Bytes()
}

func maybeDecodeBase64PEM(data []byte) []byte {
	trimmed := bytes.TrimSpace(data)
	if bytes.Contains(trimmed, []byte("-----BEGIN ")) {
		return trimmed
	}
	if decoded, err := base64.StdEncoding.DecodeString(string(trimmed)); err == nil && len(decoded) > 0 {
		return decoded
	}
	return trimmed
}

// ParsePrivateKeyPEM parses a PKCS#8, PKCS#1, or SEC 1 EC private key from PEM (or base64-encoded PEM).
func ParsePrivateKeyPEM(data []byte) (crypto.Signer, error) {
	raw := maybeDecodeBase64PEM(data)
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("signing key must be a PEM-encoded private key")
	}

	var parsed any
	var err error
	switch block.Type {
	case "PRIVATE KEY":
		parsed, err = x509.ParsePKCS8PrivateKey(block.Bytes)
	case "EC PRIVATE KEY":
		parsed, err = x509.ParseECPrivateKey(block.Bytes)
	case "RSA PRIVATE KEY":
		parsed, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	default:
		return nil, fmt.Errorf("unsupported private key PEM block type %q", block.Type)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}
	signer, ok := parsed.(crypto.Signer)
	if !ok {
		return nil, errors.New("parsed key does not implement crypto.Signer")
	}
	if _, err := selectAlgorithmForSigner(signer); err != nil {
		return nil, err
	}
	return signer, nil
}

// ParseCertificatesPEM parses one or more X.509 certificates from PEM (or base64-encoded PEM).
func ParseCertificatesPEM(data []byte) ([]*x509.Certificate, error) {
	raw := maybeDecodeBase64PEM(data)
	var certs []*x509.Certificate
	for len(raw) > 0 {
		var block *pem.Block
		block, raw = pem.Decode(raw)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("invalid X.509 certificate: %w", err)
		}
		certs = append(certs, cert)
	}
	if len(certs) == 0 {
		return nil, errors.New("no X.509 CERTIFICATE PEM blocks found")
	}
	return certs, nil
}
