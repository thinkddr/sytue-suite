// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/historia"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/pintando"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # El historial, en el panel
//
// Lo que `PanelDeHistorial.tsx`: lo que se ha hecho en la foto, para volver a cualquier momento, y las
// capturas, que son ediciones guardadas con nombre. Los dos sirven también de partida al pincel de
// deshacer.

// Lo que mide una miniatura, y el lado de la foto con la que se hace, que luego se puede recortar.
const (
	anchoCuadro, altoCuadro = 48, 36
	ladoDeCuadro            = 256
)

// historialDelCatalogo son los rótulos de los cambios (`editor/catalogo-historial.ts`).
type historialDelCatalogo struct{ Cambios, Partes map[string]string }

// partida es a lo que vuelve el pincel de deshacer.
type partida struct {
	de     string // de qué momento o de qué captura es
	receta api.Receta
}

func deMomento(id int) string          { return "m" + strconv.Itoa(id) }
func deCaptura(c model.Captura) string { return "c" + strconv.FormatInt(c.Cuando, 10) }

// ---- Lo que se hace ----

// conTodo deja el historial así y repinta, si se puede.
func (t *taller) conTodo(como func(historia.Historial) historia.Historial) {
	if e := t.editor(); e != nil {
		t.a.ponerHistorial(e.con(como(e.todo)))
	}
}

func (t *taller) irA(id int) {
	t.conTodo(func(h historia.Historial) historia.Historial { return h.IrA(id) })
}

// fijar es aquello a lo que vuelve desde ahora el pincel de deshacer, con cualquier herramienta.
func (t *taller) fijar(cual partida) {
	t.ajustar(func() {
		t.a.ed.fijada = &cual
		for h, op := range t.pintura.op {
			t.pintura.op[h] = op.Con(map[string]float64{"antes": pintando.AntesFijada})
		}
	})
}

// fijarAhora lo deja en lo de ahora.
func (t *taller) fijarAhora() {
	e := t.a.ed
	e.fijada = &partida{deMomento(e.todo.Ahora()), e.receta}
}

func (t *taller) capturar() {
	a := t.a
	a.preguntarSiQuiere(a.v.Traduce("editor.snapshotAdd"), a.v.Traduce("editor.snapshotName"), a.v.Traduce("editor.save"), func(nombre string) {
		t.conTodo(func(h historia.Historial) historia.Historial {
			return h.ConCaptura(letreroLimpio(nombre), enEsteMomento())
		})
	})
}

func (t *taller) quitarCaptura(c model.Captura) {
	e, sigue := t.editor(), t.siSigue()
	if e == nil {
		return
	}
	habia := e.todo.Capturas
	t.conTodo(func(h historia.Historial) historia.Historial { return h.SinCaptura(c.Cuando) })
	t.a.avisarDeshacer(t.a.v.Traduce("editor.snapshotDeleted"), func() {
		if sigue() {
			t.conTodo(func(h historia.Historial) historia.Historial { h.Capturas = habia; return h })
		}
	})
}

// enUnaCapa pone la foto como en la captura encima de todo.
func (t *taller) enUnaCapa(c model.Captura, nombre string) {
	e := t.editor()
	if e == nil {
		return
	}
	capa := api.PasoReceta{
		Tipo: model.PasoAntes, Nombre: letreroLimpio(nombre), Params: map[string]float64{mandoOpacidad: 1}, Edicion: c.Pasos,
	}
	if model.Receta(conPaso(e.receta, capa)).Valida() != nil {
		t.ajustar(func() { e.aviso = t.a.v.Traduce("editor.snapshotTooBig") })
		return
	}
	e.aviso = ""
	t.poner(herramientaMover)
	t.estrenar(capa)
}

