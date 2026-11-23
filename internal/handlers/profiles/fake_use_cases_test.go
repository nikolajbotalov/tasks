package profiles

import (
	"TaskFlow/internal/domain"
	profilesUC "TaskFlow/internal/use-cases/profiles"
	"context"

	"github.com/google/uuid"
)

type fakeUseCases struct {
	updateErr error
	getErr    error

	updateCalls int
	getCalls    int

	gotUsername  *string
	gotFirstname *string
	gotLastname  *string
	gotUserID    uuid.UUID
	gotCallerID  uuid.UUID

	gotGetUserID uuid.UUID
	profile      domain.Profile
}

var _ profilesUC.UseCases = (*fakeUseCases)(nil)

func (f *fakeUseCases) UpdateProfile(
	ctx context.Context,
	username, firstname, lastname *string,
	userID, callerID uuid.UUID,
) error {
	f.updateCalls++

	f.gotUsername = username
	f.gotFirstname = firstname
	f.gotLastname = lastname
	f.gotUserID = userID
	f.gotCallerID = callerID

	return f.updateErr
}

func (f *fakeUseCases) GetProfileByUserID(ctx context.Context, userID uuid.UUID) (domain.Profile, error) {
	f.getCalls++

	f.gotGetUserID = userID

	return f.profile, f.getErr
}
