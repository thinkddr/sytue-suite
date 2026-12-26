// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// resumido es el resumen de los comentarios de `d`, abierto.
func resumido(t *testing.T, d *PDFDoc, o OpcionesResumen) *PDFDoc {
	t.Helper()
	out, err := ResumirComentariosPDF(d, o)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// dichoEn es el texto de una hoja, sin los saltos de línea.
func dichoEn(t *testing.T, d *PDFDoc, hoja int) string {
	t.Helper()
	txt, err := d.TextoPlano(hoja)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(txt), " ")
}

// enOrden falla si lo dicho no lleva esos trozos, uno detrás de otro.
func enOrden(t *testing.T, dicho string, trozos ...string) {
	t.Helper()
	resto := dicho
	for _, x := range trozos {
		_, detras, hay := strings.Cut(resto, x)
		if !hay {
			t.Fatalf("falta %q, en ese orden, en\n%s", x, dicho)
		}
		resto = detras
	}
}

const letraDePrueba = `/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >> >> >>`

// revisadoEntreTres son dos páginas con comentarios de tres personas y de dos días.
func revisadoEntreTres(t *testing.T) *PDFDoc {
	t.Helper()
	const texto = "BT /F1 10 Tf 14 TL 20 150 Td (El plazo es de treinta d\xedas natura-) Tj T* (les desde la firma.) Tj ET"
	return reabrir(t, pdfMinimo(t, "<< /Size 16 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R /PageLabels << /Nums [0 << /S /r >> 1 << /S /D >>] >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 200 200] >>`,
		`<< /Type /Page /Parent 2 0 R /Contents 5 0 R ` + letraDePrueba + ` /Annots [6 0 R 7 0 R 8 0 R 9 0 R 10 0 R 14 0 R] >>`,
		`<< /Type /Page /Parent 2 0 R /Contents 5 0 R ` + letraDePrueba + ` /Annots [11 0 R 12 0 R 13 0 R 15 0 R] >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(texto), texto),
		// La de más abajo va la primera en el fichero.
		`<< /Type /Annot /Subtype /Text /Rect [20 20 40 40] /T (Luis) /Contents (Falta la fecha) /M (D:20260302091500Z) >>`,
		`<< /Type /Annot /Subtype /Highlight /Rect [20 130 190 162] /T (ana) /M (D:20260301100000+01'00') /Contents (Son laborables) ` +
			`/QuadPoints [137 162 171 162 137 147 171 147 20 146 33 146 20 132 33 132] /C [1 0.8 0] >>`,
		`<< /Type /Annot /Subtype /Text /IRT 7 0 R /Rect [20 130 40 150] /T (Luis) /M (D:20260301120000Z) /Contents (Lo miro) >>`,
		`<< /Type /Annot /Subtype /Text /IRT 8 0 R /Rect [20 130 40 150] /T (ana) /Contents (Gracias) >>`,
		`<< /Type /Annot /Subtype /Text /IRT 7 0 R /Rect [0 0 0 0] /State (Accepted) /StateModel (Review) >>`,
		`<< /Type /Annot /Subtype /Square /Rect [20 20 100 60] /T (ana) /M (D:20260302080000Z) >>`,
		// Un texto que se reemplaza: la marca y el tachado, que va con ella.
		`<< /Type /Annot /Subtype /Caret /Rect [120 50 130 60] /Contents (nuevo) >>`,
		`<< /Type /Annot /Subtype /StrikeOut /IRT 12 0 R /RT /Group /Rect [32 147 58 162] /QuadPoints [32 162 58 162 32 147 58 147] >>`,
		`<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] /Contents (un enlace) >>`,
		`<< /Type /Annot /Subtype /Text /IRT 11 0 R /Rect [0 0 0 0] /State (None) /StateModel (Review) >>`,
	}))
}

func TestResumenDeComentarios(t *testing.T) {
	t.Parallel()
	d := revisadoEntreTres(t)
	rotulos := map[string]string{
		"titulo": "Comentarios de contrato", "pagina": "Página {n}", "anonimo": "Sin firmar", "sinfecha": "Sin fecha",
		"Highlight": "Resaltado", "Text": "Nota", "Square": "Rectángulo", "Accepted": "Aceptado",
	}
	for _, c := range []struct {
		agrupar string
		trozos  []string
	}{
		// Los números son los del documento, de arriba abajo, se agrupe como se agrupe.
		{"", []string{
			"Comentarios de contrato", "Página i (1)", "1 ana", "Resaltado · 2026-03-01 10:00 · Aceptado",
			"«naturales»", "Son laborables", "Luis · 2026-03-01 12:00", "Lo miro", "ana", "Gracias",
			"2 Luis", "Nota · 2026-03-02 09:15", "Falta la fecha",
			"Página 1 (2)", "3 ana", "Rectángulo · 2026-03-02 08:00 4 Sin firmar", "Caret", "«plazo»", "nuevo", "1 / 1",
		}},
		{"autor", []string{
			"ana", "1 ana", "Resaltado · Página i (1) · 2026", "3 ana", "Rectángulo · Página 1 (2) · 2026", "Luis", "2 Luis", "Sin firmar", "4 Sin firmar",
		}},
		{"fecha", []string{"2026-03-01", "1 ana", "2026-03-02", "3 ana", "2 Luis", "Sin fecha", "4 Sin firmar"}},
		{"tipo", []string{"Caret", "4 Sin firmar", "Nota", "2 Luis", "Rectángulo", "3 ana", "Resaltado", "1 ana"}},
	} {
		dicho := dichoEn(t, resumido(t, d, OpcionesResumen{Agrupar: c.agrupar, Rotulos: rotulos}), 0)
		t.Run(c.agrupar, func(t *testing.T) { enOrden(t, dicho, c.trozos...) })
		if strings.Count(dicho, "nuevo") != 1 || strings.Contains(dicho, "enlace") {
			t.Errorf("%q: sobra algo en\n%s", c.agrupar, dicho)
		}
	}
	juntos := resumido(t, d, OpcionesResumen{Agrupar: "pagina", Rotulos: rotulos})
	if a, b := dichoEn(t, juntos, 0), dichoEn(t, resumido(t, d, OpcionesResumen{Rotulos: rotulos}), 0); a != b {
		t.Errorf("por página:\n%s\n%s", a, b)
	}
	// Una respuesta a otra va más adentro, y las dos con su raya.
	frags, err := juntos.TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	donde := func(texto string) float64 {
		return frags[slices.IndexFunc(frags, func(f PDFFragmento) bool { return f.Texto == texto })].X
	}
	if a, b, c := donde("Son laborables"), donde("Lo miro"), donde("Gracias"); a >= b || b >= c {
		t.Errorf("sangrías: %v %v %v", a, b, c)
	}
	contenido, _ := juntos.contenidoDePagina(juntos.paginas[0])
	if n := strings.Count(string(contenido), "0.8 G 1 w"); n != 4 {
		t.Errorf("%d rayas", n)
	}
	// Sin palabras, en inglés.
	enOrden(t, dichoEn(t, resumido(t, d, OpcionesResumen{}), 0), "Comments", "Page i (1)", "Highlight", "Accepted", "Anonymous")
	if _, err := ResumirComentariosPDF(d, OpcionesResumen{Agrupar: "color"}); err == nil {
		t.Error("agrupar por color no da error")
	}
	if _, err := ResumirComentariosPDF(paginasDePrueba(t, 1), OpcionesResumen{}); err == nil {
		t.Error("un documento sin comentarios no da error")
	}
	// Solo los de unas páginas, con el número que tienen en el documento.
	for _, conPaginas := range []bool{false, true} {
		dicho := dichoEn(t, resumido(t, d, OpcionesResumen{Paginas: []int{1}, ConPaginas: conPaginas, Rotulos: rotulos}), 0)
		enOrden(t, dicho, "3 ana", "4 Sin firmar")
		if strings.Contains(dicho, "Falta la fecha") {
			t.Errorf("entra la otra página:\n%s", dicho)
		}
	}
	suelto := docConAnotaciones(t, `<< /Type /Annot /Subtype /Text /Contents (Uno) >>`)
	if _, err := ResumirComentariosPDF(suelto, OpcionesResumen{Paginas: []int{1}}); !strings.Contains(fmt.Sprintf("%#v", err), "pdf_no_comments") {
		t.Errorf("sin comentarios en esas páginas: %#v", err)
	}
}

// Dos respuestas que se contestan una a otra no cuelgan de ningún comentario: salen igual.
func TestElResumenNoPierdeUnHiloQueSeMuerdeLaCola(t *testing.T) {
	t.Parallel()
	d := docConAnotaciones(t,
		`<< /Type /Annot /Subtype /Text /Rect [10 10 30 30] /IRT 6 0 R /Contents (uno) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [50 50 70 70] /IRT 5 0 R /Contents (dos) >>`,
	)
	enOrden(t, dichoEn(t, resumido(t, d, OpcionesResumen{}), 0), "uno", "dos", "1 / 1")
	// Y dos a la misma altura, de izquierda a derecha.
	d = docConAnotaciones(t,
		`<< /Type /Annot /Subtype /Text /Rect [90 10 110 30] /Contents (derecha) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [50 10 70 30] /Contents (izquierda) >>`,
	)
	enOrden(t, dichoEn(t, resumido(t, d, OpcionesResumen{}), 0), "izquierda", "derecha")
}

// Los agrupados son uno, con lo que dice cada uno, y lo que contestan a cualquiera va debajo.
func TestElResumenDeUnGrupo(t *testing.T) {
	t.Parallel()
	d := docConAnotaciones(t,
		`<< /Type /Annot /Subtype /Square /Rect [10 10 30 30] /T (Ada) /Contents (principal) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [50 50 70 70] /IRT 5 0 R /RT /Group /T (Luis) /Contents (del grupo) >>`,
		`<< /Type /Annot /Subtype /Circle /Rect [50 10 70 30] /IRT 5 0 R /RT /Group >>`,
		`<< /Type /Annot /Subtype /Circle /Rect [50 10 70 30] /IRT 5 0 R /RT /Group /Contents (principal) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [50 50 70 70] /IRT 6 0 R /T (Eva) /Contents (vale) >>`,
		`<< /Type /Annot /Subtype /Square /Rect [90 10 99 30] /T (Leo) >>`,
		`<< /Type /Annot /Subtype /Text /Rect [90 10 99 30] /IRT 10 0 R /RT /Group /Contents (aparte) >>`,
	)
	dicho := dichoEn(t, resumido(t, d, OpcionesResumen{}), 0)
	enOrden(t, dicho, "1 Ada", "principal", "del grupo", "Eva", "vale", "2 Leo", "aparte", "1 / 1")
	if strings.Count(dicho, "principal") != 1 || strings.Contains(dicho, "Luis") {
		t.Errorf("se repite algo en\n%s", dicho)
	}
}

// Cada letra con la suya: lo que no trae la incrustada lo pone el lector, y lo que no sabe
// escribir nadie se dice.
func TestElResumenEnCualquierAlfabeto(t *testing.T) {
	t.Parallel()
	const todo = "Žluťoučký Ωμέγα срок שלום ✓ 你好请 これは日本語 한국어 𠮷 ①"
	con := func(texto string) *PDFDoc {
		return comentado(t, paginasDePrueba(t, 1), Anotacion{Tipo: AnotNota, Rect: [4]float64{10, 170, 30, 190}, Texto: texto, Autor: "李雷"})
	}
	r := resumido(t, con(todo+"\u200e\ufeff"), OpcionesResumen{})
	enOrden(t, dichoEn(t, r, 0), "李雷", todo, "1 / 1")
	if strings.Contains(dichoEn(t, r, 0), "?") {
		t.Error("hay un «?» sin que falte nada")
	}
	if got := letrasUsadas(r); got != "Identity-H Identity-H Identity-H UniGB-UTF16-H UniJIS-UTF16-H UniKS-UTF16-H" {
		t.Errorf("letras: %s", got)
	}
	// Un ideograma se dibuja distinto en cada idioma: la letra es la del suyo.
	for texto, tabla := range map[string]string{"日本語です": "UniJIS-UTF16-H", "中文": "UniGB-UTF16-H", "韓國어": "UniKS-UTF16-H"} {
		r := resumido(t, comentado(t, paginasDePrueba(t, 1), Anotacion{Tipo: AnotNota, Rect: [4]float64{9, 9, 30, 30}, Texto: texto}), OpcionesResumen{})
		if got := letrasUsadas(r); got != "Identity-H Identity-H "+tabla {
			t.Errorf("%s: %s", texto, got)
		}
	}
	largo := resumido(t, con(strings.Repeat("条款", 200)), OpcionesResumen{})
	letras, _ := largo.letrasDe(0, false)
	for _, l := range letras {
		if l.x1 > anchoPortada-margenPortada+0.1 {
			t.Fatalf("un renglón en chino se sale: %+v", l)
		}
	}
	// El hebreo, de derecha a izquierda y pegado a la derecha.
	r = resumido(t, con("שלום עולם"), OpcionesResumen{})
	frags, err := r.TextoDePagina(0)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(frags, func(f PDFFragmento) bool { return strings.Contains(f.Texto, "שלום עולם") })
	if i < 0 || frags[i].X < 450 {
		t.Errorf("el hebreo no va a la derecha: %+v", frags)
	}
	r = resumido(t, con("El cliente se llama שלום"), OpcionesResumen{})
	if frags, _ = r.TextoDePagina(0); !slices.ContainsFunc(frags, func(f PDFFragmento) bool { return strings.HasPrefix(f.Texto, "El cliente") && f.X < 90 }) {
		t.Errorf("un renglón en español con un nombre hebreo no va a la izquierda: %+v", frags)
	}
	// El árabe no lo sabe escribir ninguna, y el selector de un dibujo no es una letra.
	r = resumido(t, con("مرحبا ✓\uFE0F"), OpcionesResumen{Rotulos: map[string]string{"faltan": "hay letras que no"}})
	enOrden(t, dichoEn(t, r, 0), "✓ ????? hay letras que no")
}

// letrasUsadas son las tablas de las letras de la primera hoja.
func letrasUsadas(r *PDFDoc) string {
	recursos, _ := r.resolver(r.paginas[0].dict["Resources"]).(pdfDict)
	fuentes, _ := r.resolver(recursos["Font"]).(pdfDict)
	tablas := make([]string, 0, len(fuentes))
	for _, f := range fuentes {
		dict, _ := r.resolver(f).(pdfDict)
		tablas = append(tablas, fmt.Sprint(dict["Encoding"]))
	}
	slices.Sort(tablas)
	return strings.Join(tablas, " ")
}

// Con las páginas: solo las que tienen comentarios, con los suyos al lado y su número en el
// sitio de cada uno, también en una girada y con otra caja.
func TestResumenConLasPaginas(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90, 180, 270} {
		d := reabrir(t, pdfMinimo(t, "<< /Size 6 /Root 1 0 R >>", []string{
			`<< /Type /Catalog /Pages 2 0 R >>`,
			`<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 9 9] >>`,
			fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 400] /CropBox [100 100 300 200] /Rotate %d /Annots [5 0 R] >>`, giro),
			`<< /Type /Annot /Subtype /Square /Rect [150 120 190 160] /C [1 0 0] /IC [1 0 0] /Contents (mira) >>`,
		}))
		r := resumido(t, d, OpcionesResumen{ConPaginas: true, Rotulos: map[string]string{"titulo": strings.Repeat("larguísimo ", 40)}})
		if r.NumPaginas() != 1 {
			t.Fatalf("giro %d: %d hojas", giro, r.NumPaginas())
		}
		enOrden(t, dichoEn(t, r, 0), "larguísimo…", "mira", "1 / 1")
		img := pintada(t, r, 0)
		rojo := [4]int{1 << 30, 1 << 30}
		for y := range img.Rect.Dy() {
			for x := range img.Rect.Dx() {
				if img.RGBAAt(x, y) == (color.RGBA{255, 0, 0, 255}) {
					rojo = [4]int{min(rojo[0], x), min(rojo[1], y), max(rojo[2], x), max(rojo[3], y)}
				}
			}
		}
		// La caja es de 200 × 100, o de 100 × 200 si va de lado, y ocupa su sitio entero.
		ancho, alto := medidaVista(d.paginas[1])
		s := min((altoPortada-3*margenResumen-columnaResumen)/ancho, (anchoPortada-2*margenResumen-16)/alto)
		if quiere := 2 * 40 * s; float64(rojo[2]-rojo[0]) < quiere-8 || float64(rojo[2]-rojo[0]) > quiere+8 {
			t.Errorf("giro %d: lo rojo es %v; quería %.0f de lado", giro, rojo, quiere)
		}
		// Su número, oscuro, encima de la esquina de arriba a la izquierda.
		if c := img.RGBAAt(rojo[0]-8, rojo[1]-6); c.R > 60 {
			t.Errorf("giro %d: no hay número en la esquina, sino %v", giro, c)
		}
	}
}

