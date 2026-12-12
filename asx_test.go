package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEndpointTrust(t *testing.T) {
	for _, raw := range []string{"http://user:secret@localhost", "https://localhost/?secret=x", "file:///etc/passwd", "http://localhost/a", "https://host/#x", ""} {
		if _, e := endpointURL(raw); e == nil || strings.Contains(e.Error(), "secret") {
			t.Errorf("unsafe endpoint accepted or echoed")
		}
	}
	p := profile{name: "sandbox", endpoint: "http://127.0.0.1:12345", settings: map[string]string{"aws_access_key_id": "test", "aws_secret_access_key": "test"}}
	a := app{cfg: preferences{Profiles: map[string]preference{}}}
	if a.validateLocal(p) == nil {
		t.Fatal("implicit trust")
	}
	a.cfg.Profiles[p.name] = preference{EndpointHash: digest(p.endpoint)}
	if err := a.validateLocal(p); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"aws_access_key_id", "aws_secret_access_key", "aws_session_token", "sso_session", "role_arn", "credential_process", "source_profile"} {
		old := p.settings[key]
		p.settings[key] = "other"
		if a.validateLocal(p) == nil {
			t.Errorf("allowed %s", key)
		}
		if old == "" {
			delete(p.settings, key)
		} else {
			p.settings[key] = old
		}
	}
	p.endpoint += "0"
	if a.validateLocal(p) == nil {
		t.Fatal("trust survived changed URL")
	}
}

func TestProbeRejectsRedirect(t *testing.T) {
	dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("followed redirect") }))
	defer dst.Close()
	src := httptest.NewServer(http.RedirectHandler(dst.URL, http.StatusFound))
	defer src.Close()
	if probe(src.URL) == nil {
		t.Fatal("accepted redirect")
	}
}

func TestMigrationPreservesOtherExports(t *testing.T) {
	keep := "export AWS_PROFILE=work\n# comment\nPS1='hello'\n"
	lines := "export AWS_DEFAULT_REGION=us-east-1\nexport AWS_ENDPOINT_URL=\"" + floci + "\"\nexport AWS_ACCESS_KEY_ID=EXAMPLE\nexport AWS_SECRET_ACCESS_KEY='EXAMPLE'\n"
	b, err := removeFloci([]byte(keep + lines))
	if err != nil || string(b) != keep {
		t.Fatal("unexpected modification", err)
	}
	for _, v := range []string{lines + lines, strings.ReplaceAll(lines, floci, localstack), strings.ReplaceAll(lines, "EXAMPLE", "$dynamic"), keep} {
		if _, e := removeFloci([]byte(v)); e == nil {
			t.Fatal("accepted ambiguous exports")
		}
	}
}

func TestShellRoundTrip(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "pwsh"} {
		script, e := hook(shell, "switch_aws")
		if e != nil {
			t.Fatal(e)
		}
		if strings.Contains(script, "@BIN@") || !strings.Contains(script, "switch_aws") {
			t.Fatal(shell)
		}
		orig := []byte("# keep\r\nexport FOO=1")
		added, e := replaceHook(orig, script)
		if e != nil {
			t.Fatal(e)
		}
		repeated, e := replaceHook(added, script)
		if e != nil || !bytes.Equal(added, repeated) {
			t.Fatalf("non-idempotent %s", shell)
		}
		removed, e := replaceHook(repeated, "")
		if e != nil || !bytes.Equal(removed, orig) {
			t.Fatalf("lossy removal %s", shell)
		}
	}
	if _, e := replaceHook([]byte(begin+"\nkeep\n"), ""); e == nil {
		t.Fatal("removed unrelated content")
	}
	if _, e := hook("bash", "name;touch x"); e == nil {
		t.Fatal("unsafe function name")
	}
}

func TestRollback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if e := os.WriteFile(path, []byte("before"), 0600); e != nil {
		t.Fatal(e)
	}
	first := change{path, []byte("before"), []byte("after"), 0600}
	// A second write to a non-regular file must roll the first one back.
	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Skip(err)
	}
	second := change{link, []byte("before"), []byte("new"), 0600}
	if apply(first, second) == nil {
		t.Fatal("expected write failure")
	}
	b, e := os.ReadFile(path)
	if e != nil || string(b) != "before" {
		t.Fatal("rollback failed")
	}
}

func TestUnsafePreferences(t *testing.T) {
	files := paths{prefs: filepath.Join(t.TempDir(), "config.toml")}
	for _, value := range []string{"default='$(echo unsafe)'", "[profiles.w]\nlabel='evil\u001b'", "[profiles.w]\naccount='1'", "[profiles.w]\ncolor='orange'", "[profiles.w]\nunknown='DO_NOT_EMIT'"} {
		if e := os.WriteFile(files.prefs, []byte(value), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := files.load(); e == nil || strings.Contains(e.Error(), "DO_NOT_EMIT") {
			t.Fatal("accepted or leaked invalid preferences")
		}
	}
}