// enOtraFoto deja en la galería otra como esta, con la edición de la captura.
func (t *taller) enOtraFoto(c model.Captura) {
	e, a := t.editor(), t.a
	if e == nil || t.pasado.creando {
		return
	}
	galeria := a.galeriaDelEditor(e)
	t.pasado.creando, e.aviso = true, a.v.Traduce("editor.snapshotPhotoMaking")
	a.pintarEditor()
	a.enSesion(func(vida context.Context) {
		err := galeria.otraCon(vida, e.foto, recetaCon(c.Pasos))
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.deVueltaA(e, func() {
			t.pasado.creando, e.aviso = false, a.v.Traduce("editor.snapshotPhotoDone")
			if err != nil {
				e.aviso = a.porQueNoOtra(err)
			}
			a.pintarEditor()
		})
	})
}

// ---- Cómo se dice ----

// decirMomento es lo que pasó en uno, en unas palabras.
func decirMomento(v Vista, antes *historia.Momento, m historia.Momento) string {
	c := historia.QueCambio(antes, m)
	if c.Que == historia.Restaurar {
		return v.Traduce("editor.historySnapshot", i18n.Vars{"name": m.Captura})
	}
	if c.Paso.Tipo == "" {
		return v.Traduce(catalogo().Historial.Cambios[c.Que])
	}
	p := c.Paso
	nombre := nombreDeCapa(v, p)
	switch c.Que {
	case historia.Poner:
		return v.Traduce("editor.historyAdd", i18n.Vars{"name": nombre})
	case historia.Quitar:
		return v.Traduce("editor.removeNamed", i18n.Vars{"name": nombre})
	}
	if clave := rotuloDeParte(p, c.Parte); clave != "" {
		return nombre + " · " + v.Traduce(clave)
	}
	return nombre
}

// rotuloDeParte es el del mando que se movió. La cantidad de un ajuste ya la dice su nombre.
func rotuloDeParte(p api.PasoReceta, parte string) string {
	if parte == "" || parte == "valor" {
		return ""
	}
	mandos := catalogo().Mandos[p.Tipo]
	for i := range mandos {
		if m := &mandos[i]; m.P == parte || slices.Contains(m.Tres[:], parte) {
			return m.Rotulo
		}
	}
	return catalogo().Historial.Partes[parte]
}

// horaDe es cuándo fue, en milisegundos: si es de hoy, con la hora basta.
func horaDe(l i18n.Locale, cuando int64) string {
	if cuando == 0 {
		return ""
	}
	fue, hoy := time.UnixMilli(cuando).Local(), time.Now()
	if fue.YearDay() == hoy.YearDay() && fue.Year() == hoy.Year() {
		return i18n.FormatTime(l, fue)
	}
	return i18n.FormatDateTime(l, fue)
}

// ---- El panel ----

// loPasado es lo del panel mientras se edita.
type loPasado struct {
	listas  []listaDeEdiciones // las de ahora, para saber qué miniaturas se ven
	actual  fyne.CanvasObject
	vista   int // el momento que se dejó a la vista
	pinta   bool
	creando bool
}

// listaDeEdiciones son las filas de una, y la miniatura de cada una.
type listaDeEdiciones struct {
	caja    *fyne.Container
	cuadros []*cuadro
}

