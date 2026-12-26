// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Lo que hace que un formulario relleno aquí se vea BIEN RELLENO en Acrobat,
// Foxit y el resto: los valores exportados de listas y radios, la alineación, los
// campos de casillas («peine»), los widgets girados y los datos XFA.
package pdf

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// formularioVariado arma un impreso con una pieza de cada clase que se prueba.
// `extraCatalogo` son claves de más del catálogo y `extraForma`, del /AcroForm.
func formularioVariado(t *testing.T, extraCatalogo, extraForma string) []byte {
	t.Helper()
	ap := func(dibujo string) string {
		return fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length %d >>\nstream\n%s\nendstream", len(dibujo), dibujo)
	}
	objs := []string{
		// 1: catálogo
		`<< /Type /Catalog /Pages 2 0 R ` + extraCatalogo + ` /AcroForm << /Fields [5 0 R 6 0 R 10 0 R 11 0 R 12 0 R 13 0 R 14 0 R 15 0 R 16 0 R] ` +
			`/DA (/Helv 0 Tf 0 g) ` + extraForma + ` >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R ` +
			`/Annots [5 0 R 7 0 R 8 0 R 9 0 R 10 0 R 11 0 R 12 0 R 13 0 R 14 0 R 15 0 R 17 0 R 20 0 R 21 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		// 5: lista desplegable con pares [exportado visible] y un /I viejo
		`<< /Type /Annot /Subtype /Widget /FT /Ch /Ff 131072 /T (pais) /Rect [20 500 200 520] ` +
			`/Opt [[(IT) (Italia)] [(FR) (Francia)] [(PT) (Portugal)]] /V (IT) /I [0] /DA (/Helv 10 Tf 0 g) >>`,
		// 6: grupo de radio con /Opt: cuatro widgets, dos por valor
		`<< /FT /Btn /Ff 49152 /T (sexo) /Opt [(Hombre) (Mujer) (Hombre) (Mujer)] /Kids [7 0 R 8 0 R 9 0 R 17 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [20 450 34 464] /AS /Off /AP << /N << /0 18 0 R /Off 19 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [60 450 74 464] /AS /Off /AP << /N << /1 18 0 R /Off 19 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [20 420 34 434] /AS /Off /AP << /N << /2 18 0 R /Off 19 0 R >> >> >>`,
		// 10: texto alineado a la derecha
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (importe) /Rect [20 380 220 400] /Q 2 /DA (/Helv 10 Tf 0 g) >>`,
		// 11: peine de nueve casillas
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nif) /Rect [20 340 200 360] /Ff 16777216 /MaxLen 9 /DA (/Helv 10 Tf 0 g) >>`,
		// 12: widget girado 90 grados
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (girado) /Rect [300 300 320 500] /MK << /R 90 >> /DA (/Helv 10 Tf 0 g) >>`,
		// 13: tamaño automático, estrecho
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (estrecho) /Rect [20 300 80 320] /DA (/Helv 0 Tf 0 g) >>`,
		// 14: lista de selección múltiple
		`<< /Type /Annot /Subtype /Widget /FT /Ch /Ff 2097152 /T (idiomas) /Rect [20 200 200 280] ` +
			`/Opt [(Castellano) (Frances) (Portugues) (Italiano)] /DA (/Helv 10 Tf 0 g) >>`,
		// 15: texto con valor enriquecido viejo
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (notas) /Rect [20 150 200 170] /V (antes) /RV (<body><p>antes</p></body>) /DA (/Helv 10 Tf 0 g) >>`,
		// 16: grupo de radio SIN /Opt: las opciones son los estados
		`<< /FT /Btn /Ff 49152 /T (pago) /Kids [20 0 R 21 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 6 0 R /Rect [60 420 74 434] /AS /Off /AP << /N << /3 18 0 R /Off 19 0 R >> >> >>`,
		ap("0 g 0 0 14 14 re f"),
		ap("1 g 0 0 14 14 re f"),
		`<< /Type /Annot /Subtype /Widget /Parent 16 0 R /Rect [20 100 34 114] /AS /Off /AP << /N << /Tarjeta 18 0 R /Off 19 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 16 0 R /Rect [60 100 74 114] /AS /Off /AP << /N << /Efectivo 18 0 R /Off 19 0 R >> >> >>`,
	}
	return pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
}

