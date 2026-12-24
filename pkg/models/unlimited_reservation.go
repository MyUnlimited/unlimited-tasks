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
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"time"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// Unlimited: reservations and protected columns. Everything is stored in Vikunja's own tables as ordinary
// comments, labels and buckets, so switching back to the original image loses the enforcement but no data.
// The comment format is shared with tooling/tasks/claim.mjs in the main repository.

const (
	reservationLabel      = "Reserviert"
	reservationWorkBucket = "In Arbeit"
	reservationWebHolder  = "web"
	protectedBucketTitle  = "Angenommen"
)

// Reserving moves a card to the work column only from one of these.
var reservationWaitingBuckets = []string{"Warten auf Sprint", "Backlog", "Später", "Fragen offen", "Bereit"}

var (
	reservationClaimPattern   = regexp.MustCompile(`^\s*(?:<p>)?Reserviert für (\S+) durch [^\s<]+(?:</p>)?\s*$`)
	reservationReleasePattern = regexp.MustCompile(`^\s*(?:<p>)?Freigabe der Reservierung (\d+):`)
)

// TaskReservation says who currently works on a task.
type TaskReservation struct {
	TaskID    int64 `json:"-" param:"task"`
	CommentID int64 `json:"-"`
	// What the reservation is for: repository and branch, or "web" when made in the browser.
	Holder string     `json:"holder" readOnly:"true" doc:"What the reservation is for: repository and branch, or web when made in the browser."`
	User   *user.User `json:"user" readOnly:"true" doc:"Who holds the reservation."`
	Since  time.Time  `json:"since" readOnly:"true" doc:"When the reservation was made."`
	Locked bool       `json:"locked" readOnly:"true" doc:"Whether the reservation keeps the requesting user from changing the task."`

	web.CRUDable    `json:"-"`
	web.Permissions `json:"-"`
}

// ErrTaskReserved is returned when somebody changes a task another person has reserved.
type ErrTaskReserved struct {
	TaskID int64
	Holder string
	By     string
}

func (err ErrTaskReserved) Error() string {
	return fmt.Sprintf("Task is reserved [TaskID: %d, Holder: %s, By: %s]", err.TaskID, err.Holder, err.By)
}

// ErrCodeTaskReserved holds the unique world-error code of this error
const ErrCodeTaskReserved = 90001

// HTTPError holds the http error description
func (err ErrTaskReserved) HTTPError() web.HTTPError {
	return web.HTTPError{
		HTTPCode: http.StatusConflict,
		Code:     ErrCodeTaskReserved,
		Message:  fmt.Sprintf("This task is reserved by %s (%s).", err.By, err.Holder),
	}
}

// ErrBucketProtected is returned when somebody other than a project admin moves tasks into a protected bucket.
type ErrBucketProtected struct {
	BucketID int64
}

func (err ErrBucketProtected) Error() string {
	return fmt.Sprintf("Bucket is protected [BucketID: %d]", err.BucketID)
}

// ErrCodeBucketProtected holds the unique world-error code of this error
const ErrCodeBucketProtected = 90002

// HTTPError holds the http error description
func (err ErrBucketProtected) HTTPError() web.HTTPError {
	return web.HTTPError{
		HTTPCode: http.StatusForbidden,
		Code:     ErrCodeBucketProtected,
		Message:  "Only a project admin can do this with this column.",
	}
}

// ErrReservationCommentImmutable is returned when somebody edits the comments a reservation is made of.
type ErrReservationCommentImmutable struct {
	CommentID int64
}

func (err ErrReservationCommentImmutable) Error() string {
	return fmt.Sprintf("Reservation comments cannot be changed [CommentID: %d]", err.CommentID)
}

// ErrCodeReservationCommentImmutable holds the unique world-error code of this error
const ErrCodeReservationCommentImmutable = 90003

// HTTPError holds the http error description
func (err ErrReservationCommentImmutable) HTTPError() web.HTTPError {
	return web.HTTPError{
		HTTPCode: http.StatusForbidden,
		Code:     ErrCodeReservationCommentImmutable,
		Message:  "Comments belonging to a reservation cannot be changed.",
	}
}

// getReservations returns the active reservation per task: the oldest one which was not released.
func getReservations(s *xorm.Session, taskIDs []int64) (map[int64]*TaskReservation, error) {
	comments := []*TaskComment{}
	err := s.
		Where(builder.And(
			builder.In("task_id", taskIDs),
			builder.Or(
				builder.Like{"comment", "Reserviert für "},
				builder.Like{"comment", "Freigabe der Reservierung "},
			),
		)).
		OrderBy("id").
		Find(&comments)
	if err != nil || len(comments) == 0 {
		return nil, err
	}

	released := make(map[int64]int64)
	for _, comment := range comments {
		if match := reservationReleasePattern.FindStringSubmatch(comment.Comment); match != nil {
			if id, err := strconv.ParseInt(match[1], 10, 64); err == nil {
				released[id] = comment.TaskID
			}
		}
	}

	reservations := make(map[int64]*TaskReservation)
	userIDs := []int64{}
	authors := make(map[int64]int64)
	for _, comment := range comments {
		match := reservationClaimPattern.FindStringSubmatch(comment.Comment)
		if match == nil || released[comment.ID] == comment.TaskID || reservations[comment.TaskID] != nil {
			continue
		}
		reservations[comment.TaskID] = &TaskReservation{
			TaskID:    comment.TaskID,
			CommentID: comment.ID,
			Holder:    match[1],
			Since:     comment.Created,
		}
		authors[comment.TaskID] = comment.AuthorID
		userIDs = append(userIDs, comment.AuthorID)
	}
	if len(reservations) == 0 {
		return nil, nil
	}

	users, err := getUsersOrLinkSharesFromIDs(s, userIDs)
	if err != nil {
		return nil, err
	}
	for taskID, reservation := range reservations {
		reservation.User = users[authors[taskID]]
		if reservation.User == nil {
			// The account is gone, so nobody could ever release this.
			delete(reservations, taskID)
		}
	}
	return reservations, nil
}