func (t *taller) panelDeHistorial(v Vista, d Editor) []fyne.CanvasObject {
	e, prefs := t.a.ed, &t.ayuda.vistaDeAyudas
	linea := e.todo.Linea()
	aqui := slices.IndexFunc(linea, func(m historia.Momento) bool { return m.ID == e.todo.Ahora() })
	t.pasado.listas, t.pasado.actual = nil, nil

	sitio := t.deslizador(v, d, "historial:momento", v.Traduce("editor.position"), escalaDe{
		limites: [2]float64{1, float64(max(2, len(linea)))}, paso: 1, neutro: float64(len(linea)), valor: float64(aqui + 1),
		texto: fmt.Sprintf("%d / %d", aqui+1, len(linea)),
	}, func(x float64) { t.irA(linea[min(int(math.Round(x)), len(linea))-1].ID) })
	opciones := []fyne.CanvasObject{opcionDelEditor(v.Traduce("editor.historyThumbs"), prefs.Momentos, d.apagado(), func() {
		t.conPrefs(func(p *vistaDeAyudas) { p.Momentos = !p.Momentos })
	})}
	if e.deFrente == nil && e.cifrada == nil {
		opciones = append(opciones, opcionDelEditor(v.Traduce("editor.historyKeep"), e.conHistoria, d.apagado(), func() {
			t.ajustar(func() { e.conHistoria = !e.conHistoria })
		}))
	}
	mandos := []fyne.CanvasObject{sitio, enFlujo(tema.Espacio(1), opciones...)}
	if e.conHistoria {
		mandos = append(mandos, pistaDelEditor(v, "editor.historyKeepHint"))
	}
	if e.deFrente == nil {
		mandos = append(mandos, t.capturas(v, d)...)
	}
	return append(mandos, t.momentos(v, d, linea, aqui))
}

func pistaDelEditor(v Vista, clave string) *ui.Parrafo {
	return ui.NuevoParrafo(v.Traduce(clave), tema.TextoXS, ui.Normal, "text-muted", v.Variante)
}

// momentos es la lista de lo hecho. Lo último va arriba: es a donde se vuelve casi siempre.
func (t *taller) momentos(v Vista, d Editor, linea []historia.Momento, aqui int) fyne.CanvasObject {
	e := t.a.ed
	futuros, filas := e.todo.Futuros(), make([]filaDeEdicion, 0, len(linea))
	for i, m := range slices.Backward(linea) {
		var antes *historia.Momento
		if i > 0 {
			antes = &linea[i-1]
		}
		f := filaDeEdicion{
			rotulo: decirMomento(v, antes, m), cuando: m.Cuando, receta: api.Receta(m.Receta), de: deMomento(m.ID),
			suya: i == aqui, deshecha: i > aqui, al: func() { t.irA(m.ID) },
		}
		if n := futuros[m.ID]; n > 0 {
			f.detras = botonDePanel(iconos.Intercambiar, v.Traduce("editor.historyFutures", i18n.Vars{"name": f.rotulo, "count": n}), d.apagado(), func() {
				t.conTodo(func(h historia.Historial) historia.Historial { return h.OtroFuturo(m.ID) })
			})
		}
		filas = append(filas, f)
	}
	return ui.PilaBloques(
		ui.Bloque{Obj: ParrafoEn(v.Traduce("editor.historyMoments"), tema.TextoSM, ui.Medio, "text", v.Variante), Margen: tema.Espacio(1)},
		ui.Bloque{Obj: t.lasEdiciones(v, d, filas)},
	)
}

func (t *taller) capturas(v Vista, d Editor) []fyne.CanvasObject {
	e := t.a.ed
	caben := e.todo.CabeCaptura()
	otra := ui.NuevoBoton(v.Traduce("editor.snapshotAdd"), t.capturar).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Camara, 0)
	otra.Inerte = d.apagado() || !caben
	bloques := []ui.Bloque{{
		Obj:    container.New(textoYBotones{}, textoTruncable(v, v.Traduce("editor.snapshots"), tema.TextoSM, ui.Medio, "text"), otra),
		Margen: tema.Espacio(1),
	}}
	switch {
	case !caben:
		bloques = append(bloques, bloqueLargo(pistaDelEditor(v, "editor.snapshotsFull"), tema.Espacio(1)))
	case e.cifrada != nil:
		bloques = append(bloques, bloqueLargo(pistaDelEditor(v, "editor.snapshotsLost"), tema.Espacio(1)))
	}
	filas := make([]filaDeEdicion, 0, len(e.todo.Capturas))
	for _, c := range e.todo.Capturas {
		nombre := cmp.Or(c.Nombre, horaDe(v.T.Locale(), c.Cuando))
		rotulo := v.Traduce("editor.snapshotOptions", i18n.Vars{"name": nombre})
		var menu *ui.BotonIcono
		menu = botonDePanel(iconos.Puntos, rotulo, d.apagado(), func() { mostrarMenu(rotulo, menu, t.menuDeCaptura(v, c, nombre)) })
		f := filaDeEdicion{
			rotulo: nombre, dice: v.Traduce("editor.snapshotRestore", i18n.Vars{"name": nombre}), receta: api.Receta(recetaCon(c.Pasos)), de: deCaptura(c),
			al: func() {
				t.conTodo(func(h historia.Historial) historia.Historial { return h.Restaurada(c, nombre, enEsteMomento()) })
			}, detras: menu,
		}
		if c.Nombre != "" {
			f.cuando = c.Cuando
		}
		filas = append(filas, f)
	}
	if len(filas) > 0 {
		bloques = append(bloques, ui.Bloque{Obj: t.lasEdiciones(v, d, filas)})
	}
	return []fyne.CanvasObject{ui.PilaBloques(bloques...)}
}

