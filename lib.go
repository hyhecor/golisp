package golisp

import (
	"embed"
	"io/fs"
)

//go:embed lib/*
var libFS embed.FS

func LoadLib(env *Env) error {

	return fs.WalkDir(libFS, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}

		fd, err := libFS.Open(path)
		if err != nil {
			return err
		}
		defer fd.Close()

		node, err := NewParser(fd).Parse()
		if err != nil {
			return err
		}
		_, err = env.Eval(node)
		if err != nil {
			return err
		}

		return nil
	})
}
