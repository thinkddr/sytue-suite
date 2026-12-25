// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// paginaConSitios es un dibujo en el que el color de cada punto dice dónde está: el rojo, a qué
// parte del ancho, y el verde, del alto.
func paginaConSitios(pag Pagina) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, int(pag.Ancho), int(pag.Alto)))
	for y := range img.Rect.Dy() {
		for x := range img.Rect.Dx() {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 255 / img.Rect.Dx()), G: uint8(y * 255 / img.Rect.Dy()), B: 0, A: 255}) //nolint:gosec // G115: de 0 a 255
		}
	}
	return img
}

func conLupaPuesta(t *testing.T) (*Pantalla, *lupaDelVisor) {
	t.Helper()
	p, w := pantallaConDocumento(t, documentoDePrueba(), PanelPaginas)
	t.Cleanup(w.Close)
	p.ponerImagen(1, paginaConSitios(p.hojas[0].pagina))
	p.ponerImagen(2, paginaConSitios(p.hojas[1].pagina))
	p.alternarLupa()
	return p, p.lupa
}

// loQueSeVe es a qué parte de la página corresponde el punto de la lupa a (dx, dy) de su centro.
func loQueSeVe(l *lupaDelVisor, dx, dy int) (x, y float64) {
	t := medidaDeLupa()
	img := l.generar(int(t.Width), int(t.Height)).(*image.RGBA)
	c := img.RGBAAt(int(t.Width)/2+dx, int(t.Height)/2+dy)
	return float64(c.R) / 255, float64(c.G) / 255
}