// heldBy also accepts the owner of a bot: the bot works on their behalf.
func (r *TaskReservation) heldBy(a web.Auth) bool {
	doer, isUser := a.(*user.User)
	return isUser && (r.User.ID == doer.ID || r.User.BotOwnerID == doer.ID)
}

func (r *TaskReservation) asError() error {
	return ErrTaskReserved{TaskID: r.TaskID, Holder: r.Holder, By: r.User.GetName()}
}

func addReservationsToTasks(s *xorm.Session, a web.Auth, taskIDs []int64, taskMap map[int64]*Task) error {
	reservations, err := getReservations(s, taskIDs)
	if err != nil {
		return err
	}
	for taskID, reservation := range reservations {
		reservation.Locked = !reservation.heldBy(a)
		taskMap[taskID].Reservation = reservation
	}
	return nil
}

func checkTaskReservation(s *xorm.Session, a web.Auth, taskID int64) error {
	reservations, err := getReservations(s, []int64{taskID})
	if err != nil {
		return err
	}
	if reservation := reservations[taskID]; reservation != nil && !reservation.heldBy(a) {
		return reservation.asError()
	}
	return nil
}

// isHumanProjectAdmin leaves out bots: accepting wishes and lifting foreign reservations are decisions of a person.
func isHumanProjectAdmin(s *xorm.Session, a web.Auth, projectID int64) (bool, error) {
	auth, isUser := a.(*user.User)
	if !isUser {
		return false, nil
	}
	doer, err := user.GetUserByID(s, auth.ID)
	if err != nil || doer.IsBot() {
		return false, err
	}
	return (&Project{ID: projectID}).IsAdmin(s, a)
}

// checkReservationComment runs with the task row locked, so two simultaneous reservations can't both pass.
func checkReservationComment(s *xorm.Session, a web.Auth, task *Task, text string) error {
	claims := reservationClaimPattern.MatchString(text)
	release := reservationReleasePattern.FindStringSubmatch(text)
	if !claims && release == nil {
		return nil
	}
	reservations, err := getReservations(s, []int64{task.ID})
	if err != nil {
		return err
	}
	active := reservations[task.ID]
	if active == nil {
		return nil
	}
	if claims {
		return active.asError()
	}
	if release[1] != strconv.FormatInt(active.CommentID, 10) || active.heldBy(a) {
		return nil
	}
	admin, err := isHumanProjectAdmin(s, a, task.ProjectID)
	if err != nil {
		return err
	}
	if !admin {
		return active.asError()
	}
	return nil
}

// checkReservationCommentChange allows only one change: withdrawing an own claim by deleting it.
func checkReservationCommentChange(commentID int64, stored, updated string, deleting bool) error {
	touchesClaim := reservationClaimPattern.MatchString(stored) || reservationClaimPattern.MatchString(updated)
	touchesRelease := reservationReleasePattern.MatchString(stored) || reservationReleasePattern.MatchString(updated)
	if touchesRelease || (touchesClaim && !deleting) {
		return ErrReservationCommentImmutable{CommentID: commentID}
	}
	return nil
}

// checkBucketProtection keeps everyone but human project admins out of protected buckets.
func checkBucketProtection(s *xorm.Session, a web.Auth, bucket *Bucket, titles ...string) error {
	if !slices.Contains(append(titles, bucket.Title), protectedBucketTitle) {
		return nil
	}
	view, err := GetProjectViewByID(s, bucket.ProjectViewID)
	if err != nil {
		return err
	}
	admin, err := isHumanProjectAdmin(s, a, view.ProjectID)
	if err != nil {
		return err
	}
	if !admin {
		return ErrBucketProtected{BucketID: bucket.ID}
	}
	return nil
}

