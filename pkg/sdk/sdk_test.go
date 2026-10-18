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
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/MoeForge/moego/base64"
	"google.golang.org/protobuf/proto"

	"github.com/404Setup/RenoP/pkg/pb"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newMockHTTPClient(fn roundTripFunc) *http.Client {
	return &http.Client{
		Transport: fn,
		Timeout:   10 * time.Second,
	}
}

func TestClientInitializationAndOptions(t *testing.T) {
	_, err := NewClient("")
	if err == nil {
		t.Fatal("expected error for empty base URL")
	}

	_, err = NewClient("ftp://invalid-scheme")
	if err == nil {
		t.Fatal("expected error for unsupported scheme")
	}

	client, err := NewClient("https://renop.example.com",
		WithToken("test-token"),
		WithSession("test-session"),
		WithSecurityVerification("proof-xyz"),
		WithTimeout(10*time.Second),
		WithHeader("X-Custom", "value"),
	)
	if err != nil {
		t.Fatalf("unexpected error creating client: %v", err)
	}

	if client.token != "test-token" {
		t.Errorf("got token %s, want test-token", client.token)
	}
	if client.sessionID != "test-session" {
		t.Errorf("got session %s, want test-session", client.sessionID)
	}
	if client.securityVerification != "proof-xyz" {
		t.Errorf("got securityVerification %s, want proof-xyz", client.securityVerification)
	}
	if client.httpClient.Timeout != 10*time.Second {
		t.Errorf("got timeout %v, want 10s", client.httpClient.Timeout)
	}
	if client.headers.Get("X-Custom") != "value" {
		t.Errorf("got header %s, want value", client.headers.Get("X-Custom"))
	}
}

func TestClientProtobufExchange(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Accept") != ProtobufContentType {
			t.Errorf("expected Accept %s, got %s", ProtobufContentType, r.Header.Get("Accept"))
		}
		if r.Header.Get("Authorization") != "Bearer test-api-token" {
			t.Errorf("expected Bearer authorization, got %s", r.Header.Get("Authorization"))
		}

		if r.URL.Path == "/api/auth/me" {
			data, err := proto.Marshal(&pb.SessionDetails{
				UserId:       "user-1",
				SessionToken: "token-1",
				Profile: &pb.UserProfileDto{
					Username: "alice",
				},
			})
			if err != nil {
				return &http.Response{StatusCode: 500, Body: io.NopCloser(bytes.NewReader([]byte(err.Error())))}, nil
			}
			header := make(http.Header)
			header.Set("Content-Type", ProtobufContentType)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		if r.URL.Path == "/api/messages" {
			data, err := proto.Marshal(&pb.UserMessageList{
				Messages: []*pb.UserMessageDto{
					{Id: "msg-1", Title: "Welcome", Body: "Hello Alice"},
				},
				UnreadCount: 1,
			})
			if err != nil {
				return &http.Response{StatusCode: 500, Body: io.NopCloser(bytes.NewReader([]byte(err.Error())))}, nil
			}
			header := make(http.Header)
			header.Set("Content-Type", ProtobufContentType)
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		if r.URL.Path == "/api/error" {
			header := make(http.Header)
			header.Set("X-Renop-Error-Code", "RATE_LIMITED")
			header.Set("Content-Type", ProtobufContentType)
			data, _ := proto.Marshal(&pb.ErrorMessage{
				Error: "Too many requests",
			})
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.test",
		WithToken("test-api-token"),
		WithHTTPClient(mockClient),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	ctx := context.Background()

	// Test GetSessionDetails
	session, err := client.GetSessionDetails(ctx)
	if err != nil {
		t.Fatalf("GetSessionDetails failed: %v", err)
	}
	if session.UserId != "user-1" || session.Profile.Username != "alice" {
		t.Errorf("unexpected session details: %+v", session)
	}

	// Test ListMessages
	list, err := client.ListMessages(ctx, 10, "")
	if err != nil {
		t.Fatalf("ListMessages failed: %v", err)
	}
	if len(list.Messages) != 1 || list.Messages[0].Id != "msg-1" {
		t.Errorf("unexpected message list: %+v", list)
	}
	if list.UnreadCount != 1 {
		t.Errorf("got unread count %d, want 1", list.UnreadCount)
	}

	// Test structured APIError
	var dummy pb.StatusOk
	err = client.DoProto(ctx, http.MethodGet, "/api/error", nil, &dummy)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var apiErr *APIError
	ok := errors.As(err, &apiErr)
	if !ok {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests {
		t.Errorf("got status %d, want 429", apiErr.StatusCode)
	}
	if apiErr.Code != "RATE_LIMITED" {
		t.Errorf("got code %s, want RATE_LIMITED", apiErr.Code)
	}
}

func TestClientSessionAuth(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Session my-session-id" {
			t.Errorf("expected Session authorization, got %s", r.Header.Get("Authorization"))
		}
		cookie, err := r.Cookie("renop_session")
		if err != nil || cookie.Value != "my-session-id" {
			t.Errorf("missing or invalid renop_session cookie")
		}

		if r.URL.Path == "/api/auth/login/public-key" {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(bytes.NewReader(nil)),
			}, nil
		}

		if r.Body != nil {
			body, _ := io.ReadAll(r.Body)
			var req pb.LoginRequest
			_ = proto.Unmarshal(body, &req)
		}

		data, _ := proto.Marshal(&pb.SessionDetails{
			SessionToken: "new-session-id",
			UserId:       "user-1",
		})
		header := make(http.Header)
		header.Set("Content-Type", ProtobufContentType)
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     header,
			Body:       io.NopCloser(bytes.NewReader(data)),
		}, nil
	})

	client, err := NewClient("https://renop.test",
		WithSession("my-session-id"),
		WithHTTPClient(mockClient),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	session, err := client.Login(context.Background(), "alice", "secret123")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if session.SessionToken != "new-session-id" {
		t.Errorf("unexpected session token: %+v", session)
	}
	if client.sessionID != "new-session-id" {
		t.Errorf("session ID was not updated on client, got %s", client.sessionID)
	}
}

