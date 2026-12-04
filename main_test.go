package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func submit(action, input, banner string) *httptest.ResponseRecorder {
	form := url.Values{"action": {action}, "input": {input}, "banner": {banner}}
	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	newMux().ServeHTTP(w, req)
	return w
}

func TestGenerateAndExport(t *testing.T) {
	page := submit("generate", "Hello", "standard.txt")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "<pre>") {
		t.Fatalf("generation failed: %d", page.Code)
	}
	export := submit("export", "Hello", "standard.txt")
	want, err := generate("Hello", "standard.txt")
	if err != nil || export.Code != http.StatusOK || export.Body.String() != want {
		t.Fatalf("export failed: %d", export.Code)
	}
	if !strings.Contains(export.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal("missing download header")
	}
}

func TestIndependentRequests(t *testing.T) {
	submit("generate", "UniqueVisitorInput", "shadow.txt")
	w := httptest.NewRecorder()
	newMux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ascii-art", nil))
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "UniqueVisitorInput") {
		t.Fatal("previous visitor's input leaked")
	}
	other := submit("export", "Other", "shadow.txt")
	want, err := generate("Other", "shadow.txt")
	if err != nil || other.Code != http.StatusOK || other.Body.String() != want {
		t.Fatal("export did not use current request")
	}
}

func TestTestAll(t *testing.T) {
	w := submit("testall", "Hi", "")
	if w.Code != http.StatusOK || strings.Count(w.Body.String(), "<pre>") != 3 {
		t.Fatalf("expected three results: %d", w.Code)
	}
}

func TestInvalidInput(t *testing.T) {
	for _, tc := range []struct{input, banner string}{
		{"", "standard.txt"}, {"é", "standard.txt"},
		{"Hi", "../go.mod"}, {strings.Repeat("a", 501), "standard.txt"},
	} {
		if w := submit("generate", tc.input, tc.banner); w.Code != http.StatusBadRequest {
			t.Errorf("expected bad request, got %d", w.Code)
		}
	}
}

func TestTheme(t *testing.T) {
	form := url.Values{"action": {"apply"}, "theme": {"dark"}, "mode": {"generate"}, "input": {"Hi"}, "banner": {"standard.txt"}}
	req := httptest.NewRequest(http.MethodPost, "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	newMux().ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `class="dark"`) || !strings.Contains(w.Body.String(), "<pre>") {
		t.Fatal("theme application failed")
	}
	if len(w.Result().Cookies()) == 0 || w.Result().Cookies()[0].Value != "dark" {
		t.Fatal("missing theme cookie")
	}
}
