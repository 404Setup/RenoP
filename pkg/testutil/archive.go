/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package testutil

import (
	"bytes"
	"testing"

	"github.com/klauspost/compress/zip"
)

const Bzip2TARFixture = "QlpoOTFBWSZTWWxEXQcAAI5bhMyAUAXvkCAK//ffagQACAggAJINRqaaaMppp6RkwQxNGh6ZIJRJqeSek0PUGmRtQAAeocYflUECbRAQr7ZaSNWF6AgoKpw+WG7HvxHjQjpqw0pUsZ+dWAS11MWiEmBJYNcuui2UnueIyG2yjrW5uzphZ6cIlanSjbhG8k9/zBrDKTs8cZKGiJCzk58640qIiOvnBi1BomgiVu+9xjGA/i7kinChINiIug4="

func ZIP(t testing.TB, name string, contents []byte) []byte {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	entry, err := archive.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(contents); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
