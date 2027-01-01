package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
)

// Check optional publisher metadata before relocating any documentation.
// Resolve paths only through the already validated, case-folded archive map.
// An archive's own digest list is not proof of publisher identity.
func verifyExternalChecksums(files map[string]string, prefix string) error {
	list := ""
	for key := range files {
		dir, base := path.Split(key)
		if !checksumFile(base) || (prefix != "" && (!strings.HasPrefix(prefix, dir) || dir == prefix)) {
			continue
		}
		if prefix == "" && dir != "" {
			// A checksum list beside a wrapped loose DLL is relative to that folder.
			// Files deeper in unrelated resource subtrees stay plugin data.
			common := true
			for name := range files {
				if strings.HasSuffix(name, ".dll") && !strings.HasPrefix(name, dir) {
					common = false
					break
				}
			}
			if !common {
				continue
			}
		}
		if list != "" {
			return errors.New("multiple SHA256SUMS lists in the same mod")
		}
		list = key
	}
	dir, _ := path.Split(list)
	if list == "" {
		return nil
	}
	f, err := os.Open(files[list])
	if err != nil {
		return err
	}
	defer f.Close()
	const limit = 1 << 20
	in := &io.LimitedReader{R: f, N: limit + 1}
	scan := bufio.NewScanner(in)
	seen := map[string]bool{}
	for line := 1; scan.Scan(); line++ {
		row := scan.Text()
		if line == 1 {
			row = strings.TrimPrefix(row, "\uFEFF")
		}
		if strings.TrimSpace(row) == "" || strings.HasPrefix(row, "#") {
			continue
		}
		if len(row) < 67 || !sha256Pattern.MatchString(row[:64]) || row[64] != ' ' || (row[65] != ' ' && row[65] != '*') {
			return fmt.Errorf("invalid SHA256SUMS entry on line %d", line)
		}
		path, err := normalizedArchivePath(row[66:])
		if err != nil || strings.HasSuffix(row, "/") || strings.HasSuffix(row, "\\") {
			return fmt.Errorf("invalid SHA256SUMS path on line %d", line)
		}
		key := dir + strings.ToLower(path)
		src, ok := files[key]
		if !ok || key == list || seen[key] {
			return fmt.Errorf("unknown, self-referencing or duplicate SHA256SUMS entry on line %d", line)
		}
		seen[key] = true
		digest, err := fileSHA256(src)
		if err != nil {
			return err
		}
		if !strings.EqualFold(digest, row[:64]) {
			return fmt.Errorf("SHA256SUMS mismatch for %s. Download the original archive again", path)
		}
	}
	if err = scan.Err(); err != nil {
		return fmt.Errorf("cannot read SHA256SUMS: %w", err)
	}
	if in.N == 0 || len(seen) == 0 {
		return errors.New("empty or oversized SHA256SUMS list")
	}
	for key := range files {
		if strings.HasSuffix(key, ".dll") && !seen[key] {
			return fmt.Errorf("SHA256SUMS has no digest for %s", key)
		}
	}
	return nil
}
