// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestDondeCabeCadaElemento(t *testing.T) {
	// Lo que cabe en cada uno, de entre estos.
	de := []pdfName{"P", "H1", "Figure", "Formula", "Caption", "Span", "Table", "TBody", "TR", "TH", "TD", "L", "LI", "Lbl", "LBody", "TOC", "TOCI", "Link"}
	const suelto = "P H1 Figure Formula Caption Span Table L TOC Link"
	const enRenglon = "Figure Formula Span Link"
	for padre, quiero := range map[pdfName]string{
		"Document": suelto, "Sect": suelto, "Div": suelto, "TD": suelto, "TH": suelto, "LBody": suelto,
		"Table": "Caption TBody TR", "THead": "TR", "TBody": "TR", "TFoot": "TR", "TR": "TH TD",
		"L": "Caption LI", "LI": suelto + " Lbl LBody", "TOC": "Caption TOCI", "TOCI": suelto,
		"P": enRenglon, "H1": enRenglon, "H6": enRenglon, "H": enRenglon, "Code": enRenglon, "Lbl": enRenglon, "Link": enRenglon,
		"StructTreeRoot": "",
	} {
		var caben []string
		for _, h := range de {
			if cabeEn(h, padre) {
				caben = append(caben, string(h))
			}
		}
		orden := func(s []string) string { slices.Sort(s); return strings.Join(s, " ") }
		if hay, quiero := orden(caben), orden(strings.Fields(quiero)); hay != quiero {
			t.Errorf("en %s caben %s, y tenían que ser %s", padre, hay, quiero)
		}
	}
}

func TestEnQueSePuedeCambiarCadaTipo(t *testing.T) {
	for _, c := range []struct {
		de, a pdfName
		si    bool
	}{
		{"P", "H3", true},
		{"H", "Code", true},
		{"Figure", "Formula", true},
		{"TD", "TH", true},
		{"TH", "TD", true},
		{"TH", "P", false},
		{"TD", "Div", false},
		{"P", "TH", false},
		{"Table", "Div", false},
		{"Div", "Table", false},
	} {
		if sePuedeCambiar(c.de, c.a) != c.si {
			t.Errorf("de %s a %s: %v", c.de, c.a, !c.si)
		}
		if c.si && (!seCambia(c.de) || !seCambia(c.a)) {
			t.Errorf("%s y %s se pueden cambiar", c.de, c.a)
		}
	}
	for _, n := range []pdfName{"Table", "TR", "L", "LI", "Document", "Form"} {
		if seCambia(n) {
			t.Errorf("%s no se cambia", n)
		}
	}
}

// losDuenos son las entradas del /ParentTree, en su orden.
func losDuenos(d *PDFDoc) []pdfObj {
	var out []pdfObj
	d.recorrerArbol(d.arbolDeEtiquetas()["ParentTree"], "Nums", func(_, v pdfObj) { out = append(out, d.resolver(v)) })
	return out
}

func TestPonerYQuitarLoQueDiceUnElemento(t *testing.T) {
	d := conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /Figure /P ~1 /K 0 /Alt (Un gato) /Lang (en) >>",
		"<< /Type /StructElem /S /P /P ~1 /K 1 >>")
	idioma, nada, blanco := "fr-CA", "", " \n"
	nuevo := corregido(t, d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{
		{ID: "0.0", Alt: &blanco, Idioma: &nada},
		{ID: "0.1", Idioma: &idioma, Tipo: "P"},
	}})
	es := AccesibilidadPDF(nuevo).Elementos
	if _, hay := nuevo.estructura().porID("0.0").dict["Alt"]; hay || es[1].Alt != "" || es[1].Idioma != "" {
		t.Errorf("no se ha quitado: %+v", es[1])
	}
	if es[2].Idioma != idioma || es[2].Tipo != "P" {
		t.Errorf("el párrafo: %+v", es[2])
	}
	// Lo que no se toca no se vuelve a escribir.
	if bytes.Contains(nuevo.buf[len(d.buf):], []byte("\n10 0 obj")) || !bytes.Contains(nuevo.buf[len(d.buf):], []byte("\n12 0 obj")) {
		t.Error("no se ha escrito solo lo que cambia")
	}
}

