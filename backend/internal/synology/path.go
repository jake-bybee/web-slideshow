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
			return joinShare(mount.Share, relative), nil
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

func joinShare(share, relative string) string {
	share = "/" + strings.Trim(path.Clean("/"+share), "/")
	return path.Join(share, filepath.ToSlash(relative))
}

func uploadTail(original string) (string, bool) {
	parts := strings.Split(filepath.ToSlash(original), "/")
	for i := 0; i < len(parts)-1; i++ {
		if parts[i] == "upload" && userFolder.MatchString(parts[i+1]) {
			return path.Join(parts[i+1:]...), true
		}
	}
	return "", false
}
