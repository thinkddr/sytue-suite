// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// pngDe es un PNG de w×h de un color, como dataURL.
func pngDe(t *testing.T, w, h int, c color.Color) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		img.Set(i%w, i/w, c)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// campo busca el campo de un panel por su nombre accesible.
func campo(t *testing.T, e *Editor, clave string) *ui.Entrada {
	t.Helper()
	for _, c := range buscar[*ui.Entrada](e.panelAbajo()) {
		if c.Rotulo == e.t(clave) {
			return c
		}
	}
	t.Fatalf("el panel no tiene el campo %q", e.t(clave))
	return nil
}

// escribirCampo teclea en un campo y lo confirma con Intro.
func escribirCampo(c *ui.Entrada, texto string) {
	c.PonerTexto("")
	test.Type(c, texto)
	c.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
}

// ---- copiar formato ----

func TestCopiarFormatoEntreObjetos(t *testing.T) {
	e, ctx, _ := montar(t, `{"slides":[{"id":"a","boxes":[`+
		`{"id":"x","x":1,"y":1,"w":9,"h":9,"kind":"shape","html":"","shape":"rect","fill":"#DC2626","strokeWidth":6,"dash":"dot","opacity":0.5,"shadow":true},`+
		`{"id":"y","x":20,"y":1,"w":30,"h":9,"kind":"shape","html":"","shape":"star","fill":"#0A0A0A"},`+
		`{"id":"t","x":1,"y":30,"w":30,"h":9,"html":"<p style=\"text-align: center;\"><b>uno</b></p>"},`+
		`{"id":"u","x":1,"y":50,"w":30,"h":9,"html":"<p>dos</p>"}]}]}`)
	e.SeleccionarSolo("x")
	ctx.Mandar(editor.CopiarFormato, "")
	if e.pincel == nil || !e.Formato().Brocha {
		t.Fatal("el pincel no se ha armado")
	}
	e.SeleccionarSolo("x") // la misma: sigue armado
	if e.pincel == nil {
		t.Fatal("volver a elegir la de origen lo ha soltado")
	}
	e.SeleccionarSolo("y")
	y := e.m.caja(0, "y")
	if y.Relleno != "#DC2626" || y.Grosor == nil || *y.Grosor != 6 || y.Raya != "dot" || OpacidadDe(*y) != .5 || !cierto(y.Sombra) {
		t.Errorf("no se ha pintado el formato: %+v", y)
	}
	if y.X != 20 || y.W != 30 || y.Forma != "star" {
		t.Errorf("el formato se ha llevado también el sitio o la forma: %+v", y)
	}
	if e.pincel != nil {
		t.Error("tras pintar se suelta")
	}
	e.Deshacer(false)
	if e.m.caja(0, "y").Relleno != "#0A0A0A" {
		t.Error("pintar el formato no es un paso de deshacer")
	}

	// El texto lleva su estilo.
	e.SeleccionarSolo("t")
	ctx.Mandar(editor.CopiarFormato, "")
	e.SeleccionarSolo("u")
	if h := e.m.caja(0, "u").HTML; !strings.Contains(h, "center") || !strings.Contains(h, "dos") || !strings.Contains(h, "bold") {
		t.Errorf("el texto no ha tomado el estilo: %s", h)
	}

	// Esc lo suelta, y nada más: lo elegido sigue elegido.
	ctx.Mandar(editor.CopiarFormato, "")
	e.capa.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if e.pincel != nil || e.sel != "u" {
		t.Errorf("Esc deja pincel=%v y elegida %q", e.pincel != nil, e.sel)
	}
	ctx.SoloLectura = true
	ctx.Mandar(editor.CopiarFormato, "")
	if e.pincel != nil {
		t.Error("en solo lectura no se arma")
	}
}

// ---- organizar ----