func TestUnaCeldaQuePasaASerCabecera(t *testing.T) {
	tabla := func(t *testing.T, atributos string) *PDFDoc {
		return conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R >>",
			"<< /Type /StructElem /S /Table /P 9 0 R /K [~2 ~3] >>",
			"<< /Type /StructElem /S /TR /P ~1 /K ~4 >>",
			"<< /Type /StructElem /S /TR /P ~1 /K ~5 >>",
			"<< /Type /StructElem /S /TD /P ~2 /Pg 3 0 R /K 0 >>",
			"<< /Type /StructElem /S /TD /P ~3 /Pg 3 0 R /K 1 "+atributos+" >>",
			"<< /O /Table /ColSpan 2 >>")
	}
	deTabla := func(mas pdfDict) pdfDict {
		mas["O"] = pdfName("Table")
		return mas
	}
	otro := pdfDict{"O": pdfName("Layout"), "Width": int64(30)}
	for _, c := range []struct {
		nombre, atributos string
		quiero            pdfObj
	}{
		{"sin nada", "", deTabla(pdfDict{"Scope": pdfName("Row")})},
		{"con los suyos", "/A << /O /Table /RowSpan 2 >>", deTabla(pdfDict{"Scope": pdfName("Row"), "RowSpan": int64(2)})},
		{"con los suyos aparte", "/A ~6", deTabla(pdfDict{"Scope": pdfName("Row"), "ColSpan": int64(2)})},
		{"con otros", "/A << /O /Layout /Width 30 >>", pdfArray{otro, deTabla(pdfDict{"Scope": pdfName("Row")})}},
		{"con varios", "/A [<< /O /Layout /Width 30 >>]", pdfArray{otro, deTabla(pdfDict{"Scope": pdfName("Row")})}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := tabla(t, c.atributos)
			nuevo := corregido(t, d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.1.0", Tipo: "TH"}}})
			e := nuevo.estructura().porID("0.1.0")
			if hay := nuevo.resolver(e.dict["A"]); e.tipo != etCabecera || !reflect.DeepEqual(hay, c.quiero) {
				t.Errorf("queda %v, y tenía que ser %v", hay, c.quiero)
			}
			// El objeto de los atributos puede ser de más celdas.
			if hay, _ := nuevo.resolver(pdfRef{Num: 15}).(pdfDict); hay["Scope"] != nil {
				t.Error("se han cambiado los atributos que quizá usan otras")
			}
		})
	}
	// De cabecera a celda no hay nada que decir.
	nuevo := corregido(t, tabla(t, ""), CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.0.0", Tipo: "TH"}, {ID: "0.0.0", Tipo: "TD"}}})
	if e := nuevo.estructura().porID("0.0.0"); e.tipo != etCelda {
		t.Errorf("queda como %s", e.tipo)
	}
}

