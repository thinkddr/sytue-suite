// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"testing"
)

const helveticaDePrueba = "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"

// sinTextos comprueba que ninguno de `tapados` sigue en el fichero, ni en claro
// ni dentro de un flujo, y que cada uno de `quedan` sí: sin ese control, buscar
// lo que no está pasaría también con un fichero que no se lee.
func sinTextos(t *testing.T, salida []byte, tapados, quedan []string) {
	t.Helper()
	todo := todoElFichero(t, salida)
	for _, s := range tapados {
		if bytes.Contains(todo, []byte(s)) {
			t.Errorf("%q sigue en el fichero", s)
		}
	}
	for _, s := range quedan {
		if !bytes.Contains(todo, []byte(s)) {
			t.Errorf("%q no está, y la marca no tocaba la zona", s)
		}
	}
}

// Una marca con /ActualText dice qué texto es lo que pinta, y es ESE el que se
// copia y se busca. Quitar las letras de la zona dejaba la marca, y lo tapado
// se seguía copiando (PDFBox, GlyphLayoutDIN91379Form_ActualText.pdf: siete
// letras de la zona en pdftotext). /Alt describe una imagen y /E dice lo que
// abrevia: lo mismo. La marca que no toca la zona conserva el suyo, y el resto
// de propiedades se queda.
func TestCensurarQuitaElTextoDeLasMarcasQueTapa(t *testing.T) {
	t.Parallel()
	contenido := "/Span <</ActualText (TAPADOA) /Lang (es)>> BDC BT /F1 12 Tf 50 100 Td (Juan) Tj ET EMC\n" +
		"/Span <</ActualText (FUERAA)>> BDC BT /F1 12 Tf 50 20 Td (Otro) Tj ET EMC\n" +
		// Anidadas: lo quitado está dentro de las dos.
		"/P <</MCID 3 /E (TAPADOB)>> BDC /Span <</Alt (TAPADOC)>> BDC BT /F1 12 Tf 50 140 Td (Ana) Tj ET EMC EMC\n" +
		// Una imagen que se reescribe en parte.
		"/Figure <</Alt (TAPADOD)>> BDC q 80 0 0 80 110 100 cm /Im0 Do Q EMC\n" +
		// Y una marca que no se cierra: llega hasta el final del flujo.
		"/Span <</ActualText (TAPADOE)>> BDC BT /F1 12 Tf 50 160 Td (Eva) Tj ET\n"
	img := flujoPDF("/Type /XObject /Subtype /Image /Width 8 /Height 8 /ColorSpace /DeviceRGB /BitsPerComponent 8",
		pixelesRGB8())
	orig := pdfDe200(t, contenido, "/Font << /F1 5 0 R >> /XObject << /Im0 6 0 R >>", "", helveticaDePrueba, img)
	salida := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 40, Y1: 95, X2: 190, Y2: 175})
	sinTextos(t, salida, []string{"TAPADOA", "TAPADOB", "TAPADOC", "TAPADOD", "TAPADOE"}, []string{"FUERAA"})

	props := operandosDe(t, salida, "BDC")
	if len(props) != 6 {
		t.Fatalf("BDC en la salida = %d, quería 6: %v", len(props), props)
	}
	if d, _ := props[0].(pdfDict); d["Lang"] == nil || d["ActualText"] != nil {
		t.Errorf("primera marca = %v; quería /Lang sin /ActualText", props[0])
	}
	if d, _ := props[2].(pdfDict); comoReal(d["MCID"]) != 3 {
		t.Errorf("la marca /P = %v; quería su /MCID 3", props[2])
	}
}

