// The fixowner tool resets the ownership of all files within a flexible
// directory path to a configured owner. It is designed to run as a privileged
// user (i.e. root) and only reset ownership on preconfigured paths.
package main

import (
	"flag"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/buildkite/fixowner/internal/config"
	"github.com/buildkite/fixowner/internal/fixer"
)

const defaultConfigPath = "/etc/fixowner.yaml"

func main() {
	configPath := flag.String("config", defaultConfigPath, "Path to config file. Must be owned by root:root and not be world writable")
	flag.Parse()

	path := flag.Arg(0)
	if path == "" {
		slog.Error("Missing path (pass the path to fix as an argument)")
		os.Exit(2)
	}
	path = filepath.Clean(path)
	if strings.HasPrefix(path, ".") {
		slog.Error("Path to fix must be an absolute path", "path", path)
		os.Exit(2)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("Couldn't load config", "error", err)
		os.Exit(1)
	}

	rule, err := cfg.Match(path)
	if err != nil {
		slog.Error("Couldn't match path to allowed paths in config", "error", err)
		os.Exit(1)
	}

	uid, gid := resolveIDs(rule)

	root, err := os.OpenRoot(path)
	if err != nil {
		slog.Error("Couldn't open root at path", "path", path, "error", err)
		os.Exit(1)
	}
	defer root.Close()

	if err := fixer.RecursiveChown(root, uid, gid); err != nil {
		slog.Error("Couldn't reset ownership within path", "path", path, "error", err)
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
