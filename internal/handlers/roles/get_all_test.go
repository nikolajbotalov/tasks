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
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetAllUsersRoles(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	rolesResponse := domain.GetUserRolesResponse{
		Roles: []domain.Role{domain.RoleAdmin, domain.RoleUser, domain.RoleViewer},
	}

	tests := []struct {
		name string

		ucResponse domain.GetUserRolesResponse
		ucErr      error

		wantStatus int
		wantError  string
		wantRoles  []domain.Role
	}{
		{
			name:       "returns roles",
			ucResponse: rolesResponse,
			wantStatus: http.StatusOK,
			wantRoles:  rolesResponse.Roles,
		},
		{
			name:       "returns empty list",
			ucResponse: domain.GetUserRolesResponse{Roles: []domain.Role{}},
			wantStatus: http.StatusOK,
			wantRoles:  []domain.Role{},
		},
		{
			name:       "hides internal error details",
			ucErr:      errors.New("db is down"),
			wantStatus: http.StatusInternalServerError,
			wantError:  response.Internal,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakeUseCases{
				roles:     tt.ucResponse,
				getAllErr: tt.ucErr,
			}
			handler := GetAllUsersRoles(uc, logger)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/users/roles", nil)

			handler(c)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var got struct {
				Roles *[]domain.Role `json:"roles"`
				Error string         `json:"error"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode body %q: %v", rec.Body.String(), err)
			}

			if got.Error != tt.wantError {
				t.Errorf("error = %q, want %q", got.Error, tt.wantError)
			}

			if uc.getAllCalls != 1 {
				t.Fatalf("GetAllUsersRoles called %d times, want 1", uc.getAllCalls)
			}

			if tt.wantError != "" {
				return
			}

			if got.Roles == nil {
				t.Fatalf("roles = null, want array")
			}

			if !reflect.DeepEqual(*got.Roles, tt.wantRoles) {
				t.Errorf("roles = %v, want %v", *got.Roles, tt.wantRoles)
			}
		})
	}
}
