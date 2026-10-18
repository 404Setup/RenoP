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
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/MoeForge/moego/base64"
	"github.com/goccy/go-json"
)

// Login authenticates with a username and password. It automatically attempts encrypted
// password transmission via the server's public key (RSA-OAEP-256), falling back to plaintext
// secret transmission if public-key retrieval is unsupported.
func (c *Client) Login(ctx context.Context, username, password string) (*pb.SessionDetails, error) {
	session, err := c.LoginWithEncryption(ctx, username, password)
	if err == nil {
		return session, nil
	}
	// Fall back to plaintext secret login if encryption key could not be retrieved
	req := &pb.LoginRequest{
		Name:   username,
		Secret: password,
	}
	var resp pb.SessionDetails
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/login", req, &resp); err != nil {
		return nil, err
	}
	if resp.SessionToken != "" {
		c.sessionID = resp.SessionToken
	}
	return &resp, nil
}

// LoginWithEncryption retrieves the server's login public key, encrypts the password with RSA-OAEP SHA-256
// and a millisecond timestamp, and completes sign-in securely.
func (c *Client) LoginWithEncryption(ctx context.Context, username, password string) (*pb.SessionDetails, error) {
	pkResp, err := c.GetLoginPublicKey(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch login public key: %w", err)
	}
	if pkResp.PublicKey == "" {
		return nil, errors.New("empty login public key received from server")
	}

	der, err := base64.StdEncoding.DecodeString(pkResp.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 in public key: %w", err)
	}
	parsedKey, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, fmt.Errorf("failed to parse SPKI public key: %w", err)
	}
	rsaPub, ok := parsedKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("server public key is not an RSA public key")
	}

	payload := struct {
		Secret    string `json:"secret"`
		Timestamp int64  `json:"timestamp"`
	}{
		Secret:    password,
		Timestamp: time.Now().UnixMilli(),
	}
	payloadBytes, err := json.MarshalOf(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode login payload: %w", err)
	}

	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, rsaPub, payloadBytes, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt login payload: %w", err)
	}

	req := &pb.LoginRequest{
		Name:            username,
		EncryptedSecret: base64.StdEncoding.EncodeToString(ciphertext),
	}
	var resp pb.SessionDetails
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/login", req, &resp); err != nil {
		return nil, err
	}
	if resp.SessionToken != "" {
		c.sessionID = resp.SessionToken
	}
	return &resp, nil
}

