// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package xmlpy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const android = "http://schemas.android.com/apk/res/android"

var registrados = map[string]string{android: "android"}

// casos son los de testdata/elementtree.json: cada entrada leída con ET.fromstring y
// escrita con ElementTree.write(encoding="utf-8", xml_declaration=True) por Python
// 3.13, con `android` registrado, antes de que los guiones pasaran a Go.
func casos(t *testing.T) map[string]struct{ Entrada, Salida string } {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join("testdata", "elementtree.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]struct {
		Entrada string `json:"entrada"`
		Salida  string `json:"salida"`
	}
	if err := json.Unmarshal(datos, &c); err != nil {
		t.Fatal(err)
	}
	salida := map[string]struct{ Entrada, Salida string }{}
	for k, v := range c {
		salida[k] = struct{ Entrada, Salida string }{v.Entrada, v.Salida}
	}
	return salida
}

func TestLeerYEscribirComoElementTree(t *testing.T) {
	t.Parallel()
	for nombre, c := range casos(t) {
		if nombre == "modificado" || nombre == "recursos" {
			continue
		}
		raiz, err := Analizar([]byte(c.Entrada))
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		if got := string(Documento(raiz, registrados)); got != c.Salida {
			t.Errorf("%s:\n%s\nElementTree:\n%s", nombre, got, c.Salida)
		}
	}
}

// Los cambios de android-widgets.py: attrib.update, SubElement, insert antes de
// <application> y un espacio de nombres sin registrar.
func TestCambiosComoElementTree(t *testing.T) {
	t.Parallel()
	c := casos(t)
	raiz, err := Analizar([]byte(c["modificado"].Entrada))
	if err != nil {
		t.Fatal(err)
	}
	a := "{" + android + "}"
	app := raiz.Primero("application")
	app.PonerVarios([]Atributo{{a + "icon", "@mipmap/ic_launcher"}, {a + "label", "Otro"}})
	r := app.Sub("receiver", Atributo{a + "name", "W"}, Atributo{a + "exported", "false"})
	r.Sub("intent-filter")
	raiz.Insertar(raiz.Indice(app), Nuevo("uses-permission", Atributo{a + "name", "RED"}))
	raiz.Sub("{urn:nuevo}cosa", Atributo{"{urn:otro}attr", "v"}, Atributo{"plano", "p"})
	if got := string(Documento(raiz, registrados)); got != c["modificado"].Salida {
		t.Errorf("modificado:\n%s\nElementTree:\n%s", got, c["modificado"].Salida)
	}
	recursos := Nuevo("resources")
	recursos.Sub("string", Atributo{"name", "n"}, Atributo{"formatted", "false"}).Texto = `Sytue's \' <&>`
	if got := string(Documento(recursos, registrados)); got != c["recursos"].Salida {
		t.Errorf("recursos:\n%s\nElementTree:\n%s", got, c["recursos"].Salida)
	}
}

func TestBusquedas(t *testing.T) {
	t.Parallel()
	raiz, err := Analizar([]byte(`<m xmlns:android="` + android + `"><a android:name="x"/><b android:name="y"><c android:name="z"/></b>` +
		`<b android:name="w"><d/></b></m>`))
	if err != nil {
		t.Fatal(err)
	}
	n := "{" + android + "}name"
	if e := raiz.ConAtributo("*", n, "y"); e == nil || e.Etiqueta != "b" {
		t.Errorf("find(*[@name='y']) = %v", e)
	}
	if e := raiz.ConAtributo("a", n, "y"); e != nil {
		t.Errorf("find(a[@name='y']) = %v", e)
	}
	if e := raiz.ConAtributo("*", n, "z"); e != nil {
		t.Error("find(*[@…]) mira más abajo de los hijos")
	}
	if e := raiz.DescendienteConAtributo(n, "z"); e == nil || e.Etiqueta != "c" {
		t.Errorf("find(.//*[@name='z']) = %v", e)
	}
	if raiz.DescendienteConAtributo(n, "nada") != nil {
		t.Error("find(.//*) encuentra lo que no hay")
	}
	if got := len(raiz.Ruta("b", "d")); got != 1 {
		t.Errorf("findall(b/d) = %d", got)
	}
	if got := len(raiz.Todos("b")); got != 2 {
		t.Errorf("findall(b) = %d", got)
	}
	if raiz.Primero("b").Hijos[0].Etiqueta != "c" {
		t.Error("find(b) no es el primero")
	}
}

// Lo que expat rechaza, aquí también.
func TestMalFormado(t *testing.T) {
	t.Parallel()
	for _, mal := range []string{
		"", "<a>", "<a></b>", "<a/><b/>", "<a/>texto", `<a b="1" b="2"/>`, "<p:a/>", `<a p:b="1"/>`,
		"<a>&desconocida;</a>", `<a xmlns:p=""/>`, "<a>]]></a>", "<a>\x01</a>", "<a>\xff</a>", `<a b="<"/>`,
		`<?xml version="1.0" encoding="EBCDIC"?><a/>`,
	} {
		if _, err := Analizar([]byte(mal)); err == nil {
			t.Errorf("%q se lee sin error", mal)
		}
	}
	// Y lo que sí lee: el BOM, latin-1 y el espacio por omisión vaciado.
	for _, bien := range []string{"\xef\xbb\xbf<a/>", "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?><a>\xf1</a>", `<a xmlns="urn:x"><b xmlns=""/></a>`} {
		raiz, err := Analizar([]byte(bien))
		if err != nil {
			t.Errorf("%q: %v", bien, err)
			continue
		}
		if strings.Contains(bien, "ISO") && raiz.Texto != "ñ" {
			t.Errorf("latin-1: %q", raiz.Texto)
		}
	}
}
