// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// libroDePrueba es un documento de cuatro páginas con todo lo que un documento
// tiene fuera de ellas: marcadores anidados, destinos con nombre, rótulos (i, ii,
// 1, 2), etiquetas de accesibilidad con un párrafo a caballo entre la segunda y
// la tercera, idioma, un adjunto y un enlace por nombre en la primera. `marca`
// distingue uno de otro.
func libroDePrueba(t *testing.T, marca, idioma string) *PDFDoc {
	t.Helper()
	pagina := func(n int, extra string) string {
		return fmt.Sprintf(`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /StructParents %d /Contents %d 0 R `+
			`/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> %s >>`, n, 7+n, extra)
	}
	texto := func(n int) string {
		c := fmt.Sprintf("BT /F1 12 Tf 20 100 Td /P << /MCID 0 >> BDC (%s pagina %d) Tj EMC ET", marca, n)
		return fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(c), c)
	}
	marcador := func(titulo, resto string) string {
		return fmt.Sprintf(`<< /Title (%s %s) %s >>`, marca, titulo, resto)
	}
	elem := func(padre, pag int, resto string) string {
		return fmt.Sprintf(`<< /Type /StructElem /S /P /P %d 0 R /Pg %d 0 R %s >>`, padre, pag, resto)
	}
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /Lang (` + idioma + `) /MarkInfo << /Marked true >> /PageMode /UseOutlines
			/Outlines 12 0 R /StructTreeRoot 20 0 R /OpenAction [6 0 R /Fit]
			/PageLabels << /Nums [0 << /S /r >> 2 << /S /D >>] >>
			/Names << /Dests << /Names [(anexo) [6 0 R /Fit] (inicio) [3 0 R /Fit] (medio) << /D [4 0 R /Fit] >>] >>
				/EmbeddedFiles << /Names [(datos.txt) 27 0 R] >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R 4 0 R 5 0 R 6 0 R] /Count 4 >>`,
		pagina(0, `/Annots [29 0 R]`), pagina(1, ""), pagina(2, ""), pagina(3, ""),
		texto(1), texto(2), texto(3), texto(4), `null`,
		`<< /Type /Outlines /First 13 0 R /Last 16 0 R /Count 3 >>`,
		marcador("portada", `/Parent 12 0 R /Next 14 0 R /Dest [3 0 R /Fit]`),
		marcador("capitulo", `/Parent 12 0 R /Prev 13 0 R /Next 16 0 R /First 15 0 R /Last 15 0 R /Count -1 /Dest (medio)`),
		marcador("apartado", `/Parent 14 0 R /A << /S /GoTo /D [5 0 R /Fit] >>`),
		marcador("anexo", `/Parent 12 0 R /Prev 14 0 R /Dest (anexo)`),
		`null`, `null`, `null`,
		`<< /Type /StructTreeRoot /K 21 0 R /ParentTreeNextKey 5 /RoleMap << /Texto /P >>
			/ParentTree << /Nums [0 [22 0 R] 1 [23 0 R] 2 [23 0 R] 3 [24 0 R] 4 25 0 R] >> >>`,
		`<< /Type /StructElem /S /Document /P 20 0 R /K [22 0 R 23 0 R 24 0 R 25 0 R] >>`,
		elem(21, 3, `/K 0 /ActualText (`+marca+` SECRETO UNO)`),
		elem(21, 4, `/K [0 << /Type /MCR /Pg 5 0 R /MCID 0 >>] /ActualText (`+marca+` SECRETO DOS)`),
		elem(21, 6, `/K [0] /ActualText (`+marca+` texto cuatro)`),
		elem(21, 3, `/S /Link /K << /Type /OBJR /Obj 29 0 R >>`),
		`null`,
		`<< /Type /Filespec /F (datos.txt) /UF (datos.txt) /EF << /F 28 0 R >> >>`,
		"<< /Type /EmbeddedFile /Length 5 >>\nstream\n" + "hola!" + "\nendstream",
		`<< /Type /Annot /Subtype /Link /Rect [10 10 50 30] /StructParent 4 /Dest (anexo) >>`,
	}
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(objs)+1), objs))
}

// indiceEscrito resume los marcadores: sangría, título y página de destino.
func indiceEscrito(d *PDFDoc) string {
	var b strings.Builder
	for _, m := range d.IndiceDelDocumento() {
		fmt.Fprintf(&b, "%s%s:%d ", strings.Repeat(">", m.Nivel), m.Titulo, m.Pagina)
	}
	return strings.TrimSpace(b.String())
}

// rotulosEscritos resume /PageLabels: página, estilo y primer número.
func rotulosEscritos(d *PDFDoc) string {
	var b strings.Builder
	for _, t := range d.tramosDeRotulos() {
		s, _ := t.dict["S"].(pdfName)
		st, ok := comoEntero(t.dict["St"])
		if !ok {
			st = 1
		}
		fmt.Fprintf(&b, "%d:%s%d ", t.desde, s, st)
	}
	return strings.TrimSpace(b.String())
}

// padresDePagina son los elementos que el /ParentTree da al contenido de una
// página, por su /ActualText o su papel.
func padresDePagina(t *testing.T, d *PDFDoc, n int) []string {
	t.Helper()
	p, err := d.Pagina(n)
	if err != nil {
		t.Fatal(err)
	}
	clave, ok := comoEntero(p.dict["StructParents"])
	if !ok {
		return nil
	}
	var out []string
	d.recorrerArbol(d.arbolDeEtiquetas()["ParentTree"], "Nums", func(k, v pdfObj) {
		if x, _ := comoEntero(k); x != clave {
			return
		}
		lista, _ := d.resolver(v).(pdfArray)
		for _, x := range lista {
			elem, _ := d.resolver(x).(pdfDict)
			texto, _ := elem["ActualText"].(pdfString)
			s, _ := elem["S"].(pdfName)
			out = append(out, string(s)+" "+string(texto))
		}
	})
	return out
}

func adjuntosEscritos(d *PDFDoc) []string {
	adjuntos := d.AdjuntosDelDocumento()
	out := make([]string, len(adjuntos))
	for i, a := range adjuntos {
		out[i] = a.Nombre
	}
	slices.Sort(out)
	return out
}

// Borrar una página deja el mismo documento con una página menos. Antes se
// quedaba sin marcadores, destinos, rótulos, etiquetas, idioma ni adjuntos.
func TestBorrarUnaPaginaConservaElDocumento(t *testing.T) {
	t.Parallel()
	out, err := BorrarPaginasPDF(libroDePrueba(t, "A", "es-ES"), []int{1})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	// «capitulo» iba a la borrada: se queda por su apartado, sin destino.
	if got, q := indiceEscrito(d), "A portada:0 A capitulo:-1 >A apartado:1 A anexo:2"; got != q {
		t.Errorf("marcadores: %q, quería %q", got, q)
	}
	if got, q := rotulosEscritos(d), "0:r1 1:D1"; got != q {
		t.Errorf("rótulos: %q, quería %q", got, q)
	}
	raiz := d.catalogo()
	if l, _ := raiz["Lang"].(pdfString); string(l) != "es-ES" {
		t.Errorf("idioma: %q", l)
	}
	if raiz["OpenAction"] == nil || raiz["PageMode"] != pdfName("UseOutlines") || raiz["MarkInfo"] == nil {
		t.Errorf("la apertura, el modo o la marca de etiquetado se perdieron: %v", raiz)
	}
	if got := adjuntosEscritos(d); !slices.Equal(got, []string{"datos.txt"}) {
		t.Errorf("adjuntos: %v", got)
	}
	if n := d.paginaDeDestino(pdfString("anexo"), d.paginaPorObjeto()); n != 2 {
		t.Errorf("el enlace a «anexo» va a la página %d", n)
	}
	for i, q := range []string{"P A SECRETO UNO", "P ", "P A texto cuatro"} {
		if got := padresDePagina(t, d, i); !slices.Equal(got, []string{q}) {
			t.Errorf("etiquetas de la página %d: %q, quería %q", i, got, q)
		}
	}
}

// De la página borrada no queda nada: ni el título de su marcador, ni su destino
// con nombre, ni el /ActualText que repetía su texto.
func TestBorrarNoDejaRastroDeLaPagina(t *testing.T) {
	t.Parallel()
	out, err := BorrarPaginasPDF(libroDePrueba(t, "A", "es-ES"), []int{0, 1})
	if err != nil {
		t.Fatal(err)
	}
	todo := todoElFichero(t, out)
	for _, resto := range []string{"SECRETO", "portada", "inicio", "medio", "pagina 1", "pagina 2"} {
		if bytes.Contains(todo, []byte(resto)) {
			t.Errorf("queda %q de una página borrada", resto)
		}
	}
	if d := reabrir(t, out); indiceEscrito(d) != "A capitulo:-1 >A apartado:0 A anexo:1" {
		t.Errorf("marcadores: %q", indiceEscrito(d))
	}
	// Sin la primera, el tramo en romanos sigue empezando en la i.
	out, err = BorrarPaginasPDF(libroDePrueba(t, "A", "es-ES"), []int{0})
	if err != nil {
		t.Fatal(err)
	}
	if got, q := rotulosEscritos(reabrir(t, out)), "0:r1 1:D1"; got != q {
		t.Errorf("rótulos: %q, quería %q", got, q)
	}
}

// Extraer se lleva lo que habla de esas páginas, con su rótulo, y ni los adjuntos
// ni los marcadores de las demás: es lo que se manda a otro.
func TestExtraerSeLlevaLoDeSusPaginas(t *testing.T) {
	t.Parallel()
	out, err := ExtraerPaginasPDF(libroDePrueba(t, "A", "es-ES"), []int{3, 0})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	if got, q := indiceEscrito(d), "A portada:1 A anexo:0"; got != q {
		t.Errorf("marcadores: %q, quería %q", got, q)
	}
	if got, q := rotulosEscritos(d), "0:D2 1:r1"; got != q {
		t.Errorf("rótulos: %q, quería %q", got, q)
	}
	if got := adjuntosEscritos(d); len(got) != 0 {
		t.Errorf("los adjuntos del documento no van en unas páginas sueltas: %v", got)
	}
	if got := padresDePagina(t, d, 0); !slices.Equal(got, []string{"P A texto cuatro"}) {
		t.Errorf("etiquetas: %q", got)
	}
	if bytes.Contains(todoElFichero(t, out), []byte("SECRETO DOS")) {
		t.Error("queda el /ActualText de una página que no se extrajo")
	}
	// Reordenarlas todas también mueve cada rótulo con su página.
	out, err = ExtraerPaginasPDF(libroDePrueba(t, "A", "es-ES"), []int{2, 3, 0, 1})
	if err != nil {
		t.Fatal(err)
	}
	if got, q := rotulosEscritos(reabrir(t, out)), "0:D1 2:r1"; got != q {
		t.Errorf("rótulos al reordenar: %q, quería %q", got, q)
	}
}

// Unir junta lo de cada uno. Los dos usan los mismos nombres de destino, las
// mismas claves de etiquetas y el mismo nombre de adjunto.
func TestUnirJuntaLosDocumentos(t *testing.T) {
	t.Parallel()
	out, err := CombinarPDF(libroDePrueba(t, "A", "es-ES"), libroDePrueba(t, "B", "fr-FR"))
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	q := "A portada:0 A capitulo:1 >A apartado:2 A anexo:3 B portada:4 B capitulo:5 >B apartado:6 B anexo:7"
	if got := indiceEscrito(d); got != q {
		t.Errorf("marcadores: %q, quería %q", got, q)
	}
	if got, q := rotulosEscritos(d), "0:r1 2:D1 4:r1 6:D1"; got != q {
		t.Errorf("rótulos: %q, quería %q", got, q)
	}
	if got := adjuntosEscritos(d); len(got) != 2 {
		t.Errorf("adjuntos: %v", got)
	}
	var claves []string
	nombres, _ := d.resolver(d.catalogo()["Names"]).(pdfDict)
	d.recorrerArbol(nombres["EmbeddedFiles"], "Names", func(k, _ pdfObj) { claves = append(claves, comoCadena(k)) })
	if !slices.Equal(claves, []string{"datos.txt", "datos.txt (2)"}) {
		t.Errorf("un árbol de nombres no puede repetir clave: %q", claves)
	}
	if n := bytes.Count(out, []byte("/Type /StructTreeRoot")); n != 1 {
		t.Errorf("hay %d raíces de etiquetas: la de cada documento no debe viajar", n)
	}
	// El enlace de cada portada va a su propio anexo.
	for pag, quiero := range map[int]int{0: 3, 4: 7} {
		p, err := d.Pagina(pag)
		if err != nil {
			t.Fatal(err)
		}
		enlace, _ := d.resolver(arrayResuelto(d, p.dict["Annots"])[0]).(pdfDict)
		if n, _ := d.sitioDeDestino(d.destinoDelNodo(enlace), d.paginaPorObjeto()); n != quiero {
			t.Errorf("el enlace de la página %d va a la %d, y su anexo es la %d", pag, n, quiero)
		}
	}
	for i := range 8 {
		marca := "A"
		if i > 3 {
			marca = "B"
		}
		if got := padresDePagina(t, d, i); len(got) != 1 || !strings.HasPrefix(got[0], "P "+marca+" ") {
			t.Errorf("etiquetas de la página %d: %q", i, got)
		}
	}
	// Idiomas distintos: cada parte, el suyo, y ninguno para el conjunto.
	raiz := d.catalogo()
	if raiz["Lang"] != nil || raiz["MarkInfo"] == nil {
		t.Errorf("idioma del conjunto: %v; marcado: %v", raiz["Lang"], raiz["MarkInfo"])
	}
	arriba := arrayResuelto(d, d.arbolDeEtiquetas()["K"])
	idiomas := make([]string, len(arriba))
	for i, k := range arriba {
		elem, _ := d.resolver(k).(pdfDict)
		l, _ := elem["Lang"].(pdfString)
		idiomas[i] = string(l)
	}
	if !slices.Equal(idiomas, []string{"es-ES", "fr-FR"}) {
		t.Errorf("idiomas de cada parte: %v", idiomas)
	}
}

// Unir uno etiquetado a otro que no: las etiquetas siguen, las páginas del otro
// no toman las suyas y el conjunto no se da por etiquetado.
func TestUnirConUnoSinEtiquetar(t *testing.T) {
	t.Parallel()
	sin := reabrir(t, pdfMinimo(t, `<< /Size 5 /Root 1 0 R >>`, []string{
		`<< /Type /Catalog /Pages 2 0 R >>`, `<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /StructParents 0 /Contents 4 0 R >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
	}))
	out, err := CombinarPDF(sin, libroDePrueba(t, "B", "fr-FR"))
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	if got := padresDePagina(t, d, 0); got != nil {
		t.Errorf("la página sin etiquetar toma las de otra: %v", got)
	}
	if got := padresDePagina(t, d, 1); !slices.Equal(got, []string{"P B SECRETO UNO"}) {
		t.Errorf("etiquetas del segundo: %q", got)
	}
	if d.catalogo()["MarkInfo"] != nil {
		t.Error("el conjunto no está etiquetado entero")
	}
	if got, q := rotulosEscritos(d), "0:D1 1:r1 3:D1"; got != q {
		t.Errorf("rótulos: %q, quería %q", got, q)
	}
}