// Con las propiedades por nombre, lo que se limpia es la entrada de
// /Properties: el BDC sigue nombrándola, y si no se limpiara viajaría en los
// recursos con el texto tapado aunque ya no la usara nadie.
func TestCensurarQuitaElTextoDeLasPropiedadesConNombre(t *testing.T) {
	t.Parallel()
	contenido := "/Span /P1 BDC BT /F1 12 Tf 50 100 Td (Juan) Tj ET EMC\n" +
		"/Span /P2 BDC BT /F1 12 Tf 50 20 Td (Otro) Tj ET EMC\n"
	orig := pdfDe200(t, contenido,
		"/Font << /F1 5 0 R >> /Properties << /P1 << /ActualText (TAPADOF) /MCID 0 >> /P2 6 0 R >>", "",
		helveticaDePrueba, "<< /ActualText (FUERAF) >>")
	salida := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 40, Y1: 95, X2: 190, Y2: 175})
	sinTextos(t, salida, []string{"TAPADOF"}, []string{"FUERAF"})

	d := reabrir(t, salida)
	p, err := d.Pagina(0)
	if err != nil {
		t.Fatal(err)
	}
	recursos, _ := d.resolver(p.dict["Resources"]).(pdfDict)
	props, _ := d.resolver(recursos["Properties"]).(pdfDict)
	if p1, _ := d.resolver(props["P1"]).(pdfDict); p1 == nil || p1["MCID"] == nil {
		t.Errorf("/P1 = %v; quería su /MCID sin /ActualText", props["P1"])
	}
}

// Lo censurado puede estar en un formulario que la marca dibuja desde fuera, y
// la marca puede estar dentro de un formulario sin recursos propios que nombra
// las /Properties de la página: las dos se limpian. Y la copia censurada de un
// formulario sin recursos lleva los de la página: también limpios, aunque ella
// no nombre ninguna marca.
func TestCensurarQuitaElTextoDeMarcasAlrededorYDentroDeFormularios(t *testing.T) {
	t.Parallel()
	conRecursos := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100] /Resources << /Font << /F1 5 0 R >> >>",
		[]byte("BT /F1 12 Tf 10 50 Td (Juan) Tj ET"))
	conMarca := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100]",
		[]byte("/Span /P1 BDC BT /F1 12 Tf 10 50 Td (Ana) Tj ET EMC"))
	sinMarca := flujoPDF("/Type /XObject /Subtype /Form /BBox [0 0 100 100]",
		[]byte("BT /F1 12 Tf 10 50 Td (Eva) Tj ET"))
	contenido := "/Span <</ActualText (TAPADOG)>> BDC q 1 0 0 1 40 50 cm /Fm0 Do Q EMC\n" +
		"q 1 0 0 1 40 90 cm /Fm1 Do Q\n" +
		"q 1 0 0 1 40 70 cm /Fm2 Do Q\n" +
		"/Span /P2 BDC BT /F1 12 Tf 50 130 Td (Luis) Tj ET EMC\n"
	orig := pdfDe200(t, contenido,
		"/Font << /F1 5 0 R >> /XObject << /Fm0 6 0 R /Fm1 7 0 R /Fm2 8 0 R >> "+
			"/Properties << /P1 << /ActualText (TAPADOH) >> /P2 << /Alt (TAPADOI) >> >>",
		"", helveticaDePrueba, conRecursos, conMarca, sinMarca)
	salida := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 45, Y1: 95, X2: 80, Y2: 150})
	sinTextos(t, salida, []string{"TAPADOG", "TAPADOH", "TAPADOI"}, nil)
}

// Una marca abierta en mitad de un trazado (§8.2 no lo admite, pero pasa) se
// escribe con lo intermedio cuando el trazado se recorta: se limpia en el
// momento, porque el sitio donde se escribió primero ya no es el suyo.
func TestCensurarLimpiaLaMarcaAbiertaEnMitadDeUnTrazado(t *testing.T) {
	t.Parallel()
	orig := pdfDe200(t, "10 10 m /Span <</ActualText (TAPADOJ)>> BDC 190 190 l S EMC\n"+
		"BT /F1 12 Tf 20 20 Td (FUERAJ) Tj ET\n", "/Font << /F1 5 0 R >>", "", helveticaDePrueba)
	salida := redactarOK(t, orig, AreaRedaccion{Pagina: 0, X1: 90, Y1: 90, X2: 110, Y2: 110})
	sinTextos(t, salida, []string{"TAPADOJ"}, []string{"FUERAJ"})
	// El trazado, partido por la zona, sigue entero fuera de ella: cambiar la
	// marca en el sitio donde se escribió primero se comía el «10 10» del «m».
	if m := operandosDe(t, salida, "m"); len(m) != 2 || comoReal(m[0]) != 10 {
		t.Errorf("operando de cada «m» = %v; quería 10 y 110", m)
	}
}
