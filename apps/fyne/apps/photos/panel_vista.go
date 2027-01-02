// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// # Lo que se tiene encima de la mesa para mirar la foto
//
// La barra del zoom con su menú (`MenuDeZoom.tsx`), y las tarjetas: el navegador, con las vistas
// guardadas, y la segunda vista (`Navegador.tsx`). La de información está en informacion.go.

// tantosDeSiempre son los tantos por ciento del menú, y pulgadaDeLaWeb, los puntos que hacen una pulgada.
var tantosDeSiempre = [...]float64{50, 100, 200, 400, 800}

const pulgadaDeLaWeb = 96

// mirando es lo que se tiene a la vista para mirar.
type mirando struct {
	plano   *planoDeLaFoto
	segunda *tarjetaSuelta
	// cual es la vista guardada a la que se ha ido, contando desde uno.
	cual int
	// alDia pone al día los mandos cuando se mira desde otro sitio, y reglas es que se han puesto.
	alDia  []func()
	reglas bool
	// info es la tarjeta de información, o nil (informacion.go).
	info *tarjetaDeInformacion
	// ven son las que caben de esa y el navegador.
	ven     tarjetasDeAbajo
	leyendo bool
}

// enTantos es «38 %»: con decimales, solo muy de lejos.
func enTantos(v Vista, p float64) string {
	if p >= 10 {
		p = math.Round(p)
	}
	return i18n.FormatNumber(v.T.Locale(), math.Round(p*10)/10) + " %"
}

// alColocarse pone al día lo que dice desde dónde se mira la mesa.
func (t *taller) alColocarse() {
	t.medirReglas()
	for _, hace := range t.mirando.alDia {
		hace()
	}
	if t.a.ed != nil && t.mirando.ven != t.ayuda.queCaben(t.laMesa()) {
		t.luego(t.a.pintarEditor)
	}
}

// luego lo hace cuando acabe lo que se está haciendo.
func (t *taller) luego(que func()) {
	e := t.a.ed
	t.a.enSesion(func(context.Context) {
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		t.a.deVueltaA(e, que)
	})
}

// alMirar es que lo ha cambiado quien mira: las reglas, girada, no se ven.
func (t *taller) alMirar() {
	if t.a.ed != nil && t.mirando.reglas != t.conReglas() {
		t.a.pintarEditor()
	}
}

func (t *taller) conReglas() bool {
	return t.seVe(verReglas) && t.a.ed.lienzo.mirada().Giro == 0
}

// ---- La barra del zoom ----

// barraDeLaMesa es la que va en su esquina: las ayudas y el zoom.
func (t *taller) barraDeLaMesa(v Vista) fyne.CanvasObject {
	hijos := append(t.botonesDeAyudas(v), t.mandosDeZoom(v, "mesa", t.a.ed.lienzo)...)
	return conSombra(tema.SombraXS, tema.RadioMD, recuadroCon(tema.Color("surface", v.Variante), tema.Color("border-subtle", v.Variante),
		tema.RadioMD, ui.Margen{}, container.New(ui.Fila{}, hijos...)))
}

func (t *taller) mandosDeZoom(v Vista, id string, l seMira) []fyne.CanvasObject {
	rotulo := v.Traduce("editor.zoom")
	cuanto := vivo(t, "zoom:"+id, func() *ui.Boton { return ui.NuevoBoton("", nil).Con(ui.Fantasma, ui.TallaXS) })
	cuanto.Atenuado, cuanto.SubeTeclas = true, true
	cuanto.AlPulsar = func() { mostrarMenu(rotulo, cuanto, t.menuDeZoom(v, l)) }
	alDia := func() {
		// Siempre le cabe el mayor: la barra no baila al ampliar.
		cuanto.Ancho, cuanto.Texto = 0, enTantos(v, l.masCerca())
		cuanto.Ancho = max(tema.Espacio(13), cuanto.MinSize().Width)
		cuanto.Texto = enTantos(v, l.porCiento())
		cuanto.Rotulo = rotulo + ": " + cuanto.Texto
		cuanto.Refresh()
	}
	alDia()
	t.mirando.alDia = append(t.mirando.alDia, alDia)
	return []fyne.CanvasObject{
		botonChico(iconos.Menos, v.Traduce("compare.zoomOut"), func() { ampliar(l, 1/deUnaVez, punto{}) }),
		cuanto,
		botonChico(iconos.Mas, v.Traduce("compare.zoomIn"), func() { ampliar(l, deUnaVez, punto{}) }),
	}
}

