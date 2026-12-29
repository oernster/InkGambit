// Command packengine packs the program that plays for the computer where the app embeds it: Stockfish 19 for the
// tablet, unchanged, out of the archive its makers published.
//
//	go run ./cmd/packengine -from a/folder    with the archive as it was downloaded
//	go run ./cmd/packengine                   which downloads it
//
// An archive or a program that is not byte for byte the one written down here is refused.
package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"remarkablepro-common/infrastructure/pinned"

	"inkgambit/internal/infrastructure/engine"
)

// archive is what is downloaded, of 80,181,250 bytes.
var archive = pinned.Source{
	Name:    "stockfish-linux-arm64-universal.tar.gz",
	Address: "https://github.com/official-stockfish/Stockfish/releases/download/sf_19/stockfish-linux-arm64-universal.tar.gz",
	Sum:     "fe26cfd1d9db4c8af3d21e24d9ff34cacb31c1f940085a7583da11796f2bac01",
}

// inside is where the program is in the archive.
const inside = "stockfish/stockfish-linux-arm64-universal"

// Source is the source code of that very program, which each release of the app hands out beside it: 291,206 bytes.
// GitHub makes this file when it is asked for, so its checksum may change one day though nothing in it did. The copy
// beside the release is the one that counts; nothing is made from it here.
var Source = pinned.Source{
	Name:    "sf_19.tar.gz",
	Address: "https://github.com/official-stockfish/Stockfish/archive/refs/tags/sf_19.tar.gz",
	Sum:     "519b653d0d1ffb96531d982ccbe5c6a19425e8388e0e3c2f70f34b424ab32d76",
}

func main() {
	from := flag.String("from", "", "the folder "+archive.Name+" was downloaded to; without it, it is downloaded now")
	source := flag.Bool("source", false, "check "+Source.Name+" in that folder instead, which goes beside a release")
	flag.Parse()
	does := func() error { return run(*from, filepath.FromSlash(engine.Folder), archive, engine.Sum) }
	if *source {
		does = func() error { return checks(*from) }
	}
	if err := does(); err != nil {
		fmt.Fprintln(os.Stderr, "packengine:", err)
		os.Exit(1)
	}
}

// checks reads the source code that goes beside a release.
func checks(from string) error {
	body, err := Source.Read(context.Background(), from)
	if err != nil {
		return err
	}
	if err := pinned.Check(Source.Name, Source.Sum, body); err != nil {
		return err
	}
	fmt.Println(Source.Name, "is the one that belongs to", engine.Name)
	return nil
}

func run(from, to string, of pinned.Source, sum string) error {
	body, err := of.Read(context.Background(), from)
	if err != nil {
		return err
	}
	if err := pinned.Check(of.Name, of.Sum, body); err != nil {
		return err
	}
	program, err := taken(body, inside)
	if err != nil {
		return fmt.Errorf("%s: %w", of.Name, err)
	}
	if err := pinned.Check(inside, sum, program); err != nil {
		return err
	}
	here, err := folders(from)
	if err != nil {
		return err
	}
	if err := foreign(program, here); err != nil {
		return err
	}
	if err := engine.Pack(to, program); err != nil {
		return err
	}
	fmt.Printf("packed %s, %d bytes, in %s\n", engine.Name, len(program), to)
	return nil
}

// taken is one file of an archive.
func taken(archive []byte, name string) ([]byte, error) {
	z, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	for in := tar.NewReader(z); ; {
		h, err := in.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s is not in it", name)
		}
		if err != nil {
			return nil, err
		}
		if h.Name == name && h.Typeflag == tar.TypeReg {
			return io.ReadAll(in)
		}
	}
}
