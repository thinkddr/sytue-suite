// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package i18n

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"testing/fstest"
)

// TestCapaSinCopiarLeeLoQueEncodingJSON: los catálogos de verdad, el común y los de las
// apps, y lo que un catálogo no tiene hoy pero JSON admite. Lo que no sabe leer lo deja, y
// nunca acepta algo que encoding/json rechaza.
//
// VISTO EN ROJO sin deshacer los escapes, y sin mirar lo que queda detrás del objeto.
func TestCapaSinCopiarLeeLoQueEncodingJSON(t *testing.T) {
	ficheros, err := filepath.Glob("locales/*.json")
	if err != nil {
		t.Fatal(err)
	}
	apps, err := filepath.Glob("../../fyne/catalogos/*/*.json")
	if err != nil {
		t.Fatal(err)
	}
	ficheros = append(ficheros, apps...)
	if len(ficheros) < 26*2 {
		t.Fatalf("solo hay %d catálogos", len(ficheros))
	}
	for _, f := range ficheros {
		datos, err := os.ReadFile(f) //nolint:gosec // G304: ficheros del repo.
		if err != nil {
			t.Fatal(err)
		}
		if !comoEncodingJSON(t, datos) {
			t.Errorf("%s: lo lee encoding/json y tarda más", f)
		}
	}
	for _, c := range []string{
		`{}`, ` { } `, `{"a":"b"}`, "{\n \"a\" : \"b\" ,\t\"c\":\"\"}\r\n", `{"a":"b","a":"c"}`, `{"\u0061":"ñ\u00e1\n\"\\"}`,
		`{"a":"\ud83d\ude00"}`, `{"a":"\ud83d"}`, `{"a":{"one":"x","other":"\ty"}}`, `{"a":{"other":"y"},"a":"z"}`, `{"a":{}}`,
		// Rotos.
		``, `{`, `{"a"`, `{"a":`, `{"a":"b"`, `{"a":"b",}`, `{"a":"b"}}`, `{"a":"b"} x`, `{"a":"b" "c":"d"}`, `{a:"b"}`, `{"a":"b\`,
		`{"a":"b\"}`, `{"a":"\x"}`, "{\"a\":\"\n\"}", "{\"a\":\"\xff\"}", `{"a":{"one":1}}`, `["a"]`, `"a"`, "{}\x00", "{\"a\":\"b\"}\x00",
		// Bien, pero no de un catálogo: decide encoding/json.
		`{"a":null}`, `{"a":1}`, `{"a":{"one":null}}`, `null`,
	} {
		comoEncodingJSON(t, []byte(c))
	}
}

// comoEncodingJSON dice si capaSinCopiar lo lee; si lo lee, tiene que dar lo mismo.
func comoEncodingJSON(t *testing.T, datos []byte) bool {
	t.Helper()
	got, ok := capaSinCopiar(datos)
	if !ok {
		return false
	}
	var quiero capa
	if err := json.Unmarshal(datos, &quiero); err != nil {
		t.Errorf("%.60q: lo da por bueno y encoding/json dice %v", datos, err)
	} else if !reflect.DeepEqual(got, quiero) {
		t.Errorf("%.60q: no lee lo mismo", datos)
	}
	return true
}

// contado es un FS que cuenta cuántas veces se abre cada fichero.
type contado struct {
	fstest.MapFS
	veces map[string]int
}

func (c contado) Open(n string) (fs.File, error)    { c.veces[n]++; return c.MapFS.Open(n) }
func (c contado) ReadFile(n string) ([]byte, error) { c.veces[n]++; return c.MapFS.ReadFile(n) }

// TestUnCatalogoSeLeeUnaVez: los traductores de una app comparten lo leído, el inglés solo
// se lee si falta una clave, y el idioma que ya nadie usa se suelta.
//
// VISTO EN ROJO leyendo siempre el inglés, leyendo sin mirar `leidos` y con un puntero
// corriente en `leidos`.
func TestUnCatalogoSeLeeUnaVez(t *testing.T) {
	f := contado{fstest.MapFS{
		"en.json": {Data: []byte(`{"a":"en a","solo":"en solo"}`)},
		"es.json": {Data: []byte(`{"a":"es a"}`)},
	}, map[string]int{}}
	var c Catalogo
	c.Desde(func() (fs.FS, error) { return f, nil })
	clear(f.veces) // la comprobación de que hay inglés no lo lee entero

	uno, err := New("es", &c)
	if err != nil {
		t.Fatal(err)
	}
	dos, err := New("es", &c)
	if err != nil {
		t.Fatal(err)
	}
	if got := uno.T("a", nil) + dos.T("a", nil); got != "es aes a" {
		t.Errorf("a = %q", got)
	}
	if f.veces["es.json"] != 1 || f.veces["en.json"] != 0 {
		t.Errorf("con dos traductores se ha leído %v", f.veces)
	}
	if got := uno.T("solo", nil) + dos.T("solo", nil); got != "en soloen solo" {
		t.Errorf("solo = %q", got)
	}
	if f.veces["en.json"] != 1 {
		t.Errorf("el respaldo se ha leído %d veces", f.veces["en.json"])
	}
	runtime.KeepAlive(uno)
	runtime.KeepAlive(dos)

	runtime.GC()
	c.mu.Lock()
	defer c.mu.Unlock()
	for l, p := range c.leidos {
		if p.Value() != nil {
			t.Errorf("sin traductores, %s sigue en memoria", l)
		}
	}
}

// TestMandaElUltimoCatalogo: el de la app tapa al común, también en el respaldo, y un
// idioma que falta en uno no tapa al que sí lo tiene en otro.
//
// VISTO EN ROJO recorriendo los catálogos en el orden en que llegan.
func TestMandaElUltimoCatalogo(t *testing.T) {
	comun := fstest.MapFS{
		"en.json": {Data: []byte(`{"a":"común","b":"común","c":"común"}`)},
		"es.json": {Data: []byte(`{"a":"común es"}`)},
	}
	app := fstest.MapFS{"en.json": {Data: []byte(`{"a":"app","b":"app"}`)}}
	tr, err := New("es", comun, app)
	if err != nil {
		t.Fatal(err)
	}
	// Lo del idioma gana al inglés aunque el inglés sea de la app.
	for clave, quiero := range map[string]string{"a": "común es", "b": "app", "c": "común", "d": "d"} {
		if got := tr.T(clave, nil); got != quiero {
			t.Errorf("%s = %q, quería %q", clave, got, quiero)
		}
	}
	if tr, err = New("en", comun, app); err != nil {
		t.Fatal(err)
	}
	if got := tr.T("a", nil) + tr.T("c", nil) + tr.T("d", nil); got != "appcomúnd" {
		t.Errorf("en inglés: %q", got)
	}
}

// BenchmarkArranque es lo que hace una app al abrirse: el traductor de la pantalla y el de
// la barra, con el común y el de la ofimática, que es el mayor.
func BenchmarkArranque(b *testing.B) {
	var office Catalogo
	office.Desde(func() (fs.FS, error) { return os.DirFS("../../fyne/catalogos/office"), nil })
	b.ReportAllocs()
	for b.Loop() {
		uno, err := New("es", Common(), &office)
		if err != nil {
			b.Fatal(err)
		}
		dos, err := New("es", Common(), &office)
		if err != nil {
			b.Fatal(err)
		}
		runtime.KeepAlive(uno)
		runtime.KeepAlive(dos)
		b.StopTimer()
		runtime.GC()
		b.StartTimer()
	}
}
