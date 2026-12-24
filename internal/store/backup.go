package store

import (
	"archive/tar"
	"compress/gzip"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// Backup writes a .tar.gz of the database and all images. It is safe while the
// server runs: it does not go through Open, which cleans up files.
func Backup(dataDir string, w io.Writer) error {
	src := filepath.Join(dataDir, "erastack.db")
	if _, err := os.Stat(src); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "backup")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	db, err := sql.Open("sqlite", "file:"+src+"?_pragma=busy_timeout(10000)")
	if err != nil {
		return err
	}
	defer db.Close()
	snapshot := filepath.Join(tmp, "erastack.db")
	if err := (&Store{db: db}).Snapshot(snapshot); err != nil {
		return err
	}
	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	if err := addToTar(tw, snapshot, "erastack.db"); err != nil {
		return err
	}
	root := filepath.Join(dataDir, "sets")
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil // deleted meanwhile
		}
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		return addToTar(tw, p, path.Join("sets", filepath.ToSlash(rel)))
	})
	return errors.Join(err, tw.Close(), gz.Close())
}

func addToTar(tw *tar.Writer, src, name string) error {
	f, err := os.Open(src)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o600, Size: info.Size(), ModTime: info.ModTime()}); err != nil {
		return err
	}
	_, err = io.CopyN(tw, f, info.Size())
	return err
}
