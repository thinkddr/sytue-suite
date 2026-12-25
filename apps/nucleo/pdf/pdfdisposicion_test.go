// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
)

func disponer(t *testing.T, op string, campos map[string]string, docs ...*PDFDoc) *PDFDoc {
	t.Helper()
	out, err := ApplyPageLayout(op, campos, docs...)
	if err != nil {
		t.Fatalf("%s %v: %v", op, campos, err)
	}
	return reabrir(t, out)
}

// hojasDichas es paginasDichas para hojas con varias páginas, separadas por «|».
func hojasDichas(t *testing.T, d *PDFDoc) string {
	t.Helper()
	dichas := make([]string, d.NumPaginas())
	for i := range dichas {
		txt, err := d.TextoPlano(i)
		if err != nil {
			t.Fatal(err)
		}
		dichas[i] = strings.ReplaceAll(txt, " pagina ", "")
	}
	return strings.Join(dichas, "|")
}

func TestIntercalarAlternaYConservaLosDos(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ invertir, paginas, indice string }{
		{
			"", "uno1 dos1 uno2 dos2 uno3 dos3 uno4 dos4",
			"uno portada:0 uno capitulo:2 >uno apartado:4 uno anexo:6 dos portada:1 dos capitulo:3 >dos apartado:5 dos anexo:7",
		},
		{
			"1", "uno1 dos4 uno2 dos3 uno3 dos2 uno4 dos1",
			"uno portada:0 uno capitulo:2 >uno apartado:4 uno anexo:6 dos portada:7 dos capitulo:5 >dos apartado:3 dos anexo:1",
		},
	} {
		d := disponer(t, PageInterleave, map[string]string{"invertir": c.invertir},
			libroDePrueba(t, "uno", "es"), libroDePrueba(t, "dos", "en"))
		if got := paginasDichas(t, d); got != c.paginas {
			t.Errorf("invertir=%q: %s; quería %s", c.invertir, got, c.paginas)
		}
		if got := indiceEscrito(d); got != c.indice {
			t.Errorf("invertir=%q: marcadores\n%s; quería\n%s", c.invertir, got, c.indice)
		}
		if got := adjuntosEscritos(d); len(got) != 2 {
			t.Errorf("adjuntos %v; quería los de los dos", got)
		}
	}
}

// Un taco de anversos puede tener una hoja más que el de reversos.
func TestIntercalarDejaLoQueSobraDetras(t *testing.T) {
	t.Parallel()
	corto, err := ExtraerPaginasPDF(libroDePrueba(t, "dos", "es"), []int{0})
	if err != nil {
		t.Fatal(err)
	}
	d := disponer(t, PageInterleave, nil, libroDePrueba(t, "uno", "es"), reabrir(t, corto))
	if got, want := paginasDichas(t, d), "uno1 dos1 uno2 uno3 uno4"; got != want {
		t.Errorf("%s; quería %s", got, want)
	}
}

// apaisadaDePrueba son `n` páginas de 400×200 vistas, con un enlace y una nota en cada mitad.
func apaisadaDePrueba(t *testing.T, giro int) *PDFDoc {
	t.Helper()
	// Girada 90, lo que se ve a la izquierda es lo de abajo del papel.
	media := map[int]string{0: "0 0 400 200", 90: "0 0 200 400", 180: "0 0 400 200", 270: "0 0 200 400"}[giro]
	izq := map[int]string{0: "20 20 60 60", 90: "20 20 60 60", 180: "340 20 380 60", 270: "20 340 60 380"}[giro]
	der := map[int]string{0: "340 20 380 60", 90: "20 340 60 380", 180: "20 20 60 60", 270: "20 20 60 60"}[giro]
	return reabrir(t, pdfMinimo(t, "<< /Size 8 /Root 1 0 R >>", []string{
		`<< /Type /Catalog /Pages 2 0 R /Lang (es) >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [%s] /Rotate %d /Annots [4 0 R 5 0 R 6 0 R 7 0 R] >>`, media, giro),
		`<< /Type /Annot /Subtype /Square /P 3 0 R /Rect [` + izq + `] /Contents (izquierda) >>`,
		`<< /Type /Annot /Subtype /Square /P 3 0 R /Rect [` + der + `] /Contents (derecha) >>`,
		// La respuesta se dibuja en la otra mitad, pero va con su nota.
		`<< /Type /Annot /Subtype /Text /P 3 0 R /IRT 5 0 R /Rect [` + izq + `] /Contents (respuesta) >>`,
		`<< /Type /Annot /Subtype /Popup /P 3 0 R /Parent 4 0 R /Rect [` + der + `] >>`,
	}))
}

