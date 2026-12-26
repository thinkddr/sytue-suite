// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

// webDe escribe el HTML, comprueba que cada etiqueta se cierra en su sitio y da el cuerpo.
func webDe(t *testing.T, d Documento, op Opciones) (cuerpo, todo string) {
	t.Helper()
	op.Formato = HTML
	b, err := Escribir(d, op)
	if err != nil {
		t.Fatal(err)
	}
	todo = string(b)
	_, resto, _ := strings.Cut(todo, "<!DOCTYPE html>")
	lector := xml.NewDecoder(strings.NewReader(resto))
	lector.Strict = false
	lector.AutoClose = []string{"meta", "br", "img"}
	lector.Entity = xml.HTMLEntity
	var abiertas []string
	for {
		x, err := lector.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("%v\n%s", err, todo)
		}
		switch e := x.(type) {
		case xml.StartElement:
			if n := e.Name.Local; n != "meta" && n != "br" && n != "img" {
				abiertas = append(abiertas, n)
			}
		case xml.EndElement:
			if n := len(abiertas); n == 0 || abiertas[n-1] != e.Name.Local {
				t.Fatalf("se cierra %s con %v abiertas\n%s", e.Name.Local, abiertas, todo)
			}
			abiertas = abiertas[:len(abiertas)-1]
		}
	}
	if len(abiertas) > 0 {
		t.Errorf("sin cerrar: %v", abiertas)
	}
	_, cuerpo, _ = strings.Cut(todo, "<body>\n")
	cuerpo, _, _ = strings.Cut(cuerpo, "</body>")
	return cuerpo, todo
}

func con(p Pieza, clase Clase, nivel int, signo string) Pieza {
	p.Clase, p.Nivel, p.Signo = clase, nivel, signo
	return p
}

func llano(s string) Pieza { return texto(s, Caja{}) }

func TestLaPaginaWeb(t *testing.T) {
	d := Documento{Autor: `Ana "la jefa"`, Idioma: "pt-PT", Hojas: []Hoja{pagina(1, con(llano("Uno\n<dos>"), Titulo, 2, ""), llano("a & b"))}}
	cuerpo, todo := webDe(t, d, Opciones{})
	igual(t, "cuerpo", cuerpo, "<section id=\"pagina-1\">\n<h2>Uno<br>&lt;dos&gt;</h2>\n<p>a &amp; b</p>\n</section>\n")
	lleva(t, todo, `<!DOCTYPE html>`, `<html lang="pt-PT">`, `<title>Uno &lt;dos&gt;</title>`, `content="Ana &#34;la jefa&#34;"`, `<meta charset="utf-8">`)

	d = Documento{Idioma: `es" onload="x`, Hojas: []Hoja{pagina(1, llano("x")), pagina(2, llano("y"))}}
	d.Hojas[0].RTL = true
	cuerpo, todo = webDe(t, d, Opciones{Nombres: Nombres{Documento: "Document"}})
	lleva(t, todo, `<html dir="rtl">`, `<title>Document</title>`)
	lleva(t, cuerpo, `<section id="pagina-2" dir="ltr">`)
	if strings.Contains(todo, "onload") {
		t.Error("el idioma no es uno")
	}
	d.Titulo = "Informe"
	_, todo = webDe(t, d, Opciones{})
	lleva(t, todo, `<title>Informe</title>`)
}

func TestLosNivelesDeUnTitulo(t *testing.T) {
	cuerpo, _ := webDe(t, Documento{Hojas: []Hoja{pagina(1, con(llano("a"), Titulo, 0, ""), con(llano("b"), Titulo, 6, ""), con(llano("c"), Titulo, 9, ""))}}, Opciones{})
	lleva(t, cuerpo, "<h1>a</h1>", "<h6>b</h6>", "<h6>c</h6>")
}