func (t *taller) menuDeZoom(v Vista, l seMira) []fyne.CanvasObject {
	e := t.a.ed
	ir := func(clave string, al func()) fyne.CanvasObject {
		return ui.NuevoElementoMenu(v.Traduce(clave), iconos.Ninguno, al)
	}
	tantos := []fyne.CanvasObject{ir("viewer.zoomOut", func() { verEntera(l) })}
	for _, p := range tantosDeSiempre {
		tantos = append(tantos, marcable(opcionDeMenu{enTantos(v, p), math.Round(l.porCiento()) == p, func() { verA(l, p) }}))
	}
	tantos = append(tantos, ir("editor.printSize", func() {
		l.mirar(func(x mirada, h huecoDeFoto) mirada { return x.ampliada(h, pulgadaDeLaWeb/e.ppp()/h.escala, punto{}) })
	}))
	giros := []*ui.ElementoMenu{
		ui.NuevoElementoMenu(v.Traduce("editor.rotateViewLeft"), iconos.RotarIzquierda, func() { girar(l, -giroDeCadaVez, punto{}) }),
		ui.NuevoElementoMenu(v.Traduce("editor.rotateViewRight"), iconos.Rotar, func() { girar(l, giroDeCadaVez, punto{}) }),
		ui.NuevoElementoMenu(v.Traduce("editor.straightenView"), iconos.Nivel, func() { verGirada(l, 0) }),
	}
	girando := make([]fyne.CanvasObject, len(giros))
	for i, x := range giros {
		x.Inerte = l.recta() || i == 2 && l.mirada().Giro == 0
		girando[i] = x
	}
	var tarjetas []fyne.CanvasObject
	if l == seMira(e.lienzo) {
		for _, x := range t.aLoQueAcercarse() {
			tantos = append(tantos, ir(x.clave, func() {
				l.mirar(func(ahora mirada, h huecoDeFoto) mirada { return h.acercadaA(x.a, x.b, ahora.Giro) })
			}))
		}
		tarjetas = []fyne.CanvasObject{
			marcable(opcionDeMenu{v.Traduce("editor.navigator"), t.mirando.ven.Navegador, t.alternarNavegador}),
			marcable(opcionDeMenu{v.Traduce("editor.secondView"), t.mirando.segunda != nil, t.alternarSegunda}),
			marcable(opcionDeMenu{v.Traduce("viewer.info"), t.mirando.ven.Informacion, t.alternarInformacion}),
		}
	}
	return gruposConFilete(tantos, girando, tarjetas)
}

// trozoDeLaFoto es uno al que acercarse, de esquina a esquina y en partes del marco.
type trozoDeLaFoto struct {
	clave string
	a, b  punto
}

// aLoQueAcercarse son lo seleccionado y la capa elegida, si ocupan un sitio.
func (t *taller) aLoQueAcercarse() (sale []trozoDeLaFoto) {
	hoja := t.enQue().enHoja()
	con := func(clave string, c ayudas.Caja) {
		sale = append(sale, trozoDeLaFoto{clave, punto{c[0] / hoja.W, c[1] / hoja.H}, punto{c[2] / hoja.W, c[3] / hoja.H}})
	}
	if c := t.loCogido(hoja); c != nil {
		con("editor.zoomToSelection", *c)
	}
	if capa := t.a.ed.activa(); capa != nil {
		if o, hay := t.objeto(*capa); hay {
			con("editor.zoomToLayer", o.Caja)
		}
	}
	return sale
}

