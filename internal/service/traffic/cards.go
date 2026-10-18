/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package traffic

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"math"
	"renop/pkg/hex"
	"strings"
	"time"

	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/goccy/go-json"

	"github.com/gofiber/fiber/v3"
	"google.golang.org/protobuf/proto"
)

var cardKinds = map[string]bool{
	"penalty": true, "hourly": true, "daily": true, "monthly": true, "complete": true,
	"traffic_credit": true, "publication_reset": true, "publication_credit": true,
	"publication_unlimited": true, "unlimited": true,
}

func validCard(card *pb.TrafficResetCard, now int64) bool {
	if card == nil || !cardKinds[card.Kind] || card.ExpiresAt < 0 || (card.ExpiresAt != 0 && card.ExpiresAt <= now) || card.ExtraValiditySeconds < 0 || card.ExtraValiditySeconds > (math.MaxInt64-now)/1000 {
		return false
	}
	for _, amount := range []int64{card.HourlyBytes, card.DailyBytes, card.MonthlyBytes, card.FileLimit, card.ByteLimit, card.PublicationLimit} {
		if amount < 0 {
			return false
		}
	}
	if card.Kind == "penalty" && (card.Penalties == 0 || card.Penalties > 3) {
		return false
	}
	if card.Kind == "traffic_credit" && card.HourlyBytes == 0 && card.DailyBytes == 0 && card.MonthlyBytes == 0 {
		return false
	}
	if card.Kind == "publication_credit" && card.FileLimit == 0 && card.ByteLimit == 0 && card.PublicationLimit == 0 {
		return false
	}
	return true
}

func applyResetCard(payload, definition []byte, now int64) ([]byte, error) {
	state, err := decodeSubjectState(payload)
	if err != nil {
		return nil, err
	}
	card := &pb.TrafficResetCard{}
	if err = proto.Unmarshal(definition, card); err != nil {
		return nil, err
	}
	if !validCard(card, now) {
		return nil, core.ErrTrafficCardUnavailable
	}
	if card.Kind == "hourly" || card.Kind == "daily" || card.Kind == "monthly" || card.Kind == "complete" {
		if state.HourReset == math.MaxUint64 || state.DayReset == math.MaxUint64 || state.MonthReset == math.MaxUint64 {
			return nil, core.ErrTrafficCardUnavailable
		}
		state.HourReset++
		state.UsedHour, state.HourStartedAt = 0, now
		if card.Kind != "hourly" {
			state.DayReset++
			state.UsedDay, state.DayStartedAt = 0, now
		}
		if card.Kind == "monthly" || card.Kind == "complete" {
			state.MonthReset++
			state.UsedMonth, state.MonthStartedAt = 0, now
		}
		state.RecoveredAt = now
	}
	if card.Kind == "penalty" || card.Kind == "complete" || card.Kind == "unlimited" {
		if card.Kind != "penalty" || card.Penalties >= state.ActivePenalties {
			state.PenaltyFactors, state.ActivePenalties = nil, 0
			state.RiskStartedAt, state.FlaggedAt, state.CleanStartedAt, state.ObservationUntil = 0, 0, 0, 0
		} else {
			remaining := state.ActivePenalties - card.Penalties
			state.PenaltyFactors = append(state.PenaltyFactors[:remaining], state.PenaltyFactors[state.ActivePenalties:]...)
			state.ActivePenalties = remaining
		}
	}
	active := state.Benefits[:0]
	for _, benefit := range state.Benefits {
		if benefit.ExpiresAt == 0 || benefit.ExpiresAt > now {
			active = append(active, benefit)
		}
	}
	state.Benefits = active
	if card.Kind == "traffic_credit" || card.Kind == "publication_credit" || card.Kind == "publication_unlimited" || card.Kind == "unlimited" {
		if card.Kind == "publication_unlimited" || card.Kind == "unlimited" {
			for _, benefit := range active {
				if benefit.Kind == card.Kind {
					return nil, core.ErrTrafficCardUnavailable
				}
			}
		}
		if len(active) >= 1000 {
			return nil, core.ErrTrafficCardUnavailable
		}
		expires := int64(0)
		if card.ExtraValiditySeconds > 0 {
			expires = now + card.ExtraValiditySeconds*1000
		}
		state.Benefits = append(state.Benefits, &pb.TrafficResetBenefit{Kind: card.Kind, ExpiresAt: expires,
			HourlyBytes: card.HourlyBytes, DailyBytes: card.DailyBytes, MonthlyBytes: card.MonthlyBytes,
			FileLimit: card.FileLimit, ByteLimit: card.ByteLimit, PublicationLimit: card.PublicationLimit})
	}
	return proto.Marshal(state)
}

