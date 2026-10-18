/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"sync"
	"time"

	"github.com/MoeForge/moego/base64"
	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"

	"renop/internal/httpx/protohttp"

	"github.com/404Setup/RenoP/pkg/pb"
)

var (
	loginKey = sync.OnceValues(func() (*rsa.PrivateKey, error) {
		return rsa.GenerateKey(rand.Reader, 2048)
	})
	errLoginCryptoInvalid = errors.New("invalid encrypted login payload")
	errLoginCryptoExpired = errors.New("encrypted login payload expired")
)

type encryptedLoginPayload struct {
	Secret    string `json:"secret"`
	Timestamp int64  `json:"timestamp"`
}

// LoginPublicKeySPKI returns the server's public key encoded as SPKI base64 string.
func LoginPublicKeySPKI() (string, error) {
	key, err := loginKey()
	if err != nil {
		return "", err
	}
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(der), nil
}

// DecryptLoginSecret decrypts an RSA-OAEP SHA-256 encrypted login credential with timestamp validation.
func DecryptLoginSecret(encryptedBase64 string) (string, error) {
	key, err := loginKey()
	if err != nil {
		return "", err
	}
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		if c, err2 := base64.RawStdEncoding.DecodeString(encryptedBase64); err2 == nil {
			ciphertext = c
		} else if c, err3 := base64.URLEncoding.DecodeString(encryptedBase64); err3 == nil {
			ciphertext = c
		} else if c, err4 := base64.RawURLEncoding.DecodeString(encryptedBase64); err4 == nil {
			ciphertext = c
		} else {
			return "", errLoginCryptoInvalid
		}
	}
	plaintext, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, key, ciphertext, nil)
	if err != nil {
		return "", errLoginCryptoInvalid
	}
	var payload encryptedLoginPayload
	if err := json.UnmarshalOf(plaintext, &payload); err != nil {
		return "", errLoginCryptoInvalid
	}
	now := time.Now().UnixMilli()
	diff := now - payload.Timestamp
	if diff < -5*60000 || diff > 10*60000 {
		return "", errLoginCryptoExpired
	}
	if payload.Secret == "" {
		return "", errLoginCryptoInvalid
	}
	return payload.Secret, nil
}

func getLoginPublicKey(c fiber.Ctx) error {
	spki, err := LoginPublicKeySPKI()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Crypto key unavailable")
	}
	c.Set(fiber.HeaderCacheControl, "no-cache, no-store, must-revalidate")
	c.Set(fiber.HeaderPragma, "no-cache")
	return protohttp.Write(c, &pb.LoginPublicKeyResponse{
		PublicKey: spki,
		Algorithm: "RSA-OAEP-256",
	})
}
