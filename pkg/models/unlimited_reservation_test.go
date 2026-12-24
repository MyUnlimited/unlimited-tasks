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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

// Project 1 belongs to user 1. User 2 gets write access here, a bot of user 2 as well.
func setupReservationTest(t *testing.T) (s *xorm.Session, owner, member, bot *user.User) {
	t.Helper()
	db.LoadAndAssertFixtures(t)
	s = db.NewSession()
	t.Cleanup(func() { _ = s.Close() })
	owner, member = &user.User{ID: 1, Username: "user1"}, &user.User{ID: 2, Username: "user2"}
	bot = &user.User{Username: "bot-reservation", BotOwnerID: member.ID}
	_, err := s.Insert(bot)
	require.NoError(t, err)
	_, err = s.Insert(
		&ProjectUser{UserID: member.ID, ProjectID: 1, Permission: PermissionWrite},
		&ProjectUser{UserID: bot.ID, ProjectID: 1, Permission: PermissionAdmin},
	)
	require.NoError(t, err)
	return s, owner, member, bot
}

func TestTaskReservation(t *testing.T) {
	var reserved ErrTaskReserved

	t.Run("locks everyone else out until released", func(t *testing.T) {
		s, owner, member, _ := setupReservationTest(t)
		require.NoError(t, (&TaskReservation{TaskID: 1}).Create(s, member))

		require.ErrorAs(t, (&Task{ID: 1, Title: "changed"}).Update(s, owner), &reserved)
		require.ErrorAs(t, (&Task{ID: 1}).Delete(s, owner), &reserved)
		require.ErrorAs(t, (&LabelTask{TaskID: 1, LabelID: 1}).Create(s, owner), &reserved)
		require.ErrorAs(t, (&BulkTask{TaskIDs: []int64{2, 1}, Fields: []string{"title"}, Values: &Task{Title: "x"}}).Update(s, owner), &reserved)
		require.ErrorAs(t, (&TaskBucket{TaskID: 1, BucketID: 2, ProjectViewID: 4, ProjectID: 1}).Update(s, owner), &reserved)
		require.ErrorAs(t, (&TaskReservation{TaskID: 1}).Create(s, owner), &reserved)
		require.NoError(t, (&TaskComment{TaskID: 1, Comment: "still possible"}).Create(s, owner))
		require.NoError(t, (&Task{ID: 1, Title: "changed"}).Update(s, member))

		task := &Task{ID: 1}
		require.NoError(t, task.ReadOne(s, owner))
		require.NotNil(t, task.Reservation)
		assert.True(t, task.Reservation.Locked)
		assert.Equal(t, member.ID, task.Reservation.User.ID)

		require.NoError(t, (&TaskReservation{TaskID: 1}).Delete(s, member))
		require.NoError(t, (&Task{ID: 1, Title: "again"}).Update(s, owner))
	})

	t.Run("covers related tasks from other projects or nothing", func(t *testing.T) {
		s, owner, member, _ := setupReservationTest(t)
		_, err := s.Insert(
			&TaskRelation{TaskID: 2, OtherTaskID: 32, RelationKind: RelationKindRelated, CreatedByID: 1},
			&ProjectUser{UserID: 1, ProjectID: 2, Permission: PermissionWrite},
		)
		require.NoError(t, err)
		_, err = s.Where("project_id = 3 AND user_id IN (1, 2)").Cols("permission").Update(&ProjectUser{Permission: PermissionWrite})
		require.NoError(t, err)

		require.NoError(t, (&TaskReservation{TaskID: 32}).Create(s, member))
		require.ErrorAs(t, (&TaskReservation{TaskID: 2}).Create(s, owner), &reserved)
		assert.Equal(t, int64(32), reserved.TaskID)

		require.NoError(t, (&TaskReservation{TaskID: 32}).Delete(s, member))
		require.NoError(t, (&TaskReservation{TaskID: 2}).Create(s, owner))
		active, err := getReservations(s, []int64{2, 32})
		require.NoError(t, err)
		assert.Len(t, active, 2)

		require.NoError(t, (&TaskReservation{TaskID: 2}).Delete(s, owner))
		active, err = getReservations(s, []int64{2, 32})
		require.NoError(t, err)
		assert.Empty(t, active)
	})

	t.Run("comments from the script count, and only one wins", func(t *testing.T) {
		s, owner, member, bot := setupReservationTest(t)
		claim := &TaskComment{TaskID: 1, Comment: "<p>Reserviert für repo:feat/a durch bot-reservation</p>"}
		require.NoError(t, claim.Create(s, bot))
		require.ErrorAs(t, (&TaskComment{TaskID: 1, Comment: "<p>Reserviert für repo:feat/b durch bot-reservation</p>"}).Create(s, bot), &reserved)

		// The bot works for user 2, so they are not locked out.
		require.NoError(t, (&Task{ID: 1, Title: "by the bot's owner"}).Update(s, member))
		require.ErrorAs(t, (&Task{ID: 1, Title: "by somebody else"}).Update(s, owner), &reserved)

		claim.Comment = "nothing to see"
		var immutable ErrReservationCommentImmutable
		require.ErrorAs(t, claim.Update(s, bot), &immutable)
	})

	t.Run("moves waiting cards to the work column and leaves others alone", func(t *testing.T) {
		for title, want := range map[string]int64{"Warten auf Sprint": 2, "Backlog": 2, "Review": 1} {
			t.Run(title, func(t *testing.T) {
				s, _, member, _ := setupReservationTest(t)
				_, err := s.ID(1).Cols("title").Update(&Bucket{Title: title})
				require.NoError(t, err)
				_, err = s.ID(2).Cols("title", "limit").Update(&Bucket{Title: reservationWorkBucket})
				require.NoError(t, err)

				require.NoError(t, (&TaskReservation{TaskID: 1}).Create(s, member))
				position := &TaskBucket{}
				_, err = s.Where("task_id = 1 AND project_view_id = 4").Get(position)
				require.NoError(t, err)
				assert.Equal(t, want, position.BucketID)
			})
		}
	})

	t.Run("only the holder or a human admin releases", func(t *testing.T) {
		s, owner, member, bot := setupReservationTest(t)
		require.NoError(t, (&TaskReservation{TaskID: 1}).Create(s, owner))
		require.ErrorAs(t, (&TaskReservation{TaskID: 1}).Delete(s, member), &reserved)
		require.ErrorAs(t, (&TaskReservation{TaskID: 1}).Delete(s, bot), &reserved)
		require.NoError(t, (&TaskReservation{TaskID: 1}).Delete(s, owner))

		require.NoError(t, (&TaskReservation{TaskID: 1}).Create(s, member))
		require.NoError(t, (&TaskReservation{TaskID: 1}).Delete(s, owner))
	})
}

