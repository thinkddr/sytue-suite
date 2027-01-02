// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # «Etiquetas» (`LabelsModal.tsx`)
//
// El gestor de etiquetas: qué es una etiqueta, las tuyas —renombrar al salir del campo,
// recolorear con un clic, borrar con confirmación en la propia fila— y una nueva, con
// su nombre (sin repetir) y su color. Todo optimista, con aviso si el servidor dice que
// no, y el lateral se refresca con cada cambio.

// GestorEtiquetas es lo que el diálogo le pide al servidor. Lo cumple *api.Mail.
type GestorEtiquetas interface {
	CreateLabel(ctx context.Context, nombre, color string) (api.MailLabel, error)
	UpdateLabel(ctx context.Context, id, nombre, color string) error
	DeleteLabel(ctx context.Context, id string) error
}

var _ GestorEtiquetas = (*api.Mail)(nil)

// ColoresEtiqueta son los tokens de `LABEL_COLOR_TOKENS`, en su orden: los ids de la
// paleta de colores de usuario de la suite.
var ColoresEtiqueta = func() []string {
	out := make([]string, 0, len(tokens.PaletaDeUsuario))
	for _, c := range tokens.PaletaDeUsuario {
		out = append(out, c.ID)
	}
	return out
}()

// colorNuevaEtiqueta es el de una etiqueta nueva: el gris, como con la paleta de antes.
const colorNuevaEtiqueta = "slate"

// Las medidas de la hoja: la muestra es `h-6 w-6 rounded-full border-2` con el tic de
// 14 en la elegida y `gap-1.5`; la fila de la lista, `flex items-center gap-3 px-3
// py-2.5` con el punto de `h-3 w-3`.
const (
	ladoMuestraEtiqueta float32 = 6 * 0.25 * tema.Rem
	huecoMuestras       float32 = 1.5 * 0.25 * tema.Rem
	puntoFilaEtiqueta   float32 = 3 * 0.25 * tema.Rem
	margenXFilaEtiqueta float32 = 3 * 0.25 * tema.Rem
	margenYFilaEtiqueta float32 = 2.5 * 0.25 * tema.Rem
	huecoFilaEtiqueta   float32 = 3 * 0.25 * tema.Rem
	huecoSeccionesEtiq  float32 = 6 * 0.25 * tema.Rem
	huecoDentroSeccion  float32 = 3 * 0.25 * tema.Rem
	aireSeccionNueva    float32 = 5 * 0.25 * tema.Rem
)

// muestraEtiqueta es un color del selector: redonda, con el borde de 2 en `text` si es
// la elegida y el tic blanco de 14 dentro.
type muestraEtiqueta struct {
	ui.Pulsable
	token   string
	Elegida bool
}

func nuevaMuestraEtiqueta(token, nombre string, alPulsar func()) *muestraEtiqueta {
	m := &muestraEtiqueta{token: token}
	m.Nombre, m.AlPulsar = nombre, alPulsar
	m.ExtendBaseWidget(m)
	return m
}

// celdaMuestraEtiqueta es la caja de una muestra: el punto de 24 y, con el dedo, el hueco
// repartido entre los blancos, que se tocan sin separar los puntos (la web: el
// `pointer-coarse:after:-inset-0.75`), 30 de paso.
func celdaMuestraEtiqueta() float32 {
	if ui.EsTactil() {
		return ladoMuestraEtiqueta + huecoMuestras
	}
	return ladoMuestraEtiqueta
}

func huecoMuestrasEtiqueta() float32 {
	if ui.EsTactil() {
		return 0
	}
	return huecoMuestras
}

func (m *muestraEtiqueta) MinSize() fyne.Size {
	return fyne.NewSize(celdaMuestraEtiqueta(), celdaMuestraEtiqueta())
}

func (m *muestraEtiqueta) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &muestraRenderer{
		m:      m,
		aro:    ui.NuevoAroCon("focus-ring", ladoMuestraEtiqueta/2, ui.ConHueco, v),
		fuera:  canvas.NewCircle(color.NRGBA{}),
		dentro: canvas.NewCircle(ColorEtiqueta(m.token, v)),
		tic:    iconos.TrazoConTinta(iconos.Tic, 14, tema.Color("neutral-0", v)),
	}
	r.objetos = append(r.aro.Objetos(), r.fuera, r.dentro, r.tic.Objeto())
	r.Refresh()
	return r
}

