/*
 *    Copyright 2026 404Setup
 *
 *    Licensed under the Apache License, Version 2.0 (the "License");
 *    you may not use this file except in compliance with the License.
 *    You may obtain a copy of the License at
 *
 *        http://www.apache.org/licenses/LICENSE-2.0
 *
 *    Unless required by applicable law or agreed to in writing, software
 *    distributed under the License is distributed on an "AS IS" BASIS,
 *    WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *    See the License for the specific language governing permissions and
 *    limitations under the License.
 */

package rpsdk

import (
	"fmt"

	"github.com/404Setup/RenoP/pkg/pb"
)

// APIError represents a structured error response from the RenoP control plane.
type APIError struct {
	StatusCode int    `json:"status_code"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("renop api error (status %d, code %s): %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("renop api error (status %d): %s", e.StatusCode, e.Message)
}

// MFARequiredError is returned when a sign-in attempt requires a second factor.
type MFARequiredError struct {
	StatusCode int
	Challenge  *pb.MFAChallengeResponse
}

func (e *MFARequiredError) Error() string {
	return "renop: second-factor authentication (MFA) required"
}

// SecurityVerificationRequiredError is returned when a sensitive mutation requires re-verification.
type SecurityVerificationRequiredError struct {
	StatusCode int
	Message    string
}

func (e *SecurityVerificationRequiredError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("renop: security verification required: %s", e.Message)
	}
	return "renop: security verification required"
}
