// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Checks de anotaciones y formularios. Casi todos van hasta el final —se escribe
// el PDF, se vuelve a leer y se RENDERIZA— porque los dos fallos que de verdad
// duelen aquí son silenciosos: una anotación que se guarda y no se ve, y un
// campo que se rellena en el dato y sale vacío en la pantalla.
package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func anotarYLeer(t *testing.T, doc *PDFDoc, anots []Anotacion) *PDFDoc {
	t.Helper()
	salida, err := AnadirAnotacionesPDF(doc, anots)
	if err != nil {
		t.Fatalf("AnadirAnotacionesPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF anotado no abre: %v", err)
	}
	return d
}

// --- Anotaciones -------------------------------------------------------------

func TestResaltadoSeGuardaYSeVe(t *testing.T) {
	d := anotarYLeer(t, docDePrueba(t, "un parrafo cualquiera"), []Anotacion{{
		Tipo:     AnotResaltado,
		Cuadros:  [][4]float64{{100, 700, 300, 715}},
		Color:    [3]float64{1, 0.9, 0.2},
		Opacidad: 0.4,
	}})

	leidas := d.AnotacionesDelDocumento()
	if len(leidas) != 1 || leidas[0].Tipo != "Highlight" {
		t.Fatalf("anotaciones leídas = %+v", leidas)
	}

	// Y sobre todo: que se PINTE. Una anotación sin apariencia se guarda igual y
	// no la enseña ni el visor del navegador ni el del móvil.
	svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(svg, "#ffe633") {
		t.Errorf("el resaltado no llegó al render: %s", primerasLineas(svg))
	}
	// Multiplicar es lo que deja leer el texto por debajo del color.
	if !strings.Contains(svg, "mix-blend-mode:multiply") {
		t.Errorf("un resaltado que TAPA el texto no sirve: %s", primerasLineas(svg))
	}
}

func TestTintaCalculaSuCajaSola(t *testing.T) {
	// Sin /Rect: es el error más fácil desde el cliente, y una anotación con caja
	// vacía no la enseña ningún lector.
	d := anotarYLeer(t, docDePrueba(t, "hoja"), []Anotacion{{
		Tipo:   AnotTinta,
		Trazos: [][][2]float64{{{100, 100}, {150, 160}, {200, 100}}},
		Color:  [3]float64{0, 0, 1},
		Grosor: 3,
	}})
	leidas := d.AnotacionesDelDocumento()
	if len(leidas) != 1 {
		t.Fatalf("anotaciones = %+v", leidas)
	}
	r := leidas[0].Rect
	if r[0] > 100 || r[1] > 100 || r[2] < 200 || r[3] < 160 {
		t.Errorf("la caja %v no contiene el trazo", r)
	}
	svg, _ := d.RenderizarPaginaSVG(0, OpcionesRender{})
	if !strings.Contains(svg, "#0000ff") {
		t.Errorf("el trazo azul no se pintó: %s", primerasLineas(svg))
	}
}

func TestAnotacionSeImprime(t *testing.T) {
	// El bit 3 de /F. Sin él la anotación se ve en pantalla y DESAPARECE al
	// imprimir, que es la queja clásica de quien revisa en papel.
	salida, err := AnadirAnotacionesPDF(docDePrueba(t, "x"), []Anotacion{{
		Tipo: AnotRectangulo, Rect: [4]float64{10, 10, 50, 50},
	}})
	if err != nil {
		t.Fatalf("AnadirAnotacionesPDF: %v", err)
	}
	if !strings.Contains(string(salida), "/F 4") {
		t.Error("la anotación no lleva la bandera de imprimir")
	}
}

func TestAnotacionesConservanLasQueYaHabia(t *testing.T) {
	d := anotarYLeer(t, docDePrueba(t, "hoja"), []Anotacion{{
		Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "primera",
	}})
	d2 := anotarYLeer(t, d, []Anotacion{{
		Tipo: AnotNota, Rect: [4]float64{50, 50, 70, 70}, Texto: "segunda",
	}})
	leidas := d2.AnotacionesDelDocumento()
	if len(leidas) != 2 {
		t.Fatalf("esperaba 2 anotaciones, hay %d: %+v", len(leidas), leidas)
	}
}

