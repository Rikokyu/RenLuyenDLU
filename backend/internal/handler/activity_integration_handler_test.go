package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestParseActivityIntegrationFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		query      string
		wantErr    bool
		wantPage   int
		wantSize   int
		wantTermID string
	}{
		{name: "defaults", wantPage: 1, wantSize: 100},
		{name: "valid filters", query: "?page=2&page_size=250&year_study=2025-2026&term_id=hk01&activity_id=17&student_code=2347A008&updated_since=2026-12-15T10:00:00Z", wantPage: 2, wantSize: 250, wantTermID: "HK01"},
		{name: "page out of range", query: "?page=0", wantErr: true},
		{name: "page size too large", query: "?page_size=501", wantErr: true},
		{name: "invalid year", query: "?year_study=2025", wantErr: true},
		{name: "invalid term", query: "?term_id=HK04", wantErr: true},
		{name: "invalid updated since", query: "?updated_since=yesterday", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/"+test.query, nil)
			context, _ := gin.CreateTestContext(httptest.NewRecorder())
			context.Request = request

			filters, err := parseActivityIntegrationFilters(context)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseActivityIntegrationFilters() error = %v, wantErr %v", err, test.wantErr)
			}
			if err != nil {
				return
			}
			if filters.Page != test.wantPage || filters.PageSize != test.wantSize {
				t.Fatalf("unexpected pagination: page=%d page_size=%d", filters.Page, filters.PageSize)
			}
			if filters.TermID != test.wantTermID {
				t.Fatalf("term_id = %q, want %q", filters.TermID, test.wantTermID)
			}
		})
	}
}

func TestNormalizeIntegrationRowsDecodesJSONBytes(t *testing.T) {
	rows := []map[string]any{
		{"state_warnings": []byte(`["bad_state"]`), "student_code": []byte("002347A008")},
		{"state_warnings": `["another_state"]`, "student_code": []byte("123456")},
	}
	got, err := normalizeIntegrationRows(rows)
	if err != nil {
		t.Fatal(err)
	}
	warnings, ok := got[0]["state_warnings"].([]string)
	if !ok || len(warnings) != 1 || warnings[0] != "bad_state" {
		t.Fatalf("state_warnings = %#v, want decoded JSON array", got[0]["state_warnings"])
	}
	if got[0]["student_code"] != "002347A008" {
		t.Fatalf("student_code = %#v, want exact UTF-8 string with leading zeros", got[0]["student_code"])
	}
	if got[1]["student_code"] != "123456" {
		t.Fatalf("numeric student_code = %#v, want string", got[1]["student_code"])
	}
	warnings, ok = got[1]["state_warnings"].([]string)
	if !ok || len(warnings) != 1 || warnings[0] != "another_state" {
		t.Fatalf("string state_warnings = %#v, want decoded JSON array", got[1]["state_warnings"])
	}
}

func TestNormalizeIntegrationRowsRejectsMalformedWarnings(t *testing.T) {
	_, err := normalizeIntegrationRows([]map[string]any{{"state_warnings": []byte(`not json`)}})
	if err == nil {
		t.Fatal("expected invalid state_warnings JSON to return an error")
	}
	_, err = normalizeIntegrationRows([]map[string]any{{"state_warnings": `not json`}})
	if err == nil {
		t.Fatal("expected malformed string state_warnings to return an error")
	}
}

func TestIntegrationHandlerRejectsUnsupportedFilters(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/students", NewActivityIntegrationHandler(nil).Students)
	request := httptest.NewRequest("GET", "/students?year_study=2025-2026", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != 400 {
		t.Fatalf("status = %d, want 400 for an unsupported filter", recorder.Code)
	}
}
