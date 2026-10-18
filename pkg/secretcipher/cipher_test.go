/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package secretcipher_test

import (
	"crypto/rand"
	"testing"

	"renop/pkg/secretcipher"

	"github.com/MoeForge/moego/base64"
	"github.com/stretchr/testify/require"
)

func TestSecretCipher(t *testing.T) {
	keyBytes := make([]byte, 32)
	_, err := rand.Read(keyBytes)
	require.NoError(t, err)

	keyStr := base64.RawStdEncoding.EncodeToString(keyBytes)
	aead, err := secretcipher.New(keyStr)
	require.NoError(t, err)
	require.NotNil(t, aead)

	plaintext := []byte("confidential token secret")
	nonce := make([]byte, aead.NonceSize())
	_, err = rand.Read(nonce)
	require.NoError(t, err)

	ciphertext := aead.Seal(nil, nonce, plaintext, nil)
	decrypted, err := aead.Open(nil, nonce, ciphertext, nil)
	require.NoError(t, err)
	require.Equal(t, plaintext, decrypted)

	// Invalid keys
	_, err = secretcipher.New("invalid-key")
	require.Error(t, err)

	shortKey := base64.RawStdEncoding.EncodeToString([]byte("short"))
	_, err = secretcipher.New(shortKey)
	require.Error(t, err)
}