func TestClientMFAChallengeAndTOTP(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		header := make(http.Header)
		header.Set("Content-Type", ProtobufContentType)

		if r.URL.Path == "/api/auth/login" {
			header.Set("X-Renop-Error-Code", "MFA_REQUIRED")
			data, _ := proto.Marshal(&pb.MFAChallengeResponse{
				Totp:      true,
				Passkey:   false,
				ExpiresAt: time.Now().Add(5 * time.Minute).UnixMilli(),
			})
			return &http.Response{
				StatusCode: http.StatusUnauthorized,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		if r.URL.Path == "/api/auth/mfa/totp" {
			body, _ := io.ReadAll(r.Body)
			var req pb.MFAVerifyTOTPRequest
			if err := proto.Unmarshal(body, &req); err != nil {
				t.Fatalf("failed to unmarshal totp request: %v", err)
			}
			if req.Code != "123456" {
				t.Errorf("unexpected code %s, want 123456", req.Code)
			}
			data, _ := proto.Marshal(&pb.SessionDetails{
				SessionToken: "totp-session-token",
				UserId:       "user-alice",
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.test", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()

	// Initial login returns MFARequiredError
	_, err = client.Login(ctx, "alice", "mypassword")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	var mfaErr *MFARequiredError
	ok := errors.As(err, &mfaErr)
	if !ok {
		t.Fatalf("expected *MFARequiredError, got %T: %v", err, err)
	}
	if mfaErr.Challenge == nil || !mfaErr.Challenge.Totp {
		t.Fatalf("unexpected challenge: %+v", mfaErr.Challenge)
	}

	// Verify TOTP completes sign-in
	session, err := client.VerifyMFATOTP(ctx, "123456")
	if err != nil {
		t.Fatalf("VerifyMFATOTP failed: %v", err)
	}
	if session.SessionToken != "totp-session-token" || session.UserId != "user-alice" {
		t.Errorf("unexpected session: %+v", session)
	}
	if client.sessionID != "totp-session-token" {
		t.Errorf("client session was not updated: %s", client.sessionID)
	}
}

func TestClientLoginWithEncryption(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA test key: %v", err)
	}
	spkiDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("failed to marshal SPKI key: %v", err)
	}
	spkiB64 := base64.StdEncoding.EncodeToString(spkiDER)

	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		header := make(http.Header)
		header.Set("Content-Type", ProtobufContentType)

		if r.URL.Path == "/api/auth/login/public-key" {
			data, _ := proto.Marshal(&pb.LoginPublicKeyResponse{
				PublicKey: spkiB64,
				Algorithm: "RSA-OAEP-256",
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		if r.URL.Path == "/api/auth/login" {
			body, _ := io.ReadAll(r.Body)
			var req pb.LoginRequest
			if err := proto.Unmarshal(body, &req); err != nil {
				t.Fatalf("failed to unmarshal LoginRequest: %v", err)
			}
			if req.Name != "bob" {
				t.Errorf("expected name bob, got %s", req.Name)
			}
			if req.EncryptedSecret == "" {
				t.Error("expected non-empty encrypted secret")
			}
			if req.Secret != "" {
				t.Error("expected empty plaintext secret when encrypted")
			}

			data, _ := proto.Marshal(&pb.SessionDetails{
				SessionToken: "encrypted-login-token",
				UserId:       "user-bob",
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.test", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	session, err := client.LoginWithEncryption(context.Background(), "bob", "topsecret")
	if err != nil {
		t.Fatalf("LoginWithEncryption failed: %v", err)
	}
	if session.SessionToken != "encrypted-login-token" {
		t.Errorf("unexpected session: %+v", session)
	}
}

func TestClientSecurityVerification(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		header := make(http.Header)
		header.Set("Content-Type", ProtobufContentType)

		if r.URL.Path == "/api/auth/profile/security/verify" {
			body, _ := io.ReadAll(r.Body)
			var req pb.SecurityVerificationRequest
			if err := proto.Unmarshal(body, &req); err != nil {
				t.Fatalf("failed to unmarshal SecurityVerificationRequest: %v", err)
			}
			if req.TotpCode != "654321" || req.Factor != "totp" {
				t.Errorf("unexpected request: %+v", req.String())
			}
			data, _ := proto.Marshal(&pb.SecurityVerificationResponse{
				VerificationId: "verified-proof-123",
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.test", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	resp, err := client.VerifySecurityMutation(context.Background(), &pb.SecurityVerificationRequest{
		Factor:   "totp",
		TotpCode: "654321",
		Method:   "POST",
		Path:     "/api/auth/profile/api-tokens",
	})
	if err != nil {
		t.Fatalf("VerifySecurityMutation failed: %v", err)
	}
	if resp.VerificationId != "verified-proof-123" {
		t.Errorf("unexpected verification ID: %s", resp.VerificationId)
	}
}

func TestClientUsersAndSystem(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		header := make(http.Header)
		header.Set("Content-Type", ProtobufContentType)

		if r.URL.Path == "/api/status/instance" {
			data, _ := proto.Marshal(&pb.InstanceStatus{
				Version: "2.0.0",
				Uptime:  100,
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		if r.URL.Path == "/api/settings/registration" {
			data, _ := proto.Marshal(&pb.RegistrationConfig{
				Enabled: true,
				IpLimit: 5,
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		if r.URL.Path == "/api/auth/profile" {
			data, _ := proto.Marshal(&pb.UserProfileDto{
				Username: "charlie",
				Nickname: "CharlieDev",
			})
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(bytes.NewReader(data)),
			}, nil
		}

		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.test", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()

	status, err := client.GetInstanceStatus(ctx)
	if err != nil {
		t.Fatalf("GetInstanceStatus failed: %v", err)
	}
	if status.Version != "2.0.0" || status.Uptime != 100 {
		t.Errorf("unexpected status: %+v", status)
	}

	reg, err := client.GetRegistrationSettings(ctx)
	if err != nil {
		t.Fatalf("GetRegistrationSettings failed: %v", err)
	}
	if !reg.Enabled || reg.IpLimit != 5 {
		t.Errorf("unexpected reg settings: %+v", reg)
	}

	profile, err := client.GetOwnProfile(ctx)
	if err != nil {
		t.Fatalf("GetOwnProfile failed: %v", err)
	}
	if profile.Username != "charlie" || profile.Nickname != "CharlieDev" {
		t.Errorf("unexpected profile: %+v", profile)
	}
}

func TestPublicationQuotaAndStatisticsMethods(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		header := make(http.Header)
		header.Set("Content-Type", ProtobufContentType)

		switch r.URL.Path {
		case "/api/publication-quota":
			data, _ := proto.Marshal(&pb.PublicationQuotaStatus{
				ByteLimit: 1048576,
				BytesUsed: 524288,
				OwnerType: "user",
			})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/publication-quota/users/alice":
			if r.Method == http.MethodPut {
				var req pb.PublicationQuotaOverrideRequest
				body, _ := io.ReadAll(r.Body)
				_ = proto.Unmarshal(body, &req)
				data, _ := proto.Marshal(&pb.PublicationQuotaStatus{
					ByteLimit: req.GetByteLimit(),
					OwnerType: "user",
				})
				return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
			data, _ := proto.Marshal(&pb.PublicationQuotaStatus{
				ByteLimit: 2097152,
				OwnerType: "user",
			})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/publication-quota/super-teams/alpha":
			data, _ := proto.Marshal(&pb.PublicationQuotaStatus{
				ByteLimit: 5242880,
				OwnerType: "super_team",
			})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/statistics":
			data, _ := proto.Marshal(&pb.DownloadStatisticsPage{
				Total: 100,
				Limit: 20,
				Records: []*pb.DownloadStatisticRecord{
					{Repository: "test-repo", Package: "test-pkg", Count: 42},
				},
			})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/auth/password-reset/status":
			data, _ := proto.Marshal(&pb.PasswordResetStatusResponse{Enabled: true})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/auth/password-reset/request":
			data, _ := proto.Marshal(&pb.MailReceipt{Id: "job-1", Ticket: "ticket-1", Status: "queued"})
			return &http.Response{StatusCode: http.StatusAccepted, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/auth/password-reset/confirm":
			data, _ := proto.Marshal(&pb.PasswordResetConfirmResponse{Status: "ok", Username: "alice"})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/settings/super-teams":
			data, _ := proto.Marshal(&pb.SuperTeamConfig{
				CreateLimit: 10,
				JoinLimit:   20,
			})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil

		case "/api/settings/publication-quota":
			data, _ := proto.Marshal(&pb.PublicationQuotaConfig{
				ByteLimit: 1048576,
				Period:    "lifetime",
			})
			return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(bytes.NewReader(data))}, nil
		}

		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.test", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}

	ctx := context.Background()

	// Quota methods
	quota, err := client.GetOwnPublicationQuota(ctx)
	if err != nil || quota.ByteLimit != 1048576 {
		t.Fatalf("GetOwnPublicationQuota failed: %v, quota: %+v", err, quota)
	}

	userQuota, err := client.GetUserPublicationQuota(ctx, "alice")
	if err != nil || userQuota.ByteLimit != 2097152 {
		t.Fatalf("GetUserPublicationQuota failed: %v", err)
	}

	byteLimit := int64(4194304)
	setQuota, err := client.SetUserPublicationQuota(ctx, "alice", &pb.PublicationQuotaOverrideRequest{ByteLimit: &byteLimit})
	if err != nil || setQuota.ByteLimit != 4194304 {
		t.Fatalf("SetUserPublicationQuota failed: %v", err)
	}

	teamQuota, err := client.GetSuperTeamPublicationQuota(ctx, "alpha")
	if err != nil || teamQuota.ByteLimit != 5242880 {
		t.Fatalf("GetSuperTeamPublicationQuota failed: %v", err)
	}

	quotaCfg, err := client.GetPublicationQuotaSettings(ctx)
	if err != nil || quotaCfg.ByteLimit != 1048576 {
		t.Fatalf("GetPublicationQuotaSettings failed: %v", err)
	}

	// Statistics methods
	stats, err := client.GetStatistics(ctx, 1, 20)
	if err != nil || stats.Total != 100 || len(stats.Records) != 1 {
		t.Fatalf("GetStatistics failed: %v", err)
	}

	// Password reset methods
	pwStatus, err := client.GetPasswordResetStatus(ctx)
	if err != nil || !pwStatus.Enabled {
		t.Fatalf("GetPasswordResetStatus failed: %v", err)
	}

	receipt, err := client.RequestPasswordReset(ctx, "alice@example.com")
	if err != nil || receipt.Id != "job-1" {
		t.Fatalf("RequestPasswordReset failed: %v", err)
	}

	confirm, err := client.ConfirmPasswordReset(ctx, "alice@example.com", "code123", "new-pass-456")
	if err != nil || confirm.Status != "ok" || confirm.Username != "alice" {
		t.Fatalf("ConfirmPasswordReset failed: %v", err)
	}

	// Super team settings
	teamCfg, err := client.GetSuperTeamSettings(ctx)
	if err != nil || teamCfg.CreateLimit != 10 {
		t.Fatalf("GetSuperTeamSettings failed: %v", err)
	}
}

func TestAccountBanRetentionAndIPBans(t *testing.T) {
	mockClient := newMockHTTPClient(func(req *http.Request) (*http.Response, error) {
		switch req.URL.Path {
		case "/api/users/bob/ban":
			if req.Method == http.MethodGet {
				resp := &pb.AccountBanStatus{
					Ban: &pb.AccountBan{
						Reason:     "Spamming repository",
						ReasonCode: "spam",
					},
					IpCount:       2,
					ProtectedRole: false,
				}
				data, _ := proto.Marshal(resp)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(data)),
					Header:     http.Header{"Content-Type": []string{"application/x-protobuf"}},
				}, nil
			}
			if req.Method == http.MethodPut {
				resp := &pb.AccountBanResponse{
					Ban: &pb.AccountBan{
						Reason:     "Spamming repository",
						ReasonCode: "spam",
					},
				}
				data, _ := proto.Marshal(resp)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(data)),
					Header:     http.Header{"Content-Type": []string{"application/x-protobuf"}},
				}, nil
			}
			if req.Method == http.MethodDelete {
				return &http.Response{
					StatusCode: http.StatusNoContent,
					Body:       io.NopCloser(bytes.NewReader(nil)),
					Header:     http.Header{},
				}, nil
			}
		case "/api/users/bob/retention":
			resp := &pb.AccountRetirementStatus{
				Username:       "bob",
				DeletedAt:      100000,
				EmailReleaseAt: 200000,
				AuditPurgeAt:   300000,
			}
			data, _ := proto.Marshal(resp)
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(bytes.NewReader(data)),
				Header:     http.Header{"Content-Type": []string{"application/x-protobuf"}},
			}, nil
		case "/api/users/bob/retention/email", "/api/users/bob/retention/audit":
			return &http.Response{
				StatusCode: http.StatusNoContent,
				Body:       io.NopCloser(bytes.NewReader(nil)),
				Header:     http.Header{},
			}, nil
		case "/api/auth/profile/ip-bans":
			if req.Method == http.MethodGet {
				resp := &pb.AccountIPBansResponse{
					Ips: []string{"192.168.1.1", "10.0.0.1"},
				}
				data, _ := proto.Marshal(resp)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(data)),
					Header:     http.Header{"Content-Type": []string{"application/x-protobuf"}},
				}, nil
			}
			if req.Method == http.MethodPost {
				resp := &pb.StatusOk{Status: "ok"}
				data, _ := proto.Marshal(resp)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(data)),
					Header:     http.Header{"Content-Type": []string{"application/x-protobuf"}},
				}, nil
			}
			if req.Method == http.MethodDelete {
				resp := &pb.StatusOk{Status: "ok"}
				data, _ := proto.Marshal(resp)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(data)),
					Header:     http.Header{"Content-Type": []string{"application/x-protobuf"}},
				}, nil
			}
		}
		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.example.com", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	ctx := context.Background()

	// Ban status
	banStatus, err := client.GetAccountBanStatus(ctx, "bob")
	if err != nil || banStatus.Ban == nil || banStatus.Ban.ReasonCode != "spam" {
		t.Fatalf("GetAccountBanStatus failed: %v", err)
	}

	// Set ban
	banResp, err := client.SetAccountBan(ctx, "bob", &pb.AccountBanRequest{
		Reason:     "Spamming repository",
		ReasonCode: "spam",
	})
	if err != nil || banResp.Ban == nil || banResp.Ban.ReasonCode != "spam" {
		t.Fatalf("SetAccountBan failed: %v", err)
	}

	// Lift ban
	if err := client.LiftAccountBan(ctx, "bob"); err != nil {
		t.Fatalf("LiftAccountBan failed: %v", err)
	}

	// Retention
	retention, err := client.GetAccountRetention(ctx, "bob")
	if err != nil || retention.Username != "bob" || retention.DeletedAt != 100000 {
		t.Fatalf("GetAccountRetention failed: %v", err)
	}

	if err := client.ReleaseAccountEmail(ctx, "bob"); err != nil {
		t.Fatalf("ReleaseAccountEmail failed: %v", err)
	}

	if err := client.PurgeAccountAudit(ctx, "bob"); err != nil {
		t.Fatalf("PurgeAccountAudit failed: %v", err)
	}

	// IP bans
	ipBans, err := client.ListAccountIPBans(ctx)
	if err != nil || len(ipBans.Ips) != 2 {
		t.Fatalf("ListAccountIPBans failed: %v", err)
	}

	banIP, err := client.BanAccountIP(ctx, "10.0.0.2", "bob")
	if err != nil || banIP.Status != "ok" {
		t.Fatalf("BanAccountIP failed: %v", err)
	}

	unbanIP, err := client.UnbanAccountIP(ctx, "10.0.0.2")
	if err != nil || unbanIP.Status != "ok" {
		t.Fatalf("UnbanAccountIP failed: %v", err)
	}
}

func TestSuperTeamsMethods(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/api/super-teams":
			if r.Method == http.MethodGet {
				data, _ := proto.Marshal(&pb.SuperTeamListResponse{
					Teams: []*pb.SuperTeamDto{{Prefix: "alpha", Name: "Alpha Team"}},
					Total: 1,
				})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			} else if r.Method == http.MethodPost {
				data, _ := proto.Marshal(&pb.SuperTeamDetailsResponse{
					Team: &pb.SuperTeamDto{Prefix: "alpha", Name: "Alpha Team"},
				})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
		case "/api/super-teams/team-1":
			if r.Method == http.MethodGet || r.Method == http.MethodPut {
				data, _ := proto.Marshal(&pb.SuperTeamDetailsResponse{
					Team: &pb.SuperTeamDto{Prefix: "alpha", Name: "Alpha Team"},
				})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			} else if r.Method == http.MethodDelete {
				data, _ := proto.Marshal(&pb.StatusOk{Status: "ok"})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
		case "/api/super-teams/limits":
			data, _ := proto.Marshal(&pb.SuperTeamLimitStatus{CreateLimit: 5, JoinLimit: 10})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		case "/api/super-teams/memberships":
			data, _ := proto.Marshal(&pb.UserSuperTeamsResponse{Teams: []*pb.UserSuperTeamMembershipDto{{Prefix: "team-1"}}})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		}
		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.example.com", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	ctx := context.Background()

	list, err := client.ListSuperTeams(ctx, 10, 0)
	if err != nil || len(list.Teams) != 1 || list.Teams[0].Prefix != "alpha" {
		t.Fatalf("ListSuperTeams failed: %v", err)
	}

	team, err := client.GetSuperTeam(ctx, "team-1")
	if err != nil || team.Team.Prefix != "alpha" {
		t.Fatalf("GetSuperTeam failed: %v", err)
	}

	created, err := client.CreateSuperTeam(ctx, &pb.CreateSuperTeamRequest{Prefix: "alpha", Name: "Alpha Team"})
	if err != nil || created.Team.Prefix != "alpha" {
		t.Fatalf("CreateSuperTeam failed: %v", err)
	}

	updated, err := client.UpdateSuperTeam(ctx, "team-1", &pb.UpdateSuperTeamRequest{Name: "Alpha Team"})
	if err != nil || updated.Team.Name != "Alpha Team" {
		t.Fatalf("UpdateSuperTeam failed: %v", err)
	}

	if err := client.DeleteSuperTeam(ctx, "team-1"); err != nil {
		t.Fatalf("DeleteSuperTeam failed: %v", err)
	}

	limits, err := client.GetSuperTeamLimits(ctx)
	if err != nil || limits.CreateLimit != 5 {
		t.Fatalf("GetSuperTeamLimits failed: %v", err)
	}

	memberships, err := client.GetUserSuperTeams(ctx)
	if err != nil || len(memberships.Teams) != 1 {
		t.Fatalf("GetUserSuperTeams failed: %v", err)
	}
}

func TestTicketsMethods(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/api/tickets":
			if r.Method == http.MethodGet {
				data, _ := proto.Marshal(&pb.ReviewTaskListResponse{
					Tasks: []*pb.ReviewTaskDto{{Id: "t-1", Title: "Issue 1", Status: "open"}},
					Total: 1,
				})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			} else if r.Method == http.MethodPost {
				data, _ := proto.Marshal(&pb.ReviewTaskDto{Id: "t-1", Title: "Created", Status: "open"})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
		case "/api/tickets/t-1":
			data, _ := proto.Marshal(&pb.ReviewTaskDto{Id: "t-1", Title: "Issue 1", Status: "open"})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		case "/api/tickets/t-1/action":
			data, _ := proto.Marshal(&pb.ReviewTaskDto{Id: "t-1", Status: "claimed"})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		case "/api/tickets/t-1/decision":
			data, _ := proto.Marshal(&pb.ReviewTaskDto{Id: "t-1", Status: "approved"})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		case "/api/tickets/t-1/files":
			data, _ := proto.Marshal(&pb.ReviewFileListResponse{Files: []*pb.ReviewFileDto{{Name: "artifact.tar.gz"}}})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		case "/api/tickets/t-1/messages":
			if r.Method == http.MethodGet {
				data, _ := proto.Marshal(&pb.ReviewMessageListResponse{Messages: []*pb.ReviewMessageDto{{Id: "m-1", Body: "Hello"}}})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			} else if r.Method == http.MethodPost {
				data, _ := proto.Marshal(&pb.ReviewMessageDto{Id: "m-2", Body: "Reply"})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
		}
		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.example.com", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	ctx := context.Background()

	list, err := client.ListTickets(ctx, ListTicketsOptions{View: "reviewer"})
	if err != nil || len(list.Tasks) != 1 || list.Tasks[0].Id != "t-1" {
		t.Fatalf("ListTickets failed: %v", err)
	}

	ticket, err := client.GetTicket(ctx, "t-1")
	if err != nil || ticket.Id != "t-1" {
		t.Fatalf("GetTicket failed: %v", err)
	}

	created, err := client.CreateTicket(ctx, &pb.CreateTicketRequest{Title: "New ticket"})
	if err != nil || created.Id != "t-1" {
		t.Fatalf("CreateTicket failed: %v", err)
	}

	acted, err := client.TicketAction(ctx, "t-1", &pb.TicketActionRequest{Action: "claim"})
	if err != nil || acted.Status != "claimed" {
		t.Fatalf("TicketAction failed: %v", err)
	}

	decided, err := client.ReviewDecision(ctx, "t-1", &pb.ReviewDecisionRequest{Decision: "approve"})
	if err != nil || decided.Status != "approved" {
		t.Fatalf("ReviewDecision failed: %v", err)
	}

	files, err := client.ListTicketFiles(ctx, "t-1")
	if err != nil || len(files.Files) != 1 {
		t.Fatalf("ListTicketFiles failed: %v", err)
	}

	msgs, err := client.ListTicketMessages(ctx, "t-1", "", 20)
	if err != nil || len(msgs.Messages) != 1 {
		t.Fatalf("ListTicketMessages failed: %v", err)
	}

	msg, err := client.CreateTicketMessage(ctx, "t-1", &pb.CreateReviewMessageRequest{Body: "Reply"})
	if err != nil || msg.Body != "Reply" {
		t.Fatalf("CreateTicketMessage failed: %v", err)
	}
}

func TestAuditAndGPGMethods(t *testing.T) {
	mockClient := newMockHTTPClient(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/api/auth/profile/audit-logs":
			if r.Method == http.MethodGet {
				data, _ := proto.Marshal(&pb.AuditLogList{
					Logs:  []*pb.AuditLogEntryDto{{Id: 1, Action: "login", Username: "alice"}},
					Total: 1,
				})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			} else if r.Method == http.MethodDelete {
				data, _ := proto.Marshal(&pb.StatusOk{Status: "ok"})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
		case "/api/auth/logs":
			data, _ := proto.Marshal(&pb.AuditLogList{
				Logs:  []*pb.AuditLogEntryDto{{Id: 2, Action: "user_ban", Username: "admin"}},
				Total: 1,
			})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		case "/api/auth/profile/gpg":
			if r.Method == http.MethodGet {
				data, _ := proto.Marshal(&pb.GpgKeyList{Keys: []*pb.GpgKeyDto{{KeyId: "KEY123", Fingerprint: "FP123"}}})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			} else if r.Method == http.MethodPost {
				data, _ := proto.Marshal(&pb.StatusOk{Status: "ok"})
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
			}
		case "/api/auth/profile/gpg/FP123":
			data, _ := proto.Marshal(&pb.StatusOk{Status: "ok"})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		case "/api/auth/profile/gpg/releases":
			data, _ := proto.Marshal(&pb.GpgReleaseList{Releases: []*pb.GpgReleaseDto{{Repository: "maven", ArtifactPath: "pkg"}}})
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {ProtobufContentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
		}
		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewReader(nil))}, nil
	})

	client, err := NewClient("https://renop.example.com", WithHTTPClient(mockClient))
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}
	ctx := context.Background()

	selfLogs, err := client.GetSelfAuditLogs(ctx, 1, 10)
	if err != nil || len(selfLogs.Logs) != 1 || selfLogs.Logs[0].Action != "login" {
		t.Fatalf("GetSelfAuditLogs failed: %v", err)
	}

	globalLogs, err := client.GetGlobalAuditLogs(ctx, 1, 20)
	if err != nil || len(globalLogs.Logs) != 1 || globalLogs.Logs[0].Action != "user_ban" {
		t.Fatalf("GetGlobalAuditLogs failed: %v", err)
	}

	if err := client.DeleteSelfAuditLogs(ctx); err != nil {
		t.Fatalf("DeleteSelfAuditLogs failed: %v", err)
	}

	keys, err := client.ListGPGKeys(ctx)
	if err != nil || len(keys.Keys) != 1 || keys.Keys[0].KeyId != "KEY123" {
		t.Fatalf("ListGPGKeys failed: %v", err)
	}

	if err := client.AddGPGKey(ctx, &pb.GpgKeyReferenceRequest{KeyId: "KEY123"}); err != nil {
		t.Fatalf("AddGPGKey failed: %v", err)
	}

	if err := client.DeleteGPGKey(ctx, "FP123"); err != nil {
		t.Fatalf("DeleteGPGKey failed: %v", err)
	}

	releases, err := client.ListGPGReleases(ctx, 10, 0)
	if err != nil || len(releases.Releases) != 1 {
		t.Fatalf("ListGPGReleases failed: %v", err)
	}
}