func hashCardCode(code string) string {
	digest := sha256.Sum256([]byte(strings.ToUpper(strings.TrimSpace(code))))
	return hex.EncodeToString(digest[:])
}

func (m *TrafficManager) cardOwner(username string) (string, error) {
	cfg := m.state.Inner.Config.Load()
	if cfg.TrafficLimit.Authenticated.IsUnlimited() && cfg.TrafficLimit.Unauthenticated.IsUnlimited() {
		return "", core.ErrTrafficCardUnavailable
	}
	if m.store() == nil {
		return "", core.ErrDatabaseUnavailable
	}
	if m.EffectiveTier("user:" + username).Unlimited {
		return "", core.ErrTrafficCardUnavailable
	}
	return m.store().TrafficAccountID(username)
}

func generateCardCDKey() (string, error) {
	secret := make([]byte, 24)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	return strings.ToUpper(hex.EncodeToString(secret)), nil
}

func buildResetCardMessage(m *TrafficManager, rec core.TrafficCardRecord, kind string, now int64) *core.UserMessage {
	username := m.store().TrafficAccountUsername(rec.OwnerID)
	if username == "" {
		username = rec.OwnerID
	}
	cardJSON, _ := json.MarshalOf(map[string]any{
		"card_id": rec.ID,
		"kind":    kind,
	})
	return &core.UserMessage{
		ID:        id.New(),
		Recipient: username,
		Sender:    "system",
		Kind:      "traffic_reset_card",
		Severity:  "info",
		Title:     "Traffic reset card received",
		Body:      "You received a traffic reset card (" + kind + ").",
		Payload:   cardJSON,
		CreatedAt: now,
		ExpiresAt: rec.ExpiresAt,
		DedupeKey: "traffic_reset_card:" + rec.ID + ":" + rec.OwnerID,
	}
}

func recordToProtoCard(m *TrafficManager, record core.TrafficCardRecord, selfUsername string) (*pb.TrafficResetCard, error) {
	card := &pb.TrafficResetCard{}
	if err := proto.Unmarshal(record.Payload, card); err != nil {
		return nil, err
	}
	card.Id = record.ID
	card.Used = record.UsedAt != 0
	card.UsedAt = record.UsedAt
	card.ExpiresAt = record.ExpiresAt
	card.Claimed = record.OwnerID != ""
	card.HasKey = record.CodeHash != ""
	if record.OwnerID != "" {
		if record.OwnerID == selfUsername {
			card.OwnerUsername = selfUsername
		} else {
			card.OwnerUsername = m.store().TrafficAccountUsername(record.OwnerID)
		}
	}
	return card, nil
}

func logResetCardAdminAudit(m *TrafficManager, c fiber.Ctx, action, targetUsername, details string, now int64) {
	if m == nil || m.state == nil {
		return
	}
	_, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, m.state)
	username := targetUsername
	if username == "" {
		username = operator
	}
	audit.Log(m.state, &core.AuditLogEntry{
		Username:   username,
		Operator:   operator,
		Initiator:  operator,
		Action:     action,
		Details:    details,
		AuthMethod: authMethod,
		SessionID:  sessionID,
		IP:         ip,
		CreatedAt:  now,
		Kind:       "traffic_card",
		Trigger:    "admin",
		Severity:   "info",
	})
}

