// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// conEtiquetas es una página con ese contenido y esos elementos, que empiezan en el objeto 10
// y cuelgan de un /Document. En ellos «~N» es el objeto del elemento N, el primero el 1.
func conEtiquetas(t *testing.T, contenido, raiz string, elementos ...string) *PDFDoc {
	t.Helper()
	for i, e := range elementos {
		for n := range len(elementos) {
			e = strings.ReplaceAll(e, fmt.Sprintf("~%d", n+1), fmt.Sprintf("%d 0 R", 10+n))
		}
		elementos[i] = e
	}
	return hojaCon(t, "/StructTreeRoot 9 0 R /Lang (es)", contenido, "/XObject << /Fm 13 0 R >>", "/StructParents 0 /Tabs /S", append([]string{raiz}, elementos...)...)
}

// marcados escribe un renglón por marca, con su número.
func marcados(textos ...string) string {
	var b strings.Builder
	for i, s := range textos {
		fmt.Fprintf(&b, "/P << /MCID %d >> BDC %sEMC\n", i, lineas("F1", 10, 50, 700-30*float64(i), 12, s))
	}
	return b.String()
}

// problemasDe son los códigos, con el elemento o la página si los tienen.
func problemasDe(d *PDFDoc) []string {
	hay := AccesibilidadPDF(d).Problemas
	out := make([]string, 0, len(hay))
	for _, p := range hay {
		s := p.Codigo
		if p.Elemento != "" {
			s += "@" + p.Elemento
		} else if p.Pagina >= 0 {
			s += fmt.Sprintf("#%d", p.Pagina+1)
		}
		if p.Detalle != "" {
			s += "=" + p.Detalle
		}
		out = append(out, s)
	}
	return out
}

// losProblemas son todos menos el título, que esos documentos no tienen; no dice lo que esos documentos no tienen y no viene al caso.
func losProblemas(d *PDFDoc) string {
	return strings.Join(slices.DeleteFunc(problemasDe(d), func(s string) bool { return s == accSinTitulo }), " ")
}

