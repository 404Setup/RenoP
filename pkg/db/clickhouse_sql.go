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
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

var clickHouseMutationPattern = regexp.MustCompile(`(?is)^\s*(?:/\*.*?\*/\s*)*(INSERT\s+INTO|ALTER\s+TABLE|DELETE\s+FROM|TRUNCATE\s+TABLE)\s+([[:alnum:]_]+)`)

// ClickHouseInsertKeys extracts encoded row keys from a portable ClickHouse INSERT statement.
func ClickHouseInsertKeys(table string, keyColumns []string, query string, args []any) ([]string, error) {
	if len(keyColumns) == 0 {
		return nil, fmt.Errorf("ClickHouse key columns for transaction table %s are missing", table)
	}
	match := clickHouseMutationPattern.FindStringIndex(query)
	if match == nil {
		return nil, fmt.Errorf("parse ClickHouse INSERT target %s", table)
	}
	remainder := query[match[1]:]
	columnStart := strings.Index(remainder, "(")
	if columnStart < 0 {
		return nil, fmt.Errorf("ClickHouse INSERT into %s must name its columns", table)
	}
	columnEnd := matchingSQLParenthesis(remainder, columnStart)
	if columnEnd < 0 {
		return nil, fmt.Errorf("ClickHouse INSERT column list for %s is invalid", table)
	}
	columns := splitTopLevelSQLList(remainder[columnStart+1 : columnEnd])
	valueSource := strings.TrimSpace(remainder[columnEnd+1:])
	upperSource := strings.ToUpper(valueSource)
	var expressionRows [][]string
	switch {
	case strings.HasPrefix(upperSource, "VALUES"):
		for _, group := range splitTopLevelSQLList(strings.TrimSpace(valueSource[len("VALUES"):])) {
			valueStart := strings.Index(group, "(")
			if valueStart < 0 {
				return nil, fmt.Errorf("ClickHouse INSERT values for %s are invalid", table)
			}
			valueEnd := matchingSQLParenthesis(group, valueStart)
			if valueEnd < 0 {
				return nil, fmt.Errorf("ClickHouse INSERT values for %s are invalid", table)
			}
			expressionRows = append(expressionRows, splitTopLevelSQLList(group[valueStart+1:valueEnd]))
		}
	case strings.HasPrefix(upperSource, "SELECT"):
		selectValues := strings.TrimSpace(valueSource[len("SELECT"):])
		if where := FindTopLevelSQLKeyword(selectValues, "WHERE"); where >= 0 {
			selectValues = strings.TrimSpace(selectValues[:where])
		}
		expressionRows = append(expressionRows, splitTopLevelSQLList(selectValues))
	default:
		return nil, fmt.Errorf("ClickHouse INSERT into %s uses an unsupported source", table)
	}
	if len(expressionRows) == 0 {
		return nil, fmt.Errorf("ClickHouse INSERT into %s has no values", table)
	}
	keys := make([]string, 0, len(expressionRows))
	argumentIndex := 0
	for _, expressions := range expressionRows {
		if len(columns) != len(expressions) {
			return nil, fmt.Errorf("ClickHouse INSERT into %s has %d columns and %d values", table, len(columns), len(expressions))
		}
		values := make(map[string]any, len(keyColumns))
		for index, expression := range expressions {
			placeholderCount := CountSQLPlaceholders(expression)
			column := strings.Trim(strings.TrimSpace(columns[index]), "`\"")
			for _, keyColumn := range keyColumns {
				if column != keyColumn {
					continue
				}
				if strings.TrimSpace(expression) == "?" && argumentIndex < len(args) {
					values[keyColumn] = args[argumentIndex]
				} else if placeholderCount == 0 {
					values[keyColumn] = parseSimpleSQLLiteral(expression)
				} else {
					return nil, fmt.Errorf("ClickHouse transaction key %s.%s uses an unsupported expression", table, keyColumn)
				}
			}
			argumentIndex += placeholderCount
		}
		keyValues := make([]any, 0, len(keyColumns))
		for _, keyColumn := range keyColumns {
			value, exists := values[keyColumn]
			if !exists {
				return nil, fmt.Errorf("ClickHouse INSERT into %s omits transaction key column %s", table, keyColumn)
			}
			keyValues = append(keyValues, value)
		}
		keys = append(keys, EncodeClickHouseKey(keyValues))
	}
	return keys, nil
}

// EncodeClickHouseKey encodes key values into the materialized EmbeddedRocksDB key format.
func EncodeClickHouseKey(values []any) string {
	var result strings.Builder
	for _, value := range values {
		if value == nil {
			result.WriteByte('N')
			continue
		}
		text := fmt.Sprint(value)
		result.WriteString(fmt.Sprintf("S%d:%s", len(text), text))
	}
	return result.String()
}

