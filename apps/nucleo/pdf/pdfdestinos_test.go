// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// conDestinos son tres hojas de 100 por 200 —los objetos 3, 4 y 5— con eso en el catálogo, eso
// en la primera hoja y los demás objetos desde el 6.
func conDestinos(t *testing.T, catalogo, pagina string, objs ...string) *PDFDoc {
	t.Helper()
	const hoja = "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 200] "
	todos := append([]string{
		"<< /Type /Catalog /Pages 2 0 R " + catalogo + " >>", "<< /Type /Pages /Count 3 /Kids [3 0 R 4 0 R 5 0 R] >>",
		hoja + pagina + " >>", hoja + ">>", hoja + "/Rotate 90 >>",
	}, objs...)
	return reabrir(t, pdfMinimo(t, fmt.Sprintf(`<< /Size %d /Root 1 0 R >>`, len(todos)+1), todos))
}

func (n DestinoConNombre) String() string {
	altura := "-"
	if n.Altura != nil {
		altura = fmt.Sprint(*n.Altura)
	}
	s := fmt.Sprintf("%s:%d:%s:%s", n.Nombre, n.Pagina, altura, n.Zoom)
	if n.Enlaces+n.Marcadores > 0 || n.Apertura {
		s += fmt.Sprintf(" %de %dm", n.Enlaces, n.Marcadores)
	}
	if n.Apertura {
		s += " abre"
	}
	return s
}

func listados(d *PDFDoc) string {
	return strings.Trim(fmt.Sprint(d.DestinosConNombre().Destinos), "[]")
}

func idDe(t *testing.T, d *PDFDoc, nombre string) IDDeDestino {
	t.Helper()
	for _, n := range d.DestinosConNombre().Destinos {
		if n.Nombre == nombre {
			return n.ID
		}
	}
	t.Fatalf("no está %q entre %s", nombre, listados(d))
	return ""
}

func conDestino(t *testing.T, d *PDFDoc, c CambioDeDestino) *PDFDoc {
	t.Helper()
	out, err := CambiarDestinoPDF(d, c)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, d.buf) {
		t.Fatal("se anexa, y se ha reescrito")
	}
	return reabrir(t, out)
}

func TestLosDestinosConNombre(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ caso, catalogo, quiere string }{
		{"ninguno", "", ""},
		{"las vistas", `/Names << /Dests << /Names [(a) [3 0 R /XYZ 0 150 1.5] (b) [4 0 R /Fit] (c) << /D [4 0 R /FitH 40] >> (d) [5 0 R /XYZ 30 0 null] (e) [99 0 R /Fit] (f) [4 0 R /FitR 0 10 20 60]] >> >>`, "a:0:50:150 b:1:-:pagina c:1:160:ancho d:2:30: e:-1:-:pagina f:1:140:"},
		{"las dos tablas, y manda la llana", `/Dests << /b [4 0 R /Fit] >> /Names << /Dests << /Names [(a) [3 0 R /Fit] (b) [5 0 R /Fit]] >> >>`, "a:0:-:pagina b:1:-:pagina"},
		{"en UTF-16, en UTF-8 y en Latín", `/Dests << /a#c3#b1o [4 0 R] >> /Names << /Dests << /Names [<FEFF00F1> [3 0 R] <F1> [4 0 R]] >> >>`, "año:1:-: ñ:1:-: ñ:0:-:"},
		{"el primero de los repetidos", `/Names << /Dests << /Names [(a) [4 0 R] (a) [3 0 R]] >> >>`, "a:1:-:"},
		{"el repetido que se encuentra", `/Names << /Dests << /Kids [<< /Limits [(m) (z)] /Names [(a) [4 0 R]] >> << /Limits [(a) (c)] /Names [(a) [3 0 R]] >>] >> >>`, "a:0:-:"},
		{"el repetido que se encuentra detrás", `/Names << /Dests << /Kids [<< /Limits [(a) (c)] /Names [(m) [4 0 R]] >> << /Limits [(m) (z)] /Names [(m) [3 0 R]] >>] >> >>`, "m:0:-:"},
		{"el que está demasiado hondo", "/Names << /Dests << /Kids [" + hondo(maxProfundidadIndice, "<< /Names [(a) [4 0 R]] >>") + " << /Names [(a) [3 0 R]] >>] >> >>", "a:0:-:"},
		{"el que nadie encuentra, también", `/Names << /Dests << /Limits [(m) (z)] /Kids [<< /Limits [(a) (c)] /Names [(a) [4 0 R]] >>] >> >>`, "a:1:-:"},
		{"sin nombre o con uno que no lo es", `/Names << /Dests << /Names [() [4 0 R] 7 [4 0 R] (b) [3 0 R] (c)] >> >>`, "b:0:-:"},
		{"con un bucle", `/Names << /Dests 6 0 R >>`, "a:1:-:"},
		{"que no son un árbol", `/Dests [1] /Names << /Dests (x) >>`, ""},
	} {
		d := conDestinos(t, c.catalogo, "", `<< /Kids [7 0 R 6 0 R] >>`, `<< /Names [(a) [4 0 R]] /Kids [6 0 R 7 0 R] >>`)
		if hay := listados(d); hay != c.quiere {
			t.Errorf("%s: %s", c.caso, hay)
		}
		// Cada uno va adonde un enlace.
		for _, n := range d.DestinosConNombre().Destinos {
			if c.caso != "el que nadie encuentra, también" && d.paginaDeDestino(pdfString(n.ID), d.paginaPorObjeto()) != n.Pagina {
				t.Errorf("%s: %s va a otro sitio desde un enlace", c.caso, n)
			}
		}
	}
}

