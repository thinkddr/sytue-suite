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

func reemplazar(t *testing.T, d *PDFDoc, r Reemplazo) *PDFDoc {
	t.Helper()
	out, err := ReemplazarPaginasPDF(d, r)
	if err != nil {
		t.Fatal(err)
	}
	return reabrir(t, out)
}

// enlacesEscritos resume los enlaces: página en la que están y a la que llevan.
func enlacesEscritos(d *PDFDoc) string {
	enlaces := d.EnlacesDelDocumento()
	out := make([]string, 0, len(enlaces))
	for _, e := range enlaces {
		out = append(out, fmt.Sprintf("%d>%d", e.Pagina, e.Destino))
	}
	return strings.Join(out, " ")
}

// todoElTexto junta las cadenas de todos los objetos y el contenido de los flujos.
func todoElTexto(d *PDFDoc) string {
	var b strings.Builder
	for num := 1; num < 500; num++ {
		obj, err := d.objeto(num)
		if err != nil {
			continue
		}
		if st, ok := obj.(*pdfStream); ok {
			datos, _ := d.datosDeFlujo(st)
			b.Write(datos)
		}
		fmt.Fprintf(&b, "%s\n", obj)
	}
	return b.String()
}

// Reemplazar deja el mismo documento: lo que llevaba a la página quitada lleva a la
// nueva, y de su documento solo viaja la página con lo que tiene puesto.
func TestReemplazarConservaElDocumento(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		que                                 string
		quitar                              []int
		de                                  []int
		conservar                           bool
		paginas, indice, rotulos, enlaces   string
		apertura, meta, siguen, noSeQuedaNi string
	}{
		{
			que: "una de en medio", quitar: []int{1}, de: []int{2},
			paginas: "uno1 dos3 uno3 uno4",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3",
			rotulos: "0:r1 2:D1", enlaces: "0>3", apertura: "uno pagina 4",
			siguen: "uno SECRETO UNO", noSeQuedaNi: "uno SECRETO DOS",
		},
		{
			que: "la primera, con el enlace de la nueva", quitar: []int{0}, de: []int{0},
			paginas: "dos1 uno2 uno3 uno4",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3",
			rotulos: "0:r1 2:D1", enlaces: "", apertura: "uno pagina 4",
			siguen: "dos SECRETO UNO", noSeQuedaNi: "uno SECRETO UNO",
		},
		{
			que: "la primera, conservando su enlace", quitar: []int{0}, de: []int{1}, conservar: true,
			paginas: "dos2 uno2 uno3 uno4",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3",
			rotulos: "0:r1 2:D1", enlaces: "0>3", apertura: "uno pagina 4",
			siguen: "uno SECRETO DOS", noSeQuedaNi: "uno SECRETO UNO",
		},
		{
			que: "la última, a la que llevan el enlace y la apertura", quitar: []int{3}, de: []int{1},
			paginas: "uno1 uno2 uno3 dos2",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3",
			rotulos: "0:r1 2:D1", enlaces: "0>3", apertura: "dos pagina 2",
			siguen: "uno SECRETO DOS", noSeQuedaNi: "uno texto cuatro",
		},
		{
			que: "dos seguidas por una", quitar: []int{1, 2}, de: []int{3},
			paginas: "uno1 dos4 uno4",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:1 uno anexo:2",
			rotulos: "0:r1 2:D1", enlaces: "0>2", apertura: "uno pagina 4",
			siguen: "dos texto cuatro", noSeQuedaNi: "uno SECRETO DOS",
		},
		{
			que: "una por cuatro", quitar: []int{1},
			paginas: "uno1 dos1 dos2 dos3 dos4 uno3 uno4",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:5 uno anexo:6",
			rotulos: "0:r1 5:D1", enlaces: "0>6 1>4", apertura: "uno pagina 4",
			siguen: "dos SECRETO DOS", noSeQuedaNi: "uno SECRETO DOS",
		},
		{
			que: "todas", quitar: []int{0, 1, 2, 3},
			paginas: "dos1 dos2 dos3 dos4",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3",
			rotulos: "0:r1 2:D1", enlaces: "0>3", apertura: "dos pagina 4",
			siguen: "dos SECRETO DOS", noSeQuedaNi: "uno SECRETO",
		},
		{
			que: "todas, conservando lo que llevan puesto", quitar: []int{0, 1, 2, 3}, conservar: true,
			paginas: "dos1 dos2 dos3 dos4",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3",
			rotulos: "0:r1 2:D1", enlaces: "0>3 0>3", apertura: "dos pagina 4",
			siguen: "dos SECRETO DOS", noSeQuedaNi: "uno SECRETO",
		},
		{
			que: "salteadas y al revés", quitar: []int{3, 0}, de: []int{1, 2},
			paginas: "dos3 uno2 uno3 dos2",
			indice:  "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3",
			rotulos: "0:r1 2:D1", enlaces: "", apertura: "dos pagina 2",
			siguen: "uno SECRETO DOS", noSeQuedaNi: "uno SECRETO UNO",
		},
	} {
		d := reemplazar(t, libroDePrueba(t, "uno", "es"), Reemplazo{
			Paginas: c.quitar, Otros: []*PDFDoc{libroDePrueba(t, "dos", "en")}, DeOtros: [][]int{c.de}, Conservar: c.conservar,
		})
		for _, x := range [][3]string{
			{"páginas", paginasDichas(t, d), c.paginas},
			{"marcadores", indiceEscrito(d), c.indice},
			{"rótulos", rotulosEscritos(d), c.rotulos},
			{"enlaces", enlacesEscritos(d), c.enlaces},
			{"adjuntos", strings.Join(adjuntosEscritos(d), " "), "datos.txt"},
		} {
			if x[1] != x[2] {
				t.Errorf("%s: %s %q; quería %q", c.que, x[0], x[1], x[2])
			}
		}
		if l, _ := d.catalogo()["Lang"].(pdfString); string(l) != "es" {
			t.Errorf("%s: el idioma del documento es %q", c.que, l)
		}
		if m, _ := d.catalogo()["MarkInfo"].(pdfDict); m["Marked"] != true {
			t.Errorf("%s: dejó de estar etiquetado: %v", c.que, m)
		}
		apertura := d.paginaDeDestino(d.catalogo()["OpenAction"], d.paginaPorObjeto())
		if txt, _ := d.TextoPlano(max(apertura, 0)); apertura < 0 || !strings.Contains(txt, c.apertura) {
			t.Errorf("%s: se abre en la página %d", c.que, apertura)
		}
		// Una anotación que se conserva ya no tiene etiqueta: la suya se fue con la página.
		d.recorrerEnlaces(func(e Enlace, s sitioDeEnlace) {
			if _, hay := s.dict["StructParent"]; hay && c.conservar && s.lugar == len(arrayResuelto(d, d.paginas[e.Pagina].dict["Annots"]))-1 {
				t.Errorf("%s: la anotación conservada nombra una etiqueta que no es suya", c.que)
			}
		})
		todo := todoElTexto(d)
		if !strings.Contains(todo, c.siguen) {
			t.Errorf("%s: falta %q", c.que, c.siguen)
		}
		if strings.Contains(todo, c.noSeQuedaNi) {
			t.Errorf("%s: sigue dentro %q", c.que, c.noSeQuedaNi)
		}
		for _, i := range c.quitar {
			if s := fmt.Sprintf("uno pagina %d", i+1); strings.Contains(todo, s) {
				t.Errorf("%s: sigue dentro el texto %q", c.que, s)
			}
		}
	}
}