// Al comentar una página cuyo /Annots es una referencia a la matriz, se
// perdían sus anotaciones y sus campos: solo se ampliaba la matriz si venía
// directa. Pasaba en 73 documentos del corpus; en los formularios de pdf.js
// desaparecían todos los campos de la página.
func TestAnotarConservaUnAnnotsIndirecto(t *testing.T) {
	t.Parallel()
	anotado, err := AnadirAnotacionesPDF(reabrir(t, conAnnotsIndirecto(t)), []Anotacion{{
		Tipo: AnotNota, Pagina: 0, Rect: [4]float64{150, 80, 170, 100}, Texto: "nueva",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if c := paginaPintada(t, anotado, 0).RGBAAt(30, 70); c.R != 0 || c.G != 0 || c.B != 255 {
		t.Errorf("la anotación de la página sale %v tras comentar; quería su azul", c)
	}
	d := reabrir(t, anotado)
	if leidas := d.AnotacionesDelDocumento(); len(leidas) != 2 {
		t.Errorf("anotaciones tras comentar = %+v; quería el cuadrado y la nota", leidas)
	}
	if campos := d.CamposDelFormulario(); len(campos) != 1 || campos[0].Valor != "Ana" {
		t.Errorf("campos tras comentar = %+v; quería «nombre» con «Ana»", campos)
	}
}

func TestAnotacionConservaAutorYTextoConTildes(t *testing.T) {
	d := anotarYLeer(t, docDePrueba(t, "hoja"), []Anotacion{{
		Tipo:  AnotNota,
		Rect:  [4]float64{10, 10, 30, 30},
		Texto: "Revisar la cláusula 3ª — año 2026",
		Autor: "Begoña Ríos",
	}})
	leidas := d.AnotacionesDelDocumento()
	if len(leidas) != 1 {
		t.Fatalf("anotaciones = %+v", leidas)
	}
	if leidas[0].Autor != "Begoña Ríos" {
		t.Errorf("autor = %q", leidas[0].Autor)
	}
	if !strings.Contains(leidas[0].Texto, "cláusula 3ª") {
		t.Errorf("texto = %q", leidas[0].Texto)
	}
}

func TestBorrarAnotacion(t *testing.T) {
	d := anotarYLeer(t, docDePrueba(t, "hoja"), []Anotacion{
		{Tipo: AnotNota, Rect: [4]float64{10, 10, 30, 30}, Texto: "una"},
		{Tipo: AnotNota, Rect: [4]float64{50, 50, 70, 70}, Texto: "otra"},
	})
	salida, err := BorrarAnotacionesPDF(d, []int{0})
	if err != nil {
		t.Fatalf("BorrarAnotacionesPDF: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	leidas := d2.AnotacionesDelDocumento()
	if len(leidas) != 1 || leidas[0].Texto != "otra" {
		t.Errorf("tras borrar la primera quedan: %+v", leidas)
	}
}

func TestAnotacionEnPaginaInexistenteFalla(t *testing.T) {
	_, err := AnadirAnotacionesPDF(docDePrueba(t, "una"), []Anotacion{{
		Tipo: AnotNota, Pagina: 7, Rect: [4]float64{0, 0, 10, 10},
	}})
	if err == nil {
		t.Error("una anotación en una página que no existe debe fallar, no perderse en silencio")
	}
}

func TestFlechaYMedidaSeDibujan(t *testing.T) {
	d := anotarYLeer(t, docDePrueba(t, "plano"), []Anotacion{
		{Tipo: AnotFlecha, Puntos: [][2]float64{{100, 100}, {200, 200}}, Color: [3]float64{1, 0, 0}},
		{
			Tipo: AnotMedida, Puntos: [][2]float64{{100, 300}, {300, 300}}, Etiqueta: "2,80 m",
			Color: [3]float64{0, 0.5, 1},
		},
	})
	svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(svg, "#ff0000") || !strings.Contains(svg, "#0080ff") {
		t.Errorf("faltan la flecha o la cota: %s", primerasLineas(svg))
	}
	if !strings.Contains(seCopia(t, svg), "2,80 m") {
		t.Errorf("la etiqueta de la medición no se pintó: %s", primerasLineas(svg))
	}
}

func TestAplanarAnotacionesLasDejaEnElContenido(t *testing.T) {
	d := anotarYLeer(t, docDePrueba(t, "hoja"), []Anotacion{{
		Tipo: AnotRectangulo, Rect: [4]float64{50, 50, 150, 150}, Color: [3]float64{1, 0, 0},
	}})
	salida, err := AplanarAnotacionesPDF(d)
	if err != nil {
		t.Fatalf("AplanarAnotacionesPDF: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	if len(d2.AnotacionesDelDocumento()) != 0 {
		t.Error("después de aplanar no puede quedar ninguna anotación suelta")
	}
	// Y sin embargo se tiene que seguir viendo: ahí está la gracia de aplanar.
	svg, err := d2.RenderizarPaginaSVG(0, OpcionesRender{SinAnotaciones: true})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(svg, "#ff0000") {
		t.Errorf("aplanar perdió el dibujo: %s", primerasLineas(svg))
	}
}

// --- Formularios -------------------------------------------------------------

// pdfConFormulario arma un PDF con un campo de texto y una casilla cuyo estado
// activado NO se llama «Yes», que es donde falla casi todo el mundo.
func pdfConFormulario(t *testing.T) []byte {
	t.Helper()
	apOn := "0 g 0 0 14 14 re f"
	apOff := "1 g 0 0 14 14 re f"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 6 0 R] /DA (/Helv 0 Tf 0 g) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [5 0 R 6 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (nombre) /TU (Nombre completo) ` +
			`/Rect [20 200 200 220] /DA (/Helv 10 Tf 0 g) /Ff 2 >>`,
		`<< /Type /Annot /Subtype /Widget /FT /Btn /T (acepto) /Rect [20 150 34 164] ` +
			`/AP << /N << /Marcado 7 0 R /Off 8 0 R >> >> /AS /Off >>`,
		fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length %d >>\nstream\n%s\nendstream",
			len(apOn), apOn),
		fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 14 14] /Length %d >>\nstream\n%s\nendstream",
			len(apOff), apOff),
	}
	return pdfMinimo(t, `<< /Size 9 /Root 1 0 R >>`, objs)
}

func TestLeerCamposDelFormulario(t *testing.T) {
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	campos := d.CamposDelFormulario()
	if len(campos) != 2 {
		t.Fatalf("esperaba 2 campos, hay %d: %+v", len(campos), campos)
	}

	texto := campos[0]
	if texto.Nombre != "nombre" || texto.Tipo != CampoTexto {
		t.Errorf("campo de texto = %+v", texto)
	}
	if texto.Etiqueta != "Nombre completo" {
		t.Errorf("la etiqueta (/TU) no se leyó: %q", texto.Etiqueta)
	}
	if !texto.Obligatorio {
		t.Error("el bit 2 de /Ff marca obligatorio y no se leyó")
	}
	if texto.Rect != [4]float64{20, 200, 200, 220} {
		t.Errorf("rect = %v", texto.Rect)
	}

	casilla := campos[1]
	if casilla.Tipo != CampoCasilla {
		t.Errorf("tipo de la casilla = %q", casilla.Tipo)
	}
	// El estado activado NO es «Yes»: cada generador elige el suyo, y ponerlo mal
	// deja la casilla marcada en el dato y vacía en la pantalla.
	if casilla.EstadoActivado != "Marcado" {
		t.Errorf("estado activado = %q, quería «Marcado»", casilla.EstadoActivado)
	}
}

// DoNotSpellCheck vale en los de texto y los desplegables; en otros, ese bit no dice nada.
func TestElCampoQueNoQuiereCorrector(t *testing.T) {
	campo := func(nombre, resto string) string {
		return "<< /Type /Annot /Subtype /Widget /Rect [10 10 90 30] /T (" + nombre + ") " + resto + " >>"
	}
	d := reabrir(t, pdfMinimo(t, "<< /Size 9 /Root 1 0 R >>", []string{
		"<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [4 0 R 5 0 R 6 0 R 7 0 R] >> >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Annots [4 0 R 5 0 R 6 0 R 7 0 R] >>",
		campo("sin", "/FT /Tx /Ff 4194304"), campo("con", "/FT /Tx"),
		campo("lista", "/FT /Ch /Ff 4587520 /Opt [(a)]"), campo("casilla", "/FT /Btn /Ff 4194304"),
	}))
	for nombre, quiero := range map[string]bool{"sin": true, "con": false, "lista": true, "casilla": false} {
		if c := campoDe(t, d, nombre); c.SinCorrector != quiero {
			t.Errorf("%s: %v", nombre, c.SinCorrector)
		}
	}
}

func TestRellenarCampoDeTexto(t *testing.T) {
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Ana Pérez"})
	if err != nil {
		t.Fatalf("RellenarFormularioPDF: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF relleno no abre: %v", err)
	}

	campos := d2.CamposDelFormulario()
	if len(campos) != 2 {
		t.Fatalf("el formulario se perdió al rellenarlo: %+v", campos)
	}
	if campos[0].Valor != "Ana Pérez" {
		t.Errorf("valor = %q", campos[0].Valor)
	}
	// Y que se VEA: un campo relleno solo en el dato sale vacío al imprimir.
	svg, err := d2.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(seCopia(t, svg), "Ana P") {
		t.Errorf("el valor no se dibujó: %s", primerasLineas(svg))
	}
}

func TestMarcarCasillaUsaSuEstadoPropio(t *testing.T) {
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"acepto": "si"})
	if err != nil {
		t.Fatalf("RellenarFormularioPDF: %v", err)
	}
	if !strings.Contains(string(salida), "/Marcado") {
		t.Error("la casilla no se marcó con SU estado")
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	if v := d2.CamposDelFormulario()[1].Valor; v != "Marcado" {
		t.Errorf("valor de la casilla = %q", v)
	}
}

func TestRellenarCampoInexistenteFalla(t *testing.T) {
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	if _, err := RellenarFormularioPDF(d, map[string]string{"noexiste": "x"}); err == nil {
		t.Error("rellenar un campo que no existe debe fallar, no perderse en silencio")
	}
}

// TestElFormularioSobreviveAReordenarPaginas cubre un fallo latente del
// ensamblador: sin conservar el /AcroForm, el documento deja de SER un
// formulario aunque los campos se sigan viendo, y nada lo dice.
func TestElFormularioSobreviveAReordenarPaginas(t *testing.T) {
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	e := NuevoEnsambladorPDF()
	if err := e.AnadirPagina(d, 0, 0); err != nil {
		t.Fatalf("AnadirPagina: %v", err)
	}
	e.ConservarFormulario(d)
	salida, err := e.Bytes()
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	if n := len(d2.CamposDelFormulario()); n != 2 {
		t.Errorf("tras reensamblar quedan %d campos de 2", n)
	}
}

func TestAplanarFormularioDejaDeSerFormulario(t *testing.T) {
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	relleno, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Ana"})
	if err != nil {
		t.Fatalf("RellenarFormularioPDF: %v", err)
	}
	d2, err := LeerPDF(relleno)
	if err != nil {
		t.Fatalf("LeerPDF: %v", err)
	}
	plano, err := AplanarFormularioPDF(d2)
	if err != nil {
		t.Fatalf("AplanarFormularioPDF: %v", err)
	}
	d3, err := LeerPDF(plano)
	if err != nil {
		t.Fatalf("LeerPDF del aplanado: %v", err)
	}
	if n := len(d3.CamposDelFormulario()); n != 0 {
		t.Errorf("después de aplanar quedan %d campos y no debería quedar ninguno", n)
	}
	// El dato se queda escrito en la página, que es justo el objetivo: quien lo
	// recibe ya no puede cambiarlo sin dejar rastro.
	svg, err := d3.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(svg, "Ana") {
		t.Errorf("aplanar perdió el valor: %s", primerasLineas(svg))
	}
}

func TestFirmarDibujado(t *testing.T) {
	salida, err := FirmarDibujadoPDF(docDePrueba(t, "contrato"), Firma{
		Rect:   [4]float64{100, 100, 300, 160},
		Trazos: [][][2]float64{{{110, 120}, {150, 145}, {190, 110}, {230, 140}}},
		Pie:    "Ana Pérez — 13/08/2026",
	})
	if err != nil {
		t.Fatalf("FirmarDibujadoPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF firmado no abre: %v", err)
	}
	// Aplanada: una firma que se puede arrastrar a otro sitio no es una firma.
	if n := len(d.AnotacionesDelDocumento()); n != 0 {
		t.Errorf("la firma quedó como anotación movible (%d)", n)
	}
	svg, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !strings.Contains(seCopia(t, svg), "Ana P") {
		t.Errorf("el pie de firma no se ve: %s", primerasLineas(svg))
	}
}

// La firma escaneada se aceptaba y no se dibujaba: el documento salía
// «firmado» sin firma. VISTO EN ROJO (2026-12-21): el píxel de la rúbrica
// quedaba blanco, igual que el resto de la página.
func TestFirmaEscaneadaSeEstampa(t *testing.T) {
	// 40×20 píxeles: la mitad izquierda transparente y la derecha roja.
	img := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	for y := range 20 {
		for x := 20; x < 40; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	doc := docDePrueba(t, "contrato")
	salida, err := FirmarDibujadoPDF(doc, Firma{
		// 300×100: la imagen, de proporción 2:1, cabe en 200×100 y va centrada,
		// de x=150 a x=350; su mitad roja, de 250 a 350.
		Rect:      [4]float64{100, 100, 400, 200},
		ImagenPNG: buf.Bytes(),
	})
	if err != nil {
		t.Fatalf("FirmarDibujadoPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF firmado no abre: %v", err)
	}
	if n := len(d.AnotacionesDelDocumento()); n != 0 {
		t.Errorf("la firma quedó como anotación movible (%d)", n)
	}
	pag, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	alto := pag.Bounds().Dy()
	en := func(x, y int) color.RGBA { return pag.RGBAAt(x, alto-y) }
	if got := en(300, 150); got.R < 180 || got.G > 30 || got.B > 30 {
		t.Errorf("la rúbrica no se ve: %v en su mitad roja", got)
	}
	// La transparencia del PNG se respeta: sin ella, su mitad izquierda sería
	// un rectángulo negro tapando el documento.
	if got := en(200, 150); got.R < 250 || got.G < 250 || got.B < 250 {
		t.Errorf("la parte transparente tapa la página: %v", got)
	}
	// Y no se deforma: estirada a la caja, el rojo llegaría hasta x=400.
	if got := en(375, 150); got.G < 250 {
		t.Errorf("la imagen se estiró a la caja: %v en x=375", got)
	}
}

// La rúbrica fotografiada con el móvil se pone derecha según su EXIF, como la
// página de «JPG a PDF».
func TestFirmaEscaneadaSeEnderezaSegunSuEXIF(t *testing.T) {
	// Guardada de 40×20, con la mitad izquierda roja; la orientación 6 la gira
	// un cuarto a la derecha: se ve de 20×40, con el rojo arriba.
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := range 20 {
		for x := range 40 {
			c := color.RGBA{255, 255, 255, 255}
			if x < 20 {
				c = color.RGBA{200, 0, 0, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	salida, err := FirmarDibujadoPDF(docDePrueba(t, "contrato"), Firma{
		// En 300×100 cabe de 50×100, de x=225 a x=275, con el rojo de y=150 a 200.
		Rect:      [4]float64{100, 100, 400, 200},
		ImagenPNG: conOrientacionEXIF(buf.Bytes(), 6),
	})
	if err != nil {
		t.Fatalf("FirmarDibujadoPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	pag, err := d.RenderizarPaginaRGBA(0, OpcionesRender{Escala: 1})
	if err != nil {
		t.Fatal(err)
	}
	alto := pag.Bounds().Dy()
	en := func(x, y int) color.RGBA { return pag.RGBAAt(x, alto-y) }
	rojo := func(c color.RGBA) bool { return c.R > 150 && c.G < 80 && c.B < 80 }
	if got := en(240, 175); !rojo(got) {
		t.Errorf("la mitad roja no está arriba: %v", got)
	}
	// Sin girar, la imagen iría de x=150 a 350 con el rojo a la izquierda.
	if got := en(240, 125); rojo(got) {
		t.Errorf("abajo sale rojo: la firma no se enderezó (%v)", got)
	}
	if got := en(200, 175); rojo(got) {
		t.Errorf("la firma ocupa el ancho de la caja: no se enderezó (%v)", got)
	}
}

// En todas las hojas, la imagen viaja una sola vez: cincuenta copias de una
// firma escaneada son cincuenta veces su peso.
func TestFirmaEscaneadaEnTodasLasPaginasUnaVez(t *testing.T) {
	// Ruido, para que no se comprima en nada y su peso se note.
	img := image.NewNRGBA(image.Rect(0, 0, 120, 120))
	semilla := uint32(7)
	for i := range img.Pix {
		semilla = semilla*1664525 + 1013904223
		img.Pix[i] = byte(semilla >> 24)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode: %v", err)
	}
	firma := Firma{Rect: [4]float64{100, 100, 220, 220}, ImagenPNG: buf.Bytes()}
	una, err := FirmarDibujadoPDF(docDePrueba(t, "1", "2", "3", "4"), firma)
	if err != nil {
		t.Fatalf("FirmarDibujadoPDF: %v", err)
	}
	firma.TodasLasPaginas = true
	todas, err := FirmarDibujadoPDF(docDePrueba(t, "1", "2", "3", "4"), firma)
	if err != nil {
		t.Fatalf("FirmarDibujadoPDF en todas: %v", err)
	}
	if len(todas) > len(una)+len(buf.Bytes())/2 {
		t.Errorf("la imagen se repite por página: %d bytes en una, %d en cuatro (la imagen, %d)",
			len(una), len(todas), len(buf.Bytes()))
	}
}

func TestFirmaEscaneadaIlegibleOSinCajaFalla(t *testing.T) {
	doc := docDePrueba(t, "x")
	if _, err := FirmarDibujadoPDF(doc, Firma{Rect: [4]float64{0, 0, 100, 50}, ImagenPNG: []byte("no es una imagen")}); err == nil {
		t.Error("una imagen que no se lee dejaba un documento «firmado» sin firma")
	}
	if _, err := FirmarDibujadoPDF(doc, Firma{ImagenPNG: pngDePrueba(t, 4, 4, false)}); err == nil {
		t.Error("una firma escaneada sin caja no tiene dónde ir")
	}
}

func TestFirmaSinTrazoNiImagenFalla(t *testing.T) {
	if _, err := FirmarDibujadoPDF(docDePrueba(t, "x"), Firma{Rect: [4]float64{0, 0, 10, 10}}); err == nil {
		t.Error("una firma vacía no es una firma")
	}
}

func TestInterpretarDA(t *testing.T) {
	tam, col := interpretarDA("/Helv 12 Tf 0.2 0.4 0.6 rg")
	if tam != 12 {
		t.Errorf("tamaño = %v, quería 12", tam)
	}
	if col[0] < 0.19 || col[2] > 0.61 {
		t.Errorf("color = %v", col)
	}
	if tam, c := interpretarDA("/Helv 0 Tf 0 g"); tam != 0 || c != [3]float64{0, 0, 0} {
		t.Errorf("tamaño 0 (auto) y gris: %v %v", tam, c)
	}
}

func TestEsAfirmativo(t *testing.T) {
	for _, v := range []string{"si", "yes", "1", "true", "on", "Marcado"} {
		if !esAfirmativo(v) {
			t.Errorf("%q debería contar como marcado", v)
		}
	}
	for _, v := range []string{"", "no", "0", "off", "false"} {
		if esAfirmativo(v) {
			t.Errorf("%q NO debería contar como marcado", v)
		}
	}
}

// TestFirmaEnTodasLasPaginas: un contrato de varias hojas firmado solo en la
// última deja las demás sin marcar, y ahí es donde se cambian.
func TestFirmaEnTodasLasPaginas(t *testing.T) {
	salida, err := FirmarDibujadoPDF(docDePrueba(t, "hoja 1", "hoja 2", "hoja 3"), Firma{
		Rect:            [4]float64{100, 100, 300, 160},
		Trazos:          [][][2]float64{{{110, 120}, {150, 145}, {190, 110}}},
		Pie:             "Ana Pérez",
		TodasLasPaginas: true,
	})
	if err != nil {
		t.Fatalf("FirmarDibujadoPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF firmado no abre: %v", err)
	}
	if n := d.NumPaginas(); n != 3 {
		t.Fatalf("páginas = %d, quería 3", n)
	}
	for i := range 3 {
		svg, err := d.RenderizarPaginaSVG(i, OpcionesRender{})
		if err != nil {
			t.Fatalf("render de la página %d: %v", i+1, err)
		}
		if !strings.Contains(seCopia(t, svg), "Ana P") {
			t.Errorf("la página %d se quedó sin rúbrica: %s", i+1, primerasLineas(svg))
		}
	}
}

// Y sin pedirlo, solo la suya: firmar todas las hojas de un documento de
// cincuenta páginas cuando se quería una es tan malo como lo contrario.
func TestFirmaSoloEnSuPagina(t *testing.T) {
	salida, err := FirmarDibujadoPDF(docDePrueba(t, "hoja 1", "hoja 2"), Firma{
		Pagina: 1,
		Rect:   [4]float64{100, 100, 300, 160},
		Trazos: [][][2]float64{{{110, 120}, {150, 145}}},
		Pie:    "Ana Pérez",
	})
	if err != nil {
		t.Fatalf("FirmarDibujadoPDF: %v", err)
	}
	d, err := LeerPDF(salida)
	if err != nil {
		t.Fatalf("el PDF firmado no abre: %v", err)
	}
	primera, err := d.RenderizarPaginaSVG(0, OpcionesRender{})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if strings.Contains(primera, "Ana P") {
		t.Error("la rúbrica salió en una página que no se pidió")
	}
}

// Con /NeedAppearances el lector tiraba nuestras apariencias y redibujaba con la
// fuente de /DA (Poppler: «couldn't find a font for character U+00D1», «Unknown
// font tag 'ZaDb'»). Ahora se dibujan todos los campos con valor —también los
// que ya lo tenían— y la marca se quita.
func TestRellenarConNeedAppearancesDibujaTodoYQuitaLaMarca(t *testing.T) {
	datos := bytes.Replace(pdfConFormulario(t), []byte("/AcroForm << /Fields [5 0 R 6 0 R]"),
		[]byte("/AcroForm << /NeedAppearances true /Fields [5 0 R 6 0 R 9 0 R]"), 1)
	datos = bytes.Replace(datos, []byte("/Annots [5 0 R 6 0 R]"), []byte("/Annots [5 0 R 6 0 R 9 0 R]"), 1)
	// Un tercer campo que ya trae valor y no trae dibujo: lo dibujaba el lector.
	i := bytes.Index(datos, []byte("xref\n"))
	ciudad := []byte("9 0 obj\n<< /Type /Annot /Subtype /Widget /FT /Tx /T (ciudad) /V (Sevilla) " +
		"/Rect [20 100 200 120] /DA (/Helv 10 Tf 0 g) >>\nendobj\n")
	datos = append(datos[:i:i], append(ciudad, datos[i:]...)...)
	d, err := LeerPDF(datos) // la xref ya no cuadra: se reconstruye
	if err != nil {
		t.Fatal(err)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Ñuño", "acepto": "Marcado"})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	raiz, _ := d2.resolver(d2.trailer["Root"]).(pdfDict)
	forma, _ := d2.resolver(raiz["AcroForm"]).(pdfDict)
	if forma["NeedAppearances"] != nil {
		t.Error("el formulario sigue pidiendo al lector que redibuje los campos")
	}
	p, _ := d2.Pagina(0)
	annots, _ := d2.resolver(p.dict["Annots"]).(pdfArray)
	for _, a := range annots {
		w, _ := d2.resolver(a).(pdfDict)
		ap, _ := d2.resolver(w["AP"]).(pdfDict)
		if ap == nil || ap["N"] == nil {
			t.Errorf("el campo %v no lleva apariencia", w["T"])
		}
	}
}

// El valor de un campo relleno se ve en la página, pero vive en la apariencia
// del widget: el texto de la página no lo traía y buscarlo no daba nada
// (formularios de PDFBox y pdf.js en scripts/certipdf-compat, Poppler sí lo saca).
func TestTextoDePaginaIncluyeLasAnotaciones(t *testing.T) {
	d, err := LeerPDF(pdfConFormulario(t))
	if err != nil {
		t.Fatal(err)
	}
	relleno, err := RellenarFormularioPDF(d, map[string]string{"nombre": "Sevilla"})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(relleno)
	if err != nil {
		t.Fatal(err)
	}
	if txt, err := d2.TextoPlano(0); err != nil || !strings.Contains(txt, "Sevilla") {
		t.Errorf("TextoPlano = %q, %v; quería el valor del campo", txt, err)
	}
	if txt, err := d2.TextoDelContenido(0); err != nil || strings.Contains(txt, "Sevilla") {
		t.Errorf("TextoDelContenido = %q, %v; no debía traer el campo", txt, err)
	}
}

// En un grupo de radio se marcaban TODOS los widgets con el estado elegido,
// aunque solo uno lo dibuja: los otros quedaban sin dibujo y Poppler los rehacía
// con la ZapfDingbats del /DA (annotations-rotated-180 de qpdf, 36 salidas del
// corpus con «Unknown font tag 'ZaDb'»). Ahora se marca solo el que lo dibuja, y
// el valor puede nombrar el estado («2»).
func TestRellenarRadioMarcaSoloSuWidget(t *testing.T) {
	ap := "0 g 0 0 10 10 re f"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [6 0 R 7 0 R 8 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /FT /Btn /Ff 49152 /T (r1) /V /1 /Kids [6 0 R 7 0 R 8 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [10 10 20 20] /AS /1 /AP << /N << /1 9 0 R /Off 9 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [30 10 40 20] /AS /Off /AP << /N << /2 9 0 R /Off 9 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [50 10 60 20] /AS /Off /AP << /N << /3 9 0 R /Off 9 0 R >> >> >>`,
		fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 10 10] /Length %d >>\nstream\n%s\nendstream", len(ap), ap),
	}
	d, err := LeerPDF(pdfMinimo(t, `<< /Size 10 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"r1": "2"})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := d2.Pagina(0)
	annots, _ := d2.resolver(p.dict["Annots"]).(pdfArray)
	estados := make([]pdfName, 0, len(annots))
	for _, a := range annots {
		w, _ := d2.resolver(a).(pdfDict)
		as, _ := w["AS"].(pdfName)
		estados = append(estados, as)
		padre, _ := d2.resolver(w["Parent"]).(pdfDict)
		if v, _ := padre["V"].(pdfName); v != "2" {
			t.Errorf("/V = %q, quería /2", v)
		}
	}
	if fmt.Sprint(estados) != "[Off 2 Off]" {
		t.Errorf("/AS de los tres widgets = %v, quería [Off 2 Off]", estados)
	}
}

// Con /Opt el valor es el de exportación: «Female» en ["Male" "Female"] marca el
// segundo widget, cuyo estado se llama «1» (AcrobatMerge-* de PDFBox, opt_demo
// de pdf.js: se marcaba siempre el primero).
func TestRellenarRadioConOpt(t *testing.T) {
	ap := "0 g 0 0 10 10 re f"
	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [6 0 R 7 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /FT /Btn /Ff 49152 /T (Gender) /Opt [(Male) (Female)] /V /Off /Kids [6 0 R 7 0 R] >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [10 10 20 20] /AS /Off /AP << /N << /0 8 0 R /Off 8 0 R >> >> >>`,
		`<< /Type /Annot /Subtype /Widget /Parent 5 0 R /Rect [30 10 40 20] /AS /Off /AP << /N << /1 8 0 R /Off 8 0 R >> >> >>`,
		fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 10 10] /Length %d >>\nstream\n%s\nendstream", len(ap), ap),
	}
	d, err := LeerPDF(pdfMinimo(t, `<< /Size 9 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	salida, err := RellenarFormularioPDF(d, map[string]string{"Gender": "Female"})
	if err != nil {
		t.Fatal(err)
	}
	d2, err := LeerPDF(salida)
	if err != nil {
		t.Fatal(err)
	}
	p, _ := d2.Pagina(0)
	annots, _ := d2.resolver(p.dict["Annots"]).(pdfArray)
	estados := make([]pdfName, 0, len(annots))
	for _, a := range annots {
		w, _ := d2.resolver(a).(pdfDict)
		as, _ := w["AS"].(pdfName)
		estados = append(estados, as)
	}
	if fmt.Sprint(estados) != "[Off 1]" {
		t.Errorf("/AS = %v, quería [Off 1]", estados)
	}
}

// Con /NeedAppearances el documento avisa de que sus apariencias no valen (aquí
// vacías, como en los formularios de qpdf): el valor se dibuja desde /V, y una
// lista enseña sus opciones. Antes la página salía sin «abc» ni las opciones.
func TestNeedAppearancesRedibujaDesdeElValor(t *testing.T) {
	vacia := "/Tx BMC\nEMC\n"
	pdf := func(need string) []byte {
		objs := []string{
			`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R 6 0 R] /DA (/Helv 0 Tf 0 g)` + need + ` >> >>`,
			`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
			`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [5 0 R 6 0 R] >>`,
			"<< /Length 0 >>\nstream\n\nendstream",
			`<< /Type /Annot /Subtype /Widget /FT /Tx /T (t) /V (abc) /Rect [20 200 200 220] /AP << /N 7 0 R >> >>`,
			`<< /Type /Annot /Subtype /Widget /FT /Ch /T (l) /V (six) /Opt [(five) (six)] /Rect [20 100 200 160] /AP << /N 7 0 R >> >>`,
			fmt.Sprintf("<< /Type /XObject /Subtype /Form /BBox [0 0 180 20] /Length %d >>\nstream\n%s\nendstream", len(vacia), vacia),
		}
		return pdfMinimo(t, `<< /Size 8 /Root 1 0 R >>`, objs)
	}
	for _, caso := range []struct {
		need, quiero string
	}{{" /NeedAppearances true", "abc\nfive\nsix"}, {"", ""}} {
		d, err := LeerPDF(pdf(caso.need))
		if err != nil {
			t.Fatal(err)
		}
		texto, err := d.TextoPlano(0)
		if err != nil {
			t.Fatal(err)
		}
		if texto != caso.quiero {
			t.Errorf("con %q: texto = %q, quería %q", caso.need, texto, caso.quiero)
		}
	}
}

// Un /FreeText sin /AP (así lo escribe pypdf) lo dibuja el lector desde
// /Contents; antes no se veía ni salía en el texto.
func TestTextoLibreSinAparienciaSeDibuja(t *testing.T) {
	frags := fragmentosDe(t, ``, `/Annots [5 0 R]`,
		`<< /Type /Annot /Subtype /FreeText /Rect [50 50 250 80] /Contents (A\361adido despu\351s) /DA (0 0 1 rg /Helv 10 Tf) >>`)
	if len(frags) != 1 || frags[0].Texto != "Añadido después" {
		t.Fatalf("fragmentos = %+v, quería «Añadido después»", frags)
	}
}

// Lo que la Helvetica de WinAnsi no tiene (las letras polacas de
// bug1865341.pdf de pdf.js, «Załącznik») se dibujaba con «?», y el euro y la
// «Š», que WinAnsi sí tiene en 0x80 y 0x8A, también. Pasa en lo que el lector
// dibuja por su cuenta: un /FreeText sin /AP y un campo con /NeedAppearances.
func TestAparienciasSinteticasFueraDeLatin1(t *testing.T) {
	const texto = "Załącznik 5 € Šťastný Ğğ"
	utf16 := func(s string) string {
		var b strings.Builder
		b.WriteString("<FEFF")
		for _, r := range s {
			fmt.Fprintf(&b, "%04X", r)
		}
		b.WriteString(">")
		return b.String()
	}
	frags := fragmentosDe(t, ``, `/Annots [5 0 R]`,
		`<< /Type /Annot /Subtype /FreeText /Rect [10 10 290 40] /Contents `+utf16(texto)+` /DA (0 g /Helv 10 Tf) >>`)
	if len(frags) != 1 || frags[0].Texto != texto {
		t.Errorf("texto libre: fragmentos = %+v, quería %q", frags, texto)
	}

	objs := []string{
		`<< /Type /Catalog /Pages 2 0 R /AcroForm << /Fields [5 0 R] /DA (/Helv 0 Tf 0 g) /NeedAppearances true >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 300 300] /Contents 4 0 R /Annots [5 0 R] >>`,
		"<< /Length 0 >>\nstream\n\nendstream",
		`<< /Type /Annot /Subtype /Widget /FT /Tx /T (t) /V ` + utf16(texto) + ` /Rect [10 200 290 220] >>`,
	}
	d, err := LeerPDF(pdfMinimo(t, `<< /Size 6 /Root 1 0 R >>`, objs))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := d.TextoPlano(0); err != nil || got != texto {
		t.Errorf("campo: texto = %q (%v), quería %q", got, err, texto)
	}
}

// Un sello de varios renglones: el primero es el grande, y todos van centrados, en orden y
// dentro del marco.
func TestSelloDeVariosRenglones(t *testing.T) {
	t.Parallel()
	doc, marco := paginaConTexto(t, ""), [4]float64{100, 100, 300, 180}
	type renglon struct{ tam, x, y float64 }
	poner := func(etiqueta string) (rs []renglon, texto string) {
		out, err := AnadirAnotacionesPDF(doc, []Anotacion{{Tipo: AnotSello, Rect: marco, Etiqueta: etiqueta, Color: [3]float64{1, 0, 0}}})
		if err != nil {
			t.Fatal(err)
		}
		d := reabrir(t, out)
		puesta, _ := d.resolver(arrayResuelto(d, d.paginas[0].dict["Annots"])[0]).(pdfDict)
		ap, _ := d.resolver(puesta["AP"]).(pdfDict)
		dibujo, _ := d.resolver(ap["N"]).(*pdfStream)
		b, err := d.datosDeFlujo(dibujo)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`Tf (\S+) (\S+) Td`).FindAllSubmatchIndex(b, -1) {
			var r renglon
			antes := strings.Fields(string(b[:m[0]]))
			r.tam, _ = strconv.ParseFloat(antes[len(antes)-1], 64)
			r.x, _ = strconv.ParseFloat(string(b[m[2]:m[3]]), 64)
			r.y, _ = strconv.ParseFloat(string(b[m[4]:m[5]]), 64)
			rs = append(rs, r)
		}
		texto, err = d.TextoPlano(0)
		if err != nil {
			t.Fatal(err)
		}
		return rs, strings.TrimSpace(texto)
	}
	uno, _ := poner("RECIBIDO")
	lineas := []string{"RECIBIDO", "N.º de entrada 1234", "Un renglón que no cabe con la letra de los demás"}
	varios, dicho := poner("RECIBIDO\n\n" + lineas[1] + "\n" + lineas[2])
	if len(uno) != 1 || len(varios) != 3 || dicho != strings.Join(lineas, "\n") {
		t.Fatalf("son %v y %v, y dice %q", uno, varios, dicho)
	}
	if varios[0].tam >= uno[0].tam || math.Abs(varios[1].tam-restoDeSello*varios[0].tam) > 0.01 || varios[2].tam >= varios[1].tam {
		t.Errorf("miden %v y %v", uno, varios)
	}
	letra := nuevaLetraAnot()
	for i, r := range varios {
		ancho := letra.ancho(lineas[i], r.tam)
		if math.Abs(r.x+ancho/2-200) > 0.1 || ancho > marco[2]-marco[0]-4 {
			t.Errorf("%q va de %.1f a %.1f", lineas[i], r.x, r.x+ancho)
		}
		if i > 0 && varios[i-1].y-r.y < r.tam {
			t.Errorf("%q pisa el de arriba", lineas[i])
		}
	}
	// Lo que sobra arriba y abajo es lo mismo, y no se sale.
	arriba, abajo := marco[3]-varios[0].y-0.7*varios[0].tam, varios[2].y-marco[1]
	if arriba < 4 || math.Abs(arriba-abajo) > 6 {
		t.Errorf("sobran %.1f arriba y %.1f abajo", arriba, abajo)
	}
	if rs, _ := poner("\n\n"); rs != nil {
		t.Errorf("escribe los renglones vacíos: %v", rs)
	}
}

// Un sello de texto lleva su etiqueta en /Contents (para la lista de comentarios) y en
// una caja muy pequeña encoge el marco y la letra en lugar de dejarlo vacío.
func TestSelloDeTextoLlevaContentsYSeVeEnCajaPequena(t *testing.T) {
	t.Parallel()
	doc := paginaConTexto(t, "")
	out, err := AnadirAnotacionesPDF(doc, []Anotacion{
		{Tipo: AnotSello, Rect: [4]float64{20, 200, 140, 240}, Etiqueta: "CONFIDENCIAL", Color: [3]float64{0.8, 0, 0}},
		{Tipo: AnotSello, Rect: [4]float64{20, 150, 38, 160}, Etiqueta: "OK", Color: [3]float64{0, 0.5, 0}},
		{Tipo: AnotSello, Rect: [4]float64{50, 150, 74, 162}, Etiqueta: "CONFIDENCIAL", Color: [3]float64{0, 0, 0.8}},
	})
	if err != nil {
		t.Fatal(err)
	}
	d := reabrir(t, out)
	leidas := d.AnotacionesDelDocumento()
	if len(leidas) != 3 {
		t.Fatalf("leídas = %d, quiero 3", len(leidas))
	}
	for i, quiero := range []string{"CONFIDENCIAL", "OK", "CONFIDENCIAL"} {
		if leidas[i].Texto != quiero {
			t.Errorf("sello %d: Texto = %q, quiero %q", i, leidas[i].Texto, quiero)
		}
	}
	anots := arrayResuelto(d, d.paginas[0].dict["Annots"])
	for i, a := range anots {
		ad, _ := d.resolver(a).(pdfDict)
		if d.textoDe(ad["Contents"]) == "" {
			t.Errorf("sello %d sin /Contents", i)
		}
		ap, _ := d.resolver(ad["AP"]).(pdfDict)
		dibujo, _ := d.resolver(ap["N"]).(*pdfStream)
		raw, err := d.datosDeFlujo(dibujo)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(raw, []byte("Tj")) {
			t.Errorf("sello %d no dibuja texto en su apariencia: %s", i, string(raw))
		}
	}
	// También un sello viejo guardado sin /Contents dice en la lista lo que pinta.
	sinContents := reabrir(t, pdfConContenido(t, "", "/Annots [5 0 R]",
		`<< /Type /Annot /Subtype /Stamp /Rect [20 20 120 60] /AP << /N 6 0 R >> >>`,
		"<< /Type /XObject /Subtype /Form /BBox [20 20 120 60] /Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> /Length 36 >>\nstream\nBT /F1 12 Tf 30 35 Td (VISTO) Tj ET\nendstream"))
	if got := sinContents.AnotacionesDelDocumento(); len(got) != 1 || got[0].Texto != "VISTO" {
		t.Errorf("sello sin /Contents: %+v", got)
	}
}