// usado es un documento cuyo destino «a» lo usa todo lo que puede usarlo.
func usado(t *testing.T) *PDFDoc {
	t.Helper()
	const anot = "/Type /Annot /Rect [0 0 9 9] "
	return conDestinos(
		t,
		`/Names << /Dests << /Names [(a) [4 0 R /XYZ 0 150 null] (b) [5 0 R /Fit]] >> /JavaScript << /Names [(x) << /S /JavaScript /JS (1) >>] >> >>
		/OpenAction << /S /GoTo /D (a) >> /Outlines 6 0 R /AA << /DP << /S /GoTo /D (a) >> >>`,
		`/Annots 10 0 R /AA << /O << /S /GoTo /D (a) >> >>`,
		`<< /First 7 0 R /Last 8 0 R >>`,
		`<< /Title (Uno) /Parent 6 0 R /Next 8 0 R /First 9 0 R /Last 9 0 R /Count 1 /Dest (a) >>`,
		`<< /Title (Dos) /Parent 6 0 R /Prev 7 0 R /A 11 0 R >>`,
		`<< /Title (Hijo) /Parent 7 0 R /Dest (b) >>`,
		`[<< `+anot+`/Subtype /Link /Dest (a) >> 12 0 R << `+anot+`/Subtype /Link /A << /S /GoToR /F (o.pdf) /D (a) >> >>
		<< `+anot+`/Subtype /Link /A << /S /URI /URI (https://example.org) /Next [<< /S /GoTo /D (a) >>] >> >>
		<< `+anot+`/Subtype /Widget /FT /Btn /T (boton) /AA 13 0 R >> << `+anot+`/Subtype /Link /Dest (b) >>]`,
		`<< /S /GoTo /D (a) /Next 11 0 R >>`,
		`<< `+anot+`/Subtype /Link /A 11 0 R >>`,
		`<< /U << /S /GoTo /D (a) >> /D << /S /GoTo /D (b) >> >>`,
	)
}

// hondo mete esa rama de un árbol de nombres debajo de otras tantas.
func hondo(ramas int, hoja string) string {
	return strings.Repeat("<< /Kids [", ramas) + hoja + strings.Repeat("] >>", ramas)
}

func TestQuienUsaUnDestino(t *testing.T) {
	t.Parallel()
	d := usado(t)
	// Una página que está dos veces tiene los enlaces una.
	d.paginas = append(d.paginas, d.paginas[0])
	if hay := listados(d); hay != "a:1:50: 2e 2m abre b:2:-:pagina 1e 1m" {
		t.Error(hay)
	}
}

func TestRenombrarUnDestino(t *testing.T) {
	t.Parallel()
	d := usado(t)
	antes := strings.Count(string(d.buf), "(a)")
	otra := conDestino(t, d, CambioDeDestino{ID: idDe(t, d, "a"), Nombre: " Año\n uno "})
	if hay := listados(otra); hay != "b:2:-:pagina 1e 1m Año uno:1:50: 2e 2m abre" {
		t.Error(hay)
	}
	// Todos menos el que es de otro documento, y sin perder los guiones.
	escrito := string(otra.buf[len(d.buf):])
	nuevo := string(serializarObjetoPDF(cadenaUTF16("Año uno")))
	if n := strings.Count(escrito, nuevo); n != antes-1 {
		t.Errorf("cambian %d de %d:\n%s", n, antes-1, escrito)
	}
	if !strings.Contains(escrito, "/D (a)") || !strings.Contains(escrito, "/JavaScript") {
		t.Errorf("se pierde algo:\n%s", escrito)
	}
	// Con el mismo nombre no cambia nada.
	if hay := listados(conDestino(t, d, CambioDeDestino{ID: idDe(t, d, "a"), Nombre: "a"})); hay != listados(d) {
		t.Error(hay)
	}
	for _, nombre := range []string{"b", "b "} {
		if _, err := CambiarDestinoPDF(d, CambioDeDestino{ID: idDe(t, d, "a"), Nombre: nombre}); !errors.Is(err, ErrNombreDeDestino) {
			t.Errorf("%q da %v", nombre, err)
		}
	}
}

