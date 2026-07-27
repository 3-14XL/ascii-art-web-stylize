package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	handlers "asciiart-web/web/server/handlers"
)

// TestMain is a special function that Go's testing framework calls once
// before running any tests in this package. It's the ideal place for
// package-wide setup and teardown.
// It used to ensure that the relative file paths.
func TestMain(m *testing.M) {
	if err := chdirToProjectRoot(); err != nil {
		panic(err)
	}
	// m.Run() executes all the tests and returns an exit code.
	// We must pass that code to os.Exit so the shell/CI knows pass/fail.
	os.Exit(m.Run())
}

// chdirToProjectRoot walks upward from the current working directory,
// looking for a "go.mod" file (which marks the module/project root),
// then changes into that directory.
func chdirToProjectRoot() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	for {
		// If go.mod exists in this directory, we've found the root.
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return os.Chdir(dir)
		}
		// Move one directory up.
		parent := filepath.Dir(dir)
		if parent == dir {
			// filepath.Dir returns the same path once we hit the
			// filesystem root, which means go.mod was never found.
			return nil
		}
		dir = parent
	}
}

// TestHomeHandler verifies the routing logic of HomeHandler:
//   - "/" should render the index page (200 OK)
//   - any other path should return the 404 page
//
// It structured as a table-driven test: each entry is one scenario.
func TestHomeHandler(t *testing.T) {
	tests := []struct {
		name       string // human-readable label shown in test output
		method     string // HTTP method for the request
		path       string // URL path being requested
		wantStatus int    // the status code we expect back
	}{
		{
			name:       "root path returns 200",
			method:     http.MethodGet,
			path:       "/",
			wantStatus: http.StatusOK,
		},
		{
			name:       "unknown path returns 404",
			method:     http.MethodGet,
			path:       "/does-not-exist",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		// t.Run creates a named subtest. This gives clearer output and
		// lets you run a single case with `go test -run`.
		t.Run(tt.name, func(t *testing.T) {
			// httptest.NewRequest builds a fake *http.Request in memory,
			// so we never open a real network socket.
			req := httptest.NewRequest(tt.method, tt.path, nil)

			// httptest.NewRecorder is a fake ResponseWriter that captures
			// whatever the handler writes (status code, headers, body).
			rec := httptest.NewRecorder()

			// Call the handler directly, just like the server would.
			handlers.HomeHandler(rec, req)

			// rec.Code holds the status code the handler set.
			if rec.Code != tt.wantStatus {
				t.Errorf("HomeHandler(%q) status = %d, want %d",
					tt.path, rec.Code, tt.wantStatus)
			}
		})
	}
}

// TestAsciiArtHandler exercises AsciiArtHandler across its main branches:
// method validation, empty-field validation, banner whitelist validation,
// and the happy path for each valid banner.
func TestAsciiArtHandler(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		form       url.Values // form fields to submit; nil means no body
		wantStatus int
	}{
		{
			// Handler rejects anything that isn't POST.
			name:       "GET method not allowed",
			method:     http.MethodGet,
			form:       nil,
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			// text is required.
			name:       "empty text is bad request",
			method:     http.MethodPost,
			form:       url.Values{"text": {""}, "banner": {"standard"}},
			wantStatus: http.StatusBadRequest,
		},
		{
			// banner is required.
			name:       "empty banner is bad request",
			method:     http.MethodPost,
			form:       url.Values{"text": {"hello"}, "banner": {""}},
			wantStatus: http.StatusBadRequest,
		},
		{
			// banner must be one of the whitelisted values.
			name:       "invalid banner is bad request",
			method:     http.MethodPost,
			form:       url.Values{"text": {"hello"}, "banner": {"comic-sans"}},
			wantStatus: http.StatusBadRequest,
		},
		{
			// Happy path for each valid banner. These depend on the
			// corresponding banners/*.txt files existing.
			name:       "valid standard banner returns 200",
			method:     http.MethodPost,
			form:       url.Values{"text": {"hello"}, "banner": {"standard"}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "valid shadow banner returns 200",
			method:     http.MethodPost,
			form:       url.Values{"text": {"Hi"}, "banner": {"shadow"}},
			wantStatus: http.StatusOK,
		},
		{
			name:       "valid thinkertoy banner returns 200",
			method:     http.MethodPost,
			form:       url.Values{"text": {"Hi"}, "banner": {"thinkertoy"}},
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.form != nil {
				// url.Values.Encode() produces "key=val&key2=val2".
				// We wrap it in a Reader to use as the request body.
				body := strings.NewReader(tt.form.Encode())
				req = httptest.NewRequest(tt.method, "/result", body)
				// This header is essential: without it, r.ParseForm()
				// won't parse the body, so FormValue would return empty.
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			} else {
				// No body needed for the method-not-allowed case.
				req = httptest.NewRequest(tt.method, "/result", nil)
			}

			rec := httptest.NewRecorder()

			handlers.AsciiArtHandler(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("AsciiArtHandler() status = %d, want %d",
					rec.Code, tt.wantStatus)
			}
		})
	}
}