type muestraRenderer struct {
	m             *muestraEtiqueta
	aro           *ui.Aro
	fuera, dentro *canvas.Circle
	tic           *iconos.Dibujo
	objetos       []fyne.CanvasObject
}

func (r *muestraRenderer) MinSize() fyne.Size           { return r.m.MinSize() }
func (r *muestraRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *muestraRenderer) Destroy()                     {}
func (r *muestraRenderer) Layout(celda fyne.Size) {
	// El punto es de 24 en el centro de su celda (30 con el dedo).
	o := fyne.NewPos((celda.Width-ladoMuestraEtiqueta)/2, (celda.Height-ladoMuestraEtiqueta)/2)
	t := fyne.NewSize(ladoMuestraEtiqueta, ladoMuestraEtiqueta)
	r.aro.ColocarEn(o, t)
	r.fuera.Move(o)
	r.fuera.Resize(t)
	// `border-2`: el color va por dentro de los dos píxeles del borde.
	r.dentro.Move(o.AddXY(2, 2))
	r.dentro.Resize(fyne.NewSize(t.Width-4, t.Height-4))
	r.tic.Colocar(o.X+(t.Width-14)/2, o.Y+(t.Height-14)/2, 14)
}

func (r *muestraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	c := ColorEtiqueta(r.m.token, v)
	r.fuera.FillColor = c // `border-transparent` deja ver el fondo del botón, que es el color
	if r.m.Elegida {
		r.fuera.FillColor = tema.Color("text", v)
	}
	r.dentro.FillColor = c
	r.tic.Ver(r.m.Elegida)
	r.aro.Pintar(v)
	r.aro.Ver(r.m.Enfocado())
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// selectorColor es `ColorPicker`: una muestra por tono, con su nombre del catálogo común.
func selectorColor(t *i18n.Translator, elegido string, alElegir func(string)) *fyne.Container {
	objs := make([]fyne.CanvasObject, 0, len(ColoresEtiqueta))
	for _, token := range ColoresEtiqueta {
		m := nuevaMuestraEtiqueta(token, t.T("userColor."+token, nil), func() { alElegir(token) })
		m.Elegida = token == elegido
		objs = append(objs, m)
	}
	return container.New(ui.Flujo{Hueco: huecoMuestrasEtiqueta()}, objs...)
}

// elegirMuestra marca el color elegido en un selector que ya está en pantalla.
func elegirMuestra(selector *fyne.Container, elegido string) {
	for _, o := range selector.Objects {
		if m, es := o.(*muestraEtiqueta); es && m.Elegida != (m.token == elegido) {
			m.Elegida = !m.Elegida
			m.Refresh()
		}
	}
}

// ---- El diálogo ----

// gestorEtiquetas es el estado del diálogo abierto.
type gestorEtiquetas struct {
	b        *Buzon
	d        *ui.Dialogo
	caja     *fyne.Container
	ancho    float32
	lista    []api.MailLabel
	estado   Estado
	borrando string
	nombre   *ui.Entrada
	color    string
	creando  bool
	// filas son los controles de cada etiqueta; colores y anadir, los de la nueva.
	filas   map[string]*filaEtiquetas
	colores *fyne.Container
	anadir  *ui.Boton
}

// filaEtiquetas es una fila con su selector de color.
type filaEtiquetas struct {
	*filaEditable
	colores *fyne.Container
}

// maxNombreEtiqueta es el `maxLength` del nombre.
const maxNombreEtiqueta = 128

// verEtiquetas abre «Etiquetas».
func (b *Buzon) verEtiquetas() { b.abrirEtiquetas() }

// crearEtiqueta es «Crear una etiqueta»: el mismo diálogo, con el cursor en el nombre.
func (b *Buzon) crearEtiqueta() {
	if g := b.abrirEtiquetas(); g != nil {
		b.P.CerrarCajon()
		b.P.Lienzo().Focus(g.nombre)
	}
}

func (b *Buzon) abrirEtiquetas() *gestorEtiquetas {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return nil
	}
	t := b.P.T
	g := &gestorEtiquetas{b: b, ancho: AnchoCuerpoDialogo(ui.DialogoLG, lienzo.Size().Width), color: colorNuevaEtiqueta}
	g.nombre = ui.NuevaEntrada(t.T("labels.namePlaceholder", nil))
	g.nombre.Ancho = g.ancho
	conTope(g.nombre, maxNombreEtiqueta, func(string) { g.pintar() })
	g.nombre.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyReturn || k.Name == fyne.KeyEnter {
			g.crear()
			return true
		}
		return false
	}
	g.caja = container.New(ui.Columna{Hueco: huecoSeccionesEtiq})
	cerrar := ui.NuevoBoton(t.T("common.close", nil), nil).Con(ui.Secundario, ui.TallaMD)
	g.d = ui.NuevoDialogo(t.T("labels.title", nil), g.caja).Con(ui.DialogoLG, cerrar)
	cerrar.AlPulsar = g.d.Cerrar
	g.d.RotuloCerrar = t.T("ui.close", nil)
	g.d.Mostrar(lienzo)
	g.cargar()
	return g
}