func trafficCardError(c fiber.Ctx, err error) error {
	status := fiber.StatusServiceUnavailable
	code := "traffic_card_unavailable"
	switch {
	case errors.Is(err, core.ErrTrafficCardNotFound), errors.Is(err, core.ErrUserProfileNotFound):
		status = fiber.StatusNotFound
		if errors.Is(err, core.ErrTrafficCardNotFound) {
			code = "traffic_card_not_found"
		}
	case errors.Is(err, core.ErrTrafficCardAlreadyUsed):
		status = fiber.StatusConflict
		code = "traffic_card_already_used"
	case errors.Is(err, core.ErrTrafficCardExpired):
		status = fiber.StatusConflict
		code = "traffic_card_expired"
	case errors.Is(err, core.ErrTrafficCardUnavailable):
		status = fiber.StatusConflict
	}
	c.Set("X-Renop-Error-Code", code)
	return c.SendStatus(status)
}

func cardUser(c fiber.Ctx) string {
	user := auth.GetUser(c)
	if user == nil || user.Username == "" || strings.EqualFold(user.Username, "guest") {
		return ""
	}
	session, _ := c.Locals("current_session_id").(string)
	if strings.TrimSpace(session) == "" {
		return ""
	}
	return user.Username
}

func createResetCards(c fiber.Ctx, m *TrafficManager) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	if !isManagerUser(auth.GetUser(c)) {
		return fiber.ErrForbidden
	}
	if cardUser(c) == "" {
		return fiber.ErrForbidden
	}
	if m.store() == nil {
		return fiber.ErrServiceUnavailable
	}
	if len(c.Body()) > 4096 {
		return fiber.ErrRequestEntityTooLarge
	}
	request := &pb.TrafficResetCardRequest{}
	if protohttp.Read(c, request) != nil {
		return fiber.ErrBadRequest
	}
	now := time.Now().UnixMilli()
	if !validCard(request.Card, now) || (request.Cdkey && (request.AllUsers || request.Username != "")) || (request.AllUsers && request.Username != "") || (!request.Cdkey && !request.AllUsers && strings.TrimSpace(request.Username) == "") {
		return fiber.ErrBadRequest
	}
	m.state.Inner.ConfigWriteLock.Lock()
	defer m.state.Inner.ConfigWriteLock.Unlock()
	cfg := m.state.Inner.Config.Load()
	if cfg.TrafficLimit.Authenticated.IsUnlimited() && cfg.TrafficLimit.Unauthenticated.IsUnlimited() {
		return trafficCardError(c, core.ErrTrafficCardUnavailable)
	}
	result := &pb.TrafficResetCardList{}
	if request.Cdkey {
		cdkey, err := generateCardCDKey()
		if err != nil {
			return fiber.ErrInternalServerError
		}
		result.Cdkey = cdkey
		card := proto.Clone(request.Card).(*pb.TrafficResetCard)
		card.Id, card.Used, card.HasKey = id.New(), false, true
		payload, err := proto.Marshal(card)
		if err != nil {
			return err
		}
		err = m.store().CreateTrafficCard(core.TrafficCardRecord{ID: card.Id, CodeHash: hashCardCode(result.Cdkey), Payload: payload, ExpiresAt: card.ExpiresAt})
		if err != nil {
			return trafficCardError(c, err)
		}
		result.Cards = append(result.Cards, card)
	} else {
		names := []string{strings.ToLower(strings.TrimSpace(request.Username))}
		if request.AllUsers {
			tokens, err := m.state.GetDB().GetAllTokens()
			if err != nil {
				return trafficCardError(c, err)
			}
			names = nil
			for _, token := range tokens {
				if token != nil && token.DeletedAt == 0 && !strings.EqualFold(token.Name, "guest") {
					names = append(names, token.Name)
				}
			}
		}
		records := []core.TrafficCardRecord{}
		seen := map[string]bool{}
		for _, username := range names {
			owner, err := m.cardOwner(username)
			if request.AllUsers && errors.Is(err, core.ErrTrafficCardUnavailable) {
				continue
			}
			if err != nil {
				return trafficCardError(c, err)
			}
			if seen[owner] {
				continue
			}
			seen[owner] = true
			card := proto.Clone(request.Card).(*pb.TrafficResetCard)
			card.Id, card.Used = id.New(), card.Automatic
			payload, err := proto.Marshal(card)
			if err != nil {
				return err
			}
			records = append(records, core.TrafficCardRecord{ID: card.Id, OwnerID: owner, Payload: payload, ExpiresAt: card.ExpiresAt})
			result.Cards = append(result.Cards, card)
		}
		var apply func([]byte, []byte) ([]byte, error)
		if request.Card.Automatic {
			apply = func(state, card []byte) ([]byte, error) { return applyResetCard(state, card, now) }
		}
		if err := m.store().DeliverTrafficCards(records, now, apply); err != nil {
			return trafficCardError(c, err)
		}
		if db := m.state.GetDB(); db != nil && len(records) > 0 {
			messages := make([]*core.UserMessage, 0, len(records))
			for _, rec := range records {
				messages = append(messages, buildResetCardMessage(m, rec, request.Card.Kind, now))
			}
			_ = db.SaveMessages(messages)
		}
	}
	return protohttp.Write(c, result)
}

