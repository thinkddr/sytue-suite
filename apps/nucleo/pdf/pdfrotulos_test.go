// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// conRotulos es un documento de `n` páginas con ese /PageLabels; vacío, sin él.
func conRotulos(t *testing.T, rotulos string, n int) *PDFDoc {
	t.Helper()
	if rotulos != "" {
		rotulos = "/PageLabels " + rotulos
	}
	objs := append(make([]string, 0, n+2), "<< /Type /Catalog /Pages 2 0 R "+rotulos+" >>", "")
	var kids strings.Builder
	for i := range n {
		fmt.Fprintf(&kids, "%d 0 R ", i+3)
		objs = append(objs, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 9 9] >>")
	}
	objs[1] = fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", n, kids.String())
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

// TestRotulosComoPDFium: lo que dice FPDF_GetPageLabel de cada uno (medido, 2026-12-22).
func TestRotulosComoPDFium(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ rotulos, quiere string }{
		{`<< /Nums [0 << /S /r >> 2 << /S /D >> 4 << /S /D /P (A-) /St 7 >>] >>`, "i|ii|1|2|A-7"},
		{`<< /Nums [0 << /S /X /P (p) >>] >>`, "p|p|p|p|p"},
		{`<< /Nums [0 << /St 3 >>] >>`, "||||"},
		{`<< /Nums [2 << /S /R >>] >>`, "1|2|I|II|III"}, // sin tramo en la primera
		{`<< /Nums [0 << /S /D >> 0 << /S /r >>] >>`, "i|ii|iii|iv|v"},
		{`<< /Nums [0 << /S /D /St 2.7 >>] >>`, "2|3|4|5|6"},
		{`<< /Nums [0 (x) 1 << /S /r >>] >>`, "1|i|ii|iii|iv"},
		{`<< /Nums [0 << /S /D /St -1 >>] >>`, "-1|0|1|2|3"},
		{`<< /Nums [0 << /S /r /St -1 >> 3 << /S /A /St 0 >>] >>`, "||i||A"},
		{`<< /Nums [0 << /S /A /St 25 >> 3 << /S /a /St 52 >>] >>`, "Y|Z|AA|zz|aaa"},
		{`<< /Nums [0 << /S /r /St 3999 >> 2 << /S /R /St 4999 >> 4 << /S /r /St 9999 >>] >>`, "mmmcmxcix|mmmm|MMMMCMXCIX|MMMMM|mmmmmmmmmcmxcix"},
		{`<< /Kids [<< /Nums [0 << /S /r >> 1 << /S /D >>] >> << /Nums [3 << /S /A >>] /Limits [3 3] >>] >>`, "i|1|2|A|B"},
		{`<< /Nums [0 << /P <FEFF20AC> /S /D >> 9 << /S /r >>] >>`, "€1|€2|€3|€4|€5"},
	} {
		r := conRotulos(t, c.rotulos, 5).Rotulos()
		if r == nil || strings.Join(r.Paginas, "|") != c.quiere {
			t.Errorf("%s da %+v; quería %s", c.rotulos, r, c.quiere)
		}
	}
	// Sin ninguno que valga, no se dice nada: cada página es su número.
	for _, vacio := range []string{"", "<< >>", "<< /Nums [] >>", "<< /Nums [7 << /S /r >>] >>", "null"} {
		if r := conRotulos(t, vacio, 5).Rotulos(); r != nil {
			t.Errorf("%s da %+v", vacio, r)
		}
	}
}

// TestRotulosDesmedidos: lo que se repite en cada página lo pone el fichero.
func TestRotulosDesmedidos(t *testing.T) {
	t.Parallel()
	largo := strings.Repeat("x", 5000)
	r := conRotulos(t, `<< /Nums [0 << /P (a\tb\n\001c`+largo+`) >> 1 << /S /r /St 9999 >> 3 << /S /A /St 676 >>] >>`, 5).Rotulos()
	quiere := []string{"a b c" + largo[:195], "mmmmmmmmmcmxcix", "10000", strings.Repeat("Z", 26), "677"}
	if !slices.Equal(r.Paginas, quiere) {
		t.Errorf("salen %q", r.Paginas)
	}
}

