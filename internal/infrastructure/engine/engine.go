// Package engine holds the program that plays for the computer: Stockfish, packed into the app by the command
// packengine as its makers published it. It is written out once to the app's own cache folder and run from there.
package engine

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"remarkablepro-common/infrastructure/atomic"

	"inkgambit/internal/application"
)

// What the program is. No other is ever packed, written out or started.
const (
	Name = "Stockfish 19"
	// Sum is the SHA-256 of the program as it runs, Size how many bytes it has.
	Sum  = "bb6599ef38b7a4ae79200a601c40e81a854219a49dba78b1110e7eb4620609bf"
	Size = 100_531_200
)

// packed is the one place of the program's bytes. They are not in the repository: where packengine was never run the
// folder holds a word on that alone.
//
//go:embed packed
var packed embed.FS

const (
	// Folder is where packengine writes, from the root of the repository.
	Folder = "internal/infrastructure/engine/packed"
	zipped = "stockfish.gz"

	stem = "stockfish-"
	// told is how much of its checksum a file is named by.
	told = 12
	// mode lets the user of the app alone change the program and run it.
	mode = 0o700
	// megabyte is what room is told in.
	megabyte = 1_000_000
	// Room is what has to be free before the program is written out (FR-107).
	Room = 200 * megabyte
)

// Program is a packed one with what it has to be.
type Program struct {
	files fs.FS
	at    string // its packed file
	sum   string
	size  int64
}

// BuiltIn is the program that is built into this app.
func BuiltIn() Program { return Program{packed, path.Join(path.Base(Folder), zipped), Sum, Size} }

// Here reports whether there is one: a build without it plays no computer.
func (p Program) Here() bool {
	_, err := fs.Stat(p.files, p.at)
	return err == nil
}

// Pack writes the program into a folder as BuiltIn finds it.
func Pack(folder string, program []byte) error {
	var z bytes.Buffer
	w, err := gzip.NewWriterLevel(&z, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := w.Write(program); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return atomic.Write(filepath.Join(folder, zipped), z.Bytes())
}

// Copy is the program in a cache folder. Any goroutine may use it.
type Copy struct {
	Program
	folder string
	free   func(string) (uint64, error)
	mu     sync.Mutex
	sure   bool // this run of the app has found it whole
}

// In is where the app keeps its copy.
func (p Program) In(folder string) *Copy { return &Copy{Program: p, folder: folder, free: free} }

func (c *Copy) path() string { return filepath.Join(c.folder, stem+c.sum[:told]) }

// Why is what speaks against the computer as an opponent before anything is written; empty for nothing (FR-105).
func (c *Copy) Why() string {
	if !c.Here() {
		return "This copy of the app was built without a computer opponent."
	}
	if at, err := os.Stat(c.path()); err == nil && at.Size() == c.size {
		return ""
	}
	if err := os.MkdirAll(c.folder, mode); err != nil {
		return why(err)
	}
	if there, err := c.free(c.folder); err == nil && there < Room {
		return fmt.Sprintf("The computer opponent needs %d MB of free room on the tablet. There are %d MB.", Room/megabyte, there/megabyte)
	}
	return ""
}

var errDamaged = errors.New("it is damaged")

// why is a reason for the page; no path in it.
func why(err error) string {
	reason := "it could not be written"
	switch {
	case errors.Is(err, errDamaged):
		reason = "it is damaged"
	case errors.Is(err, fs.ErrPermission):
		reason = "this is not allowed"
	}
	return "The computer opponent could not be made ready: " + reason + "."
}

// Command is the program ready to be started, written out first where there is no whole copy yet (FR-106).
func (c *Copy) Command() (*exec.Cmd, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.sure {
		if err := c.ready(); err != nil {
			return nil, err
		}
		c.sure = true
	}
	cmd := exec.Command(c.path())
	cmd.Dir = c.folder
	return cmd, nil
}

func (c *Copy) ready() error {
	if says := c.Why(); says != "" {
		return application.Unready{Why: says}
	}
	if !c.whole() {
		if err := c.write(); err != nil {
			return errors.Join(application.Unready{Why: why(err)}, err)
		}
	}
	c.clears()
	return nil
}

// whole reports a copy that is byte for byte what it has to be.
func (c *Copy) whole() bool {
	f, err := os.Open(c.path())
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	return err == nil && n == c.size && hex.EncodeToString(h.Sum(nil)) == c.sum && os.Chmod(c.path(), mode) == nil
}

// write unpacks the program under another name and moves it to its own once it is whole. It is never all in memory.
func (c *Copy) write() (err error) {
	from, err := c.files.Open(c.at)
	if err != nil {
		return err
	}
	defer from.Close()
	z, err := gzip.NewReader(from)
	if err != nil {
		return errors.Join(errDamaged, err)
	}
	to, err := os.CreateTemp(c.folder, stem+"*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(to.Name()) // gone already once it was moved
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(to, h), &counted{io.LimitReader(z, c.size+1)})
	err = errors.Join(err, to.Sync(), to.Close())
	if err != nil {
		return err
	}
	if n != c.size || hex.EncodeToString(h.Sum(nil)) != c.sum {
		return errDamaged
	}
	if err := os.Chmod(to.Name(), mode); err != nil {
		return err
	}
	return os.Rename(to.Name(), c.path())
}

// counted tells a packed file that cannot be read from a folder that cannot be written to.
type counted struct{ io.Reader }

func (r *counted) Read(b []byte) (int, error) {
	n, err := r.Reader.Read(b)
	if err != nil && !errors.Is(err, io.EOF) {
		err = errors.Join(errDamaged, err)
	}
	return n, err
}

// clears takes away the copies of other versions and what a run that was killed left half written.
func (c *Copy) clears() {
	all, err := os.ReadDir(c.folder)
	if err != nil {
		return
	}
	for _, f := range all {
		if strings.HasPrefix(f.Name(), stem) && f.Name() != filepath.Base(c.path()) {
			_ = os.Remove(filepath.Join(c.folder, f.Name())) // it only takes room
		}
	}
}
