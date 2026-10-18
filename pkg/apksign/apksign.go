/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package apksign implements Android APK Signature Scheme v2-style embedded
// binary signing and verification for RenoP executables.
package apksign

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"renop/pkg/hex"
	"time"
)

const (
	// Magic is the 16-byte APK Signing Block trailer magic.
	Magic = "APK Sig Block 42"

	// BlockIDSchemeV2 identifies the APK Signature Scheme v2 block inside the signing block.
	BlockIDSchemeV2 uint32 = 0x7109871a

	// MaxSigningBlockSize caps the embedded signing block at 1 MiB.
	MaxSigningBlockSize = 1 << 20

	// ContentChunkSize is the 1 MiB chunk size used for Android APK v2 chunked digests.
	ContentChunkSize = 1 << 20

	// footerSize is uint64(blockSize) + 16-byte Magic.
	footerSize = 8 + len(Magic)

	// Signature algorithm identifiers following Android APK Signature Scheme v2.
	AlgRSAPSSSHA256 uint32 = 0x0103
	AlgRSAPSSSHA512 uint32 = 0x0104
	AlgECDSASHA256  uint32 = 0x0201
	AlgECDSASHA512  uint32 = 0x0202
	AlgEd25519      uint32 = 0x0301
)

var (
	// ErrVerification is the base error for all signature verification failures.
	ErrVerification = errors.New("executable signature verification failed")
	// ErrNotSigned indicates that the binary does not carry an APK Signing Block.
	ErrNotSigned = fmt.Errorf("%w: binary is not signed", ErrVerification)
	// ErrInvalidSignature indicates malformed structure, unparseable data, or cryptographic mismatch.
	ErrInvalidSignature = fmt.Errorf("%w: invalid or corrupted signature", ErrVerification)
	// ErrSignatureExpired indicates that a signing certificate is expired or not yet valid.
	ErrSignatureExpired = fmt.Errorf("%w: signing certificate is expired or not yet valid", ErrVerification)
	// ErrSignatureMismatch indicates that a candidate binary uses a different signing certificate.
	ErrSignatureMismatch = fmt.Errorf("%w: signing certificate does not match current executable", ErrVerification)
)

// DigestEntry stores a content digest algorithm identifier and digest bytes.
type DigestEntry struct {
	Algorithm uint32
	Digest    []byte
}

// SignatureEntry stores a signature algorithm identifier and signature bytes.
type SignatureEntry struct {
	Algorithm uint32
	Signature []byte
}

// AttributeEntry stores an optional additional attribute from SignedData.
type AttributeEntry struct {
	ID    uint32
	Value []byte
}

// SignerInfo represents one parsed APK v2 signer entry.
type SignerInfo struct {
	RawSignedData   []byte
	Digests         []DigestEntry
	RawCertificates [][]byte
	Certificates    []*x509.Certificate
	Attributes      []AttributeEntry
	Signatures      []SignatureEntry
	RawPublicKey    []byte
	PublicKey       crypto.PublicKey
}

// SignatureInfo describes the extracted APK Signing Block of a binary.
type SignatureInfo struct {
	PayloadSize int64
	BlockSize   uint64
	Signers     []SignerInfo
}

// PrimaryCertificate returns the first signer's leaf X.509 certificate, or nil.
func (s *SignatureInfo) PrimaryCertificate() *x509.Certificate {
	if s == nil || len(s.Signers) == 0 || len(s.Signers[0].Certificates) == 0 {
		return nil
	}
	return s.Signers[0].Certificates[0]
}

// CertificateFingerprint returns the lowercase SHA-256 hex digest of the primary certificate DER.
func (s *SignatureInfo) CertificateFingerprint() string {
	cert := s.PrimaryCertificate()
	if cert == nil {
		return ""
	}
	sum := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(sum[:])
}

// AlgorithmName returns a human-readable name for a supported APK signature algorithm ID.
func AlgorithmName(algID uint32) string {
	switch algID {
	case AlgRSAPSSSHA256:
		return "RSA-PSS-SHA256"
	case AlgRSAPSSSHA512:
		return "RSA-PSS-SHA512"
	case AlgECDSASHA256:
		return "ECDSA-SHA256"
	case AlgECDSASHA512:
		return "ECDSA-SHA512"
	case AlgEd25519:
		return "Ed25519"
	default:
		return fmt.Sprintf("0x%08x", algID)
	}
}