// En la tabla llana los nombres son /Nombres, y quien los usa también.
func TestRenombrarUnDestinoDeLaTablaLlana(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ caso, tabla string }{
		{"dentro", "/Dests << /a [4 0 R /Fit] /b [5 0 R /Fit] >>"},
		{"en su objeto", "/Dests 6 0 R"},
	} {
		d := conDestinos(t, c.tabla, `/Annots [<< /Type /Annot /Subtype /Link /Rect [0 0 9 9] /Dest /a >>]`, `<< /a [4 0 R /Fit] /b [5 0 R /Fit] >>`)
		otra := conDestino(t, d, CambioDeDestino{ID: "a", Nombre: "ñ"})
		if hay := listados(otra); hay != "b:2:-:pagina ñ:1:-:pagina 1e 0m" {
			t.Errorf("%s: %s", c.caso, hay)
		}
		if escrito := string(otra.buf[len(d.buf):]); !strings.Contains(escrito, "/Dest /#C3#B1") || strings.Contains(escrito, "/Names") {
			t.Errorf("%s: %s", c.caso, escrito)
		}
	}
	// Si está en las dos, en las dos.
	d := conDestinos(t, `/Dests << /a [4 0 R] >> /Names << /Dests << /Names [(a) [5 0 R]] >> >>`, "")
	if hay := listados(conDestino(t, d, CambioDeDestino{ID: "a", Nombre: "z"})); hay != "z:1:-:" {
		t.Error(hay)
	}
	if hay := listados(conDestino(t, d, CambioDeDestino{ID: "a", Quitar: true})); hay != "" {
		t.Error(hay)
	}
}

func TestPonerMoverYQuitarUnDestino(t *testing.T) {
	t.Parallel()
	altura := 30.0
	d := conDestino(t, conDestinos(t, "/Dests << / [3 0 R] >>", ""), CambioDeDestino{Nombre: "Primero", Sitio: &SitioDeDestino{Pagina: 2, Altura: &altura}})
	if hay := listados(d); hay != "Primero:2:30:" {
		t.Error(hay)
	}
	d = conDestino(t, d, CambioDeDestino{Nombre: "Índice", Sitio: &SitioDeDestino{Pagina: 1}})
	d = conDestino(t, d, CambioDeDestino{ID: idDe(t, d, "Primero"), Sitio: &SitioDeDestino{Altura: &altura}})
	if hay := listados(d); hay != "Primero:0:30: Índice:1:-:" || idDe(t, d, "Índice") != IDDeDestino(cadenaUTF16("Índice")) {
		t.Error(hay)
	}

	// Al quitarlo, quien lo usa se queda sin ir a ningún sitio.
	d = usado(t)
	otra := conDestino(t, d, CambioDeDestino{ID: idDe(t, d, "a"), Quitar: true})
	if hay := listados(otra); hay != "b:2:-:pagina 1e 1m" {
		t.Error(hay)
	}
	if i := otra.IndiceDelDocumento(); len(i) != 3 || i[0].Pagina != -1 || len(otra.EnlacesDelDocumento()) != 2 {
		t.Errorf("queda %+v y %+v", i, otra.EnlacesDelDocumento())
	}
	// El último se lleva el árbol, y el /Names si no había otra cosa.
	d = conDestinos(t, `/Names << /Dests << /Names [(a) [4 0 R]] >> >>`, "")
	if otra = conDestino(t, d, CambioDeDestino{ID: "a", Quitar: true}); otra.catalogo()["Names"] != nil {
		t.Errorf("queda %v", otra.catalogo())
	}

	// Un árbol que no se puede leer entero no se reescribe.
	largo := conDestinos(t, "/Names << /Dests "+hondo(4*maxProfundidadIndice+1, "<< /Names [(a) [4 0 R]] >>")+" >>", "")
	if _, err := CambiarDestinoPDF(largo, CambioDeDestino{Nombre: "x", Sitio: &SitioDeDestino{}}); !esDeEntrada(err) {
		t.Errorf("con el árbol a medias da %v", err)
	}

	for _, malo := range []CambioDeDestino{
		{Nombre: "sin sitio"},
		{Sitio: &SitioDeDestino{}},
		{Nombre: "\n", Sitio: &SitioDeDestino{}},
		{Nombre: "x", Sitio: &SitioDeDestino{Pagina: 3}},
		{Nombre: "x", Sitio: &SitioDeDestino{Pagina: -1}},
	} {
		if _, err := CambiarDestinoPDF(d, malo); !esDeEntrada(err) {
			t.Errorf("%+v da %v", malo, err)
		}
	}
	if _, err := CambiarDestinoPDF(d, CambioDeDestino{ID: "no", Quitar: true}); !errors.Is(err, ErrSinDestino) {
		t.Errorf("uno que no está da %v", err)
	}
}

