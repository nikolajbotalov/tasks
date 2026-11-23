package comments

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

func TestCreateTaskComment(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var (
		taskID    = uuid.MustParse("11111111-1111-1111-1111-111111111111")
		authorID  = uuid.MustParse("22222222-2222-2222-2222-222222222222")
		commentID = uuid.MustParse("33333333-3333-3333-3333-333333333333")
	)

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	comment := domain.TaskComment{
		ID:       commentID,
		TaskID:   taskID,
		AuthorID: authorID,
		Text:     "first comment",
	}

	const validBody = `{"text":"first comment"}`

	tests := []struct {
		name string

		withCaller bool
		pathID     string
		body       string
		ucErr      error

		wantStatus     int
		wantError      string
		wantFieldError string
		wantUCCall     bool
		wantText       string
	}{
		{
			name:       "creates comment",
			withCaller: true,
			pathID:     taskID.String(),
			body:       validBody,
			wantStatus: http.StatusCreated,
			wantUCCall: true,
			wantText:   "first comment",
		},
		{
			name:       "returns task not found",
			withCaller: true,
			pathID:     taskID.String(),
			body:       validBody,
			ucErr:      domain.ErrTaskNotFound,
			wantStatus: http.StatusNotFound,
			wantError:  response.TaskNotFound,
			wantUCCall: true,
			wantText:   "first comment",
		},
		{
			name:       "hides internal error details",
			withCaller: true,
			pathID:     taskID.String(),
			body:       validBody,
			ucErr:      errors.New("db is down"),
			wantStatus: http.StatusInternalServerError,
			wantError:  response.Internal,
			wantUCCall: true,
			wantText:   "first comment",
		},
		{
			name:       "requires caller in context",
			pathID:     taskID.String(),
			body:       validBody,
			wantStatus: http.StatusUnauthorized,
			wantError:  response.Unauthorized,
		},
		{
			name:       "rejects malformed task id",
			withCaller: true,
			pathID:     "not-a-uuid",
			body:       validBody,
			wantStatus: http.StatusBadRequest,
			wantError:  response.IncorrectTaskID,
		},
		{
			name:           "rejects missing text",
			withCaller:     true,
			pathID:         taskID.String(),
			body:           `{}`,
			wantStatus:     http.StatusUnprocessableEntity,
			wantError:      "validation failed",
			wantFieldError: "text",
		},
		{
			name:           "rejects too short text",
			withCaller:     true,
			pathID:         taskID.String(),
			body:           `{"text":"a"}`,
			wantStatus:     http.StatusUnprocessableEntity,
			wantError:      "validation failed",
			wantFieldError: "text",
		},
		{
			name:       "rejects malformed json",
			withCaller: true,
			pathID:     taskID.String(),
			body:       `{"text":`,
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidRequestBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakeUseCases{
				comment:   comment,
				createErr: tt.ucErr,
			}
			handler := CreateTaskComment(uc, logger)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost,
				"/api/v1/task/"+tt.pathID+"/comments",
				strings.NewReader(tt.body),
			)
			c.Request.Header.Set("Content-Type", "application/json")
			c.Params = gin.Params{{Key: "id", Value: tt.pathID}}

			if tt.withCaller {
				c.Set(domain.JWTID, authorID)
			}

			handler(c)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var got struct {
				ID       uuid.UUID `json:"id"`
				TaskID   uuid.UUID `json:"task_id"`
				AuthorID uuid.UUID `json:"author_id"`
				Text     string    `json:"text"`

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
				t.Fatalf("CreateComment called %d times, want %d", uc.createCalls, wantCalls)
			}

			if !tt.wantUCCall {
				return
			}

			if uc.gotTaskID != taskID {
				t.Errorf("taskID = %s, want %s", uc.gotTaskID, taskID)
			}

			if uc.gotAuthorID != authorID {
				t.Errorf("authorID = %s, want %s", uc.gotAuthorID, authorID)
			}

			if uc.gotText != tt.wantText {
				t.Errorf("text = %q, want %q", uc.gotText, tt.wantText)
			}

			if tt.wantError != "" {
				return
			}

			if got.ID != comment.ID {
				t.Errorf("comment.ID = %s, want %s", got.ID, comment.ID)
			}

			if got.TaskID != comment.TaskID {
				t.Errorf("comment.TaskID = %s, want %s", got.TaskID, comment.TaskID)
			}

			if got.AuthorID != comment.AuthorID {
				t.Errorf("comment.AuthorID = %s, want %s", got.AuthorID, comment.AuthorID)
			}

			if got.Text != comment.Text {
				t.Errorf("comment.Text = %q, want %q", got.Text, comment.Text)
			}
		})
	}
}
