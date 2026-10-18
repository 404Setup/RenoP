/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package db

import (
	"regexp"
	"strconv"
	"strings"
)

var clickHouseEscapedLike = regexp.MustCompile(`(?i)([[:alnum:]_.]+)\s+(NOT\s+)?LIKE\s+\?\s+ESCAPE\s+'!'`)

// RebindPostgres transforms '?' placeholders in a SQL query into positional '$1, $2, ...' placeholders,
// safely ignoring '?' characters inside single-quoted string literals, double-quoted identifiers,
// and SQL comments.
func RebindPostgres(query string) string {
	if strings.IndexByte(query, '?') == -1 {
		return query
	}

	var b strings.Builder
	b.Grow(len(query) + 16)

	paramIdx := 1
	inSingleQuote := false
	inDoubleQuote := false
	inLineComment := false
	inBlockComment := false

	for i := 0; i < len(query); i++ {
		c := query[i]

		if inLineComment {
			b.WriteByte(c)
			if c == '\n' {
				inLineComment = false
			}
			continue
		}

		if inBlockComment {
			b.WriteByte(c)
			if c == '*' && i+1 < len(query) && query[i+1] == '/' {
				b.WriteByte('/')
				i++
				inBlockComment = false
			}
			continue
		}

		if inSingleQuote {
			b.WriteByte(c)
			if c == '\'' {
				if i+1 < len(query) && query[i+1] == '\'' {
					b.WriteByte('\'')
					i++
				} else {
					inSingleQuote = false
				}
			}
			continue
		}

		if inDoubleQuote {
			b.WriteByte(c)
			if c == '"' {
				if i+1 < len(query) && query[i+1] == '"' {
					b.WriteByte('"')
					i++
				} else {
					inDoubleQuote = false
				}
			}
			continue
		}

		if c == '\'' {
			inSingleQuote = true
			b.WriteByte(c)
			continue
		}

		if c == '"' {
			inDoubleQuote = true
			b.WriteByte(c)
			continue
		}

		if c == '-' && i+1 < len(query) && query[i+1] == '-' {
			inLineComment = true
			b.WriteByte('-')
			b.WriteByte('-')
			i++
			continue
		}

		if c == '/' && i+1 < len(query) && query[i+1] == '*' {
			inBlockComment = true
			b.WriteByte('/')
			b.WriteByte('*')
			i++
			continue
		}

		if c == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(paramIdx))
			paramIdx++
			continue
		}

		b.WriteByte(c)
	}

	return b.String()
}

// RebindClickHouse translates portable LIKE ESCAPE and UPDATE statements
// to native ClickHouse EmbeddedRocksDB mutation syntax.
func RebindClickHouse(query string) string {
	query = clickHouseEscapedLike.ReplaceAllStringFunc(query, func(expression string) string {
		match := clickHouseEscapedLike.FindStringSubmatch(expression)
		predicate := `like(` + match[1] + `, replaceAll(replaceRegexpAll(replaceAll(?, char(92), concat(char(92), char(92))), '!(.)', concat(char(92), char(92), char(92), '1')), concat(char(92), '!'), '!'))`
		if match[2] != "" {
			return `NOT ` + predicate
		}
		return predicate
	})
	query = strings.ReplaceAll(query, ` ESCAPE '\'`, "")
	trimmed := strings.TrimSpace(query)
	upper := strings.ToUpper(trimmed)
	if strings.HasPrefix(upper, "UPDATE") && len(upper) > 6 && strings.ContainsRune(" \t\r\n", rune(upper[6])) {
		remainder := strings.TrimSpace(trimmed[len("UPDATE"):])
		if separator := strings.IndexAny(remainder, " \t\r\n"); separator > 0 {
			table := remainder[:separator]
			assignment := strings.TrimSpace(remainder[separator:])
			if len(assignment) > 3 && strings.EqualFold(assignment[:3], "SET") && strings.ContainsRune(" \t\r\n", rune(assignment[3])) {
				return "ALTER TABLE " + table + " UPDATE " + strings.TrimSpace(assignment[len("SET"):])
			}
		}
	}
	return query
}

// BuildSQLiteDSN appends default concurrency and safety pragmas if not already configured.
func BuildSQLiteDSN(dsn string) string {
	if strings.Contains(dsn, "_pragma") || strings.Contains(dsn, "mode=") {
		return dsn
	}
	pragmas := "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=cache_size(-4096)&_pragma=temp_store(MEMORY)&_pragma=mmap_size(268435456)"
	if strings.Contains(dsn, "?") {
		return dsn + "&" + pragmas
	}
	return dsn + "?" + pragmas
}

// SanitizeDSN redacts password credentials before logging a connection string.
func SanitizeDSN(dsn string) string {
	if at := strings.Index(dsn, "@"); at != -1 {
		if colon := strings.Index(dsn[:at], ":"); colon != -1 {
			return dsn[:colon+1] + "****" + dsn[at:]
		}
	}
	return dsn
}

// SanitizeInputString trims null bytes and invalid UTF-8 control characters from SQL inputs.
func SanitizeInputString(s string, maxLen int) string {
	if s == "" {
		return ""
	}
	if hasControlBytes(s) {
		s = sanitizeControlBytes(s)
	}
	if maxLen > 0 && len(s) > maxLen {
		s = truncateUTF8(s, maxLen)
	}
	return s
}

func hasControlBytes(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 32 && c != '\t' && c != '\n' && c != '\r') || c == 127 {
			return true
		}
	}
	return false
}

func sanitizeControlBytes(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 32 || c == '\t' || c == '\n' || c == '\r') && c != 127 {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func truncateUTF8(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	for maxLen > 0 && (s[maxLen]&0xC0) == 0x80 {
		maxLen--
	}
	return s[:maxLen]
}