func newContentHash(algID uint32) (hash.Hash, int, error) {
	switch algID {
	case AlgRSAPSSSHA256, AlgECDSASHA256, AlgEd25519:
		return sha256.New(), sha256.Size, nil
	case AlgRSAPSSSHA512, AlgECDSASHA512:
		return sha512.New(), sha512.Size, nil
	default:
		return nil, 0, fmt.Errorf("%w: unsupported algorithm 0x%08x", ErrInvalidSignature, algID)
	}
}

func isSupportedAlgorithm(algID uint32) bool {
	switch algID {
	case AlgRSAPSSSHA256, AlgRSAPSSSHA512, AlgECDSASHA256, AlgECDSASHA512, AlgEd25519:
		return true
	default:
		return false
	}
}

// ComputeChunkedDigest computes the Android APK v2 1 MiB chunked digest over r[0:payloadSize].
func ComputeChunkedDigest(r io.ReaderAt, payloadSize int64, algID uint32) ([]byte, error) {
	if payloadSize < 0 {
		return nil, fmt.Errorf("%w: negative payload size", ErrInvalidSignature)
	}
	chunkHash, digestLen, err := newContentHash(algID)
	if err != nil {
		return nil, err
	}
	topHash, _, _ := newContentHash(algID)

	numChunks64 := int64(0)
	if payloadSize > 0 {
		numChunks64 = (payloadSize + ContentChunkSize - 1) / ContentChunkSize
	}
	if numChunks64 > int64(^uint32(0)) {
		return nil, fmt.Errorf("%w: payload too large for chunked digest", ErrInvalidSignature)
	}

	var topPrefix [5]byte
	topPrefix[0] = 0xa5
	binary.LittleEndian.PutUint32(topPrefix[1:5], uint32(numChunks64))
	topHash.Write(topPrefix[:])

	bufSize := int64(ContentChunkSize)
	if payloadSize < bufSize {
		bufSize = payloadSize
	}
	var buf []byte
	if bufSize > 0 {
		buf = make([]byte, bufSize)
	}
	digestScratch := make([]byte, 0, digestLen)
	var chunkPrefix [5]byte
	chunkPrefix[0] = 0x5a

	for offset := int64(0); offset < payloadSize; {
		n := ContentChunkSize
		if remaining := payloadSize - offset; remaining < int64(n) {
			n = int(remaining)
		}
		readN, err := r.ReadAt(buf[:n], offset)
		if readN != n {
			if err != nil && !errors.Is(err, io.EOF) {
				return nil, err
			}
			return nil, fmt.Errorf("%w: unexpected short read while hashing payload", ErrInvalidSignature)
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		chunkHash.Reset()
		binary.LittleEndian.PutUint32(chunkPrefix[1:5], uint32(n))
		chunkHash.Write(chunkPrefix[:])
		chunkHash.Write(buf[:n])
		digestScratch = chunkHash.Sum(digestScratch[:0])
		topHash.Write(digestScratch)
		offset += int64(n)
	}

	return topHash.Sum(nil), nil
}

// ExtractFromFile extracts and parses the embedded APK Signing Block from path.
func ExtractFromFile(path string) (*SignatureInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	return ExtractFromReader(f, info.Size())
}

// ExtractFromReader extracts and parses the embedded APK Signing Block from r.
func ExtractFromReader(r io.ReaderAt, fileSize int64) (*SignatureInfo, error) {
	if r == nil || fileSize < int64(footerSize) {
		return nil, ErrNotSigned
	}
	var footer [footerSize]byte
	if _, err := r.ReadAt(footer[:], fileSize-int64(footerSize)); err != nil {
		return nil, err
	}
	if string(footer[8:]) != Magic {
		return nil, ErrNotSigned
	}

	blockSize := binary.LittleEndian.Uint64(footer[0:8])
	if blockSize < uint64(footerSize) || blockSize > MaxSigningBlockSize {
		return nil, fmt.Errorf("%w: signing block size out of bounds", ErrInvalidSignature)
	}
	totalBlockSize := blockSize + 8
	if totalBlockSize < blockSize || totalBlockSize > uint64(fileSize) {
		return nil, fmt.Errorf("%w: signing block exceeds file size", ErrInvalidSignature)
	}
	payloadSize := fileSize - int64(totalBlockSize)

	blockBytes := make([]byte, totalBlockSize)
	if _, err := r.ReadAt(blockBytes, payloadSize); err != nil {
		return nil, fmt.Errorf("%w: read signing block: %v", ErrInvalidSignature, err)
	}
	headerSize := binary.LittleEndian.Uint64(blockBytes[0:8])
	if headerSize != blockSize {
		return nil, fmt.Errorf("%w: signing block header/footer size mismatch", ErrInvalidSignature)
	}

	pairsBytes := blockBytes[8 : len(blockBytes)-footerSize]
	v2Block, err := extractV2Pair(pairsBytes)
	if err != nil {
		return nil, err
	}
	signers, err := parseV2Block(v2Block)
	if err != nil {
		return nil, err
	}

	return &SignatureInfo{
		PayloadSize: payloadSize,
		BlockSize:   blockSize,
		Signers:     signers,
	}, nil
}

func extractV2Pair(pairsBytes []byte) ([]byte, error) {
	var v2Block []byte
	seenIDs := make(map[uint32]bool)
	offset := 0
	for offset < len(pairsBytes) {
		if len(pairsBytes)-offset < 12 {
			return nil, fmt.Errorf("%w: truncated signing block pair", ErrInvalidSignature)
		}
		pairLen := binary.LittleEndian.Uint64(pairsBytes[offset : offset+8])
		offset += 8
		if pairLen < 4 || pairLen > uint64(len(pairsBytes)-offset) {
			return nil, fmt.Errorf("%w: invalid signing block pair length", ErrInvalidSignature)
		}
		pairID := binary.LittleEndian.Uint32(pairsBytes[offset : offset+4])
		if seenIDs[pairID] {
			return nil, fmt.Errorf("%w: duplicate signing block pair id 0x%08x", ErrInvalidSignature, pairID)
		}
		seenIDs[pairID] = true
		value := pairsBytes[offset+4 : offset+int(pairLen)]
		offset += int(pairLen)
		if pairID == BlockIDSchemeV2 {
			v2Block = value
		}
	}
	if len(v2Block) == 0 {
		return nil, fmt.Errorf("%w: missing APK Signature Scheme v2 block", ErrInvalidSignature)
	}
	return v2Block, nil
}

func readLenPrefixed(buf []byte, offset *int) ([]byte, error) {
	if *offset+4 > len(buf) {
		return nil, fmt.Errorf("%w: truncated length prefix", ErrInvalidSignature)
	}
	n := binary.LittleEndian.Uint32(buf[*offset : *offset+4])
	*offset += 4
	if uint64(n) > uint64(len(buf)-*offset) {
		return nil, fmt.Errorf("%w: length prefix exceeds container", ErrInvalidSignature)
	}
	out := buf[*offset : *offset+int(n)]
	*offset += int(n)
	return out, nil
}

func parseV2Block(data []byte) ([]SignerInfo, error) {
	offset := 0
	signersSeq, err := readLenPrefixed(data, &offset)
	if err != nil {
		return nil, err
	}
	if offset != len(data) {
		return nil, fmt.Errorf("%w: trailing bytes after signers", ErrInvalidSignature)
	}
	var signers []SignerInfo
	sOff := 0
	for sOff < len(signersSeq) {
		signerBytes, err := readLenPrefixed(signersSeq, &sOff)
		if err != nil {
			return nil, err
		}
		signer, err := parseSigner(signerBytes)
		if err != nil {
			return nil, err
		}
		signers = append(signers, signer)
	}
	if len(signers) == 0 {
		return nil, fmt.Errorf("%w: no signers present", ErrInvalidSignature)
	}
	return signers, nil
}

func parseSigner(data []byte) (SignerInfo, error) {
	offset := 0
	rawSignedData, err := readLenPrefixed(data, &offset)
	if err != nil {
		return SignerInfo{}, err
	}
	signaturesSeq, err := readLenPrefixed(data, &offset)
	if err != nil {
		return SignerInfo{}, err
	}
	rawPublicKey, err := readLenPrefixed(data, &offset)
	if err != nil {
		return SignerInfo{}, err
	}
	if offset != len(data) {
		return SignerInfo{}, fmt.Errorf("%w: trailing bytes in signer", ErrInvalidSignature)
	}

	pubKey, err := x509.ParsePKIXPublicKey(rawPublicKey)
	if err != nil {
		return SignerInfo{}, fmt.Errorf("%w: parse signer public key: %v", ErrInvalidSignature, err)
	}

	digests, rawCerts, certs, attrs, err := parseSignedData(rawSignedData)
	if err != nil {
		return SignerInfo{}, err
	}
	sigs, err := parseSignatures(signaturesSeq)
	if err != nil {
		return SignerInfo{}, err
	}

	return SignerInfo{
		RawSignedData:   rawSignedData,
		Digests:         digests,
		RawCertificates: rawCerts,
		Certificates:    certs,
		Attributes:      attrs,
		Signatures:      sigs,
		RawPublicKey:    rawPublicKey,
		PublicKey:       pubKey,
	}, nil
}

func parseSignedData(data []byte) ([]DigestEntry, [][]byte, []*x509.Certificate, []AttributeEntry, error) {
	offset := 0
	digestsSeq, err := readLenPrefixed(data, &offset)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	certsSeq, err := readLenPrefixed(data, &offset)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	attrsSeq, err := readLenPrefixed(data, &offset)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if offset != len(data) {
		return nil, nil, nil, nil, fmt.Errorf("%w: trailing bytes in signed_data", ErrInvalidSignature)
	}

	var digests []DigestEntry
	dOff := 0
	for dOff < len(digestsSeq) {
		entryBytes, err := readLenPrefixed(digestsSeq, &dOff)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		if len(entryBytes) < 8 {
			return nil, nil, nil, nil, fmt.Errorf("%w: truncated digest entry", ErrInvalidSignature)
		}
		eOff := 4
		algID := binary.LittleEndian.Uint32(entryBytes[0:4])
		digest, err := readLenPrefixed(entryBytes, &eOff)
		if err != nil || eOff != len(entryBytes) || len(digest) == 0 {
			return nil, nil, nil, nil, fmt.Errorf("%w: invalid digest entry", ErrInvalidSignature)
		}
		digests = append(digests, DigestEntry{Algorithm: algID, Digest: digest})
	}
	if len(digests) == 0 {
		return nil, nil, nil, nil, fmt.Errorf("%w: missing digests", ErrInvalidSignature)
	}

	var rawCerts [][]byte
	var certs []*x509.Certificate
	cOff := 0
	for cOff < len(certsSeq) {
		certDER, err := readLenPrefixed(certsSeq, &cOff)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		cert, err := x509.ParseCertificate(certDER)
		if err != nil {
			return nil, nil, nil, nil, fmt.Errorf("%w: parse X.509 certificate: %v", ErrInvalidSignature, err)
		}
		rawCerts = append(rawCerts, certDER)
		certs = append(certs, cert)
	}
	if len(certs) == 0 {
		return nil, nil, nil, nil, fmt.Errorf("%w: missing signing certificate", ErrInvalidSignature)
	}

	var attrs []AttributeEntry
	aOff := 0
	for aOff < len(attrsSeq) {
		entryBytes, err := readLenPrefixed(attrsSeq, &aOff)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		if len(entryBytes) < 4 {
			return nil, nil, nil, nil, fmt.Errorf("%w: invalid attribute entry", ErrInvalidSignature)
		}
		attrID := binary.LittleEndian.Uint32(entryBytes[0:4])
		attrs = append(attrs, AttributeEntry{ID: attrID, Value: entryBytes[4:]})
	}

	return digests, rawCerts, certs, attrs, nil
}

func parseSignatures(data []byte) ([]SignatureEntry, error) {
	var sigs []SignatureEntry
	offset := 0
	for offset < len(data) {
		entryBytes, err := readLenPrefixed(data, &offset)
		if err != nil {
			return nil, err
		}
		if len(entryBytes) < 8 {
			return nil, fmt.Errorf("%w: truncated signature entry", ErrInvalidSignature)
		}
		eOff := 4
		algID := binary.LittleEndian.Uint32(entryBytes[0:4])
		sig, err := readLenPrefixed(entryBytes, &eOff)
		if err != nil || eOff != len(entryBytes) || len(sig) == 0 {
			return nil, fmt.Errorf("%w: invalid signature entry", ErrInvalidSignature)
		}
		sigs = append(sigs, SignatureEntry{Algorithm: algID, Signature: sig})
	}
	if len(sigs) == 0 {
		return nil, fmt.Errorf("%w: missing signatures", ErrInvalidSignature)
	}
	return sigs, nil
}

// VerifyFile verifies that path carries a valid, non-expired APK v2 signature whose
// cryptographic signature and chunked payload hash match the file contents.
func VerifyFile(path string, now time.Time) (*SignatureInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	return VerifyReader(f, info.Size(), now)
}

// VerifyReader verifies an APK v2 signed binary accessible via r.
func VerifyReader(r io.ReaderAt, fileSize int64, now time.Time) (*SignatureInfo, error) {
	sigInfo, err := ExtractFromReader(r, fileSize)
	if err != nil {
		return nil, err
	}
	if err := verifySignatureInfo(sigInfo, r, now, true); err != nil {
		return nil, err
	}
	return sigInfo, nil
}

func verifySignatureInfo(sigInfo *SignatureInfo, r io.ReaderAt, now time.Time, checkExpiry bool) error {
	if sigInfo == nil || len(sigInfo.Signers) == 0 {
		return ErrInvalidSignature
	}
	for i := range sigInfo.Signers {
		if err := verifySigner(&sigInfo.Signers[i], r, sigInfo.PayloadSize, now, checkExpiry); err != nil {
			return err
		}
	}
	return nil
}

func verifySigner(signer *SignerInfo, r io.ReaderAt, payloadSize int64, now time.Time, checkExpiry bool) error {
	if len(signer.Certificates) == 0 {
		return fmt.Errorf("%w: signer has no certificate", ErrInvalidSignature)
	}
	leaf := signer.Certificates[0]
	if !bytes.Equal(signer.RawPublicKey, leaf.RawSubjectPublicKeyInfo) {
		return fmt.Errorf("%w: signer public key does not match certificate", ErrInvalidSignature)
	}
	if err := validateCertificateChain(signer.Certificates, now, checkExpiry); err != nil {
		return err
	}

	digestMap := make(map[uint32][]byte, len(signer.Digests))
	for _, d := range signer.Digests {
		if _, exists := digestMap[d.Algorithm]; exists {
			return fmt.Errorf("%w: duplicate digest for algorithm 0x%08x", ErrInvalidSignature, d.Algorithm)
		}
		digestMap[d.Algorithm] = d.Digest
	}

	verifiedCount := 0
	for _, sig := range signer.Signatures {
		if !isSupportedAlgorithm(sig.Algorithm) {
			continue
		}
		if err := verifySignedDataSignature(leaf.PublicKey, sig.Algorithm, signer.RawSignedData, sig.Signature); err != nil {
			return err
		}
		expectedDigest, ok := digestMap[sig.Algorithm]
		if !ok {
			return fmt.Errorf("%w: missing content digest for algorithm 0x%08x", ErrInvalidSignature, sig.Algorithm)
		}
		actualDigest, err := ComputeChunkedDigest(r, payloadSize, sig.Algorithm)
		if err != nil {
			return err
		}
		if len(expectedDigest) != len(actualDigest) || subtle.ConstantTimeCompare(expectedDigest, actualDigest) != 1 {
			return fmt.Errorf("%w: content digest mismatch", ErrInvalidSignature)
		}
		verifiedCount++
	}
	if verifiedCount == 0 {
		return fmt.Errorf("%w: no supported signature algorithm found", ErrInvalidSignature)
	}
	return nil
}

func validateCertificateChain(certs []*x509.Certificate, now time.Time, checkExpiry bool) error {
	leaf := certs[0]
	if leaf.KeyUsage != 0 && leaf.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		return fmt.Errorf("%w: certificate lacks digital signature key usage", ErrInvalidSignature)
	}
	if len(leaf.ExtKeyUsage) > 0 {
		allowed := false
		for _, usage := range leaf.ExtKeyUsage {
			if usage == x509.ExtKeyUsageCodeSigning || usage == x509.ExtKeyUsageAny {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("%w: certificate lacks code signing extended key usage", ErrInvalidSignature)
		}
	}

	for idx, cert := range certs {
		if checkExpiry && (now.Before(cert.NotBefore) || now.After(cert.NotAfter)) {
			return fmt.Errorf("%w: certificate %q valid [%s, %s], current %s",
				ErrSignatureExpired, cert.Subject.CommonName,
				cert.NotBefore.UTC().Format(time.RFC3339),
				cert.NotAfter.UTC().Format(time.RFC3339),
				now.UTC().Format(time.RFC3339))
		}
		if idx+1 < len(certs) {
			if err := cert.CheckSignatureFrom(certs[idx+1]); err != nil {
				return fmt.Errorf("%w: certificate chain signature invalid: %v", ErrInvalidSignature, err)
			}
		} else {
			// Self-signed root or standalone APK signing certificate: verify issuer==subject
			// and raw cryptographic self-signature (Android APK certs often omit KeyUsageCertSign/IsCA).
			if !bytes.Equal(cert.RawIssuer, cert.RawSubject) {
				return fmt.Errorf("%w: standalone certificate is not self-signed", ErrInvalidSignature)
			}
			if err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature); err != nil {
				return fmt.Errorf("%w: certificate self-signature invalid: %v", ErrInvalidSignature, err)
			}
		}
	}
	return nil
}

