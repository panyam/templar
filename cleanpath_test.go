package templar

import (
	"testing"
	"testing/fstest"
)

// fs.ReadFile refuses a name with "." or ".." elements, as embed.FS and fstest.MapFS do, so an
// include of "./base.html" failed to load from either one.
func TestRelativeIncludesLoadFromStrictFS(t *testing.T) {
	loader := NewFileSystemLoader(FSFolder{FS: fstest.MapFS{
		"base.html":       {Data: []byte("base")},
		"pages/page.html": {Data: []byte("page")},
	}, Path: "."})

	for _, c := range []struct{ name, cwd, wantPath string }{
		{"./base.html", ".", "base.html"},
		{"./page.html", "pages", "pages/page.html"},
		{"../base.html", "pages", "base.html"},
	} {
		got, err := loader.Load(c.name, c.cwd)
		if err != nil {
			t.Errorf("Load(%q, %q): %v", c.name, c.cwd, err)
			continue
		}
		if got[0].Path != c.wantPath {
			t.Errorf("Load(%q, %q) path = %q, want %q", c.name, c.cwd, got[0].Path, c.wantPath)
		}
	}
}
