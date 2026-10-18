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
	"testing"
	"time"

	"github.com/MoeForge/moego/base64"
	"github.com/goccy/go-json"
	"github.com/stretchr/testify/require"
)

func TestLoginPublicKeyAndDecryption(t *testing.T) {
	spkiBase64, err := LoginPublicKeySPKI()
	require.NoError(t, err)
	require.NotEmpty(t, spkiBase64)

	der, err := base64.StdEncoding.DecodeString(spkiBase64)
	require.NoError(t, err)

	pubAny, err := x509.ParsePKIXPublicKey(der)
	require.NoError(t, err)

	pub, ok := pubAny.(*rsa.PublicKey)
	require.True(t, ok)

	// Encrypt a valid payload
	payload := encryptedLoginPayload{
		Secret:    "SecretPassword2026!",
		Timestamp: time.Now().UnixMilli(),
	}
	raw, err := json.MarshalOf(&payload)
	require.NoError(t, err)

	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, raw, nil)
	require.NoError(t, err)

	decrypted, err := DecryptLoginSecret(base64.StdEncoding.EncodeToString(ciphertext))
	require.NoError(t, err)
	require.Equal(t, "SecretPassword2026!", decrypted)

	// Test expired payload
	expiredPayload := encryptedLoginPayload{
		Secret:    "SecretPassword2026!",
		Timestamp: time.Now().Add(-10 * time.Minute).UnixMilli(),
	}
	expiredRaw, err := json.MarshalOf(&expiredPayload)
	require.NoError(t, err)

	expiredCiphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, expiredRaw, nil)
	require.NoError(t, err)

	_, err = DecryptLoginSecret(base64.StdEncoding.EncodeToString(expiredCiphertext))
	require.ErrorIs(t, err, errLoginCryptoExpired)
}