// Lo que cuelga de un elemento se vuelve a escribir igual aunque cambie de orden: marcas de la
// página, de otra página y de un formulario, y anotaciones.
func TestMoverConservaLoQueCuelga(t *testing.T) {
	form := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /StructParents 1 /Resources << /Font << /F1 5 0 R >> >>",
		[]byte("/P << /MCID 0 >> BDC BT /F1 10 Tf 50 600 Td (En el formulario) Tj ET EMC"))
	d := conEtiquetas(t, marcados("Uno", "Dos", "Tres")+"q /Fm Do Q", "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3 ~5] >>",
		"<< /Type /StructElem /S /P /P ~1 /K 0 >>",
		// Dice otra página que la de sus marcas, y lleva de todo.
		"<< /Type /StructElem /S /P /P ~1 /Pg 5 0 R /K [<< /Type /MCR /Pg 3 0 R /MCID 1 >> << /Type /MCR /Pg 3 0 R /Stm 13 0 R /MCID 0 >> ~6 << /Type /OBJR /Pg 3 0 R /Obj 16 0 R >> 7] >>",
		form,
		"<< /Type /StructElem /S /Sect /P ~1 >>",
		"<< /Type /StructElem /S /Span /P ~3 /Pg 3 0 R /K 2 >>",
		"<< /Type /Annot /Subtype /Link /Rect [0 0 10 10] >>")
	nuevo := corregido(t, d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{
		{ID: "0.1.0", Junto: "0.2", Donde: "dentro"}, // el Span sale del párrafo
		{ID: "0.0", Junto: "0.2", Donde: "dentro"},
	}})
	raiz := nuevo.estructura()
	de := func(id string) []hijoLeido { return slices.Clone(raiz.porID(id).hijos) }
	quiero := []hijoLeido{{pagina: 3, mcid: 1}, {pagina: 3, flujo: 13}, {pagina: 3, objeto: 16, mcid: -1}, {pagina: 5, mcid: 7}}
	if hay := de("0.0"); !slices.Equal(hay, quiero) {
		t.Errorf("el párrafo lleva\n%+v\ny tenía que ser\n%+v", hay, quiero)
	}
	if hay := comoSeLee(nuevo); hay != "P(Dos En el formulario) Sect(Span(Tres) P(Uno))" {
		t.Errorf("se lee %s", hay)
	}
	// Su página se la decía el documento, y la sección no la dice.
	if pg := raiz.porID("0.1.1").dict["Pg"]; pg != (pdfRef{Num: 3}) {
		t.Errorf("el que se mueve dice que está en la página %v", pg)
	}
	// Lo que es de su página se escribe corto, y lo demás, con la suya.
	k, _ := nuevo.resolver(raiz.porID("0.0").dict["K"]).(pdfArray)
	if len(k) != 4 || k[3] != int64(7) {
		t.Errorf("los hijos quedan %v", k)
	}
	if k := raiz.porID("0.1").dict["K"]; !reflect.DeepEqual(k, pdfArray{pdfRef{Num: 15}, pdfRef{Num: 11}}) {
		t.Errorf("la sección lleva %v", k)
	}
}

func TestSacarElUltimoSeLlevaAlQueLoLlevaba(t *testing.T) {
	doc := func(t *testing.T, tipo string) *PDFDoc {
		return conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R >>",
			"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~5] >>",
			"<< /Type /StructElem /S /"+tipo+" /P ~1 /K ~3 >>",
			"<< /Type /StructElem /S /Div /P ~2 /K ~4 >>",
			"<< /Type /StructElem /S /Figure /P ~3 /K 0 >>",
			"<< /Type /StructElem /S /P /P ~1 /K 1 >>")
	}
	for _, tipo := range []string{"P", "Sect", "Art", "Part"} {
		d := corregido(t, doc(t, tipo), CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.0.0.0", Adorno: true}}})
		if hay := comoSeLee(d); hay != "P(Dos)" {
			t.Errorf("dentro de %s se lee %s, y tenía que ser P(Dos)", tipo, hay)
		}
	}
	// Lo que se quita de un sitio en el que queda algo no se lleva nada más.
	d := corregido(t, conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Div /P 9 0 R /Pg 3 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /P /P ~1 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K 1 >>"), CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.0", Adorno: true}}})
	if hay := comoSeLee(d); hay != "Div(P(Dos))" {
		t.Errorf("se lee %s", hay)
	}
	// Quitar el último elemento de una lista (L > LI > LBody) poda hasta el /Document.
	lista := conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~5] >>",
		"<< /Type /StructElem /S /L /P ~1 /K ~3 >>",
		"<< /Type /StructElem /S /LI /P ~2 /K ~4 >>",
		"<< /Type /StructElem /S /LBody /P ~3 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K 1 >>")
	if hay := comoSeLee(corregido(t, lista, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.0.0.0", Adorno: true}}})); hay != "P(Dos)" {
		t.Errorf("al vaciar la lista queda %s, quería P(Dos)", hay)
	}
	// Si en la misma tanda se saca el único hijo de un Sect y se mete otro dentro, el Sect sigue.
	dos := conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~4] >>",
		"<< /Type /StructElem /S /Sect /P ~1 /K ~3 >>",
		"<< /Type /StructElem /S /P /P ~2 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K 1 >>")
	movido := corregido(t, dos, CambiosDeEtiquetas{Elementos: []CambioDeElemento{
		{ID: "0.0.0", Junto: "0.1", Donde: "detras"},
		{ID: "0.1", Junto: "0.0", Donde: "dentro"},
	}})
	if hay := comoSeLee(movido); hay != "Sect(P(Dos)) P(Uno)" {
		t.Errorf("al reutilizar el Sect en la misma tanda queda %s", hay)
	}
	// Lo que cuelga de la raíz también se puede quitar, si no es el documento.
	suelto := func(tipo string) *PDFDoc {
		return conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K [10 0 R 11 0 R] >>",
			"<< /Type /StructElem /S /"+tipo+" /P 9 0 R /Pg 3 0 R /K 0 >>",
			"<< /Type /StructElem /S /P /P 9 0 R /Pg 3 0 R /K 1 >>")
	}
	uno := CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0", Adorno: true}}}
	if hay := comoSeLee(corregido(t, suelto("P"), uno)); hay != "P(Dos)" {
		t.Errorf("se lee %s", hay)
	}
	if _, err := CambiarEtiquetasPDF(suelto("Document"), uno); !errors.Is(err, errTipoDeElemento) {
		t.Errorf("quitar el documento dice %v", err)
	}
}

