// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"strings"
	"testing"
)

// conSusCampos es comoSeLee con el nombre de cada campo en su /Form.
func conSusCampos(d *PDFDoc) string {
	s := comoSeLee(d)
	d.estructura().recorrer(func(e *elementoLeido) {
		if e.tipo == etCampo {
			campo, _ := d.resolver(pdfRef{Num: e.hijos[0].objeto}).(pdfDict)
			nombre, _ := d.queDiceElCampo(campo)
			s = strings.Replace(s, "Form()", "Form["+nombre+"]", 1)
		}
	})
	return s
}

// ponerCampos crea uno de texto en cada sitio, y mira que cada widget y su /Form digan el uno del
// otro.
func ponerCampos(t *testing.T, d *PDFDoc, campos ...CampoNuevo) *PDFDoc {
	t.Helper()
	for i := range campos {
		campos[i].Tipo = CampoTexto
	}
	out, err := AnadirCamposPDF(d, campos)
	if err != nil {
		t.Fatal(err)
	}
	return bienEtiquetado(t, reabrir(t, out))
}

func bienEtiquetado(t *testing.T, d *PDFDoc) *PDFDoc {
	t.Helper()
	cuelganDeQuienLosLleva(t, d)
	duenos := map[int64]int{}
	ultima := int64(-1)
	d.recorrerArbol(d.arbolDeEtiquetas()["ParentTree"], "Nums", func(clave, v pdfObj) {
		n, _ := comoEntero(clave)
		if n <= ultima {
			t.Errorf("la clave %d va detrás de la %d", n, ultima)
		}
		ultima, duenos[n] = n, numDeRef(v)
	})
	if n, _ := comoEntero(d.arbolDeEtiquetas()["ParentTreeNextKey"]); n <= ultima {
		t.Errorf("la siguiente clave es la %d, y ya hay %d", n, ultima)
	}
	d.estructura().recorrer(func(e *elementoLeido) {
		if e.tipo != etCampo {
			return
		}
		w, _ := d.resolver(pdfRef{Num: e.hijos[0].objeto}).(pdfDict)
		if n, ok := comoEntero(w["StructParent"]); !ok || duenos[n] != e.num || w["P"] != (pdfRef{Num: e.hijos[0].pagina}) {
			t.Errorf("el widget dice que es de %v (%d), y es del %d", w["StructParent"], duenos[n], e.num)
		}
	})
	for _, p := range AccesibilidadPDF(d).Problemas {
		if p.Codigo == accAnotacionSinMarcar || p.Codigo == accSinOrdenDeTabulador || p.Codigo == accListaMalHecha || p.Codigo == accTablaMalHecha {
			t.Errorf("deja de cumplir: %+v", p)
		}
	}
	return d
}

func campoEn(nombre string, pagina int, x, y, ancho float64) CampoNuevo {
	return CampoNuevo{Nombre: nombre, Pagina: pagina, Rect: [4]float64{x, y, x + ancho, y + 16}}
}