// Con Conservar, los campos, los comentarios y los enlaces de la página quitada quedan
// en su sitio sobre la nueva; sin él, se van con ella.
func TestReemplazarElPapelDeDebajo(t *testing.T) {
	t.Parallel()
	valores := map[string]string{"nombre": "Ana", "notas": "vista"}
	con, err := AnadirAnotacionesPDF(formularioDePrueba(t, valores), []Anotacion{
		{Pagina: 0, Tipo: AnotRectangulo, Rect: [4]float64{20, 100, 80, 120}, Texto: "revisar", Color: [3]float64{1, 0, 0}},
	})
	if err != nil {
		t.Fatal(err)
	}
	r := Reemplazo{Paginas: []int{0}, Otros: []*PDFDoc{docDePrueba(t, "impreso nuevo")}, Conservar: true}
	d := reemplazar(t, reabrir(t, con), r)
	leidos := d.CamposDelFormulario()
	campos := make([]string, 0, len(leidos))
	for _, c := range leidos {
		campos = append(campos, fmt.Sprintf("%s=%s@%d", c.Nombre, c.Valor, c.Pagina))
	}
	slices.Sort(campos)
	if got := strings.Join(campos, " "); got != "acepto=@0 nombre=Ana@0 notas=vista@0" {
		t.Errorf("campos %q", got)
	}
	if as := d.AnotacionesDelDocumento(); len(as) != 1 || as[0].Texto != "revisar" || as[0].Pagina != 0 {
		t.Errorf("comentarios %+v", as)
	}
	txt, _ := d.TextoPlano(0)
	if !strings.Contains(txt, "impreso nuevo") || strings.Contains(txt, "solicitud") || !strings.Contains(txt, "Ana") {
		t.Errorf("se lee %q", txt)
	}
	// Y se sigue rellenando.
	relleno, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Eva"})
	if err != nil {
		t.Fatal(err)
	}
	if txt, _ := reabrir(t, relleno).TextoPlano(0); !strings.Contains(txt, "Eva") {
		t.Errorf("al rellenarlo se lee %q", txt)
	}

	r.Conservar = false
	d = reemplazar(t, reabrir(t, con), r)
	if n := len(d.CamposDelFormulario()) + len(d.AnotacionesDelDocumento()); n != 0 {
		t.Errorf("quedan %d campos y comentarios de la página quitada", n)
	}
	if todo := todoElTexto(d); strings.Contains(todo, "revisar") || strings.Contains(todo, "Ana") {
		t.Error("lo escrito en la página quitada sigue en el fichero")
	}
}

