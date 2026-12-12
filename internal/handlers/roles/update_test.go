package roles

import (
	"TaskFlow/internal/delivery/response"
	"TaskFlow/internal/domain"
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

func TestUpdateUserRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	callerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	targetID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	const validBody = `{"role":"admin"}`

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
		wantRole       string
	}{
		{
			name:        "updates role",
			withCaller:  true,
			pathID:      targetID.String(),
			body:        validBody,
			wantStatus:  http.StatusOK,
			wantMessage: response.RoleUpdated,
			wantUCCall:  true,
			wantRole:    "admin",
		},
		{
			name:       "forbids own role change",
			withCaller: true,
			pathID:     callerID.String(),
			body:       validBody,
			ucErr:      domain.ErrSelfRoleChange,
			wantStatus: http.StatusForbidden,
			wantError:  response.OwnRoleChangeForbidden,
			wantUCCall: true,
			wantRole:   "admin",
		},
		{
			name:       "conflicts on demoting last admin",
			withCaller: true,
			pathID:     targetID.String(),
			body:       validBody,
			ucErr:      domain.ErrLastAdmin,
			wantStatus: http.StatusConflict,
			wantError:  response.LastAdminDemotingForbidden,
			wantUCCall: true,
			wantRole:   "admin",
		},
		{
			name:       "rejects unknown role",
			withCaller: true,
			pathID:     targetID.String(),
			body:       `{"role":"owner"}`,
			ucErr:      domain.ErrUnknownRole,
			wantStatus: http.StatusUnprocessableEntity,
			wantError:  response.UnknownRole,
			wantUCCall: true,
			wantRole:   "owner",
		},
		{
			name:       "returns user not found",
			withCaller: true,
			pathID:     targetID.String(),
			body:       validBody,
			ucErr:      domain.ErrUserNotFound,
			wantStatus: http.StatusNotFound,
			wantError:  response.UserNotFound,
			wantUCCall: true,
			wantRole:   "admin",
		},
		{
			name:       "hides internal error details",
			withCaller: true,
			pathID:     targetID.String(),
			body:       validBody,
			ucErr:      errors.New("db is down"),
			wantStatus: http.StatusInternalServerError,
			wantError:  response.Internal,
			wantUCCall: true,
			wantRole:   "admin",
		},
		{
			name:       "requires caller in context",
			pathID:     targetID.String(),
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
			name:           "rejects missing role in body",
			withCaller:     true,
			pathID:         targetID.String(),
			body:           `{}`,
			wantStatus:     http.StatusUnprocessableEntity,
			wantError:      "validation failed",
			wantFieldError: "role",
		},
		{
			name:       "rejects malformed json",
			withCaller: true,
			pathID:     targetID.String(),
			body:       `{"role":`,
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidRequestBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakeUseCases{updateErr: tt.ucErr}
			handler := UpdateUserRole(uc, logger)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(
				http.MethodPost,
				"/api/v1/users"+tt.pathID+"/roles",
				strings.NewReader(tt.body),
			)
			c.Request.Header.Set("Content-Type", "application/json")
			c.Params = gin.Params{{Key: "id", Value: tt.pathID}}

			if tt.withCaller {
				c.Set(domain.JWTID, callerID)
			}

			handler(c)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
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
				t.Errorf("message = %s, want %s", got.Message, tt.wantMessage)
			}

			if got.Error != tt.wantError {
				t.Errorf("error = %s, want %s", got.Error, tt.wantError)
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
				t.Fatalf("UpdateUserRole called %d times, want %d", uc.updateCalls, wantCalls)
			}

			if !tt.wantUCCall {
				return
			}

			if uc.gotTargetID != targetID && tt.pathID == targetID.String() {
				t.Errorf("targetID = %s, want %s", uc.gotTargetID, targetID)
			}

			if uc.gotCallerID != callerID {
				t.Errorf("callerID = %s, want %s", uc.gotCallerID, callerID)
			}

			if uc.gotRole != tt.wantRole {
				t.Errorf("role = %q, want %q", uc.gotRole, tt.wantRole)
			}
		})
	}
}