// Los números de varios comentarios en el mismo sitio no se tapan ni se salen de la página.
func TestLosNumerosDelResumenNoSeTapan(t *testing.T) {
	t.Parallel()
	anots := make([]Anotacion, 0, 60)
	for range 60 {
		anots = append(anots, Anotacion{Tipo: AnotRectangulo, Rect: [4]float64{199.5, 180, 200, 200}, Color: [3]float64{1, 0, 0}, Grosor: 1})
	}
	r := resumido(t, comentado(t, paginasDePrueba(t, 1), anots...), OpcionesResumen{ConPaginas: true})
	letras, err := r.letrasDe(0, false)
	if err != nil {
		t.Fatal(err)
	}
	papel := rectEn(encajarPagina(paginasDePrueba(t, 1).paginas[0], margenResumen, margenResumen,
		altoPortada-3*margenResumen-columnaResumen, anchoPortada-2*margenResumen-16), [4]float64{0, 0, 200, 200})
	// De cada uno, el centro de sus cifras: las de un mismo número van seguidas.
	var puestos [][2]float64
	for n, resto := 1, letras; n <= 60; n++ {
		cifras := strconv.Itoa(n)
		i := slices.IndexFunc(resto, func(l letraColocada) bool { return l.tam == 7 && l.texto == cifras[:1] })
		if i < 0 {
			t.Fatalf("falta el %d", n)
		}
		c := [2]float64{(resto[i].x0 + resto[i+len(cifras)-1].x1) / 2, resto[i].y0}
		resto = resto[i+len(cifras):]
		if c[0] < papel[0]+4 || c[0] > papel[2]-4 || c[1] < papel[1]+2.9 || c[1] > papel[3]-7.9 {
			t.Errorf("el %d se sale: %v", n, c)
		}
		for k, o := range puestos {
			if math.Abs(o[1]-c[1]) < altoDeNumero && math.Abs(o[0]-c[0]) < altoDeNumero {
				t.Errorf("el %d tapa al %d", n, k+1)
			}
		}
		puestos = append(puestos, c)
	}
}