func (t *taller) alternarNavegador() {
	mesa := t.laMesa()
	t.conPrefs(func(p *vistaDeAyudas) { p.tarjetasDeAbajo = p.conNavegador(mesa) })
}

// laMesa es lo ancha que es.
func (t *taller) laMesa() float32 { return t.a.ed.lienzo.Size().Width }

func (t *taller) alternarSegunda() {
	if t.a.ed == nil {
		return
	}
	if s := t.mirando.segunda; s != nil {
		s.vista.quitar()
		t.mirando.segunda = nil
	} else {
		t.mirando.segunda = &tarjetaSuelta{
			vista: nuevaSegundaVista(t.a.ed.lienzo), en: fyne.NewPos(tema.Espacio(8), tema.Espacio(8)),
			mide: fyne.NewSize(tema.Espacio(72), tema.Espacio(60)),
		}
	}
	t.a.pintarEditor()
}

// ---- Las tarjetas ----

// lasTarjetas son las que haya puestas, o nil.
func (t *taller) lasTarjetas(v Vista, d Editor) fyne.CanvasObject {
	y := &t.mirando
	var objs []fyne.CanvasObject
	var sitios sitiosDeTarjeta
	if y.segunda != nil {
		objs, sitios = append(objs, t.tarjetaDeLaSegunda(v)), append(sitios, y.segunda.sitio)
	}
	if y.ven, y.info = t.ayuda.queCaben(t.laMesa()), nil; y.ven.Informacion {
		y.info = t.nuevaTarjetaDeInformacion(v, d)
		objs, sitios = append(objs, y.info.caja), append(sitios, y.info.sitio)
	}
	if y.ven.Navegador {
		cuerpo, alto := t.tarjetaDelNavegador(v, d)
		objs, sitios = append(objs, cuerpo), append(sitios, func(todo fyne.Size) (fyne.Position, fyne.Size) {
			ancho := anchoDelNavegador()
			y, mide := sobreLaBarra(todo, alto)
			return fyne.NewPos(todo.Width-ancho-tema.Espacio(3), y), fyne.NewSize(ancho, mide)
		})
	} else if y.plano != nil {
		y.plano.quitar()
		y.plano = nil
	}
	if objs == nil {
		return nil
	}
	return container.New(sitios, objs...)
}

// sobreLaBarra es a qué altura va una que, si cabe entera, mide eso de alto, y lo que mide ahí: por encima
// de la barra del zoom.
func sobreLaBarra(todo fyne.Size, alto float32) (y, mide float32) {
	abajo := tema.Espacio(14)
	if ui.EsTactil() {
		abajo = tema.Espacio(18)
	}
	mide = min(alto, todo.Height-abajo-tema.Espacio(4))
	return todo.Height - abajo - mide, mide
}

// sitiosDeTarjeta es dónde va cada una en la mesa.
type sitiosDeTarjeta []func(todo fyne.Size) (fyne.Position, fyne.Size)

// MinSize: van encima, no piden sitio.
func (sitiosDeTarjeta) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

// Layout las pone.
func (s sitiosDeTarjeta) Layout(objs []fyne.CanvasObject, todo fyne.Size) {
	for i, o := range objs {
		pos, tam := s[i](todo)
		o.Move(pos)
		o.Resize(tam)
	}
}

