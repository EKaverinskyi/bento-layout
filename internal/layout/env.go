package layout

import (
	"os"
	"path/filepath"
)

// PathDirs returns the directories under root that the
// layout puts on PATH (folders with on_path), in layout order. Folders that
// do not exist, or are not directories, are skipped. It only reads.
func PathDirs(l *Layout, root string) []string {
	var dirs []string
	for _, f := range l.Folders {
		if !f.OnPath {
			continue
		}
		p := filepath.Join(root, filepath.FromSlash(f.Path))
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			dirs = append(dirs, p)
		}
	}
	return dirs
}