// Una respuesta no se dibuja en la página: cada una ponía una nota encima de lo comentado. Un
// tachado que va con su marca, sí.
func TestUnaRespuestaNoSeDibujaEnLaPagina(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		que, extra string
		seVe       bool
	}{
		{"suelta", "", true},
		{"respuesta", "/IRT 5 0 R", false},
		{"respuesta dicha", "/IRT 5 0 R /RT /R", false},
		{"del grupo", "/IRT 5 0 R /RT /Group", true},
	} {
		d := docConAnotaciones(t, `<< /Type /Annot /Subtype /Popup /Rect [0 0 9 9] >>`,
			`<< /Type /Annot /Subtype /Square /Rect [100 100 150 150] /IC [1 0 0] `+c.extra+` >>`)
		if got := pintada(t, d, 0).RGBAAt(250, 150).G == 0; got != c.seVe {
			t.Errorf("%s: se ve %v", c.que, got)
		}
	}
}

// Un comentario en árabe sin su dibujo no impide el resumen, aunque no se pueda aplanar.
func TestElResumenConPaginasNoSeNiegaPorUnaLetra(t *testing.T) {
	t.Parallel()
	d := docConAnotaciones(t, `<< /Type /Annot /Subtype /FreeText /Rect [10 10 90 30] /DA (/Helv 9 Tf) /Contents <FEFF06450631062D> /T (Omar) >>`,
		`<< /Type /Annot /Subtype /Square /Rect [100 100 150 150] /IC [1 0 0] >>`)
	if _, err := AplanarAnotacionesPDF(d); err == nil {
		t.Fatal("aplanar ya sabe escribirlo: la prueba no prueba nada")
	}
	r := resumido(t, d, OpcionesResumen{ConPaginas: true})
	enOrden(t, dichoEn(t, r, 0), "Omar", "???", "could not be written")
	hayRojo := false
	for img, i := pintada(t, r, 0), 0; i < len(img.Pix); i += 4 {
		hayRojo = hayRojo || img.Pix[i] == 255 && img.Pix[i+1] == 0
	}
	if !hayRojo {
		t.Error("lo que sí se sabe dibujar no está")
	}
}

