package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

func (a *app) localChanges(name, endpoint, region string) ([]change, error) {
	if !validName.MatchString(name) || !validName.MatchString(region) {
		return nil, errors.New("invalid name or region")
	}
	if _, e := endpointURL(endpoint); e != nil {
		return nil, e
	}
	if _, exists := a.profiles[name]; exists {
		return nil, errors.New("profile already exists")
	}
	section := "profile " + name
	if name == "default" {
		section = name
	}
	appendSection := func(text string) func([]byte) ([]byte, error) {
		return func(b []byte) ([]byte, error) {
			if len(b) > 0 && b[len(b)-1] != '\n' {
				text = "\n" + text
			}
			return append(b, text...), nil
		}
	}
	cfg, e := edit(a.files.config, appendSection(fmt.Sprintf("[%s]\nregion = %s\nendpoint_url = %s\n", section, region, endpoint)))
	if e != nil {
		return nil, e
	}
	creds, e := edit(a.files.credentials, appendSection("["+name+"]\naws_access_key_id = test\naws_secret_access_key = test\n"))
	if e != nil {
		return nil, e
	}
	creds.mode = 0600
	cfg.mode = 0600
	return []change{cfg, creds}, nil
}

func (a *app) native(args ...string) error {
	cmd, err := awsCommand(context.Background(), args...)
	if err != nil {
		return err
	}
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if cmd.Run() != nil {
		return errors.New("AWS CLI configuration or sign-in failed")
	}
	return nil
}

func (a *app) login(name string) error {
	p, e := a.lookup(name)
	if e != nil {
		return e
	}
	if a.cli.major != 2 || p.endpoint != "" || p.settings["sso_session"] == "" && p.settings["sso_start_url"] == "" {
		return errors.New("login requires AWS CLI v2 and an SSO profile")
	}
	if len(a.conflicts(p)) > 0 {
		return errors.New("review overrides in asx status before signing in")
	}
	if e = a.resolve(p); e != nil {
		return e
	}
	return a.native("sso", "login", "--profile", name)
}

func (a *app) add(name string) error {
	if !validName.MatchString(name) {
		return errors.New("invalid profile name")
	}
	if _, exists := a.profiles[name]; exists {
		return errors.New("profile already exists, use aws configure to edit it")
	}
	options := "aws / floci / localstack / custom"
	if a.cli.major == 2 {
		options += " / sso"
	}
	kind, err := a.ask("Profile type ("+options+")", "aws")
	if err != nil {
		return err
	}
	endpoint := ""
	switch strings.ToLower(kind) {
	case "aws", "sso":
		if a.cli.major == 0 {
			return errors.New("install the AWS CLI first")
		}
		args := []string{"configure"}
		if strings.EqualFold(kind, "sso") {
			if a.cli.major != 2 {
				return errors.New("SSO setup requires AWS CLI v2")
			}
			if len(overrides()) > 0 {
				return errors.New("review AWS environment overrides before SSO setup")
			}
			args = append(args, "sso")
		}
		for _, path := range []string{a.files.config, a.files.credentials} {
			if data, err := readOptional(path); err != nil {
				return err
			} else if data != nil {
				if err = backupFile(path, data); err != nil {
					return err
				}
			}
		}
		return a.native(append(args, "--profile", name)...)
	case "floci":
		endpoint = floci
	case "localstack":
		endpoint = localstack
	case "custom":
		endpoint, err = a.ask("HTTP(S) origin", "")
		if err != nil {
			return err
		}
		if _, err = endpointURL(endpoint); err != nil {
			return err
		}
		if !a.yes("Trust " + endpoint + " for dummy credentials?") {
			return errors.New("trust declined")
		}
	default:
		return errors.New("unknown profile type")
	}
	region, err := a.ask("Region", "us-east-1")
	if err != nil {
		return err
	}
	changes, err := a.localChanges(name, endpoint, region)
	if err != nil {
		return err
	}
	if err = apply(changes...); err != nil {
		return err
	}
	pref := a.cfg.Profiles[name]
	pref.EndpointHash = digest(endpoint)
	a.cfg.Profiles[name] = pref
	return a.save()
}