func TestLoQueFaltaEnUnDocumento(t *testing.T) {
	raiz := "<< /Type /StructTreeRoot /K [~1] /RoleMap << /Titular /H1 /Apartado /H3 >> >>"
	raiz = strings.ReplaceAll(raiz, "~1", "10 0 R")
	hijo := func(tipo, resto string) string {
		return "<< /Type /StructElem /S /" + tipo + " /P ~1 /Pg 3 0 R " + resto + " >>"
	}
	documento := func(k string) string { return "<< /Type /StructElem /S /Document /P 9 0 R /K [" + k + "] >>" }
	for _, c := range []struct {
		nombre, contenido string
		elementos         []string
		quiero            string
	}{
		{"todo bien", marcados("Un titulo", "Un parrafo"), []string{documento("~2 ~3"), hijo("Titular", "/K 0"), hijo("P", "/K 1")}, ""},
		{"algo sin marcar", marcados("Uno") + lineas("F1", 10, 50, 600, 12, "Suelto"), []string{documento("~2"), hijo("P", "/K 0")}, "contenidoSinEtiquetar#1=1"},
		{"una marca sin dueño", marcados("Uno", "Dos"), []string{documento("~2"), hijo("P", "/K 0")}, "contenidoSinEtiquetar#1=1"},
		{"un adorno no cuenta", marcados("Uno") + "/Artifact BMC " + lineas("F1", 10, 50, 600, 12, "Suelto") + "EMC", []string{documento("~2"), hijo("P", "/K 0")}, ""},
		{"imagen sin texto", marcados("Uno"), []string{documento("~2"), hijo("Figure", "/K 0")}, "imagenSinAlternativo@0.0"},
		{"imagen con él", marcados("Uno"), []string{documento("~2"), hijo("Figure", "/K 0 /Alt (Un gato)")}, ""},
		{"imagen que ya es texto", marcados("Uno"), []string{documento("~2"), hijo("Figure", "/K 0 /ActualText (W)")}, ""},
		{"títulos seguidos", marcados("a", "b", "c", "d"), []string{documento("~2 ~3 ~4 ~5"), hijo("H1", "/K 0"), hijo("H2", "/K 1"), hijo("H1", "/K 2"), hijo("H2", "/K 3")}, ""},
		{"título saltado", marcados("a", "b"), []string{documento("~2 ~3"), hijo("H1", "/K 0"), hijo("Apartado", "/K 1")}, "tituloSaltado@0.1=H3"},
		{"empieza en el segundo nivel", marcados("a"), []string{documento("~2"), hijo("H2", "/K 0")}, "tituloSaltado@0.0=H2"},
		{"celda suelta", marcados("a"), []string{documento("~2"), hijo("TD", "/K 0")}, "tablaMalFormada@0.0"},
		{"fila suelta", marcados("a"), []string{documento("~2"), hijo("TR", "/K ~3"), hijo("TH", "/K 0")}, "tablaMalFormada@0.0"},
		{"elemento de lista suelto", marcados("a"), []string{documento("~2"), hijo("LI", "/K 0")}, "listaMalFormada@0.0"},
		{"cuerpo suelto", marcados("a"), []string{documento("~2"), hijo("LBody", "/K 0")}, "listaMalFormada@0.0"},
		{"tabla sin cabecera", marcados("a", "b"), []string{documento("~2"), hijo("Table", "/K ~3"), hijo("TR", "/K [~4 ~5]"), hijo("TD", "/K 0"), hijo("TD", "/K 1")}, "tablaSinCabecera@0.0"},
		{"tabla coja", marcados("a", "b", "c"), []string{documento("~2"), hijo("Table", "/K [~3 ~4]"), hijo("TR", "/K [~5 ~6]"), hijo("TR", "/K ~7"), hijo("TH", "/K 0"), hijo("TH", "/K 1"), hijo("TD", "/K 2")}, "tablaIrregular@0.0"},
		{"celda de dos columnas", marcados("a", "b", "c"), []string{
			documento("~2"), hijo("Table", "/K [~3 ~4]"), hijo("THead", "/K ~8"), hijo("TBody", "/K ~9"), hijo("TH", "/K 0"), hijo("TH", "/K 1"),
			hijo("TD", "/K 2 /A [<< /O /Layout >> << /O /Table /ColSpan 2 >>]"), hijo("TR", "/K [~5 ~6]"), hijo("TR", "/K ~7"),
		}, ""},
		{"celda de dos filas", marcados("a", "b", "c"), []string{documento("~2"), hijo("Table", "/K [~3 ~4]"), hijo("TR", "/K [~5 ~6]"), hijo("TR", "/K ~7"), hijo("TH", "/K 0 /A << /O /Table /RowSpan 2 >>"), hijo("TH", "/K 1"), hijo("TD", "/K 2")}, ""},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := losProblemas(conEtiquetas(t, c.contenido, raiz, c.elementos...)); hay != c.quiero {
				t.Errorf("dice «%s», no «%s»", hay, c.quiero)
			}
		})
	}
}

func TestLoQueFaltaEnUnoSinEtiquetar(t *testing.T) {
	d := hojaDeTexto(t, lineas("F1", 10, 50, 700, 12, "Hola."), "", "")
	if hay := strings.Join(problemasDe(d), " "); hay != "sinEstructura sinIdioma sinTitulo" {
		t.Errorf("dice %s", hay)
	}
	// Una hoja escaneada no tiene nada que leer; una foto suelta en una hoja en blanco, tampoco,
	// pero no es la hoja.
	for tam, quiero := range map[string]bool{"600 0 0 800": true, "60 0 0 80": false} {
		d := hojaDeTexto(t, "q "+tam+" 0 0 cm /Im Do Q", "/XObject << /Im 9 0 R >>", "", unPixel())
		if hay := slices.Contains(problemasDe(d), "paginaSinTexto#1"); hay != quiero {
			t.Errorf("%s: dice que está escaneada: %v", tam, hay)
		}
	}
	// Una letra que no se sabe cuál es.
	d = hojaDeTexto(t, "BT /F5 10 Tf 50 700 Td (\001\002) Tj ET", "", "", "<< /Type /Font /Subtype /Type1 /BaseFont /ABCDEF+Rara /Encoding << /Differences [1 /g12 /g13] >> >>")
	if hay := problemasDe(d); !slices.Contains(hay, "textoIlegible#1=2") {
		t.Errorf("no dice que no se lee: %v", hay)
	}
}