func parecido(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// Se pone desde la cinta, en medio de lo que se ve y con el teclado, y se quita igual.
func TestLaLupaDesdeLaCinta(t *testing.T) {
	p, w := pantallaConDocumento(t, documentoDePrueba(), PanelPaginas)
	defer w.Close()
	memoria := memoriaDePrueba{}
	p.Almacen = memoria
	boton := func() *ui.BotonIcono { return p.barra.botonesDeLupa()[0].(*ui.Pista).Hijo.(*ui.BotonIcono) }
	se := func() bool {
		ve := false
		todos(p.Objeto(), func(o fyne.CanvasObject) {
			if c, ok := o.(*container.Clip); ok && p.lupa != nil { // recortada, para no tapar la cinta
				todos(c.Content, func(o fyne.CanvasObject) { ve = ve || o == fyne.CanvasObject(p.lupa) })
			}
		})
		return ve
	}
	if boton().Pulsado || len(p.barra.botonesDeLupa()) != 1 || se() {
		t.Error("empieza puesta")
	}
	boton().AlPulsar()
	if !boton().Pulsado || len(p.barra.botonesDeLupa()) != 2 || !se() || !p.lupa.enfocada {
		t.Fatal("no se pone, o no tiene el teclado")
	}
	if s := p.desplazar.Size(); p.lupa.en != fyne.NewPos(s.Width/2, s.Height/2) {
		t.Errorf("sale en %v de %v", p.lupa.en, s)
	}
	p.ponerAumento(4)
	if memoria[claveLupa] != "4" || !strings.Contains(p.lupa.AccessibilityLabel(), "4×") {
		t.Errorf("se guarda %q y se anuncia %q", memoria[claveLupa], p.lupa.AccessibilityLabel())
	}
	p.lupa.TypedRune('+')
	todos(p.Objeto(), func(o fyne.CanvasObject) {
		if s, ok := o.(*ui.Selector); ok && s.Rotulo == p.t("pdf.loupe.zoom") && s.Elegida != 3 {
			t.Errorf("con el teclado va a %d× y la cinta dice el %d", p.aumento, s.Elegida)
		}
	})
	p.ponerAumento(4)
	boton().AlPulsar()
	if p.lupa != nil || se() {
		t.Error("no se quita")
	}
	boton().AlPulsar()
	p.dejarDocumento()
	if p.lupa != nil || p.aumento != 4 {
		t.Errorf("con otro documento: %v, %d", p.lupa, p.aumento)
	}
	for _, s := range []string{"", "5", "x"} {
		if n := leerAumento(s); n != 2 {
			t.Errorf("%q: %d", s, n)
		}
	}
}

// Amplía lo que tiene debajo, sin correrlo: su centro es el punto en el que está.
func TestLaLupaAmpliaLoQueTieneDebajo(t *testing.T) {
	p, l := conLupaPuesta(t)
	h, o := p.hojas[0], p.origenDeHoja(p.hojas[0])
	ancho, alto := MedidaPapel(h.pagina, h.zoom)
	en := func(x, y float32) fyne.Position { return o.AddXY(x*ancho, y*alto) }
	l.mover(en(0.4, 0.3))
	for _, aumento := range []int{2, 8} {
		p.ponerAumento(aumento)
		if x, y := loQueSeVe(l, 0, 0); !parecido(x, 0.4) || !parecido(y, 0.3) {
			t.Errorf("a %d×, en el centro se ve %v, %v", aumento, x, y)
		}
		if x, y := loQueSeVe(l, 100, -60); !parecido(x, 0.4+100/float64(aumento)/float64(ancho)) || !parecido(y, 0.3-60/float64(aumento)/float64(alto)) {
			t.Errorf("a %d×, a un lado se ve %v, %v", aumento, x, y)
		}
	}
	// Al desplazar, sigue en su sitio de la pantalla y se ve otro trozo.
	p.desplazar.ScrollToOffset(fyne.NewPos(0, 100))
	p.alDesplazar()
	if _, y := loQueSeVe(l, 0, 0); !parecido(y, 0.3+100/float64(alto)) {
		t.Errorf("tras desplazar 100 de %v se ve %v", alto, y)
	}
	r := test.WidgetRenderer(l).(*lupaRenderer)
	l.en = l.en.AddXY(9, 0)
	p.alDesplazar()
	if mide := medidaDeLupa(); r.dibujo.Position() != l.en.SubtractXY(mide.Width/2, mide.Height/2) {
		t.Error("al desplazar no se vuelve a pintar")
	}
	// Fuera del papel no hay papel.
	p.desplazar.ScrollToOffset(fyne.Position{})
	l.mover(en(0, 0.3))
	img := l.generar(320, 200).(*image.RGBA)
	if c := img.RGBAAt(100, 100); c.A != 0 {
		t.Errorf("a la izquierda de la página se ve %v", c)
	}
	if l.hojaDebajo() != h {
		t.Error("en el borde no mira esa página")
	}
	// Entre dos páginas, la más cercana.
	l.en = en(0.5, 1).AddXY(0, 60)
	if l.hojaDebajo() != p.hojas[1] {
		t.Error("ya está más cerca de la segunda")
	}
}

// Con páginas de anchos distintos, la que tiene debajo, y no la que empieza más cerca.
func TestLaLupaEntrePaginasDistintas(t *testing.T) {
	c := documentoDePrueba()
	c.Paginas[1].Ancho *= 2
	p, w := pantallaConDocumento(t, c, PanelPaginas)
	defer w.Close()
	p.alternarLupa()
	ancho, _ := MedidaPapel(p.hojas[1].pagina, p.Zoom)
	p.lupa.en = p.origenDeHoja(p.hojas[1]).AddXY(ancho*0.7, 5)
	if h := p.lupa.hojaDebajo(); h != p.hojas[1] {
		t.Errorf("mira la %d", h.Numero())
	}
}

func TestLaLupaConOtroPapelYGirada(t *testing.T) {
	p, l := conLupaPuesta(t)
	p.ponerPapel(papelNoche)
	h, o := p.hojas[0], p.origenDeHoja(p.hojas[0])
	ancho, alto := MedidaPapel(h.pagina, h.zoom)
	l.mover(o.AddXY(ancho/2, alto/2))
	img := l.generar(320, 200).(*image.RGBA)
	c := img.RGBAAt(160, 100)
	if quiero := papelNoche.tenir(color.NRGBA{R: 127, G: 127, A: 255}); math.Abs(float64(c.R)-float64(quiero.R)) > 3 || math.Abs(float64(c.B)-float64(quiero.B)) > 3 {
		t.Errorf("de noche se ve %v; quería %v", c, quiero)
	}
	p.ponerPapel(papelBlanco)
	p.girarVista() // a derechas: lo de la izquierda queda arriba
	o = p.origenDeHoja(h)
	ancho, alto = MedidaPapel(h.vista(), h.zoom)
	l.mover(o.AddXY(ancho*0.3, alto*0.2))
	if x, y := loQueSeVe(l, 0, 0); !parecido(x, 0.2) || !parecido(y, 0.7) {
		t.Errorf("girada se ve %v, %v", x, y)
	}
}

func TestLaLupaConElTeclado(t *testing.T) {
	p, l := conLupaPuesta(t)
	tecla := func(n fyne.KeyName) { l.TypedKey(&fyne.KeyEvent{Name: n}) }
	antes := l.en
	tecla(fyne.KeyRight)
	tecla(fyne.KeyDown)
	tecla(fyne.KeyDown)
	if l.en != antes.AddXY(10, 20) {
		t.Errorf("va a %v desde %v", l.en, antes)
	}
	tecla(fyne.KeyLeft)
	tecla(fyne.KeyUp)
	if l.en != antes.AddXY(0, 10) {
		t.Errorf("vuelve a %v desde %v", l.en, antes)
	}
	// En el borde, lo que se mueve es el documento.
	l.mover(fyne.NewPos(antes.X, 9999))
	if l.en.Y != p.desplazar.Size().Height {
		t.Errorf("se sale: %v", l.en)
	}
	tecla(fyne.KeyDown)
	if l.en.Y != p.desplazar.Size().Height || p.desplazar.Offset.Y != pasoDeLupa {
		t.Errorf("en el borde: %v, y el documento, %v", l.en, p.desplazar.Offset)
	}
	for range 200 {
		tecla(fyne.KeyDown)
	}
	if p.PaginaActual == 1 {
		t.Error("se llega abajo y la cinta sigue en la primera")
	}
	for _, x := range []struct {
		r      rune
		quiero int
	}{{'+', 3}, {'+', 4}, {'-', 3}, {'x', 3}, {'-', 2}, {'-', 2}} {
		l.TypedRune(x.r)
		if p.aumento != x.quiero {
			t.Errorf("con %q, %d; quería %d", x.r, p.aumento, x.quiero)
		}
	}
	p.ponerAumento(6)
	for range 2 {
		l.TypedRune('+')
		if p.aumento != 8 {
			t.Errorf("hasta la última y no más: %d", p.aumento)
		}
	}
	// Lo que no es suyo sigue siendo del visor.
	tecla(fyne.KeyEnd)
	if p.PaginaActual != len(p.hojas) {
		t.Errorf("Fin deja en la %d", p.PaginaActual)
	}
	tecla(fyne.KeyEscape)
	if p.lupa != nil {
		t.Error("Escape no la quita")
	}
}

// Sigue al ratón, y lo que se pulsa le llega al documento: ella no ocupa sitio, y quien sigue al
// puntero no atiende más que eso.
func TestLaLupaSigueAlRaton(t *testing.T) {
	p, l := conLupaPuesta(t)
	var rastro *rastroDeLupa
	todos(p.Objeto(), func(o fyne.CanvasObject) {
		if r, ok := o.(*rastroDeLupa); ok {
			rastro = r
		}
	})
	if rastro == nil {
		t.Fatal("no hay quien siga al ratón")
	}
	if rastro.Size() != p.desplazar.Size() {
		t.Errorf("cubre %v de %v", rastro.Size(), p.desplazar.Size())
	}
	elegir(p, Poligono)
	h, o := p.hojas[0], p.origenDeHoja(p.hojas[0])
	p.pulsarEn(h, [2]float64{50, 50})
	z := float32(h.zoom)
	rastro.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: o.AddXY(90*z, 80*z)}})
	if l.en != o.AddXY(90*z, 80*z) {
		t.Errorf("está en %v", l.en)
	}
	if h.sigue == nil || !casiIgual(h.sigue[0], 90) || !casiIgual(h.sigue[1], 80) {
		t.Errorf("lo que se dibuja sigue en %v", h.sigue)
	}
	if !l.Size().IsZero() {
		t.Errorf("se queda con lo que se pulse en %v", l.Size())
	}
	for _, x := range []bool{esDe[fyne.Tappable](rastro), esDe[fyne.Draggable](rastro), esDe[fyne.Scrollable](rastro), esDe[fyne.Focusable](rastro), esDe[desktop.Mouseable](rastro)} {
		if x {
			t.Error("quien sigue al ratón se queda con algo más")
		}
	}
}