func (g *gestorEtiquetas) cargar() {
	g.estado = Cargando
	g.pintar()
	pedir(g.b, g.b.S.Labels, func(xs []api.MailLabel, err error) {
		if err != nil {
			g.estado = Error
		} else {
			g.lista, g.estado = xs, Listo
		}
		g.pintar()
	})
}

// cambiado es `onChanged`: el lateral cuenta las etiquetas de nuevo.
func (g *gestorEtiquetas) cambiado() { g.b.cargarEtiquetas() }

// duplicada dice si el nombre escrito ya lo tiene otra etiqueta (sin mayúsculas).
func (g *gestorEtiquetas) duplicada() bool {
	n := strings.TrimSpace(g.nombre.Texto())
	for _, l := range g.lista {
		if n != "" && strings.EqualFold(l.Name, n) {
			return true
		}
	}
	return false
}

// seccion es `SettingsSection plain`: el título en `sytue-h4`, la descripción en
// `text-sm text-muted leading-relaxed` y el contenido a `gap-3`.
func seccion(titulo, descripcion string, ancho float32, dentro ...fyne.CanvasObject) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var cabeza fyne.CanvasObject = ui.NuevoRotulo(titulo, tema.TextoLG, ui.SemiNegrita, "text")
	// Sin descripción, el título solo (el `description` opcional de `SettingsSection`).
	if descripcion != "" {
		cabeza = container.New(ui.Columna{Hueco: tema.Espacio(1)}, cabeza,
			ui.NuevoParrafo(descripcion, tema.Escalon{Tam: tema.TextoSM.Tam, Linea: 1.625 * tema.TextoSM.Tam}, ui.Normal, "text-muted", v).A(ancho))
	}
	return container.New(ui.Columna{Hueco: huecoDentroSeccion}, append([]fyne.CanvasObject{cabeza}, dentro...)...)
}

