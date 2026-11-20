package profiles

import (
	"TaskFlow/internal/domain"
	profilesUC "TaskFlow/internal/use-cases/profiles"
	"context"

	"github.com/google/uuid"
)

type fakeUseCases struct {
	updateErr error

	updateCalls int

	gotUsername  *string
	gotFirstname *string
	gotLastname  *string
	gotUserID    uuid.UUID
	gotCallerID  uuid.UUID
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

func (f *fakeUseCases) GetProfileByUserID(context.Context, uuid.UUID) (domain.Profile, error) {
	panic("implement later")
}
