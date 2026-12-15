// Package project creates new projects from stored templates.
package project

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/lancher-dev/lancher/internal/config"
	"github.com/lancher-dev/lancher/internal/fileutil"
)

// Copy copies a template into dst, which may already contain files: files
// with the same path are overwritten and the others are left alone. The root
// .git directory and the paths matched by the template's .lancherignore are
// left out, and so are the lancher files unless keepMeta is set.
func Copy(src, dst string, keepMeta bool) error {
	return fileutil.CopyTree(src, dst, skipFunc(src, keepMeta))
}

// Conflicts returns the paths, relative to dst, that Copy would overwrite:
// the paths of the template that already exist in dst, except directories
// that are directories in both.
func Conflicts(src, dst string, keepMeta bool) ([]string, error) {
	skip := skipFunc(src, keepMeta)
	var conflicts []string

	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if skip(rel) {
			return skipEntry(d)
		}

		existing, err := os.Lstat(filepath.Join(dst, rel))
		if os.IsNotExist(err) {
			// Nothing below a missing path can be overwritten.
			return skipEntry(d)
		}
		if err != nil {
			return err
		}

		if d.IsDir() && existing.IsDir() {
			return nil
		}
		conflicts = append(conflicts, rel)
		return skipEntry(d)
	})
	return conflicts, err
}

// skipEntry stops a walk from entering d when d is a directory.
func skipEntry(d fs.DirEntry) error {
	if d.IsDir() {
		return filepath.SkipDir
	}
	return nil
}

// skipFunc returns the paths of the template in src that are not copied: the
// root .git directory, the paths matched by .lancherignore and, unless
// keepMeta is set, the lancher files.
func skipFunc(src string, keepMeta bool) func(rel string) bool {
	ignored := fileutil.IgnoreMatcher(src)
	return func(rel string) bool {
		if rel == ".git" || ignored(rel) {
			return true
		}
		return !keepMeta && isMetaFile(rel)
	}
}

// isMetaFile reports whether relPath is a lancher config or ignore file at
// the root of a template.
func isMetaFile(relPath string) bool {
	return relPath == fileutil.IgnoreFileName || slices.Contains(config.ConfigFileNames, relPath)
}

// InitGit initializes a git repository in dir and returns git's output.
func InitGit(dir string) ([]byte, error) {
	cmd := exec.Command("git", "init")
	cmd.Dir = dir
	return cmd.CombinedOutput()
}

// MetaFiles returns the lancher config and ignore files present in dir.
func MetaFiles(dir string) []string {
	var files []string
	for _, name := range append(slices.Clone(config.ConfigFileNames), fileutil.IgnoreFileName) {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			files = append(files, name)
		}
	}
	return files
}