func TestElArbolDentroDelCatalogo(t *testing.T) {
	d := hojaCon(t, "/Lang (es) /StructTreeRoot << /Type /StructTreeRoot /K [9 0 R 10 0 R] /ParentTree << /Nums [0 [9 0 R 10 0 R]] >> >>",
		marcados("Uno", "Dos"), "", "/StructParents 0",
		"<< /Type /StructElem /S /P /Pg 3 0 R /K 0 >>",
		"<< /Type /StructElem /S /P /Pg 3 0 R /K 1 >>")
	idioma := "en"
	nuevo := corregido(t, d, CambiosDeEtiquetas{Idioma: &idioma, Elementos: []CambioDeElemento{{ID: "0", Adorno: true}}})
	if hay := comoSeLee(nuevo); hay != "P(Dos)" {
		t.Errorf("se lee %s", hay)
	}
	if hay := AccesibilidadPDF(nuevo).Idioma; hay != idioma {
		t.Errorf("el idioma queda %q", hay)
	}
	if hay := losDuenos(nuevo); !reflect.DeepEqual(hay, []pdfObj{pdfArray{pdfNull{}, pdfRef{Num: 10}}}) {
		t.Errorf("los dueños son %v", hay)
	}
	// Sin nada más que cambiar en el catálogo, también.
	nuevo = corregido(t, d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0", Junto: "1", Donde: "detras"}}})
	if hay := comoSeLee(nuevo); hay != "P(Dos) P(Uno)" || AccesibilidadPDF(nuevo).Idioma != "es" {
		t.Errorf("se lee %s", hay)
	}
}

// En el /ParentTree solo se quitan las marcas de lo que ya no se lee: las de la misma cifra en
// otra página y los objetos sueltos se quedan.
func TestSoloSePierdeElDuenoDelAdorno(t *testing.T) {
	form := func(texto string, clave int) string {
		return flujoPDF(fmt.Sprintf("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /StructParents %d /Resources << /Font << /F1 5 0 R >> >>", clave),
			[]byte("/P << /MCID 0 >> BDC BT /F1 10 Tf 50 600 Td ("+texto+") Tj ET EMC"))
	}
	elementos := []string{
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /P /P ~1 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K [<< /Type /MCR /Stm 13 0 R /MCID 0 >>] >>",
		form("Dos", 4),
		"<< /Limits [3 5] /Nums [3 ~2 4 [~3] 5 [~2]] >>",
	}
	d := conEtiquetas(t, marcados("Uno")+"q /Fm Do Q", "<< /Type /StructTreeRoot /K 10 0 R /ParentTree << /Kids [<< /Limits [0 0] /Nums [0 [11 0 R 12 0 R]] >> 14 0 R] >> >>", elementos...)
	uno, dos, nada := pdfRef{Num: 11}, pdfRef{Num: 12}, pdfNull{}
	antes := losDuenos(d)
	for _, c := range []struct {
		id     string
		quiero []pdfObj
	}{
		{"0.0", []pdfObj{pdfArray{nada, dos}, antes[1], pdfArray{dos}, pdfArray{uno}}},
		{"0.1", []pdfObj{pdfArray{uno, dos}, antes[1], pdfArray{nada}, pdfArray{uno}}},
	} {
		nuevo := corregido(t, d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: c.id, Adorno: true}}})
		hay := losDuenos(nuevo)
		if len(hay) != 4 || !reflect.DeepEqual([]pdfObj{hay[0], hay[2], hay[3]}, []pdfObj{c.quiero[0], c.quiero[2], c.quiero[3]}) {
			t.Errorf("sin %s los dueños son\n%v\ny tenían que ser\n%v", c.id, hay, c.quiero)
		}
		if x, _ := hay[1].(pdfDict); x["S"] != pdfName("P") {
			t.Errorf("se ha perdido el dueño de un objeto: %v", hay[1])
		}
	}
	// Una marca que el árbol no llega a decir de quién es, y un árbol que da vueltas.
	corto := conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R /ParentTree 13 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /P /P ~1 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K 1 >>",
		"<< /Kids [13 0 R << /Limits [0 0] /Nums [0 [~2]] >>] >>")
	if hay := comoSeLee(corregido(t, corto, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.1", Adorno: true}}})); hay != "P(Uno)" {
		t.Errorf("se lee %s", hay)
	}
	// El árbol en su propio objeto no obliga a tocar la raíz.
	aparte := conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R /ParentTree 14 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /P /P ~1 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K 1 >>",
		"null",
		"<< /Kids [16 0 R] >>", "null",
		"<< /Limits [0 0] /Nums [0 [~2 ~3]] >>")
	nuevo := corregido(t, aparte, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.1", Adorno: true}}})
	if hay := losDuenos(nuevo); !reflect.DeepEqual(hay, []pdfObj{pdfArray{uno, nada}}) {
		t.Errorf("en su objeto, los dueños son %v", hay)
	}
	if nuevo := nuevo.buf[len(aparte.buf):]; bytes.Contains(nuevo, []byte("\n14 0 obj")) || !bytes.Contains(nuevo, []byte("\n16 0 obj")) {
		t.Error("se escribe otra vez un nodo que no cambia")
	}
	if hoja, _ := nuevo.resolver(pdfRef{Num: 16}).(pdfDict); len(hoja) != 2 {
		t.Errorf("la hoja del árbol queda %v", hoja)
	}
}