// tarjeta es el marco de una, con su nombre y cerrarla. fondo recibe lo que se pulse donde no hay nada.
func tarjeta(v Vista, rotulo string, fondo fyne.CanvasObject, cerrar func(), cuerpo fyne.CanvasObject, mandos ...fyne.CanvasObject) (o fyne.CanvasObject, cabecera float32) {
	filete := canvas.NewRectangle(tema.Color("border-subtle", v.Variante))
	filete.SetMinSize(fyne.NewSize(0, tema.Borde))
	aspa := botonChico(iconos.Cerrar, v.Traduce("viewer.close"), cerrar)
	aspa.TamIcono = tema.Espacio(3.5)
	titulo := container.New(ui.Margen{Izq: tema.Espacio(2.5), Der: tema.Espacio(1), Arr: tema.Espacio(0.5), Abj: tema.Espacio(0.5)},
		container.New(textoYBotones{}, append(append([]fyne.CanvasObject{textoTruncable(v, rotulo, tema.TextoXS, ui.SemiNegrita, "text")}, mandos...), aspa)...))
	arriba := container.New(layout.NewCustomPaddedVBoxLayout(0), titulo, filete)
	cabecera = arriba.MinSize().Height
	caja := recuadroCon(tema.Color("surface", v.Variante), tema.Color("border-subtle", v.Variante), tema.RadioMD, ui.Margen{},
		container.NewStack(fondo, container.New(bajoLaCabecera(cabecera), arriba, cuerpo)))
	return conSombra(tema.SombraSM, tema.RadioMD, caja), cabecera + 2*tema.Borde
}

// bajoLaCabecera es lo que mide de alto lo primero; lo segundo ocupa lo que queda.
type bajoLaCabecera float32

func (h bajoLaCabecera) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, float32(h)) }

func (h bajoLaCabecera) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	alto := float32(h)
	objs[0].Resize(fyne.NewSize(t.Width, alto))
	objs[1].Move(fyne.NewPos(0, alto))
	objs[1].Resize(fyne.NewSize(t.Width, max(0, t.Height-alto)))
}

// deTarjeta es lo que hay detrás de una: lo que se pulsa ahí no es de la foto que tapa. Con `llevar`, se
// arrastra.
type deTarjeta struct {
	widget.BaseWidget
	llevar func(dx, dy float32)
	cursor desktop.Cursor
	rayas  bool // el tirador de la esquina
}

func nuevoDeTarjeta(llevar func(dx, dy float32), cursor desktop.Cursor) *deTarjeta {
	f := &deTarjeta{llevar: llevar, cursor: cursor}
	f.ExtendBaseWidget(f)
	return f
}

var (
	_ fyne.Tappable      = (*deTarjeta)(nil)
	_ fyne.Draggable     = (*deTarjeta)(nil)
	_ fyne.Scrollable    = (*deTarjeta)(nil)
	_ desktop.Mouseable  = (*deTarjeta)(nil)
	_ desktop.Hoverable  = (*deTarjeta)(nil)
	_ desktop.Cursorable = (*deTarjeta)(nil)
)

// Tapped, y los demás, no hacen nada: son suyos y no de lo de debajo.
func (f *deTarjeta) Tapped(*fyne.PointEvent) {}

// Scrolled tampoco.
func (f *deTarjeta) Scrolled(*fyne.ScrollEvent) {}

// MouseDown tampoco.
func (f *deTarjeta) MouseDown(*desktop.MouseEvent) {}

// MouseUp tampoco.
func (f *deTarjeta) MouseUp(*desktop.MouseEvent) {}

// MouseIn tampoco.
func (f *deTarjeta) MouseIn(*desktop.MouseEvent) {}

// MouseMoved tampoco.
func (f *deTarjeta) MouseMoved(*desktop.MouseEvent) {}

// MouseOut tampoco.
func (f *deTarjeta) MouseOut() {}

// Dragged la lleva.
func (f *deTarjeta) Dragged(e *fyne.DragEvent) {
	if f.llevar != nil {
		f.llevar(e.Dragged.DX, e.Dragged.DY)
	}
}

// DragEnd no hace nada.
func (f *deTarjeta) DragEnd() {}

// SinAtras: se arrastra hasta los lados.
func (f *deTarjeta) SinAtras() bool { return true }

// Cursor es el suyo.
func (f *deTarjeta) Cursor() desktop.Cursor { return f.cursor }