// Con muchos, el árbol va en hojas con sus /Limits, y cada nombre se sigue encontrando.
func TestElArbolDeDestinosPartido(t *testing.T) {
	t.Parallel()
	const total = 3*hojasDelArbol + 5
	var b strings.Builder
	for i := range total {
		// Al revés: también se ordena.
		fmt.Fprintf(&b, "(n%05d) [%d 0 R /Fit] ", total-i, 3+(total-i)%3)
	}
	d := conDestinos(t, `/Names << /EmbeddedFiles << /Names [(f) 1 0 R] >> /Dests << /Names [`+b.String()+`] >> >>`, "")
	otra := conDestino(t, d, CambioDeDestino{ID: idDe(t, d, "n00300"), Nombre: "Año"})
	nombres, _ := otra.resolver(otra.catalogo()["Names"]).(pdfDict)
	arbol, _ := otra.resolver(nombres["Dests"]).(pdfDict)
	hojas, _ := arbol["Kids"].(pdfArray)
	if len(hojas) != 5 || arbol["Limits"] != nil || nombres["EmbeddedFiles"] == nil {
		t.Fatalf("el árbol es %v dentro de %v", arbol, nombres)
	}
	anterior := ""
	for _, h := range hojas {
		hoja, _ := otra.resolver(h).(pdfDict)
		pares, limites := hoja["Names"].(pdfArray), hoja["Limits"].(pdfArray)
		if comoCadena(limites[0]) != comoCadena(pares[0]) || comoCadena(limites[1]) != comoCadena(pares[len(pares)-2]) {
			t.Errorf("los límites son %v", limites)
		}
		texto := ""
		for i := 0; i < len(pares); i += 2 {
			if comoCadena(pares[i]) <= anterior {
				t.Fatalf("%v va detrás de %q", pares[i], anterior)
			}
			anterior = comoCadena(pares[i])
			// Y por orden alfabético, que es como lo mira PDFium.
			if texto > textoDelTitulo(pares[i]) {
				t.Fatalf("%q va detrás de %q en su hoja", pares[i], texto)
			}
			texto = textoDelTitulo(pares[i])
		}
	}
	for i := 1; i <= total; i++ {
		nombre := fmt.Sprintf("n%05d", i)
		if i == 300 {
			nombre = string(cadenaUTF16("Año"))
		}
		if hay := otra.paginaDeDestino(pdfString(nombre), otra.paginaPorObjeto()); hay != i%3 {
			t.Fatalf("%s va a %d", nombre, hay)
		}
	}
	if l := otra.DestinosConNombre(); l.Total != total || len(l.Destinos) != total {
		t.Errorf("son %d de %d", len(l.Destinos), l.Total)
	}
}

func TestSeEnsenanTantosDestinos(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	for i := range maxDestinos + 2 {
		fmt.Fprintf(&b, "/n%05d [3 0 R] ", i)
	}
	l := conDestinos(t, "/Dests << "+b.String()+">>", "").DestinosConNombre()
	if l.Total != maxDestinos+2 || len(l.Destinos) != maxDestinos || l.Destinos[0].Nombre != "n00000" {
		t.Errorf("son %d de %d", len(l.Destinos), l.Total)
	}
}