// GetLoginPublicKey retrieves the server's public key used for encrypted credential exchange.
func (c *Client) GetLoginPublicKey(ctx context.Context) (*pb.LoginPublicKeyResponse, error) {
	var resp pb.LoginPublicKeyResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/login/public-key", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMFAChallenge retrieves status of any active second-factor sign-in challenge.
func (c *Client) GetMFAChallenge(ctx context.Context) (*pb.MFAChallengeResponse, error) {
	var resp pb.MFAChallengeResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/mfa", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// VerifyMFATOTP submits a 6-digit TOTP code to complete a pending second-factor sign-in challenge.
func (c *Client) VerifyMFATOTP(ctx context.Context, code string) (*pb.SessionDetails, error) {
	req := &pb.MFAVerifyTOTPRequest{Code: code}
	var resp pb.SessionDetails
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/mfa/totp", req, &resp); err != nil {
		return nil, err
	}
	if resp.SessionToken != "" {
		c.sessionID = resp.SessionToken
	}
	return &resp, nil
}

// CancelMFAChallenge aborts any pending second-factor sign-in challenge.
func (c *Client) CancelMFAChallenge(ctx context.Context) error {
	return c.DoProto(ctx, http.MethodDelete, "/api/auth/mfa", nil, nil)
}

// BeginMFAPasskey initiates a Passkey/FIDO2 second-factor challenge.
func (c *Client) BeginMFAPasskey(ctx context.Context) (*pb.MFAPasskeyBeginResponse, error) {
	var resp pb.MFAPasskeyBeginResponse
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/mfa/passkey/begin", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// FinishMFAPasskey finishes a Passkey/FIDO2 second-factor challenge using the assertion response.
func (c *Client) FinishMFAPasskey(ctx context.Context, credential []byte) (*pb.SessionDetails, error) {
	req := &pb.MFAPasskeyFinishRequest{Credential: credential}
	var resp pb.SessionDetails
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/mfa/passkey/finish", req, &resp); err != nil {
		return nil, err
	}
	if resp.SessionToken != "" {
		c.sessionID = resp.SessionToken
	}
	return &resp, nil
}

// GetProfileSecurity retrieves private security settings for the authenticated account.
func (c *Client) GetProfileSecurity(ctx context.Context) (*pb.AccountSecurityResponse, error) {
	var resp pb.AccountSecurityResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile/security", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateMFASettings updates multi-factor authentication preferences.
func (c *Client) UpdateMFASettings(ctx context.Context, req *pb.UpdateMFASettingsRequest) (*pb.AccountSecurityResponse, error) {
	var resp pb.AccountSecurityResponse
	if err := c.DoProto(ctx, http.MethodPut, "/api/auth/profile/mfa", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BeginTOTPSetup generates a new TOTP secret and setup URI/QR.
func (c *Client) BeginTOTPSetup(ctx context.Context) (*pb.TOTPSetupResponse, error) {
	var resp pb.TOTPSetupResponse
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/mfa/totp/begin", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ConfirmTOTPSetup verifies and activates a newly configured TOTP authenticator.
func (c *Client) ConfirmTOTPSetup(ctx context.Context, id, code string) (*pb.AccountSecurityResponse, error) {
	req := &pb.TOTPConfirmRequest{Id: id, Code: code}
	var resp pb.AccountSecurityResponse
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/mfa/totp/confirm", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdatePassword changes the account's password.
func (c *Client) UpdatePassword(ctx context.Context, req *pb.UpdatePasswordRequest) (*pb.StatusOk, error) {
	var resp pb.StatusOk
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/password", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// VerifySecurityMutation exchanges a TOTP or passkey challenge for an ephemeral mutation proof.
func (c *Client) VerifySecurityMutation(ctx context.Context, req *pb.SecurityVerificationRequest) (*pb.SecurityVerificationResponse, error) {
	var resp pb.SecurityVerificationResponse
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/security/verify", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetProfileLocale retrieves the authenticated user's preferred interface locale.
func (c *Client) GetProfileLocale(ctx context.Context) (*pb.UserProfileLocaleResponse, error) {
	var resp pb.UserProfileLocaleResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile/locale", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateProfileLocale updates the authenticated user's preferred interface locale.
func (c *Client) UpdateProfileLocale(ctx context.Context, locale, userID string) (*pb.UserProfileLocaleResponse, error) {
	req := &pb.UpdateUserProfileLocaleRequest{Locale: locale, UserId: userID}
	var resp pb.UserProfileLocaleResponse
	if err := c.DoProto(ctx, http.MethodPut, "/api/auth/profile/locale", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// EmailLoginChallenge requests a one-time verification challenge sent via email.
func (c *Client) EmailLoginChallenge(ctx context.Context, email string) (*pb.StatusOk, error) {
	req := &pb.EmailLoginRequest{
		Email: email,
	}
	var resp pb.StatusOk
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/login/email/challenge", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetSessionDetails retrieves details about the active authenticated user/session.
func (c *Client) GetSessionDetails(ctx context.Context) (*pb.SessionDetails, error) {
	var resp pb.SessionDetails
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/me", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Logout terminates the current session.
func (c *Client) Logout(ctx context.Context) error {
	var resp pb.StatusOk
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/logout", nil, &resp); err != nil {
		return err
	}
	c.sessionID = ""
	return nil
}

// GetPasswordResetStatus checks whether password recovery via email is currently enabled.
func (c *Client) GetPasswordResetStatus(ctx context.Context) (*pb.PasswordResetStatusResponse, error) {
	var resp pb.PasswordResetStatusResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/password-reset/status", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RequestPasswordReset initiates an email password reset request and returns a mail delivery receipt.
func (c *Client) RequestPasswordReset(ctx context.Context, email string) (*pb.MailReceipt, error) {
	req := &pb.PasswordResetRequest{Email: email}
	var resp pb.MailReceipt
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/password-reset/request", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ConfirmPasswordReset submits the reset verification code and updates the account password.
func (c *Client) ConfirmPasswordReset(ctx context.Context, email, code, newPassword string) (*pb.PasswordResetConfirmResponse, error) {
	req := &pb.PasswordResetConfirmRequest{
		Email:       email,
		Code:        code,
		NewPassword: newPassword,
	}
	var resp pb.PasswordResetConfirmResponse
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/password-reset/confirm", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAccountIPBans retrieves all IP addresses banned for the caller's account.
func (c *Client) ListAccountIPBans(ctx context.Context) (*pb.AccountIPBansResponse, error) {
	var resp pb.AccountIPBansResponse
	if err := c.DoProto(ctx, http.MethodGet, "/api/auth/profile/ip-bans", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// BanAccountIP bans an IP address on the caller's account.
func (c *Client) BanAccountIP(ctx context.Context, ip string, username string) (*pb.StatusOk, error) {
	req := &pb.BanAccountIPRequest{
		Ip:       ip,
		Username: username,
	}
	var resp pb.StatusOk
	if err := c.DoProto(ctx, http.MethodPost, "/api/auth/profile/ip-bans", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UnbanAccountIP lifts an IP address suspension on the caller's account.
func (c *Client) UnbanAccountIP(ctx context.Context, ip string) (*pb.StatusOk, error) {
	reqPath := fmt.Sprintf("/api/auth/profile/ip-bans?ip=%s", url.QueryEscape(ip))
	var resp pb.StatusOk
	if err := c.DoProto(ctx, http.MethodDelete, reqPath, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