func TestLoQueDiceCadaElemento(t *testing.T) {
	contenido := "/P << /MCID 0 >> BDC BT /F1 10 Tf 50 700 Td (Una) Tj 40 0 Td (palabra) Tj -40 -12 Td (y otra) Tj ET EMC\n" +
		"/Figure << /MCID 1 >> BDC 100 500 50 40 re f BT /F1 10 Tf 105 510 Td (dentro) Tj ET EMC\n"
	d := conEtiquetas(t, contenido, "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /K [~2 ~3 ~4] >>",
		"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K 0 /Lang (en-GB) >>",
		"<< /Type /StructElem /S /Figure /P ~1 /Pg 3 0 R /K 1 /Alt (Un recuadro) >>",
		"<< /Type /StructElem /S /Table /P ~1 >>")
	es := AccesibilidadPDF(d).Elementos
	if len(es) != 4 {
		t.Fatalf("hay %d elementos: %+v", len(es), es)
	}
	if e := es[1]; e.Texto != "Una palabra y otra" || e.Idioma != "en-GB" || e.Pagina != 0 || e.Fijo || e.ID != "0.0" || !casiCaja(e.Caja, [4]float64{50, 685.9, 122.8, 709.1}, 2) {
		t.Errorf("el párrafo: %+v", e)
	}
	if e := es[2]; e.Alt != "Un recuadro" || e.Tipo != "Figure" || e.Caja[0] < 104 {
		t.Errorf("la imagen: %+v", e)
	}
	if e := es[3]; e.Pagina != -1 || e.Caja != [4]float64{} || !e.Fijo {
		t.Errorf("la tabla vacía: %+v", e)
	}
	if e := es[0]; e.Pagina != 0 || e.Texto != "" || !e.Fijo || e.Prof != 0 {
		t.Errorf("el documento: %+v", e)
	}
}

// corregido aplica los cambios y abre lo que sale, que se tiene que ver igual.
func corregido(t *testing.T, d *PDFDoc, c CambiosDeEtiquetas) *PDFDoc {
	t.Helper()
	out, err := CambiarEtiquetasPDF(d, c)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, d.buf) {
		t.Error("no va anexado")
	}
	nuevo := reabrir(t, out)
	mismaPintura(t, d, nuevo)
	return nuevo
}