func TestPartirCortaPorLoQueSeVe(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90, 180, 270} {
		for _, derecha := range []string{"", "1"} {
			d := disponer(t, PageSplit, map[string]string{"derecha": derecha, "corte": "25"}, apaisadaDePrueba(t, giro))
			if d.NumPaginas() != 2 {
				t.Fatalf("giro %d: %d páginas", giro, d.NumPaginas())
			}
			anchos := []float64{100, 300}
			dice := []string{"izquierda", "derecha respuesta"}
			if derecha == "1" {
				slices.Reverse(anchos)
				slices.Reverse(dice)
			}
			for i := range 2 {
				p, err := d.Pagina(i)
				if err != nil {
					t.Fatal(err)
				}
				if math.Abs(p.Ancho-anchos[i]) > 0.01 || p.Alto != 200 || p.Rotacion != giro {
					t.Errorf("giro %d derecha=%q página %d: %gx%g girada %d; quería %gx200", giro, derecha, i+1, p.Ancho, p.Alto, p.Rotacion, anchos[i])
				}
				var textos []string
				for _, a := range d.AnotacionesDelDocumento() {
					if a.Pagina == i {
						textos = append(textos, a.Texto)
					}
				}
				if got := strings.Join(textos, " "); got != dice[i] {
					t.Errorf("giro %d derecha=%q página %d: notas %q; quería %q", giro, derecha, i+1, got, dice[i])
				}
				anots, _ := d.resolver(p.dict["Annots"]).(pdfArray)
				for _, a := range anots {
					dict, _ := d.resolver(a).(pdfDict)
					if ref, _ := dict["P"].(pdfRef); ref.Num != p.num {
						t.Errorf("giro %d: una nota de la página %d dice que está en otra", giro, i+1)
					}
				}
			}
		}
	}
}

// Solo se parten las apaisadas o las pedidas, y el documento sigue siendo el mismo.
func TestPartirConservaElDocumento(t *testing.T) {
	t.Parallel()
	d := disponer(t, PageSplit, map[string]string{"paginas": "2"}, libroDePrueba(t, "uno", "es"))
	if d.NumPaginas() != 5 {
		t.Fatalf("%d páginas; quería 5", d.NumPaginas())
	}
	if got, want := indiceEscrito(d), "uno portada:0 uno capitulo:1 >uno apartado:3 uno anexo:4"; got != want {
		t.Errorf("marcadores %s; quería %s", got, want)
	}
	if got := adjuntosEscritos(d); len(got) != 1 {
		t.Errorf("adjuntos %v", got)
	}
	if l, _ := d.catalogo()["Lang"].(pdfString); string(l) != "es" {
		t.Errorf("idioma %q", l)
	}
	if _, err := ApplyPageLayout(PageSplit, nil, libroDePrueba(t, "uno", "es")); err == nil {
		t.Error("sin páginas apaisadas hay que decir cuáles")
	}
}

// Una nota cuyo centro no cae en ningún trozo no se pierde: va con el último.
func TestPartirNoPierdeLoQueCaeFuera(t *testing.T) {
	t.Parallel()
	d := disponer(t, PageSplit, nil, reabrir(t, pdfMinimo(t, "<< /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 400 200] /Annots [4 0 R] >>",
		"<< /Type /Annot /Subtype /Text /P 3 0 R /Rect [-40 180 -20 200] /Contents (al margen) >>",
	})))
	if notas := d.AnotacionesDelDocumento(); len(notas) != 1 || notas[0].Pagina != 1 || notas[0].Texto != "al margen" {
		t.Errorf("quedan %+v", notas)
	}
}

func TestVariasPorHojaOrdenaYConservaLosEnlaces(t *testing.T) {
	t.Parallel()
	d := disponer(t, PageSheets, map[string]string{"porhoja": "2"}, libroDePrueba(t, "uno", "es"))
	if got, want := hojasDichas(t, d), "uno1 uno2|uno3 uno4"; got != want {
		t.Errorf("%q; quería %q", got, want)
	}
	if got, want := indiceEscrito(d), "uno portada:0 uno capitulo:0 >uno apartado:1 uno anexo:1"; got != want {
		t.Errorf("marcadores %s; quería %s", got, want)
	}
	enlaces := d.EnlacesDelDocumento()
	if len(enlaces) != 1 || enlaces[0].Pagina != 0 || enlaces[0].Destino != 1 {
		t.Fatalf("enlaces %+v; quería uno de la hoja 1 a la 2", enlaces)
	}
	if d.formulario() != nil || d.arbolDeEtiquetas() != nil {
		t.Error("ni el formulario ni las etiquetas pueden viajar")
	}
	if got := adjuntosEscritos(d); len(got) != 1 {
		t.Errorf("adjuntos %v", got)
	}
}

