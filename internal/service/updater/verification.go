/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"renop/pkg/apksign"
)

// VerificationError reports a rejected update executable whose embedded APK-style
// signature was missing, invalid, expired, or inconsistent with the running binary.
type VerificationError struct {
	Path  string
	Cause error
}

func (failure *VerificationError) Error() string {
	return fmt.Sprintf("Update signature verification failed: %v", failure.Cause)
}

func (failure *VerificationError) Unwrap() error {
	if failure == nil {
		return nil
	}
	return failure.Cause
}

var resolveCurrentExecutable = currentExecutablePath

func currentExecutablePath() (string, error) {
	currentExe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(currentExe); err == nil {
		currentExe = resolved
	}
	return currentExe, nil
}

// verifyCandidateBinary extracts the embedded signature from candidatePath, verifies
// signer consistency against the running executable, and validates candidatePath's
// signature and payload digest. On failure, candidatePath is removed immediately.
func verifyCandidateBinary(candidatePath string) (string, error) {
	currentExe, err := resolveCurrentExecutable()
	if err != nil {
		_ = os.Remove(candidatePath)
		return "", &VerificationError{Path: candidatePath, Cause: fmt.Errorf("%w: resolve current executable: %v", apksign.ErrVerification, err)}
	}
	return verifyCandidateBinaryWithCurrent(currentExe, candidatePath, time.Now())
}

func verifyCandidateBinaryWithCurrent(currentExePath, candidatePath string, now time.Time) (string, error) {
	if _, err := apksign.VerifyUpdateFile(currentExePath, candidatePath, now); err != nil {
		_ = os.Remove(candidatePath)
		return "", &VerificationError{Path: candidatePath, Cause: err}
	}
	return candidatePath, nil
}

// DiscardVerificationFailure deletes the staged temporary binary referenced by err, if any.
func DiscardVerificationFailure(err error) {
	if failure, ok := err.(*VerificationError); ok && failure.Path != "" {
		_ = os.Remove(failure.Path)
	}
}