// Si un campo del documento y uno de la página nueva se llaman igual, cambia de nombre
// el que llega, aunque su página vaya delante.
func TestReemplazarNoCambiaLosNombresDelDocumento(t *testing.T) {
	t.Parallel()
	dos, err := CombinarPDF(docDePrueba(t, "portada"), formularioDePrueba(t, map[string]string{"nombre": "Ana"}))
	if err != nil {
		t.Fatal(err)
	}
	d := reemplazar(t, reabrir(t, dos), Reemplazo{
		Paginas: []int{0}, Otros: []*PDFDoc{formularioDePrueba(t, map[string]string{"nombre": "Luis"})},
	})
	for _, c := range d.CamposDelFormulario() {
		if c.Nombre == "nombre" && (c.Valor != "Ana" || c.Pagina != 1) {
			t.Errorf("«nombre» es ahora %q, en la página %d", c.Valor, c.Pagina)
		}
	}
	if n := len(d.CamposDelFormulario()); n != 6 {
		t.Errorf("hay %d campos", n)
	}
}

// unCampoEnDosPaginas tiene un recuadro del mismo campo en cada una; `marca` va en su
// /TU, para saber si viajó.
func unCampoEnDosPaginas(t *testing.T, marca string) *PDFDoc {
	t.Helper()
	pagina := func(widget int) string {
		return fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Annots [%d 0 R] >>", widget)
	}
	widget := func(pag int) string {
		return fmt.Sprintf("<< /Type /Annot /Subtype /Widget /Parent 5 0 R /P %d 0 R /Rect [10 10 90 30] /TU (%s en la %d) >>", pag, marca, pag-2)
	}
	return reabrir(t, pdfMinimo(t, "<< /Size 8 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] /DA (/Helv 0 Tf 0 g) >> " +
			"/OpenAction << /S /Named /N /LastPage >> /Requirements [<< /Type /Requirement /S /EnableJavaScripts >>] >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		pagina(6), pagina(7),
		"<< /FT /Tx /T (" + marca + ") /V (Ana) /Kids [6 0 R 7 0 R] >>",
		widget(3), widget(4),
	}))
}

// De un campo que está en varias páginas no se queda el recuadro de la que se quita ni
// llega el de una que no se pidió.
func TestReemplazarUnCampoEnVariasPaginas(t *testing.T) {
	t.Parallel()
	d := reemplazar(t, unCampoEnDosPaginas(t, "uno"), Reemplazo{
		Paginas: []int{0}, Otros: []*PDFDoc{unCampoEnDosPaginas(t, "dos")}, DeOtros: [][]int{{1}},
	})
	todo := todoElTexto(d)
	for texto, quiere := range map[string]bool{
		"uno en la 1": false, "uno en la 2": true, "dos en la 1": false, "dos en la 2": true,
	} {
		if strings.Contains(todo, texto) != quiere {
			t.Errorf("%q dentro del fichero: %v", texto, !quiere)
		}
	}
	// Lo demás del catálogo es del documento, que sigue siendo el mismo.
	if a, _ := d.resolver(d.catalogo()["OpenAction"]).(pdfDict); a["N"] != pdfName("LastPage") {
		t.Errorf("al abrirse hace %v", a)
	}
	if d.catalogo()["Requirements"] == nil {
		t.Error("se perdió /Requirements")
	}
}

