/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package artifactpolicy

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFinishTarArchive(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		contents []byte
		limit    int64
		want     error
	}{
		{name: "empty", limit: 1},
		{name: "padding", contents: make([]byte, 1024), limit: 1025},
		{name: "non-padding", contents: []byte{0, 0, 1}, limit: 4, want: ErrArchiveTrailingData},
		{name: "padding over limit", contents: make([]byte, 1025), limit: 1025, want: ErrArchiveTooLarge},
		{name: "already exhausted", limit: 0, want: ErrArchiveTooLarge},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			reader := &io.LimitedReader{R: bytes.NewReader(testCase.contents), N: testCase.limit}
			if err := FinishTarArchive(reader); !errors.Is(err, testCase.want) {
				t.Fatalf("FinishTarArchive() = %v, want %v", err, testCase.want)
			}
		})
	}
	reader := &io.LimitedReader{R: io.MultiReader(strings.NewReader("\x00"), archiveErrorReader{}), N: 100}
	if err := FinishTarArchive(reader); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated archive error = %v", err)
	}
}

func TestInspectTarArchiveBoundsAndCompletion(t *testing.T) {
	var buffer bytes.Buffer
	writer := tar.NewWriter(&buffer)
	for _, filename := range []string{"first", "second"} {
		require.NoError(t, writer.WriteHeader(&tar.Header{Name: filename, Size: 1, Mode: 0644}))
		_, err := writer.Write([]byte{1})
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	contents := buffer.Bytes()
	for _, scenario := range []struct {
		name    string
		body    []byte
		bytes   int64
		entries int
		want    error
	}{
		{name: "valid", body: contents, bytes: int64(len(contents)), entries: 2},
		{name: "byte limit", body: contents, bytes: int64(len(contents) - 1), entries: 2, want: ErrArchiveTooLarge},
		{name: "entry limit", body: contents, bytes: int64(len(contents)), entries: 1, want: ErrArchiveTooManyEntries},
		{name: "empty source", bytes: 2048, entries: 2, want: io.ErrUnexpectedEOF},
		{name: "missing terminator", body: contents[:len(contents)-1024], bytes: int64(len(contents)), entries: 2, want: io.ErrUnexpectedEOF},
		{name: "single terminator", body: contents[:len(contents)-512], bytes: int64(len(contents)), entries: 2, want: io.ErrUnexpectedEOF},
		{name: "second archive", body: append(bytes.Clone(contents), contents...), bytes: int64(2 * len(contents)), entries: 4, want: ErrArchiveTrailingData},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			err := InspectTarArchive(bytes.NewReader(scenario.body), scenario.bytes, scenario.entries, nil)
			require.ErrorIs(t, err, scenario.want)
		})
	}
	failure := errors.New("inspection failed")
	err := InspectTarArchive(bytes.NewReader(contents), int64(len(contents)), 2, func(*tar.Header, *tar.Reader) error { return failure })
	require.ErrorIs(t, err, failure)
	empty := bytes.NewReader(make([]byte, 1024))
	require.NoError(t, InspectTarArchive(empty, 1024, 1, nil))
	fragment := bytes.NewReader(contents[:len(contents)-1024])
	require.NoError(t, InspectTarFragment(fragment, int64(len(contents)), 2, nil))
}

type archiveErrorReader struct{}

func (archiveErrorReader) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}