func matchingSQLParenthesis(query string, start int) int {
	depth := 0
	quote := byte(0)
	for index := start; index < len(query); index++ {
		character := query[index]
		if quote != 0 {
			if character == quote {
				if index+1 < len(query) && query[index+1] == quote {
					index++
					continue
				}
				quote = 0
			}
			continue
		}
		switch character {
		case '\'', '"', '`':
			quote = character
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return index
			}
		}
	}
	return -1
}

func splitTopLevelSQLList(value string) []string {
	parts := make([]string, 0)
	start := 0
	depth := 0
	quote := byte(0)
	for index := 0; index < len(value); index++ {
		character := value[index]
		if quote != 0 {
			if character == quote {
				if index+1 < len(value) && value[index+1] == quote {
					index++
					continue
				}
				quote = 0
			}
			continue
		}
		switch character {
		case '\'', '"', '`':
			quote = character
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(value[start:index]))
				start = index + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(value[start:]))
	return parts
}

func parseSimpleSQLLiteral(value string) any {
	trimmed := strings.TrimSpace(value)
	if strings.EqualFold(trimmed, "NULL") {
		return nil
	}
	if len(trimmed) >= 2 && trimmed[0] == '\'' && trimmed[len(trimmed)-1] == '\'' {
		return strings.ReplaceAll(trimmed[1:len(trimmed)-1], "''", "'")
	}
	return trimmed
}

// ClickHouseMutationTable extracts the target table identifier of a ClickHouse mutation statement.
func ClickHouseMutationTable(query string) string {
	match := clickHouseMutationPattern.FindStringSubmatch(query)
	if len(match) != 3 || !ValidClickHouseIdentifier(match[2]) {
		return ""
	}
	return match[2]
}

// ValidClickHouseIdentifier validates an unquoted ClickHouse ASCII identifier.
func ValidClickHouseIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if character != '_' && (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') {
			return false
		}
	}
	return true
}

// StripLeadingSQLComments removes leading /* ... */ block comments from a query.
func StripLeadingSQLComments(query string) string {
	trimmed := strings.TrimSpace(query)
	for strings.HasPrefix(trimmed, "/*") {
		end := strings.Index(trimmed, "*/")
		if end < 0 {
			break
		}
		trimmed = strings.TrimSpace(trimmed[end+2:])
	}
	return trimmed
}

// FindTopLevelSQLKeyword returns the byte offset of keyword outside strings, quotes, and parentheses.
func FindTopLevelSQLKeyword(query, keyword string) int {
	upper := strings.ToUpper(query)
	depth := 0
	quote := byte(0)
	for index := 0; index < len(query); index++ {
		character := query[index]
		if quote != 0 {
			if character == quote {
				if index+1 < len(query) && query[index+1] == quote {
					index++
					continue
				}
				quote = 0
			} else if character == '\\' && index+1 < len(query) {
				index++
			}
			continue
		}
		switch character {
		case '\'', '"', '`':
			quote = character
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && strings.HasPrefix(upper[index:], keyword) &&
				(index == 0 || !isSQLIdentifierByte(upper[index-1])) &&
				(index+len(keyword) == len(upper) || !isSQLIdentifierByte(upper[index+len(keyword)])) {
				return index
			}
		}
	}
	return -1
}

// CountSQLPlaceholders counts unquoted '?' placeholders in a SQL fragment.
func CountSQLPlaceholders(query string) int {
	count := 0
	quote := byte(0)
	for index := 0; index < len(query); index++ {
		character := query[index]
		if quote != 0 {
			if character == quote {
				if index+1 < len(query) && query[index+1] == quote {
					index++
					continue
				}
				quote = 0
			} else if character == '\\' && index+1 < len(query) {
				index++
			}
			continue
		}
		if character == '\'' || character == '"' || character == '`' {
			quote = character
		} else if character == '?' {
			count++
		}
	}
	return count
}

func isSQLIdentifierByte(value byte) bool {
	return value == '_' || value >= 'A' && value <= 'Z' || value >= '0' && value <= '9'
}

// NormalizeClickHouseArguments converts []byte bind parameters to string values for clickhouse-go.
func NormalizeClickHouseArguments(arguments []any) []any {
	result := arguments
	for index, argument := range arguments {
		value := reflect.ValueOf(argument)
		if !value.IsValid() || value.Kind() != reflect.Slice || value.Type().Elem().Kind() != reflect.Uint8 {
			continue
		}
		if &result[0] == &arguments[0] {
			result = append([]any(nil), arguments...)
		}
		result[index] = string(value.Bytes())
	}
	return result
}
