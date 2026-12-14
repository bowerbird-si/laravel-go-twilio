package twilio_test

import (
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestStdlibOnly(t *testing.T) {
	const core = "github.com/bowerbird-si/laravel-go-twilio"
	for _, dir := range []string{".", "twiliotest"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			path := filepath.Join(dir, name)
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range file.Imports {
				pkgPath, err := strconv.Unquote(imp.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				if dir == "twiliotest" && pkgPath == core {
					continue
				}
				pkg, err := build.Default.Import(pkgPath, "", build.FindOnly|build.IgnoreVendor)
				if err != nil || !pkg.Goroot || strings.HasPrefix(pkgPath, "vendor/") {
					t.Errorf("%s imports non-standard package %q", path, pkgPath)
				}
			}
		}
	}
}
