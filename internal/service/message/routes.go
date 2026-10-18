/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

// Package message exposes the user message center and a small delivery API for
// feature modules. Action execution remains in the owning feature; messages
// carry typed payloads, never client-controlled callback URLs.
package message

import (
	"errors"
	"renop/internal/pbconv"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/MoeForge/moego/base64"

	"github.com/gofiber/fiber/v3"

	"renop/internal/config"
	"renop/internal/core"
	"renop/internal/httpx"
	"renop/internal/httpx/protohttp"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/captcha"
	"renop/pkg/id"

	"github.com/404Setup/RenoP/pkg/pb"
)

const (
	defaultPageSize    = 30
	maxPageSize        = 100
	maxRequestSize     = 16 << 10
	maxRecipients      = 100
	maxUserSuggestions = 8
)

type notificationRequest struct {
	Recipients []string `json:"recipients"`
	All        bool     `json:"all"`
	Severity   string   `json:"severity"`
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	SessionID  string   `json:"session_id"`
}

func SetupRoutes(router fiber.Router, state *core.AppState) {
	router.Get("/messages", func(c fiber.Ctx) error { return list(c, state) })
	router.Get("/messages/unread-count", func(c fiber.Ctx) error { return unreadCount(c, state) })
	router.Post("/messages/read-all", func(c fiber.Ctx) error { return markAllRead(c, state) })
	router.Post("/messages/:id/read", func(c fiber.Ctx) error { return markRead(c, state) })
	router.Delete("/messages", func(c fiber.Ctx) error { return flush(c, state) })
	router.Delete("/messages/:id", func(c fiber.Ctx) error { return remove(c, state) })
	router.Get("/messages/admin/sessions", func(c fiber.Ctx) error { return listRecipientSessions(c, state) })
	router.Get("/messages/admin/users", func(c fiber.Ctx) error { return searchUsers(c, state) })
	router.Post("/messages/admin", func(c fiber.Ctx) error { return sendNotification(c, state) })
}

// Deliver persists one feature-generated message.
func Deliver(state *core.AppState, userMessage *core.UserMessage) error {
	return DeliverBatch(state, []*core.UserMessage{userMessage})
}

// DeliverOnce persists one feature message unless its recipient-scoped dedupe key already exists.
func DeliverOnce(state *core.AppState, userMessage *core.UserMessage) (bool, error) {
	if state == nil || userMessage == nil {
		return false, nil
	}
	if userMessage.ID == "" {
		userMessage.ID = id.New()
	}
	if userMessage.CreatedAt == 0 {
		userMessage.CreatedAt = time.Now().UnixMilli()
	}
	db := state.GetDB()
	if db == nil {
		return false, core.ErrDatabaseUnavailable
	}
	return db.SaveMessageIfAbsent(userMessage)
}

// DeliverBatch persists messages atomically and fills server-owned IDs and
// timestamps when the producer leaves them empty.
func DeliverBatch(state *core.AppState, messages []*core.UserMessage) error {
	if state == nil || len(messages) == 0 {
		return nil
	}
	now := time.Now().UnixMilli()
	for _, userMessage := range messages {
		if userMessage == nil {
			return errors.New("message is nil")
		}
		if userMessage.ID == "" {
			userMessage.ID = id.New()
		}
		if userMessage.CreatedAt == 0 {
			userMessage.CreatedAt = now
		}
	}
	db := state.GetDB()
	if db == nil {
		return core.ErrDatabaseUnavailable
	}
	return db.SaveMessages(messages)
}

func authenticatedUsername(c fiber.Ctx) (string, error) {
	user := auth.GetUser(c)
	if user == nil || user.Username == "" || user.Username == "guest" {
		return "", fiber.ErrUnauthorized
	}
	return strings.ToLower(user.Username), nil
}

