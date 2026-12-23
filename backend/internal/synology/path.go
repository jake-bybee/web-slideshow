package synology

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var userFolder = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Mount struct {
	Path  string
	Share string
}

func SharePath(original string, mounts []Mount) (string, error) {
	original = filepath.Clean(original)
	for _, mount := range mounts {
		relative, ok := inside(original, mount.Path)
		if ok {
			return joinShare(mount.Share, uploadRelative(mount.Path, relative)), nil
		}
	}
	if len(mounts) > 0 {
		if tail, ok := uploadTail(original); ok {
			return joinShare(mounts[0].Share, tail), nil
		}
	}
	return "", fmt.Errorf("asset path %s is outside the synology mounts", original)
}

func inside(original, mount string) (string, bool) {
	mount = filepath.Clean(mount)
	relative, err := filepath.Rel(mount, original)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	return relative, true
}

func uploadRelative(mountPath, relative string) string {
	if !strings.EqualFold(path.Base(filepath.ToSlash(mountPath)), "upload") {
		return relative
	}
	return path.Join("upload", filepath.ToSlash(relative))
}

func joinShare(share, relative string) string {
	share = "/" + strings.Trim(path.Clean("/"+share), "/")
	rel := strings.Trim(filepath.ToSlash(relative), "/")
	if strings.EqualFold(path.Base(share), "upload") {
		lower := strings.ToLower(rel)
		if lower == "upload" {
			rel = ""
		} else if strings.HasPrefix(lower, "upload/") {
			rel = rel[len("upload/"):]
		}
	}
	if rel == "" {
		return share
	}
	return path.Join(share, rel)
}

func librarySharePaths(stationPath string, mounts []Mount) []string {
	if len(mounts) < 2 {
		return nil
	}
	from := "/" + strings.Trim(path.Clean("/"+mounts[0].Share), "/")
	library := "/" + strings.Trim(path.Clean("/"+mounts[1].Share), "/")
	if !strings.HasPrefix(stationPath, from+"/") {
		return nil
	}
	rel := strings.TrimPrefix(stationPath, from)
	return []string{path.Join(library, path.Base(from)) + rel}
}

func uploadAlternate(stationPath string) string {
	parts := strings.Split(strings.Trim(filepath.ToSlash(stationPath), "/"), "/")
	for i, part := range parts {
		if strings.EqualFold(part, "upload") && i+1 < len(parts) && userFolder.MatchString(parts[i+1]) {
			next := append([]string{}, parts[:i]...)
			next = append(next, parts[i+1:]...)
			return "/" + strings.Join(next, "/")
		}
	}
	for i, part := range parts {
		if userFolder.MatchString(part) {
			next := append([]string{}, parts[:i]...)
			next = append(next, "upload")
			next = append(next, parts[i:]...)
			return "/" + strings.Join(next, "/")
		}
	}
	return ""
}

func uploadTail(original string) (string, bool) {
	parts := strings.Split(filepath.ToSlash(original), "/")
	for i := 0; i < len(parts)-1; i++ {
		if parts[i] == "upload" && userFolder.MatchString(parts[i+1]) {
			return path.Join(parts[i:]...), true
		}
	}
	return "", false
}
