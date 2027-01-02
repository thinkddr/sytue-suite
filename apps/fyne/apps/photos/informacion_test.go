// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/visores"
)

// Lo mismo que `editor-vista.test.tsx`: la información, las muestras y los visores. Las cuentas tienen sus
// casos en `apps/nucleo/photos/visores`. VISTAS EN ROJO (2026-12-30) quitando, de una en una, cada cosa que
// miran.

// dice es lo que dice la tarjeta de un color: el puntero, o la muestra que sea, desde uno.
func (x *conPinceles) dice(cual int) [2]string {
	x.t.Helper()
	info := x.e.taller.mirando.info
	if info == nil {
		x.t.Fatal("no está la tarjeta")
	}
	c := info.puntero
	if cual > 0 {
		c = info.muestras[cual-1]
	}
	return [2]string{c.cifras.Texto, c.sito.Texto}
}

func (x *conPinceles) quiereDecir(que string, cual int, cifras, sitio string) {
	x.t.Helper()
	if hay := x.dice(cual); hay != [2]string{cifras, sitio} {
		x.t.Fatalf("%s dice %q, y no %q", que, hay, [2]string{cifras, sitio})
	}
}

func (x *conPinceles) formato(cual int) *ui.Selector {
	x.t.Helper()
	nombre := x.a.v.Traduce("editor.samplePointer")
	if cual > 0 {
		nombre = x.e.taller.nombreDeMuestra(cual - 1)
	}
	rotulo := x.a.v.Traduce("editor.sampleFormat", i18n.Vars{"name": nombre})
	return enEse(x, rotulo, func(s *ui.Selector) bool { return s.Rotulo == rotulo })
}

func TestLaInformacionDiceLoDeDebajoDelPuntero(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{Params: map[string]float64{"origenx": 0.25}})
	x.delZoom("viewer.info")
	if !leerAyudas(x.a.leerPersonal(claveAyudas)).Informacion {
		t.Error("no se queda puesta")
	}
	x.quiereDecir("sin puntero", 0, "—", "—")
	x.e.lienzo.MouseIn(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: x.e.lienzo.desdeMarco(enPuntos(300, 75))}})
	x.quiereDecir("encima", 0, "R 100 · G 100 · B 100", "X 200 px · Y 75 px")
	tarjetaDeAntes := x.e.taller.mirando.info
	x.pasar(300, 90)
	x.quiereDecir("al moverse", 0, "R 100 · G 100 · B 100", "X 200 px · Y 90 px")
	if x.e.taller.mirando.info != tarjetaDeAntes {
		t.Error("rehace el editor con cada movimiento")
	}
	x.formato(0).AlElegir(1)
	x.quiereDecir("en tanto por ciento", 0, "R 39 % · G 39 % · B 39 %", "X 200 px · Y 90 px")
	if m := leerAyudas(x.a.leerPersonal(claveAyudas)).Modelo; m != 1 {
		t.Errorf("se recuerda el formato %d", m)
	}
	// El de lo que se ve, que es con sus ajustes, y no el de antes de ellos.
	x.a.moverAjuste(api.PasoExposicion, 1)
	if s := x.dice(0)[0]; s == "R 39 % · G 39 % · B 39 %" {
		t.Error("con más luz dice el mismo color")
	}
	con := x.dice(0)[0]
	x.a.alternarCortina()
	if s := x.dice(0)[0]; s != con {
		t.Errorf("a la derecha de la cortina dice %q, y no %q", s, con)
	}
	x.e.lienzo.mover(0.9)
	x.quiereDecir("a su izquierda", 0, "R 39 % · G 39 % · B 39 %", "X 200 px · Y 90 px")
	if x.dice(0)[0] == con {
		t.Error("los dos lados son iguales")
	}
	x.a.alternarCortina()
	x.pasar(-0.5, 75)
	if x.dice(0)[0] != "—" {
		t.Errorf("a medio píxel de la foto dice %q", x.dice(0))
	}
	x.pasar(500, 75)
	x.quiereDecir("fuera de la foto", 0, "—", "X 400 px · Y 75 px")
	info := func() *tarjetaDeInformacion { return x.e.taller.mirando.info }
	alto := info().caja.Size().Height
	x.llevar(100, 50, 130, 10)
	if a := info().andado; a[0].Texto != "↔ 30 px · ↕ 40 px" || a[1].Texto != "⤢ 50 px · 53,1°" {
		t.Errorf("arrastrando dice %q y %q", a[0].Texto, a[1].Texto)
	}
	if info().caja.Size().Height <= alto {
		t.Error("lo andado no cabe")
	}
	x.e.lienzo.DragEnd()
	if s := info().andado[0].Texto; s != "" || info().caja.Size().Height != alto {
		t.Errorf("al soltar sigue diciendo %q", s)
	}
	x.e.lienzo.MouseOut()
	x.quiereDecir("al irse de encima", 0, "—", "—")
	for _, s := range []string{"400 × 300 px · 0,1 MP", "300", x.a.v.Traduce("editor.infoFormat")} {
		if !seLee(info().caja, s) {
			t.Errorf("no dice %q: %q", s, textosDe(info().caja))
		}
	}
	x.pulsar("viewer.close")
	if x.e.taller.mirando.info != nil || leerAyudas(x.a.leerPersonal(claveAyudas)).Informacion {
		t.Error("cerrada sigue ahí")
	}
}

