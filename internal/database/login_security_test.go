/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package database

import (
	"testing"
	"time"

	"renop/internal/core"
	"renop/internal/security"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestRetirementErasesSecurityAndRejectsResurrection(t *testing.T) {
	db := newAccountRetirementDB(t)
	now := time.Now().UnixMilli()
	require.NoError(t, db.UpdateLoginSecurity("alice", func(profile *security.LoginProfile) error {
		profile.Learn(security.Location{IP: "192.0.2.1"}, now)
		return nil
	}))
	_, err := db.UpdateAccountEmail("alice", "alice@example.com", now)
	require.NoError(t, err)
	require.NoError(t, db.SaveAuditLog(&core.AuditLogEntry{Username: "alice", Operator: "alice", Action: "LOGIN", CreatedAt: now}))
	account, err := db.GetUserProfile("alice")
	require.NoError(t, err)
	payload, err := proto.Marshal(&pb.TrafficDeductionLog{Id: "alice-log", UserId: account.UserID, Username: "alice", Ip: "192.0.2.1", CreatedAt: now})
	require.NoError(t, err)
	require.NoError(t, db.SaveTrafficLog(core.TrafficLogRecord{ID: "alice-log", Payload: payload, CreatedAt: now}, now-1))
	_, err = db.UpdateTrafficSubject("user-id:"+account.UserID, func([]byte) ([]byte, error) { return nil, nil })
	require.NoError(t, err)
	require.NoError(t, db.RetireAccountWithErasure("alice", now+1))
	status, err := db.GetAccountRetirementStatus("alice")
	require.NoError(t, err)
	require.Equal(t, now+1, status.EmailReleasedAt)
	require.Equal(t, now+1, status.AuditPurgedAt)
	for _, table := range []string{"user_login_security", "user_email_addresses", "user_account_security", "audit_logs", "traffic_deduction_logs", "traffic_subjects"} {
		var count int
		require.NoError(t, db.QueryRow("SELECT COUNT(*) FROM "+table).Scan(&count))
		require.Zero(t, count, table)
	}
	require.ErrorIs(t, db.UpdateLoginSecurity("alice", func(profile *security.LoginProfile) error { profile.ProxyObserved = true; return nil }), core.ErrAccountDeleted)
	require.NoError(t, db.SaveAuditLog(&core.AuditLogEntry{Username: "alice", Operator: "alice", Action: "LOGIN", CreatedAt: now + 2}))
	var count int
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM audit_logs`).Scan(&count))
	require.Zero(t, count)
	require.NoError(t, db.SaveTrafficLog(core.TrafficLogRecord{ID: "alice-log", Payload: payload, CreatedAt: now + 2}, now-1))
	require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM traffic_deduction_logs`).Scan(&count))
	require.Zero(t, count)
	_, err = db.UpdateTrafficSubject("user-id:"+account.UserID, func([]byte) ([]byte, error) { return nil, nil })
	require.ErrorIs(t, err, core.ErrAccountDeleted)
}

func TestTokenMetadataUpdatesPreserveIPPolicy(t *testing.T) {
	db := newAccountRetirementDB(t)
	now := time.Now().UnixMilli()
	session := &core.Session{Username: "alice", PublicID: id.New(), CreatedAt: now}
	session.LastActive.Store(now)
	require.NoError(t, db.SaveSession(session, "token-policy-session"))
	token := &core.APIToken{ID: id.New(), Name: "restricted", Scopes: []string{core.APITokenScopeRepositoryRead}, CreatedAt: now}
	secret, err := core.GenerateAPITokenSecret()
	require.NoError(t, err)
	require.NoError(t, db.CreateAPIToken("alice", token, core.HashAPITokenSecret(secret)))
	policy := &security.IPPolicy{Enabled: true, Rules: []security.Rule{{Kind: "ip", Value: "192.0.2.1"}}}
	require.NoError(t, db.SetAPITokenIPPolicy("alice", token.ID, "token-policy-session", policy))
	updated, err := db.UpdateAPIToken("alice", token.ID, "renamed", token.Scopes, nil)
	require.NoError(t, err)
	require.Equal(t, policy, updated.IPPolicy)
	credential, err := db.GetAPITokenByHash(core.HashAPITokenSecret(secret), "alice")
	require.NoError(t, err)
	require.Equal(t, policy, credential.Token.IPPolicy)
	require.NoError(t, db.DeleteSession("token-policy-session"))
	require.Error(t, db.SetAPITokenIPPolicy("alice", token.ID, "token-policy-session", nil))
}

func TestLoginSecurityMaintenancePersistsExpiry(t *testing.T) {
	db := newAccountRetirementDB(t)
	now := time.Now().UnixMilli()
	require.NoError(t, db.UpdateLoginSecurity("alice", func(profile *security.LoginProfile) error {
		profile.Addresses = []security.KnownAddress{{Location: security.Location{IP: "192.0.2.1"}, Count: 3, LastSeen: now - 91*security.DayMillis}}
		profile.Approvals = []security.DeviceApproval{{Fingerprint: "device", ExpiresAt: now - 1}}
		return nil
	}))
	cursor, err := db.PruneLoginSecurity("", now)
	require.NoError(t, err)
	require.Empty(t, cursor)
	profile, err := db.GetLoginSecurity("alice")
	require.NoError(t, err)
	require.Empty(t, profile.Addresses)
	require.Empty(t, profile.Approvals)
}