// CreateRenderer: nada, o las dos rayas del tirador.
func (f *deTarjeta) CreateRenderer() fyne.WidgetRenderer {
	if !f.rayas {
		return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
	}
	tinta := tema.Color("text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	return widget.NewSimpleRenderer(container.New(rayasDeTirador{}, canvas.NewLine(tinta), canvas.NewLine(tinta)))
}

type rayasDeTirador struct{}

func (rayasDeTirador) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (rayasDeTirador) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for i, o := range objs {
		if l, vale := o.(*canvas.Line); vale {
			de := tema.Espacio(1 + float32(i))
			l.StrokeWidth = tema.Borde
			l.Position1, l.Position2 = fyne.NewPos(t.Width-de-tema.Borde, t.Height-2), fyne.NewPos(t.Width-2, t.Height-de-tema.Borde)
		}
	}
}

// ---- El navegador ----

func anchoDelNavegador() float32 { return tema.Espacio(56) }

// tarjetaDelNavegador dice también lo que mide de alto si cabe entera.
func (t *taller) tarjetaDelNavegador(v Vista, d Editor) (fyne.CanvasObject, float32) {
	y, l := &t.mirando, t.a.ed.lienzo
	if y.plano == nil {
		y.plano = nuevoPlanoDeLaFoto(l)
	}
	y.plano.Rotulo = v.Traduce("editor.navigatorHint")
	talla := t.a.ed.talla
	forma := float32(max(1, talla.X)) / float32(max(1, talla.Y))
	alto := min(tema.Espacio(32), tema.Espacio(52)/forma)

	s := vivo(t, "zoom:recorrido", func() *ui.Deslizador { return ui.NuevoDeslizador(0, 1, 0, nil) })
	s.Rotulo, s.Paso, s.AlCambiar = v.Traduce("editor.zoom"), 0.02, func(k float64) {
		l.mirar(func(x mirada, h huecoDeFoto) mirada {
			lejos, cerca := h.topes()
			return x.ampliada(h, lejos*math.Pow(cerca/lejos, k), punto{})
		})
	}
	mandos := container.NewStack()
	alDia := func() {
		if lejos, cerca := l.hueco.topes(); l.hueco.escala > 0 {
			s.Valor = math.Log(l.suya.Z/lejos) / math.Log(cerca/lejos)
		}
		s.TextoValor = enTantos(v, l.porCiento())
		s.Refresh()
		unDecimal := func(x float64) float64 { return math.Round(x*10) / 10 }
		zoom := t.numeroEntre("zoom:ciento", v.Traduce("editor.zoomPercent"), unDecimal(l.porCiento()), [2]float64{0.1, sinTope}, false, func(x float64) { verA(l, x) })
		giro := t.numeroEntre("zoom:giro", v.Traduce("editor.viewRotation"), unDecimal(l.mirada().Giro), [2]float64{-180, 180}, l.recta(), func(x float64) { verGirada(l, x) })
		if len(mandos.Objects) == 0 {
			mandos.Add(enDosColumnas(v, zoom, giro))
		}
	}
	alDia()
	y.alDia = append(y.alDia, alDia)

	hueco := tema.Espacio(2)
	bloques := []ui.Bloque{
		{Obj: container.New(enElCentro{fyne.NewSize(alto*forma, alto)}, y.plano), Margen: hueco},
		{Obj: container.New(fijo{alto: ui.SueloTactil(altoRango)}, s), Margen: hueco},
		{Obj: mandos, Margen: hueco},
	}
	if !t.deFrente() {
		bloques = append(bloques, ui.Bloque{Obj: t.vistasGuardadas(v, d)})
	}
	cuerpo := container.New(ui.Margen{Izq: hueco, Der: hueco, Arr: hueco, Abj: hueco}, ui.PilaBloques(bloques...))
	dentro := anchoDelNavegador() - 2*tema.Borde
	caja, cabecera := tarjeta(v, v.Traduce("editor.navigator"), nuevoDeTarjeta(nil, desktop.DefaultCursor), t.alternarNavegador,
		container.NewVScroll(ui.AlAnchoFluido(dentro, cuerpo)))
	return caja, cabecera + ui.AltoA(cuerpo, dentro)
}