// marcas son las que se dibujan sobre la foto, en sus 400 × 300.
func (x *conPinceles) marcas() (en []punto) {
	x.t.Helper()
	l := x.e.lienzo
	for i, m := range l.muestras.marcas {
		if m.dentro.Visible() {
			p := l.sobre.Muestras.en[i]
			en = append(en, punto{math.Round(p[0] * 400), math.Round(p[1] * 300)})
			// En un píxel entero, para que el aro no salga borroso.
			if centro := m.dentro.Position().Add(fyne.NewSquareOffsetPos(m.dentro.Size().Width / 2)); lejos(centro, l.desdeMarco(p)) > 1 {
				x.t.Errorf("la %d se dibuja en %v, y está en %v", i+1, centro, l.desdeMarco(p))
			}
		}
	}
	return en
}

func (x *conPinceles) quiereMarcas(que string, quiere ...punto) {
	x.t.Helper()
	if hay := x.marcas(); !slices.Equal(hay, quiere) {
		x.t.Fatalf("%s están en %v, y no en %v", que, hay, quiere)
	}
	if err := model.Receta(x.e.receta).Valida(); err != nil {
		x.t.Fatal(err)
	}
}

func (x *conPinceles) teclaEnMuestra(n int, k fyne.KeyName) {
	x.t.Helper()
	p := x.e.lienzo.muestras.puntos[n-1]
	if !p.Visible() || p.AccessibilityLabel() != x.e.taller.nombreDeMuestra(n-1) {
		x.t.Fatalf("la %d no se puede tocar: %q", n, p.AccessibilityLabel())
	}
	shift := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	if x.mayus {
		p.KeyDown(shift)
	}
	p.TypedKey(&fyne.KeyEvent{Name: k})
	if x.mayus {
		p.KeyUp(shift)
	}
}

