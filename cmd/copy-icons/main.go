package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const srcDir = "/icons"

func main() {
	destDir := "/dest"
	if len(os.Args) > 1 && strings.TrimSpace(os.Args[1]) != "" {
		destDir = os.Args[1]
	}

	if err := os.MkdirAll(destDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create dest dir %q: %v\n", destDir, err)
		os.Exit(1)
	}

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read %q: %v\n", srcDir, err)
		os.Exit(1)
	}

	copied := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".svg") {
			continue
		}
		if err := copyFile(filepath.Join(srcDir, entry.Name()), filepath.Join(destDir, entry.Name())); err != nil {
			fmt.Fprintf(os.Stderr, "copy %q: %v\n", entry.Name(), err)
			os.Exit(1)
		}
		copied++
	}

	fmt.Printf("aerie-icons: copied %d svg icons to %s\n", copied, destDir)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