// Que el formulario que se va pidiera redibujar sus campos no obliga a redibujar los que
// llegan: PDFium lo hace sin su letra.
func TestReemplazarNoRedibujaLosCamposQueLlegan(t *testing.T) {
	t.Parallel()
	pide := campoConDA(t, "viejo", "Ana", "/DA (/Helv 24 Tf 0 g)")
	nuevo := formularioDePrueba(t, map[string]string{"nombre": "Luis"})
	for conservar, quiere := range map[bool]bool{false: false, true: true} {
		d := reemplazar(t, reabrir(t, pide), Reemplazo{Paginas: []int{0}, Otros: []*PDFDoc{nuevo}, Conservar: conservar})
		if v, _ := d.formulario()["NeedAppearances"].(bool); v != quiere {
			t.Errorf("conservando %v, /NeedAppearances es %v", conservar, v)
		}
	}
}

// Un marcador que ya no llevaba a ningún sitio se queda, como en el documento sin tocar.
func TestReemplazarConservaLosMarcadoresRotos(t *testing.T) {
	t.Parallel()
	d := reemplazar(t, reabrir(t, pdfMinimo(t, "<< /Size 7 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /Outlines 4 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>",
		"<< /Type /Outlines /First 5 0 R /Last 6 0 R /Count 2 >>",
		"<< /Title (roto) /Parent 4 0 R /Next 6 0 R /Dest (no-existe) >>",
		"<< /Title (hoja) /Parent 4 0 R /Prev 5 0 R /Dest [3 0 R /Fit] >>",
	})), Reemplazo{Paginas: []int{0}, Otros: []*PDFDoc{docDePrueba(t, "nueva")}})
	if got := indiceEscrito(d); got != "roto:-1 hoja:0" {
		t.Errorf("marcadores %q", got)
	}
}

// Un objeto que es dos páginas: quitar una no toca la otra.
func TestReemplazarUnaPaginaQueEstaDosVeces(t *testing.T) {
	t.Parallel()
	c := "BT /F1 12 Tf 20 100 Td (uno pagina 1) Tj ET"
	doble := reabrir(t, pdfMinimo(t, "<< /Size 5 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /OpenAction [3 0 R /Fit] >>",
		"<< /Type /Pages /Kids [3 0 R 3 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 4 0 R " +
			"/Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> >>",
		flujoDePrueba("", c),
	}))
	d := reemplazar(t, doble, Reemplazo{Paginas: []int{0}, Otros: []*PDFDoc{libroDePrueba(t, "dos", "en")}, DeOtros: [][]int{{1}}})
	if got := paginasDichas(t, d); got != "dos2 uno1" {
		t.Errorf("páginas %s", got)
	}
	if got := d.paginaDeDestino(d.catalogo()["OpenAction"], d.paginaPorObjeto()); got != 1 {
		t.Errorf("se abre en la página %d", got)
	}
}

// La misma página de otro documento puede entrar dos veces.
func TestReemplazarConLaMismaDosVeces(t *testing.T) {
	t.Parallel()
	d := reemplazar(t, libroDePrueba(t, "uno", "es"), Reemplazo{
		Paginas: []int{0, 2}, Otros: []*PDFDoc{libroDePrueba(t, "dos", "en")}, DeOtros: [][]int{{1, 1}},
	})
	if got := paginasDichas(t, d); got != "dos2 uno2 dos2 uno4" {
		t.Errorf("páginas %s", got)
	}
	if got := indiceEscrito(d); got != "uno portada:0 uno capitulo:1 >uno apartado:2 uno anexo:3" {
		t.Errorf("marcadores %s", got)
	}
}