func TestIgualarGirarYVoltearDesdeOrganizar(t *testing.T) {
	e, _, _ := montar(t, tresCajas)
	e.SeleccionarSolo("y")
	e.Alternar("x") // la última elegida es la de referencia
	ref := *e.Primaria()
	e.Organizar("size-wh")
	for _, id := range []string{"x", "y"} {
		if c := e.m.caja(0, id); c.W != ref.W || c.H != ref.H {
			t.Errorf("%s mide %gx%g y tenía que medir %gx%g", id, c.W, c.H, ref.W, ref.H)
		}
	}
	e.Deshacer(false)
	e.Organizar("rot-right")
	e.Organizar("rot-right")
	if g := e.m.caja(0, "y").Giro; g != 180 && g != -180 {
		t.Errorf("dos veces a la derecha dan %g", g)
	}
	e.Organizar("rot-reset")
	if g := e.m.caja(0, "x").Giro; g != 0 {
		t.Errorf("enderezar deja %g", g)
	}
	e.Organizar("flip-h")
	if h, v := VolteoDe(*e.m.caja(0, "x")); !h || v {
		t.Errorf("voltear en horizontal deja %v, %v", h, v)
	}
	e.Organizar("flip-h")
	if c := e.m.caja(0, "x"); c.VolteoH != nil {
		t.Error("voltear dos veces tiene que quitar el campo")
	}
}

// ---- el panel «Formato del objeto» ----

func TestElEnlaceDeUnObjetoSoloAdmiteWebYCorreo(t *testing.T) {
	e, _, _ := montar(t, tresCajas)
	e.SeleccionarSolo("x")
	e.alternarAbajo(abajoObjeto)
	c := campo(t, e, "slides.webLink")
	for _, malo := range []string{"javascript:alert(1)", "file:///etc/passwd", "sytue-docs:/edit", "data:text/html,x", "hola"} {
		escribirCampo(c, malo)
		if !c.Invalida || e.m.caja(0, "x").Enlace != "" {
			t.Errorf("%q se ha aceptado: %q", malo, e.m.caja(0, "x").Enlace)
		}
	}
	escribirCampo(c, "example.org/a")
	if got := e.m.caja(0, "x").Enlace; got != "https://example.org/a" || c.Invalida || c.Texto() != got {
		t.Errorf("guarda %q y enseña %q", got, c.Texto())
	}
	escribirCampo(c, "mailto:ana@example.org")
	if got := e.m.caja(0, "x").Enlace; got != "mailto:ana@example.org" {
		t.Errorf("el correo queda en %q", got)
	}
	escribirCampo(c, "")
	if e.m.caja(0, "x").Enlace != "" {
		t.Error("vaciarlo tiene que quitarlo")
	}
}

// Un campo a medias no se pierde al elegir otra caja, y va a la suya.
func TestLoEscritoEnUnCampoVaASuCaja(t *testing.T) {
	e, _, _ := montar(t, tresCajas)
	e.SeleccionarSolo("x")
	e.alternarAbajo(abajoObjeto)
	c := campo(t, e, "slides.webLink")
	test.Type(c, "example.org")
	e.SeleccionarSolo("y")
	if x, y := e.m.caja(0, "x").Enlace, e.m.caja(0, "y").Enlace; x != "https://example.org/" && x != "https://example.org" || y != "" {
		t.Errorf("x=%q y=%q", x, y)
	}
}

// El panel cambia toda la selección en un paso, no se rehace mientras se usa y se pone al día
// al deshacer.
func TestElPanelDelObjetoCambiaTodaLaSeleccion(t *testing.T) {
	e, _, _ := montar(t, tresCajas)
	e.SeleccionarSolo("x")
	e.Alternar("y")
	e.alternarAbajo(abajoObjeto)
	panel := e.panel
	d := buscar[*ui.Deslizador](panel)
	if len(d) != 1 {
		t.Fatalf("hay %d deslizadores y es el de la opacidad", len(d))
	}
	pasos := len(e.historial.pasado)
	for range 3 {
		d[0].TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	}
	if a, b := OpacidadDe(*e.m.caja(0, "x")), OpacidadDe(*e.m.caja(0, "y")); a >= 1 || a != b {
		t.Errorf("opacidad %g y %g", a, b)
	}
	if e.panel != panel {
		t.Error("mover el deslizador ha rehecho el panel")
	}
	if n := len(e.historial.pasado) - pasos; n != 1 {
		t.Errorf("mover el deslizador son %d pasos", n)
	}
	casillas := buscar[*ui.Eleccion](panel)
	test.Tap(casillas[0])
	if !cierto(e.m.caja(0, "x").Sombra) || !cierto(e.m.caja(0, "y").Sombra) {
		t.Error("la sombra no ha ido a las dos")
	}
	e.Deshacer(false)
	e.Deshacer(false)
	if e.panel == panel || OpacidadDe(*e.m.caja(0, "x")) != 1 {
		t.Error("al deshacer, el panel sigue enseñando lo de antes")
	}
}

