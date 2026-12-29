package structural

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/archtest"
)

// trade are names chess is sold under or played under elsewhere. The app may name the engine it carries, nothing else.
var trade = regexp.MustCompile(`(?i)chess\s?\.com|lichess|chessbase|fritz|komodo|houdini|dgt\b`)

// named are the texts of Go files that hold one.
func named(root fs.FS) (out []string, err error) {
	err = fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		body, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, body, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING && trade.MatchString(l.Value) {
				out = append(out, path+": "+l.Value)
			}
			return true
		})
		return nil
	})
	return out, err
}

// Section 1.3 of REQUIREMENTS.md: no text of the app names a site or a program of others.
func TestNoTradeName(t *testing.T) {
	t.Parallel()
	found, err := named(os.DirFS(filepath.Join("..", "..", "internal")))
	if err != nil || len(found) != 0 {
		t.Errorf("found %q, %v", found, err)
	}
}

// NFR-NET-001.
func TestNoNetwork(t *testing.T) {
	t.Parallel()
	archtest.Offline(t, filepath.Join("..", ".."), "./cmd/inkgambit")
}

// The guard finds what is planted for it.
func TestTheGuardBites(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		text string
		want int
	}{
		"a site":       {"package a\nconst s = \"As on Lichess.\"\n", 1},
		"the engine":   {"package a\nconst s = \"Stockfish 19\"\n", 0},
		"in a comment": {"// Fritz\npackage a\n", 0},
	} {
		found, err := named(fstest.MapFS{"a.go": {Data: []byte(c.text)}})
		if err != nil || len(found) != c.want {
			t.Errorf("%s: %q, %v", name, found, err)
		}
	}
}
