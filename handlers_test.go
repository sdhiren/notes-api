package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// do sends one request to the API and returns the recorded response.
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCreateAndGetNote(t *testing.T) {
	h := NewServer(NewStore())
	rec := do(t, h, "POST", "/notes", `{"text":"buy milk"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d, want %d", rec.Code, http.StatusCreated)
	}
	rec = do(t, h, "GET", "/notes/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: got %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "buy milk") {
		t.Fatalf("get: body %q does not contain the note text", rec.Body.String())
	}
}

func TestCreateNoteRequiresText(t *testing.T) {
	h := NewServer(NewStore())
	rec := do(t, h, "POST", "/notes", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestListNotes(t *testing.T) {
	h := NewServer(NewStore())
	do(t, h, "POST", "/notes", `{"text":"first"}`)
	do(t, h, "POST", "/notes", `{"text":"second"}`)
	rec := do(t, h, "GET", "/notes", "")
	body := rec.Body.String()
	if !strings.Contains(body, "first") || !strings.Contains(body, "second") {
		t.Fatalf("list: body %q is missing a note", body)
	}
}

func TestGetMissingNote(t *testing.T) {
	h := NewServer(NewStore())
	rec := do(t, h, "GET", "/notes/42", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestGetNoteBadID(t *testing.T) {
	h := NewServer(NewStore())
	rec := do(t, h, "GET", "/notes/abc", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestDeleteNote(t *testing.T) {
	h := NewServer(NewStore())
	do(t, h, "POST", "/notes", `{"text":"temporary"}`)
	rec := do(t, h, "DELETE", "/notes/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want %d", rec.Code, http.StatusNoContent)
	}
	rec = do(t, h, "GET", "/notes/1", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want %d", rec.Code, http.StatusNotFound)
	}
}
