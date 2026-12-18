// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fmt"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// LOS BANCOS DE DOCUS: abrir un documento de 10, 100 y 1.000 párrafos (de una página a
// unas setenta) y una letra escrita en él, en una ventana de escritorio. Escribir
// remaqueta el folio: esto dice cuánto cuesta con el documento largo. Medidos el
// 2026-12-05 (docs/roadmap.md, «Rendimiento de las apps nativas»); se quedan para volver
// a medir.
//
//	go test -tags goolm -run '^$' -bench 'Docus' -benchmem ./editor/docus/

// documentoDeBanco son n párrafos con títulos, negrita, cursiva, enlaces y listas.
func documentoDeBanco(n int) string {
	var b strings.Builder
	for i := range n {
		switch i % 10 {
		case 0:
			fmt.Fprintf(&b, "<h2>Apartado %d</h2>", i/10+1)
		case 4:
			b.WriteString("<ul><li>Primero</li><li>Segundo, con <strong>negrita</strong></li><li>Tercero</li></ul>")
		default:
			fmt.Fprintf(&b, "<p>Párrafo %d del informe, con <strong>negrita</strong>, <em>cursiva</em> y un <a href=\"https://sytue.eu\">enlace</a>. %s</p>",
				i, strings.Repeat("Una frase más para que el párrafo ocupe varias líneas en el folio. ", 1+i%4))
		}
	}
	return b.String()
}

// folioDeBanco monta el documento en una ventana de 1280×800.
func folioDeBanco(b *testing.B, html string) *Folio {
	b.Helper()
	f := folioCon(b, html)
	w := test.NewTempWindow(b, f)
	w.Resize(fyne.NewSize(1280, 800))
	return f
}

// BenchmarkDocusAbrir es cargar el documento y la primera maquetación del folio, sin
// nada maquetado de antes (maquetados.go): un documento que se abre por primera vez.
func BenchmarkDocusAbrir(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			html := documentoDeBanco(n)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				olvidarMaquetados()
				folioDeBanco(b, html)
			}
		})
	}
}

// BenchmarkDocusTecla es una letra escrita al principio del documento, y la siguiente
// vez, borrada: cada una remaqueta el folio. Alternan para que el documento no crezca
// con las vueltas del banco (con solo letras, el título acababa con miles y el caso de
// diez párrafos, que da más vueltas, medía un título cada vez más largo).
func BenchmarkDocusTecla(b *testing.B) {
	for _, n := range []int{10, 100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			f := folioDeBanco(b, documentoDeBanco(n))
			b.ReportAllocs()
			b.ResetTimer()
			i := 0
			for b.Loop() {
				if i%2 == 0 {
					f.pag.TypedRune('a')
				} else {
					f.pag.TypedKey(&fyne.KeyEvent{Name: fyne.KeyBackspace})
				}
				i++
			}
		})
	}
}