// currentMessageSession derives scope from the authenticated credential, never request parameters or an unrelated cookie.
func currentMessageSession(c fiber.Ctx, state *core.AppState) string {
	user := auth.GetUser(c)
	session := state.GetSession(auth.CurrentSessionToken(c))
	if user == nil || session == nil || !strings.EqualFold(session.Username, user.Username) ||
		session.LastActive.Load()+core.SessionIdleTimeoutMillis <= time.Now().UnixMilli() {
		return ""
	}
	return session.PublicID
}

func listRecipientSessions(c fiber.Ctx, state *core.AppState) error {
	manager := auth.GetUser(c)
	if manager == nil || !manager.IsManager() {
		return fiber.ErrForbidden
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	username := strings.ToLower(strings.TrimSpace(c.Query("username")))
	if username == "" || len(username) > 255 {
		return fiber.ErrBadRequest
	}
	account := state.GetTokenByName(username)
	now := time.Now().UnixMilli()
	if account == nil || account.DeletedAt > 0 || account.Ban.IsActive(now) ||
		(account.ExpiresAt != nil && *account.ExpiresAt <= now) {
		return fiber.ErrNotFound
	}
	db := state.GetDB()
	if db == nil {
		return fiber.ErrServiceUnavailable
	}
	beforeAt, beforeID, err := decodeCursor(c.Query("cursor"))
	if err != nil {
		return fiber.ErrBadRequest
	}
	sessions, err := db.ListActiveUserSessions(username, beforeAt, beforeID, maxPageSize, now)
	if err != nil {
		return fiber.ErrInternalServerError
	}
	result := pbconv.FromSessionList(sessions)
	if len(sessions) == maxPageSize {
		last := sessions[len(sessions)-1]
		result.NextCursor = encodeCursor(last.CreatedAt, last.PublicID)
	}
	return protohttp.Write(c, result)
}

func list(c fiber.Ctx, state *core.AppState) error {
	username, err := authenticatedUsername(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	limit, err := strconv.Atoi(c.Query("limit", strconv.Itoa(defaultPageSize)))
	if err != nil || limit < 1 || limit > maxPageSize {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid message limit")
	}
	beforeAt, beforeID, err := decodeCursor(c.Query("cursor"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid message cursor")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Message center is unavailable")
	}
	now := time.Now().UnixMilli()
	sessionID := currentMessageSession(c, state)
	var (
		messages []*core.UserMessage
		listErr  error
		unread   int
		countErr error
		wg       sync.WaitGroup
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		messages, listErr = db.ListMessages(username, limit, beforeAt, beforeID, now, sessionID)
	}()
	go func() {
		defer wg.Done()
		unread, countErr = db.CountUnreadMessages(username, now, sessionID)
	}()
	wg.Wait()

	if listErr != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to list messages")
	}
	if countErr != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to count messages")
	}
	nextCursor := ""
	if len(messages) == limit {
		last := messages[len(messages)-1]
		nextCursor = encodeCursor(last.CreatedAt, last.ID)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromUserMessageList(messages, unread, nextCursor))
}

func unreadCount(c fiber.Ctx, state *core.AppState) error {
	username, err := authenticatedUsername(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Message center is unavailable")
	}
	count, err := db.CountUnreadMessages(username, time.Now().UnixMilli(), currentMessageSession(c, state))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to count messages")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromUnreadCount(count))
}

func markRead(c fiber.Ctx, state *core.AppState) error {
	username, err := authenticatedUsername(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	messageID := c.Params("id")
	if id.Validate(messageID) != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid message ID")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Message center is unavailable")
	}
	changed, err := db.MarkMessageRead(messageID, username, time.Now().UnixMilli(), currentMessageSession(c, state))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update message")
	}
	if !changed {
		message, lookupErr := db.GetUserMessage(messageID, username, time.Now().UnixMilli(), currentMessageSession(c, state))
		if lookupErr != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to update message")
		}
		if message == nil {
			return c.Status(fiber.StatusNotFound).SendString("Message not found")
		}
	}
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func markAllRead(c fiber.Ctx, state *core.AppState) error {
	username, err := authenticatedUsername(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Message center is unavailable")
	}
	updated, err := db.MarkAllMessagesRead(username, time.Now().UnixMilli(), currentMessageSession(c, state))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to update messages")
	}
	return protohttp.Write(c, pbconv.FromMarkAllRead(updated))
}

