// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func ponerIndice(t *testing.T, d *PDFDoc, o PaginaDeIndice) *PDFDoc {
	t.Helper()
	out, err := PonerPaginaDeIndicePDF(d, o)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// trozoVisto es un texto y su caja en la página como se ve, desde arriba a la izquierda.
type trozoVisto struct {
	texto string
	caja  [4]float64
}

func trozosVistos(t *testing.T, d *PDFDoc, pagina int) []trozoVisto {
	t.Helper()
	p := d.paginas[pagina]
	contenido, err := d.contenidoDePagina(p)
	if err != nil {
		t.Fatal(err)
	}
	textos := d.textosQueSeLeen(p, contenido, nil)
	out := make([]trozoVisto, 0, len(textos))
	for _, x := range textos {
		v := trozoVisto{caja: rectEn(matrizBase(p), x.caja())}
		for _, l := range x.letras {
			v.texto += l.texto
		}
		out = append(out, v)
	}
	return out
}

// indiceDibujado es lo que se lee dentro de cada enlace de una página, y a dónde lleva.
func indiceDibujado(t *testing.T, d *PDFDoc, pagina int) string {
	t.Helper()
	trozos := trozosVistos(t, d, pagina)
	var out []string
	for _, l := range d.EnlacesDelDocumento() {
		if l.Pagina != pagina {
			continue
		}
		zona := rectEn(matrizBase(d.paginas[pagina]), l.Rect)
		var dicho []string
		for _, v := range trozos {
			x, y := (v.caja[0]+v.caja[2])/2, (v.caja[1]+v.caja[3])/2
			if x > zona[0] && x < zona[2] && y > zona[1] && y < zona[3] && strings.Trim(v.texto, " .") != "" {
				dicho = append(dicho, v.texto)
			}
		}
		out = append(out, fmt.Sprintf("%s→%d", strings.Join(strings.Fields(strings.Join(dicho, " ")), " "), l.Destino+1))
	}
	return strings.Join(out, " | ")
}

// Los números son los que se ven en cada página, y cada línea lleva a la suya. Al volver a
// pedirla se pone al día la que hay.
func TestPonerLaPaginaDeIndice(t *testing.T) {
	t.Parallel()
	d := ponerIndice(t, libroDePrueba(t, "uno", "es"), PaginaDeIndice{Titulo: "Índice"})
	if d.NumPaginas() != 5 {
		t.Fatalf("tiene %d páginas", d.NumPaginas())
	}
	if txt, _ := d.TextoPlano(0); !strings.HasPrefix(txt, "Índice") {
		t.Errorf("la primera página dice %q", txt)
	}
	// Los rótulos se corren con sus páginas: la portada, que era la i, es ahora la ii.
	const quiero = "uno portada ii→2 | uno capitulo iii→3 | uno apartado 1→4 | uno anexo 2→5"
	if hay := indiceDibujado(t, d, 0); hay != quiero {
		t.Errorf("el índice es\n%s\ny tenía que ser\n%s", hay, quiero)
	}
	if hay := indiceEscrito(d); hay != "uno portada:1 uno capitulo:2 >uno apartado:3 uno anexo:4" {
		t.Errorf("los marcadores son %s", hay)
	}

	con, err := AnadirAnotacionesPDF(d, []Anotacion{{Tipo: AnotRectangulo, Rect: [4]float64{20, 20, 80, 60}, Texto: "revisar", Color: [3]float64{1, 0, 0}}})
	if err != nil {
		t.Fatal(err)
	}
	con, err = EscribirIndicePDF(reabrir(t, con), []Marcador{{Titulo: "Otro", Pagina: 3}})
	if err != nil {
		t.Fatal(err)
	}
	// Recomponer el documento entero no la hace dejar de ser la nuestra.
	d = insertar(t, reabrir(t, con), Insercion{Tras: 5, Blancas: 1})
	d = ponerIndice(t, d, PaginaDeIndice{Titulo: "Otro índice", Tras: 3})
	if hay := indiceDibujado(t, d, 0); d.NumPaginas() != 6 || hay != "Otro 1→4" {
		t.Errorf("puesto al día tiene %d páginas y dice %s", d.NumPaginas(), hay)
	}
	if txt, _ := d.TextoPlano(0); !strings.HasPrefix(txt, "Otro índice") || strings.Contains(txt, "portada") {
		t.Errorf("la primera página dice %q", txt)
	}
	if !slices.ContainsFunc(d.AnotacionesDelDocumento(), func(a AnotacionLeida) bool { return a.Pagina == 0 && a.Texto == "revisar" }) {
		t.Error("se ha perdido lo que había puesto encima")
	}
}