func (t *taller) menuDeCaptura(v Vista, c model.Captura, nombre string) []fyne.CanvasObject {
	foto := ui.NuevoElementoMenu(v.Traduce("editor.snapshotPhoto"), iconos.Imagen, func() { t.enOtraFoto(c) })
	foto.Inerte = t.pasado.creando
	quitar := ui.NuevoElementoMenu(v.Traduce("editor.layerDelete"), iconos.Papelera, func() { t.quitarCaptura(c) })
	quitar.Peligro = true
	return gruposConFilete(
		[]fyne.CanvasObject{ui.NuevoElementoMenu(v.Traduce("editor.snapshotLayer"), iconos.Capas, func() { t.enUnaCapa(c, nombre) }), foto},
		[]fyne.CanvasObject{quitar},
	)
}

// ---- Una fila ----

// filaDeEdicion es una a la que se puede volver.
type filaDeEdicion struct {
	rotulo string
	// dice es lo que hace pulsarla, si su nombre no lo dice.
	dice   string
	cuando int64
	receta api.Receta
	de     string
	// suya es que es donde se está, y deshecha, que va después.
	suya, deshecha bool
	al             func()
	detras         fyne.CanvasObject
}

func (t *taller) lasEdiciones(v Vista, d Editor, filas []filaDeEdicion) fyne.CanvasObject {
	objs, cuadros := make([]fyne.CanvasObject, len(filas)), make([]*cuadro, len(filas))
	for i := range filas {
		if objs[i], cuadros[i] = t.filaDe(v, d, &filas[i]); filas[i].suya {
			t.pasado.actual = objs[i]
		}
	}
	// De una vez: con Add, cada una recolocaría todas las de antes.
	l := listaDeEdiciones{container.New(layout.NewCustomPaddedVBoxLayout(0), objs...), cuadros}
	t.pasado.listas = append(t.pasado.listas, l)
	return container.New(ui.Margen{Izq: -tema.Espacio(2), Der: -tema.Espacio(2)}, l.caja) // `-mx-2`: lo escrito, a plomo
}