func TestLoBloqueadoNoCambiaDeAspecto(t *testing.T) {
	e, _, _ := montar(t, protegida)
	e.Elegir(2)
	antes := e.Serializar()
	e.SeleccionarSolo("b3") // bloqueada
	e.ponerTrazo(puntero(8.0), puntero("dash"))
	e.aplicarAspecto("", func(c *Caja) { c.Sombra = siCierto(true) })
	e.Organizar("flip-h")
	e.Elegir(0) // diapositiva bloqueada
	e.ponerImagenFondo(pngDe(t, 4, 4, color.Black))
	e.Elegir(2)
	if e.Serializar() != antes {
		t.Errorf("lo bloqueado ha cambiado:\n%s", e.Serializar())
	}
}

// ---- imágenes ----

func conImagen(t *testing.T) string {
	return `{"slides":[{"id":"a","boxes":[{"id":"i","x":10,"y":10,"w":40,"h":40,"kind":"image","html":"","src":"` +
		pngDe(t, 200, 100, color.NRGBA{R: 200, A: 255}) + `","alt":"rojo","anims":[{"type":"fade","order":1}],"rot":10}]}]}`
}

func TestReemplazarUnaImagenConservaLoDemas(t *testing.T) {
	e, _, _ := montar(t, conImagen(t))
	e.SeleccionarSolo("i")
	e.recortarImagen(0, "i", dibujo.Recorte{L: .25})
	antes := *e.m.caja(0, "i")
	otra := pngDe(t, 50, 50, color.NRGBA{B: 200, A: 255})
	e.reemplazarImagen("i", otra)
	c := e.m.caja(0, "i")
	if c.Src != otra || c.Recorte != nil || c.Alt != "" {
		t.Errorf("la imagen nueva hereda lo de la otra: recorte %v, alt %q", c.Recorte, c.Alt)
	}
	if c.X != antes.X || c.Y != antes.Y || c.W != antes.W || c.H != antes.H || c.Giro != 10 || len(c.Anims) != 1 {
		t.Errorf("no conserva sitio, tamaño, giro o animaciones: %+v", c)
	}
	e.reemplazarImagen("i", "data:image/png;base64,"+strings.Repeat("A", 2_000_000))
	if e.m.caja(0, "i").Src != otra {
		t.Error("una imagen que no cabe en el guardado se ha puesto")
	}
}

func TestRecortarNoTocaElOriginal(t *testing.T) {
	e, _, _ := montar(t, conImagen(t))
	e.SeleccionarSolo("i")
	e.alternarAbajo(abajoObjeto)
	src := e.m.caja(0, "i").Src
	escribirCampo(campo(t, e, "image.crop.left"), "25")
	escribirCampo(campo(t, e, "image.crop.top"), "12,5")
	c := e.m.caja(0, "i")
	if c.Src != src || c.Recorte == nil || !casi(c.Recorte.L, .25) || !casi(c.Recorte.T, .125) {
		t.Fatalf("recorte %+v, original intacto %v", c.Recorte, c.Src == src)
	}
	if v := campo(t, e, "image.crop.top").Texto(); v != "12,5" {
		t.Errorf("el campo enseña %q", v)
	}
	i := slices.IndexFunc(buscar[*editor.BotonPanel](e.panel), func(b *editor.BotonPanel) bool { return b.AccessibilityLabel() == e.t("image.crop.reset") })
	if i < 0 {
		t.Fatal("no hay «Quitar recorte»")
	}
	test.Tap(buscar[*editor.BotonPanel](e.panel)[i])
	if e.m.caja(0, "i").Recorte != nil {
		t.Error("quitar el recorte lo deja")
	}
}

