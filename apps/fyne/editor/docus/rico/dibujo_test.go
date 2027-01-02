// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

func escenaDe(t *testing.T, s string) *escena.Escena {
	t.Helper()
	e, err := escena.Leer(s)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// TestElBloqueDelDibujoEsElDeLaWeb: el HTML de la figura, byte a byte el de `dibujoFigureHtml`
// (testdata/dibujo_web.json lo escribe la web con esas escenas).
func TestElBloqueDelDibujoEsElDeLaWeb(t *testing.T) {
	b, err := os.ReadFile("testdata/dibujo_web.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct{ Escena, ID, Respaldo, HTML string }
	if err := json.Unmarshal(b, &casos); err != nil || len(casos) != 4 {
		t.Fatal(len(casos), err)
	}
	for i, c := range casos {
		d := Dibujo{ID: c.ID, Escena: escenaDe(t, c.Escena), Etiqueta: "Dibujo", Respaldo: c.Respaldo}
		if got := d.HTML(); got != c.HTML {
			t.Errorf("caso %d:\n%s\ny en la web\n%s", i, got, c.HTML)
		}
	}
}

// TestHornearElDibujoConservaLoDemas: al volver a editarlo cambian la escena, su SVG y el
// respaldo; el identificador, los atributos que no conocemos y el resto del documento, no. Sin
// PNG nuevo no se queda el viejo, que enseñaría un dibujo que ya no es.
func TestHornearElDibujoConservaLoDemas(t *testing.T) {
	conOtro := strings.Replace(dibujoDeLaWeb, ` tabindex="0"`, ` tabindex="0" data-de-otro="1"`, 1)
	d := Parse(`<p>Antes</p>` + conOtro + `<p>Después</p>`)
	il := d.Bloques()[1].Ilustracion
	e := escenaDe(t, il.Atomico.Escena)
	e = escena.AgregarCapa(e, "c1", "Capa 1")
	e = escena.Agregar(e, "c1", &escena.Nodo{ID: "n1", Tipo: escena.Forma, Forma: "rect", X: 1, Y: 2, W: 30, H: 40})
	if !d.HornearDibujo(il, Dibujo{ID: il.Atomico.ID, Escena: e, Etiqueta: "Dibujo"}) {
		t.Fatal("no se hornea")
	}
	got := d.HTML()
	for _, q := range []string{`<p>Antes</p><figure data-dibujo="" data-dibujo-id="d1"`, `data-de-otro="1"`, `data-id="n1"`, `</figure><p>Después</p>`} {
		if !strings.Contains(got, q) {
			t.Errorf("falta %s en %s", q, got)
		}
	}
	for _, no := range []string{"Muelle", "data-dibujo-respaldo"} {
		if strings.Contains(got, no) {
			t.Errorf("sobra %s en %s", no, got)
		}
	}
	// Lo guardado se vuelve a leer igual: el dibujo sigue siendo editable en los dos lados.
	otra := Parse(got)
	il2 := DibujoPorID(otra.Bloques(), "d1")
	if il2 == nil || escena.Serializar(escenaDe(t, il2.Atomico.Escena)) != escena.Serializar(e) || otra.HTML() != got {
		t.Errorf("no vuelve igual: %+v", il2)
	}
}

// TestUnDibujoSinIdentificadorLoRecibe: los de antes de los comentarios no lo llevan; el que
// ya lo tiene no cambia, que hay comentarios señalándolo.
func TestUnDibujoSinIdentificadorLoRecibe(t *testing.T) {
	d := Parse(strings.Replace(dibujoDeLaWeb, ` data-dibujo-id="d1"`, "", 1))
	il := d.Bloques()[0].Ilustracion
	if !d.IdentificarDibujo(il, "dib-nuevo") || DibujoPorID(d.Bloques(), "dib-nuevo") == nil || !strings.Contains(d.HTML(), `data-dibujo-id="dib-nuevo"`) {
		t.Fatalf("no lo lleva: %s", d.HTML())
	}
	if d.IdentificarDibujo(d.Bloques()[0].Ilustracion, "otro") || strings.Contains(d.HTML(), "otro") {
		t.Errorf("le ha cambiado el identificador: %s", d.HTML())
	}
}

// TestElNombreDelFicheroEsElDeLaWeb: lo que da `nombreFichero` con estos títulos.
func TestElNombreDelFicheroEsElDeLaWeb(t *testing.T) {
	for titulo, quiero := range map[string]string{
		"Plano: planta 1ª": "Plano-planta-1a.svg",
		"  ¡Ñandú! ﬁn ½ ":  "Nandu-fin-1-2.svg",
		"日本":               "dibujo.svg",
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa bcd": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa-b.svg",
		"---":              "dibujo.svg",
		"Ångström e\u0301": "Angstrom-e.svg",
	} {
		if got := NombreDibujo(titulo, "svg"); got != quiero {
			t.Errorf("%q da %q y en la web %q", titulo, got, quiero)
		}
	}
}