// Muchos comentarios largos siguen en otra hoja, y ningún autor se queda solo al pie.
func TestElResumenSigueEnOtraHoja(t *testing.T) {
	t.Parallel()
	anots := make([]Anotacion, 0, 40)
	for i := range 40 {
		anots = append(anots, Anotacion{
			Tipo: AnotNota, Rect: [4]float64{10, 170, 30, 190}, Autor: fmt.Sprintf("Autor%d.", i+1),
			Texto: strings.Repeat("palabra ", 20+i%7*9) + fmt.Sprintf("fin%d.", i+1),
		})
	}
	d := comentado(t, paginasDePrueba(t, 1), anots...)
	for i := range anots {
		out, err := ResponderAAnotacionPDF(d, i, strings.Repeat("palabra ", 1+i%4), fmt.Sprintf("Autor%d.", len(anots)+i+1))
		if err != nil {
			t.Fatal(err)
		}
		d = reabrir(t, out)
	}
	for _, conPaginas := range []bool{false, true} {
		r := resumido(t, d, OpcionesResumen{ConPaginas: conPaginas})
		if r.NumPaginas() < 3 {
			t.Fatalf("%d hojas", r.NumPaginas())
		}
		var todo string
		for i := range r.NumPaginas() {
			dicho := dichoEn(t, r, i)
			todo += dicho
			for k := range 2 * len(anots) {
				autor := fmt.Sprintf("Autor%d.", k+1)
				if _, detras, hay := strings.Cut(dicho, autor); hay && !strings.Contains(detras, "palabra") {
					t.Errorf("hoja %d: %s se queda solo al pie", i+1, autor)
				}
			}
			letras, _ := r.letrasDe(i, false)
			antes := 0.0
			for _, l := range letras {
				if l.y0 < 20 || l.y0 > r.paginas[i].Alto-20 || l.x1 > r.paginas[i].Ancho-margenResumen {
					t.Fatalf("hoja %d: %+v se sale", i+1, l)
				}
				if l.texto == "p" && l.tam == 9.5 { // el renglón de cada «palabra» que empieza
					if baja := antes - l.y0; baja > 1 && baja < 14.9 && math.Abs(baja-1.35*9.5) > 0.1 {
						t.Fatalf("hoja %d: un renglón baja %v", i+1, baja)
					}
					antes = l.y0
				}
			}
			if conPaginas && fmt.Sprint(formaDe(r, i)) != fmt.Sprint(formaDe(r, 0)) {
				t.Errorf("hoja %d: la misma página, escrita otra vez", i+1)
			}
		}
		for k := range anots {
			if fin := fmt.Sprintf("fin%d.", k+1); strings.Count(todo, fin) != 1 {
				t.Errorf("con páginas %v: %s sale %d veces", conPaginas, fin, strings.Count(todo, fin))
			}
		}
	}
}

