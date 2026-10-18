/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package hsts

import "errors"

type errKind uint8

const (
	kindViolation errKind = iota + 1
	kindTampered
)

// Error reports an HSTS policy violation or an integrity failure detected in the HSTS engine.
type Error struct {
	kind   errKind
	host   string
	reason string
}

func (e *Error) Error() string {
	prefix := "hsts violation"
	if e.kind == kindTampered {
		prefix = "hsts integrity failure"
	}
	if e.host == "" {
		return prefix + ": " + e.reason
	}
	return prefix + " for " + e.host + ": " + e.reason
}

func violation(host, reason string) error {
	return &Error{kind: kindViolation, host: host, reason: reason}
}

func tampered(host, reason string) error {
	return &Error{kind: kindTampered, host: host, reason: reason}
}

func classifyError(err error) errKind {
	if target, ok := errors.AsType[*Error](err); ok {
		return target.kind
	}
	return 0
}

// IsViolation reports whether err is an HSTS policy rejection (such as an insecure HTTP request to an HSTS host).
func IsViolation(err error) bool {
	return classifyError(err) == kindViolation
}

// IsTampered reports whether err was raised because the HSTS engine detected memory or compile-time tampering.
func IsTampered(err error) bool {
	return classifyError(err) == kindTampered
}

// IsValidationFailure reports whether err is either an HSTS violation or an HSTS integrity failure.
func IsValidationFailure(err error) bool {
	k := classifyError(err)
	return k == kindViolation || k == kindTampered
}
