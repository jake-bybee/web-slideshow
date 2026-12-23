package synology

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
)

func SharePath(original, mount, share string) (string, error) {
	original = filepath.Clean(original)
	mount = filepath.Clean(mount)
	relative, err := filepath.Rel(mount, original)
	if err != nil || relative == "." || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("asset path is outside %s", mount)
	}
	share = "/" + strings.Trim(path.Clean("/"+share), "/")
	return path.Join(share, filepath.ToSlash(relative)), nil
}