func TestLasMuestrasDeColorVanConLaFoto(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{})
	foto := lisa(400, 300, color.NRGBA{R: 20, G: 20, B: 20, A: 255})
	for i := range 300 * 100 {
		foto.SetNRGBA(300+i%100, i/100, color.NRGBA{R: 30, G: 30, B: 30, A: 255})
	}
	ponerFoto(x.a, foto)
	x.delZoom("viewer.info")
	x.formato(0).AlElegir(2)
	// Donde se está mirando, y dichas como se dice el puntero.
	x.pulsar("editor.addSample")
	x.quiereMarcas("en medio", punto{200, 150})
	x.pulsar("editor.addSample")
	x.quiereDecir("la primera", 1, "#141414", "X 200 px · Y 150 px")
	// La de encima es la última que se puso.
	x.llevar(200, 150, 330, 180)
	x.quiereMarcas("mientras se lleva", punto{200, 150}, punto{330, 180})
	x.quiereDecir("mientras se lleva", 2, "#1E1E1E", "X 330 px · Y 180 px")
	if len(x.e.receta.Ayudas.Muestras) != 2 || x.e.receta.Ayudas.Muestras[1].Params["x"] != 0.5 {
		t.Error("se apunta sin soltarla")
	}
	x.e.lienzo.DragEnd()
	if x.w.Canvas().Focused() != fyne.Focusable(x.e.lienzo.muestras.puntos[1]) {
		t.Error("al soltarla no se queda con el teclado")
	}
	x.teclaEnMuestra(1, fyne.KeyRight)
	x.mayus = true
	x.teclaEnMuestra(1, fyne.KeyDown)
	x.mayus = false
	x.formato(2).AlElegir(4)
	quiere := []model.Muestra{{Params: map[string]float64{"x": 0.5025, "y": 0.533333, "modelo": 2}}, {Params: map[string]float64{"x": 0.825, "y": 0.6, "modelo": 4}}}
	for i, m := range x.e.receta.Ayudas.Muestras {
		for k, v := range quiere[i].Params {
			if math.Abs(m.Params[k]-v) > 1e-6 {
				t.Errorf("la %d queda %v, y no %v", i+1, m.Params, quiere[i].Params)
			}
		}
	}
	// No pasan del borde, y todas las pulsaciones se deshacen de una vez.
	x.mayus = true
	for range 17 {
		x.teclaEnMuestra(1, fyne.KeyUp)
	}
	x.mayus = false
	x.quiereMarcas("en el borde", punto{201, 0}, punto{330, 180})
	x.pulsar("editor.undo")
	x.quiereMarcas("deshecho", punto{201, 160}, punto{330, 180})
	// Con otra herramienta se ven, pero no estorban.
	x.a.runaEditor('u')
	x.quiereMarcas("con otra herramienta", punto{201, 160}, punto{330, 180})
	if x.e.lienzo.muestras.puntos[0].Visible() || x.e.lienzo.muestraEn(x.e.lienzo.desdeMarco(enPuntos(201, 160))) != sinAsa {
		t.Error("con otra herramienta se cogen")
	}
	x.a.runaEditor('v')
	x.w.Canvas().Focus(x.e.lienzo.muestras.puntos[0])
	x.teclaEnMuestra(1, fyne.KeyDelete)
	x.quiereMarcas("al quitar la primera", punto{330, 180})
	x.pulsar(x.a.v.Traduce("editor.removeNamed", i18n.Vars{"name": x.e.taller.nombreDeMuestra(0)}))
	x.quiereMarcas("al quitarlas")
	if x.e.receta.Ayudas != nil {
		t.Errorf("queda %+v", x.e.receta.Ayudas)
	}
	for range model.MaxMuestras {
		x.pulsar("editor.addSample")
	}
	if b := enEse(x, "añadir", func(b *ui.BotonIcono) bool { return b.Rotulo == x.a.v.Traduce("editor.addSample") }); !b.Inerte {
		t.Error("caben más de las que caben")
	}
	// Cerrada la tarjeta, la foto se queda limpia.
	x.delZoom("viewer.info")
	x.quiereMarcas("sin la tarjeta")
}

// TestLlevarUnaMuestraSeCancela: con Escape vuelve a donde estaba, y no se apunta nada.
func TestLlevarUnaMuestraSeCancela(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{Muestras: []model.Muestra{{Params: map[string]float64{"x": 0.5, "y": 0.5, "modelo": 0}}}})
	x.delZoom("viewer.info")
	antes := x.e.receta
	x.llevar(200, 150, 100, 100)
	x.quiereMarcas("mientras se lleva", punto{100, 100})
	x.e.lienzo.CancelarArrastre()
	x.quiereMarcas("cancelada", punto{200, 150})
	if !x.e.receta.Igual(antes) {
		t.Error("ha tocado la receta")
	}
}

// TestDeFrenteNoHayMuestras: esa es otra foto.
func TestDeFrenteNoHayMuestras(t *testing.T) {
	x := &conPinceles{conForma(t, capaNueva(model.PasoProyeccion)), ""}
	x.delZoom("viewer.info")
	x.pulsar("editor.addSample")
	if len(x.marcas()) != 1 {
		t.Fatal("no se pone")
	}
	x.e.taller.elegir(0)
	x.deFrente()
	if len(x.marcas()) != 0 {
		t.Error("de frente se ven las de la foto")
	}
	if b := enEse(x, "añadir", func(b *ui.BotonIcono) bool { return b.Rotulo == x.a.v.Traduce("editor.addSample") }); !b.Inerte {
		t.Error("de frente se pueden poner")
	}
}