func verifySignedDataSignature(pub crypto.PublicKey, algID uint32, signedData, signature []byte) error {
	switch algID {
	case AlgEd25519:
		edPub, ok := pub.(ed25519.PublicKey)
		if !ok || len(signature) != ed25519.SignatureSize || !ed25519.Verify(edPub, signedData, signature) {
			return fmt.Errorf("%w: Ed25519 signature verification failed", ErrInvalidSignature)
		}
		return nil
	case AlgECDSASHA256:
		ecPub, ok := pub.(*ecdsa.PublicKey)
		if !ok {
			return fmt.Errorf("%w: key type mismatch for ECDSA-SHA256", ErrInvalidSignature)
		}
		sum := sha256.Sum256(signedData)
		if !ecdsa.VerifyASN1(ecPub, sum[:], signature) {
			return fmt.Errorf("%w: ECDSA-SHA256 signature verification failed", ErrInvalidSignature)
		}
		return nil
	case AlgECDSASHA512:
		ecPub, ok := pub.(*ecdsa.PublicKey)
		if !ok {
			return fmt.Errorf("%w: key type mismatch for ECDSA-SHA512", ErrInvalidSignature)
		}
		sum := sha512.Sum512(signedData)
		if !ecdsa.VerifyASN1(ecPub, sum[:], signature) {
			return fmt.Errorf("%w: ECDSA-SHA512 signature verification failed", ErrInvalidSignature)
		}
		return nil
	case AlgRSAPSSSHA256:
		rsaPub, ok := pub.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf("%w: key type mismatch for RSA-PSS-SHA256", ErrInvalidSignature)
		}
		sum := sha256.Sum256(signedData)
		if err := rsa.VerifyPSS(rsaPub, crypto.SHA256, sum[:], signature, &rsa.PSSOptions{SaltLength: sha256.Size}); err != nil {
			return fmt.Errorf("%w: RSA-PSS-SHA256 signature verification failed", ErrInvalidSignature)
		}
		return nil
	case AlgRSAPSSSHA512:
		rsaPub, ok := pub.(*rsa.PublicKey)
		if !ok {
			return fmt.Errorf("%w: key type mismatch for RSA-PSS-SHA512", ErrInvalidSignature)
		}
		sum := sha512.Sum512(signedData)
		if err := rsa.VerifyPSS(rsaPub, crypto.SHA512, sum[:], signature, &rsa.PSSOptions{SaltLength: sha512.Size}); err != nil {
			return fmt.Errorf("%w: RSA-PSS-SHA512 signature verification failed", ErrInvalidSignature)
		}
		return nil
	default:
		return fmt.Errorf("%w: unsupported signature algorithm 0x%08x", ErrInvalidSignature, algID)
	}
}