// Un formulario comprimido sale comprimido una vez, y con lo demás de su diccionario.
func TestElFormularioDelAdornoSeSigueLeyendo(t *testing.T) {
	claro := []byte("/P << /MCID 0 >> BDC BT /F1 10 Tf 50 600 Td (Dos) Tj ET EMC /P <</MCID 1>> BDC BT /F1 10 Tf 50 500 Td (Tres) Tj ET EMC")
	d := conEtiquetas(t, marcados("Uno")+"q /Fm Do Q", "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3 ~5] >>",
		"<< /Type /StructElem /S /P /P ~1 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K [<< /Type /MCR /Stm 13 0 R /MCID 0 >>] >>",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /Filter [/ASCIIHexDecode /FlateDecode] /DecodeParms [null << /Predictor 1 >>] /Resources << /Font << /F1 5 0 R >> >>",
			fmt.Appendf(nil, "%x>", comprimirFlate(claro))),
		"<< /Type /StructElem /S /P /P ~1 /K [<< /Type /MCR /Stm 13 0 R /MCID 1 >>] >>")
	nuevo := corregido(t, d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.1", Adorno: true}}})
	st, _ := nuevo.resolver(pdfRef{Num: 13}).(*pdfStream)
	if st == nil || st.Dict["Filter"] != pdfName("FlateDecode") || st.Dict["DecodeParms"] != nil || st.Dict["BBox"] == nil {
		t.Fatalf("el formulario: %+v", st)
	}
	datos, err := nuevo.datosDeFlujo(st)
	if quiero := bytes.Replace(claro, []byte("/P << /MCID 0 >> BDC"), []byte("/Artifact BMC"), 1); err != nil || !bytes.Equal(datos, quiero) {
		t.Errorf("queda\n%s\ny tenía que ser\n%s (%v)", datos, quiero, err)
	}
	if hay := comoSeLee(nuevo); hay != "P(Uno) P(Tres)" {
		t.Errorf("se lee %s", hay)
	}
}

