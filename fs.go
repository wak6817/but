package main

import (
	"archive/zip"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

func createDir(name, path string) error {
	if name == "" {
		return errors.New("name cannot be empty")
	}

	if path == "" {
		return errors.New("path cannot be empty")
	}

	return os.MkdirAll(path, 0775) // group-writable directory
}

func deleteDir(dir string) error {
	if dir == "" {
		return errors.New("dir cannot be empty")
	}

	return os.RemoveAll(dir)
}

func copyDir(oldPath, newPath string) error {
	if oldPath == "" {
		return errors.New("oldPath cannot be empty")
	}

	if newPath == "" {
		return errors.New("newPath cannot be empty")
	}

	cmd := exec.Command("cp", "-R", oldPath, newPath)
	return cmd.Run()
}

func zipDir(oldPath, newPath string) error {
	if oldPath == "" {
		return errors.New("oldPath cannot be empty")
	}

	if newPath == "" {
		return errors.New("newPath cannot be empty")
	}

	out, err := os.Create(newPath)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	defer zw.Close()

	return filepath.WalkDir(oldPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(oldPath, path)
		if err != nil {
			return err
		}

		f, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}

		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()

		_, err = io.Copy(f, in)
		return err
	})
}