// formaDe es el dibujo de la página del documento en esa hoja del resumen.
func formaDe(r *PDFDoc, hoja int) any {
	recursos, _ := r.resolver(r.paginas[hoja].dict["Resources"]).(pdfDict)
	formas, _ := r.resolver(recursos["XObject"]).(pdfDict)
	return formas["P"]
}

func TestElResumenDiceLaPaginaPorSuNumero(t *testing.T) {
	t.Parallel()
	for rotulos, quiere := range map[string]string{
		"": "Page 1", `<< /Nums [0 << /S /D >>] >>`: "Page 1", `<< /Nums [0 << /St 3 >>] >>`: "Page 1", `<< /Nums [0 << /S /r >>] >>`: "Page i (1)",
	} {
		r := &resumen{rotulos: conRotulos(t, rotulos, 1).Rotulos()}
		if got := r.nombreDePagina(0); got != quiere {
			t.Errorf("%s: %q; quería %q", rotulos, got, quiere)
		}
	}
}

// Lo marcado en hebreo se lee al derecho aunque esté escrito como se ve, y no se copia un
// capítulo entero.
func TestLoMarcadoDelResumen(t *testing.T) {
	t.Parallel()
	letras := func(s string, avance float64) []letraColocada {
		out := make([]letraColocada, 0, len(s))
		x := 100.0
		for _, r := range s {
			out = append(out, letraColocada{texto: string(r), caja: [4]float64{x, 0, x + 5, 10}, x0: x, x1: x + 5, dirX: 1, tam: 10})
			x += avance
		}
		return out
	}
	todo := []float64{-9999, 10, 9999, 10, -9999, 0, 9999, 0}
	for _, c := range []struct {
		s      string
		avance float64
	}{{"םולש", 5}, {"שלום", -5}} {
		if got := textoEnCuadros(letras(c.s, c.avance), todo); got != "שלום" {
			t.Errorf("%s: %q", c.s, got)
		}
	}
	if got := []rune(resumirMarcado(textoEnCuadros(letras(strings.Repeat("a", 1000), 5), todo))); len(got) != maxTextoMarcado+1 || got[maxTextoMarcado] != '…' {
		t.Errorf("%d letras", len(got))
	}
}