// enElCentro deja uno de ese tamaño en medio, a lo ancho.
type enElCentro struct{ mide fyne.Size }

func (c enElCentro) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, c.mide.Height) }

func (c enElCentro) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos((t.Width-c.mide.Width)/2, 0))
	objs[0].Resize(c.mide)
}

// ---- Las vistas guardadas ----

// vistasGuardadas son los sitios de la foto a los que se quiere volver.
func (t *taller) vistasGuardadas(v Vista, d Editor) fyne.CanvasObject {
	hay := t.lasAyudas().Vistas
	var botones []fyne.CanvasObject
	if len(hay) > 1 {
		botones = append(botones,
			botonChico(iconos.ChevronIzquierda, v.Traduce("editor.previousView"), func() { t.otraVista(-1) }),
			botonChico(iconos.ChevronDerecha, v.Traduce("editor.nextView"), func() { t.otraVista(1) }))
	}
	guardar := botonChico(iconos.Mas, v.Traduce("editor.saveView"), t.guardarVista)
	guardar.Inerte = d.apagado() || len(hay) >= model.MaxVistas
	botones = append(botones, guardar)
	bloques := append(make([]ui.Bloque, 0, 1+len(hay)), ui.Bloque{Obj: container.New(textoYBotones{},
		append([]fyne.CanvasObject{textoTruncable(v, v.Traduce("editor.savedViews"), tema.TextoXS, ui.Medio, "text-muted")}, botones...)...)})
	for i, x := range hay {
		nombre := NuevoBotonEditor(x.Nombre, func() { t.irAVista(i) })
		nombre.dePlano(v, iconos.Ninguno)
		nombre.Escalon, nombre.MargenY, nombre.Elegido = tema.TextoXS, tema.Espacio(1), i+1 == t.mirando.cual
		otroNombre := botonChico(iconos.Lapiz, v.Traduce("editor.renameNamed", i18n.Vars{"name": x.Nombre}), func() {
			t.pedirNombreDe("editor.savedViews", "editor.viewName", x.Nombre, func(s string) {
				t.conVistas(func(todas []model.VistaGuardada) []model.VistaGuardada {
					if i < len(todas) {
						todas[i].Nombre = s
					}
					return todas
				})
			})
		})
		fuera := botonChico(iconos.Cerrar, v.Traduce("editor.removeNamed", i18n.Vars{"name": x.Nombre}), func() {
			t.mirando.cual = 0
			t.conVistas(func(todas []model.VistaGuardada) []model.VistaGuardada { return slices.Delete(todas, i, i+1) })
		})
		for _, b := range []*ui.BotonIcono{otroNombre, fuera} {
			b.TamIcono, b.Inerte = tema.Espacio(3.5), d.apagado()
		}
		bloques = append(bloques, ui.Bloque{Obj: container.NewBorder(nil, nil, nil, enMedio(otroNombre, fuera), nombre)})
	}
	return ui.PilaBloques(bloques...)
}

// conVistas las cambia: es un paso del historial, como el de cualquier otra ayuda.
func (t *taller) conVistas(como func([]model.VistaGuardada) []model.VistaGuardada) {
	t.conAyudas("", func(a *model.Ayudas) { a.Vistas = como(a.Vistas) })
}

func (t *taller) irAVista(i int) {
	hay := t.lasAyudas().Vistas
	if i < 0 || i >= len(hay) {
		return
	}
	p := hay[i].Params
	t.mirando.cual = i + 1
	t.a.ed.lienzo.mirar(func(_ mirada, h huecoDeFoto) mirada { return h.mirandoA(punto{p["x"], p["y"]}, p["z"], p["giro"]) })
	t.a.pintarEditor()
}

// otraVista va a la siguiente o a la anterior, en redondo.
func (t *taller) otraVista(hacia int) {
	n, i := len(t.lasAyudas().Vistas), t.mirando.cual-1
	switch {
	case i >= 0 && i < n:
		t.irAVista((i + hacia + n) % n)
	case hacia > 0:
		t.irAVista(0)
	default:
		t.irAVista(n - 1)
	}
}