// VerifyConsistency checks that candidate carries the exact same signer certificate chain(s) as current.
func VerifyConsistency(current, candidate *SignatureInfo) error {
	if current == nil || len(current.Signers) == 0 || candidate == nil || len(candidate.Signers) == 0 {
		return ErrSignatureMismatch
	}
	if len(current.Signers) != len(candidate.Signers) {
		return ErrSignatureMismatch
	}
	for s := range current.Signers {
		curCerts := current.Signers[s].RawCertificates
		candCerts := candidate.Signers[s].RawCertificates
		if len(curCerts) == 0 || len(curCerts) != len(candCerts) {
			return ErrSignatureMismatch
		}
		for i := range curCerts {
			if len(curCerts[i]) != len(candCerts[i]) || subtle.ConstantTimeCompare(curCerts[i], candCerts[i]) != 1 {
				return ErrSignatureMismatch
			}
		}
	}
	return nil
}

// VerifyUpdateFile performs the full update verification workflow:
// 1. Extract and validate the current executable's signature.
// 2. Extract the candidate executable's signature.
// 3. Verify that the candidate uses the same signing certificate as the current executable.
// 4. Verify the candidate executable against its extracted signature (format, expiry, signature, hash).
func VerifyUpdateFile(currentExePath, candidatePath string, now time.Time) (*SignatureInfo, error) {
	curFile, err := os.Open(currentExePath)
	if err != nil {
		return nil, fmt.Errorf("%w: open current executable: %v", ErrVerification, err)
	}
	defer curFile.Close()
	curStat, err := curFile.Stat()
	if err != nil {
		return nil, fmt.Errorf("%w: stat current executable: %v", ErrVerification, err)
	}
	currentSig, err := ExtractFromReader(curFile, curStat.Size())
	if err != nil {
		return nil, err
	}
	if err := verifySignatureInfo(currentSig, curFile, now, false); err != nil {
		return nil, err
	}

	candFile, err := os.Open(candidatePath)
	if err != nil {
		return nil, fmt.Errorf("%w: open candidate executable: %v", ErrVerification, err)
	}
	defer candFile.Close()
	candStat, err := candFile.Stat()
	if err != nil {
		return nil, fmt.Errorf("%w: stat candidate executable: %v", ErrVerification, err)
	}
	candidateSig, err := ExtractFromReader(candFile, candStat.Size())
	if err != nil {
		return nil, err
	}
	if err := VerifyConsistency(currentSig, candidateSig); err != nil {
		return nil, err
	}
	if err := verifySignatureInfo(candidateSig, candFile, now, true); err != nil {
		return nil, err
	}
	return candidateSig, nil
}