// TestEscribirRotulos: lo que se escribe es lo que se lee, por anexo y sin tocar lo demás.
func TestEscribirRotulos(t *testing.T) {
	t.Parallel()
	original := libroDePrueba(t, "libro", "es")
	tramos := []TramoDeRotulos{
		{Desde: 3, Estilo: "D", Prefijo: "Ω ", Primero: 10}, // sin orden
		{Desde: 1, Primero: 1, Prefijo: "Portada"},
		{Desde: 2, Estilo: "a", Primero: 0},
		{Desde: 4, Primero: 1},
	}
	antes := slices.Clone(tramos)
	datos, err := EscribirRotulosPDF(original, tramos)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tramos, antes) {
		t.Error("ha cambiado los tramos de quien llama")
	}
	if !strings.HasPrefix(string(datos), string(original.buf)) {
		t.Error("no va anexado")
	}
	d := reabrir(t, datos)
	r := d.Rotulos()
	if want := []string{"Portada", "", "Ω 10", ""}; !slices.Equal(r.Paginas, want) {
		t.Errorf("las páginas se llaman %q", r.Paginas)
	}
	quiere := []TramoDeRotulos{tramos[1], tramos[2], tramos[0], tramos[3]}
	if !slices.Equal(r.Tramos, quiere) {
		t.Errorf("los tramos son %+v", r.Tramos)
	}
	// Solo lo que no es lo de siempre.
	claves := make([]string, 0, len(tramos))
	for _, x := range d.tramosDeRotulos() {
		claves = append(claves, fmt.Sprint(slices.Sorted(maps.Keys(x.dict))))
	}
	if got := strings.Join(claves, ""); got != "[P][S St][P S St][]" {
		t.Errorf("se escriben %s", got)
	}
	if indiceEscrito(d) != indiceEscrito(original) || len(d.AdjuntosDelDocumento()) != 1 {
		t.Error("se ha perdido algo del catálogo")
	}

	// Un documento con tramos solo desde la tercera: la norma pide que la primera tenga.
	d = reabrir(t, escribirRotulos(t, conRotulos(t, "", 5), TramoDeRotulos{Desde: 3, Estilo: "r", Primero: 1}))
	if got := rotulosEscritos(d); got != "0:D1 2:r1" {
		t.Errorf("quedan %s", got)
	}
	// Sin tramos, o con el que no dice nada, se quitan.
	for _, nada := range [][]TramoDeRotulos{nil, {{Desde: 1, Estilo: "D", Primero: 1}}} {
		if _, hay := reabrir(t, escribirRotulos(t, d, nada...)).catalogo()["PageLabels"]; hay {
			t.Errorf("con %v siguen ahí", nada)
		}
	}
}