func TestLaPaginaDeIndiceVaDondeSeDiga(t *testing.T) {
	t.Parallel()
	for tras, quiero := range map[string]string{"": "* uno1 uno2 uno3 uno4", "2": "uno1 uno2 * uno3 uno4", "4": "uno1 uno2 uno3 uno4 *"} {
		out, err := ApplyPageInsertion(PageOfContents, map[string]string{"tras": tras, "titulo": "Sumario"}, libroDePrueba(t, "uno", "es"))
		if err != nil {
			t.Fatal(err)
		}
		partes := strings.Fields(paginasDichas(t, reabrir(t, out)))
		partes = slices.DeleteFunc(partes, func(s string) bool { return !strings.HasPrefix(s, "uno") && s != "Sumario" || s == "uno" })
		if hay := strings.ReplaceAll(strings.Join(partes, " "), "Sumario", "*"); hay != quiero {
			t.Errorf("tras %q: %s", tras, hay)
		}
	}
}

// muchosMarcadores es un libro de n páginas de un A4, con un marcador en cada una.
func muchosMarcadores(t *testing.T, n int, titulo string) *PDFDoc {
	t.Helper()
	ms := make([]Marcador, n)
	for i := range ms {
		ms[i] = Marcador{Titulo: fmt.Sprintf(titulo, i+1), Pagina: i}
	}
	return conMarcadores(t, variasHojas(t, make([]string, n)...), ms...)
}