func selectAlgorithmForSigner(priv crypto.Signer) (uint32, error) {
	switch k := priv.(type) {
	case ed25519.PrivateKey, *ed25519.PrivateKey:
		return AlgEd25519, nil
	case *ecdsa.PrivateKey:
		if k.Curve.Params().BitSize >= 384 {
			return AlgECDSASHA512, nil
		}
		return AlgECDSASHA256, nil
	case *rsa.PrivateKey:
		return AlgRSAPSSSHA256, nil
	default:
		return 0, fmt.Errorf("unsupported private key type %T", priv)
	}
}

func signSignedData(priv crypto.Signer, algID uint32, signedData []byte) ([]byte, error) {
	switch algID {
	case AlgEd25519:
		return priv.Sign(rand.Reader, signedData, crypto.Hash(0))
	case AlgECDSASHA256:
		sum := sha256.Sum256(signedData)
		return priv.Sign(rand.Reader, sum[:], crypto.SHA256)
	case AlgECDSASHA512:
		sum := sha512.Sum512(signedData)
		return priv.Sign(rand.Reader, sum[:], crypto.SHA512)
	case AlgRSAPSSSHA256:
		sum := sha256.Sum256(signedData)
		return priv.Sign(rand.Reader, sum[:], &rsa.PSSOptions{SaltLength: sha256.Size, Hash: crypto.SHA256})
	case AlgRSAPSSSHA512:
		sum := sha512.Sum512(signedData)
		return priv.Sign(rand.Reader, sum[:], &rsa.PSSOptions{SaltLength: sha512.Size, Hash: crypto.SHA512})
	default:
		return nil, fmt.Errorf("unsupported signature algorithm 0x%08x", algID)
	}
}

