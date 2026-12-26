// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// MaxDriveZipFiles bounds an archive's central index on both service and device.
const MaxDriveZipFiles = 5000

// MaxDriveSelectionItems is the suite's limit for an explicit Drive selection.
const MaxDriveSelectionItems = 1000

// DriveZipPath keeps archive entries relative, strips parent navigation and
// neutralizes control characters and whatever Windows cannot store: its Explorer
// skips such an entry when extracting and the file is simply not there. Domain names
// stay unchanged. The twin is paraWindows in packages/ui/src/browser/zip.ts.
func DriveZipPath(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	segs := strings.Split(p, "/")
	out := make([]string, 0, len(segs))
	for _, seg := range segs {
		seg = strings.TrimSpace(seg)
		if seg == "" || seg == "." || seg == ".." {
			continue
		}
		out = append(out, windowsZipName(seg))
	}
	return strings.Join(out, "/")
}

// windowsZipName keeps one segment storable on Windows: forbidden characters and a
// final dot become "_", and a device name («CON.txt») gets one before its extension.
func windowsZipName(seg string) string {
	seg = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`<>:"|?*`, r) {
			return '_'
		}
		return r
	}, seg)
	if strings.HasSuffix(seg, ".") {
		seg = seg[:len(seg)-1] + "_"
	}
	base, _, _ := strings.Cut(seg, ".")
	base = strings.TrimRight(base, " ")
	device := strings.ToUpper(base)
	numbered := len(device) == 4 && device[3] >= '1' && device[3] <= '9' && (device[:3] == "COM" || device[:3] == "LPT")
	if numbered || device == "CON" || device == "PRN" || device == "AUX" || device == "NUL" {
		return base + "_" + seg[len(base):]
	}
	return seg
}

// UniqueDriveZipNames updates normalized paths without changing their order or
// count. Empty paths remain omitted by legacy exports. All other paths must be
// local; suffixes avoid file/directory collisions and case/Unicode aliases. A path
// ending in "/" is an empty directory: it is never renamed, and one that is already
// there is omitted.
func UniqueDriveZipNames(names []string) error {
	used, directories := map[string]bool{}, map[string]bool{}
	fold := cases.Fold()
	key := func(name string) string { return fold.String(norm.NFC.String(name)) }
	for _, name := range names {
		if name == "" {
			continue
		}
		name, directory := strings.CutSuffix(name, "/")
		if !fs.ValidPath(name) || name == "." || len(name) > 0xffff || strings.ContainsAny(name, ":\\") {
			return errors.New("storage: invalid Drive archive path")
		}
		if directory {
			directories[key(name)] = true
		}
		for folder := path.Dir(name); folder != "." && folder != "/"; folder = path.Dir(folder) {
			directories[key(folder)] = true
		}
	}
	for i := range names {
		entry := &names[i]
		if *entry == "" {
			continue
		}
		if strings.HasSuffix(*entry, "/") {
			if used[key(*entry)] {
				*entry = ""
			}
			used[key(*entry)] = true
			continue
		}
		original, name := *entry, *entry
		for n := 2; used[key(name)] || directories[key(name)]; n++ {
			ext := path.Ext(original)
			name = fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(original, ext), n, ext)
		}
		if len(name) > 0xffff {
			return errors.New("storage: Drive archive path exceeds ZIP name field")
		}
		used[key(name)] = true
		*entry = name
	}
	return nil
}
