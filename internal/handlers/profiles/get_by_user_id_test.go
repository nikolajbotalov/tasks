package profiles

import (
	"TaskFlow/internal/delivery/response"
	"TaskFlow/internal/domain"
	"TaskFlow/internal/testutils"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestGetProfileByUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	ptr := func(s string) *string { return &s }

	profile := domain.Profile{
		UserID:   userID,
		Username: ptr("test"),
	}

	tests := []struct {
		name string

		pathID string

		ucProfile domain.Profile
		ucErr     error

		wantStatus  int
		wantError   string
		wantProfile domain.Profile
		wantUCCall  bool
	}{
		{
			name:        "returns profile",
			pathID:      userID.String(),
			ucProfile:   profile,
			wantStatus:  http.StatusOK,
			wantProfile: profile,
			wantUCCall:  true,
		},
		{
			name:       "returns not found",
			pathID:     userID.String(),
			ucErr:      domain.ErrUserNotFound,
			wantStatus: http.StatusNotFound,
			wantError:  response.UserNotFound,
			wantUCCall: true,
		},
		{
			name:       "hides internal error details",
			pathID:     userID.String(),
			ucErr:      errors.New("db is down"),
			wantStatus: http.StatusInternalServerError,
			wantError:  response.Internal,
			wantUCCall: true,
		},
		{
			name:       "rejects malformed path id",
			pathID:     "not-a-uuid",
			wantStatus: http.StatusBadRequest,
			wantError:  response.IncorrectUserID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakeUseCases{
				profile: tt.ucProfile,
				getErr:  tt.ucErr,
			}
			handler := GetProfileByUserID(uc, logger)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/profiles/"+tt.pathID, nil)
			c.Params = gin.Params{{Key: "id", Value: tt.pathID}}

			handler(c)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var got struct {
				Profile domain.Profile `json:"profile"`
				Error   string         `json:"error"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode body %q: %v", rec.Body.String(), err)
			}

			if got.Error != tt.wantError {
				t.Errorf("error = %q, want %q", got.Error, tt.wantError)
			}

			wantCalls := 0
			if tt.wantUCCall {
				wantCalls = 1
			}

			if uc.getCalls != wantCalls {
				t.Fatalf("GetProfileByUserID called %d times, want %d", uc.getCalls, wantCalls)
			}

			if !tt.wantUCCall {
				return
			}

			if uc.gotGetUserID != userID {
				t.Errorf("userID = %s, want %s", uc.gotGetUserID, userID)
			}

			if tt.wantError != "" {
				return
			}

			if got.Profile.UserID != tt.wantProfile.UserID {
				t.Errorf("profile.UserID = %s, want %s", got.Profile.UserID, tt.wantProfile.UserID)
			}

			testutils.AssertOptionalString(t, "username", got.Profile.Username, tt.wantProfile.Username)
		})
	}
}