func TestLaLetraEnLaWeb(t *testing.T) {
	p := llano("")
	p.Alinear = Centro
	p.Tramos = []Tramo{
		{Texto: "n", Letra: Letra{Negrita: true}},
		{Texto: " ", Letra: Letra{Subrayada: true}},
		{Texto: "c", Letra: Letra{Cursiva: true, Subrayada: true, Tachada: true}},
		{Texto: "2", Letra: Letra{Sube: 1}},
		{Texto: "3", Letra: Letra{Sube: -1}},
		{Texto: "rojo", Letra: Letra{Color: "CC0000"}},
		{Texto: "otro", Letra: Letra{Color: "cc0000"}},
		{Texto: "blanco", Letra: Letra{Color: "ffffff"}},
		{Texto: "marcado", Letra: Letra{Color: "ffffff", Resaltado: "000080"}},
		{Texto: "fija", Letra: Letra{Genero: Fija}},
	}
	cuerpo, todo := webDe(t, Documento{Hojas: []Hoja{pagina(1, p, con(negrita(llano("t")), Titulo, 1, ""))}}, Opciones{})
	lleva(t, cuerpo, `<p class="c1"><strong>n</strong> <em><u><s>c</s></u></em><sup>2</sup><sub>3</sub>`+
		`<span class="c2">rojo</span><span class="c2">otro</span>blanco<span class="c3">marcado</span><span class="c4">fija</span></p>`, "<h1>t</h1>")
	lleva(t, todo, ".c1{text-align:center;}\n.c2{color:#cc0000;}\n.c3{background:#000080;color:#ffffff;}\n.c4{font-family:monospace;}\n</style>")
}

func TestLosEnlacesDeLaWeb(t *testing.T) {
	p := llano("")
	gorda := Letra{Negrita: true}
	p.Tramos = []Tramo{
		{Texto: "uno ", URL: "https://sytue.eu/?a=1&b=2"},
		{Texto: "mismo", URL: "https://sytue.eu/?a=1&b=2", Letra: gorda},
		{Texto: "correo", URL: "mailto:a@sytue.eu", Letra: Letra{Subrayada: true}},
		{Texto: "malo", URL: "javascript:alert(1)"},
		{Texto: "fichero", URL: "file:///etc/passwd"},
		{Texto: "dos", Pagina: 7},
		{Texto: "fuera", Pagina: 3},
	}
	cuerpo, _ := webDe(t, Documento{Hojas: []Hoja{pagina(5, p), pagina(7, llano("x"))}}, Opciones{})
	lleva(t, cuerpo, `<a href="https://sytue.eu/?a=1&amp;b=2">uno <strong>mismo</strong></a><a href="mailto:a@sytue.eu">correo</a>malofichero<a href="#pagina-7">dos</a>fuera</p>`, `<section id="pagina-7">`)
}