func campoDe(t *testing.T, d *PDFDoc, nombre string) CampoFormulario {
	t.Helper()
	c, ok := campoPorNombre(d.CamposDelFormulario(), nombre)
	if !ok {
		t.Fatalf("no hay campo %q", nombre)
	}
	return c
}

// objetoDeCampo busca el diccionario del campo `nombre` entre los de primer nivel.
func objetoDeCampo(t *testing.T, d *PDFDoc, nombre string) pdfDict {
	t.Helper()
	campos, _ := d.resolver(d.formulario()["Fields"]).(pdfArray)
	for _, c := range campos {
		cd, _ := d.resolver(c).(pdfDict)
		if s, _ := d.resolver(cd["T"]).(pdfString); decodificarTextoPDF(s) == nombre {
			return cd
		}
	}
	t.Fatalf("no hay objeto para el campo %q", nombre)
	return nil
}

// dibujoDe devuelve el diccionario y el contenido de la apariencia de un widget.
func dibujoDe(t *testing.T, d *PDFDoc, w pdfDict) (pdfDict, string) {
	t.Helper()
	ap, _ := d.resolver(w["AP"]).(pdfDict)
	st, ok := d.resolver(ap["N"]).(*pdfStream)
	if !ok {
		t.Fatalf("el widget no tiene apariencia: %v", w)
	}
	datos, err := d.datosDeFlujo(st)
	if err != nil {
		t.Fatal(err)
	}
	return st.Dict, string(datos)
}

func rellenarVariado(t *testing.T, valores map[string]string) *PDFDoc {
	t.Helper()
	salida, err := RellenarFormularioPDF(reabrir(t, formularioVariado(t, "", "")), valores)
	if err != nil {
		t.Fatalf("rellenar: %v", err)
	}
	return reabrir(t, salida)
}

// Una lista con pares [exportado visible]: la persona ve y elige «Francia», el
// fichero guarda «FR». Antes se guardaba «Francia» en /V —un valor que no es
// ninguna de las opciones del formulario— y se dejaba el /I viejo, que en Acrobat
// manda sobre /V: se seguía viendo «Italia».
func TestListaGuardaElValorExportado(t *testing.T) {
	d := reabrir(t, formularioVariado(t, "", ""))
	if c := campoDe(t, d, "pais"); c.Valor != "Italia" || !slices.Equal(c.Opciones, []string{"Italia", "Francia", "Portugal"}) {
		t.Fatalf("leído: valor=%q opciones=%q; el valor tiene que ser una de las opciones", c.Valor, c.Opciones)
	}
	for _, pedido := range []string{"Francia", "FR"} { // lo que se ve, o lo que trae un XFDF
		d2 := rellenarVariado(t, map[string]string{"pais": pedido})
		obj := objetoDeCampo(t, d2, "pais")
		if v, _ := obj["V"].(pdfString); decodificarTextoPDF(v) != "FR" {
			t.Errorf("pedido %q: /V = %q, quería el exportado «FR»", pedido, decodificarTextoPDF(v))
		}
		if _, queda := obj["I"]; queda {
			t.Errorf("pedido %q: queda el /I de la opción anterior", pedido)
		}
		if c := campoDe(t, d2, "pais"); c.Valor != "Francia" {
			t.Errorf("pedido %q: releído %q, quería «Francia»", pedido, c.Valor)
		}
		if _, dibujo := dibujoDe(t, d2, obj); !strings.Contains(dibujo, "Tj") {
			t.Errorf("pedido %q: la apariencia no escribe nada", pedido)
		}
		xfdf, err := d2.ExportarXFDF("")
		if err != nil || !strings.Contains(string(xfdf), "<value>FR</value>") {
			t.Errorf("pedido %q: el XFDF no lleva el exportado: %v %s", pedido, err, xfdf)
		}
	}
}

