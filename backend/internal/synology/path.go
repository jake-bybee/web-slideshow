package synology

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var userFolder = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func SharePath(original, mount, share string) (string, error) {
	original = filepath.Clean(original)
	mount = filepath.Clean(mount)
	relative, err := filepath.Rel(mount, original)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		tail, ok := uploadTail(original)
		if !ok {
			return "", fmt.Errorf("asset path %s is outside %s", original, mount)
		}
		relative = tail
	}
	share = "/" + strings.Trim(path.Clean("/"+share), "/")
	return path.Join(share, filepath.ToSlash(relative)), nil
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
