/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package builder

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseArgsPositional(t *testing.T) {
	opts, err := ParseArgs([]string{"c", "nb"})
	require.NoError(t, err)
	assert.Equal(t, "c", opts.Mode)
	assert.True(t, opts.NoBundle)

	opts, err = ParseArgs([]string{"s"})
	require.NoError(t, err)
	assert.Equal(t, "s", opts.Mode)
	assert.False(t, opts.NoBundle)

	opts, err = ParseArgs([]string{"nb"})
	require.NoError(t, err)
	assert.Equal(t, "full", opts.Mode)
	assert.True(t, opts.NoBundle)
	assert.False(t, opts.Demo)

	for _, args := range [][]string{
		{"demo"},
		{"-Mode", "demo"},
		{"-Demo"},
	} {
		opts, err = ParseArgs(args)
		require.NoError(t, err)
		assert.Equal(t, "full", opts.Mode)
		assert.False(t, opts.NoBundle)
		assert.True(t, opts.Demo)
	}

	for _, args := range [][]string{
		{"c", "nb", "demo"},
		{"-Mode", "c", "-Suffix", "nb", "demo"},
		{"-Mode", "c", "-Suffix", "demo", "-nb"},
	} {
		opts, err = ParseArgs(args)
		require.NoError(t, err)
		assert.Equal(t, "c", opts.Mode)
		assert.True(t, opts.NoBundle)
		assert.True(t, opts.Demo)
	}
}

func TestParseArgsFlags(t *testing.T) {
	opts, err := ParseArgs([]string{"-s", "-nb", "-version=1.2.3", "-build-concurrency=2", "-compression-concurrency=4"})
	require.NoError(t, err)
	assert.Equal(t, "s", opts.Mode)
	assert.True(t, opts.NoBundle)
	assert.Equal(t, "1.2.3", opts.Version)
	assert.Equal(t, 2, opts.BuildConcurrency)
	assert.Equal(t, 4, opts.CompressionConcurrency)
}

func TestParseArgsErrors(t *testing.T) {
	_, err := ParseArgs([]string{"-s", "-c"})
	assert.ErrorContains(t, err, "Choose only one of -s or -c.")

	_, err = ParseArgs([]string{"-prepare-only", "-skip-preparation"})
	assert.ErrorContains(t, err, "mutually exclusive")

	_, err = ParseArgs([]string{"-target=linux/amd64", "-s"})
	assert.ErrorContains(t, err, "cannot be combined")
}

func TestTargetExperiment(t *testing.T) {
	exp := targetExperiment("amd64", "boringcrypto")
	assert.Contains(t, exp, "simd")
	assert.Contains(t, exp, "boringcrypto")

	expArm := targetExperiment("arm64", "")
	assert.Equal(t, "nosimd", expArm)
}