func TestElTituloEnBlancoNoSePone(t *testing.T) {
	d := conEtiquetas(t, marcados("Uno"), "<< /Type /StructTreeRoot /K 10 0 R >>", "<< /Type /StructElem /S /P /P 9 0 R /Pg 3 0 R /K 0 >>")
	blanco := "  "
	nuevo := corregido(t, d, CambiosDeEtiquetas{Titulo: &blanco})
	if nuevo.catalogo()["ViewerPreferences"] != nil {
		t.Error("dice que enseñe un título que no hay")
	}
	if nuevo.catalogo()["Lang"] == nil {
		t.Error("se ha perdido el idioma, que no se tocaba")
	}
	titulo := "Informe"
	nuevo = corregido(t, d, CambiosDeEtiquetas{Titulo: &titulo})
	if vista, _ := nuevo.resolver(nuevo.catalogo()["ViewerPreferences"]).(pdfDict); vista["DisplayDocTitle"] != true || nuevo.catalogo()["Lang"] == nil {
		t.Errorf("las preferencias: %v", vista)
	}
}

func TestLasEtiquetasDeUnDocumentoFirmado(t *testing.T) {
	firmar := func(t *testing.T, d *PDFDoc) []byte {
		t.Helper()
		certPEM, clavePEM := identidadDePrueba(t)
		out, err := FirmarIncrementalPDF(d, OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	conEllas := firmar(t, conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /P /P ~1 /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /K 1 >>"))
	sinEllas := firmar(t, hojaDeTexto(t, refluParrafo(700), "", ""))
	idioma := "es"
	for nombre, c := range map[string]struct {
		doc   []byte
		hacer func(*PDFDoc) ([]byte, error)
	}{
		"etiquetarlo": {sinEllas, func(d *PDFDoc) ([]byte, error) { return EtiquetarPDF(d, OpcionesDeEtiquetado{}) }},
		"cambiar el tipo": {conEllas, func(d *PDFDoc) ([]byte, error) {
			return CambiarEtiquetasPDF(d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.0", Tipo: "H1"}}})
		}},
		"cambiar el idioma": {conEllas, func(d *PDFDoc) ([]byte, error) { return CambiarEtiquetasPDF(d, CambiosDeEtiquetas{Idioma: &idioma}) }},
	} {
		if _, err := c.hacer(reabrir(t, c.doc)); !errors.Is(err, ErrInvalidaFirmas) {
			t.Errorf("%s dice %v, y tenía que preguntar", nombre, err)
		}
		d := reabrir(t, c.doc)
		d.PermitirInvalidarFirmas()
		if out, err := c.hacer(d); err != nil || reabrir(t, out).estructura() == nil {
			t.Errorf("%s con permiso: %v", nombre, err)
		}
	}
}