func appendLenPrefixed(dst, item []byte) []byte {
	var lenBuf [4]byte
	binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(item)))
	dst = append(dst, lenBuf[:]...)
	return append(dst, item...)
}

func encodeSignerV2Block(priv crypto.Signer, certs []*x509.Certificate, algID uint32, digest []byte) ([]byte, error) {
	var digestsSeq []byte
	var digestEntry bytes.Buffer
	_ = binary.Write(&digestEntry, binary.LittleEndian, algID)
	_ = binary.Write(&digestEntry, binary.LittleEndian, uint32(len(digest)))
	digestEntry.Write(digest)
	digestsSeq = appendLenPrefixed(digestsSeq, digestEntry.Bytes())

	var certsSeq []byte
	for _, cert := range certs {
		certsSeq = appendLenPrefixed(certsSeq, cert.Raw)
	}

	var signedData []byte
	signedData = appendLenPrefixed(signedData, digestsSeq)
	signedData = appendLenPrefixed(signedData, certsSeq)
	signedData = appendLenPrefixed(signedData, nil) // additional_attributes

	sigBytes, err := signSignedData(priv, algID, signedData)
	if err != nil {
		return nil, err
	}

	var sigEntry bytes.Buffer
	_ = binary.Write(&sigEntry, binary.LittleEndian, algID)
	_ = binary.Write(&sigEntry, binary.LittleEndian, uint32(len(sigBytes)))
	sigEntry.Write(sigBytes)
	sigsSeq := appendLenPrefixed(nil, sigEntry.Bytes())

	var signer []byte
	signer = appendLenPrefixed(signer, signedData)
	signer = appendLenPrefixed(signer, sigsSeq)
	signer = appendLenPrefixed(signer, certs[0].RawSubjectPublicKeyInfo)

	signersSeq := appendLenPrefixed(nil, signer)
	return appendLenPrefixed(nil, signersSeq), nil
}