// Un grupo de radio con /Opt: las opciones son las de /Opt sin repetir, el valor
// es una de ellas, y marcar «Mujer» enciende SU widget con SU estado.
func TestRadioConOptSeLeeYSeMarcaPorSuValor(t *testing.T) {
	d := reabrir(t, formularioVariado(t, "", ""))
	if c := campoDe(t, d, "sexo"); !slices.Equal(c.Opciones, []string{"Hombre", "Mujer"}) || c.Valor != "" {
		t.Fatalf("leído: valor=%q opciones=%q", c.Valor, c.Opciones)
	}
	d2 := rellenarVariado(t, map[string]string{"sexo": "Mujer"})
	obj := objetoDeCampo(t, d2, "sexo")
	if v, _ := obj["V"].(pdfName); v != "1" {
		t.Errorf("/V = %q, quería /1 (el estado del primer widget de «Mujer»)", v)
	}
	if c := campoDe(t, d2, "sexo"); c.Valor != "Mujer" {
		t.Errorf("releído %q, quería «Mujer»", c.Valor)
	}
	estados := func(d *PDFDoc) []string {
		hijos, _ := d.resolver(objetoDeCampo(t, d, "sexo")["Kids"]).(pdfArray)
		out := make([]string, 0, len(hijos))
		for _, h := range hijos {
			hd, _ := d.resolver(h).(pdfDict)
			as, _ := hd["AS"].(pdfName)
			out = append(out, string(as))
		}
		return out
	}
	// Sin RadiosInUnison solo se enciende el primero de los dos «Mujer».
	if got := estados(d2); !slices.Equal(got, []string{"Off", "1", "Off", "Off"}) {
		t.Errorf("estados = %v", got)
	}
	// Con RadiosInUnison (bit 26), los dos que comparten valor van juntos, cada
	// uno con su estado.
	aUna := strings.Replace(string(formularioVariado(t, "", "")), "/Ff 49152 /T (sexo)", "/Ff 33603584 /T (sexo)", 1)
	salida, err := RellenarFormularioPDF(reabrir(t, []byte(aUna)), map[string]string{"sexo": "Mujer"})
	if err != nil {
		t.Fatal(err)
	}
	if got := estados(reabrir(t, salida)); !slices.Equal(got, []string{"Off", "1", "Off", "3"}) {
		t.Errorf("a una: estados = %v", got)
	}
}

// Sin /Opt, las opciones de un grupo de radio son los estados de sus widgets.
// Antes salían vacías y la interfaz no tenía qué ofrecer.
func TestRadioSinOptOfreceSusEstados(t *testing.T) {
	d := reabrir(t, formularioVariado(t, "", ""))
	if c := campoDe(t, d, "pago"); !slices.Equal(c.Opciones, []string{"Tarjeta", "Efectivo"}) {
		t.Fatalf("opciones = %q", c.Opciones)
	}
	if c := campoDe(t, rellenarVariado(t, map[string]string{"pago": "Efectivo"}), "pago"); c.Valor != "Efectivo" {
		t.Errorf("releído %q", c.Valor)
	}
}

