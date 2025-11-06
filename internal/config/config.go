package config

import (
	"errors"
	"fmt"
	"os"
	"syscall"

	"drjosh.dev/zzglob"
	"go.yaml.in/yaml/v3"
)

// Config represents the data in a fixowner config file.
type Config struct {
	Allow []Rule
}

// Rule is an ownership fix rule.
type Rule struct {
	Root  string // this path may be fixed. may be a glob
	Path  string // this path may be fixed. may be a glob
	User  string // user and group may be names or integers
	Group string // group optional; default is user's primary group
}

// Match looks for the first rule matching the path.
func (c *Config) Match(root, path string) (*Rule, error) {
	for _, r := range c.Allow {
		p, err := zzglob.Parse(r.Root)
		if err != nil {
			return nil, fmt.Errorf("malformed glob pattern %q: %w", r.Path, err)
		}
		if !p.Match(root) {
			continue
		}
		p, err = zzglob.Parse(r.Path)
		if err != nil {
			return nil, fmt.Errorf("malformed glob pattern %q: %w", r.Path, err)
		}
		if !p.Match(path) {
			continue
		}
		return &r, nil
	}
	return nil, errors.New("no matching rule found")
}

// Load loads a config file at a path. It performs some checks to ensure the
// file is not writable by an unprivileged user.
func Load(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // Best-effort cleanup

	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	// First check that Everyone doesn't have write access.
	if fi.Mode()&0o002 != 0 {
		return nil, fmt.Errorf("%q is world writable (%o), which could be unsafe", path, fi.Mode())
	}
	// Now check that f is owned by root:root.
	sys, is := fi.Sys().(*syscall.Stat_t)
	if !is {
		return nil, fmt.Errorf("os.FileInfo.Sys() is %T, but should be *syscall.Stat_t", fi.Sys())
	}
	if sys.Uid != 0 || sys.Gid != 0 {
		return nil, fmt.Errorf("%q is owned by %d:%d, which could be unsafe", path, sys.Uid, sys.Gid)
	}

	var cfg Config
	if err := yaml.NewDecoder(f).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
