package main

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

// Vercel's Go runtime deploys only the compiled binary, not the public/
// directory next to it. Laravel reads the Vite manifest and serves static
// files from <base path>/public on disk, so public/ (including the build in
// public/build/) is embedded in the binary and unpacked at startup.
//
// The pattern is "all:public" so dotfiles such as public/build/.vite/ are
// included. public/favicon.ico is committed, so this compiles even before
// `npm run build` has produced public/build/.
//
//go:embed all:public
var publicFiles embed.FS

// stagePublicFiles unpacks the embedded public/ directory into a writable
// base path under the OS temp directory and points APP_BASE_PATH at it.
func stagePublicFiles() error {
	root := filepath.Join(os.TempDir(), "app")

	err := fs.WalkDir(publicFiles, "public", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(root, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		data, err := publicFiles.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, data, 0o644)
	})
	if err != nil {
		return err
	}

	// Laravel's local file storage lives under <base path>/storage.
	if err := os.MkdirAll(filepath.Join(root, "storage"), 0o755); err != nil {
		return err
	}
	return os.Setenv("APP_BASE_PATH", root)
}