func conMarcadores(t *testing.T, d *PDFDoc, ms ...Marcador) *PDFDoc {
	t.Helper()
	out, err := EscribirIndicePDF(d, ms)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// Con las que no caben en una hoja salen más, y sus números ya cuentan con ellas.
func TestLaPaginaDeIndiceSonLasQueHaganFalta(t *testing.T) {
	t.Parallel()
	d := ponerIndice(t, muchosMarcadores(t, 100, "Capitulo %d"), PaginaDeIndice{})
	hojas := d.hojasDeIndice()
	if len(hojas) != 3 || d.NumPaginas() != 103 {
		t.Fatalf("son %v de %d", hojas, d.NumPaginas())
	}
	todo := make([]string, 0, 100)
	for _, h := range hojas {
		todo = append(todo, strings.Split(indiceDibujado(t, d, h), " | ")...)
	}
	for i, l := range todo {
		if quiero := fmt.Sprintf("Capitulo %d %d→%d", i+1, i+4, i+4); l != quiero {
			t.Fatalf("la línea %d dice %q y quería %q", i, l, quiero)
		}
	}
	if len(todo) != 100 {
		t.Errorf("salen %d líneas", len(todo))
	}
	if txt, _ := d.TextoPlano(0); !strings.HasPrefix(txt, "Contents") {
		t.Errorf("sin título dice %q", txt)
	}
	// Con menos, sobran hojas; y con más, faltan.
	d = ponerIndice(t, conMarcadores(t, d, Marcador{Titulo: "Solo", Pagina: 9}), PaginaDeIndice{})
	if hay := indiceDibujado(t, d, 0); d.NumPaginas() != 101 || hay != "Solo 8→8" {
		t.Errorf("con uno solo quedan %d: %s", d.NumPaginas(), hay)
	}
	ms := make([]Marcador, 60)
	for i := range ms {
		ms[i] = Marcador{Titulo: "Otro", Pagina: 50}
	}
	d = ponerIndice(t, conMarcadores(t, d, ms...), PaginaDeIndice{})
	if hay := indiceDibujado(t, d, 1); d.NumPaginas() != 102 || !strings.HasPrefix(hay, "Otro 52→52") {
		t.Errorf("con sesenta quedan %d: %s", d.NumPaginas(), hay)
	}
}

// Con otra hoja, los números tienen una cifra más y lo que cabía justo deja de caber: hace
// falta otra, y no se pierde ninguna línea.
func TestLaPaginaDeIndiceCuentaConSusHojas(t *testing.T) {
	t.Parallel()
	con := func(cuantos int, titulo string) *PDFDoc {
		return conMarcadores(t, variasHojas(t, make([]string, 99)...), slices.Repeat([]Marcador{{Titulo: titulo, Pagina: 98}}, cuantos)...)
	}
	reparto := func(d *PDFDoc) *indiceEnHojas { return nuevoIndiceEnHojas(d, d.paginas[0], "Contents") }
	titulo := "i"
	for len(reparto(con(1, titulo+" i")).hojas[0][0].lineas) == 1 {
		titulo += " i"
	}
	cuantos := 1
	for len(reparto(con(cuantos+1, titulo)).hojas) == 1 {
		cuantos++
	}
	d := ponerIndice(t, con(cuantos, titulo), PaginaDeIndice{})
	enlaces := slices.DeleteFunc(d.EnlacesDelDocumento(), func(e Enlace) bool { return e.Destino != 100 })
	if d.NumPaginas() != 101 || len(enlaces) != cuantos {
		t.Errorf("quedan %d páginas y %d líneas de %d", d.NumPaginas(), len(enlaces), cuantos)
	}
}

// Un título largo sigue en otra línea, y ni él ni el número se salen de la hoja.
func TestLaPaginaDeIndiceCabeEnLaHoja(t *testing.T) {
	t.Parallel()
	largo := strings.Repeat("palabras y mas palabras ", 20)
	for _, pagina := range []string{"", "/Rotate 90", "/MediaBox [0 0 300 200]", "/MediaBox [-50 100 2000 1200] /Rotate 270"} {
		d := conMarcadores(t, hojaDeTexto(t, "", "", pagina), Marcador{Titulo: "Uno"}, Marcador{Titulo: largo, Nivel: 1}, Marcador{Titulo: "אחת שתיים", Nivel: 1})
		d = ponerIndice(t, d, PaginaDeIndice{Titulo: strings.Repeat("Titulo larguisimo ", 20)})
		p := d.paginas[0]
		margen := margenDeIndice*nuevoIndiceEnHojas(d, p, "").escala - 1
		for _, v := range trozosVistos(t, d, 0) {
			if c := v.caja; c[0] < margen || c[2] > p.Ancho-margen || c[1] < 0 || c[3] > p.Alto-margen {
				t.Errorf("%s: %q se sale: %v", pagina, v.texto, c)
			}
		}
		hay := strings.Split(indiceDibujado(t, d, 0), " | ")
		if len(hay) != 3 || hay[0] != "Uno 2→2" || !strings.HasSuffix(hay[1], "… 2→2") || strings.Count(hay[1], "palabras y") < 3 {
			t.Errorf("%s: %q", pagina, hay)
		}
	}
}

// De derecha a izquierda, en espejo: el título a la derecha y el número a la izquierda.
func TestLaPaginaDeIndiceDeDerechaAIzquierda(t *testing.T) {
	t.Parallel()
	for titulo, alReves := range map[string]bool{"Uno": false, "אחת": true} {
		d := ponerIndice(t, conMarcadores(t, variasHojas(t, ""), Marcador{Titulo: titulo}), PaginaDeIndice{Titulo: titulo})
		vistos := trozosVistos(t, d, 0)
		ultimo := vistos[len(vistos)-1]
		if ultimo.texto != "2" || (ultimo.caja[2] < 100) != alReves || (vistos[0].caja[0] > 400) != alReves {
			t.Errorf("%s: %+v", titulo, vistos)
		}
	}
}

// En un documento etiquetado también lo está, y en su sitio.
func TestLaPaginaDeIndiceSeLee(t *testing.T) {
	t.Parallel()
	for tras, quiero := range map[int]string{
		0: "Document(TOC(Caption TOCI(Link) TOCI(Link) TOCI(Link) TOCI(Link)) P P P Link)",
		2: "Document(P P TOC(Caption TOCI(Link) TOCI(Link) TOCI(Link) TOCI(Link)) P Link)",
		4: "Document(P P P Link TOC(Caption TOCI(Link) TOCI(Link) TOCI(Link) TOCI(Link)))",
	} {
		d := ponerIndice(t, libroDePrueba(t, "uno", "es"), PaginaDeIndice{Titulo: "Índice", Tras: tras})
		if hay := arbolEnLinea(d.estructura().hijos[0].elemento); hay != quiero {
			t.Errorf("tras %d el árbol es\n%s\ny tenía que ser\n%s", tras, hay, quiero)
		}
		// Le falta lo que ya le faltaba a la portada.
		if hay := losProblemas(d); hay != fmt.Sprintf("sinOrdenDeTabulador#%d", map[bool]int{true: 2, false: 1}[tras == 0]) {
			t.Errorf("tras %d: %s", tras, hay)
		}
		cuelganDeQuienLosLleva(t, d)
		if hay := padresDePagina(t, d, tras); !slices.Equal(hay, append([]string{"Caption "}, slices.Repeat([]string{"Link "}, 8)...)) {
			t.Errorf("sus marcas son de %q", hay)
		}
		var claves []int64
		d.recorrerArbol(d.arbolDeEtiquetas()["ParentTree"], "Nums", func(k, _ pdfObj) {
			n, _ := comoEntero(k)
			claves = append(claves, n)
		})
		if !slices.IsSorted(claves) {
			t.Errorf("el /ParentTree no va en orden: %v", claves)
		}
		if hay := comoSeRefluye(t, d, tras); !strings.HasPrefix(hay, "TOC(Caption") || !strings.Contains(hay, "TOCI") {
			t.Errorf("se lee %s", hay)
		}
		// Al ponerla al día no quedan las etiquetas de la de antes.
		d = ponerIndice(t, d, PaginaDeIndice{Titulo: "Índice"})
		if hay := arbolEnLinea(d.estructura().hijos[0].elemento); hay != quiero {
			t.Errorf("al día, el árbol es\n%s\ny tenía que ser\n%s", hay, quiero)
		}
		if marcado, _ := d.catalogo()["MarkInfo"].(pdfDict); marcado["Marked"] != true {
			t.Error("al ponerla al día deja de decir que está etiquetado")
		}
	}
	if d := ponerIndice(t, muchosMarcadores(t, 1, "%d"), PaginaDeIndice{}); d.estructura() != nil || bytesDicen(d.buf, "/StructTreeRoot") {
		t.Error("un documento sin etiquetar sigue sin etiquetar")
	}
}

func arbolEnLinea(e *elementoLeido) string {
	var hijos []string
	for _, h := range e.hijos {
		if h.elemento != nil {
			hijos = append(hijos, arbolEnLinea(h.elemento))
		}
	}
	s := strings.Join(hijos, " ")
	if s != "" {
		s = "(" + s + ")"
	}
	return string(e.tipo) + s
}

func TestLaPaginaDeIndiceRechazaLoImposible(t *testing.T) {
	t.Parallel()
	if _, err := PonerPaginaDeIndicePDF(variasHojas(t, ""), PaginaDeIndice{}); err == nil {
		t.Error("sin marcadores no hay nada que listar")
	}
	for _, tras := range []int{-1, 5} {
		if _, err := PonerPaginaDeIndicePDF(libroDePrueba(t, "uno", "es"), PaginaDeIndice{Tras: tras}); err == nil {
			t.Errorf("tras la página %d no hay sitio", tras)
		}
	}
	firmado := conMarcadores(t, reabrir(t, firmadoConFormulario(t)), Marcador{Titulo: "Uno"})
	if _, err := ApplyPageInsertion(PageOfContents, nil, firmado); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("un documento firmado lo pregunta antes: %v", err)
	}
	firmado.PermitirInvalidarFirmas()
	ponerIndice(t, firmado, PaginaDeIndice{})
}