// Las capas apagadas siguen apagadas, y del catálogo no viene nada más.
func TestElResumenNoEnsenaLasCapasApagadas(t *testing.T) {
	t.Parallel()
	const contenido = "/OC /Oculta BDC 1 0 0 rg 0 0 200 200 re f EMC"
	d := reabrir(t, pdfMinimo(t, "<< /Size 7 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [6 0 R] /D << /OFF [6 0 R] >> >> /OpenAction [3 0 R /Fit] /Lang (es) >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R /Annots [5 0 R] /Resources << /Properties << /Oculta 6 0 R >> >> >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(contenido), contenido),
		`<< /Type /Annot /Subtype /Text /Rect [10 10 30 30] /Contents (nota) >>`,
		`<< /Type /OCG /Name (Oculta) >>`,
	}))
	r := resumido(t, d, OpcionesResumen{ConPaginas: true})
	img := pintada(t, r, 0)
	if c := img.RGBAAt(500, 600); c.G != 255 {
		t.Errorf("se ve la capa apagada: %v", c)
	}
	lista := resumido(t, d, OpcionesResumen{})
	if lista.catalogo()["OCProperties"] != nil {
		t.Error("la lista se lleva las capas, que no usa")
	}
	for _, r := range []*PDFDoc{r, lista} {
		if r.catalogo()["OpenAction"] != nil || r.catalogo()["Lang"] != nil {
			t.Errorf("el resumen se lleva cosas del documento: %v", r.catalogo())
		}
	}
}

