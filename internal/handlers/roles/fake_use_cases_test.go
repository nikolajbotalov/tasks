package roles

import (
	"TaskFlow/internal/domain"
	rolesUC "TaskFlow/internal/use-cases/roles"
	"context"

	"github.com/google/uuid"
)

type fakeUseCases struct {
	updateErr error
	getAllErr error

	updateCalls int
	getAllCalls int

	gotTargetID uuid.UUID
	gotCallerID uuid.UUID
	gotRole     string

	roles domain.GetUserRolesResponse
}

var _ rolesUC.UseCases = (*fakeUseCases)(nil)

func (f *fakeUseCases) UpdateUserRole(
	ctx context.Context,
	targetID, curUserID uuid.UUID,
	role string,
) error {
	f.updateCalls++

	f.gotTargetID = targetID
	f.gotCallerID = curUserID
	f.gotRole = role

	return f.updateErr
}

func (f *fakeUseCases) GetAllUsersRoles(ctx context.Context) (domain.GetUserRolesResponse, error) {
	f.getAllCalls++

	return f.roles, f.getAllErr
}