// Un folleto se dobla: la última y la primera en la misma cara, y en blanco lo que falte.
func TestFolletoOrdenaParaDoblar(t *testing.T) {
	t.Parallel()
	seis, err := InsertarPaginasPDF(libroDePrueba(t, "uno", "es"), Insercion{Tras: 4, Otros: []*PDFDoc{libroDePrueba(t, "dos", "es")}, DeOtros: [][]int{{0, 1}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		que  string
		doc  *PDFDoc
		dice string
	}{
		{"cuatro", libroDePrueba(t, "uno", "es"), "uno4 uno1|uno2 uno3"},
		{"seis", reabrir(t, seis), "uno1|uno2|dos2 uno3|uno4 dos1"},
	} {
		d := disponer(t, PageSheets, map[string]string{"folleto": "1", "porhoja": "9"}, c.doc)
		if got := hojasDichas(t, d); got != c.dice {
			t.Errorf("%s: %q; quería %q", c.que, got, c.dice)
		}
	}
}

// La hoja es la de la primera página, puesta como salgan más grandes, y cada página se ve
// derecha aunque el papel vaya girado.
func TestLaHojaQueMejorCabe(t *testing.T) {
	t.Parallel()
	dePie := PDFPagina{Caja: [4]float64{0, 0, 600, 800}}
	girada := PDFPagina{Caja: [4]float64{10, 20, 810, 620}, Rotacion: 90}
	for _, c := range []struct {
		p               PDFPagina
		n               int
		folleto         bool
		papel           [2]float64
		columnas, filas int
	}{
		{dePie, 2, false, [2]float64{800, 600}, 2, 1},
		{dePie, 4, false, [2]float64{600, 800}, 2, 2},
		{dePie, 6, false, [2]float64{800, 600}, 3, 2},
		{dePie, 2, true, [2]float64{800, 600}, 2, 1},
		{girada, 2, false, [2]float64{800, 600}, 2, 1},
	} {
		papel, col, fil := hojaQueMejorCabe(c.p, c.n, c.folleto)
		if papel != c.papel || col != c.columnas || fil != c.filas {
			t.Errorf("%d de %v: %v %dx%d; quería %v %dx%d", c.n, c.p.Caja, papel, col, fil, c.papel, c.columnas, c.filas)
		}
	}
	// La esquina de arriba a la izquierda de lo que se ve va arriba a la izquierda.
	for _, p := range []PDFPagina{dePie, girada} {
		m := encajarPagina(p, 0, 0, 600, 800)
		aPagina, _ := matrizBase(p).inversa()
		x, y := puntoEn(aPagina, 0, 0)
		if gx, gy := puntoEn(m, x, y); math.Abs(gx) > 0.01 || math.Abs(gy-800) > 0.01 {
			t.Errorf("rotación %d: la esquina cae en %g,%g", p.Rotacion, gx, gy)
		}
	}
}

func TestDisponerRechazaLoImposible(t *testing.T) {
	t.Parallel()
	uno := libroDePrueba(t, "uno", "es")
	for _, c := range []struct {
		op     string
		campos map[string]string
		docs   []*PDFDoc
	}{
		{PageInterleave, nil, []*PDFDoc{uno}},
		{PageSplit, map[string]string{"paginas": "9"}, []*PDFDoc{uno}},
		{PageSplit, map[string]string{"paginas": "1", "corte": "5"}, []*PDFDoc{uno}},
		{PageSplit, map[string]string{"paginas": "1", "corte": "NaN"}, []*PDFDoc{uno}},
		{PageSheets, map[string]string{"porhoja": "3"}, []*PDFDoc{uno}},
		{PageSheets, map[string]string{"porhoja": "1000000000"}, []*PDFDoc{uno}},
		{PageSheets, nil, []*PDFDoc{uno, uno}},
		{"otra", nil, []*PDFDoc{uno}},
	} {
		_, err := ApplyPageLayout(c.op, c.campos, c.docs...)
		if _, ok := errors.AsType[*InputError](err); !ok {
			t.Errorf("%s %v: %v; quería un error de entrada", c.op, c.campos, err)
		}
	}
}

// Extraer con un giro por página es el organizador entero: ordenar, duplicar, quitar y girar.
func TestExtraerConUnGiroPorPagina(t *testing.T) {
	t.Parallel()
	out, err := ApplyPageOperation("extraer", "3,1,1", "90,0,270", libroDePrueba(t, "uno", "es"))
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	if got := paginasDichas(t, d); got != "uno3 uno1 uno1" {
		t.Errorf("páginas %s", got)
	}
	for i, quiere := range []int{90, 0, 270} {
		if p, _ := d.Pagina(i); p.Rotacion != quiere {
			t.Errorf("página %d girada %d; quería %d", i+1, p.Rotacion, quiere)
		}
	}
	if _, err := ApplyPageOperation("extraer", "1-3", "90,0", libroDePrueba(t, "uno", "es")); err == nil {
		t.Error("dos giros para tres páginas no dicen nada")
	}
}

// En una cuadrícula los trozos van como se lee, y ninguno pisa a otro ni deja nada fuera: giradas o
// no, juntos son la página.
func TestPartirEnCuadricula(t *testing.T) {
	t.Parallel()
	for _, giro := range []int{0, 90, 180, 270} {
		d := apaisadaDePrueba(t, giro)
		entera, err := d.Pagina(0)
		if err != nil {
			t.Fatal(err)
		}
		base := matrizBase(entera)
		for _, c := range []struct {
			corte  CorteDePaginas
			vistos string
		}{
			{CorteDePaginas{Columnas: 3, Filas: 2}, "0,0 133,0 267,0 0,100 133,100 267,100"},
			{CorteDePaginas{Columnas: 3, Filas: 2, Derecha: true}, "267,0 133,0 0,0 267,100 133,100 0,100"},
			{CorteDePaginas{Columnas: 1, Filas: 2, Corte: 0.25}, "0,0 0,50"},
			{CorteDePaginas{Columnas: 2, Filas: 2, Corte: 0.25}, "0,0 100,0 0,50 100,50"},
		} {
			var vistos []string
			superficie := 0.0
			for _, caja := range c.corte.trozos(entera) {
				x0, y0 := puntoEn(base, caja[0], caja[1])
				x1, y1 := puntoEn(base, caja[2], caja[3])
				vistos = append(vistos, fmt.Sprintf("%.0f,%.0f", min(x0, x1), min(y0, y1)))
				superficie += (caja[2] - caja[0]) * (caja[3] - caja[1])
			}
			if got := strings.Join(vistos, " "); got != c.vistos {
				t.Errorf("giro %d %+v: los trozos empiezan en %s; quería %s", giro, c.corte, got, c.vistos)
			}
			if math.Abs(superficie-400*200) > 0.01 {
				t.Errorf("giro %d %+v: los trozos suman %g", giro, c.corte, superficie)
			}
		}
		partida := disponer(t, PageSplit, map[string]string{"columnas": "4", "filas": "2"}, d)
		if n := partida.NumPaginas(); n != 8 {
			t.Fatalf("giro %d: %d páginas; quería 8", giro, n)
		}
		if n := len(partida.AnotacionesDelDocumento()); n != len(d.AnotacionesDelDocumento()) {
			t.Errorf("giro %d: %d notas entre todos los trozos", giro, n)
		}
	}
}

// Sin decir cuáles, en una cuadrícula se parten todas: las apaisadas son cosa de los libros
// escaneados a doble página.
func TestPartirTodasEnFilas(t *testing.T) {
	t.Parallel()
	d := disponer(t, PageSplit, map[string]string{"columnas": "1", "filas": "2"}, libroDePrueba(t, "uno", "es"))
	if d.NumPaginas() != 8 {
		t.Errorf("%d páginas; quería 8", d.NumPaginas())
	}
	if d = disponer(t, PageSplit, map[string]string{"columnas": "2", "filas": "2"}, libroDePrueba(t, "uno", "es")); d.NumPaginas() != 16 {
		t.Errorf("en cuatro, %d páginas; quería 16", d.NumPaginas())
	}
	for _, campos := range []map[string]string{
		{"columnas": "1", "filas": "1"}, {"columnas": "11"}, {"filas": "0"}, {"filas": "dos"},
	} {
		if _, err := ApplyPageLayout(PageSplit, campos, libroDePrueba(t, "uno", "es")); err == nil {
			t.Errorf("%v tenía que rechazarse", campos)
		}
	}
	if _, err := PartirPaginasPDF(apaisadaDePrueba(t, 0), make([]int, 101), CorteDePaginas{Columnas: 10, Filas: 10}); err == nil {
		t.Error("más de diez mil páginas tenían que rechazarse")
	}
	for _, corte := range []CorteDePaginas{{Columnas: 11, Filas: 1}, {Columnas: 1, Filas: 11}} {
		if _, err := PartirPaginasPDF(apaisadaDePrueba(t, 0), nil, corte); err == nil {
			t.Errorf("%+v tenía que rechazarse", corte)
		}
	}
}
