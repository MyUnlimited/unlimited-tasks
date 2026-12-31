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
	"testing"

	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Users and permissions as in setupReservationTest: user 1 owns the project, the member can write, the bot is an admin.
func TestAdminDeletesComments(t *testing.T) {
	t.Run("project admins can delete comments of others, but not edit them", func(t *testing.T) {
		s, owner, member, bot := setupReservationTest(t)
		comment := &TaskComment{TaskID: 1, Comment: "from the member"}
		require.NoError(t, comment.Create(s, member))
		foreign := func() *TaskComment { return &TaskComment{ID: comment.ID, TaskID: 1} }

		for _, admin := range []*user.User{owner, bot} {
			can, err := foreign().CanDelete(s, admin)
			require.NoError(t, err)
			assert.True(t, can, admin.Username)
			can, err = foreign().CanUpdate(s, admin)
			require.NoError(t, err)
			assert.False(t, can, admin.Username)
		}
		require.NoError(t, foreign().Delete(s, bot))
		require.True(t, IsErrTaskCommentDoesNotExist(getTaskCommentSimple(s, foreign())))
	})

	t.Run("write access and link shares are not enough", func(t *testing.T) {
		s, _, member, _ := setupReservationTest(t)
		// Comment 1 belongs to user 1.
		can, err := (&TaskComment{ID: 1, TaskID: 1}).CanDelete(s, member)
		require.NoError(t, err)
		assert.False(t, can)

		can, err = (&TaskComment{ID: 1, TaskID: 1}).CanDelete(s, &LinkSharing{ID: 9, ProjectID: 1, Permission: PermissionAdmin})
		require.NoError(t, err)
		assert.False(t, can)
	})

	t.Run("being an admin somewhere else does not help", func(t *testing.T) {
		s, _, _, bot := setupReservationTest(t)
		// Comment 2 is on task 14 in a project the bot has no access to; naming task 1 must not get around that.
		can, _ := (&TaskComment{ID: 2, TaskID: 14}).CanDelete(s, bot)
		assert.False(t, can)
		can, _ = (&TaskComment{ID: 2, TaskID: 1}).CanDelete(s, bot)
		assert.False(t, can)
	})

	t.Run("reservation comments of others stay", func(t *testing.T) {
		s, _, member, bot := setupReservationTest(t)
		reservation := &TaskReservation{TaskID: 1}
		require.NoError(t, reservation.Create(s, member))
		can, err := (&TaskComment{ID: reservation.CommentID, TaskID: 1}).CanDelete(s, bot)
		require.NoError(t, err)
		assert.False(t, can)
	})
}
