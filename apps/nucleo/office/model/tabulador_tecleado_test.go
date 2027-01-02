// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

// TestElTabuladorTecleadoViaja: el que pone la tecla Tab en un título, un párrafo o una lista
// (`docus-tabulador.json`) es un tabulador también en Word y en OpenDocument, y vuelve.
func TestElTabuladorTecleadoViaja(t *testing.T) {
	t.Parallel()
	const css = ` style="white-space: pre-wrap; tab-size: 48px;"`
	doc := `<h2` + css + `>T` + "\t" + `x</h2><p` + css + `>hola` + "\t" + `mundo</p><ul><li` + css + `>Dos` + "\t" + `tres</li></ul>`
	for formato, marca := range map[BlobFormat]string{FormatOOXML: "<w:tab/>", FormatODF: "<text:tab/>"} {
		datos, _, ext, err := Export(KindDocument, "t", estadoCon(t, KindDocument, doc), formato)
		if err != nil {
			t.Fatal(err)
		}
		z, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range z.File {
			if f.Name != "word/document.xml" && f.Name != "content.xml" {
				continue
			}
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			xml, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			n += strings.Count(string(xml), marca)
		}
		if n != 3 {
			t.Errorf("%s: %d tabuladores", formato, n)
		}
		vuelve, err := Import("t."+strings.TrimPrefix(ext, "."), datos)
		if err != nil {
			t.Fatal(err)
		}
		for _, linea := range []string{"T\tx", "hola\tmundo", "Dos\ttres"} {
			if !strings.Contains(vuelve.Content, linea) {
				t.Errorf("%s: no vuelve %q en %s", formato, linea, vuelve.Content)
			}
		}
	}
}
