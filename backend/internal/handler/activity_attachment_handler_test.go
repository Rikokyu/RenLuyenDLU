package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"renluyen-dlu-backend/internal/storage"

	"github.com/gin-gonic/gin"
)

func TestSafeAttachmentFilename(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "windows path", input: `C:\temp\report.pdf`, expected: "report.pdf"},
		{name: "unix path", input: "../../report.pdf", expected: "report.pdf"},
		{name: "empty name", input: "../", expected: "tep-dinh-kem"},
		{name: "control characters", input: " report\n.pdf ", expected: "report.pdf"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := safeAttachmentFilename(test.input); got != test.expected {
				t.Fatalf("safeAttachmentFilename(%q) = %q, want %q", test.input, got, test.expected)
			}
		})
	}
}

func TestAttachmentStorageErrorsReturnRetryableResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		write      func(*gin.Context)
		wantStatus int
		wantCode   string
	}{
		{
			name: "upload unavailable",
			write: func(c *gin.Context) {
				writeAttachmentUploadStorageError(c, errors.New("connection refused"))
			},
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "storage_unavailable",
		},
		{
			name: "download missing object",
			write: func(c *gin.Context) {
				writeAttachmentDownloadStorageError(c, storage.ErrObjectNotFound)
			},
			wantStatus: http.StatusNotFound,
			wantCode:   "attachment_not_found",
		},
		{
			name: "download storage unavailable",
			write: func(c *gin.Context) {
				writeAttachmentDownloadStorageError(c, errors.New("connection refused"))
			},
			wantStatus: http.StatusBadGateway,
			wantCode:   "storage_unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			test.write(ctx)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if !strings.Contains(recorder.Body.String(), `"code":"`+test.wantCode+`"`) {
				t.Fatalf("response %s does not contain error code %q", recorder.Body.String(), test.wantCode)
			}
		})
	}
}
