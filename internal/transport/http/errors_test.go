package httptransport

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWriteDocumentErrorIncludesDeveloperDiagnostics(t *testing.T) {
	response := httptest.NewRecorder()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	err := errors.New("query physical documents: no such table: tbl_testdocument")
	writeDocumentErrorWithOptions(response, err, true, logger)
	if response.Code != http.StatusInternalServerError { t.Fatalf("status = %d", response.Code) }

	var body struct {
		Error string `json:"error"`
		Code string `json:"code"`
		Details struct {
			Message string `json:"message"`
			File string `json:"file"`
			Line int `json:"line"`
			Stack []struct { File string `json:"file"`; Line int `json:"line"` } `json:"stack"`
		} `json:"details"`
	}
	if err:=json.Unmarshal(response.Body.Bytes(),&body);err!=nil { t.Fatalf("decode: %v",err) }
	if body.Code!="INTERNAL_ERROR" { t.Fatalf("code = %q",body.Code) }
	if !strings.Contains(body.Error,"nodra db migrate") { t.Fatalf("message = %q",body.Error) }
	if !strings.HasSuffix(body.Details.File,"internal/transport/http/response.go") || body.Details.Line<1 {
		t.Fatalf("source = %q:%d",body.Details.File,body.Details.Line)
	}
	if len(body.Details.Stack)==0 || body.Details.Message!=err.Error() { t.Fatalf("missing details: %+v",body.Details) }
}

func TestWriteDocumentErrorRedactsDiagnosticsOutsideDevelopment(t *testing.T) {
	response:=httptest.NewRecorder()
	var logs bytes.Buffer
	logger:=slog.New(slog.NewTextHandler(&logs,nil))
	writeDocumentErrorWithOptions(response,errors.New("sensitive database detail"),false,logger)
	var body map[string]any
	if err:=json.Unmarshal(response.Body.Bytes(),&body);err!=nil { t.Fatalf("decode: %v",err) }
	if body["error"]!="internal server error" { t.Fatalf("error = %v",body["error"]) }
	if body["code"]!="INTERNAL_ERROR" { t.Fatalf("code = %v",body["code"]) }
	if _,ok:=body["details"];ok { t.Fatal("production response must not contain diagnostics") }
	if strings.Contains(response.Body.String(),"sensitive database detail") { t.Fatal("production response leaked internal error") }
	if !strings.Contains(logs.String(),"sensitive database detail") { t.Fatal("expected error in server logs") }
}