func listResetCards(c fiber.Ctx, m *TrafficManager) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	username := cardUser(c)
	if username == "" {
		return fiber.ErrUnauthorized
	}
	all := c.Query("all") == "1" || c.Query("all") == "true"
	if all && !isManagerUser(auth.GetUser(c)) {
		return fiber.ErrForbidden
	}
	activeOnly := c.Query("active_only") == "1" || c.Query("active_only") == "true"
	var records []core.TrafficCardRecord
	var err error
	if all {
		records, err = m.store().ListAllTrafficCards(500)
	} else {
		owner, err := m.cardOwner(username)
		if err != nil {
			return trafficCardError(c, err)
		}
		cutoff := int64(0)
		if activeOnly {
			cutoff = time.Now().UnixMilli()
		}
		records, err = m.store().ListTrafficCards(owner, cutoff)
	}
	if err != nil {
		return trafficCardError(c, err)
	}
	result := &pb.TrafficResetCardList{}
	for _, record := range records {
		card, err := recordToProtoCard(m, record, username)
		if err != nil {
			return err
		}
		result.Cards = append(result.Cards, card)
	}
	return protohttp.Write(c, result)
}

func claimResetCard(c fiber.Ctx, m *TrafficManager) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	username := cardUser(c)
	if username == "" {
		return fiber.ErrUnauthorized
	}
	if len(c.Body()) > 512 {
		return fiber.ErrRequestEntityTooLarge
	}
	request := &pb.TrafficResetCardClaim{}
	if protohttp.Read(c, request) != nil || len(strings.TrimSpace(request.Cdkey)) != 48 {
		return fiber.ErrBadRequest
	}
	m.state.Inner.ConfigWriteLock.Lock()
	defer m.state.Inner.ConfigWriteLock.Unlock()
	owner, err := m.cardOwner(username)
	if err != nil {
		return trafficCardError(c, err)
	}
	now := time.Now().UnixMilli()
	codeHash := hashCardCode(request.Cdkey)
	record, err := m.store().FindTrafficCard(codeHash, now)
	if err != nil {
		return trafficCardError(c, err)
	}
	card := &pb.TrafficResetCard{}
	if err = proto.Unmarshal(record.Payload, card); err != nil {
		return err
	}
	if request.Confirm {
		var apply func([]byte, []byte) ([]byte, error)
		if card.Automatic {
			apply = func(state, definition []byte) ([]byte, error) { return applyResetCard(state, definition, now) }
		}
		if _, err = m.store().ClaimTrafficCard(codeHash, owner, now, apply); err != nil {
			return trafficCardError(c, err)
		}
		card.Used = card.Automatic
		if db := m.state.GetDB(); db != nil {
			cardJSON, _ := json.MarshalOf(map[string]any{
				"card_id": record.ID,
				"kind":    card.Kind,
			})
			_ = db.SaveMessages([]*core.UserMessage{{
				ID:        id.New(),
				Recipient: username,
				Sender:    "system",
				Kind:      "traffic_reset_card",
				Severity:  "info",
				Title:     "Traffic reset card claimed",
				Body:      "You claimed a traffic reset card (" + card.Kind + ").",
				Payload:   cardJSON,
				CreatedAt: now,
				ExpiresAt: record.ExpiresAt,
				DedupeKey: "traffic_reset_card_claim:" + record.ID,
			}})
		}
	}
	return protohttp.Write(c, &pb.TrafficResetCardList{Cards: []*pb.TrafficResetCard{card}})
}

