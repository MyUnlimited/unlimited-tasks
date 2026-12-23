// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package apiv2

import (
	"context"
	"net/http"

	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web/handler"

	"github.com/danielgtaylor/huma/v2"
)

// RegisterTaskReservationRoutes wires reserving and releasing a task onto the Huma API.
func RegisterTaskReservationRoutes(api huma.API) {
	tags := []string{"tasks"}

	Register(api, huma.Operation{
		OperationID: "task-reservation-create",
		Summary:     "Reserve a task",
		Description: "Reserves the task and its related tasks from other projects for the authenticated user, or nothing if one of them is already reserved. Nobody else can change a reserved task.",
		Method:      http.MethodPost,
		Path:        "/tasks/{task}/reservation",
		Tags:        tags,
	}, taskReservationCreate)

	Register(api, huma.Operation{
		OperationID: "task-reservation-delete",
		Summary:     "Release a task",
		Description: "Releases the task and the related tasks reserved along with it. Only the holder or a project admin can do this.",
		Method:      http.MethodDelete,
		Path:        "/tasks/{task}/reservation",
		Tags:        tags,
	}, taskReservationDelete)
}

func init() { AddRouteRegistrar(RegisterTaskReservationRoutes) }

func taskReservationCreate(ctx context.Context, in *struct {
	TaskID int64 `path:"task" doc:"The numeric id of the task."`
}) (*singleBody[models.TaskReservation], error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	reservation := &models.TaskReservation{TaskID: in.TaskID}
	if err := handler.DoCreate(ctx, reservation, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[models.TaskReservation]{Body: reservation}, nil
}

func taskReservationDelete(ctx context.Context, in *struct {
	TaskID int64 `path:"task" doc:"The numeric id of the task."`
}) (*emptyBody, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	if err := handler.DoDelete(ctx, &models.TaskReservation{TaskID: in.TaskID}, a); err != nil {
		return nil, translateDomainError(err)
	}
	return &emptyBody{}, nil
}
