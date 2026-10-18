/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package dnssec implements a validating stub resolver. Responses are fetched
// from ordinary recursive resolvers with the DO bit set and the CD bit
// requested, then authenticated locally from the IANA root trust anchors
// downwards. Names below a provably unsigned delegation are accepted without
// signatures; every other failure is reported and must be treated as fatal.
//
// The package keeps no exported mutable state and has no build-constrained
// files so that the validation path cannot be replaced at link or build time.
package dnssec

import (
	"errors"
	"fmt"
)

type kind uint8

const (
	// kindBogus marks data that contradicts a signed zone (bad signature, stripped
	// signatures, missing or invalid denial proof, DS/DNSKEY mismatch).
	kindBogus kind = iota + 1
	// kindIndeterminate marks a chain of trust that could not be established even
	// though resolvers answered (for example a DS lookup that came back without proof).
	kindIndeterminate
	// kindUpstream marks transport-level failure or a missing answer.
	kindUpstream
	// kindNoHost marks an authoritative negative answer.
	kindNoHost
)

// Error describes a DNSSEC resolution failure.
type Error struct {
	kind   kind
	Name   string
	Reason string
}

func (e *Error) Error() string {
	switch e.kind {
	case kindBogus:
		return fmt.Sprintf("dnssec: validation failed for %s: %s", e.Name, e.Reason)
	case kindIndeterminate:
		return fmt.Sprintf("dnssec: chain of trust for %s could not be established: %s", e.Name, e.Reason)
	case kindNoHost:
		return fmt.Sprintf("dnssec: no such host %s", e.Name)
	default:
		return fmt.Sprintf("dnssec: lookup of %s failed: %s", e.Name, e.Reason)
	}
}

func bogus(name, reason string) error { return &Error{kind: kindBogus, Name: name, Reason: reason} }
func indeterminate(name, reason string) error {
	return &Error{kind: kindIndeterminate, Name: name, Reason: reason}
}
func upstream(name, reason string) error {
	return &Error{kind: kindUpstream, Name: name, Reason: reason}
}
func noHost(name string) error { return &Error{kind: kindNoHost, Name: name} }

func errorKind(err error) kind {
	if target, ok := errors.AsType[*Error](err); ok {
		return target.kind
	}
	return 0
}

// IsBogus reports whether err means authenticated data contradicted the answer.
func IsBogus(err error) bool { return errorKind(err) == kindBogus }

// IsIndeterminate reports whether the chain of trust could not be established.
func IsIndeterminate(err error) bool { return errorKind(err) == kindIndeterminate }

// IsValidationFailure reports whether err must block a connection regardless of caller policy.
func IsValidationFailure(err error) bool {
	k := errorKind(err)
	return k == kindBogus || k == kindIndeterminate
}

// IsNoSuchHost reports whether err is an authoritative negative answer.
func IsNoSuchHost(err error) bool { return errorKind(err) == kindNoHost }

// IsUnavailable reports whether err means no resolver could be consulted.
func IsUnavailable(err error) bool { return errorKind(err) == kindUpstream }
