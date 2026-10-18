/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package ticket

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"renop/internal/core"
	"renop/internal/httpx/protohttp"
	"renop/internal/pbconv"
	"renop/internal/service/audit"
	"renop/internal/service/auth"
	"renop/internal/service/ticket/notify"
	"renop/internal/storage/repositorygate"

	"github.com/404Setup/RenoP/pkg/pb"
	"github.com/gofiber/fiber/v3"
)

func logSupportAudit(c fiber.Ctx, state *core.AppState, task *core.ReviewTask, action, details string) {
	if task.Kind != core.TicketKindReport {
		logReviewAudit(c, state, action, details)
		return
	}
	// A reported administrator can read global logs, but must not identify either party through them.
	audit.Log(state, &core.AuditLogEntry{Kind: "system", Operator: "system", Trigger: "web",
		Action: action, Details: details, CreatedAt: time.Now().UnixMilli()})
}

func getTask(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	task, err := state.GetDB().GetTicket(c.Params("id"), username)
	if err != nil {
		return reviewError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromReviewTask(task))
}

func createTask(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	var pbReq pb.CreateTicketRequest
	if err := protohttp.ReadLimit(c, &pbReq, 48<<10); err != nil {
		return reviewError(c, fiber.ErrBadRequest)
	}
	request := pbconv.ToTicketRequest(&pbReq)
	request.Repository = strings.ToLower(strings.TrimSpace(request.Repository))
	if request.Kind == core.TicketKindReport {
		request.Target.Repository = strings.ToLower(strings.TrimSpace(request.Target.Repository))
		request.Target.Format = strings.ToLower(strings.TrimSpace(request.Target.Format))
		request.Repository = request.Target.Repository
	}
	release := repositorygate.AcquireMutation(request.Repository)
	defer release()
	if request.Repository != "" {
		cfg := state.Inner.Config.Load()
		if cfg == nil {
			return reviewError(c, core.ErrDatabaseUnavailable)
		}
		repo := cfg.Maven.Repositories[request.Repository]
		if repo == nil || !auth.GetUser(c).CheckReadPermission(repo.Name, "", repo.Visibility, true) ||
			request.Kind == core.TicketKindReport && repo.NormalizedFormat() != request.Target.Format {
			return reviewError(c, core.ErrReviewPermissionDenied)
		}
	}
	task, err := state.GetDB().CreateTicket(request, username, auth.CurrentSessionToken(c), time.Now().UnixMilli())
	if err != nil {
		return reviewError(c, err)
	}
	ticketnotify.DeliverTask(state, task)
	logSupportAudit(c, state, task, audit.ActionTicketCreate, fmt.Sprintf("Ticket: %s, kind: %s, repository: %s", task.ID, task.Kind, task.Repository))
	c.Set(fiber.HeaderLocation, "/api/tickets/"+task.ID)
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.WriteStatus(c, fiber.StatusCreated, pbconv.FromReviewTask(task))
}

func transitionTask(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	var pbReq pb.TicketActionRequest
	if err := protohttp.ReadLimit(c, &pbReq, 24<<10); err != nil || pbReq.Force && pbReq.Action != "claim" {
		return reviewError(c, fiber.ErrBadRequest)
	}
	action := pbconv.ToTicketAction(&pbReq)
	ticketMutationLock.Lock()
	defer ticketMutationLock.Unlock()
	task, err := state.GetDB().TransitionTicket(c.Params("id"), username, auth.CurrentSessionToken(c), action, time.Now().UnixMilli())
	if err != nil {
		return reviewError(c, err)
	}
	if task.Status != core.ReviewStatusPending {
		ticketnotify.DeliverDecision(state, task)
	} else if action.Action == "escalate" || action.Action == "release" {
		ticketnotify.DeliverPendingTransition(state, task)
	}
	logSupportAudit(c, state, task, audit.ActionTicketUpdate, fmt.Sprintf("Ticket: %s, action: %s", task.ID, action.Action))
	return getTask(c, state)
}

func closeTask(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	var pbReq pb.TicketActionRequest
	_ = protohttp.ReadLimit(c, &pbReq, 16<<10)
	reason := strings.ToLower(strings.TrimSpace(pbReq.Outcome))
	if reason != core.TicketCloseReasonInvalid &&
		reason != core.TicketCloseReasonResolved &&
		reason != core.TicketCloseReasonPlanned {
		reason = core.TicketCloseReasonResolved
	}
	ticketMutationLock.Lock()
	defer ticketMutationLock.Unlock()
	task, err := state.GetDB().TransitionTicket(c.Params("id"), username, auth.CurrentSessionToken(c), core.TicketAction{
		Action:   "close",
		Outcome:  reason,
		Response: pbReq.Response,
	}, time.Now().UnixMilli())
	if err != nil {
		return reviewError(c, err)
	}
	ticketnotify.DeliverDecision(state, task)
	logSupportAudit(c, state, task, audit.ActionTicketUpdate, fmt.Sprintf("Ticket: %s, closed: %s", task.ID, reason))
	return getTask(c, state)
}

func listMessages(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	task, err := state.GetDB().GetTicket(c.Params("id"), username)
	if err != nil {
		return reviewError(c, err)
	}
	limit, err := strconv.Atoi(c.Query("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		return reviewError(c, core.ErrReviewInvalidRequest)
	}
	messages, next, err := state.GetDB().ListTicketMessages(task.ID, c.Query("before"), limit)
	if err != nil {
		return reviewError(c, err)
	}
	requester := task.RequestedBy == username
	if requester {
		for _, m := range messages {
			if m.AuthorRole != "author" {
				m.AuthorName = "Staff"
				m.AuthorID = ""
			}
		}
	}
	if next != "" {
		c.Set("X-Renop-Next-Cursor", next)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.Write(c, pbconv.FromReviewMessageList(messages))
}

func createMessage(c fiber.Ctx, state *core.AppState) error {
	username, _, err := currentUser(c)
	if err != nil {
		return reviewError(c, err)
	}
	var pbReq pb.CreateReviewMessageRequest
	if err := protohttp.ReadLimit(c, &pbReq, 24<<10); err != nil {
		return reviewError(c, fiber.ErrBadRequest)
	}
	body := strings.TrimSpace(pbReq.Body)
	if body == "" {
		return reviewError(c, fiber.ErrBadRequest)
	}
	msg := &core.TicketMessage{
		TaskID:    c.Params("id"),
		Body:      body,
		CreatedAt: time.Now().UnixMilli(),
	}
	if err := state.GetDB().AddTicketMessage(msg, username, auth.CurrentSessionToken(c)); err != nil {
		return reviewError(c, err)
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	return protohttp.WriteStatus(c, fiber.StatusCreated, pbconv.FromReviewMessage(msg))
}