func TestReemplazarConservaLaProteccion(t *testing.T) {
	t.Parallel()
	protegido, err := ProtegerPDF(docDePrueba(t, "secreto"), OpcionesProteccion{ContrasenaUsuario: "abre", ContrasenaDueno: "manda", Permitir: PermisosTodos()})
	if err != nil {
		t.Fatal(err)
	}
	abierto, err := LeerPDFConClave(protegido, "abre")
	if err != nil {
		t.Fatal(err)
	}
	out, err := ReemplazarPaginasPDF(abierto, Reemplazo{Paginas: []int{0}, Otros: []*PDFDoc{docDePrueba(t, "de otro")}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerPDF(out); err == nil {
		t.Error("al cambiarle la única página, el documento protegido quedó en claro")
	}
}

// Con una página de otro, nadie ha comprobado que el documento siga cumpliendo PDF/A.
func TestReemplazarQuitaLaDeclaracionPDFA(t *testing.T) {
	t.Parallel()
	archivo, err := PrepararArchivoPDF(paginaEnBlanco(t, "0 0 200 200", 0), OpcionesArchivo{})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, archivo)
	if d.DeclaraPDFA() == "" {
		t.Fatal("el de partida no declara PDF/A")
	}
	if got := reemplazar(t, d, Reemplazo{Paginas: []int{0}, Otros: []*PDFDoc{docDePrueba(t, "de otro")}}).DeclaraPDFA(); got != "" {
		t.Errorf("sigue declarando PDF/A-%s", got)
	}
}

func TestReemplazarRechazaLoImposible(t *testing.T) {
	t.Parallel()
	uno, dos := func() *PDFDoc { return libroDePrueba(t, "uno", "es") }, libroDePrueba(t, "dos", "en")
	for _, c := range []struct {
		campos map[string]string
		docs   []*PDFDoc
		casan  bool
	}{
		{map[string]string{}, []*PDFDoc{uno(), dos}, false},
		{map[string]string{"paginas": "1"}, []*PDFDoc{uno()}, false},
		{map[string]string{"paginas": "9"}, []*PDFDoc{uno(), dos}, false},
		{map[string]string{"paginas": "1,1", "de": "1,2"}, []*PDFDoc{uno(), dos}, false},
		{map[string]string{"paginas": "1", "de": "7"}, []*PDFDoc{uno(), dos}, false},
		{map[string]string{"paginas": "1,3", "de": "2"}, []*PDFDoc{uno(), dos}, true},
		{map[string]string{"paginas": "2-1", "de": "2"}, []*PDFDoc{uno(), dos}, true},
		{map[string]string{"paginas": "1-2", "de": "2", "conservar": "1"}, []*PDFDoc{uno(), dos}, true},
	} {
		_, err := ApplyPageInsertion(PageReplacement, c.campos, c.docs...)
		if err == nil || errors.Is(err, ErrPaginasQueNoCasan) != c.casan {
			t.Errorf("con %v: %v", c.campos, err)
		}
	}
	out, err := ApplyPageInsertion(PageReplacement, map[string]string{"paginas": "4", "de": "2", "conservar": "1"}, uno(), dos)
	if err != nil {
		t.Fatal(err)
	}
	if got := paginasDichas(t, reabrir(t, out)); got != "uno1 uno2 uno3 dos2" {
		t.Errorf("páginas %s", got)
	}
}

// Al insertar solo unas páginas de otro, llegan con sus marcadores y sin lo que es del
// documento entero.
func TestInsertarSoloAlgunasDeOtro(t *testing.T) {
	t.Parallel()
	out, err := ApplyPageInsertion(PageInsertion, map[string]string{"tras": "1", "de": "3,1"}, libroDePrueba(t, "uno", "es"), libroDePrueba(t, "dos", "en"))
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	if got := paginasDichas(t, d); got != "uno1 dos3 dos1 uno2 uno3 uno4" {
		t.Errorf("páginas %s", got)
	}
	if got := indiceEscrito(d); got != "uno portada:0 uno capitulo:3 >uno apartado:4 uno anexo:5 dos portada:2 dos capitulo:-1 >dos apartado:1" {
		t.Errorf("marcadores %s", got)
	}
	if got := adjuntosEscritos(d); !slices.Equal(got, []string{"datos.txt"}) {
		t.Errorf("adjuntos %v", got)
	}
	if todo := todoElTexto(d); strings.Contains(todo, "dos SECRETO DOS") || strings.Contains(todo, "dos texto cuatro") || !strings.Contains(todo, "dos SECRETO UNO") {
		t.Error("el texto de accesibilidad no es el de las páginas que entraron")
	}
}

// Un marcador que solo es un título habla del documento entero: no llega con unas páginas.
func TestInsertarSoloAlgunasSinLosTitulosDeOtro(t *testing.T) {
	t.Parallel()
	conTitulo := func() *PDFDoc {
		return reabrir(t, pdfMinimo(t, "<< /Size 8 /Root 1 0 R >>", []string{
			"<< /Type /Catalog /Pages 2 0 R /Outlines 5 0 R >>",
			"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>",
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>",
			"<< /Type /Outlines /First 6 0 R /Last 7 0 R /Count 2 >>",
			"<< /Title (parte) /Parent 5 0 R /Next 7 0 R >>",
			"<< /Title (hoja) /Parent 5 0 R /Prev 6 0 R /Dest [4 0 R /Fit] >>",
		}))
	}
	for _, c := range []struct {
		de     []int
		indice string
	}{{nil, "parte:-1 hoja:2"}, {[]int{1}, "hoja:1"}} {
		d := insertar(t, docDePrueba(t, "uno"), Insercion{Tras: 1, Otros: []*PDFDoc{conTitulo()}, DeOtros: [][]int{c.de}})
		if got := indiceEscrito(d); got != c.indice {
			t.Errorf("con las páginas %v, marcadores %q; quería %q", c.de, got, c.indice)
		}
	}
}
