package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	apply := flag.Bool("apply", false, "переместить файлы после просмотра")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Использование: go run File_Unpacker.go [--apply] <папка>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := unpackFiles(flag.Arg(0), *apply, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func unpackFiles(directory string, apply bool, output io.Writer) error {
	root, err := filepath.Abs(directory)
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	rootInfo, err := os.Stat(root)
	if err != nil {
		return err
	}
	if !rootInfo.IsDir() {
		return fmt.Errorf("указанный путь не является папкой: %s", root)
	}

	var files []string
	if err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type().IsRegular() && filepath.Dir(path) != root {
			files = append(files, path)
		}
		return nil
	}); err != nil {
		return err
	}

	if !apply {
		fmt.Fprintln(output, "Предпросмотр:")
	}
	reserved := make(map[string]bool)
	for _, source := range files {
		target, err := rootTarget(root, source, apply, reserved)
		if err != nil {
			return fmt.Errorf("%s: %w", source, err)
		}
		if apply {
			if err := os.Remove(source); err != nil {
				return fmt.Errorf("файл скопирован в %s, исходник сохранён: %w", target, err)
			}
		}
		relative, err := filepath.Rel(root, source)
		if err != nil {
			return err
		}
		fmt.Fprintf(output, "%s → %s\n", relative, filepath.Base(target))
	}
	fmt.Fprintf(output, "Файлов: %d\n", len(files))
	return nil
}

func rootTarget(root, source string, apply bool, reserved map[string]bool) (string, error) {
	name := filepath.Base(source)
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for counter := 0; ; counter++ {
		candidate := name
		if counter > 0 {
			candidate = fmt.Sprintf("%s (%d)%s", stem, counter, ext)
		}
		target := filepath.Join(root, candidate)
		if apply {
			// A hard link creates the destination atomically without replacing an existing file.
			err := os.Link(source, target)
			if os.IsExist(err) {
				continue
			}
			return target, err
		}
		key := strings.ToLower(candidate)
		if reserved[key] {
			continue
		}
		if _, err := os.Lstat(target); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			return "", err
		}
		reserved[key] = true
		return target, nil
	}
}
