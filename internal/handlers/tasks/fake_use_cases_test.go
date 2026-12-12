package tasks

import (
	"TaskFlow/internal/domain"
	tasksUC "TaskFlow/internal/use-cases/tasks"
	"context"

	"github.com/google/uuid"
)

type fakeUseCases struct {
	createErr error

	createCalls int

	gotAuthorID    uuid.UUID
	gotAssigneeID  uuid.UUID
	gotName        string
	gotDescription string
	gotStatus      string
	gotPriority    string

	task domain.Task
}

var _ tasksUC.UseCases = (*fakeUseCases)(nil)

func (f *fakeUseCases) CreateTask(
	ctx context.Context,
	authorID, assigneeID uuid.UUID,
	name, description, status, priority string,
) (domain.Task, error) {
	f.createCalls++

	f.gotAuthorID = authorID
	f.gotAssigneeID = assigneeID
	f.gotName = name
	f.gotDescription = description
	f.gotStatus = status
	f.gotPriority = priority

	return f.task, f.createErr
}

func (f *fakeUseCases) GetAllTasks(
	context.Context, uuid.UUID, *uuid.UUID, domain.TaskStatus, domain.TaskPriority, string, int, int,
) (domain.GetAllTasksResponse, error) {
	panic("unexpected call: GetAllTasks")
}

func (f *fakeUseCases) GetTaskByID(context.Context, uuid.UUID) (domain.Task, error) {
	panic("unexpected call: GetTaskByID")
}

func (f *fakeUseCases) UpdateTask(
	context.Context, uuid.UUID, *uuid.UUID, *string, *string, *string, *string,
) error {
	panic("unexpected call: UpdateTask")
}

func (f *fakeUseCases) DeleteTask(context.Context, uuid.UUID, uuid.UUID) error {
	panic("unexpected call: DeleteTask")
}