func flush(c fiber.Ctx, state *core.AppState) error {
	username, err := authenticatedUsername(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Message center is unavailable")
	}
	deleted, err := db.DeleteUserMessages(username, currentMessageSession(c, state))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to clear messages")
	}
	return protohttp.Write(c, pbconv.FromClearMessages(deleted))
}

func remove(c fiber.Ctx, state *core.AppState) error {
	username, err := authenticatedUsername(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
	}
	messageID := c.Params("id")
	if id.Validate(messageID) != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid message ID")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Message center is unavailable")
	}
	deleted, err := db.DeleteUserMessage(messageID, username, currentMessageSession(c, state))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to delete message")
	}
	if !deleted {
		if message, lookupErr := db.GetUserMessage(messageID, username, time.Now().UnixMilli(), currentMessageSession(c, state)); lookupErr != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to delete message")
		} else if message != nil && message.ActionStatus == core.MessageActionPending {
			return c.Status(fiber.StatusConflict).SendString("Pending action messages cannot be deleted")
		}
		return c.Status(fiber.StatusNotFound).SendString("Message not found")
	}
	return protohttp.Write(c, pb.StatusOkSuccess())
}

func sendNotification(c fiber.Ctx, state *core.AppState) error {
	sender := auth.GetUser(c)
	if sender == nil || !sender.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	if _, err := httpx.ReadRequestBodyLimited(c, maxRequestSize); err != nil {
		return err
	}
	var protoReq pb.SendNotificationRequest
	readErr := protohttp.Read(c, &protoReq)
	if readErr != nil {
		if errors.Is(readErr, fiber.ErrRequestEntityTooLarge) {
			return readErr
		}
		return c.Status(fiber.StatusBadRequest).SendString("Invalid notification")
	}
	request := notificationRequest{
		Recipients: protoReq.Recipients, All: protoReq.All, Severity: protoReq.Severity,
		Title: protoReq.Title, Body: protoReq.Body, SessionID: protoReq.SessionId,
	}
	request.Title = strings.TrimSpace(request.Title)
	request.Body = strings.TrimSpace(request.Body)
	request.Severity = strings.ToLower(strings.TrimSpace(request.Severity))
	if request.Severity == "" {
		request.Severity = "info"
	}
	if !validMessageText(request.Title, 240, false) || !validMessageText(request.Body, 8000, true) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid notification content")
	}
	switch request.Severity {
	case "info", "success", "warning", "error":
	default:
		return c.Status(fiber.StatusBadRequest).SendString("Invalid notification severity")
	}
	recipients, err := resolveRecipients(state, request)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString(err.Error())
	}
	if request.SessionID != "" && (request.All || len(recipients) != 1 || len(request.SessionID) > 255) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid notification session")
	}
	if request.SessionID == "" && state.Inner.Config.Load().Mail.Enabled {
		if err := captcha.Require(c, state, config.CaptchaManualMail); err != nil {
			return err
		}
	}
	now := time.Now().UnixMilli()
	messages := make([]*core.UserMessage, 0, len(recipients))
	for _, recipient := range recipients {
		messages = append(messages, &core.UserMessage{
			Recipient: recipient,
			SessionID: request.SessionID,
			Sender:    strings.ToLower(sender.Username),
			Kind:      "announcement",
			Severity:  request.Severity,
			Title:     request.Title,
			Body:      request.Body,
			Payload:   []byte("{}"),
			CreatedAt: now,
		})
	}
	if err := DeliverBatch(state, messages); err != nil {
		if errors.Is(err, core.ErrMessageSessionUnavailable) {
			return c.Status(fiber.StatusConflict).SendString("Notification session is unavailable")
		}
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to send notification")
	}
	user, operator, authMethod, sessionID, ip := audit.ExtractAuthDetails(c, state)
	audit.Log(state, &core.AuditLogEntry{
		Username: user, Operator: operator, Action: audit.ActionMessageSend,
		Details:    "Sent a notification to " + strconv.Itoa(len(messages)) + " user(s)",
		AuthMethod: authMethod, SessionID: sessionID, IP: ip,
	})
	return protohttp.WriteStatus(c, fiber.StatusCreated, pbconv.FromSendNotification(int64(len(messages))))
}

