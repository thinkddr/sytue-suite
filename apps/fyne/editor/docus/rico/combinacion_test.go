// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"strings"
	"testing"
)

const (
	origenWeb = `<div data-sytue-mailmerge="{&quot;fields&quot;:[&quot;Nombre&quot;,&quot;Email&quot;],` +
		`&quot;records&quot;:[{&quot;Nombre&quot;:&quot;Ana&quot;,&quot;Email&quot;:&quot;ana@x.eu&quot;},` +
		`{&quot;Nombre&quot;:&quot;Luis&quot;,&quot;Email&quot;:&quot;luis@x.eu&quot;}]}" contenteditable="false" aria-hidden="true"></div>`
	// La forma de antes, que se sigue leyendo.
	origenAntes = `<script type="application/json" data-sytue-mailmerge="">{"fields":["Nombre","Email"],` +
		`"records":[{"Nombre":"Ana","Email":"ana@x.eu"},{"Nombre":"Luis","Email":"luis@x.eu"}]}</script>`
	campoWeb = `<span data-mergefield="Nombre" contenteditable="false">«Nombre»</span>`
)

// TestParsearOrigenEsElDeLaWeb: `detectDelimiter`, `splitRows` y `parseMergeSource`: TSV si
// hay tabulador, si no el delimitador dominante fuera de comillas; comillas dobles
// entrecomillan, `""` escapa una; las cabeceras vacías se numeran, y las filas en blanco
// se descartan.
func TestParsearOrigenEsElDeLaWeb(t *testing.T) {
	o := ParsearOrigen("Nombre;Email\nAna;ana@x.eu\n\nLuis;luis@x.eu\n")
	if len(o.Campos) != 2 || len(o.Registros) != 2 || o.Registros[0]["Nombre"] != "Ana" {
		t.Fatalf("csv con punto y coma: %+v", o)
	}
	o = ParsearOrigen("Nombre\tEmail\nAna\tana@x.eu")
	if len(o.Campos) != 2 || o.Registros[0]["Email"] != "ana@x.eu" {
		t.Fatalf("tsv: %+v", o)
	}
	o = ParsearOrigen(`Nombre,"Cita ""famosa"""` + "\n" + `Ana,"dice ""hola"", adiós"`)
	if o.Campos[1] != `Cita "famosa"` || o.Registros[0][o.Campos[1]] != `dice "hola", adiós` {
		t.Fatalf("comillas: %+v", o)
	}
	o = ParsearOrigen("Nombre,\nAna,x")
	if o.Campos[1] != "Campo 2" {
		t.Fatalf("cabecera vacía: %+v", o)
	}
	o = ParsearOrigen("Nombre,Email\nAna")
	if o.Registros[0]["Email"] != "" {
		t.Fatalf("celda que falta: %+v", o)
	}
	if o := ParsearOrigen("  \n"); len(o.Campos) != 0 || o.Campos == nil || o.Registros == nil {
		t.Fatalf("vacío: %+v", o)
	}
}

// TestElOrigenYLosCamposDeLaWeb: lo que dejan `writeMergeSource` e `insertMergeField` se
// entiende y vuelve igual; el campo es UNA runa; y combinar sustituye cada marcador por su
// valor, escapado, con un salto de página entre registros.
func TestElOrigenYLosCamposDeLaWeb(t *testing.T) {
	var d *Documento
	for _, web := range []string{origenWeb + `<p>Hola ` + campoWeb + `.</p>`, `<p>Hola ` + campoWeb + `.</p>` + origenAntes} {
		d = Parse(web)
		if !d.Editable() || d.HTML() != web || !d.Guardable() {
			t.Fatalf("la web no vuelve igual o no se edita (%v): %s", d.NoEntendido(), d.HTML())
		}
		if bs := d.Bloques(); len(bs) != 1 || bs[0].Texto() != "Hola "+string(ObjetoRuna)+"." || bs[0].Tramos[1].Campo != "Nombre" {
			t.Errorf("el campo: %+v", bs)
		}
		if o := d.OrigenCombinacion(); o == nil || len(o.Registros) != 2 || o.Registros[0]["Nombre"] != "Ana" || o.Registros[1]["Email"] != "luis@x.eu" {
			t.Fatalf("el origen leído: %+v", o)
		}
	}
	// El de antes pasa a su capa en cuanto se cambia.
	d.PonerOrigen(&Origen{Campos: []string{"Email"}, Registros: []map[string]string{{"Email": `a<b>"c"`}}})
	despues(t, "de script a capa", d, `<div data-sytue-mailmerge="{&quot;fields&quot;:[&quot;Email&quot;],&quot;records&quot;:[{&quot;Email&quot;:&quot;a&lt;b&gt;\&quot;c\&quot;&quot;}]}"`+
		` contenteditable="false" aria-hidden="true"></div><p>Hola `+campoWeb+`.</p>`)

	d = Parse(`<p>a</p>`)
	abrir(t, d, 0).InsertarCampoCombinacion(1, "Nombre")
	despues(t, "insertar", d, `<p>a<span data-mergefield="Nombre" contenteditable="false">«Nombre»</span></p>`)
	d.PonerOrigen(&Origen{Campos: []string{"Nombre"}, Registros: []map[string]string{{"Nombre": `1 < 2 & "z"`}, {"Nombre": "y"}}})
	// El marcador entero se sustituye por el valor: el <span> no sobrevive a la
	// combinación, como `substituteMergeFields` de la web.
	got := d.Combinado(*d.OrigenCombinacion())
	quiero := `<p>a1 &lt; 2 &amp; &quot;z&quot;</p>` + saltoCombinacion + `<p>ay</p>`
	if got != quiero {
		t.Errorf("combinado:\n  hay     %s\n  quería  %s", got, quiero)
	}
	d.PonerOrigen(nil)
	if d.OrigenCombinacion() != nil || len(d.Bloques()) == 0 {
		t.Error("quitar el origen deja su capa")
	}
}

// TestUnOrigenQueNoSeEntiende: lo que no sea texto se lee vacío, y uno roto es como si no estuviera.
func TestUnOrigenQueNoSeEntiende(t *testing.T) {
	capa := func(json string) *Documento {
		return Parse(`<div data-sytue-mailmerge="` + strings.ReplaceAll(json, `"`, "&quot;") + `" contenteditable="false" aria-hidden="true"></div><p>a</p>`)
	}
	o := capa(`{"fields":["A",3,"B"],"records":[{"A":1,"B":"b"},null,"x",{"A":"a"}]}`).OrigenCombinacion()
	if o == nil || len(o.Campos) != 2 || len(o.Registros) != 4 || o.Registros[0]["A"] != "" || o.Registros[0]["B"] != "b" ||
		len(o.Registros[1]) != 2 || o.Registros[3]["A"] != "a" {
		t.Errorf("con valores que no son texto: %+v", o)
	}
	for _, roto := range []string{"", "{", "null", "[]", `{"fields":"A","records":[]}`, `{"fields":[]}`} {
		if o := capa(roto).OrigenCombinacion(); o != nil {
			t.Errorf("%q: %+v", roto, o)
		}
	}
	if d := Parse(`<div data-sytue-mailmerge="{}" onclick="x"></div><p>a</p>`); d.Editable() {
		t.Error("una capa con algo que no es suyo no se edita")
	}
}