func TestCorregirLasEtiquetas(t *testing.T) {
	const raiz = "<< /Type /StructTreeRoot /K 10 0 R /ParentTree 16 0 R >>"
	doc := func(t *testing.T) *PDFDoc {
		return conEtiquetas(t, marcados("Uno", "Dos", "Tres", "Cuatro"), raiz,
			"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3 ~4 << /Type /StructElem /S /P /P ~1 /K 3 /ID (cuarto) >>] >>",
			"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K 0 >>",
			"<< /Type /StructElem /S /Sect /P ~1 /K ~5 >>",
			"<< /Type /StructElem /S /Figure /P ~1 /K [2] >>",
			"<< /Type /StructElem /S /P /P ~3 /Pg 3 0 R /K [<< /Type /MCR /MCID 1 >>] >>",
			"<< /Type /StructElem /S /P >>",
			"<< /Nums [0 [~2 ~5 ~4 ~1]] >>")
	}
	texto := func(s string) *string { return &s }
	const antes = "P(Uno) Sect(P(Dos)) Figure(Tres) P(Cuatro)"
	if hay := comoSeLee(doc(t)); hay != antes {
		t.Fatalf("se lee %s", hay)
	}
	for _, c := range []struct {
		nombre  string
		cambios []CambioDeElemento
		quiero  string
	}{
		{"el texto de una imagen", []CambioDeElemento{{ID: "0.2", Alt: texto(" Un ñandú ")}}, "P(Uno) Sect(P(Dos)) Figure(Tres«Un ñandú») P(Cuatro)"},
		{"el tipo", []CambioDeElemento{{ID: "0.0", Tipo: "H1"}, {ID: "0.1.0", Tipo: "H2"}}, "H1(Uno) Sect(H2(Dos)) Figure(Tres) P(Cuatro)"},
		{"uno que no tiene objeto propio", []CambioDeElemento{{ID: "0.3", Tipo: "BlockQuote"}}, "P(Uno) Sect(P(Dos)) Figure(Tres) BlockQuote(Cuatro)"},
		{"delante", []CambioDeElemento{{ID: "0.3", Junto: "0.0", Donde: "delante"}}, "P(Cuatro) P(Uno) Sect(P(Dos)) Figure(Tres)"},
		{"detrás", []CambioDeElemento{{ID: "0.0", Junto: "0.2", Donde: "detras"}}, "Sect(P(Dos)) Figure(Tres) P(Uno) P(Cuatro)"},
		{"dentro", []CambioDeElemento{{ID: "0.2", Junto: "0.1", Donde: "dentro"}}, "P(Uno) Sect(P(Dos) Figure(Tres)) P(Cuatro)"},
		{"fuera", []CambioDeElemento{{ID: "0.1.0", Junto: "0.3", Donde: "detras"}}, "P(Uno) Figure(Tres) P(Cuatro) P(Dos)"},
		{"los ID son los de antes", []CambioDeElemento{{ID: "0.0", Junto: "0.3", Donde: "detras"}, {ID: "0.1.0", Tipo: "H1"}, {ID: "0.0", Tipo: "H2"}}, "Sect(H1(Dos)) Figure(Tres) P(Cuatro) H2(Uno)"},
		{"un adorno", []CambioDeElemento{{ID: "0.0", Adorno: true}}, "Sect(P(Dos)) Figure(Tres) P(Cuatro)"},
		{"un adorno dentro de otro", []CambioDeElemento{{ID: "0.1.0", Adorno: true}}, "P(Uno) Figure(Tres) P(Cuatro)"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := corregido(t, doc(t), CambiosDeEtiquetas{Elementos: c.cambios})
			if hay := comoSeLee(d); hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
			if hay := losProblemas(d); strings.Contains(hay, accSinMarcar) {
				t.Errorf("queda algo sin marcar: %s", hay)
			}
			cuelganDeQuienLosLleva(t, d)
		})
	}
}

// cuelganDeQuienLosLleva mira que el /P de cada elemento sea el que lo tiene en su /K.
func cuelganDeQuienLosLleva(t *testing.T, d *PDFDoc) {
	t.Helper()
	d.estructura().recorrer(func(e *elementoLeido) {
		if e.padre == nil || e.padre.num == 0 || e.num == 0 {
			return
		}
		if p, _ := e.dict["P"].(pdfRef); p.Num != e.padre.num {
			t.Errorf("%s dice que cuelga del %d, y cuelga del %d", e.tipo, p.Num, e.padre.num)
		}
	})
}