// pintar rehace el cuerpo con el estado de ahora.
func (g *gestorEtiquetas) pintar() {
	t := g.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ayuda := ui.NuevaAyudaEnLinea(t.T("labels.whatBody", nil)).ConTono(ui.AyudaInfo).ConTitulo(t.T("labels.whatTitle", nil))

	var tuyas fyne.CanvasObject
	switch {
	case g.estado == Cargando:
		rueda := ui.NuevaRueda(16, "text-subtle", v)
		rueda.Rotulo = t.T("labels.loading", nil)
		tuyas = container.New(ui.Margen{Arr: tema.Espacio(4), Abj: tema.Espacio(4)},
			container.New(extremosIzq{hueco: tema.Espacio(2)}, rueda,
				ui.NuevoRotulo(t.T("common.loading", nil), tema.TextoSM, ui.Normal, "text-subtle")))
	case g.estado == Error:
		tuyas = errorConReintento(t.T("labels.loadError", nil), t.T("common.retry", nil), g.cargar, tema.Espacio(2), g.ancho, v)
	case len(g.lista) == 0:
		vacio := ui.NuevoVacio(t.T("labels.emptyTitle", nil), t.T("labels.emptyDescription", nil))
		vacio.Ilustracion = iconos.Trazo(iconos.Cubo, 32, "text-subtle", v).Objeto()
		vacio.Accion = ui.NuevoBoton(t.T("labels.emptyAction", nil), func() {
			if c := g.b.P.Lienzo(); c != nil {
				c.Focus(g.nombre)
			}
		}).Con(ui.Secundario, ui.TallaMD)
		tuyas = vacio
	default:
		filas := make([]fyne.CanvasObject, 0, len(g.lista))
		for _, l := range g.lista {
			filas = append(filas, g.fila(l))
		}
		tuyas = enCajaConFiletes(filas)
	}

	dup := g.duplicada()
	pista := t.T("labels.nameHint", nil)
	err := ""
	if dup {
		err, pista = t.T("labels.nameDuplicate", nil), ""
	}
	g.nombre.Invalida = dup
	g.nombre.Refresh()
	if g.anadir == nil {
		g.anadir = ui.NuevoBoton(t.T("labels.addLabel", nil), g.crear)
		g.anadir.Icono = iconos.Mas
		g.colores = selectorColor(t, g.color, func(c string) { g.color = c; elegirMuestra(g.colores, c) })
	}
	g.anadir.Cargando = g.creando
	g.anadir.Inerte = strings.TrimSpace(g.nombre.Texto()) == "" || dup
	nueva := seccion(t.T("labels.newTitle", nil), t.T("labels.newDescription", nil), g.ancho,
		ui.GrupoCampo(t.T("common.name", nil), false, g.nombre, pista, err),
		ui.GrupoCampo(t.T("labels.colour", nil), false, g.colores, t.T("labels.colourHint", nil), ""),
		container.New(&extremos{}, canvas.NewRectangle(color.NRGBA{}), g.anadir))

	rehacer(g.caja, ayuda,
		seccion(t.T("labels.yoursTitle", nil), t.T("labels.yoursDescription", nil), g.ancho, tuyas),
		container.New(ui.Columna{Hueco: aireSeccionNueva}, canvasFilete(v), nueva))
	if g.d != nil {
		g.d.Recolocar() // el diálogo se vuelve a medir con su contenido nuevo
	}
}

// etiqueta es la de ese id como está ahora: su fila vive más que cada versión de ella.
func (g *gestorEtiquetas) etiqueta(id string) (api.MailLabel, bool) {
	i := slices.IndexFunc(g.lista, func(l api.MailLabel) bool { return l.ID == id })
	if i < 0 {
		return api.MailLabel{}, false
	}
	return g.lista[i], true
}

func (g *gestorEtiquetas) nuevaFila(id string) *filaEtiquetas {
	con := func(f func(api.MailLabel)) {
		if l, hay := g.etiqueta(id); hay {
			f(l)
		}
	}
	f := &filaEtiquetas{}
	f.filaEditable = g.b.nuevaFilaEditable(maxNombreEtiqueta,
		func(escrito string) { con(func(l api.MailLabel) { g.renombrar(l, escrito) }) },
		func() { g.preguntar(id); g.b.enfocar(f.si) },
		func() { g.b.soltarFoco(); con(g.borrar) },
		func() { g.preguntar(""); g.b.enfocar(f.quitar) })
	f.quitar.SoloIcono, f.quitar.Icono, f.quitar.TamIcono = true, iconos.Cerrar, 16
	f.colores = selectorColor(g.b.P.T, "", func(c string) { con(func(l api.MailLabel) { g.guardar(l, l.Name, c) }) })
	return f
}

// preguntar abre el «¿Borrar?» de una fila, o lo cierra sin id.
func (g *gestorEtiquetas) preguntar(id string) { g.borrando = id; g.pintar() }

// fila es `LabelRow`: el punto, el nombre editable, el color y borrar (que pregunta en
// la propia fila).
func (g *gestorEtiquetas) fila(l api.MailLabel) fyne.CanvasObject {
	t := g.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	punto := canvas.NewCircle(ColorEtiqueta(l.Color, v))
	punto.Resize(fyne.NewSize(puntoFilaEtiqueta, puntoFilaEtiqueta))
	marco := container.NewWithoutLayout(punto)
	marco.Resize(punto.Size())
	f := g.filas[l.ID]
	if f == nil {
		if g.filas == nil {
			g.filas = map[string]*filaEtiquetas{}
		}
		f = g.nuevaFila(l.ID)
		g.filas[l.ID] = f
	}
	de := i18n.Vars{"label": l.Name}
	f.poner(l.Name, t.T("labels.rowName", de), t.T("labels.deleteLabel", de))
	elegirMuestra(f.colores, l.Color)
	fin := f.fin(t, g.borrando == l.ID, "labels.confirmDelete")
	tel := enTelefono(g.b)
	return container.New(ui.Margen{Izq: margenXFilaEtiqueta, Der: margenXFilaEtiqueta, Arr: margenYFilaEtiqueta, Abj: margenYFilaEtiqueta},
		container.New(&filaEtiqueta{lado: puntoFilaEtiqueta, coloresAbajo: tel, finAbajo: tel && g.borrando == l.ID, ancho: g.ancho - 2*margenXFilaEtiqueta}, marco, f.nombre, f.colores, fin))
}