func escribirRotulos(t *testing.T, d *PDFDoc, tramos ...TramoDeRotulos) []byte {
	t.Helper()
	datos, err := EscribirRotulosPDF(d, tramos)
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func TestEscribirRotulosImposibles(t *testing.T) {
	t.Parallel()
	d := conRotulos(t, "", 5)
	for _, tramos := range [][]TramoDeRotulos{
		{{Desde: 0, Primero: 1}},
		{{Desde: 6, Primero: 1}},
		{{Desde: 2, Primero: 1}, {Desde: 1, Primero: 1}, {Desde: 2, Primero: 5}},
		{{Desde: 1, Estilo: "x", Primero: 1}},
		{{Desde: 1, Estilo: "Dr", Primero: 1}},
		{{Desde: 1, Estilo: "D", Primero: -1}},
		{{Desde: 1, Estilo: "D", Primero: 1_000_000}},
	} {
		_, err := EscribirRotulosPDF(d, tramos)
		if _, ok := errors.AsType[*InputError](err); !ok {
			t.Errorf("%+v da %v", tramos, err)
		}
	}
	if _, err := EscribirRotulosPDF(nil, nil); err == nil {
		t.Error("sin documento no falla")
	}
}

// TestOperacionDeRotulos: por la operación del servicio y del dispositivo, y en el resumen.
func TestOperacionDeRotulos(t *testing.T) {
	t.Parallel()
	d := conRotulos(t, "", 3)
	if r, hay := Summary(d, 0)["rotulos"]; hay {
		t.Errorf("uno sin rótulos dice %v", r)
	}
	aplicar := func(d *PDFDoc, tramos string) (EditOperationResult, error) {
		return ApplyEditOperation(d, EditOperationInput{Fields: map[string]string{"op": "rotulos", "tramos": tramos}})
	}
	res, err := aplicar(d, `[{"desde":1,"estilo":"r"},{"desde":2,"estilo":"D","prefijo":"A-","primero":0}]`)
	if err != nil {
		t.Fatal(err)
	}
	crudo, err := json.Marshal(Summary(reabrir(t, res.Data), 0)["rotulos"])
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	_ = json.Unmarshal(crudo, &got)
	_ = json.Unmarshal([]byte(`{"tramos":[{"desde":1,"estilo":"r","prefijo":"","primero":1},{"desde":2,"estilo":"D","prefijo":"A-","primero":0}],"paginas":["i","A-0","A-1"]}`), &want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("el resumen dice %s", crudo)
	}
	for _, malo := range []string{"", "{}", `[{"desde":1,"tamano":3}]`, `[{"desde":"1"}]`, `[{"desde":9}]`} {
		if _, err := aplicar(d, malo); err == nil {
			t.Errorf("%q no falla", malo)
		}
	}
	if !slices.Contains(EditOperationFields(), "tramos") {
		t.Error("el servicio no lee «tramos»")
	}
}

// TestRotulosDeUnoFirmado: cambian lo firmado, así que se pregunta; y una vez dicho que sí,
// se escriben.
func TestRotulosDeUnoFirmado(t *testing.T) {
	t.Parallel()
	d := reabrir(t, firmadoConFormulario(t))
	entrada := EditOperationInput{Fields: map[string]string{"op": "rotulos", "tramos": `[{"desde":1,"estilo":"r"}]`}}
	if _, err := ApplyEditOperation(d, entrada); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("no pregunta: %v", err)
	}
	d.PermitirInvalidarFirmas()
	res, err := ApplyEditOperation(d, entrada)
	if err != nil {
		t.Fatal(err)
	}
	if got := rotulosEscritos(reabrir(t, res.Data)); got != "0:r1" {
		t.Errorf("quedan %s", got)
	}
}

// Una certificación que no admite cambios tampoco deja que se le anexe esto a escondidas.
func TestRotulosDeUnoCertificado(t *testing.T) {
	t.Parallel()
	p1, err := os.ReadFile(filepath.Join("testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	romanos := []TramoDeRotulos{{Desde: 1, Estilo: "r", Primero: 1}}
	if _, err := EscribirRotulosPDF(reabrir(t, p1), romanos); !errors.Is(err, ErrInvalidaFirmas) {
		t.Fatalf("sin permiso: %v; quería ErrInvalidaFirmas", err)
	}
	d := reabrir(t, p1)
	d.PermitirInvalidarFirmas()
	if out, err := EscribirRotulosPDF(d, romanos); err != nil || rotulosEscritos(reabrir(t, out)) != "0:r1" {
		t.Errorf("con permiso: %v", err)
	}
}

// TestRotulosDeUnCatalogoDeOtraGeneracion: no se deja anexar, y se escribe el documento entero.
func TestRotulosDeUnCatalogoDeOtraGeneracion(t *testing.T) {
	t.Parallel()
	crudo := string(conRotulos(t, "", 3).buf)
	for _, x := range [][2]string{{"1 0 obj", "1 2 obj"}, {"/Root 1 0 R", "/Root 1 2 R"}, {" 00000 n", " 00002 n"}} {
		crudo = strings.Replace(crudo, x[0], x[1], 1)
	}
	d := reabrir(t, []byte(crudo))
	if d.reparado || d.generacion(1) != 2 {
		t.Fatalf("el catálogo es de la generación %d", d.generacion(1))
	}
	if got := rotulosEscritos(reabrir(t, escribirRotulos(t, d, TramoDeRotulos{Desde: 1, Estilo: "R", Primero: 4}))); got != "0:R4" {
		t.Errorf("quedan %s", got)
	}
}