func wrapAPKSigningBlock(v2Block []byte) ([]byte, error) {
	pairLen := uint64(4 + len(v2Block))
	pairsLen := 8 + int(pairLen)
	blockSize := uint64(pairsLen + footerSize)
	if blockSize > MaxSigningBlockSize {
		return nil, fmt.Errorf("signing block exceeds %d bytes", MaxSigningBlockSize)
	}

	out := make([]byte, 0, 8+blockSize)
	var u64 [8]byte
	var u32 [4]byte

	binary.LittleEndian.PutUint64(u64[:], blockSize)
	out = append(out, u64[:]...)

	binary.LittleEndian.PutUint64(u64[:], pairLen)
	out = append(out, u64[:]...)
	binary.LittleEndian.PutUint32(u32[:], BlockIDSchemeV2)
	out = append(out, u32[:]...)
	out = append(out, v2Block...)

	binary.LittleEndian.PutUint64(u64[:], blockSize)
	out = append(out, u64[:]...)
	out = append(out, Magic...)
	return out, nil
}

// SignFile signs inputPath using priv and certs, writing the signed executable atomically to outputPath.
// If outputPath is empty, inputPath is signed in place.
func SignFile(inputPath, outputPath string, priv crypto.Signer, certs []*x509.Certificate, force bool) error {
	if priv == nil || len(certs) == 0 {
		return errors.New("private key and certificate chain are required")
	}
	if err := validateCertificateChain(certs, time.Now(), false); err != nil {
		return err
	}
	pubDER, err := x509.MarshalPKIXPublicKey(priv.Public())
	if err != nil {
		return fmt.Errorf("marshal public key: %w", err)
	}
	if !bytes.Equal(pubDER, certs[0].RawSubjectPublicKeyInfo) {
		return errors.New("private key does not match leaf certificate public key")
	}
	algID, err := selectAlgorithmForSigner(priv)
	if err != nil {
		return err
	}

	if outputPath == "" {
		outputPath = inputPath
	}

	inFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer inFile.Close()
	inStat, err := inFile.Stat()
	if err != nil {
		return err
	}
	if !inStat.Mode().IsRegular() {
		return errors.New("input must be a regular file")
	}

	payloadSize := inStat.Size()
	if existing, err := ExtractFromReader(inFile, inStat.Size()); err == nil {
		if !force {
			return errors.New("input executable is already signed; pass force to re-sign")
		}
		payloadSize = existing.PayloadSize
	} else if !errors.Is(err, ErrNotSigned) {
		if !force {
			return err
		}
	}

	digest, err := ComputeChunkedDigest(inFile, payloadSize, algID)
	if err != nil {
		return err
	}
	v2Block, err := encodeSignerV2Block(priv, certs, algID, digest)
	if err != nil {
		return err
	}
	signingBlock, err := wrapAPKSigningBlock(v2Block)
	if err != nil {
		return err
	}

	return writeSignedOutput(inFile, payloadSize, signingBlock, inStat.Mode().Perm(), outputPath)
}