// Selección múltiple: /V es un array y /I las posiciones, en orden.
func TestListaDeSeleccionMultiple(t *testing.T) {
	d := reabrir(t, formularioVariado(t, "", ""))
	if c := campoDe(t, d, "idiomas"); !c.Multiple {
		t.Fatal("la lista no dice que admite varias")
	}
	d2 := rellenarVariado(t, map[string]string{"idiomas": "Portugues\nCastellano"})
	obj := objetoDeCampo(t, d2, "idiomas")
	if v, _ := obj["V"].(pdfArray); len(v) != 2 {
		t.Fatalf("/V = %v, quería un array de dos", obj["V"])
	}
	if i, _ := obj["I"].(pdfArray); len(i) != 2 || i[0] != int64(0) || i[1] != int64(2) {
		t.Errorf("/I = %v, quería [0 2]", obj["I"])
	}
	if c := campoDe(t, d2, "idiomas"); c.Valor != "Portugues\nCastellano" { // una por línea, como se rellena
		t.Errorf("releído %q", c.Valor)
	}
	// La lista se dibuja con sus opciones y resalta las dos elegidas.
	_, dibujo := dibujoDe(t, d2, obj)
	if n := strings.Count(dibujo, " re f Q"); n != 2 {
		t.Errorf("resaltadas = %d, quería 2:\n%s", n, dibujo)
	}
	if n := strings.Count(dibujo, " Tj"); n != 4 {
		t.Errorf("opciones dibujadas = %d, quería las 4", n)
	}
}

// El texto enriquecido viejo (/RV) manda sobre /V en Acrobat: si se queda, lo
// escrito no se ve.
func TestRellenarQuitaElTextoEnriquecidoViejo(t *testing.T) {
	obj := objetoDeCampo(t, rellenarVariado(t, map[string]string{"notas": "después"}), "notas")
	if _, queda := obj["RV"]; queda {
		t.Error("queda el /RV anterior")
	}
}

var reTm = regexp.MustCompile(`1 0 0 1 (-?[0-9.]+) (-?[0-9.]+) Tm`)

func equisDe(t *testing.T, dibujo string) []float64 {
	t.Helper()
	hallados := reTm.FindAllStringSubmatch(dibujo, -1)
	out := make([]float64, 0, len(hallados))
	for _, m := range hallados {
		x, err := strconv.ParseFloat(m[1], 64)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, x)
	}
	return out
}

// /Q 2 alinea a la derecha: una columna de importes pegados a la izquierda es un
// formulario mal rellenado aunque el dato esté bien.
func TestAlineacionALaDerecha(t *testing.T) {
	d := rellenarVariado(t, map[string]string{"importe": "12,50", "notas": "12,50"})
	_, derecha := dibujoDe(t, d, objetoDeCampo(t, d, "importe"))
	_, izquierda := dibujoDe(t, d, objetoDeCampo(t, d, "notas"))
	xd, xi := equisDe(t, derecha), equisDe(t, izquierda)
	// A la izquierda, a un punto del borde: el grosor del borde sin /BS, como PDFium.
	if len(xd) != 1 || len(xi) != 1 || xi[0] != 1 {
		t.Fatalf("x derecha=%v izquierda=%v", xd, xi)
	}
	// El campo mide 200: «12,50» a 10 puntos son unos 25, así que empieza pasado el 170.
	if xd[0] < 165 || xd[0] > 180 {
		t.Errorf("a la derecha empieza en x=%v; quería que acabara contra el borde derecho (200)", xd[0])
	}
}

// Comb: cada letra centrada en su casilla. El campo mide 180 y tiene 9: casillas
// de 20, así que las letras van de 20 en 20.
func TestCampoDeCasillasReparteLasLetras(t *testing.T) {
	d := rellenarVariado(t, map[string]string{"nif": "12345678Z"})
	_, dibujo := dibujoDe(t, d, objetoDeCampo(t, d, "nif"))
	xs := equisDe(t, dibujo)
	if len(xs) != 9 {
		t.Fatalf("letras colocadas = %d, quería 9 (una por casilla):\n%s", len(xs), dibujo)
	}
	for i, x := range xs {
		if casilla := int(x / 20); casilla != i {
			t.Errorf("la letra %d cae en la casilla %d (x=%v)", i, casilla, x)
		}
	}
}