func (t *taller) guardarVista() {
	l, n := t.a.ed.lienzo, len(t.lasAyudas().Vistas)
	va := l.mirada()
	c := va.deMesa(l.hueco, punto{})
	params := map[string]float64{
		"x": preciso(acotado(c[0], 0, 1)), "y": preciso(acotado(c[1], 0, 1)), "z": preciso(va.Z), "giro": preciso(va.Giro),
	}
	t.pedirNombreDe("editor.savedViews", "editor.viewName", t.a.v.Traduce("editor.viewN", i18n.Vars{"n": n + 1}), func(nombre string) {
		t.mirando.cual = n + 1
		t.conVistas(func(todas []model.VistaGuardada) []model.VistaGuardada {
			return append(todas, model.VistaGuardada{Nombre: nombre, Params: params})
		})
	})
}

// ---- La segunda vista ----

// tarjetaSuelta es la que la lleva: dónde está y lo que mide, que se cambian arrastrando.
type tarjetaSuelta struct {
	vista *segundaVista
	en    fyne.Position
	mide  fyne.Size
	caja  fyne.CanvasObject
	todo  fyne.Size
}

// deLaMesa es lo más que ocupa de ella.
const deLaMesa = 0.9

func (s *tarjetaSuelta) sitio(todo fyne.Size) (fyne.Position, fyne.Size) {
	s.todo = todo
	entre := func(v, menor, mayor float32) float32 { return max(menor, min(v, mayor*deLaMesa)) }
	return s.en, fyne.NewSize(entre(s.mide.Width, tema.Espacio(48), todo.Width), entre(s.mide.Height, tema.Espacio(32), todo.Height))
}

func (s *tarjetaSuelta) colocar() {
	if s.caja != nil {
		en, mide := s.sitio(s.todo)
		s.caja.Move(en)
		s.caja.Resize(mide)
	}
}

func (t *taller) tarjetaDeLaSegunda(v Vista) fyne.CanvasObject {
	s := t.mirando.segunda
	fondo := nuevoDeTarjeta(func(dx, dy float32) { // sin salirse: no habría de dónde tirar para traerla
		_, mide := s.sitio(s.todo)
		s.en = fyne.NewPos(max(0, min(s.en.X+dx, s.todo.Width-mide.Width)), max(0, min(s.en.Y+dy, s.todo.Height-mide.Height)))
		s.colocar()
	}, desktop.DefaultCursor)
	tirador := nuevoDeTarjeta(func(dx, dy float32) {
		_, mide := s.sitio(s.todo)
		s.mide = mide.AddWidthHeight(dx, dy)
		s.colocar()
	}, desktop.CrosshairCursor)
	tirador.rayas = true
	hoja := canvas.NewRectangle(tema.Color("bg-subtle", v.Variante))
	cuerpo := container.New(enLaEsquina{}, hoja, s.vista, tirador)
	antes := len(t.mirando.alDia)
	zoom := t.mandosDeZoom(v, "segunda", s.vista)
	alDia := t.mirando.alDia[antes]
	t.mirando.alDia = t.mirando.alDia[:antes]
	s.vista.alColocar = alDia
	s.caja, _ = tarjeta(v, v.Traduce("editor.secondView"), fondo, t.alternarSegunda, cuerpo, zoom...)
	return s.caja
}

// enLaEsquina deja el último en la de abajo, y los demás, por todo.
type enLaEsquina struct{}

func (enLaEsquina) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (enLaEsquina) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	ultimo := len(objs) - 1
	for _, o := range objs[:ultimo] {
		o.Move(fyne.Position{})
		o.Resize(t)
	}
	lado := ui.SueloTactil(tema.Espacio(4))
	objs[ultimo].Move(fyne.NewPos(t.Width-lado, t.Height-lado))
	objs[ultimo].Resize(fyne.NewSquareSize(lado))
}
