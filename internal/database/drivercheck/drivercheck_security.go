/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package drivercheck

import (
	"errors"
	"reflect"
	"renop/internal/database"
	"strings"

	"google.golang.org/protobuf/proto"

	"renop/internal/core"
	"renop/internal/security"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"
)

func checkLoginSecurity(db *database.DB, suffix string, now int64) error {
	username := "security-" + suffix
	if err := db.SaveToken(&core.AccessToken{Name: username, Permissions: []string{"base"}}); err != nil {
		return err
	}
	sessionID := id.New()
	environment := security.Fingerprint("en-US", "en-US,en", "driver-check", "192.0.2.1")
	session := &core.Session{Username: username, PublicID: sessionID, CreatedAt: now, Environment: environment}
	session.LastActive.Store(now)
	if err := db.SaveSession(session, sessionID); err != nil {
		return err
	}
	stored, err := db.GetSession(sessionID)
	if err != nil || stored == nil || stored.Environment != environment {
		return errorsOrMissing(err, "persisted session environment")
	}
	bound, err := db.BindSessionEnvironment(sessionID, strings.Repeat("b", 64))
	if err != nil || bound != environment {
		return errorsOrMissing(err, "immutable session environment")
	}
	if err := db.UpdateLoginSecurity(username, func(profile *security.LoginProfile) error {
		profile.Addresses = []security.KnownAddress{
			{Location: security.Location{IP: "192.0.2.1", Country: "US"}, Count: 3, LastSeen: now},
			{Location: security.Location{IP: "192.0.2.2"}, Count: 3, LastSeen: now - 91*security.DayMillis},
			{Location: security.Location{IP: "192.0.2.3", Hosting: true}, Count: 3, LastSeen: now},
		}
		profile.Approvals = []security.DeviceApproval{{Fingerprint: environment, ExpiresAt: now - 1}}
		return nil
	}); err != nil {
		return err
	}
	if err := db.UpdateLoginSecurity(username, func(profile *security.LoginProfile) error {
		profile.Prune(now)
		return nil
	}); err != nil {
		return err
	}
	profile, err := db.GetLoginSecurity(username)
	if err != nil || len(profile.Addresses) != 1 || len(profile.Approvals) != 0 || len(profile.Common(now)) != 1 {
		return errorsOrMissing(err, "unsafe and stale location pruning")
	}
	token := &core.APIToken{ID: id.New(), Name: "restricted", CreatedAt: now, Scopes: []string{core.APITokenScopeRepositoryRead}}
	secret, err := core.GenerateAPITokenSecret()
	if err != nil {
		return err
	}
	hash := core.HashAPITokenSecret(secret)
	if err := db.CreateAPIToken(username, token, hash); err != nil {
		return err
	}
	if _, err := db.GetAPITokenByHash(hash, username); err != nil {
		return err
	}
	policy := &security.IPPolicy{Enabled: true, Rules: []security.Rule{{Kind: "cidr", Value: "192.0.2.0/24"}}}
	if err := db.SetAPITokenIPPolicy(username, token.ID, sessionID, policy); err != nil {
		return err
	}
	updated, err := db.UpdateAPIToken(username, token.ID, "renamed", token.Scopes, nil)
	if err != nil || updated == nil || !reflect.DeepEqual(updated.IPPolicy, policy) {
		return errorsOrMissing(err, "token metadata preserves network policy")
	}
	credential, err := db.GetAPITokenByHash(hash, username)
	if err != nil || credential == nil || !reflect.DeepEqual(credential.Token.IPPolicy, policy) {
		return errorsOrMissing(err, "cached token network policy invalidation")
	}
	rotated, err := core.GenerateAPITokenSecret()
	if err != nil {
		return err
	}
	if _, err := db.RotateAPIToken(username, token.ID, core.HashAPITokenSecret(rotated)); err != nil {
		return err
	}
	if credential, err := db.GetAPITokenByHash(hash, username); err != nil || credential != nil {
		return errorsOrMissing(err, "rotated cached credential rejection")
	}
	if _, err := db.UpdateAccountEmail(username, username+"@example.test", now); err != nil {
		return err
	}
	account, err := db.GetUserProfile(username)
	if err != nil {
		return err
	}
	payload, err := proto.Marshal(&pb.TrafficDeductionLog{Id: sessionID, UserId: account.UserID, Username: username, Ip: "192.0.2.1", CreatedAt: now})
	if err != nil {
		return err
	}
	if err := db.SaveTrafficLog(core.TrafficLogRecord{ID: sessionID, Payload: payload, CreatedAt: now}, now-1); err != nil {
		return err
	}
	if err := db.SaveAuditLog(&core.AuditLogEntry{Username: username, Operator: username, Action: "LOGIN", CreatedAt: now}); err != nil {
		return err
	}
	if err := db.RetireAccountWithErasure(username, now+1); err != nil {
		return err
	}
	status, err := db.GetAccountRetirementStatus(username)
	if err != nil || status == nil || status.EmailReleasedAt != now+1 || status.AuditPurgedAt != now+1 {
		return errorsOrMissing(err, "immediate strict retirement erasure")
	}
	if err := db.UpdateLoginSecurity(username, func(*security.LoginProfile) error { return nil }); !errors.Is(err, core.ErrAccountDeleted) {
		return errorsOrMissing(err, "retired login security cannot be restored")
	}
	if err := db.SaveTrafficLog(core.TrafficLogRecord{ID: sessionID, Payload: payload, CreatedAt: now + 2}, now-1); err != nil {
		return err
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM traffic_deduction_logs WHERE id = ?`, sessionID).Scan(&count); err != nil || count != 0 {
		return errorsOrMissing(err, "retired traffic cannot be restored")
	}
	return nil
}

func checkLogCleanup(db *database.DB, suffix string, now int64) error {
	action := "CLEANUP_" + suffix
	old := now - 31*security.DayMillis
	for _, entry := range []*core.AuditLogEntry{
		{Action: action, Kind: "system", CreatedAt: old},
		{Action: action, Kind: "system", CreatedAt: now},
	} {
		if err := db.SaveAuditLog(entry); err != nil {
			return err
		}
	}
	statistics, err := db.GetDatabaseStats()
	if err != nil || statistics == nil || statistics.ReclaimableRows < 1 || len(statistics.Tables) == 0 {
		return errorsOrMissing(err, "database statistics include expired logs")
	}
	result, err := db.CleanupUnimportantData()
	if err != nil || result == nil || result.CleanedRows < 1 {
		return errorsOrMissing(err, "log cleanup result")
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = ? AND created_at = ?`, action, old).Scan(&count); err != nil || count != 0 {
		return errorsOrMissing(err, "expired system log removal")
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE action = ? AND created_at = ?`, action, now).Scan(&count); err != nil || count != 1 {
		return errorsOrMissing(err, "recent system log preservation")
	}
	return nil
}
