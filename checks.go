package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

func (a *app) conflicts(p profile) []string {
	names := overrides()
	for _, key := range []string{"services", "ignore_configure_endpoint_urls", "ignore_configured_endpoint_urls", "use_dualstack_endpoint", "use_fips_endpoint"} {
		if p.settings[key] != "" {
			names = append(names, "profile."+key)
		}
	}
	return names
}

func (a *app) stamp(p profile) string {
	pref := a.cfg.Profiles[p.name]
	data := fmt.Sprint(p.name, "|", p.endpoint, "|", p.region, "|", pref.Protected, "|", pref.Account, "|", pref.EndpointHash)
	for _, path := range []string{a.files.config, a.files.credentials} {
		data += "|" + path
		if info, err := os.Stat(path); err == nil {
			data += fmt.Sprint(info.Size(), info.ModTime().UnixNano())
		}
	}
	return digest(data)
}

func (a *app) verified(p profile) bool {
	return p.name != "" && p.name == active() && len(a.conflicts(p)) == 0 && os.Getenv("ASX_VERIFIED") == a.stamp(p)
}

func (a *app) unchanged(err error) error {
	marker := ""
	if a.cfg.Profiles[active()].Protected {
		marker = " (PROTECTED)"
	}
	return fmt.Errorf("%w\nUnchanged selection: %s%s", err, a.activeLabel(), marker)
}

func (a *app) validateLocal(p profile) error {
	if _, err := endpointURL(p.endpoint); err != nil {
		return err
	}
	if hash := a.cfg.Profiles[p.name].EndpointHash; (hash != "" || p.destination() == "Custom") && hash != digest(p.endpoint) {
		return errors.New("custom endpoint has not been trusted, run asx trust " + p.name)
	}
	if p.settings["aws_access_key_id"] != "test" || p.settings["aws_secret_access_key"] != "test" {
		return errors.New("local profiles require dedicated dummy credentials, use asx add with a new name")
	}
	for key := range p.settings {
		if strings.HasPrefix(key, "sso_") || strings.HasPrefix(key, "role_") || strings.Contains(key, "token") || strings.HasPrefix(key, "credential_") || key == "source_profile" || key == "login_session" {
			return errors.New("local profile has an additional identity source")
		}
	}
	if a.cfg.Profiles[p.name].Account != "" {
		return errors.New("cannot verify an AWS account ID on a custom or local endpoint")
	}
	return nil
}

func probe(raw string) error {
	client := http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(raw)
	if err != nil {
		return errors.New("endpoint offline or unreachable, no AWS fallback")
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 500 || resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return fmt.Errorf("endpoint unavailable (HTTP %d), no AWS fallback", resp.StatusCode)
	}
	return nil
}

var arnPattern = regexp.MustCompile(`^arn:[a-z0-9-]+:(iam|sts)::([0-9]{12}):([A-Za-z0-9_+=,.@/-]+)$`)

func (a *app) identity(p profile) error {
	raw, err := awsOutput(12*time.Second, "sts", "get-caller-identity", "--profile", p.name, "--output", "json", "--cli-connect-timeout", "3", "--cli-read-timeout", "5")
	if err != nil {
		return errors.New("AWS identity check failed, check credentials, connectivity or expired sessions (asx login for SSO)")
	}
	var id struct{ Account, Arn string }
	if json.Unmarshal([]byte(raw), &id) != nil || !accountID.MatchString(id.Account) {
		return errors.New("invalid STS identity response")
	}
	match := arnPattern.FindStringSubmatch(id.Arn)
	if match == nil || match[2] != id.Account {
		return errors.New("invalid STS identity ARN")
	}
	t := terminal(os.Stderr)
	fmt.Fprintln(os.Stderr, t.notice("Account "+t.bold(id.Account, sky)+" · "+match[3], ""))
	if expected := a.cfg.Profiles[p.name].Account; expected != "" && expected != id.Account {
		return fmt.Errorf("account mismatch, expected %s", expected)
	}
	return nil
}

// Independently check the CLI's interpretation before any identity request.
// configure get returns 1 for a missing key on both CLI generations.
func (a *app) resolve(p profile) error {
	if a.cli.major == 0 {
		return errors.New("install AWS CLI v1 or v2 before switching")
	}
	if p.endpoint != "" && (a.cli.major == 1 && a.cli.minor < 29 || a.cli.major == 2 && a.cli.minor < 13) {
		return errors.New("update AWS CLI for profile endpoint support")
	}
	value, err := awsOutput(5*time.Second, "configure", "get", "endpoint_url", "--profile", p.name)
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1 && p.endpoint == "") {
		return errors.New("could not resolve the profile endpoint with AWS CLI")
	}
	if value != p.endpoint {
		return errors.New("AWS CLI and shared files disagree about the endpoint")
	}
	return nil
}

func (a *app) check(p profile, switching bool) error {
	fmt.Fprintln(os.Stderr, terminal(os.Stderr).route(p))
	if blocked := a.conflicts(p); len(blocked) > 0 {
		return fmt.Errorf("conflicting overrides: %s. Review your environment and profile first", strings.Join(blocked, ", "))
	}
	if p.endpoint == "" && (p.settings["aws_access_key_id"] == "test" || a.cfg.Profiles[p.name].EndpointHash != "") {
		return errors.New("missing emulator endpoint, refusing AWS fallback")
	}
	if p.endpoint != "" {
		if err := a.validateLocal(p); err != nil {
			return err
		}
	}
	if err := a.resolve(p); err != nil {
		return err
	}
	if switching && a.cfg.Profiles[p.name].Protected {
		if !interactive() {
			return errors.New("protected profile needs interactive confirmation")
		}
		answer, err := a.ask("Protected profile. Type "+p.name+" to activate", "")
		if err != nil || answer != p.name {
			return errors.New("protected switch cancelled")
		}
	}
	if p.endpoint != "" {
		return probe(p.endpoint)
	}
	return a.identity(p)
}

func (a *app) selectProfile(name string, apply bool) error {
	p, err := a.lookup(name)
	if err != nil {
		return a.unchanged(err)
	}
	stamp := a.stamp(p)
	if err = a.check(p, true); err != nil {
		return a.unchanged(err)
	}
	if stamp != a.stamp(p) {
		return a.unchanged(errors.New("AWS files changed during the check, retry"))
	}
	if !apply {
		return a.unchanged(errors.New("run asx init and open a new interactive shell to apply switches"))
	}
	fmt.Printf("%s:%s\n", name, stamp)
	return nil
}

func (a *app) trust(name string) error {
	p, err := a.lookup(name)
	if err != nil {
		return err
	}
	if p.endpoint == "" {
		return errors.New("no endpoint to trust")
	}
	if _, err = endpointURL(p.endpoint); err != nil {
		return err
	}
	if !a.yes("Trust " + p.endpoint + " for " + name + " with dummy credentials?") {
		return errors.New("trust declined")
	}
	pref := a.cfg.Profiles[name]
	pref.EndpointHash = digest(p.endpoint)
	a.cfg.Profiles[name] = pref
	return a.save()
}
