package main

import (
	"errors"
	"os"
	"os/exec"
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