func TestUnCampoNuevoEntraEnElArbol(t *testing.T) {
	renglon := func(y float64, s string) string { return lineas("F1", 10, 50, y, 12, s) }
	for _, c := range []struct {
		nombre, contenido string
		campos            []CampoNuevo
		quiero            string
	}{
		{
			"cada uno tras su rótulo", renglon(700, "Nombre:") + renglon(660, "NIF:") + renglon(620, "Fin."),
			[]CampoNuevo{campoEn("nif", 0, 100, 656, 200), campoEn("nombre", 0, 100, 696, 200)},
			"P(Nombre:) Form[nombre] P(NIF:) Form[nif] P(Fin.)",
		},
		{
			"varios junto a un párrafo", lineas("F1", 10, 50, 700, 12, "Nombre y apellidos completos, tal como", "salen escritos en el documento oficial", "de identidad.") + renglon(600, "Fin."),
			[]CampoNuevo{campoEn("c", 0, 260, 672, 100), campoEn("b", 0, 380, 696, 100), campoEn("a", 0, 260, 696, 100)},
			"P(Nombre y apellidos completos, tal como salen escritos en el documento oficial de identidad.) Form[a] Form[b] Form[c] P(Fin.)",
		},
		{
			"delante de lo que tiene a la derecha", renglon(700, "Uno.") + lineas("F1", 10, 80, 660, 12, "Acepto."),
			[]CampoNuevo{campoEn("acepto", 0, 50, 656, 16)},
			"P(Uno.) Form[acepto] P(Acepto.)",
		},
		{
			"a un lado, debajo de todo", renglon(700, "Uno.") + renglon(660, "Dos."),
			[]CampoNuevo{campoEn("a", 0, 400, 600, 100)},
			"P(Uno.) P(Dos.) Form[a]",
		},
		{
			"lo primero de la hoja", renglon(700, "Uno."),
			[]CampoNuevo{campoEn("b", 0, 50, 740, 100), campoEn("a", 0, 50, 760, 100)},
			"Form[a] Form[b] P(Uno.)",
		},
		{
			"debajo de una lista", renglon(700, "1. uno") + renglon(688, "2. dos"),
			[]CampoNuevo{campoEn("a", 0, 50, 600, 100)},
			"L(LI(LBody(1. uno)) LI(LBody(2. dos))) Form[a]",
		},
		{
			"entre una lista y lo que sigue", renglon(700, "1. uno") + renglon(688, "2. dos") + renglon(500, "Fin."),
			[]CampoNuevo{campoEn("a", 0, 50, 600, 100)},
			"L(LI(LBody(1. uno)) LI(LBody(2. dos))) Form[a] P(Fin.)",
		},
		{
			"encima de una lista", renglon(740, "Uno.") + renglon(700, "1. uno") + renglon(688, "2. dos"),
			[]CampoNuevo{campoEn("a", 0, 50, 716, 100)},
			"P(Uno.) Form[a] L(LI(LBody(1. uno)) LI(LBody(2. dos)))",
		},
		{
			"encima de la que empieza la hoja", renglon(700, "1. uno") + renglon(688, "2. dos"),
			[]CampoNuevo{campoEn("a", 0, 50, 740, 100)},
			"Form[a] L(LI(LBody(1. uno)) LI(LBody(2. dos)))",
		},
		{
			"a la izquierda de uno de una lista", renglon(700, "1. uno") + renglon(680, "2. dos"),
			[]CampoNuevo{campoEn("a", 0, 20, 676, 16)},
			"L(LI(LBody(1. uno)) LI(LBody(2. dos Form[a])))", // aquí sale primero el texto
		},
		{
			"en una lista", renglon(700, "1. uno") + renglon(686, "2. dos"),
			[]CampoNuevo{campoEn("a", 0, 120, 698, 100)},
			"L(LI(LBody(1. uno Form[a])) LI(LBody(2. dos)))",
		},
		{
			"entre dos de una lista", renglon(700, "1. uno") + renglon(676, "2. dos"),
			[]CampoNuevo{campoEn("a", 0, 120, 683, 100)},
			"L(LI(LBody(1. uno Form[a])) LI(LBody(2. dos)))",
		},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := ponerCampos(t, etiquetado(t, hojaDeTexto(t, c.contenido, "", ""), OpcionesDeEtiquetado{}), c.campos...)
			if hay := conSusCampos(d); hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

func TestUnCampoNuevoEnUnaTabla(t *testing.T) {
	// Tres columnas, y de la última no se sabe dónde está: no lleva nada en ninguna fila.
	hoja := func() *PDFDoc {
		contenido := marcados("Dato") + "/P << /MCID 1 >> BDC " + lineas("F1", 10, 150, 700, 12, "Valor") + "EMC\n" +
			"/P << /MCID 2 >> BDC " + lineas("F1", 10, 50, 670, 12, "Nombre") + "EMC\n"
		return conEtiquetas(t, contenido, "<< /Type /StructTreeRoot /K 10 0 R /ParentTree << /Nums [0 [~4 ~5 ~7]] >> >>",
			"<< /Type /StructElem /S /Table /P 9 0 R /Pg 3 0 R /K [~2 << /Type /StructElem /S /TBody /P ~1 /K ~3 >>] >>",
			"<< /Type /StructElem /S /TR /P ~1 /Pg 3 0 R /K [~4 ~5 ~6] >>",
			"<< /Type /StructElem /S /TR /Pg 3 0 R /K [~7 ~8 ~9] >>",
			"<< /Type /StructElem /S /TH /P ~2 /K 0 >>", "<< /Type /StructElem /S /TH /P ~2 /K 1 >>", "<< /Type /StructElem /S /TH /P ~2 >>",
			"<< /Type /StructElem /S /TD /P ~3 /K 2 >>", "<< /Type /StructElem /S /TD /P ~3 >>", "<< /Type /StructElem /S /TD /P ~3 >>")
	}
	const cabecera = "Table(TR(TH(Dato) TH(Valor) TH()) TBody(TR("
	for _, c := range []struct {
		nombre string
		campos []CampoNuevo
		quiero string
	}{
		{"en la celda vacía de su columna", []CampoNuevo{campoEn("a", 0, 145, 666, 40)}, cabecera + "TD(Nombre) TD(Form[a]) TD())))"},
		{"en la columna que está vacía", []CampoNuevo{campoEn("b", 0, 250, 666, 40), campoEn("a", 0, 200, 666, 40)}, cabecera + "TD(Nombre) TD() TD(Form[a] Form[b]))))"},
		{"en una con texto", []CampoNuevo{campoEn("a", 0, 90, 666, 40)}, cabecera + "TD(Nombre Form[a]) TD() TD())))"},
		{"a la izquierda de la tabla", []CampoNuevo{campoEn("a", 0, 10, 666, 20)}, "Form[a] " + cabecera + "TD(Nombre) TD() TD())))"},
		{"debajo de la tabla", []CampoNuevo{campoEn("a", 0, 50, 600, 90)}, cabecera + "TD(Nombre) TD() TD()))) Form[a]"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if hay := conSusCampos(ponerCampos(t, hoja(), c.campos...)); hay != c.quiero {
				t.Errorf("se lee\n%s\ny tenía que ser\n%s", hay, c.quiero)
			}
		})
	}
}

// El título de una lista no lleva campos, ni la lista fuera de sus elementos.
func TestUnCampoNuevoJuntoAlTituloDeUnaLista(t *testing.T) {
	contenido := marcados("Lista") + "/P << /MCID 1 >> BDC " + lineas("F1", 10, 50, 670, 12, "uno") + "EMC\n"
	d := conEtiquetas(t, contenido, "<< /Type /StructTreeRoot /K 10 0 R /ParentTree << /Nums [0 [11 0 R 13 0 R]] >> >>",
		"<< /Type /StructElem /S /L /P 9 0 R /Pg 3 0 R /K [~2 ~3] >>",
		"<< /Type /StructElem /S /Caption /P ~1 /Pg 3 0 R /K 0 >>", "<< /Type /StructElem /S /LI /P ~1 /Pg 3 0 R /K ~4 >>",
		"<< /Type /StructElem /S /LBody /P ~3 /Pg 3 0 R /K 1 >>")
	if hay := conSusCampos(ponerCampos(t, d, campoEn("a", 0, 120, 696, 90))); hay != "Form[a] L(Caption(Lista) LI(LBody(uno)))" {
		t.Errorf("se lee %s", hay)
	}
}

// El de encima de un título es de la sección que acaba, y el de encima de una columna, de ella
// aunque la otra empiece más arriba.
func TestUnCampoNuevoEntreDosSecciones(t *testing.T) {
	for _, c := range []struct {
		x, y   float64 // dónde está la segunda
		campo  CampoNuevo
		espera string
	}{
		{50, 660, campoEn("a", 0, 50, 676, 100), "Sect(P(Uno.) Form[a]) Sect(P(Dos.))"},
		{400, 760, campoEn("a", 0, 50, 730, 100), "Sect(Form[a] P(Uno.)) Sect(P(Dos.))"},
	} {
		contenido := marcados("Uno.") + "/P << /MCID 1 >> BDC " + lineas("F1", 10, c.x, c.y, 12, "Dos.") + "EMC\n"
		d := conEtiquetas(t, contenido, "<< /Type /StructTreeRoot /K [10 0 R 12 0 R] /ParentTree << /Nums [0 [11 0 R 13 0 R]] >> >>",
			"<< /Type /StructElem /S /Sect /P 9 0 R /K ~2 >>", "<< /Type /StructElem /S /P /P ~1 /Pg 3 0 R /K 0 >>",
			"<< /Type /StructElem /S /Sect /P 9 0 R /K ~4 >>", "<< /Type /StructElem /S /P /P ~3 /Pg 3 0 R /K 1 >>")
		if hay := conSusCampos(ponerCampos(t, d, c.campo)); hay != c.espera {
			t.Errorf("se lee %s, y tenía que ser %s", hay, c.espera)
		}
	}
}

func TestUnCampoNuevoEnUnaPaginaSinNadaQueLeer(t *testing.T) {
	d := etiquetado(t, variasHojas(t, "", lineas("F1", 10, 50, 700, 12, "Uno."), "", lineas("F1", 10, 50, 700, 12, "Dos.")), OpcionesDeEtiquetado{})
	d = ponerCampos(t, d, campoEn("c", 2, 50, 700, 90), campoEn("a", 0, 50, 700, 90), campoEn("d", 3, 50, 600, 90), campoEn("b", 0, 50, 600, 90))
	if hay := conSusCampos(d); hay != "Form[a] Form[b] P(Uno.) Form[c] P(Dos.) Form[d]" {
		t.Errorf("se lee %s", hay)
	}
}

func TestUnCampoNuevoDeDerechaAIzquierda(t *testing.T) {
	d := etiquetado(t, leerRTL(t, "hebreo.pdf"), OpcionesDeEtiquetado{Rehacer: true})
	l, err := d.leerPagina(0, nil)
	if err != nil {
		t.Fatal(err)
	}
	c := l.piezas[0].caja
	d = ponerCampos(t, d, campoEn("izquierda", 0, c[0]-60, c[1], 50), campoEn("derecha", 0, c[2]+5, c[1], 50))
	if hay := conSusCampos(d); !strings.HasPrefix(hay, "Form[derecha] P(") || !strings.Contains(hay, ") Form[izquierda] P(") {
		t.Errorf("se lee %s", hay)
	}
}

func TestUnaCopiaEntraEnElArbol(t *testing.T) {
	d := etiquetado(t, variasHojas(t, lineas("F1", 10, 50, 700, 12, "Nombre:")+lineas("F1", 10, 50, 500, 12, "Fin."), lineas("F1", 10, 50, 500, 12, "Otra.")), OpcionesDeEtiquetado{})
	d = ponerCampos(t, d, campoEn("nombre", 0, 100, 696, 200))
	copia := func(d *PDFDoc, x CampoDuplicado) *PDFDoc {
		out, err := DuplicarCamposPDF(d, []CampoDuplicado{x})
		if err != nil {
			t.Fatal(err)
		}
		return bienEtiquetado(t, reabrir(t, out))
	}
	d = copia(d, CampoDuplicado{Nombre: "nombre"})
	if hay := conSusCampos(d); hay != "P(Nombre:) Form[nombre] Form[nombre_2] P(Fin.) P(Otra.)" {
		t.Errorf("al duplicarlo se lee %s", hay)
	}
	d = copia(d, CampoDuplicado{Nombre: "nombre", Paginas: []int{1}})
	if hay := conSusCampos(d); hay != "P(Nombre:) Form[nombre] Form[nombre_2] P(Fin.) Form[nombre] P(Otra.)" {
		t.Errorf("al repetirlo se lee %s", hay)
	}
}

// Lo que cubre una firma no se toca, y el orden del tabulador que ya hubiera, tampoco.
func TestUnCampoNuevoQueNoCambiaMas(t *testing.T) {
	hoja := func(pagina string) *PDFDoc {
		return hojaCon(t, "/StructTreeRoot 9 0 R", marcados("Uno"), "", "/StructParents 0 "+pagina, "<< /Type /StructTreeRoot /K 10 0 R >>",
			"<< /Type /StructElem /S /P /P 9 0 R /Pg 3 0 R /K 0 >>", "<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] >>",
			"<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] /F 2 >>")
	}
	poner := func(d *PDFDoc) *PDFDoc {
		out, err := AnadirCamposPDF(d, []CampoNuevo{campoEn("a", 0, 100, 600, 90)})
		if err != nil {
			t.Fatal(err)
		}
		return reabrir(t, out)
	}
	for pagina, quiero := range map[string]pdfObj{"": pdfName("S"), "/Tabs /R": pdfName("R"), "/Annots [11 0 R]": nil, "/Annots [12 0 R]": pdfName("S")} {
		p, _ := poner(hoja(pagina)).Pagina(0)
		if p.dict["Tabs"] != quiero {
			t.Errorf("con %q queda /Tabs %v", pagina, p.dict["Tabs"])
		}
	}
	certPEM, clavePEM := identidadDePrueba(t)
	firmado, err := FirmarIncrementalPDF(hoja(""), OpcionesFirma{CertificadoPEM: certPEM, ClavePEM: clavePEM, Nombre: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if hay := conSusCampos(poner(reabrir(t, firmado))); hay != "P(Uno)" {
		t.Errorf("en uno firmado se lee %s", hay)
	}
}

// Borrar un campo quita su OBJR, poda su /Form vacío y limpia su entrada de /ParentTree.
func TestBorrarCampoLimpiaSuForm(t *testing.T) {
	t.Parallel()
	renglon := func(y float64, s string) string { return lineas("F1", 10, 50, y, 12, s) }
	contenido := renglon(700, "Nombre:") + renglon(660, "NIF:") + renglon(620, "Fin.")
	d := ponerCampos(t, etiquetado(t, hojaDeTexto(t, contenido, "", ""), OpcionesDeEtiquetado{}),
		campoEn("nombre", 0, 100, 696, 200), campoEn("nif", 0, 100, 656, 200))
	if hay := conSusCampos(d); hay != "P(Nombre:) Form[nombre] P(NIF:) Form[nif] P(Fin.)" {
		t.Fatalf("antes de borrar se lee %s", hay)
	}
	claveDe := func(doc *PDFDoc, nombre string) int64 {
		t.Helper()
		for _, c := range doc.CamposDelFormulario() {
			if c.Nombre == nombre {
				w, _ := doc.resolver(pdfRef{Num: c.Sitios[0].widget}).(pdfDict)
				k, ok := comoEntero(w["StructParent"])
				if !ok {
					t.Fatalf("sin StructParent en %s", nombre)
				}
				return k
			}
		}
		t.Fatalf("no encuentro el campo %s", nombre)
		return -1
	}
	claveNIF := claveDe(d, "nif")

	out, err := CambiarCamposPDF(d, []CampoCambiado{{Nombre: "nif", Borrar: true}})
	if err != nil {
		t.Fatal(err)
	}
	d = bienEtiquetado(t, reabrir(t, out))
	if hay := conSusCampos(d); hay != "P(Nombre:) Form[nombre] P(NIF:) P(Fin.)" {
		t.Errorf("tras borrar nif se lee %s", hay)
	}
	d.recorrerArbol(d.arbolDeEtiquetas()["ParentTree"], "Nums", func(clave, _ pdfObj) {
		if k, ok := comoEntero(clave); ok && k == claveNIF {
			t.Errorf("la clave %d del campo borrado sigue en /ParentTree", claveNIF)
		}
	})

	// Y al borrar el último, tampoco queda ningún /Form vacío.
	out, err = CambiarCamposPDF(d, []CampoCambiado{{Nombre: "nombre", Borrar: true}})
	if err != nil {
		t.Fatal(err)
	}
	d = bienEtiquetado(t, reabrir(t, out))
	if hay := conSusCampos(d); hay != "P(Nombre:) P(NIF:) P(Fin.)" {
		t.Errorf("tras borrar todos se lee %s", hay)
	}
}
