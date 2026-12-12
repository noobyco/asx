package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

var (
	validName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.@+-]*$`)
	accountID = regexp.MustCompile(`^[0-9]{12}$`)
	hexColor  = regexp.MustCompile(`^#[a-fA-F0-9]{6}$`)
	colors    = map[string]string{"black": "0", "red": "1", "green": "2", "yellow": "3", "blue": "4", "magenta": "5", "cyan": "6", "white": "7"}
)

type preference struct {
	Color        string `toml:"color,omitempty"`
	Label        string `toml:"label,omitempty"`
	Protected    bool   `toml:"protected,omitempty"`
	Account      string `toml:"account,omitempty"`
	EndpointHash string `toml:"trusted_endpoint_sha256,omitempty"`
}
type preferences struct {
	Default  string                `toml:"default"`
	Prompt   bool                  `toml:"prompt"`
	Profiles map[string]preference `toml:"profiles"`
	Projects map[string]string     `toml:"projects"`
}
type paths struct{ home, config, credentials, prefs string }

func envOr(key, fallback string) string {
	if s := os.Getenv(key); s != "" {
		return s
	}
	return fallback
}

func locations() (paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return paths{}, err
	}
	dir := envOr("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	resolve := func(key, base string) string {
		s := envOr(key, filepath.Join(home, ".aws", base))
		if strings.HasPrefix(s, "~/") {
			return filepath.Join(home, s[2:])
		}
		return s
	}
	return paths{home, resolve("AWS_CONFIG_FILE", "config"), resolve("AWS_SHARED_CREDENTIALS_FILE", "credentials"), filepath.Join(dir, "asx", "config.toml")}, nil
}

func readOptional(path string) ([]byte, error) {
	cleaned := filepath.Clean(path)
	b, err := os.ReadFile(cleaned)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return b, err
}

func validColor(s string) bool { return colors[s] != "" || hexColor.MatchString(s) }

func (p paths) load() (preferences, error) {
	cfg := preferences{Profiles: map[string]preference{}, Projects: map[string]string{}}
	b, err := readOptional(p.prefs)
	if err != nil {
		return cfg, err
	}
	bad := fmt.Errorf("invalid preferences in %s (check TOML, names, labels, colors and 12-digit accounts)", p.prefs)
	if err = toml.NewDecoder(bytes.NewReader(b)).DisallowUnknownFields().Decode(&cfg); err != nil {
		return cfg, bad
	}
	if cfg.Default != "" && !validName.MatchString(cfg.Default) {
		return cfg, bad
	}
	for name, v := range cfg.Profiles {
		if !validName.MatchString(name) || v.Color != "" && !validColor(v.Color) || v.Label != "" && !validName.MatchString(v.Label) || v.Account != "" && !accountID.MatchString(v.Account) {
			return cfg, bad
		}
	}
	for _, name := range cfg.Projects {
		if !validName.MatchString(name) {
			return cfg, bad
		}
	}
	return cfg, nil
}

func (a *app) save() error {
	b, err := toml.Marshal(a.cfg)
	if err != nil {
		return err
	}
	return atomicWrite(a.files.prefs, b, 0600)
}

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }

func atomicWrite(path string, b []byte, mode os.FileMode) error {
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("refusing to replace non-regular file %s", path)
	} else if err != nil && !os.IsNotExist(err) {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".asx-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Chmod(mode)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Keep byte-for-byte private backups before touching user-owned shell or AWS files.
type change struct {
	path          string
	before, after []byte
	mode          os.FileMode
}

func edit(path string, transform func([]byte) ([]byte, error)) (change, error) {
	b, err := readOptional(path)
	if err != nil {
		return change{}, err
	}
	out, err := transform(b)
	mode := os.FileMode(0600)
	if info, e := os.Lstat(path); e == nil {
		if !info.Mode().IsRegular() {
			return change{}, fmt.Errorf("edit the target of %s directly", path)
		}
		mode = info.Mode().Perm()
	}
	return change{path, b, out, mode}, err
}

func backupFile(path string, b []byte) error {
	stamp := time.Now().UTC().Format("20060102T150405.000000000Z")
	backup := path + ".asx-" + stamp + ".bak"
	if err := atomicWrite(backup, b, 0600); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Backup", backup)
	return nil
}

func apply(changes ...change) error {
	seen := map[string]bool{}
	var pending []change
	for _, c := range changes {
		path, err := filepath.Abs(c.path)
		if err != nil {
			return err
		}
		if seen[path] {
			return errors.New("configuration paths must be distinct")
		}
		seen[path] = true
		if bytes.Equal(c.before, c.after) {
			continue
		}
		current, err := readOptional(c.path)
		if err != nil {
			return err
		}
		if !bytes.Equal(current, c.before) {
			return errors.New("configuration changed during setup, retry")
		}
		if c.before != nil {
			if err := backupFile(c.path, c.before); err != nil {
				return err
			}
		}
		pending = append(pending, c)
	}
	for i, c := range pending {
		if err := atomicWrite(c.path, c.after, c.mode); err != nil {
			for j := i - 1; j >= 0; j-- {
				prev := pending[j]
				if prev.before == nil {
					err = errors.Join(err, os.Remove(prev.path))
				} else {
					err = errors.Join(err, atomicWrite(prev.path, prev.before, prev.mode))
				}
			}
			return err
		}
	}
	return nil
}