// TestLasTarjetasNoSeTapan: caben las tres, cada una en su esquina; en un teléfono, el navegador y la
// información se turnan.
func TestLasTarjetasNoSeTapan(t *testing.T) {
	x := aMirar(t, 'v')
	x.w.Resize(fyne.NewSize(1200, 800))
	x.delZoom("editor.navigator")
	x.delZoom("editor.secondView")
	x.delZoom("viewer.info")
	x.quiereTarjetas(3)
	x.delZoom("editor.secondView")
	x.w.Resize(fyne.NewSize(390, 800))
	x.quiereTarjetas(1)
	x.delZoom("editor.navigator")
	x.quiereTarjetas(1)
	if x.e.taller.mirando.info != nil || x.e.taller.mirando.plano == nil {
		t.Error("no se ve la que se acaba de abrir")
	}
}

func (x *conPinceles) quiereTarjetas(cuantas int) {
	x.t.Helper()
	var todas []fyne.CanvasObject
	recorrer(x.e.capa, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		if c, es := o.(*fyne.Container); es {
			if _, es := c.Layout.(sitiosDeTarjeta); es {
				todas = c.Objects
			}
		}
	})
	if len(todas) != cuantas {
		x.t.Fatalf("hay %d tarjetas, y no %d", len(todas), cuantas)
	}
	for i, a := range todas {
		for _, b := range todas[:i] {
			pa, pb, ta, tb := a.Position(), b.Position(), a.Size(), b.Size()
			if pa.X < pb.X+tb.Width && pb.X < pa.X+ta.Width && pa.Y < pb.Y+tb.Height && pb.Y < pa.Y+ta.Height {
				x.t.Errorf("la %d tapa a otra: %v %v y %v %v", i, pa, ta, pb, tb)
			}
		}
	}
}

// ---- Los visores ----

// textosDe son los que se leen ahí.
func textosDe(o fyne.CanvasObject) (dichos []string) {
	recorrer(o, fyne.Position{}, func(o fyne.CanvasObject, _ fyne.Position) {
		switch x := o.(type) {
		case *canvas.Text:
			dichos = append(dichos, x.Text)
		case *ui.Parrafo:
			dichos = append(dichos, x.Texto)
		}
	})
	return dichos
}

// medido es lo que se lee al lado de cada medida.
func (x *conPinceles) medido(claves ...string) (cuanto []string) {
	x.t.Helper()
	for _, k := range claves {
		fila := enEse(x, k, func(c *fyne.Container) bool {
			if _, es := c.Layout.(filaRotulada); !es {
				return false
			}
			p, es := c.Objects[0].(*ui.Parrafo)
			return es && p.Texto == x.a.v.Traduce(k)
		})
		cuanto = append(cuanto, textosDe(fila.Objects[1])...)
	}
	return cuanto
}