func esDe[T any](x any) bool { _, ok := x.(T); return ok }

func TestLaLupaConElDedo(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, l := conLupaPuesta(t)
	todos(p.Objeto(), func(o fyne.CanvasObject) {
		if _, ok := o.(*rastroDeLupa); ok {
			t.Error("con el dedo no hay ratón al que seguir")
		}
	})
	if l.Size() != medidaDeLupa() {
		t.Errorf("se coge de %v", l.Size())
	}
	antes := l.en
	l.Dragged(arrastre(0, 0, 12, -7))
	l.DragEnd()
	if l.en != antes.AddXY(12, -7) || l.Position() != l.en.SubtractXY(l.Size().Width/2, l.Size().Height/2) {
		t.Errorf("va a %v (%v) desde %v", l.en, l.Position(), antes)
	}
}

// La página se vuelve a pedir a su aumento, y otra vez si se cambia de página, de aumento o de
// documento.
func TestLaLupaPideLaPaginaNitida(t *testing.T) {
	datos, err := os.ReadFile(filepath.Join("testdata", "paginas-variadas.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	p, _, _ := abrirDeVerdad(t, datos)
	p.Ajuste = AjusteLibre
	p.ponerZoom(0.8)
	p.alternarLupa()
	l := p.lupa
	espera := func(pagina int, escala float64) {
		t.Helper()
		hasta(t, func() bool { return l.nitida != nil && l.de.pagina == pagina && casiIgual(l.de.escala, escala) })
		if got, quiero := float64(l.nitida.Bounds().Dx()), p.Contenido.Paginas[pagina-1].Ancho*escala; math.Abs(got-quiero) > 1.5 {
			t.Errorf("la %d llega con %v de ancho; quería %v", pagina, got, quiero)
		}
	}
	l.mover(p.origenDeHoja(p.hojas[0]).AddXY(50, 50))
	espera(1, 1.6)
	fyne.DoAndWait(func() {
		l.pedirNitida()
		if l.pidiendo != (dibujoDeLupa{}) {
			t.Error("la que ya tiene no se vuelve a pedir")
		}
		p.ponerAumento(6)
		l.pedirNitida()
		p.ponerAumento(4)
		l.pedirNitida()
		if !casiIgual(l.pidiendo.escala, 4.8) {
			t.Errorf("con una de camino se pide otra: %v", l.pidiendo)
		}
	})
	espera(1, 3.2)
	// Sin moverla: basta con que cambie lo de debajo.
	fyne.DoAndWait(func() { p.CambiarZoom(0.2) })
	espera(1, 4)
	fyne.DoAndWait(func() { p.CambiarZoom(-0.2) })
	espera(1, 3.2)
	if e, pag := p.escalaPara(p.Contenido.Paginas[0], 100), p.Contenido.Paginas[0]; e*pag.Ancho*e*pag.Alto > pixelesMaximo {
		t.Errorf("se piden más píxeles de los que da el motor: %v", e)
	}
	p.IrA(2)
	l.mover(p.origenDeHoja(p.hojas[1]).AddXY(50, 50))
	espera(2, 3.2)
	version := l.de.version
	p.PonerContenido(p.Contenido)
	hasta(t, func() bool { return l.de.version != version })
	espera(l.hojaDebajo().Numero(), 3.2)
	fyne.DoAndWait(func() { p.girarVista() })
	hasta(t, func() bool { return l.de.giro == p.giro })
	if b, pag := l.nitida.Bounds(), l.hojaDebajo().pagina; math.Abs(float64(b.Dx())-pag.Alto*l.de.escala) > 1.5 {
		t.Errorf("girada llega de %v, y la página es de %v×%v a %v", b, pag.Ancho, pag.Alto, l.de.escala)
	}
}

// La nítida solo vale para lo que se pidió; para lo demás, la que haya en la hoja.
func TestLaLupaNoEnsenaLaQueNoEs(t *testing.T) {
	p, l := conLupaPuesta(t)
	lisa := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for i := range lisa.Pix {
		lisa.Pix[i] = 255
	}
	l.nitida = lisa
	buena := dibujoDeLupa{pagina: l.hojaDebajo().Numero(), giro: p.giro, version: p.versionTramos}
	blanca := func(de dibujoDeLupa) bool {
		l.de = de
		x, y := loQueSeVe(l, 0, 0)
		return x == 1 && y == 1
	}
	if !blanca(buena) {
		t.Error("no enseña la nítida")
	}
	for i, de := range []dibujoDeLupa{{pagina: 2, version: buena.version}, {pagina: 1, giro: 90, version: buena.version}, {pagina: 1, version: buena.version - 1}, {pagina: 1, version: buena.version, como: api.PDFComoSeVe{LineasFinas: true}}} {
		if blanca(de) {
			t.Errorf("%d: enseña la de %v", i, de)
		}
	}
}

func TestLaLupaConElAnilloDelFoco(t *testing.T) {
	_, l := conLupaPuesta(t)
	r := test.WidgetRenderer(l).(*lupaRenderer)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	l.FocusGained()
	if r.borde.StrokeColor != tema.Color("focus-ring", v) {
		t.Error("con el foco no lo dice")
	}
	l.FocusLost()
	if r.borde.StrokeColor != tema.Color("border-strong", v) {
		t.Error("se queda con el anillo")
	}
}