func (t *taller) filaDe(v Vista, d Editor, f *filaDeEdicion) (fyne.CanvasObject, *cuadro) {
	tinta, peso := "text", ui.Normal
	if f.deshecha {
		tinta = "text-muted"
	}
	if f.suya {
		peso = ui.Medio
	}
	escrito := container.New(layout.NewCustomPaddedVBoxLayout(0), textoTruncable(v, f.rotulo, tema.TextoSM, peso, tinta))
	dentro := container.New(layout.NewCustomPaddedLayout(0, 0, 0, 0), escrito)
	var suyo *cuadro
	if t.ayuda.Momentos {
		if cuando := horaDe(v.T.Locale(), f.cuando); cuando != "" {
			escrito.Add(textoTruncable(v, cuando, tema.TextoXS, ui.Normal, "text-muted"))
		}
		suyo = t.a.ed.cuadroDe(f.de, f.receta)
		dentro = container.New(conMiniatura{}, suyo.objeto(v), escrito)
	}
	boton := ui.NuevaFilaPulsable(cmp.Or(f.dice, f.rotulo), dentro, f.al)
	boton.AltoMinimo, boton.Inerte = tema.Espacio(8), d.apagado()

	puesta := t.a.ed.fijada != nil && t.a.ed.fijada.de == f.de
	pincel := NuevoBotonEditor("", func() { t.fijar(partida{f.de, f.receta}) })
	pincel.dePlano(v, iconos.Pincel)
	pincel.Nombre = v.Traduce("editor.historySource", i18n.Vars{"name": f.rotulo})
	pincel.LadoGlifo, pincel.Inerte = 14, d.apagado()
	if puesta {
		deReposo := pincel.Estilo
		pincel.Estilo = func(v tema.Variante, b *BotonEditor) (fondo, borde, tinta color.NRGBA) {
			_, borde, tinta = deReposo(v, b)
			return tema.Color("selected", v), borde, tinta
		}
	}
	pincel.MargenX = (ui.LadoIconoSM-pincel.LadoGlifo-pincel.Hueco)/2 - tema.Borde
	glifo := pincel.Glifo
	verse := func() {
		if puesta || ui.EsTactil() || boton.Encima() || boton.Enfocado() || pincel.Encima() || pincel.Enfocado() {
			glifo.Show()
		} else {
			glifo.Hide()
		}
	}
	boton.AlCambiarEstado(verse)
	pincel.AlCambiarEstado(verse)
	verse()

	detras := []fyne.CanvasObject{ui.NuevaPista(pincel.Nombre, pincel)}
	if f.detras != nil {
		detras = slices.Insert(detras, 0, f.detras)
	}
	fondo := canvas.NewRectangle(color.Transparent)
	if fondo.CornerRadius = tema.RadioMD; f.suya {
		fondo.FillColor = conAlfa(tema.Color("primary", v.Variante), 0.1)
	}
	return container.NewStack(fondo, container.NewBorder(nil, nil, nil, enMedio(detras...), boton)), suyo
}

// ---- Las miniaturas ----

// cuadro es la miniatura de una edición, y de qué receta es.
type cuadro struct {
	img    *canvas.Image
	receta api.Receta
	hecho  bool
}

// losCuadros son los de lo que se edita, hechos con la foto `de` en pequeño.
type losCuadros struct {
	de, menor *image.NRGBA
	por       map[string]*cuadro
}

// cuadroDe es el suyo. Un momento cambia mientras se arrastra el mando que lo hizo: con otra receta, es
// otro.
func (e *loEditado) cuadroDe(de string, r api.Receta) *cuadro {
	if e.cuadros.de != e.original || e.cuadros.por == nil {
		e.cuadros = losCuadros{de: e.original, por: map[string]*cuadro{}}
	}
	c := e.cuadros.por[de]
	if c == nil || !mismosPasos(c.receta.Pasos, r.Pasos) {
		c = &cuadro{receta: r}
		e.cuadros.por[de] = c
	}
	return c
}

// mismosPasos dice si son los mismos, y no unos iguales: una receta no cambia, se hace otra.
func mismosPasos(a, b []api.PasoReceta) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func (c *cuadro) objeto(v Vista) fyne.CanvasObject {
	if c.img == nil {
		c.img = &canvas.Image{FillMode: canvas.ImageFillContain}
	}
	fondo := canvas.NewRectangle(tema.Color("bg-subtle", v.Variante))
	fondo.CornerRadius = tema.RadioSM
	return container.New(fijo{ancho: anchoCuadro, alto: altoCuadro}, container.NewStack(fondo, c.img))
}

