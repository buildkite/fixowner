// The fixowner tool resets the ownership of all files within a flexible
// directory path to a configured owner. It is designed to run as a privileged
// user (i.e. root) and only reset ownership on preconfigured paths.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"strconv"

	"github.com/buildkite/fixowner/internal/config"
	"github.com/buildkite/fixowner/internal/fixer"
)

const defaultConfigPath = "/etc/fixowner.yaml"

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s ROOT PATH\n", os.Args[0])
		os.Exit(2)
	}
	root, path := os.Args[1], os.Args[2]
	if !filepath.IsAbs(root) {
		slog.Error("Root containing path to fix must be an absolute path", "root", root)
		os.Exit(2)
	}

	cfg, err := config.Load(defaultConfigPath)
	if err != nil {
		slog.Error("Couldn't load config", "error", err)
		os.Exit(1)
	}

	rule, err := cfg.Match(root, path)
	if err != nil {
		slog.Error("Couldn't match path to allowed paths in config", "error", err)
		os.Exit(1)
	}

	uid, gid := resolveIDs(rule)

	rootFD, err := os.OpenRoot(root)
	if err != nil {
		slog.Error("Couldn't open root", "root", root, "error", err)
		os.Exit(1)
	}
	defer rootFD.Close() //nolint:errcheck // Best-effort cleanup

	pathFD, err := rootFD.OpenRoot(path)
	if err != nil {
		slog.Error("Couldn't open path within root", "root", root, "path", path, "error", err)
		os.Exit(1)
	}
	defer pathFD.Close() //nolint:errcheck // Best-effort cleanup

	if err := fixer.RecursiveChown(pathFD, uid, gid); err != nil {
		slog.Error("Couldn't reset ownership within path", "root", root, "path", path, "error", err)
		os.Exit(1)
	}
}

func resolveIDs(rule *config.Rule) (uid, gid int) {
	u, err := user.Lookup(rule.User)
	if err != nil {
		u, err = user.LookupId(rule.User)
		if err != nil {
			slog.Error("Error looking up user", "user", rule.User, "error", err)
			os.Exit(1)
		}
	}

	uid, err = strconv.Atoi(u.Uid)
	if err != nil {
		slog.Error("User ID is not an integer", "user", rule.User, "uid", u.Uid)
		os.Exit(3)
	}

	gidStr := u.Gid
	if rule.Group != "" {
		g, err := user.LookupGroup(rule.Group)
		if err != nil {
			g, err = user.LookupGroupId(rule.Group)
			if err != nil {
				slog.Error("Error looking up group", "group", rule.Group, "error", err)
				os.Exit(1)
			}
		}
		gidStr = g.Gid
	}

	gid, err = strconv.Atoi(gidStr)
	if err != nil {
		slog.Error("Group ID is not an integer", "group", rule.Group, "gid", gidStr)
		os.Exit(3)
	}

	return uid, gid
}