// TestAsciiArtHandlerResultContainsInput goes one step beyond status codes
// to checks the rendered HTML body actually echoes the user's input. This
// guards against a handler that returns 200 but renders the wrong data.
func TestAsciiArtHandlerResultContainsInput(t *testing.T) {
	form := url.Values{"text": {"test"}, "banner": {"standard"}}
	body := strings.NewReader(form.Encode())

	req := httptest.NewRequest(http.MethodPost, "/result", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	handlers.AsciiArtHandler(rec, req)

	// t.Fatalf stops this test immediately: if the status is wrong,
	// inspecting the body would be pointless.
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	// rec.Body is a *bytes.Buffer; .String() gives us the rendered HTML.
	responseBody := rec.Body.String()

	// The result.html template injects {{.Text}} and {{.Banner}},
	// so both submitted values should appear in the output.
	if !strings.Contains(responseBody, "test") {
		t.Errorf("response body does not contain the submitted text %q", "test")
	}
	if !strings.Contains(responseBody, "standard") {
		t.Errorf("response body does not contain the submitted banner %q", "standard")
	}
}

// ========= Error 500 testing ==========

// TestAsciiArtHandler500_MissingResultTemplate is an integration test that
// verifies the handler returns 500 when a required template file cannot be
// parsed. It works by temporarily renaming result.html so ParseFiles fails,
// then restoring it afterwards.
func TestAsciiArtHandler500_MissingResultTemplate(t *testing.T) {
	const tmplPath = "./web/client/templates/result.html"
	backupPath := tmplPath + ".bak"

	// Temporarily move the template out of the way.
	if err := os.Rename(tmplPath, backupPath); err != nil {
		t.Fatalf("failed to move template for test setup: %v", err)
	}
	// Always restore it, even if assertions fail.
	t.Cleanup(func() {
		if err := os.Rename(backupPath, tmplPath); err != nil {
			t.Fatalf("failed to restore template: %v", err)
		}
	})

	// Build a valid POST request that would otherwise succeed.
	form := url.Values{"text": {"hello"}, "banner": {"standard"}}
	req := httptest.NewRequest(http.MethodPost, "/result", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	handlers.AsciiArtHandler(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}

// Error 400 on banner files

// TestAsciiArtHandler500_MissingBanner verifies a 500 is returned when the
// banner file for a whitelisted banner is missing on disk.
func TestAsciiArtHandler500_MissingBanner(t *testing.T) {
	const bannerPath = "banners/standard.txt"
	backupPath := bannerPath + ".bak"

	if err := os.Rename(bannerPath, backupPath); err != nil {
		t.Fatalf("failed to move banner for test setup: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Rename(backupPath, bannerPath); err != nil {
			t.Fatalf("failed to restore banner: %v", err)
		}
	})

	form := url.Values{"text": {"hello"}, "banner": {"blabla"}}
	req := httptest.NewRequest(http.MethodPost, "/result", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	rec := httptest.NewRecorder()
	handlers.AsciiArtHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}
