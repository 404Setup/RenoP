/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package index

import (
	"errors"
	"io"

	"github.com/goccy/go-json"
)

type indexStreamHeader struct {
	Version int `json:"version"`
}
type indexStreamRecord struct {
	Kind    string       `json:"kind"`
	Path    string       `json:"path"`
	File    *FileInfo    `json:"file,omitempty"`
	Content *ContentInfo `json:"content,omitempty"`
	Since   int64        `json:"since,omitempty"`
}

func (idx *FileIndex) applyIndexRecord(record indexStreamRecord) error {
	if record.Path == "" {
		return errors.New("index record requires a path")
	}
	switch record.Kind {
	case "file":
		if record.File == nil {
			return errors.New("index file record requires metadata")
		}
		idx.InsertFile(record.Path, *record.File)
	case "dir":
		idx.InsertDir(record.Path)
	case "content":
		if record.Content == nil {
			return errors.New("index content record requires metadata")
		}
		idx.PutContent(record.Path, *record.Content)
	case "content_garbage":
		idx.MarkContentGarbage(record.Path, record.Since)
	default:
		return errors.New("unknown index record kind")
	}
	return nil
}

func (idx *FileIndex) readRecordsFromJSON(decoder *json.Decoder) error {
	opening, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, ok := opening.(json.Delim)
	if !ok || delim != '[' {
		return errors.New("index records must be an array")
	}
	for decoder.More() {
		var record indexStreamRecord
		if err := decoder.Decode(&record); err != nil {
			return err
		}
		if err := idx.applyIndexRecord(record); err != nil {
			return err
		}
	}
	closing, err := decoder.Token()
	if err != nil {
		return err
	}
	if delim, ok := closing.(json.Delim); !ok || delim != ']' {
		return errors.New("index records array unclosed")
	}
	return nil
}

func (idx *FileIndex) writeJSONStream(writer io.Writer, persistent bool) error {
	if _, err := io.WriteString(writer, "{\"version\":2,\"records\":[\n"); err != nil {
		return err
	}
	encoder := json.NewEncoder(writer)
	first := true
	writeRecord := func(rec indexStreamRecord) error {
		if !first {
			if _, err := io.WriteString(writer, ","); err != nil {
				return err
			}
		}
		first = false
		return encoder.Encode(rec)
	}

	var streamErr error
	idx.Files.Range(func(path string, info FileInfo) bool {
		if idx.IsBlocked(path) {
			return true
		}
		streamErr = writeRecord(indexStreamRecord{Kind: "file", Path: path, File: &info})
		return streamErr == nil
	})
	if streamErr != nil {
		return streamErr
	}
	idx.Dirs.Range(func(path string, _ bool) bool {
		streamErr = writeRecord(indexStreamRecord{Kind: "dir", Path: path})
		return streamErr == nil
	})
	if streamErr != nil || !persistent {
		if streamErr == nil {
			_, streamErr = io.WriteString(writer, "]}\n")
		}
		return streamErr
	}
	idx.contents.Range(func(key string, info ContentInfo) bool {
		streamErr = writeRecord(indexStreamRecord{Kind: "content", Path: key, Content: &info})
		return streamErr == nil
	})
	if streamErr != nil {
		return streamErr
	}
	idx.contentGarbage.Range(func(key string, since int64) bool {
		streamErr = writeRecord(indexStreamRecord{Kind: "content_garbage", Path: key, Since: since})
		return streamErr == nil
	})
	if streamErr != nil {
		return streamErr
	}
	_, err := io.WriteString(writer, "]}\n")
	return err
}

func (idx *FileIndex) readJSONStream(decoder *json.Decoder) error {
	for {
		var record indexStreamRecord
		if err := decoder.Decode(&record); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if err := idx.applyIndexRecord(record); err != nil {
			return err
		}
	}
}