func TestLaImagenDeFondoSePintaTambienEnLaMiniatura(t *testing.T) {
	e, _, w := montar(t, `{"slides":[{"id":"a","boxes":[]}]}`)
	verde := color.NRGBA{G: 180, A: 255}
	e.ponerImagenFondo(pngDe(t, 40, 40, verde))
	img := w.Canvas().Capture()
	enElCentroDe := func(o fyne.CanvasObject) color.NRGBA {
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
		k := w.Canvas().Scale()
		c := color.NRGBAModel.Convert(img.At(int((pos.X+o.Size().Width/2)*k), int((pos.Y+o.Size().Height/2)*k))).(color.NRGBA)
		return c
	}
	if c := enElCentroDe(e.escenario); c != verde {
		t.Errorf("el escenario tiene %v en el centro", c)
	}
	if c := enElCentroDe(miniaturas(w)[0]); c != verde {
		t.Errorf("la miniatura tiene %v en el centro", c)
	}
	e.ponerImagenFondo("")
	if e.m.Diapos[0].ImagenFondo != "" || strings.Contains(e.Serializar(), "bgImage") {
		t.Error("quitar la imagen de fondo deja el campo")
	}
	// De fuera no se pinta ni se baja nada: solo una imagen incrustada.
	if FondoImagen(Diapo{ImagenFondo: "https://example.org/x.png"}) != "" {
		t.Error("una dirección de fuera vale como fondo")
	}
}

// ---- gráficos y tiempos ----

func TestElAspectoDelGraficoDesdeSuPanel(t *testing.T) {
	e, _, _ := montar(t, conGraficoYDiagrama)
	e.SeleccionarSolo("g")
	e.cambiar(func() { e.m.PonerTipoGrafico(0, "g", "doughnut") }, true)
	g := func() *Grafico { return e.m.caja(0, "g").Grafico }
	if g().Tipo != "pie" || g().Variante != "doughnut" {
		t.Fatalf("el anillo es %q/%q; quien no lo conozca tiene que ver un circular", g().Tipo, g().Variante)
	}
	e.cambiar(func() { e.m.PonerTipoGrafico(0, "g", "bar") }, true)
	if g().Tipo != "bar" || g().Variante != "" {
		t.Errorf("de vuelta a barras queda %q/%q", g().Tipo, g().Variante)
	}
	e.alternarAbajo(abajoGrafico)
	panel := e.panel
	titulo := buscar[*ui.Entrada](panel)[0]
	test.Type(titulo, "Ventas")
	if g().Titulo != "Ventas" || e.panel != panel {
		t.Errorf("título %q; el panel se ha rehecho: %v", g().Titulo, e.panel != panel)
	}
	test.Tap(buscar[*ui.Eleccion](panel)[0])
	if !cierto(g().Etiquetas) {
		t.Error("la casilla no pone las etiquetas")
	}
	g().PonerColor(1, "#123456")
	if !slices.Equal(g().Colores, []string{"", "#123456"}) || figuras.ColorDeSerie(g(), 0) != figuras.Series[0] {
		t.Errorf("los colores quedan en %q", g().Colores)
	}
	g().PonerColor(1, figuras.Series[1]) // el suyo: no se escribe
	if g().Colores != nil {
		t.Errorf("el color de serie se ha escrito: %q", g().Colores)
	}
}

func TestLosTiemposDeLasAnimacionesDesdeSuPanel(t *testing.T) {
	e, _, _ := montar(t, `{"slides":[{"id":"a","boxes":[`+
		`{"id":"x","x":10,"y":10,"w":20,"h":20,"kind":"shape","html":"","shape":"rect","anims":[{"type":"fade","order":1}]}],"transition":"fade"}]}`)
	e.SeleccionarSolo("x")
	e.alternarAbajo(abajoAnim)
	d := &e.m.Diapos[0]
	campos := buscar[*ui.Entrada](e.panel)
	if len(campos) != 4 {
		t.Fatalf("hay %d campos de tiempo y son 4", len(campos))
	}
	escribirCampo(campos[0], "0,8") // transición
	escribirCampo(campos[1], "12")  // en pantalla
	escribirCampo(campos[2], "1.5") // duración
	escribirCampo(campos[3], "99")  // retardo, con su tope
	if ms, _ := TransicionMSDe(*d); ms != 800 {
		t.Errorf("la transición dura %d ms", ms)
	}
	if s, _ := AvanceDe(*d); s != 12 {
		t.Errorf("la diapositiva está %g s", s)
	}
	a := AnimsDe(d.Cajas[0])[0]
	if ms, _ := DuracionDe(a); ms != 1500 || RetardoDe(a) != durMax {
		t.Errorf("la animación dura %d ms con %d de retardo", ms, RetardoDe(a))
	}
	if v := buscar[*ui.Entrada](e.panel)[0].Texto(); v != "0,8" {
		t.Errorf("el campo enseña %q", v)
	}
	escribirCampo(buscar[*ui.Entrada](e.panel)[1], "nada")
	if s, _ := AvanceDe(*d); s != 12 || !buscar[*ui.Entrada](e.panel)[1].Invalida {
		t.Error("lo que no es un número se ha guardado o no se marca")
	}
	escribirCampo(buscar[*ui.Entrada](e.panel)[1], "")
	if d.Avance != nil {
		t.Error("vaciarlo no quita el tiempo")
	}
}

