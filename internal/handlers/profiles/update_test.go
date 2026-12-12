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
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestUpdateProfile(t *testing.T) {
	gin.SetMode(gin.TestMode)

	callerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	userID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	ptr := func(s string) *string { return &s }

	const validBody = `{"username":"test"}`

	tests := []struct {
		name string

		withCaller bool
		pathID     string
		body       string
		ucErr      error

		wantStatus     int
		wantError      string
		wantMessage    string
		wantFieldError string
		wantUCCall     bool
		wantUsername   *string
	}{
		{
			name:         "updates profile",
			withCaller:   true,
			pathID:       userID.String(),
			body:         validBody,
			wantStatus:   http.StatusOK,
			wantMessage:  response.ProfileUpdated,
			wantUCCall:   true,
			wantUsername: ptr("test"),
		},
		{
			name:         "forbids foreign profile change",
			withCaller:   true,
			pathID:       userID.String(),
			body:         validBody,
			ucErr:        domain.ErrForeignProfileChange,
			wantStatus:   http.StatusForbidden,
			wantError:    response.ForeignProfileChangeForbidden,
			wantUCCall:   true,
			wantUsername: ptr("test"),
		},
		{
			name:         "rejects invalid profile data",
			withCaller:   true,
			pathID:       userID.String(),
			body:         validBody,
			ucErr:        domain.ErrInvalidProfileData,
			wantStatus:   http.StatusUnprocessableEntity,
			wantError:    response.InvalidProfileData,
			wantUCCall:   true,
			wantUsername: ptr("test"),
		},
		{
			name:         "returns profile not found",
			withCaller:   true,
			pathID:       userID.String(),
			body:         validBody,
			ucErr:        domain.ErrProfileNotFound,
			wantStatus:   http.StatusNotFound,
			wantError:    response.ProfileNotFound,
			wantUCCall:   true,
			wantUsername: ptr("test"),
		},
		{
			name:         "hides internal error details",
			withCaller:   true,
			pathID:       userID.String(),
			body:         validBody,
			ucErr:        errors.New("db is down"),
			wantStatus:   http.StatusInternalServerError,
			wantError:    response.Internal,
			wantUCCall:   true,
			wantUsername: ptr("test"),
		},
		{
			name:       "requires caller in context",
			pathID:     userID.String(),
			body:       validBody,
			wantStatus: http.StatusUnauthorized,
			wantError:  response.Unauthorized,
		},
		{
			name:       "rejects malformed path id",
			withCaller: true,
			pathID:     "not-a-uuid",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
			wantError:  response.IncorrectUserID,
		},
		{
			name:           "rejects invalid body field",
			withCaller:     true,
			pathID:         userID.String(),
			body:           `{"username":"a"}`,
			wantStatus:     http.StatusUnprocessableEntity,
			wantError:      "validation failed",
			wantFieldError: "username",
		},
		{
			name:       "rejects malformed json",
			withCaller: true,
			pathID:     userID.String(),
			body:       `{"username":`,
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidRequestBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakeUseCases{updateErr: tt.ucErr}
			handler := UpdateProfile(uc, logger)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(
				http.MethodPut,
				"/api/v1/profiles"+tt.pathID,
				strings.NewReader(tt.body),
			)
			c.Request.Header.Set("Content-Type", "application/json")
			c.Params = gin.Params{{Key: "id", Value: tt.pathID}}

			if tt.withCaller {
				c.Set(domain.JWTID, callerID)
			}

			handler(c)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want = %d, body = %s", rec.Code, tt.wantStatus, rec.Body)
			}

			var got struct {
				Message string                `json:"message"`
				Error   string                `json:"error"`
				Details []response.FieldError `json:"details"`
			}

			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode body %q: %v", rec.Body.String(), err)
			}

			if got.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", got.Message, tt.wantMessage)
			}

			if got.Error != tt.wantError {
				t.Errorf("error = %q, want %q", got.Error, tt.wantError)
			}

			if tt.wantFieldError != "" {
				if len(got.Details) == 0 || got.Details[0].Field != tt.wantFieldError {
					t.Errorf("details = %+v, want first field %q", got.Details, tt.wantFieldError)
				}
			}

			wantCalls := 0
			if tt.wantUCCall {
				wantCalls = 1
			}

			if uc.updateCalls != wantCalls {
				t.Fatalf("UpdateProfile called %d times, want %d", uc.updateCalls, wantCalls)
			}

			if !tt.wantUCCall {
				return
			}

			if uc.gotUserID != userID {
				t.Errorf("userID = %s, want %s", uc.gotUserID, userID)
			}

			if uc.gotCallerID != callerID {
				t.Errorf("callerID = %s, want %s", uc.gotCallerID, callerID)
			}

			testutils.AssertOptionalString(t, "username", uc.gotUsername, tt.wantUsername)
			testutils.AssertOptionalString(t, "firstName", uc.gotFirstname, nil)
			testutils.AssertOptionalString(t, "lastName", uc.gotLastname, nil)
		})
	}
}
