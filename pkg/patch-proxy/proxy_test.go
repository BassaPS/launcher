//go:build windows

package patchproxy

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShouldAttachLauncherToken(t *testing.T) {
	cases := []struct {
		name       string
		redirected bool
		method     string
		path       string
		want       bool
	}{
		{"hkrpg appLoginByPassword", true, http.MethodPost, "/hkrpg_global/account/ma-passport/api/appLoginByPassword", true},
		{"bare appLoginByPassword", true, http.MethodPost, "/account/ma-passport/api/appLoginByPassword", true},
		{"shield login", true, http.MethodPost, "/hkrpg_global/mdk/shield/api/login", true},
		{"non-redirected host", false, http.MethodPost, "/hkrpg_global/account/ma-passport/api/appLoginByPassword", false},
		{"wrong method GET", true, http.MethodGet, "/hkrpg_global/account/ma-passport/api/appLoginByPassword", false},
		{"query_dispatch excluded", true, http.MethodGet, "/query_dispatch", false},
		{"combo granter excluded", true, http.MethodPost, "/hkrpg_global/combo/granter/login/v2/login", false},
		{"arbitrary path excluded", true, http.MethodPost, "/status/server", false},
	}
	for _, tc := range cases {
		if got := shouldAttachLauncherToken(tc.redirected, tc.method, tc.path); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestIsValidLauncherToken(t *testing.T) {
	valid := strings.Repeat("a", 64)
	if !isValidLauncherToken(valid) {
		t.Fatalf("expected 64 lowercase hex token to be valid")
	}
	for _, bad := range []string{
		"",
		strings.Repeat("a", 63),
		strings.Repeat("a", 65),
		strings.Repeat("A", 64),
		strings.Repeat("g", 64),
		valid[:62] + "\r\n",
	} {
		if isValidLauncherToken(bad) {
			t.Errorf("expected invalid token %q to be rejected", bad)
		}
	}
}

func TestForwardAttachesLauncherTokenOnlyForRedirectedLogin(t *testing.T) {
	t.Chdir(t.TempDir())
	validTok := strings.Repeat("0123456789abcdef", 4)
	var seenHeader string
	var seenPath string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		seenHeader = r.Header.Get(launcherTokenHeader)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"retcode":0}`))
	}))
	defer target.Close()

	p, err := New(target.URL, PatchOptions{})
	if err != nil {
		t.Fatalf("New proxy: %v", err)
	}
	p.SetLauncherTokenProvider(func() string { return validTok })

	// 1. Redirected miHoYo host + appLoginByPassword -> attaches token
	req := httptest.NewRequest(http.MethodPost, "http://hkrpg-sdk-os-static.hoyoverse.com/hkrpg_global/account/ma-passport/api/appLoginByPassword", strings.NewReader(`{}`))
	req.Host = "hkrpg-sdk-os-static.hoyoverse.com"
	var out bytes.Buffer
	p.forward(&out, req, false, "")
	if seenPath != "/hkrpg_global/account/ma-passport/api/appLoginByPassword" {
		t.Fatalf("unexpected upstream path %q", seenPath)
	}
	if seenHeader != validTok {
		t.Fatalf("expected launcher token header to be attached on appLoginByPassword, got %q", seenHeader)
	}

	// 2. Redirected miHoYo host + query_dispatch -> must NOT attach token (and strips spoofed header)
	seenHeader = ""
	req2 := httptest.NewRequest(http.MethodGet, "http://globaldp-prod-os01.starrails.com/query_dispatch", nil)
	req2.Host = "globaldp-prod-os01.starrails.com"
	req2.Header.Set(launcherTokenHeader, validTok)
	out.Reset()
	p.forward(&out, req2, false, "")
	if seenHeader != "" {
		t.Fatalf("expected no launcher token header on query_dispatch, got %q", seenHeader)
	}

	// 3. Invalid token returned by provider -> must NOT attach header
	p.SetLauncherTokenProvider(func() string { return "not-valid" })
	seenHeader = ""
	req3 := httptest.NewRequest(http.MethodPost, "http://hkrpg-sdk-os-static.hoyoverse.com/hkrpg_global/account/ma-passport/api/appLoginByPassword", strings.NewReader(`{}`))
	req3.Host = "hkrpg-sdk-os-static.hoyoverse.com"
	out.Reset()
	p.forward(&out, req3, false, "")
	if seenHeader != "" {
		t.Fatalf("expected invalid token not to be attached, got %q", seenHeader)
	}
}
