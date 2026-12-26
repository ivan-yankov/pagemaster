package project

import (
	"os"
	"path/filepath"
	"strings"
)

// maxLinks limits the symbolic links followed in one path, so that a loop ends.
const maxLinks = 255

// inBuildDir reports whether path, as written in the project, leads into build/
// of the project directory dir (doc 11, Referenced paths): the cleaned path, or
// any step on the way to the file through symbolic links, is in build/. The file
// need not exist. build/ itself is not in build/.
func inBuildDir(dir, path string) bool {
	file := resolvePath(dir, path)
	cleaned, err := filepath.Abs(file)
	if err != nil {
		return false // no working directory: no file of the project can be found
	}
	if entersBuildDir(dir, cleaned) {
		return true
	}
	// Cleaning removes "link/..", which means another directory to the system. So
	// the path is also followed as it is, from the working directory.
	if !filepath.IsAbs(file) {
		wd, err := os.Getwd()
		if err != nil {
			return false
		}
		file = wd + string(filepath.Separator) + file
	}
	return entersBuildDir(dir, file)
}

// entersBuildDir follows the absolute path file one element and one symbolic
// link at a time, and reports whether an entry of build/ in dir is reached.
// Elements that do not exist are taken as written.
func entersBuildDir(dir, file string) bool {
	// The file information is nil, and equal to no other, when there is no file.
	project, _ := os.Stat(dir)
	// Not Stat: when build is a link, its target is not build/.
	build, _ := os.Lstat(filepath.Join(dir, BuildDir))

	cur, rest := splitRoot(file) // cur has no links
	for links := 0; len(rest) > 0; {
		name := rest[0]
		rest = rest[1:]
		switch name {
		case "", ".":
			continue
		case "..":
			cur = filepath.Dir(cur)
			continue
		}
		next := filepath.Join(cur, name)
		if entersEntry(rest) {
			// By name for a build/ that does not exist yet, and as a file for another
			// spelling of the name where the file system ignores case.
			parent, _ := os.Stat(cur)
			entry, _ := os.Lstat(next)
			if name == BuildDir && os.SameFile(parent, project) || os.SameFile(entry, build) {
				return true
			}
		}
		target, err := os.Readlink(next)
		if err != nil { // not a link, or missing
			cur = next
			continue
		}
		if links++; links > maxLinks {
			return false
		}
		root, elems := splitRoot(target)
		if root != "" {
			cur = root
			if filepath.VolumeName(root) == "" { // on Windows: the root of the same volume
				cur = filepath.VolumeName(next) + root
			}
		}
		rest = append(elems, rest...)
	}
	return false
}

// entersEntry reports whether the path elements lead from a directory to an entry
// in it, not to the directory itself or out of it.
func entersEntry(elems []string) bool {
	for _, e := range elems {
		if e != "" && e != "." {
			return e != ".."
		}
	}
	return false
}

// splitRoot splits path into its root, with the volume name on Windows, and its
// elements. The root of a relative path is empty.
func splitRoot(path string) (root string, elems []string) {
	volume := filepath.VolumeName(path)
	rel := filepath.ToSlash(path[len(volume):])
	if volume != "" || strings.HasPrefix(rel, "/") {
		root = volume + string(filepath.Separator)
	}
	return root, strings.Split(rel, "/")
}
