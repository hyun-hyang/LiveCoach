package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"io"
	"os"
	"path/filepath"
)

//go:embed engine.zip
var packed []byte

//go:embed LICENSE.txt
var licenseText string

func engine() (string, error) {
	z, e := zip.NewReader(bytes.NewReader(packed), int64(len(packed)))
	if e != nil {
		return "", e
	}
	a, e := z.Open("ffmpeg.exe")
	if e != nil {
		return "", e
	}
	defer a.Close()
	d, e := os.MkdirTemp("", "LiveCoach-")
	if e != nil {
		return "", e
	}
	p := filepath.Join(d, "ffmpeg.exe")
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0700)
	if e != nil {
		os.Remove(d)
		return "", e
	}
	_, e = io.Copy(f, a)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		cleanup(p)
		return "", e
	}
	return p, nil
}
func cleanup(p string) { os.Remove(p); os.Remove(filepath.Dir(p)) }