// filaEtiqueta reparte `flex items-center gap-3`: el punto, el nombre `flex-1`, el
// selector y el final, centrados en vertical.
//
// La usa también la fila de «Carpetas», que es la misma con el glifo de 16 en vez del
// punto y el recuento en vez del selector: `lado` es el ancho de lo primero.
//
// En el teléfono (`max-md:flex-wrap`) se parte: `coloresAbajo` lleva el selector a su
// propia línea, debajo del nombre y con su sangría (`max-md:order-last basis-full
// pl-6`), y `finAbajo` la confirmación de borrar (`max-md:basis-full justify-end`). En
// una línea, el nombre se quedaba en 26 px y desaparecía.
type filaEtiqueta struct {
	lado                   float32
	coloresAbajo, finAbajo bool
	// ancho es el de la fila en el diálogo, para el mínimo con los colores abajo (el
	// flujo se parte según el ancho y `MinSize` no lo recibe).
	ancho float32
}

// partes son los altos de la línea de arriba, la de la confirmación y la de los colores.
func (f filaEtiqueta) partes(objs []fyne.CanvasObject, ancho float32) (arriba, medio, abajo float32) {
	nombre, colores, fin := objs[1], objs[2], objs[3]
	arriba = nombre.MinSize().Height
	if !f.finAbajo {
		arriba = max(arriba, fin.MinSize().Height)
	} else {
		medio = fin.MinSize().Height
	}
	if f.coloresAbajo {
		abajo = ui.AltoA(colores, max(ancho-f.lado-huecoFilaEtiqueta, 0))
	} else {
		arriba = max(arriba, colores.MinSize().Height)
	}
	return arriba, medio, abajo
}

func (f filaEtiqueta) alto(objs []fyne.CanvasObject, ancho float32) float32 {
	a, m, b := f.partes(objs, ancho)
	h := a
	for _, x := range []float32{m, b} {
		if x > 0 {
			h += huecoFilaEtiqueta + x
		}
	}
	return h
}

// AltoCon: con los colores abajo, el alto depende del ancho (el flujo se parte).
func (f filaEtiqueta) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return f.alto(objs, ancho)
}

func (f filaEtiqueta) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if f.coloresAbajo || f.finAbajo {
		return fyne.NewSize(0, f.alto(objs, f.ancho))
	}
	h := float32(0)
	for _, o := range objs[1:] {
		h = max(h, o.MinSize().Height)
	}
	return fyne.NewSize(0, h)
}

func (f filaEtiqueta) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if f.coloresAbajo || f.finAbajo {
		f.partida(objs, t)
		return
	}
	punto, nombre, colores, fin := objs[0], objs[1], objs[2], objs[3]
	centro := func(h float32) float32 { return (t.Height - h) / 2 }
	punto.Move(fyne.NewPos(0, centro(f.lado)))
	punto.Resize(fyne.NewSize(f.lado, f.lado))
	mf := fin.MinSize()
	fin.Move(fyne.NewPos(t.Width-mf.Width, centro(mf.Height)))
	fin.Resize(mf)
	mc := colores.MinSize()
	cx := t.Width - mf.Width - huecoFilaEtiqueta - mc.Width
	colores.Move(fyne.NewPos(cx, centro(mc.Height)))
	colores.Resize(mc)
	x := f.lado + huecoFilaEtiqueta
	hn := nombre.MinSize().Height
	nombre.Move(fyne.NewPos(x, centro(hn)))
	nombre.Resize(fyne.NewSize(max(cx-huecoFilaEtiqueta-x, 0), hn))
}

// enTelefono es el `max-md:` de la web: el lienzo por debajo de 768.
func enTelefono(b *Buzon) bool {
	l := b.P.Lienzo()
	return l != nil && l.Size().Width > 0 && l.Size().Width < ui.Estrecho
}