// reservationTaskIDs returns the task and everything it touches: related tasks from other projects the user can write to.
// Without write access they could not change those anyway, and naming them would disclose they exist.
func reservationTaskIDs(s *xorm.Session, a web.Auth, task *Task) ([]int64, error) {
	related := []*Task{}
	err := s.
		Where(builder.In("id", builder.
			Select("other_task_id").
			From("task_relations").
			Where(builder.Eq{"task_id": task.ID, "relation_kind": RelationKindRelated}))).
		And("project_id != ?", task.ProjectID).
		Find(&related)
	if err != nil {
		return nil, err
	}

	ids := []int64{task.ID}
	for _, other := range related {
		can, err := (&Project{ID: other.ProjectID}).CanWrite(s, a)
		if err != nil && !IsErrProjectIsArchived(err) {
			return nil, err
		}
		if can && err == nil {
			ids = append(ids, other.ID)
		}
	}
	slices.Sort(ids)
	return ids, nil
}

// CanCreate checks if the user can write to the task. Link shares are nobody in particular, so they can't reserve.
func (r *TaskReservation) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	if _, isUser := a.(*user.User); !isUser {
		return false, nil
	}
	return (&Task{ID: r.TaskID}).CanWrite(s, a)
}

// CanDelete checks if the user can write to the task. Whether they may lift the reservation is checked per task.
func (r *TaskReservation) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	return r.CanCreate(s, a)
}

// Create reserves a task together with its related tasks from other projects, or nothing at all.
func (r *TaskReservation) Create(s *xorm.Session, a web.Auth) error {
	doer, err := user.GetFromAuth(a)
	if err != nil {
		return err
	}
	task, err := GetTaskByIDSimple(s, r.TaskID)
	if err != nil {
		return err
	}
	ids, err := reservationTaskIDs(s, a, &task)
	if err != nil {
		return err
	}
	if _, _, err = lockViewsAndTasksForWrite(s, a, ids); err != nil {
		return err
	}
	existing, err := getReservations(s, ids)
	if err != nil {
		return err
	}

	for _, id := range ids {
		if current := existing[id]; current != nil {
			if current.User.ID == doer.ID && current.Holder == reservationWebHolder {
				continue
			}
			return current.asError()
		}
		claim := &TaskComment{
			TaskID:  id,
			Comment: fmt.Sprintf("<p>Reserviert für %s durch %s</p>", reservationWebHolder, doer.Username),
		}
		if err = claim.Create(s, a); err != nil {
			return err
		}
		if err = setReservationLabel(s, a, id, true); err != nil {
			return err
		}
	}

	if err = moveReservedTaskToWork(s, a, &task); err != nil {
		return err
	}

	reservations, err := getReservations(s, []int64{r.TaskID})
	if err != nil {
		return err
	}
	created := reservations[r.TaskID]
	r.CommentID, r.Holder, r.User, r.Since = created.CommentID, created.Holder, created.User, created.Since
	return nil
}

// Delete releases the task and every related task which is reserved for the same holder.
func (r *TaskReservation) Delete(s *xorm.Session, a web.Auth) error {
	task, err := GetTaskByIDSimple(s, r.TaskID)
	if err != nil {
		return err
	}
	ids, err := reservationTaskIDs(s, a, &task)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err = lockTaskIgnoringReservation(s, a, id); err != nil {
			return err
		}
	}
	reservations, err := getReservations(s, ids)
	if err != nil {
		return err
	}
	own := reservations[r.TaskID]
	if own == nil {
		return nil
	}

	for _, id := range ids {
		current := reservations[id]
		if current == nil || current.Holder != own.Holder || current.User.ID != own.User.ID {
			continue
		}
		release := &TaskComment{
			TaskID:  id,
			Comment: fmt.Sprintf("<p>Freigabe der Reservierung %d: im Browser freigegeben</p>", current.CommentID),
		}
		if err = release.Create(s, a); err != nil {
			return err
		}
		if err = setReservationLabel(s, a, id, false); err != nil {
			return err
		}
	}
	return nil
}

// setReservationLabel keeps the label in step so saved views can filter by it. Without such a label it does nothing.
func setReservationLabel(s *xorm.Session, a web.Auth, taskID int64, reserved bool) error {
	label := &Label{}
	exists, err := s.Where("title = ?", reservationLabel).OrderBy("id").Get(label)
	if err != nil || !exists {
		return err
	}
	onTask, err := s.Exist(&LabelTask{LabelID: label.ID, TaskID: taskID})
	if err != nil || onTask == reserved {
		return err
	}
	labelTask := &LabelTask{LabelID: label.ID, TaskID: taskID}
	if reserved {
		return labelTask.Create(s, a)
	}
	return labelTask.Delete(s, a)
}

func moveReservedTaskToWork(s *xorm.Session, a web.Auth, task *Task) error {
	current := []*Bucket{}
	err := s.
		Where(builder.In("id", builder.Select("bucket_id").From("task_buckets").Where(builder.Eq{"task_id": task.ID}))).
		Find(&current)
	if err != nil {
		return err
	}
	for _, bucket := range current {
		if !slices.Contains(reservationWaitingBuckets, bucket.Title) {
			continue
		}
		target := &Bucket{}
		exists, err := s.Where("project_view_id = ? AND title = ?", bucket.ProjectViewID, reservationWorkBucket).Get(target)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		move := &TaskBucket{TaskID: task.ID, BucketID: target.ID, ProjectViewID: target.ProjectViewID, ProjectID: task.ProjectID}
		if err = move.Update(s, a); err != nil {
			return err
		}
	}
	return nil
}
