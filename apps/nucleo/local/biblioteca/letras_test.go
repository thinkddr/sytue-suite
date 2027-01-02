// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package biblioteca

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/coedicion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// letras son n inserciones seguidas a partir del contador desde.
func letras(desde uint64, n int) []coedicion.Op {
	ops := make([]coedicion.Op, n)
	for i := range ops {
		c := desde + uint64(i)
		ops[i] = coedicion.Op{Kind: "insert", Dot: coedicion.Punto{A: "yo", C: c}, Value: "a", Lamport: c}
		if c > 1 {
			ops[i].After = &coedicion.Punto{A: "yo", C: c - 1}
		}
	}
	return ops
}

// BenchmarkGuardarLetras es lo que cuesta guardar en Docus un documento de n letras: `todas`, la
// primera vez, que mete una operación por letra; `una`, cada pausa al escribir.
func BenchmarkGuardarLetras(b *testing.B) {
	for _, n := range []int{5_000, 40_000} {
		sembrar := func(b *testing.B) (*Biblioteca, string) {
			b.Helper()
			bib, err := Abrir(b.TempDir(), "docs", yo)
			if err != nil {
				b.Fatal(err)
			}
			d, _, err := bib.CreateDocumentFromSource(b.Context(), "", "x", "")
			if err != nil {
				b.Fatal(err)
			}
			if _, err := bib.SaveDocumentCoedition(b.Context(), d.ID, "doc:html", strings.Repeat("a", n), api.DocDot{Actor: "yo", Counter: uint64(n + 1)}, uint64(n+1), true, letras(1, n)); err != nil {
				b.Fatal(err)
			}
			return bib, d.ID
		}
		b.Run(fmt.Sprintf("todas/%d", n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				sembrar(b)
			}
		})
		b.Run(fmt.Sprintf("una/%d", n), func(b *testing.B) {
			bib, id := sembrar(b)
			c := uint64(n + 10)
			b.ReportAllocs()
			for b.Loop() {
				c += 2
				if _, err := bib.SaveDocumentCoedition(b.Context(), id, "doc:html", strings.Repeat("a", n), api.DocDot{Actor: "yo", Counter: c + 1}, c+1, false, letras(c, 1)); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// escribir guarda texto como lo hace Docus, con una operación por letra.
func escribir(t *testing.T, b *Biblioteca, id, texto string, lamport uint64) {
	t.Helper()
	if _, err := b.SaveDocumentCoedition(t.Context(), id, "doc:html", texto, api.DocDot{Actor: "yo", Counter: lamport}, lamport, false, letras(1, len(texto))); err != nil {
		t.Fatal(err)
	}
}

func leer(t *testing.T, b *Biblioteca, id string) string {
	t.Helper()
	c, err := b.DocumentContent(t.Context(), id, "doc:html")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Elementos) != 0 {
		t.Errorf("%s vuelve con %d letras sueltas", id, len(c.Elementos))
	}
	return c.Value
}

func pesa(t *testing.T, b *Biblioteca, id string) int64 {
	t.Helper()
	f, err := os.Stat(b.ruta(id))
	if err != nil {
		t.Fatal(err)
	}
	return f.Size()
}

// TestUnDocumentoOcupaLoQueSuTexto: ni el fichero ni la memoria llevan la secuencia por carácter
// de la coedición, tampoco la que dejó una versión anterior de la app.
//
// VISTO EN ROJO guardando `chars` en SaveDocumentCoedition (el fichero pesa cien veces más) y sin
// llamar a sinSecuencia (el documento de antes la conserva).
func TestUnDocumentoOcupaLoQueSuTexto(t *testing.T) {
	raiz, texto := t.TempDir(), "<p>"+strings.Repeat("hola ", 2_000)+"</p>"
	b := abrir(t, raiz, "docs")
	d, _, err := b.CreateDocumentFromSource(t.Context(), "", "x", "")
	if err != nil {
		t.Fatal(err)
	}
	escribir(t, b, d.ID, texto, 5)
	if p := pesa(t, b, d.ID); p > int64(2*len(texto)) {
		t.Errorf("%d letras ocupan %d bytes en el disco", len(texto), p)
	}

	// Como lo dejaba la versión anterior: con cada letra, y una borrada que sigue ahí.
	viejo := model.NewState()
	for _, c := range letras(1, len(texto)) {
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		var op model.Op
		if err := json.Unmarshal(raw, &op); err != nil {
			t.Fatal(err)
		}
		if _, err := viejo.Apply(op); err != nil {
			t.Fatal(err)
		}
	}
	ops, err := opsDeRegistro("doc:html", texto, api.DocDot{Actor: "yo", Counter: 99_999}, 99_999, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := viejo.Apply(ops[0]); err != nil {
		t.Fatal(err)
	}
	r := &registro{Formato: formatoRegistro, Documento: api.Document{ID: "viejo", Kind: api.DocText, Title: "Viejo"}, estado: viejo}
	if err := b.guardar(r); err != nil {
		t.Fatal(err)
	}
	antes := pesa(t, b, "viejo")
	b = abrir(t, raiz, "docs")
	if got := leer(t, b, "viejo"); got != texto {
		t.Fatalf("el documento de antes se lee como %.40q", got)
	}
	escribir(t, b, "viejo", texto+"<p>más</p>", 100_000)
	if ahora := pesa(t, b, "viejo"); ahora > int64(2*len(texto)) || ahora > antes/20 {
		t.Errorf("al guardarlo pasa de %d a %d bytes", antes, ahora)
	}
	if got := leer(t, abrir(t, raiz, "docs"), "viejo"); got != texto+"<p>más</p>" {
		t.Errorf("y se vuelve a leer como %.40q", got)
	}
}

// TestSoloElDocumentoAbiertoEstaEnMemoria: los demás se leen de su fichero al pedirlos, y cambiar
// el título de uno sin abrir no toca lo que tiene escrito.
//
// VISTO EN ROJO sin soltar el anterior en soloCargado, sin vaciar Estado en Abrir y escribiendo el
// registro sin leer antes el estado del disco (el documento renombrado queda vacío).
func TestSoloElDocumentoAbiertoEstaEnMemoria(t *testing.T) {
	raiz := t.TempDir()
	b := abrir(t, raiz, "docs")
	ids := make([]string, 0, 4)
	for i := range 4 {
		d, _, err := b.CreateDocumentFromSource(t.Context(), "", fmt.Sprint("Documento ", i), "")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, d.ID)
		escribir(t, b, d.ID, fmt.Sprintf("<p>texto %d</p>", i), 5)
	}
	enMemoria := func(b *Biblioteca) (n int) {
		for _, r := range b.docs {
			if r.estado != nil || r.Estado != nil {
				n++
			}
		}
		return n
	}
	if n := enMemoria(b); n != 1 {
		t.Errorf("tras escribir cuatro hay %d en memoria", n)
	}
	b = abrir(t, raiz, "docs")
	if n := enMemoria(b); n != 0 {
		t.Errorf("recién abierta la biblioteca hay %d en memoria", n)
	}
	if err := b.RenameDocument(t.Context(), ids[2], "Otro título"); err != nil {
		t.Fatal(err)
	}
	for i, id := range ids {
		if got := leer(t, b, id); got != fmt.Sprintf("<p>texto %d</p>", i) {
			t.Errorf("el documento %d dice %q", i, got)
		}
	}
	if n := enMemoria(b); n != 1 {
		t.Errorf("tras leer los cuatro hay %d en memoria", n)
	}

	// Si no se puede leer lo que tiene, no se escribe nada encima.
	if err := os.WriteFile(b.ruta(ids[0]), []byte("{a medias"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := b.RenameDocument(t.Context(), ids[0], "No"); err == nil {
		t.Error("renombra un documento cuyo fichero no se entiende")
	}
	if raw, err := os.ReadFile(b.ruta(ids[0])); err != nil || string(raw) != "{a medias" {
		t.Errorf("y lo ha escrito encima: %.60s (%v)", raw, err)
	}
}

// TestElHistorialSeLeeAlRestaurar: la lista guarda los nombres y no los documentos enteros, y el
// diario de la sesión, solo lo último de cada registro.
//
// VISTO EN ROJO sin quitar del diario lo anterior del mismo registro.
func TestElHistorialSeLeeAlRestaurar(t *testing.T) {
	b := abrir(t, t.TempDir(), "docs")
	d, _, err := b.CreateDocumentFromSource(t.Context(), "", "x", "")
	if err != nil {
		t.Fatal(err)
	}
	escribir(t, b, d.ID, "<p>uno</p>", 5)
	v, err := b.CreateDocumentVersion(t.Context(), d.ID, "primera")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 50 {
		escribir(t, b, d.ID, fmt.Sprintf("<p>cambio %d</p>", i), uint64(10+i))
	}
	ops, err := b.DocumentOpsSince(t.Context(), d.ID, 0)
	if err != nil || len(ops) != 2 || !strings.Contains(string(ops[1].Op), "cambio 49") {
		t.Errorf("el diario tras 50 guardados: %d operaciones (%v)", len(ops), err)
	}
	b = abrir(t, filepath.Dir(b.Dir()), "docs")
	if err := b.RestoreDocumentVersion(t.Context(), d.ID, v.ID); err != nil {
		t.Fatal(err)
	}
	if got := leer(t, b, d.ID); got != "<p>uno</p>" {
		t.Errorf("restaurada dice %q", got)
	}
}