func TestProtectedBucket(t *testing.T) {
	s, owner, member, bot := setupReservationTest(t)
	_, err := s.ID(2).Cols("title", "limit").Update(&Bucket{Title: protectedBucketTitle})
	require.NoError(t, err)

	var protected ErrBucketProtected
	for _, doer := range []*user.User{member, bot} {
		require.ErrorAs(t, (&TaskBucket{TaskID: 1, BucketID: 2, ProjectViewID: 4, ProjectID: 1}).Update(s, doer), &protected)
		require.ErrorAs(t, (&Task{Title: "new", ProjectID: 1, BucketID: 2}).Create(s, doer), &protected)
		require.ErrorAs(t, (&Bucket{ID: 2, Title: "renamed", ProjectID: 1, ProjectViewID: 4}).Update(s, doer), &protected)
		require.ErrorAs(t, (&Bucket{ID: 3, Title: protectedBucketTitle, ProjectID: 1, ProjectViewID: 4}).Update(s, doer), &protected)
		require.ErrorAs(t, (&Bucket{ID: 2, ProjectID: 1, ProjectViewID: 4}).Delete(s, doer), &protected)
	}
	require.NoError(t, (&TaskBucket{TaskID: 1, BucketID: 2, ProjectViewID: 4, ProjectID: 1}).Update(s, owner))
	require.NoError(t, (&TaskBucket{TaskID: 1, BucketID: 3, ProjectViewID: 4, ProjectID: 1}).Update(s, member))
}