func TestLasListasDeLaWeb(t *testing.T) {
	e := func(s, signo string, nivel int) Pieza { return con(llano(s), Elemento, nivel, signo) }
	cuerpo, todo := webDe(t, Documento{Hojas: []Hoja{pagina(1,
		e("a", "•", 0), e("a1", "1.", 1), e("a2", "2.", 1), e("a4", "4.", 1), e("a5", "5.", 1), e("b", "•", 0),
		llano("corta"),
		e("c", "3.", 0), e("d", "a)", 0), e("e", "✓", 0), e("f", "", 0), e("g", `<"\`, 0), e("h", "o", 2),
	), pagina(2, e("i", "•", 3), e("j", "•", 1))}}, Opciones{})
	cuerpo = strings.ReplaceAll(cuerpo, "\n", "")
	igual(t, "listas", cuerpo, `<section id="pagina-1">`+
		`<ul><li>a<ol><li>a1</li><li>a2</li><li value="4">a4</li><li>a5</li></ol></li><li>b</li></ul>`+
		`<p>corta</p>`+
		`<ol><li value="3">c</li><li class="c1">d</li></ol><ul><li class="c2">e</li><li class="c3">f</li><li class="c4">g<ul><li>h</li></ul></li></ul></section>`+
		`<section id="pagina-2"><ul><li>i</li></ul><ul><li>j</li></ul></section>`)
	lleva(t, todo, `.c1{list-style-type:"a) ";}`, `.c2{list-style-type:"✓ ";}`, `.c3{list-style-type:none;}`, `.c4{list-style-type:"\3c \22 \5c  ";}`)
}

func TestLasTablasDeLaWeb(t *testing.T) {
	d := tablaDe(50, 60, []float64{50, 50, 50}, 2, "a|·|b", "·|c|d", "e|f|·", "·|g|h")
	d.Filas[0].Celdas[0].Columnas = 2
	d.Filas[2].Celdas[0].Filas, d.Filas[2].Celdas[0].Vertical = 9, Centro
	raya := Borde{Grosor: 0.5, Color: "800000"}
	c := &d.Filas[3].Celdas[0]
	c.Fondo, c.Bordes = "FFCC99", [4]Borde{raya, raya, raya, raya}
	c.Piezas[0].Alinear, c.Piezas[0].Tramos[0].Letra.Color = Derecha, "ffffff"
	d.Filas[3].Celdas[1].Bordes[2] = Borde{Grosor: 2.25}
	d.Filas[3].Celdas[1].Piezas = append(d.Filas[3].Celdas[1].Piezas, con(llano("i"), Elemento, 0, "•"))
	d.Filas[0].Celdas[0].Piezas[0] = negrita(d.Filas[0].Celdas[0].Piezas[0])
	cuerpo, todo := webDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{})
	igual(t, "tabla", strings.ReplaceAll(cuerpo, "\n", ""), `<section id="pagina-1"><table>`+
		`<thead><tr><th scope="colgroup" colspan="2">a</th><th scope="col">b</th></tr><tr><td></td><th scope="col">c</th><th scope="col">d</th></tr></thead>`+
		`<tbody><tr><td rowspan="2" class="c1">e</td><td>f</td><td></td></tr>`+
		`<tr><td class="c2"><span class="c3">g</span></td><td class="c4"><p>h</p><ul><li>i</li></ul></td></tr></tbody></table></section>`)
	lleva(t, todo, `.c1{vertical-align:middle;}`, `.c2{background:#ffcc99;text-align:right;border:1px solid #800000;}`, `.c3{color:#ffffff;}`, `.c4{border-bottom:3px solid #000;}`)

	// Una celda que sale de la cabecera la deja sin <thead>, y una tabla toda de cabecera no tiene cuerpo.
	d = tablaDe(50, 60, []float64{50, 50}, 1, "a|b", "·|c")
	d.Filas[0].Celdas[0].Filas = 2
	cuerpo, _ = webDe(t, Documento{Hojas: []Hoja{pagina(1, d)}}, Opciones{})
	lleva(t, strings.ReplaceAll(cuerpo, "\n", ""), `<table><tbody><tr><th rowspan="2">a</th><th>b</th></tr><tr><td>c</td></tr></tbody></table>`)
	cuerpo, _ = webDe(t, Documento{Hojas: []Hoja{pagina(1, tablaDe(50, 60, []float64{50}, 1, "a"))}}, Opciones{})
	lleva(t, strings.ReplaceAll(cuerpo, "\n", ""), `<table><thead><tr><th scope="col">a</th></tr></thead></table>`)

	h := pagina(1, tablaDe(50, 60, []float64{50, 60}, 0, "dos|uno"))
	h.RTL = true
	cuerpo, _ = webDe(t, Documento{Hojas: []Hoja{h}}, Opciones{})
	lleva(t, cuerpo, `<td>uno</td><td>dos</td>`)
}

func TestLasImagenesDeLaWeb(t *testing.T) {
	d := Documento{Hojas: []Hoja{pagina(1, figura(Caja{0, 0, 72, 36}))}}
	d.Hojas[0].Piezas[0].Imagen.Tipo = "jpg"
	cuerpo, _ := webDe(t, d, Opciones{})
	lleva(t, cuerpo, `<img src="data:image/jpeg;base64,iVBORw==" alt="Logo «A&amp;B»" width="96" height="48">`)
	cuerpo, _ = webDe(t, d, Opciones{SinImagenes: true})
	igual(t, "sin imágenes", cuerpo, "<section id=\"pagina-1\">\n</section>\n")
}

// La cabecera y el pie, una vez; lo que sigue en otra página, junto; y lo girado, al final de la suya.
func TestLasPaginasDeCorrido(t *testing.T) {
	papel := func(s string, p Papel) Pieza { x := llano(s); x.Papel = p; return x }
	girada := func(s string, grados float64) Pieza { x := llano(s); x.Giro = grados; return x }
	parrafo := func(s string, renglones int) Pieza { x := llano(s); x.Renglones = renglones; return x }
	tabla := tablaDe(50, 700, []float64{50, 50}, 1, "a|b", "c|d")
	d := Documento{Hojas: []Hoja{
		pagina(1, girada("BORRADOR", 45), girada("De lado", 90), llano("Portada.")),
		pagina(2, papel("Informe", Cabecera), girada("BORRADOR", 45), girada("De lado", 90), tablaDe(50, 300, []float64{50}, 0, "z"), parrafo("Esto sigue en", 2), papel("2", Pie)),
		pagina(3, papel("Informe", Cabecera), parrafo("la otra.", 2), tabla, papel("3", Pie)),
		pagina(4, tablaDe(50, 60, []float64{50, 50}, 1, "a|b", "e|f")),
		pagina(5, tablaDe(50, 60, []float64{50, 50}, 1, "a|b", "g|h"), llano("Fin.")),
	}}
	cuerpo, _ := webDe(t, d, Opciones{})
	igual(t, "cuerpo", strings.ReplaceAll(strings.ReplaceAll(cuerpo, "\n", ""), ` scope="col"`, ""), `<section id="pagina-1"><p>Portada.</p><p>BORRADOR</p><p>De lado</p></section>`+
		`<section id="pagina-2"><header><p>Informe</p></header><table><tbody><tr><td>z</td></tr></tbody></table><p>Esto sigue en la otra.</p><p>De lado</p></section>`+
		`<section id="pagina-3"><table><thead><tr><th>a</th><th>b</th></tr></thead><tbody><tr><td>c</td><td>d</td></tr><tr><td>e</td><td>f</td></tr><tr><td>g</td><td>h</td></tr></tbody></table><footer><p>3</p></footer></section>`+
		`<section id="pagina-4"></section><section id="pagina-5"><p>Fin.</p></section>`)
	b, err := Escribir(d, Opciones{Formato: Plano})
	if err != nil {
		t.Fatal(err)
	}
	igual(t, "texto", string(b), "Portada.\n\nBORRADOR\n\nDe lado\n\fInforme\n\nz\n\nEsto sigue en la otra.\n\nDe lado\n\fa\tb\nc\td\ne\tf\ng\th\n\n3\n\f\fFin.\n")
}

func TestUnRecuadroDeLaWeb(t *testing.T) {
	p := llano("Aviso")
	p.Relleno, p.Tramos[0].Letra.Color = "000080", "FFFFFF"
	tabla := tablaDe(50, 100, []float64{50, 50}, 0, "a|b")
	tabla.Filas[0].Celdas[0].Piezas[0].Relleno = "FFCC99"
	c := &tabla.Filas[0].Celdas[1]
	c.Fondo, c.Piezas[0].Relleno = "ddeeff", "ddeeff"
	c.Piezas = append(c.Piezas, llano("c"))
	cuerpo, todo := webDe(t, Documento{Hojas: []Hoja{pagina(1, p, tabla)}}, Opciones{})
	lleva(t, cuerpo, `<p class="c1"><span class="c2">Aviso</span></p>`, `<td class="c3">a</td>`, "<td class=\"c4\"><p>b</p>\n<p>c</p>\n</td>")
	lleva(t, todo, ".c1{background:#000080;margin:0;padding:.5em;}\n.c2{color:#ffffff;}\n.c3{background:#ffcc99;}\n.c4{background:#ddeeff;}\n</style>")
}

func TestUnListadoDeLaWeb(t *testing.T) {
	p, uno := llano("if x {\n    z\n}"), llano("a\n b")
	cuerpo, todo := webDe(t, Documento{Hojas: []Hoja{pagina(1, p, uno, llano("c\nd e"), tablaDe(50, 100, []float64{50}, 0, "e  f"))}}, Opciones{})
	lleva(t, cuerpo, `<p class="c1">if x {<br>    z<br>}</p>`, `<p class="c1">a<br> b</p>`, `<p>c<br>d e</p>`, `<td class="c1">e  f</td>`)
	lleva(t, todo, `.c1{white-space:pre-wrap;}`)
}

// Lo que va en el mismo renglón se queda en él, cada cosa en su lado.
func TestLoDelMismoRenglonEnLaWeb(t *testing.T) {
	d := Documento{Hojas: []Hoja{pagina(1,
		texto("Total", Caja{50, 40, 90, 52}), texto("121,00 €", Caja{500, 40, 550, 52}),
		texto("Fecha", Caja{50, 60, 90, 72}), texto("hoy", Caja{120, 60, 150, 72}),
	)}}
	for i := range d.Hojas[0].Piezas {
		d.Hojas[0].Piezas[i].Columna = [2]float64{50, 550}
	}
	cuerpo, _ := webDe(t, d, Opciones{})
	lleva(t, cuerpo, `<p class="fila"><span>Total</span><span class="fin">121,00 €</span></p>`, `<p class="fila"><span>Fecha</span><span>hoy</span></p>`)
}

func TestElIndiceDeLaWeb(t *testing.T) {
	p := con(llano("Uno\t7"), Entrada, 1, "")
	p.Tramos[0].Pagina = 7
	cuerpo, todo := webDe(t, Documento{Hojas: []Hoja{pagina(7, p)}}, Opciones{})
	lleva(t, cuerpo, `<p class="entrada fila c1"><span><a href="#pagina-7">Uno</a></span><span class="guia"></span><span><a href="#pagina-7">7</a></span></p>`)
	lleva(t, todo, `.c1{margin-inline-start:1.5em;}`)
}

func TestElTexto(t *testing.T) {
	d := tablaDe(50, 60, []float64{50, 50, 50}, 1, "Zona|2025|", "Norte|·|12", "a|b|c")
	d.Filas[2].Celdas[1].Piezas = append(d.Filas[2].Celdas[1].Piezas, llano("d\te"))
	b, err := Escribir(Documento{Hojas: []Hoja{
		pagina(1, con(llano("Título"), Titulo, 1, ""), llano("Uno\ndos"), llano(" "),
			con(llano("a"), Elemento, 0, "•"), con(llano("b"), Elemento, 1, "1."), llano("tres"),
			con(llano("Cap. 1\t3"), Entrada, 0, ""), con(llano("Cap. 2\t5"), Entrada, 0, ""), d),
		pagina(2),
		pagina(3, llano("fin")),
	}}, Opciones{Formato: Plano})
	if err != nil {
		t.Fatal(err)
	}
	igual(t, "texto", string(b), "Título\n\nUno\ndos\n\n• a\n  1. b\n\ntres\n\nCap. 1\t3\nCap. 2\t5\n\nZona\t2025\nNorte\t\t12\na\tb d e\tc\n\f\ffin\n")
}
