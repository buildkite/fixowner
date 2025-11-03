package fixer

import (
	"io/fs"
	"os"
	"syscall"
)

// RecursiveChown recursively lchowns everything within the root.
func RecursiveChown(root *os.Root, uid, gid int) error {
	// Q: Why not fs.WalkDir(... s.Lchown(path, uid, gid) ... ) ?
	// A: fs.WalkDir gives the callback a subpath to each item. So although
	//    fs.WalkDir doesn't traverse symlinks, there's a race between walking
	//    each path (no intermediate symlinks), and passing that path to lchown
	//    (has possibly changed).
	//    Solution: More openat.

	if err := root.Lchown(".", uid, gid); err != nil {
		return err
	}

	self, err := root.Open(".")
	if err != nil {
		return err
	}
	dirEnts, err := self.ReadDir(-1)
	if err != nil {
		return err
	}
	for _, d := range dirEnts {
		if d.IsDir() {
			// This directory entry is itself a directory.
			// Defensively check we're not about to recurse on a symlink.
			// (The openat2 call in OpenRoot will block it anyway.)
			if d.Type()&fs.ModeSymlink != 0 {
				continue
			}

			err := func() error {
				sd, err := root.OpenRoot(d.Name())
				if err != nil {
					return err
				}
				defer sd.Close()
				return RecursiveChown(sd, uid, gid)
			}()
			if err != nil {
				return err
			}
			continue
		}

		// This directory entry is *not* itself a directory.
		// Skip lchown if the uid and gid already match. This avoids updating
		// the ctime of files unnecessarily.
		stat, err := root.Stat(d.Name())
		if err != nil {
			return err
		}

		// Check that the underlying data source is indeed a *stat_t.
		if sys, is := stat.Sys().(*syscall.Stat_t); is {
			if int(sys.Uid) == uid && int(sys.Gid) == gid {
				continue
			}
		}

		if err := root.Lchown(d.Name(), uid, gid); err != nil {
			return err
		}
	}
	return nil
}