// Un widget girado se dibuja en su sistema (ancho y alto cambiados) y una matriz
// lo lleva a su sitio: el texto corre a lo largo de la casilla, no cruzado.
func TestWidgetGiradoLlevaSuMatriz(t *testing.T) {
	d := rellenarVariado(t, map[string]string{"girado": "Vertical"})
	dict, _ := dibujoDe(t, d, objetoDeCampo(t, d, "girado"))
	bbox, _ := dict["BBox"].(pdfArray)
	matriz, _ := dict["Matrix"].(pdfArray)
	if len(bbox) != 4 || comoReal(bbox[2]) != 200 || comoReal(bbox[3]) != 20 {
		t.Errorf("/BBox = %v; el campo mide 20×200 y girado se dibuja en 200×20", bbox)
	}
	if len(matriz) != 6 || comoReal(matriz[1]) != 1 || comoReal(matriz[2]) != -1 || comoReal(matriz[4]) != 20 {
		t.Errorf("/Matrix = %v, quería [0 1 -1 0 20 0]", matriz)
	}
}

var reTf = regexp.MustCompile(`/SytueCampoF ([0-9.]+) Tf`)

// Con tamaño automático (0 en /DA) el texto se encoge hasta que cabe: un nombre
// largo cortado por el borde del campo es un dato perdido para quien lo imprime.
func TestTamanoAutomaticoSeAjustaAlAncho(t *testing.T) {
	tam := func(texto string) float64 {
		d := rellenarVariado(t, map[string]string{"estrecho": texto})
		_, dibujo := dibujoDe(t, d, objetoDeCampo(t, d, "estrecho"))
		m := reTf.FindStringSubmatch(dibujo)
		if m == nil {
			t.Fatalf("sin Tf:\n%s", dibujo)
		}
		v, _ := strconv.ParseFloat(m[1], 64)
		return v
	}
	corto, largo := tam("Ana"), tam("María de los Ángeles Fernández")
	if largo >= corto || largo < tamMinimoCampo {
		t.Errorf("tamaño corto=%v largo=%v; el largo tenía que encogerse (sin bajar de %v)", corto, largo, tamMinimoCampo)
	}
}

// Un formulario híbrido lleva los datos también en el XML del /XFA, y Acrobat y
// Foxit enseñan ESOS: al rellenar se quita, o allí se seguirían viendo los datos
// de antes. Uno dinámico no tiene páginas que rellenar, y se dice.
func TestFormularioXFA(t *testing.T) {
	xfa := `/XFA [(datasets) 4 0 R]`
	hibrido := reabrir(t, formularioVariado(t, "", xfa))
	if got := hibrido.FormularioXFA(); got != XFAHibrido {
		t.Fatalf("FormularioXFA = %q", got)
	}
	if got := reabrir(t, formularioVariado(t, "", "")).FormularioXFA(); got != "" {
		t.Fatalf("sin XFA: FormularioXFA = %q", got)
	}
	salida, err := RellenarFormularioPDF(hibrido, map[string]string{"notas": "hola"})
	if err != nil {
		t.Fatal(err)
	}
	d2 := reabrir(t, salida)
	if _, queda := d2.formulario()["XFA"]; queda {
		t.Error("el /XFA sigue en el formulario relleno: Acrobat enseñaría los datos viejos")
	}
	if c := campoDe(t, d2, "notas"); c.Valor != "hola" {
		t.Errorf("notas = %q", c.Valor)
	}

	dinamico := reabrir(t, formularioVariado(t, "/NeedsRendering true", xfa))
	if got := dinamico.FormularioXFA(); got != XFADinamico {
		t.Fatalf("FormularioXFA = %q", got)
	}
	if _, err := RellenarFormularioPDF(dinamico, map[string]string{"notas": "hola"}); !errors.Is(err, ErrXFADinamico) {
		t.Errorf("rellenar un XFA dinámico: err = %v", err)
	}
	if f := DescribeOperationError(ErrXFADinamico); f.Code != "pdf_xfa_dynamic" {
		t.Errorf("código = %q", f.Code)
	}
}