// Protegido como el documento, y sin decir nada de su PDF/A.
func TestElResumenDeUnoProtegido(t *testing.T) {
	t.Parallel()
	cifrado, err := ProtegerPDF(revisadoEntreTres(t), OpcionesProteccion{ContrasenaUsuario: "abre", ContrasenaDueno: "manda", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	d, err := LeerPDFConClave(cifrado, "abre")
	if err != nil {
		t.Fatal(err)
	}
	for _, conPaginas := range []string{"", "1"} {
		r, err := ApplyToolOperation(d, map[string]string{"op": "resumir-comentarios", "conpaginas": conPaginas, "rotulos": `{"titulo":"Mis notas"}`})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := LeerPDF(r.Data); err == nil {
			t.Error("el resumen de un documento con contraseña se abre sin ella")
		}
		abierto, err := LeerPDFConClave(r.Data, "abre")
		if err != nil {
			t.Fatal(err)
		}
		enOrden(t, dichoEn(t, abierto, 0), "Mis notas", "Son laborables")
		if p := abierto.paginas[0]; (p.Ancho > p.Alto) != (conPaginas == "1") {
			t.Errorf("conpaginas=%q: hoja de %v × %v", conPaginas, p.Ancho, p.Alto)
		}
		if !r.NewDocument {
			t.Error("dice que es el mismo documento")
		}
	}
	for campo, valor := range map[string]string{"rotulos": "{", "agrupar": "color"} {
		if _, err := ApplyToolOperation(d, map[string]string{"op": "resumir-comentarios", campo: valor}); err == nil {
			t.Errorf("%s=%s no da error", campo, valor)
		}
	}
}
