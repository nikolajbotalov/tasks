package tasks

import (
	"TaskFlow/internal/delivery/response"
	"TaskFlow/internal/domain"
	"TaskFlow/internal/testutils"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestCreateTask(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var (
		authorID   = uuid.MustParse("11111111-1111-1111-1111-111111111111")
		assigneeID = uuid.MustParse("22222222-2222-2222-2222-222222222222")
		taskID     = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	)

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	ptr := func(s string) *string { return &s }

	task := domain.Task{
		ID:          taskID,
		Name:        "test",
		Description: "description",
		AuthorID:    authorID,
		AssigneeID:  assigneeID,
		Status:      ptr("to_do"),
		Priority:    ptr("low"),
	}

	fullBody := fmt.Sprintf(
		`{"name":"write tests","description":"cover create","assignee_id":%q,"status":"to_do","priority":"low"}`,
		assigneeID.String(),
	)

	tests := []struct {
		name string

		withCaller bool
		body       string
		ucErr      error

		wantStatus     int
		wantError      string
		wantFieldError string
		wantUCCall     bool

		wantAssigneeID  uuid.UUID
		wantName        string
		wantDescription string
		wantStatusVal   string
		wantPriority    string
	}{
		{
			name:            "creates task",
			withCaller:      true,
			body:            fullBody,
			wantStatus:      http.StatusCreated,
			wantUCCall:      true,
			wantAssigneeID:  assigneeID,
			wantName:        "write tests",
			wantDescription: "cover create",
			wantStatusVal:   "to_do",
			wantPriority:    "low",
		},
		{
			name:           "creates task with defaults from empty fields",
			withCaller:     true,
			body:           `{"name":"write tests"}`,
			wantStatus:     http.StatusCreated,
			wantUCCall:     true,
			wantAssigneeID: uuid.Nil,
			wantName:       "write tests",
			wantStatusVal:  "",
			wantPriority:   "",
		},
		{
			name:            "hides internal error details",
			withCaller:      true,
			body:            fullBody,
			ucErr:           errors.New("db is down"),
			wantStatus:      http.StatusInternalServerError,
			wantError:       response.Internal,
			wantUCCall:      true,
			wantAssigneeID:  assigneeID,
			wantName:        "write tests",
			wantDescription: "cover create",
			wantStatusVal:   "to_do",
			wantPriority:    "low",
		},
		{
			name:       "requires caller in context",
			body:       fullBody,
			wantStatus: http.StatusUnauthorized,
			wantError:  response.Unauthorized,
		},
		{
			name:           "rejects too short name",
			withCaller:     true,
			body:           `{"name":"a"}`,
			wantStatus:     http.StatusUnprocessableEntity,
			wantError:      "validation failed",
			wantFieldError: "name",
		},
		{
			name:           "rejects unknown status",
			withCaller:     true,
			body:           `{"name":"write tests","status":"bogus"}`,
			wantStatus:     http.StatusUnprocessableEntity,
			wantError:      "validation failed",
			wantFieldError: "status",
		},
		{
			name:       "rejects malformed assignee uuid",
			withCaller: true,
			body:       `{"name":"write tests","assignee_id":"not-a-uuid"}`,
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidRequestBody,
		},
		{
			name:       "rejects malformed json",
			withCaller: true,
			body:       `{"name":`,
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidRequestBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakeUseCases{
				task:      task,
				createErr: tt.ucErr,
			}
			handler := CreateTask(uc, logger)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(
				http.MethodPost,
				"/api/v1/tasks",
				strings.NewReader(tt.body),
			)
			c.Request.Header.Set("Content-Type", "application/json")

			if tt.withCaller {
				c.Set(domain.JWTID, authorID)
			}

			handler(c)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var got struct {
				ID          uuid.UUID `json:"id"`
				Name        string    `json:"name"`
				Description string    `json:"description"`
				AuthorID    uuid.UUID `json:"author_id"`
				AssigneeID  uuid.UUID `json:"assignee_id"`
				Status      *string   `json:"status"`
				Priority    *string   `json:"priority"`

				Error   string                `json:"error"`
				Details []response.FieldError `json:"details"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode body %q: %v", rec.Body.String(), err)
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

			if uc.createCalls != wantCalls {
				t.Fatalf("CreateTask called %d times, want %d", uc.createCalls, wantCalls)
			}

			if !tt.wantUCCall {
				return
			}

			if uc.gotAuthorID != authorID {
				t.Errorf("authorID = %s, want %s", uc.gotAuthorID, authorID)
			}

			if uc.gotAssigneeID != tt.wantAssigneeID {
				t.Errorf("assigneeID = %s, want %s", uc.gotAssigneeID, tt.wantAssigneeID)
			}

			if uc.gotName != tt.wantName {
				t.Errorf("name = %q, want %q", uc.gotName, tt.wantName)
			}

			if uc.gotDescription != tt.wantDescription {
				t.Errorf("description = %q, want %q", uc.gotDescription, tt.wantDescription)
			}

			if uc.gotStatus != tt.wantStatusVal {
				t.Errorf("status = %q, want %q", uc.gotStatus, tt.wantStatusVal)
			}

			if uc.gotPriority != tt.wantPriority {
				t.Errorf("priority = %q, want %q", uc.gotPriority, tt.wantPriority)
			}

			if tt.wantError != "" {
				return
			}

			if got.ID != task.ID {
				t.Errorf("task.ID = %s, want %s", got.ID, task.ID)
			}

			if got.Name != task.Name {
				t.Errorf("task.Name = %q, want %q", got.Name, task.Name)
			}

			if got.AuthorID != task.AuthorID {
				t.Errorf("task.AuthorID = %s, want %s", got.AuthorID, task.AuthorID)
			}

			if got.AssigneeID != task.AssigneeID {
				t.Errorf("task.AssigneeID = %s, want %s", got.AssigneeID, task.AssigneeID)
			}

			testutils.AssertOptionalString(t, "status", got.Status, task.Status)
			testutils.AssertOptionalString(t, "priority", got.Priority, task.Priority)
		})
	}
}
