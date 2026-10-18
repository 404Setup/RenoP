/*
 * Copyright (c) 2026 404Setup. All rights reserved.
 *
 * This Source Code Form is subject to the terms of the Mozilla Public License, v. 2.0. If a copy of the MPL was not distributed with this file, You can obtain one at https://mozilla.org/MPL/2.0/.
 *
 * If it is not possible or desirable to put the notice in a particular file, then You may include the notice in a location (such as a LICENSE file in a relevant directory) where a recipient would be likely to look for such a notice.
 *
 * This Source Code Form is "Incompatible With Secondary Licenses", as defined by the Mozilla Public License, v. 2.0.
 */

package pbconv

import (
	"renop/internal/core"

	"github.com/404Setup/RenoP/pkg/pb"
)

// FromReviewTask converts a core.ReviewTask to its protobuf representation.
func FromReviewTask(t *core.ReviewTask) *pb.ReviewTaskDto {
	if t == nil {
		return nil
	}
	actions := make([]string, len(t.Actions))
	copy(actions, t.Actions)
	return &pb.ReviewTaskDto{
		Id:               t.ID,
		Kind:             t.Kind,
		ResourceType:     t.ResourceType,
		Repository:       t.Repository,
		ResourceKey:      t.ResourceKey,
		ResourceName:     t.ResourceName,
		ResourceVersion:  t.ResourceVersion,
		SourceTeamPrefix: t.SourceTeamPrefix,
		TargetTeamPrefix: t.TargetTeamPrefix,
		ReviewTeamPrefix: t.ReviewTeamPrefix,
		RequestedBy:      t.RequestedBy,
		Status:           t.Status,
		DecisionReason:   t.DecisionReason,
		DecidedBy:        t.DecidedBy,
		CreatedAt:        t.CreatedAt,
		UpdatedAt:        t.UpdatedAt,
		DecidedAt:        t.DecidedAt,
		FileCount:        int32(t.FileCount),
		TotalSize:        t.TotalSize,
		Actions:          actions,

		TicketStatus: t.TicketState.Status,
		Title:        t.TicketState.Title,
		Body:         t.TicketState.Body,
		Assignee:     t.TicketState.Assignee,
		AdminOnly:    t.TicketState.AdminOnly,
		Escalations:  int32(t.TicketState.Escalations),
		EscalatedBy:  t.TicketState.EscalatedBy,
		Outcome:      t.TicketState.Outcome,
		Response:     t.TicketState.Response,
		ChangedAt:    t.TicketState.ChangedAt,
	}
}

// FromReviewTaskList converts a slice of core.ReviewTask to a pb.ReviewTaskListResponse.
func FromReviewTaskList(tasks []*core.ReviewTask, total int64, limit, offset int) *pb.ReviewTaskListResponse {
	dtos := make([]*pb.ReviewTaskDto, len(tasks))
	for i, t := range tasks {
		dtos[i] = FromReviewTask(t)
	}
	return &pb.ReviewTaskListResponse{
		Tasks:  dtos,
		Total:  total,
		Limit:  int64(limit),
		Offset: int64(offset),
	}
}

// FromReviewMessage converts a core.TicketMessage to a pb.ReviewMessageDto.
func FromReviewMessage(m *core.TicketMessage) *pb.ReviewMessageDto {
	if m == nil {
		return nil
	}
	return &pb.ReviewMessageDto{
		Id:         m.ID,
		TaskId:     m.TaskID,
		AuthorId:   m.AuthorID,
		AuthorName: m.AuthorName,
		AuthorRole: m.AuthorRole,
		Kind:       m.Kind,
		Body:       m.Body,
		CreatedAt:  m.CreatedAt,
	}
}

// FromReviewMessageList converts a slice of core.TicketMessage to a pb.ReviewMessageListResponse.
func FromReviewMessageList(messages []*core.TicketMessage) *pb.ReviewMessageListResponse {
	dtos := make([]*pb.ReviewMessageDto, len(messages))
	for i, m := range messages {
		dtos[i] = FromReviewMessage(m)
	}
	return &pb.ReviewMessageListResponse{
		Messages: dtos,
	}
}

