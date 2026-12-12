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
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func TestGetAllTaskComments(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var (
		taskID     = uuid.MustParse("11111111-1111-1111-1111-111111111111")
		commentOne = uuid.MustParse("44444444-4444-4444-4444-444444444444")
		commentTwo = uuid.MustParse("55555555-5555-5555-5555-555555555555")
	)

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	commentsPage := []domain.TaskComment{
		{ID: commentOne, TaskID: taskID, Text: "first"},
		{ID: commentTwo, TaskID: taskID, Text: "second"},
	}

	tests := []struct {
		name string

		pathID string
		query  string

		ucResponse domain.GetTaskCommentsResponse
		ucErr      error

		wantStatus   int
		wantError    string
		wantUCCall   bool
		wantPage     int
		wantLimit    int
		wantTotal    int
		wantComments []domain.TaskComment
	}{
		{
			name:   "applies default pagination",
			pathID: taskID.String(),
			ucResponse: domain.GetTaskCommentsResponse{
				Comments: commentsPage,
				Page:     1,
				Limit:    10,
				Total:    7,
			},
			wantStatus:   http.StatusOK,
			wantUCCall:   true,
			wantPage:     1,
			wantLimit:    10,
			wantTotal:    7,
			wantComments: commentsPage,
		},
		{
			name:   "forwards custom pagination",
			pathID: taskID.String(),
			query:  "page=2&limit=5",
			ucResponse: domain.GetTaskCommentsResponse{
				Comments: commentsPage,
				Page:     2,
				Limit:    5,
				Total:    7,
			},
			wantStatus:   http.StatusOK,
			wantUCCall:   true,
			wantPage:     2,
			wantLimit:    5,
			wantTotal:    7,
			wantComments: commentsPage,
		},
		{
			name:   "returns empty list",
			pathID: taskID.String(),
			ucResponse: domain.GetTaskCommentsResponse{
				Comments: []domain.TaskComment{},
				Page:     1,
				Limit:    10,
				Total:    0,
			},
			wantStatus:   http.StatusOK,
			wantUCCall:   true,
			wantPage:     1,
			wantLimit:    10,
			wantTotal:    0,
			wantComments: []domain.TaskComment{},
		},
		{
			name:       "returns internal error",
			pathID:     taskID.String(),
			ucErr:      errors.New("db is down"),
			wantStatus: http.StatusInternalServerError,
			wantError:  response.Internal,
			wantUCCall: true,
			wantPage:   1,
			wantLimit:  10,
		},
		{
			name:       "rejects non numeric page",
			pathID:     taskID.String(),
			query:      "page=abc",
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidPageParam,
		},
		{
			name:       "rejects page below one",
			pathID:     taskID.String(),
			query:      "page=0",
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidPageParam,
		},
		{
			name:       "rejects non numeric limit",
			pathID:     taskID.String(),
			query:      "limit=abc",
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidLimitParam,
		},
		{
			name:       "rejects limit above hundred",
			pathID:     taskID.String(),
			query:      "limit=101",
			wantStatus: http.StatusBadRequest,
			wantError:  response.InvalidLimitParam,
		},
		{
			name:       "rejects malformed task id",
			pathID:     "not-a-uuid",
			wantStatus: http.StatusBadRequest,
			wantError:  response.IncorrectTaskID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uc := &fakeUseCases{
				commentsResponse: tt.ucResponse,
				getListErr:       tt.ucErr,
			}
			handler := GetAllTaskComments(uc, logger)

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(
				http.MethodGet,
				"/api/v1/tasks/"+tt.pathID+"/comments?"+tt.query,
				nil,
			)
			c.Params = gin.Params{{Key: "id", Value: tt.pathID}}

			handler(c)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}

			var got struct {
				Comments *[]domain.TaskComment `json:"comments"`
				Page     int                   `json:"page"`
				Limit    int                   `json:"limit"`
				Total    int                   `json:"total"`
				Error    string                `json:"error"`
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

			if uc.getListCalls != wantCalls {
				t.Fatalf("GetCommentList called %d times, want %d", uc.getListCalls, wantCalls)
			}

			if !tt.wantUCCall {
				return
			}

			if uc.gotListTaskID != taskID {
				t.Errorf("taskID = %s, want %s", uc.gotListTaskID, taskID)
			}

			if uc.gotListPage != tt.wantPage {
				t.Errorf("page = %d, want %d", uc.gotListPage, tt.wantPage)
			}

			if uc.gotListLimit != tt.wantLimit {
				t.Errorf("limit = %d, want %d", uc.gotListLimit, tt.wantLimit)
			}

			if tt.wantError != "" {
				return
			}

			if got.Comments == nil {
				t.Fatal("comments = null, want array")
			}

			if got.Page != tt.wantPage {
				t.Errorf("response.page = %d, want %d", got.Page, tt.wantPage)
			}

			if got.Limit != tt.wantLimit {
				t.Errorf("response.limit = %d, want %d", got.Limit, tt.wantLimit)
			}

			if got.Total != tt.wantTotal {
				t.Errorf("response.total = %d, want %d", got.Total, tt.wantTotal)
			}

			if !reflect.DeepEqual(*got.Comments, tt.wantComments) {
				t.Errorf("response.comments = %+v, want %+v", *got.Comments, tt.wantComments)
			}
		})
	}
}