func TestUnAdornoDejaDeEstarEnElArbol(t *testing.T) {
	for nombre, arbol := range map[string][2]string{
		"directo":  {"<< /Nums [0 [~2 ~3]] >>", ""},
		"aparte":   {"<< /Nums [0 15 0 R] >>", "[~2 ~3]"},
		"en hojas": {"<< /Kids [<< /Nums [0 15 0 R] /Limits [0 0] >>] >>", "[~2 ~3]"},
	} {
		t.Run(nombre, func(t *testing.T) {
			elementos := []string{
				"<< /Type /StructElem /S /Document /P 9 0 R /K [~2 ~3] >>",
				"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K 0 >>",
				"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K 1 >>",
				"<< /Type /StructElem /S /P >>",
				"<< /Type /StructElem /S /P >>",
			}
			if arbol[1] != "" {
				elementos[4+1-1+0] = arbol[1]
			}
			d := conEtiquetas(t, marcados("Uno", "Dos"), "<< /Type /StructTreeRoot /K 10 0 R /ParentTree "+strings.NewReplacer("~2", "11 0 R", "~3", "12 0 R", "15 0 R", "14 0 R").Replace(arbol[0])+" >>", elementos...)
			nuevo := corregido(t, d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.0", Adorno: true}}})
			var suyos pdfArray
			nuevo.recorrerArbol(nuevo.arbolDeEtiquetas()["ParentTree"], "Nums", func(_, v pdfObj) { suyos, _ = nuevo.resolver(v).(pdfArray) })
			if len(suyos) != 2 || suyos[0] != (pdfNull{}) || suyos[1] != (pdfRef{Num: 12}) {
				t.Errorf("los dueños son %v", suyos)
			}
			p, _ := nuevo.Pagina(0)
			contenido, _ := nuevo.contenidoDePagina(p)
			if bytes.Count(contenido, []byte("/Artifact BMC")) != 1 || bytes.Count(contenido, []byte("MCID")) != 1 {
				t.Errorf("el contenido:\n%s", contenido)
			}
		})
	}
}

func TestUnAdornoDeUnFormulario(t *testing.T) {
	d := conEtiquetas(t, marcados("Uno")+"q /Fm Do Q", "<< /Type /StructTreeRoot /K 10 0 R >>",
		"<< /Type /StructElem /S /Document /P 9 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K 0 >>",
		"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K [<< /Type /MCR /Stm 13 0 R /MCID 0 >> << /Type /MCR /Stm 13 0 R /MCID 1 >>] >>",
		flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 600 800] /StructParents 1 /Resources << /Font << /F1 5 0 R >> >>",
			[]byte("/P << /MCID 0 >> BDC BT /F1 10 Tf 50 600 Td (Dos) Tj ET EMC /P << /MCID 1 >> BDC BT /F1 10 Tf 50 500 Td (Tres) Tj ET EMC")))
	if hay := comoSeLee(d); hay != "P(Uno) P(Dos Tres)" {
		t.Fatalf("se lee %s", hay)
	}
	out, err := CambiarEtiquetasPDF(d, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.1", Adorno: true}}})
	if err != nil {
		t.Fatal(err)
	}
	st, _ := reabrir(t, out).resolver(pdfRef{Num: 13}).(*pdfStream)
	if st == nil {
		t.Fatal("no se ha escrito el formulario")
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil || bytes.Count(datos, []byte("/Artifact BMC")) != 2 || bytes.Contains(datos, []byte("MCID")) {
		t.Errorf("el formulario: %v\n%s", err, datos)
	}
}

func TestLoQueNoSePuedeCorregir(t *testing.T) {
	const raiz = "<< /Type /StructTreeRoot /K 10 0 R >>"
	doc := func() *PDFDoc {
		return conEtiquetas(t, marcados("Uno", "Dos", "Tres"), raiz,
			"<< /Type /StructElem /S /Document /P 9 0 R /Pg 3 0 R /K [~2 ~3 ~6] >>",
			"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K 0 >>",
			"<< /Type /StructElem /S /Table /P ~1 /K [~4 << /Type /StructElem /S /TR /P ~3 /K << /Type /StructElem /S /TH >> >>] >>",
			"<< /Type /StructElem /S /TR /P ~3 /K ~5 >>",
			"<< /Type /StructElem /S /TD /P ~4 /Pg 3 0 R /K 1 >>",
			"<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K [2 << /Type /OBJR /Obj 4 0 R >>] >>")
	}
	largo := strings.Repeat("ж", maxLargoAlternativo+1)
	if _, err := CambiarEtiquetasPDF(doc(), CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.0", Alt: new(largo[2:])}}}); err != nil {
		t.Errorf("%d letras caben: %v", maxLargoAlternativo, err)
	}
	for i, x := range AccesibilidadPDF(doc()).Elementos {
		if quiero := x.ID == "0" || x.ID == "0.2"; x.Interactivo != quiero {
			t.Errorf("el elemento %d, %s, lleva un campo: %v", i, x.ID, x.Interactivo)
		}
	}
	mal := "no es un idioma"
	for _, c := range []struct {
		nombre string
		cambio CambioDeElemento
		quiero error
	}{
		{"no existe", CambioDeElemento{ID: "0.7", Tipo: "P"}, errElementoPerdido},
		{"no es un ID", CambioDeElemento{ID: "0.x"}, errElementoPerdido},
		{"negativo", CambioDeElemento{ID: "0.-1"}, errElementoPerdido},
		{"no existe al lado", CambioDeElemento{ID: "0.0", Junto: "3", Donde: "delante"}, errElementoPerdido},
		{"un párrafo no es una celda", CambioDeElemento{ID: "0.0", Tipo: "TD"}, errTipoDeElemento},
		{"una tabla no es un párrafo", CambioDeElemento{ID: "0.1", Tipo: "P"}, errTipoDeElemento},
		{"un tipo que no existe", CambioDeElemento{ID: "0.0", Tipo: "Titular"}, errTipoDeElemento},
		{"dentro de sí mismo", CambioDeElemento{ID: "0.1", Junto: "0.1.0.0", Donde: "dentro"}, errSitioDeElemento},
		{"una celda fuera de su tabla", CambioDeElemento{ID: "0.1.0.0", Junto: "0.0", Donde: "detras"}, errSitioDeElemento},
		{"una celda en otra fila", CambioDeElemento{ID: "0.1.0.0", Junto: "0.1.1.0", Donde: "detras"}, errSitioDeElemento},
		{"al lado de sí mismo", CambioDeElemento{ID: "0.0", Junto: "0.0", Donde: "detras"}, errSitioDeElemento},
		{"un párrafo suelto en una tabla", CambioDeElemento{ID: "0.0", Junto: "0.1.0", Donde: "delante"}, errSitioDeElemento},
		{"un párrafo en otro", CambioDeElemento{ID: "0.0", Junto: "0.2", Donde: "dentro"}, errSitioDeElemento},
		{"no se sabe dónde", CambioDeElemento{ID: "0.0", Junto: "0.1", Donde: "encima"}, errSitioDeElemento},
		{"al lado de la raíz", CambioDeElemento{ID: "0.0", Junto: "0", Donde: "detras"}, errSitioDeElemento},
		{"un campo no es un adorno", CambioDeElemento{ID: "0.2", Adorno: true}, errAdornoConCampos},
		{"una celda no es un adorno", CambioDeElemento{ID: "0.1.0.0", Adorno: true}, errTipoDeElemento},
		{"una cabecera, tampoco", CambioDeElemento{ID: "0.1.1.0", Adorno: true}, errTipoDeElemento},
		{"el documento, tampoco", CambioDeElemento{ID: "0", Adorno: true}, errTipoDeElemento},
		{"demasiado largo", CambioDeElemento{ID: "0.0", Alt: &largo}, errAlternativoLargo},
		{"idioma", CambioDeElemento{ID: "0.0", Idioma: &mal}, nil},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := CambiarEtiquetasPDF(doc(), CambiosDeEtiquetas{Elementos: []CambioDeElemento{c.cambio}})
			if err == nil || c.quiero != nil && !errors.Is(err, c.quiero) {
				t.Errorf("dice %v, no %v", err, c.quiero)
			}
		})
	}
	sin := hojaDeTexto(t, lineas("F1", 10, 50, 700, 12, "Hola."), "", "")
	if _, err := CambiarEtiquetasPDF(sin, CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0"}}}); !errors.Is(err, errSinEtiquetas) {
		t.Errorf("sin etiquetas dice %v", err)
	}
	// Una celda que pasa a ser cabecera dice de qué.
	nuevo := corregido(t, doc(), CambiosDeEtiquetas{Elementos: []CambioDeElemento{{ID: "0.1.0.0", Tipo: "TH"}}})
	if a := atributosDelTipo(nuevo, etCabecera); len(a) != 2 || a[0]["Scope"] != pdfName("Column") {
		t.Errorf("la cabecera: %v", a)
	}
}