// FromReviewFile converts a core.ReviewFile to a pb.ReviewFileDto.
func FromReviewFile(f *core.ReviewFile) *pb.ReviewFileDto {
	if f == nil {
		return nil
	}
	return &pb.ReviewFileDto{
		Id:       f.ID,
		Path:     f.Path,
		Name:     f.Name,
		Size:     f.Size,
		AddedAt:  f.AddedAt,
		Critical: f.Critical,
	}
}

// FromReviewFileList converts a slice of core.ReviewFile to a pb.ReviewFileListResponse.
func FromReviewFileList(taskID string, files []*core.ReviewFile) *pb.ReviewFileListResponse {
	dtos := make([]*pb.ReviewFileDto, len(files))
	for i, f := range files {
		dtos[i] = FromReviewFile(f)
	}
	return &pb.ReviewFileListResponse{
		TaskId: taskID,
		Files:  dtos,
		Total:  int64(len(files)),
	}
}

// ToSuperTeamTransferRequest converts a pb.SuperTeamTransferReviewRequest to a core.SuperTeamTransferRequest.
func ToSuperTeamTransferRequest(req *pb.SuperTeamTransferReviewRequest) core.SuperTeamTransferRequest {
	if req == nil {
		return core.SuperTeamTransferRequest{}
	}
	return core.SuperTeamTransferRequest{
		ResourceType:     req.ResourceType,
		Repository:       req.Repository,
		ResourceKey:      req.ResourceKey,
		TargetTeamPrefix: req.TargetTeamPrefix,
	}
}

// ToTicketRequest converts a pb.CreateTicketRequest to a core.TicketRequest.
func ToTicketRequest(req *pb.CreateTicketRequest) core.TicketRequest {
	if req == nil {
		return core.TicketRequest{}
	}
	target := core.ResourceLockTarget{}
	if req.Target != nil {
		target = core.ResourceLockTarget{
			Format:     req.Target.Format,
			Repository: req.Target.Repository,
			Name:       req.Target.Name,
			Version:    req.Target.Version,
		}
	}
	return core.TicketRequest{
		Kind:       req.Kind,
		Title:      req.Title,
		Body:       req.Body,
		Repository: req.Repository,
		Target:     target,
	}
}

// ToTicketAction converts a pb.TicketActionRequest to a core.TicketAction.
func ToTicketAction(req *pb.TicketActionRequest) core.TicketAction {
	if req == nil {
		return core.TicketAction{}
	}
	return core.TicketAction{
		Action:   req.Action,
		Force:    req.Force,
		Outcome:  req.Outcome,
		Response: req.Response,
	}
}

// FromSuperTeamTransferRequest converts a core.SuperTeamTransferRequest to a pb.SuperTeamTransferReviewRequest.
func FromSuperTeamTransferRequest(req *core.SuperTeamTransferRequest) *pb.SuperTeamTransferReviewRequest {
	if req == nil {
		return nil
	}
	return &pb.SuperTeamTransferReviewRequest{
		ResourceType:     req.ResourceType,
		Repository:       req.Repository,
		ResourceKey:      req.ResourceKey,
		TargetTeamPrefix: req.TargetTeamPrefix,
	}
}

// FromTicketRequest converts a core.TicketRequest to a pb.CreateTicketRequest.
func FromTicketRequest(req *core.TicketRequest) *pb.CreateTicketRequest {
	if req == nil {
		return nil
	}
	var target *pb.ResourceLockTargetDto
	if req.Target.Name != "" || req.Target.Repository != "" || req.Target.Format != "" {
		target = &pb.ResourceLockTargetDto{
			Format:     req.Target.Format,
			Repository: req.Target.Repository,
			Name:       req.Target.Name,
			Version:    req.Target.Version,
		}
	}
	return &pb.CreateTicketRequest{
		Kind:       req.Kind,
		Title:      req.Title,
		Body:       req.Body,
		Repository: req.Repository,
		Target:     target,
	}
}

// FromTicketAction converts a core.TicketAction to a pb.TicketActionRequest.
func FromTicketAction(action *core.TicketAction) *pb.TicketActionRequest {
	if action == nil {
		return nil
	}
	return &pb.TicketActionRequest{
		Action:   action.Action,
		Force:    action.Force,
		Outcome:  action.Outcome,
		Response: action.Response,
	}
}
