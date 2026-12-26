// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package loglines lee por líneas lo que escribe código que no es nuestro: la salida de
// una app o de una compilación.
package loglines

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

// MaxLine es lo que se guarda de una línea. Lo que pasa de ahí se corta y se dice.
const MaxLine = 1 << 20 // 1 MiB

const cutMark = " [… línea recortada …]"

// Each llama a fn con cada línea de r, sin su salto, hasta que fn devuelve false.
//
// Existe porque bufio.Scanner PARA en la primera línea que no le cabe: un JSON de dos
// megas en una sola línea dejaba sin registro todo lo que la app escribiera después, y en
// el recolector lo dejaba atascado en esa línea para siempre.
func Each(r io.Reader, fn func(string) bool) error {
	br := bufio.NewReaderSize(r, 64<<10)
	var line []byte
	cut, open := false, false
	for {
		part, err := br.ReadSlice('\n')
		if len(part) > 0 {
			open = true
			if room := MaxLine - len(line); len(part) > room {
				part, cut = part[:room], true
			}
			line = append(line, part...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if open {
			s := strings.TrimSuffix(string(line), "\n")
			if cut {
				s = strings.ToValidUTF8(s, "") + cutMark
			}
			if !fn(s) {
				return nil
			}
			line, cut, open = line[:0], false, false
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}