// conMiniatura es la miniatura con lo escrito al lado, en lo que queda.
type conMiniatura struct{}

func (conMiniatura) MinSize(objs []fyne.CanvasObject) fyne.Size {
	a, b := objs[0].MinSize(), objs[1].MinSize()
	return fyne.NewSize(a.Width+tema.Espacio(2)+b.Width, max(a.Height, b.Height))
}

func (conMiniatura) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	a, alto := objs[0].MinSize(), objs[1].MinSize().Height
	x := a.Width + tema.Espacio(2)
	objs[0].Move(fyne.NewPos(0, (t.Height-a.Height)/2))
	objs[0].Resize(a)
	objs[1].Move(fyne.NewPos(x, (t.Height-alto)/2))
	objs[1].Resize(fyne.NewSize(max(0, t.Width-x), alto))
}

// trasPintar deja a la vista el momento en el que se está, si no es el de antes, y hace las miniaturas
// que se vean.
func (t *taller) trasPintar() {
	if t.ayuda.panel != panelDeHistorial || t.panel == nil {
		t.pasado.vista = 0
		return
	}
	t.panel.OnScrolled = func(fyne.Position) { t.otroCuadro() }
	if aqui := t.a.ed.todo.Ahora(); aqui != t.pasado.vista && t.pasado.actual != nil {
		t.pasado.vista = aqui
		y, alto := t.enElPanel(t.pasado.actual), t.pasado.actual.Size().Height
		if sobra := y + alto - t.panel.Size().Height; y < 0 {
			t.panel.ScrollToOffset(t.panel.Offset.AddXY(0, y))
		} else if sobra > 0 {
			t.panel.ScrollToOffset(t.panel.Offset.AddXY(0, sobra))
		}
	}
	t.otroCuadro()
}

// enElPanel es a qué altura está de lo que se ve de él. Al avisar de que se ha desplazado, lo de dentro
// aún está donde estaba.
func (t *taller) enElPanel(o fyne.CanvasObject) float32 {
	donde := fyne.CurrentApp().Driver().AbsolutePositionForObject
	return donde(o).Y - donde(t.panel.Content).Y - t.panel.Offset.Y
}

// otroCuadro hace la primera miniatura que falte de las que se ven, fuera del hilo de la interfaz, y al
// acabar, la siguiente: de una en una, que puede haber cientos.
func (t *taller) otroCuadro() {
	e := t.a.ed
	if t.pasado.pinta || e == nil || e.original == nil || !t.ayuda.Momentos {
		return
	}
	c := t.sinCuadro()
	if c == nil {
		return
	}
	suyos := &e.cuadros
	if suyos.menor == nil {
		suyos.menor = enPequenyo(e.original, ladoDeCuadro)
	}
	t.pasado.pinta = true
	menor, medida, con := suyos.menor, e.origenDe(c.receta), render.Avance{Otras: render.OtrasDeEditar(e.otras.buscar)}
	t.a.enSesion(func(context.Context) {
		img := render.NRGBA(con.Capas(fuenteDe(menor, c.receta, render.Previa{Origen: medida, Lado: ladoDeCuadro}), model.Receta(c.receta), medida))
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		t.a.deVueltaA(e, func() {
			c.img.Image, c.hecho, t.pasado.pinta = img, true, false
			c.img.Refresh()
			t.otroCuadro()
		})
	})
}

// sinCuadro es el primero que se ve sin hacer.
func (t *taller) sinCuadro() *cuadro {
	if t.panel == nil {
		return nil
	}
	hasta := t.panel.Size().Height
	for _, l := range t.pasado.listas {
		y := t.enElPanel(l.caja)
		for i, o := range l.caja.Objects {
			c, de := l.cuadros[i], y+o.Position().Y
			if c != nil && !c.hecho && de < hasta && de+o.Size().Height > 0 {
				return c
			}
		}
	}
	return nil
}
