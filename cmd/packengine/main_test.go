package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
)

const mode = 0o600

// published is an archive with a program in it in a folder of the test's own, told of as it is.
func published(t *testing.T, name, program string) (folder string, of pinned.Source) {
	t.Helper()
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	for _, f := range [][2]string{{"stockfish/README.md", "words"}, {name, program}} {
		if err := w.WriteHeader(&tar.Header{Name: f[0], Size: int64(len(f[1])), Mode: mode, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(w.Close(), z.Close()); err != nil {
		t.Fatal(err)
	}
	folder = t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, archive.Name), b.Bytes(), mode); err != nil {
		t.Fatal(err)
	}
	return folder, pinned.Source{Name: archive.Name, Sum: pinned.Sum(b.Bytes())}
}

// packs runs the command for a program and answers how many files it left.
func packs(t *testing.T, name, program, sum string, archived func(*pinned.Source)) (int, error) {
	t.Helper()
	from, of := published(t, name, program)
	archived(&of)
	to := filepath.Join(t.TempDir(), "packed")
	err := run(from, to, of, sum)
	left, _ := os.ReadDir(to)
	return len(left), err
}

func asIs(*pinned.Source) {}

// Only the archive and the program that are written down are packed.
func TestAnotherIsRefused(t *testing.T) {
	t.Parallel()
	const program = "a program"
	sum := pinned.Sum([]byte(program))
	if n, err := packs(t, inside, program, sum, asIs); err != nil || n != 1 {
		t.Errorf("the right one: %d files, %v", n, err)
	}
	if n, err := packs(t, inside, program, sum, func(s *pinned.Source) { s.Sum = archive.Sum }); !errors.Is(err, pinned.ErrChanged) || n != 0 {
		t.Errorf("another archive: %d files, %v", n, err)
	}
	if n, err := packs(t, inside, "another program", sum, asIs); !errors.Is(err, pinned.ErrChanged) || n != 0 {
		t.Errorf("another program: %d files, %v", n, err)
	}
	if n, err := packs(t, "stockfish/other", program, sum, asIs); err == nil || n != 0 {
		t.Errorf("an archive without it: %d files, %v", n, err)
	}
	if err := run(t.TempDir(), t.TempDir(), archive, sum); err == nil {
		t.Error("a folder without the archive")
	}
}

// A program with a folder of this computer in it is not packed, though all else about it is right.
func TestAFolderOfThisComputer(t *testing.T) {
	t.Parallel()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	here, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"as it is":        filepath.Join(home, "src", "uci.c"),
		"other slashes":   filepath.ToSlash(home) + "/src/uci.c",
		"small letters":   strings.ToLower(home),
		"doubled slashes": strings.ReplaceAll(home, string(filepath.Separator), `\\`),
		"the repository":  here,
	} {
		program := "\x7fELF\x00\xff" + path + "\x00\xfe"
		if n, err := packs(t, inside, program, pinned.Sum([]byte(program)), asIs); !errors.Is(err, errOurs) || n != 0 {
			t.Errorf("%s: %d files, %v", name, n, err)
		}
	}
	if err := foreign([]byte("a program of /somebody/else"), []string{home, `C:\`, "/"}); err != nil {
		t.Errorf("one with none: %v", err)
	}
}