// Un enlace que se pone o se cambia puede ir a uno, y dice a cuál.
func TestUnEnlaceAUnDestino(t *testing.T) {
	t.Parallel()
	d := conDestinos(t, `/Dests << /llano [5 0 R] >> /Names << /Dests << /Names [(a) [4 0 R]] >> >>`, "")
	out, err := CambiarEnlacesPDF(d, CambiosDeEnlaces{Poner: []EnlaceNuevo{
		{Rect: [4]float64{0, 0, 9, 9}, AdondeLleva: AdondeLleva{Nombrado: "a"}},
		{Rect: [4]float64{20, 0, 29, 9}, AdondeLleva: AdondeLleva{Nombrado: "llano"}},
		{Rect: [4]float64{40, 0, 49, 9}, AdondeLleva: AdondeLleva{Destino: 1}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, out)
	enlaces := d.EnlacesDelDocumento()
	hay := make([]string, len(enlaces))
	for i, e := range enlaces {
		hay[i] = fmt.Sprintf("%d %s", e.Destino, e.Nombrado)
	}
	if !slices.Equal(hay, []string{"1 a", "2 llano", "1 "}) || !strings.Contains(string(out), "/Dest /llano") {
		t.Errorf("%q", hay)
	}
	if _, err := CambiarEnlacesPDF(d, CambiosDeEnlaces{Cambiar: []EnlaceCambiado{{AdondeLleva: AdondeLleva{Nombrado: "no"}}}}); !errors.Is(err, ErrSinDestino) {
		t.Errorf("a uno que no está da %v", err)
	}
	// Y uno que va por una acción.
	if e := usado(t).EnlacesDelDocumento(); e[1].Nombrado != "a" {
		t.Errorf("%+v", e)
	}
}

// Por las operaciones, en el resumen, y preguntando antes en uno firmado.
func TestOperacionesDeLosDestinos(t *testing.T) {
	t.Parallel()
	d := conDestinos(t, "", "")
	if n, hay := Summary(d, 0)["destinos"]; hay {
		t.Errorf("sin destinos dice %v", n)
	}
	entrada := func(op, destino string) EditOperationInput {
		return EditOperationInput{Fields: map[string]string{"op": op, "cambio": destino}}
	}
	poner := entrada("cambiar-destino", `{"nombre":"aquí","sitio":{"pagina":1,"altura":20}}`)
	res, err := ApplyEditOperation(d, poner)
	if err != nil {
		t.Fatal(err)
	}
	d = reabrir(t, res.Data)
	if n := Summary(d, 0)["destinos"]; n != 1 {
		t.Errorf("el resumen dice %v", n)
	}
	lista, err := ApplyEditOperation(d, entrada("destinos", ""))
	quiere := `{"destinos":[{"id":"/v8AYQBxAHUA7Q==","nombre":"aquí","pagina":1,"altura":20}],"total":1}`
	if err != nil || string(lista.Data) != quiere {
		t.Errorf("%s, %v", lista.Data, err)
	}
	for _, malo := range []string{"", "[]", `{"nombre":"x","guion":1}`} {
		if _, err := ApplyEditOperation(d, entrada("cambiar-destino", malo)); err == nil {
			t.Errorf("%q no falla", malo)
		}
	}
	vacio, _ := json.Marshal(conDestinos(t, "", "").DestinosConNombre())
	if string(vacio) != `{"destinos":[],"total":0}` {
		t.Errorf("sin ninguno da %s", vacio)
	}

	firmado := reabrir(t, firmadoConFormulario(t))
	poner = entrada("cambiar-destino", `{"nombre":"aquí","sitio":{"pagina":0}}`)
	if _, err = ApplyEditOperation(firmado, poner); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("firmado da %v", err)
	}
	p1, err := os.ReadFile(filepath.Join("testdata", "pdf", "certificacion-p1.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = CambiarDestinoPDF(reabrir(t, p1), CambioDeDestino{Nombre: "aquí", Sitio: &SitioDeDestino{}}); !errors.Is(err, ErrInvalidaFirmas) {
		t.Errorf("con una certificación que no admite cambios da %v", err)
	}
	if _, err = CambiarDestinoPDF(roto(t, firmadoConFormulario(t)), CambioDeDestino{Nombre: "aquí", Sitio: &SitioDeDestino{}}); !errors.Is(err, ErrNoIncremental) {
		t.Errorf("firmado y roto da %v", err)
	}
	if _, err = ApplyEditOperation(firmado, entrada("destinos", "")); err != nil {
		t.Errorf("mirarlos en uno firmado da %v", err)
	}
	firmado.PermitirInvalidarFirmas()
	if res, err = ApplyEditOperation(firmado, poner); err != nil || !strings.HasPrefix(listados(reabrir(t, res.Data)), "aquí:") {
		t.Errorf("con permiso da %v", err)
	}
}