// StripSignature removes any embedded APK Signing Block from inputPath and writes the unsigned payload to outputPath.
func StripSignature(inputPath, outputPath string) error {
	if outputPath == "" {
		outputPath = inputPath
	}
	inFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer inFile.Close()
	inStat, err := inFile.Stat()
	if err != nil {
		return err
	}
	info, err := ExtractFromReader(inFile, inStat.Size())
	if err != nil {
		return err
	}
	return writeSignedOutput(inFile, info.PayloadSize, nil, inStat.Mode().Perm(), outputPath)
}

func writeSignedOutput(inFile *os.File, payloadSize int64, signingBlock []byte, perm os.FileMode, outputPath string) error {
	outAbs, err := filepath.Abs(outputPath)
	if err != nil {
		return err
	}
	outDir := filepath.Dir(outAbs)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(outDir, ".renop-sign-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		_ = tmp.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	section := io.NewSectionReader(inFile, 0, payloadSize)
	buf := make([]byte, 256<<10)
	if _, err := io.CopyBuffer(tmp, section, buf); err != nil {
		return err
	}
	if len(signingBlock) > 0 {
		if _, err := tmp.Write(signingBlock); err != nil {
			return err
		}
	}
	if perm == 0 {
		perm = 0o755
	}
	_ = tmp.Chmod(perm)
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// Release the input handle before replacing outputPath (required on Windows for in-place signing).
	_ = inFile.Close()
	if err := os.Rename(tmpPath, outAbs); err != nil {
		return err
	}
	cleanup = false
	return nil
}
