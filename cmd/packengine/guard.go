package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// errOurs is a program that would hand out where things lie on the computer it was made on: compilers write the
// names of source files into what they make.
var errOurs = errors.New("the program names a folder of this computer")

// folders are those whose names may not be in what is handed on: the user's own, the one of this repository and the
// one the archive was in.
func folders(from string) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	here, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	out := []string{home, here}
	if from != "" {
		at, err := filepath.Abs(from)
		if err != nil {
			return nil, err
		}
		out = append(out, at)
	}
	return out, nil
}

// foreign refuses a program that names one of the folders, written with either slash, in small letters or large.
func foreign(program []byte, folders []string) error {
	low := lower(program)
	for _, f := range folders {
		bare := strings.TrimPrefix(filepath.ToSlash(f), filepath.ToSlash(filepath.VolumeName(f)))
		if strings.Trim(bare, "/") == "" {
			continue // the root of a disk says nothing of anybody
		}
		for _, as := range []string{bare, strings.ReplaceAll(bare, "/", `\`), strings.ReplaceAll(bare, "/", `\\`)} {
			if bytes.Contains(low, lower([]byte(as))) {
				return errOurs
			}
		}
	}
	return nil
}

// lower makes the letters A to Z small and leaves every other byte: a program is no text.
func lower(b []byte) []byte {
	out := bytes.Clone(b)
	for i, c := range out {
		if 'A' <= c && c <= 'Z' {
			out[i] = c + 'a' - 'A'
		}
	}
	return out
}
