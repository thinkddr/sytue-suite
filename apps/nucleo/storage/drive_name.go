// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package storage

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// ValidDriveName is the same byte-based rule in the legacy service and the
// private client repository. It is deliberately not the rule for Rooms channels.
func ValidDriveName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 255 || !utf8.ValidString(name) || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return false
	}
	for _, r := range name {
		if r < 0x20 {
			return false
		}
	}
	return true
}

// FreeDriveName es `name`, o «name (2).ext» y siguientes si ya está cogido (como
// `freeDriveName` en la web). Un nombre que ya llena los 255 bytes se acorta por detrás,
// sin partir una letra.
func FreeDriveName(name string, taken func(string) bool) string {
	if !taken(name) {
		return name
	}
	base, ext := nameParts(name)
	for n := 2; ; n++ {
		if candidate := shortName(base, " ("+strconv.Itoa(n)+")"+ext); !taken(candidate) {
			return candidate
		}
	}
}

// FitDriveName es el nombre con que se guarda un fichero o una carpeta del disco, que
// admite más cosas que Drive (como `fitDriveName` en la web): la tilde de una sola pieza (un
// Mac la da en dos, y el mismo fichero salía repetido), los controles y las barras son «_»,
// y lo que no cabe en 255 bytes se acorta antes de la extensión.
func FitDriveName(name string) string {
	clean := strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 0x20 || r == '/' || r == '\\' {
			return '_'
		}
		return r
	}, norm.NFC.String(strings.ToValidUTF8(name, "\ufffd"))))
	if clean == "" || clean == "." || clean == ".." {
		return "_"
	}
	return shortName(nameParts(clean))
}

// nameParts parte «acta.final.pdf» en «acta.final» y «.pdf»; una «extensión» larguísima no
// lo es.
func nameParts(name string) (base, ext string) {
	if dot := strings.LastIndexByte(name, '.'); dot > 0 && len(name)-dot <= 32 {
		return name[:dot], name[dot:]
	}
	return name, ""
}

// shortName es `base` + `tail` en 255 bytes: se acorta `base` por detrás, sin separar una
// letra de su tilde, ni un emoji de los que lleva pegados.
func shortName(base, tail string) string {
	limit := 255 - len(tail)
	if len(base) <= limit {
		return base + tail
	}
	joined := func(at int) bool {
		next, _ := utf8.DecodeRuneInString(base[at:])
		last, _ := utf8.DecodeLastRuneInString(base[:at])
		return unicode.In(next, unicode.M) || next == 0x200d || last == 0x200d || next >= 0x1f3fb && next <= 0x1f3ff
	}
	for limit > 0 && (!utf8.RuneStart(base[limit]) || joined(limit)) {
		limit--
	}
	return strings.TrimRightFunc(base[:limit], unicode.IsSpace) + tail
}