func TestPonerElTituloYElIdioma(t *testing.T) {
	d := hojaDeTexto(t, lineas("F1", 10, 50, 700, 12, "Hola."), "", "")
	titulo, idioma := "Informe", "pt-BR"
	nuevo := corregido(t, d, CambiosDeEtiquetas{Titulo: &titulo, Idioma: &idioma})
	informe := AccesibilidadPDF(nuevo)
	if informe.Titulo != titulo || informe.Idioma != idioma || strings.Join(problemasDe(nuevo), " ") != accSinEtiquetas {
		t.Errorf("queda %+v", informe)
	}
	nada := ""
	if nuevo = corregido(t, nuevo, CambiosDeEtiquetas{Idioma: &nada}); nuevo.catalogo()["Lang"] != nil {
		t.Error("no se quita el idioma")
	}
	mal := "castellano"
	if _, err := CambiarEtiquetasPDF(d, CambiosDeEtiquetas{Idioma: &mal}); err == nil {
		t.Error("admite «castellano»")
	}
}

// Con 20.000 elementos de estructura en el árbol, AccesibilidadPDF y PaginasRefluidas
// deben responder en fracciones de segundo y no en varios segundos (sin recorridos O(N²)).
func TestAccesibilidad20000ElementosRapida(t *testing.T) {
	const secciones, porSeccion = 100, 200 // 100 Sect × 200 P = 20.101 elementos con Document
	var docHijos strings.Builder
	// Objetos 1..4: Catalog, Pages, Page, Contents; 5: Font; 6: StructTreeRoot; 7: Document.
	// Secciones empiezan en 8; cada sección ocupa 1 + porSeccion objetos.
	objs := make([]string, 0, 7+secciones*(1+porSeccion))
	objs = append(objs,
		"<< /Type /Catalog /Pages 2 0 R /StructTreeRoot 6 0 R /Lang (es) >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 600 800] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> /StructParents 0 >>",
		flujoPDF("", []byte("/P << /MCID 0 >> BDC BT /F1 10 Tf 50 700 Td (Hola) Tj ET EMC")),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /StructTreeRoot /K 7 0 R >>",
		"", // placeholder para Document (7)
	)
	for range secciones {
		secNum := len(objs) + 1
		fmt.Fprintf(&docHijos, "%d 0 R ", secNum)
		var secHijos strings.Builder
		for k := range porSeccion {
			fmt.Fprintf(&secHijos, "%d 0 R ", secNum+1+k)
		}
		objs = append(objs, fmt.Sprintf("<< /Type /StructElem /S /Sect /P 7 0 R /K [%s] >>", secHijos.String()))
		for range porSeccion {
			objs = append(objs, fmt.Sprintf("<< /Type /StructElem /S /P /P %d 0 R /Pg 3 0 R /K 0 >>", secNum))
		}
	}
	objs[6] = fmt.Sprintf("<< /Type /StructElem /S /Document /P 6 0 R /K [%s] >>", docHijos.String())
	d := reabrir(t, pdfMinimo(t, fmt.Sprintf("<< /Size %d /Root 1 0 R >>", len(objs)+1), objs))

	ini := time.Now()
	inf := AccesibilidadPDF(d)
	tAcc := time.Since(ini)
	if !inf.Etiquetado || len(inf.Elementos) != maxElementosQueSeDicen || !inf.Recortado {
		t.Fatalf("informe inesperado: etiquetado=%v elementos=%d recortado=%v", inf.Etiquetado, len(inf.Elementos), inf.Recortado)
	}
	iniRef := time.Now()
	pags := d.PaginasRefluidas([]int{0})
	tRef := time.Since(iniRef)
	if len(pags) != 1 {
		t.Fatalf("esperaba 1 página refluida, dio %d", len(pags))
	}
	// Con -race o carga alta en CI el límite de 10 s evita falsos positivos
	// mientras atrapa cualquier regresión cuadrática (que pasa de decenas de segundos).
	if tAcc > 10*time.Second || tRef > 10*time.Second {
		t.Errorf("demasiado lento con 20.000 elementos: AccesibilidadPDF=%v PaginasRefluidas=%v", tAcc, tRef)
	}
}
