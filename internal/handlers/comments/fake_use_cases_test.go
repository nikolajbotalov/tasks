package comments

import (
	"TaskFlow/internal/domain"
	commentsUC "TaskFlow/internal/use-cases/comment"
	"context"

	"github.com/google/uuid"
)

type fakeUseCases struct {
	createErr  error
	getListErr error

	createCalls  int
	getListCalls int

	gotTaskID   uuid.UUID
	gotAuthorID uuid.UUID
	gotText     string

	gotListTaskID uuid.UUID
	gotListPage   int
	gotListLimit  int

	comment          domain.TaskComment
	commentsResponse domain.GetTaskCommentsResponse
}

var _ commentsUC.UseCases = (*fakeUseCases)(nil)

func (f *fakeUseCases) CreateComment(
	ctx context.Context,
	taskID, authorID uuid.UUID,
	text string,
) (domain.TaskComment, error) {
	f.createCalls++

	f.gotTaskID = taskID
	f.gotAuthorID = authorID
	f.gotText = text

	return f.comment, f.createErr
}

func (f *fakeUseCases) GetCommentList(
	ctx context.Context,
	taskID uuid.UUID,
	page, limit int,
) (domain.GetTaskCommentsResponse, error) {
	f.getListCalls++

	f.gotListTaskID = taskID
	f.gotListPage = page
	f.gotListLimit = limit

	return f.commentsResponse, f.getListErr
}
