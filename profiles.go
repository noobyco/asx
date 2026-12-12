package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const floci = "http://localhost.floci.io:4566"
const localstack = "http://localhost:4566"

type profile struct {
	name, region, endpoint string
	settings               map[string]string
}

func (p profile) destination() string {
	switch p.endpoint {
	case "":
		return "AWS"
	case floci:
		return "Local Floci"
	case localstack, "http://127.0.0.1:4566", "http://localhost.localstack.cloud:4566":
		return "Local LocalStack"
	default:
		return "Custom"
	}
}

func endpointURL(raw string) (*url.URL, error) {
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || u.Scheme != "http" && u.Scheme != "https" || u.Path != "" && u.Path != "/" {
		return nil, errors.New("endpoint must be an HTTP(S) origin without credentials, path, query or fragment")
	}
	return u, nil
}

func (p profile) address() string {
	if p.endpoint == "" {
		return "AWS"
	}
	if _, err := endpointURL(p.endpoint); err != nil {
		return "invalid endpoint (hidden)"
	}
	return p.destination() + " " + p.endpoint
}

func (p profile) regionText() string {
	if validName.MatchString(p.region) {
		return p.region
	}
	return "(unset)"
}

func active() string {
	name := envOr("AWS_DEFAULT_PROFILE", envOr("AWS_PROFILE", "default"))
	if !validName.MatchString(name) {
		return "(unsupported profile name)"
	}
	return name
}

func (a *app) lookup(name string) (profile, error) {
	if !validName.MatchString(name) {
		return profile{}, errors.New("use a simple profile name containing letters, numbers, underscores, dots, @, + or hyphens")
	}
	p, ok := a.profiles[name]
	if !ok {
		return p, fmt.Errorf("profile %q is missing, run asx list or asx add", name)
	}
	return p, nil
}

func (a *app) names() []string {
	names := make([]string, 0, len(a.profiles))
	for n := range a.profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func (a *app) ensure(name string) profile {
	if p, ok := a.profiles[name]; ok {
		return p
	}
	p := profile{name: name, settings: map[string]string{}}
	a.profiles[name] = p
	return p
}

// Only read top-level profile fields. Nested service blocks and SSO sessions
// are not profiles. AWS owns interpolation, credentials and serialization.
func (a *app) readProfiles(path string, credentials bool) error {
	b, err := readOptional(path)
	if err != nil {
		return err
	}
	scan := bufio.NewScanner(bytes.NewReader(b))
	var name string
	seen := map[string]bool{}
	indent := -1
	for scan.Scan() {
		line := scan.Text()
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, ";") || strings.HasPrefix(s, "#") {
			continue
		}
		if strings.HasPrefix(s, "[") {
			end := strings.LastIndex(s, "]")
			if end < 1 {
				return fmt.Errorf("invalid AWS section in %s", path)
			}
			name = strings.TrimSpace(s[1:end])
			indent = -1
			if !credentials && name != "default" {
				fields := strings.Fields(name)
				if len(fields) != 2 || fields[0] != "profile" {
					name = ""
					continue
				}
				name = strings.Trim(fields[1], `"'`)
			}
			if !validName.MatchString(name) {
				name = ""
				continue
			}
			if seen[name] {
				return fmt.Errorf("duplicate profile %q", name)
			}
			seen[name] = true
			a.ensure(name)
			continue
		}
		if name == "" {
			continue
		}
		spaces := len(line) - len(strings.TrimLeft(line, " \t"))
		if indent >= 0 && spaces > indent {
			continue
		}
		indent = spaces
		i := strings.IndexAny(s, "=:")
		if i < 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(s[:i]))
		value := strings.TrimSpace(s[i+1:])
		p := a.profiles[name]
		if _, dup := p.settings[key]; dup && key != "region" {
			return fmt.Errorf("ambiguous %s profile settings", name)
		}
		switch key {
		case "endpoint_url":
			if value == "" {
				return fmt.Errorf("empty endpoint_url for %s", name)
			}
			p.endpoint = value
		case "region":
			p.region = value
		case "aws_access_key_id", "aws_secret_access_key":
			// Retain only whether this is the public emulator placeholder.
			if value != "test" {
				value = "other"
			}
		default:
			value = "present"
		}
		p.settings[key] = value
		a.profiles[name] = p
	}
	return scan.Err()
}

type cliVersion struct{ major, minor, patch int }

var versionPattern = regexp.MustCompile(`aws-cli/([12])\.([0-9]+)\.([0-9]+)`)

func (v cliVersion) String() string {
	if v.major == 0 {
		return "unavailable"
	}
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
}

func awsCommand(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "aws", args...)
	cmd.Env = append(os.Environ(), "AWS_PAGER=", "AWS_CLI_AUTO_PROMPT=off")
	cmd.WaitDelay = time.Second
	return cmd
}

func awsOutput(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := awsCommand(ctx, args...).Output()
	return strings.TrimSpace(string(out)), err
}

func (a *app) discover(native bool) error {
	a.profiles = map[string]profile{}
	if err := a.readProfiles(a.files.config, false); err != nil {
		return err
	}
	if err := a.readProfiles(a.files.credentials, true); err != nil {
		return err
	}
	if !native {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	version, err := awsCommand(ctx, "--version").CombinedOutput()
	match := versionPattern.FindSubmatch(version)
	if err != nil || match == nil {
		return nil
	}
	a.cli.major, _ = strconv.Atoi(string(match[1]))
	a.cli.minor, _ = strconv.Atoi(string(match[2]))
	a.cli.patch, _ = strconv.Atoi(string(match[3]))
	if a.cli.major == 2 {
		list, err := awsOutput(5*time.Second, "configure", "list-profiles")
		if err != nil {
			return errors.New("AWS CLI could not list profiles, check shared files")
		}
		for _, n := range strings.Split(list, "\n") {
			if n = strings.TrimSpace(n); validName.MatchString(n) {
				a.ensure(n)
			}
		}
	}
	return nil
}

func overrides() []string {
	var found []string
	for _, pair := range os.Environ() {
		k, v, _ := strings.Cut(pair, "=")
		if v == "" {
			continue
		}
		switch k {
		case "AWS_DEFAULT_PROFILE", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_SECURITY_TOKEN", "AWS_ROLE_ARN", "AWS_ROLE_SESSION_NAME", "AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_REGION", "AWS_DEFAULT_REGION", "AWS_CONTAINER_CREDENTIALS_FULL_URI", "AWS_CONTAINER_CREDENTIALS_RELATIVE_URI", "AWS_CONTAINER_AUTHORIZATION_TOKEN", "AWS_CONTAINER_AUTHORIZATION_TOKEN_FILE", "AWS_IGNORE_CONFIGURED_ENDPOINT_URLS", "AWS_USE_FIPS_ENDPOINT", "AWS_USE_DUALSTACK_ENDPOINT", "AWS_ACCOUNT_ID", "AWS_ACCOUNT_ID_ENDPOINT_MODE", "AWS_CREDENTIAL_FILE", "AWS_DATA_PATH":
			found = append(found, k)
		default:
			if (k == "AWS_ENDPOINT_URL" || strings.HasPrefix(k, "AWS_ENDPOINT_URL_")) && validName.MatchString(k) {
				found = append(found, k)
			}
		}
	}
	sort.Strings(found)
	return found
}
