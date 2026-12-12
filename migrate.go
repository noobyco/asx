package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var exportLine = regexp.MustCompile(`^export[ \t]+(AWS_ENDPOINT_URL|AWS_ACCESS_KEY_ID|AWS_SECRET_ACCESS_KEY|AWS_DEFAULT_REGION)=('[^']*'|"[^"]*"|[A-Za-z0-9+/_=:.\-]+)[ \t]*$`)

func removeFloci(b []byte) ([]byte, error) {
	seen := map[string]bool{}
	var out strings.Builder
	for line := range strings.SplitAfterSeq(string(b), "\n") {
		m := exportLine.FindStringSubmatch(strings.TrimRight(line, "\r\n"))
		if m == nil {
			out.WriteString(line)
			continue
		}
		key := m[1]
		value := strings.Trim(m[2], `"'`)
		if seen[key] || value == "" || strings.ContainsAny(value, "$\\\x60") || key == "AWS_ENDPOINT_URL" && value != floci || key == "AWS_DEFAULT_REGION" && value != "us-east-1" {
			return nil, errors.New("ambiguous or non-Floci exports, leaving Bash unchanged")
		}
		seen[key] = true
	}
	if len(seen) != 4 {
		return nil, errors.New("expected four simple global Floci exports, leaving Bash unchanged")
	}
	return []byte(out.String()), nil
}

// Exercise staged files without inherited AWS overrides. Send service requests
// only after checking that the CLI reads the exact local origin.
func verifyMigration(changes []change) error {
	dir, err := os.MkdirTemp("", "asx-migrate-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cfg, creds := filepath.Join(dir, "config"), filepath.Join(dir, "credentials")
	for i, path := range []string{cfg, creds} {
		if err = os.WriteFile(path, changes[i].after, 0600); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	run := func(args ...string) (string, error) {
		cmd, err := awsCommand(ctx, append(args, "--profile", "floci")...)
		if err != nil {
			return "", err
		}
		cmd.Env = nil
		for _, item := range os.Environ() {
			if !strings.HasPrefix(strings.ToUpper(item), "AWS_") {
				cmd.Env = append(cmd.Env, item)
			}
		}
		cmd.Env = append(cmd.Env, "AWS_CONFIG_FILE="+cfg, "AWS_SHARED_CREDENTIALS_FILE="+creds, "AWS_EC2_METADATA_DISABLED=true", "AWS_MAX_ATTEMPTS=1", "AWS_PAGER=", "AWS_CLI_AUTO_PROMPT=off", "NO_PROXY=localhost.floci.io", "no_proxy=localhost.floci.io")
		b, e := cmd.Output()
		return strings.TrimSpace(string(b)), e
	}
	endpoint, e := run("configure", "get", "endpoint_url")
	if e != nil || endpoint != floci {
		return errors.New("staged endpoint verification failed")
	}
	if err = probe(floci); err != nil {
		return err
	}
	for _, service := range [][]string{{"s3api", "list-buckets"}, {"ec2", "describe-regions"}, {"sts", "get-caller-identity"}} {
		if _, e = run(append(service, "--endpoint-url", floci, "--cli-connect-timeout", "2", "--cli-read-timeout", "2")...); e != nil {
			return fmt.Errorf("Floci %s check failed, files unchanged", service[0])
		}
	}
	return nil
}

func (a *app) migrate() error {
	rc := filepath.Join(a.files.home, ".bashrc")
	bash, e := edit(rc, removeFloci)
	if e != nil {
		return e
	}
	changes, e := a.localChanges("floci", floci, "us-east-1")
	if e != nil {
		return e
	}
	fmt.Fprintf(os.Stderr, "Create floci at %s (us-east-1) with new dummy credentials in %s and %s.\nVerify local S3, EC2 and STS. Back up existing files and remove only AWS_ENDPOINT_URL, AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY and AWS_DEFAULT_REGION exports from %s.\n", floci, a.files.config, a.files.credentials, rc)
	if !a.yes("Are these four exports dedicated to Floci, and do you approve migration?") {
		return errors.New("migration cancelled")
	}
	if e = verifyMigration(changes); e != nil {
		return e
	}
	if e = apply(append(changes, bash)...); e != nil {
		return e
	}
	fmt.Println("Migrated. Start a fresh session without inherited AWS overrides, then run asx init.")
	return nil
}