func TestLosVisoresMiranTodoUnaCapaOLoSeleccionado(t *testing.T) {
	x := conLasAyudas(t, model.Ayudas{})
	// Un cuarto negro, la mitad gris y otro cuarto blanco.
	foto := image.NewNRGBA(image.Rect(0, 0, 400, 300))
	for i := range 400 * 300 {
		g := [...]uint8{0, 128, 128, 255}[i%400/100]
		foto.SetNRGBA(i%400, i/400, color.NRGBA{R: g, G: g, B: g, A: 255})
	}
	ponerFoto(x.a, foto)
	y := &x.e.taller.luz
	x.pulsar("editor.histogram")
	if y.hecho.cuenta == nil || y.hecho.dibujo != nil {
		t.Fatal("no se cuenta, o se dibuja un visor sin pedirlo")
	}
	x.pulsar("editor.stats")
	de := []string{"editor.statMean", "editor.statDeviation", "editor.statMedian", "editor.statRange", "editor.statThatTone", "editor.statUpToTone"}
	hay := x.medido(de...)
	if hay[2] != "128" || hay[3] != "0–255" || !strings.HasSuffix(hay[5], " %") {
		t.Errorf("mide %q", hay)
	}
	if media := y.hecho.cuenta.Medir(visores.Luz).Media; math.Abs(media-127.75) > 2 {
		t.Errorf("la media es %v", media)
	}
	if y.hecho.cuenta.Pixeles != 256*192 {
		t.Errorf("con una muestra cuenta %d", y.hecho.cuenta.Pixeles)
	}
	x.mover("editor.statTone", 0)
	if hay := x.medido("editor.statUpToTone")[0]; hay == "75 %" || y.tono != 0 {
		t.Errorf("hasta el cero dice %q", hay)
	}
	x.pulsar("editor.scopeDetail")
	if y.hecho.cuenta.Pixeles != 400*300 {
		t.Errorf("con todos los píxeles cuenta %d", y.hecho.cuenta.Pixeles)
	}
	if hay := x.medido("editor.statThatTone", "editor.statUpToTone"); hay[1] != "25 %" {
		t.Errorf("de negros dice %q", hay)
	}
	x.pulsar("editor.scopeDetail")

	x.elegir("editor.scope", "editor.scopeParade")
	if y.hecho.de.visor != visores.Desfile || y.hecho.dibujo == nil || y.hecho.de.ganancia != 1 {
		t.Fatalf("se dibuja %+v", y.hecho.de.visor)
	}
	if x.hayMando("editor.stats") {
		t.Error("un visor no tiene medidas")
	}
	x.mover("editor.scopeGain", 2.5)
	if y.hecho.de.ganancia != 2.5 {
		t.Errorf("con una ganancia de %v", y.hecho.de.ganancia)
	}
	// Las frecuencias se miran sin reducir la foto.
	x.elegir("editor.scope", "editor.scopeDensity")
	if y.mirada.lado != 400 {
		t.Errorf("la densidad, a %d", y.mirada.lado)
	}
	x.elegir("editor.scope", "editor.vectorscope")
	if y.mirada.lado != ladoDeVisor {
		t.Errorf("el vectorscopio, a %d", y.mirada.lado)
	}
	// De los tres canales a la vez se mide la luz.
	x.elegir("editor.scope", "editor.histogram")
	media := x.medido("editor.statMean")
	ponerFoto(x.a, lisa(400, 300, color.NRGBA{R: 255, A: 255}))
	x.elegir("editor.channel", "editor.red")
	if hay := x.medido("editor.statMean"); slices.Equal(hay, media) || hay[0] != "255" {
		t.Errorf("de una roja, el rojo mide %q", hay)
	}
	x.elegir("editor.channel", "editor.scopeChannels")
	if hay := x.medido("editor.statMean"); hay[0] == "255" || hay[0] == "0" {
		t.Errorf("de los tres a la vez mide %q", hay)
	}
	ponerFoto(x.a, foto)
	x.elegir("editor.scope", "editor.vectorscope")
	hecho := y.hecho.dibujo
	x.a.pintarEditor()
	if y.hecho.dibujo != hecho {
		t.Error("se vuelve a dibujar sin que cambie nada")
	}

	// Lo seleccionado: solo lo negro.
	x.elegir("editor.scope", "editor.histogram")
	if x.hayMando("editor.scopeSelection") || x.hayMando("editor.scopeLayer") {
		t.Error("se ofrece mirar lo que no hay")
	}
	x.a.runaEditor('m')
	x.trazar(0, 0, 100, 300)
	x.pulsar("editor.tabAdjustments")
	x.pulsar("editor.scopeSelection")
	esperar(t, "no se cuenta lo seleccionado", func() bool { return y.hecho.de.coge != nil && !y.contando })
	if h := histograma(y.hecho.cuenta); h.Sombras < 95 {
		t.Errorf("de lo seleccionado, un %d %% negro", h.Sombras)
	}
	x.pulsar("editor.scopeSelection")

	// Solo la capa: la foto se borra debajo.
	x.a.runaEditor('u')
	x.trazar(200, 100, 300, 200)
	x.pulsar("editor.tabAdjustments")
	x.pulsar("editor.scopeLayer")
	esperar(t, "no se cuenta la capa", func() bool { return !y.contando && y.hecho.cuenta.Pixeles < 256*192/4 })
	if n := y.hecho.cuenta.Pixeles; n == 0 {
		t.Error("de la capa no se cuenta nada")
	}
}
