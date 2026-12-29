package engine

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"inkgambit/internal/application"
)

const body = "the bytes of a program"

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// packs is a program packed in a folder of the test's own.
func packs(t *testing.T, body string) Program {
	t.Helper()
	root := t.TempDir()
	if err := Pack(root, []byte(body)); err != nil {
		t.Fatal(err)
	}
	return Program{os.DirFS(root), zipped, sum(body), int64(len(body))}
}

func reads(t *testing.T, at string) string {
	t.Helper()
	b, err := os.ReadFile(at)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func files(t *testing.T, folder string) (out []string) {
	t.Helper()
	all, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range all {
		out = append(out, f.Name())
	}
	return out
}

// FR-106: written once, whole or not at all, put right where it is not what was packed; older ones go.
func TestWritingItOut(t *testing.T) {
	t.Parallel()
	p := packs(t, body)
	cache := filepath.Join(t.TempDir(), "inkgambit")
	if err := os.MkdirAll(cache, mode); err != nil {
		t.Fatal(err)
	}
	for _, left := range []string{stem + "0123456789ab", stem + "77.tmp", "inkgambit.log"} {
		if err := os.WriteFile(filepath.Join(cache, left), nil, mode); err != nil {
			t.Fatal(err)
		}
	}
	cmd, err := p.In(cache).Command()
	if err != nil {
		t.Fatal(err)
	}
	at := cmd.Path
	if reads(t, at) != body || cmd.Dir != cache {
		t.Errorf("%s holds %q", at, reads(t, at))
	}
	if left := files(t, cache); len(left) != 2 || left[0] != "inkgambit.log" {
		t.Errorf("the folder has %v", left)
	}
	before, err := os.Stat(at)
	if err != nil {
		t.Fatal(err)
	}
	again := p.In(cache)
	for range 2 {
		if _, err := again.Command(); err != nil {
			t.Fatal(err)
		}
	}
	if after, err := os.Stat(at); err != nil || !os.SameFile(before, after) {
		t.Errorf("a whole copy is written again: %v", err)
	}
	if err := os.WriteFile(at, []byte(strings.ToUpper(body)), mode); err != nil {
		t.Fatal(err)
	}
	if _, err := p.In(cache).Command(); err != nil || reads(t, at) != body {
		t.Errorf("one with other bytes stays: %v", err)
	}
}

// refuses has a program that is not to be started.
func refuses(t *testing.T, c *Copy, says string) {
	t.Helper()
	_, err := c.Command()
	var why application.Unready
	if !errors.As(err, &why) || !strings.Contains(why.Why, says) {
		t.Errorf("it says %q of %v, want %q", why.Why, err, says)
	}
}

// FR-105: what was packed wrongly is neither written out nor started and the page has a reason.
func TestWhatIsNotTheProgram(t *testing.T) {
	t.Parallel()
	z, err := fs.ReadFile(packs(t, body).files, zipped)
	if err != nil {
		t.Fatal(err)
	}
	in := func(z []byte) fs.FS { return fstest.MapFS{zipped: {Data: z}} }
	size := int64(len(body))
	for name, p := range map[string]Program{
		"another checksum": {in(z), zipped, sum("another"), size},
		"shorter":          {in(z), zipped, sum(body), size + 1},
		"longer":           {in(z), zipped, sum(body[:size-1]), size - 1},
		"cut short":        {in(z[:len(z)-9]), zipped, sum(body), size},
		"no archive":       {in([]byte("words")), zipped, sum(body), size},
	} {
		c := p.In(t.TempDir())
		refuses(t, c, "it is damaged.")
		if left := files(t, c.folder); len(left) != 0 {
			t.Errorf("%s: %v is in the cache", name, left)
		}
	}
	file := filepath.Join(t.TempDir(), "a file")
	if err := os.WriteFile(file, nil, mode); err != nil {
		t.Fatal(err)
	}
	refuses(t, packs(t, body).In(file), "it could not be written.")
	if got := why(fs.ErrPermission); !strings.Contains(got, "not allowed") {
		t.Errorf("it says %q", got)
	}
}

// FR-107: no room, no file.
func TestNoRoom(t *testing.T) {
	t.Parallel()
	c := packs(t, body).In(t.TempDir())
	there := uint64(120 * megabyte)
	c.free = func(string) (uint64, error) { return there, nil }
	const says = "needs 200 MB of free room on the tablet. There are 120 MB."
	if got := c.Why(); !strings.Contains(got, says) {
		t.Errorf("it says %q", got)
	}
	refuses(t, c, says)
	if left := files(t, c.folder); len(left) != 0 {
		t.Errorf("written all the same: %v", left)
	}
	there = Room
	if _, err := c.Command(); err != nil || c.Why() != "" {
		t.Errorf("with room for it: %v, %q", err, c.Why())
	}
	there = 0
	if again := c.In(c.folder); again.Why() != "" {
		t.Errorf("a copy that is there needs room: %q", again.Why())
	}
}

// Without the packed file there is no program; with it it is the one that is told of and runs on the tablet.
func TestBuiltIn(t *testing.T) {
	t.Parallel()
	none := Program{fstest.MapFS{"packed/README.txt": {}}, "packed/" + zipped, Sum, Size}
	if none.Here() {
		t.Error("a folder without a program has one")
	}
	refuses(t, none.In(t.TempDir()), "built without a computer opponent")
	p := BuiltIn()
	if !p.Here() {
		return
	}
	at, err := p.In(t.TempDir()).Command()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(at.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	head := make([]byte, 20)
	// 64 bits, little end first, for processor 183: aarch64
	if _, err := io.ReadFull(f, head); err != nil || !bytes.HasPrefix(head, []byte("\x7fELF\x02\x01")) || head[18] != 183 {
		t.Errorf("what is built in does not run on the tablet: %v", err)
	}
}