// Un fichero de medio kilobyte que declara una fila de mil cuatrocientos millones
// de columnas no puede reservar gigas (qpdf issue-1688c.pdf).
func TestPredictorNoReservaLoQueDeclaraElFichero(t *testing.T) {
	datos := []byte{1, 10, 20, 30, 40}
	out := aplicarPredictor(datos, 12, 1431655765, 3, 8)
	if len(out) != 4 {
		t.Fatalf("salida de %d bytes", len(out))
	}
}

// formularioDeEstados lleva casillas y radios cuyos estados marcados se leerían
// como un no: un grupo «Si»/«No», otro de «0», «1» y «2», una casilla cuyo estado
// marcado es «No», otra normal, de «Yes», y un grupo con /Opt («A» y «B») cuyos
// widgets se llaman «0» y «1», como los escribe Acrobat.
func formularioDeEstados(t *testing.T) *PDFDoc {
	t.Helper()
	ap := "<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length 18 >>\nstream\n0 g 0 0 14 14 re f\nendstream"
	widget := func(padre, x int, estado string) string {
		return fmt.Sprintf(`<< /Type /Annot /Subtype /Widget /Parent %d 0 R /Rect [%d 500 %d 514] /AS /Off /AP << /N << /%s 15 0 R /Off 15 0 R >> >> >>`,
			padre, x, x+14, estado)
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 8 0 R 12 0 R 13 0 R 16 0 R] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 600] /Contents 4 0 R ` +
			`/Annots [6 0 R 7 0 R 9 0 R 10 0 R 11 0 R 12 0 R 13 0 R 17 0 R 18 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /FT /Btn /Ff 49152 /T (respuesta) /V /Si /Kids [6 0 R 7 0 R] >>`,
		widget(5, 20, "Si"),
		widget(5, 60, "No"),
		`<< /FT /Btn /Ff 49152 /T (nivel) /Kids [9 0 R 10 0 R 11 0 R] >>`,
		widget(8, 100, "0"),
		widget(8, 140, "1"),
		widget(8, 180, "2"),
		`<< /Type /Annot /Subtype /Widget /FT /Btn /T (acepto) /Rect [20 400 34 414] /AS /Off /AP << /N << /No 15 0 R /Off 15 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /T (normal) /Rect [60 400 74 414] /AS /Off /AP << /N << /Yes 15 0 R /Off 15 0 R >> >> >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		ap,
		`<< /FT /Btn /Ff 49152 /T (conopt) /Opt [(A) (B)] /Kids [17 0 R 18 0 R] >>`,
		widget(16, 220, "0"),
		widget(16, 260, "1"),
	}
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

