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

package models

import (
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// Unlimited: project admins, bots included, can delete comments of others, so a finished card can be emptied after its
// retention period. Comments a reservation is made of stay, otherwise deleting one would lift a foreign reservation.
func (tc *TaskComment) canAdminDeleteComment(s *xorm.Session, a web.Auth) (bool, error) {
	if _, isUser := a.(*user.User); !isUser {
		return false, nil
	}
	task, err := GetTaskByIDSimple(s, tc.TaskID)
	if err != nil {
		return false, err
	}
	project := &Project{ID: task.ProjectID}
	// Fails for archived projects, where nothing can be changed.
	if can, err := project.CanWrite(s, a); err != nil || !can {
		return false, err
	}
	if admin, err := project.IsAdmin(s, a); err != nil || !admin {
		return false, err
	}

	stored := &TaskComment{ID: tc.ID, TaskID: tc.TaskID}
	if err = getTaskCommentSimple(s, stored); err != nil {
		return false, err
	}
	return !reservationClaimPattern.MatchString(stored.Comment) && !reservationReleasePattern.MatchString(stored.Comment), nil
}