func useResetCard(c fiber.Ctx, m *TrafficManager) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	username := cardUser(c)
	if username == "" {
		return fiber.ErrUnauthorized
	}
	m.state.Inner.ConfigWriteLock.Lock()
	defer m.state.Inner.ConfigWriteLock.Unlock()
	owner, err := m.cardOwner(username)
	if err != nil {
		return trafficCardError(c, err)
	}
	now := time.Now().UnixMilli()
	err = m.store().UseTrafficCard(c.Params("card"), owner, now, func(state, definition []byte) ([]byte, error) { return applyResetCard(state, definition, now) })
	if err != nil {
		return trafficCardError(c, err)
	}
	return protohttp.Write(c, m.GetStatus("user:"+username))
}

func revokeResetCard(c fiber.Ctx, m *TrafficManager) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	if m == nil || m.store() == nil {
		return fiber.ErrServiceUnavailable
	}
	cardID := strings.TrimSpace(c.Params("card"))
	if cardID == "" {
		return fiber.ErrBadRequest
	}
	m.state.Inner.ConfigWriteLock.Lock()
	defer m.state.Inner.ConfigWriteLock.Unlock()
	if err := m.store().RevokeTrafficCard(cardID); err != nil {
		return trafficCardError(c, err)
	}
	logResetCardAdminAudit(m, c, "traffic_card_revoke", "", "card="+cardID, time.Now().UnixMilli())
	return protohttp.Write(c, &pb.TrafficResetCardActionResponse{Revoked: true})
}

func regenerateResetCardKey(c fiber.Ctx, m *TrafficManager) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	if m == nil || m.store() == nil {
		return fiber.ErrServiceUnavailable
	}
	cardID := strings.TrimSpace(c.Params("card"))
	if cardID == "" {
		return fiber.ErrBadRequest
	}
	cdkey, err := generateCardCDKey()
	if err != nil {
		return fiber.ErrInternalServerError
	}
	now := time.Now().UnixMilli()
	m.state.Inner.ConfigWriteLock.Lock()
	defer m.state.Inner.ConfigWriteLock.Unlock()
	record, err := m.store().RegenerateTrafficCardKey(cardID, hashCardCode(cdkey), now)
	if err != nil {
		return trafficCardError(c, err)
	}
	card, err := recordToProtoCard(m, *record, "")
	if err != nil {
		return err
	}
	logResetCardAdminAudit(m, c, "traffic_card_regenerate_key", "", "card="+cardID, now)
	return protohttp.Write(c, &pb.TrafficResetCardActionResponse{
		Card:  card,
		Cdkey: cdkey,
	})
}

func assignResetCard(c fiber.Ctx, m *TrafficManager) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	if m == nil || m.store() == nil {
		return fiber.ErrServiceUnavailable
	}
	cardID := strings.TrimSpace(c.Params("card"))
	if cardID == "" {
		return fiber.ErrBadRequest
	}
	if len(c.Body()) > 1024 {
		return fiber.ErrRequestEntityTooLarge
	}
	request := &pb.TrafficResetCardAssignRequest{}
	if err := protohttp.Read(c, request); err != nil {
		return fiber.ErrBadRequest
	}
	username := strings.ToLower(strings.TrimSpace(request.Username))
	if username == "" {
		return fiber.ErrBadRequest
	}
	now := time.Now().UnixMilli()
	m.state.Inner.ConfigWriteLock.Lock()
	defer m.state.Inner.ConfigWriteLock.Unlock()
	ownerID, err := m.cardOwner(username)
	if err != nil {
		return trafficCardError(c, err)
	}
	record, err := m.store().AssignTrafficCard(cardID, ownerID, now, func(state, definition []byte) ([]byte, error) {
		return applyResetCard(state, definition, now)
	})
	if err != nil {
		return trafficCardError(c, err)
	}
	card, err := recordToProtoCard(m, *record, "")
	if err != nil {
		return err
	}
	if db := m.state.GetDB(); db != nil {
		_ = db.SaveMessages([]*core.UserMessage{buildResetCardMessage(m, *record, card.Kind, now)})
	}
	logResetCardAdminAudit(m, c, "traffic_card_assign", card.OwnerUsername, "card="+cardID+" target="+card.OwnerUsername, now)
	return protohttp.Write(c, &pb.TrafficResetCardActionResponse{
		Card: card,
	})
}