// ---- buscar ----

const paraBuscar = `{"slides":[{"id":"a","boxes":[{"id":"t","x":1,"y":1,"w":50,"h":20,"html":"<p>El ca<b>fé</b> de la mañana</p>"}],"notes":"más CAFÉ"},` +
	`{"id":"b","boxes":[{"id":"u","x":1,"y":1,"w":50,"h":20,"html":"<p>otro café</p>"}]}]}`

func TestBuscarYReemplazarEnTodaLaPresentacion(t *testing.T) {
	e, ctx, w := montar(t, paraBuscar)
	ctx.Paneles = panelesDe(e, nil)
	e.capa.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault})
	if ctx.Panel != editor.PanelBuscar {
		t.Fatal("Ctrl+F no abre el panel")
	}
	if ctx.Paneles(editor.PanelBuscar) != ctx.Paneles(editor.PanelBuscar) {
		t.Error("el panel se rehace: se pierde lo tecleado")
	}
	b := e.busca
	if n := b.Buscar("cafe", false, false); n != 3 {
		t.Fatalf("hay %d y son 3 (con la tilde a medias en negrita, en las notas y en la segunda)", n)
	}
	if len(b.resaltes(0)) != 1 || len(b.resaltes(1)) != 1 {
		t.Error("no se marcan las cajas con coincidencias")
	}
	guarda(t, "buscar.png", w.Canvas().Capture())
	b.IrACoincidencia(2)
	if e.activa != 1 {
		t.Errorf("la tercera está en la segunda diapositiva, y enseña la %d", e.activa+1)
	}
	b.IrACoincidencia(1)
	if e.activa != 0 || e.abajo != abajoNotas {
		t.Error("la segunda está en las notas de la primera")
	}
	antes := e.Serializar()
	b.ReemplazarTodo("té", "cafe", false, false)
	if s := e.Serializar(); strings.Contains(strings.ToLower(s), "caf") || e.m.Diapos[0].Notas != "más té" || !strings.Contains(s, "de la mañana") {
		t.Errorf("queda %s", s)
	}
	e.Deshacer(false)
	if e.Serializar() != antes {
		t.Error("reemplazar en todo no es un solo paso")
	}

	// Si la presentación ha cambiado desde que se buscó, no se toca otra cosa.
	b.Buscar("cafe", false, false)
	e.m.caja(0, "t").HTML = "<p>x</p>"
	b.Reemplazar("té", "cafe", false, false)
	if e.m.caja(0, "t").HTML != "<p>x</p>" {
		t.Errorf("ha reemplazado con los sitios de antes: %s", e.m.caja(0, "t").HTML)
	}
	ctx.Panel = editor.SinPanel
	ctx.Refrescar()
	if len(b.resaltes(1)) != 0 {
		t.Error("al cerrar el panel siguen marcadas")
	}
}

func TestReemplazarRespetaLoBloqueado(t *testing.T) {
	e, _, _ := montar(t, strings.TrimSuffix(paraBuscar, "}")+`,"protect":{"boxes":["t"]}}`)
	b := e.busca
	b.Buscar("café", false, false)
	b.ReemplazarTodo("té", "café", false, false)
	if !strings.Contains(e.m.caja(0, "t").HTML, "ca<b>fé</b>") {
		t.Errorf("la caja bloqueada ha cambiado: %s", e.m.caja(0, "t").HTML)
	}
	if e.m.caja(1, "u").HTML != "<p>otro té</p>" || e.m.Diapos[0].Notas != "más té" {
		t.Errorf("lo libre no se ha reemplazado: %s", e.Serializar())
	}
}