// TestEstadosQueSeLeenComoNo: el valor que es el nombre de un estado marcado del
// campo lo marca, aunque se lea como un no. Elegir «No» en un grupo «Si»/«No» lo
// apagaba entero, la opción «0» de un grupo de «0», «1» y «2» también, y la
// casilla cuyo estado marcado es «No» (issue15096.pdf de pdf.js) no se podía
// marcar con su propio nombre, que es lo que da un XFDF. Lo demás sigue igual:
// «No» en una casilla de «Yes», «Off» o vacío la apagan, y «si» enciende la que
// sea.
// VISTO EN ROJO: con esAfirmativo en vez de marca al elegir el estado, al
// aplicarlo y al dibujarlo.
func TestEstadosQueSeLeenComoNo(t *testing.T) {
	estados := func(d *PDFDoc, nombre string) (string, []string) {
		obj := objetoDeCampo(t, d, nombre)
		v, _ := obj["V"].(pdfName)
		hijos, _ := d.resolver(obj["Kids"]).(pdfArray)
		if len(hijos) == 0 {
			as, _ := obj["AS"].(pdfName)
			return string(v), []string{string(as)}
		}
		var out []string
		for _, h := range hijos {
			hd, _ := d.resolver(h).(pdfDict)
			as, _ := hd["AS"].(pdfName)
			out = append(out, string(as))
		}
		return string(v), out
	}
	casos := []struct {
		campo, valor, v string
		as              []string
		leido           string
	}{
		{"respuesta", "No", "No", []string{"Off", "No"}, "No"},
		{"respuesta", "Si", "Si", []string{"Si", "Off"}, "Si"},
		{"respuesta", "", "Off", []string{"Off", "Off"}, ""},
		{"respuesta", "Off", "Off", []string{"Off", "Off"}, ""},
		{"nivel", "0", "0", []string{"0", "Off", "Off"}, "0"},
		{"nivel", "2", "2", []string{"Off", "Off", "2"}, "2"},
		{"acepto", "No", "No", []string{"No"}, "No"},
		{"acepto", "si", "No", []string{"No"}, "No"},
		{"acepto", "", "Off", []string{"Off"}, ""},
		{"normal", "No", "Off", []string{"Off"}, ""},
		{"normal", "0", "Off", []string{"Off"}, ""},
		{"normal", "Off", "Off", []string{"Off"}, ""},
		{"normal", "si", "Yes", []string{"Yes"}, "Yes"},
		{"conopt", "B", "1", []string{"Off", "1"}, "B"},
		{"conopt", "0", "0", []string{"0", "Off"}, "A"},
		{"conopt", "", "Off", []string{"Off", "Off"}, ""},
	}
	for _, c := range casos {
		salida, err := RellenarFormularioPDF(formularioDeEstados(t), map[string]string{c.campo: c.valor})
		if err != nil {
			t.Fatalf("%s=%q: %v", c.campo, c.valor, err)
		}
		d := reabrir(t, salida)
		v, as := estados(d, c.campo)
		if v != c.v || !slices.Equal(as, c.as) {
			t.Errorf("%s=%q: /V %q y /AS %v; quería %q y %v", c.campo, c.valor, v, as, c.v, c.as)
		}
		if leido := campoDe(t, d, c.campo).Valor; leido != c.leido && (c.leido != "" || leido != "Off") {
			t.Errorf("%s=%q: releído %q, quería %q", c.campo, c.valor, leido, c.leido)
		}
	}
}

// iText, al añadir un hijo a un campo que ya tenía su widget, deja en /Kids los
// dos (cmp_addChildToFormFieldTest.pdf, de sus pruebas): el widget es del campo
// «raiz», y el hijo con /T es otro campo, «raiz.hijo», con su valor y su
// apariencia. Rellenar los dos perdía el del hijo, y rellenar el padre pintaba
// su valor también en el widget del hijo.
func TestCampoConWidgetYCampoHijo(t *testing.T) {
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /Contents 4 0 R /Annots [6 0 R 7 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /FT /Tx /T (raiz) /V (r) /Kids [6 0 R 7 0 R] /DA (/Helv 10 Tf 0 g) >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [10 350 200 370] >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (hijo) /V (h) /Parent 5 0 R /Rect [10 300 200 320] >>`,
	}
	original := pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs)
	for _, c := range []struct {
		valores     map[string]string
		padre, hijo string
	}{
		{map[string]string{"raiz": "Padre1"}, "Padre1", "h"},
		{map[string]string{"raiz.hijo": "Hijo2"}, "r", "Hijo2"},
		{map[string]string{"raiz": "Padre1", "raiz.hijo": "Hijo2"}, "Padre1", "Hijo2"},
	} {
		res, err := RellenarFormularioPDF(reabrir(t, original), c.valores)
		if err != nil {
			t.Fatal(err)
		}
		got := valoresDe(t, reabrir(t, res), "raiz", "raiz.hijo")
		if got["raiz"] != c.padre || got["raiz.hijo"] != c.hijo {
			t.Errorf("%v: leído %v", c.valores, got)
		}
		// Cada valor nuevo se pinta una vez: en el widget de su campo.
		texto := textos(t, res)[0]
		for _, v := range c.valores {
			if n := strings.Count(texto, v); n != 1 {
				t.Errorf("%v: %q se pinta %d veces en %q", c.valores, v, n, texto)
			}
		}
	}
}