func searchUsers(c fiber.Ctx, state *core.AppState) error {
	manager := auth.GetUser(c)
	if manager == nil || !manager.IsManager() {
		return c.Status(fiber.StatusForbidden).SendString("Forbidden")
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	query := strings.ToLower(strings.TrimSpace(c.Query("q")))
	if query == "" {
		return protohttp.Write(c, pbconv.FromUserSearch([]string{}))
	}
	if !validMessageText(query, 255, false) {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid user search")
	}
	db := state.GetDB()
	if db == nil {
		return c.Status(fiber.StatusServiceUnavailable).SendString("Message center is unavailable")
	}
	users, err := db.SearchTokenNames(query, maxUserSuggestions, time.Now().UnixMilli(), manager.CanViewPrivateProfiles())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("Failed to search users")
	}
	return protohttp.Write(c, pbconv.FromUserSearch(users))
}

func resolveRecipients(state *core.AppState, request notificationRequest) ([]string, error) {
	unique := make(map[string]struct{})
	if request.All {
		for _, token := range state.GetAllTokens() {
			if token == nil || token.DeletedAt > 0 {
				continue
			}
			name := strings.ToLower(strings.TrimSpace(token.Name))
			if name != "" {
				unique[name] = struct{}{}
			}
		}
	} else {
		if len(request.Recipients) == 0 || len(request.Recipients) > maxRecipients {
			return nil, errors.New("choose between 1 and 100 recipients")
		}
		for _, rawName := range request.Recipients {
			name := strings.ToLower(strings.TrimSpace(rawName))
			account := state.GetTokenByName(name)
			if name == "" || len(name) > 255 || account == nil || account.DeletedAt > 0 {
				return nil, errors.New("notification recipient does not exist")
			}
			unique[name] = struct{}{}
		}
	}
	if len(unique) == 0 {
		return nil, errors.New("no notification recipients were found")
	}
	recipients := make([]string, 0, len(unique))
	for name := range unique {
		recipients = append(recipients, name)
	}
	return recipients, nil
}

func validMessageText(value string, limit int, allowNewline bool) bool {
	if value == "" || len(value) > limit || !utf8.ValidString(value) {
		return false
	}
	for _, char := range value {
		if unicode.IsControl(char) && !(allowNewline && (char == '\n' || char == '\r' || char == '\t')) {
			return false
		}
	}
	return true
}

func encodeCursor(createdAt int64, id string) string {
	value := strconv.FormatInt(createdAt, 10) + ":" + id
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}

func decodeCursor(cursor string) (int64, string, error) {
	if cursor == "" {
		return 0, "", nil
	}
	if len(cursor) > 160 {
		return 0, "", errors.New("cursor is too long")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, "", err
	}
	timestampText, messageID, ok := strings.Cut(string(decoded), ":")
	if !ok || id.Validate(messageID) != nil {
		return 0, "", errors.New("invalid cursor")
	}
	timestamp, err := strconv.ParseInt(timestampText, 10, 64)
	if err != nil || timestamp <= 0 {
		return 0, "", errors.New("invalid cursor timestamp")
	}
	return timestamp, messageID, nil
}