// partida es la fila del teléfono: punto, nombre y (si cabe) borrar o el recuento
// arriba; la confirmación y los colores, cada uno en su línea.
func (f filaEtiqueta) partida(objs []fyne.CanvasObject, t fyne.Size) {
	punto, nombre, colores, fin := objs[0], objs[1], objs[2], objs[3]
	arriba, medio, abajo := f.partes(objs, t.Width)
	centro := func(h float32) float32 { return (arriba - h) / 2 }
	punto.Move(fyne.NewPos(0, centro(f.lado)))
	punto.Resize(fyne.NewSize(f.lado, f.lado))
	derecha := t.Width
	if !f.finAbajo {
		mf := fin.MinSize()
		fin.Move(fyne.NewPos(t.Width-mf.Width, centro(mf.Height)))
		fin.Resize(mf)
		derecha -= mf.Width + huecoFilaEtiqueta
	}
	if !f.coloresAbajo {
		mc := colores.MinSize()
		colores.Move(fyne.NewPos(derecha-mc.Width, centro(mc.Height)))
		colores.Resize(mc)
		derecha -= mc.Width + huecoFilaEtiqueta
	}
	x := f.lado + huecoFilaEtiqueta
	hn := nombre.MinSize().Height
	nombre.Move(fyne.NewPos(x, centro(hn)))
	nombre.Resize(fyne.NewSize(max(derecha-x, 0), hn))
	y := arriba
	if f.finAbajo {
		y += huecoFilaEtiqueta
		mf := fin.MinSize()
		fin.Move(fyne.NewPos(t.Width-mf.Width, y))
		fin.Resize(mf)
		y += medio
	}
	if f.coloresAbajo {
		y += huecoFilaEtiqueta
		colores.Move(fyne.NewPos(x, y))
		colores.Resize(fyne.NewSize(max(t.Width-x, 0), abajo))
	}
}

func (g *gestorEtiquetas) crear() {
	nombre := strings.TrimSpace(g.nombre.Texto())
	if nombre == "" || g.duplicada() || g.creando {
		return
	}
	g.creando = true
	g.pintar()
	tono := g.color
	pedir(g.b, func(ctx context.Context) (api.MailLabel, error) {
		return g.b.S.CreateLabel(ctx, nombre, tono)
	}, func(_ api.MailLabel, err error) {
		g.creando = false
		if err != nil {
			g.pintar()
			g.b.avisarFallo(err, "labels.createFailed", nil)
			return
		}
		g.nombre.PonerTexto("")
		g.cambiado()
		g.b.avisar(ui.AvisoExito, "labels.created", nil)
		g.cargar()
	})
}

// renombrar es `commitName`: vacío o igual, vuelve a lo que había.
func (g *gestorEtiquetas) renombrar(l api.MailLabel, nombre string) {
	if nombre == "" || nombre == l.Name {
		if f := g.filas[l.ID]; f != nil {
			f.restaurar()
		}
		return
	}
	g.guardar(l, nombre, l.Color)
}

// guardar manda nombre y color JUNTOS: el servicio sustituye, y mandar uno borraría el
// otro. Optimista, y de vuelta si falla.
func (g *gestorEtiquetas) guardar(l api.MailLabel, nombre, tono string) {
	antes := append([]api.MailLabel(nil), g.lista...)
	for i := range g.lista {
		if g.lista[i].ID == l.ID {
			g.lista[i].Name, g.lista[i].Color = nombre, tono
		}
	}
	g.pintar()
	pedir(g.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, g.b.S.UpdateLabel(ctx, l.ID, nombre, tono)
	}, func(_ struct{}, err error) {
		if err != nil {
			g.lista = antes
			g.pintar()
			g.b.avisarFallo(err, "labels.saveFailed", nil)
			return
		}
		g.cambiado()
	})
}

func (g *gestorEtiquetas) borrar(l api.MailLabel) {
	antes := append([]api.MailLabel(nil), g.lista...)
	g.borrando = ""
	for i := range g.lista {
		if g.lista[i].ID == l.ID {
			g.lista = append(g.lista[:i:i], g.lista[i+1:]...)
			break
		}
	}
	g.pintar()
	pedir(g.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, g.b.S.DeleteLabel(ctx, l.ID)
	}, func(_ struct{}, err error) {
		if err != nil {
			g.lista = antes
			g.pintar()
			g.b.avisarFallo(err, "labels.deleteFailed", nil)
			return
		}
		g.cambiado()
	})
}
