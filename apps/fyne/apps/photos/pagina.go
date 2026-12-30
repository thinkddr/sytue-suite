// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// ---- La navegación ----

// Seccion es un destino del carril, en el orden de Nav.tsx.
type Seccion uint8

// Las seis.
const (
	SecFotos Seccion = iota
	SecFavoritas
	SecAlbumes
	SecCompartidos
	SecRepetidas
	SecPapelera
)

// glifoRepetidas es `GlifoRepetidas` de Nav.tsx: dos marcos superpuestos, porque
// «repetidas» no puede llevar el mismo icono que «álbumes».
//
// Es un glifo PROPIO de esta app —no está en `Icon.tsx` ni en el catálogo compartido,
// igual que en la web—, así que vive aquí con su guardián
// (`TestElGlifoDeRepetidasEsElDeNavTsx`), que lo compara con el `.tsx` de verdad.
const glifoRepetidas = "M8 8h12v12H8zM4 16V4h12"

var clavesNav = [...]string{
	SecFotos: "nav.photos", SecFavoritas: "nav.favorites", SecAlbumes: "nav.albums",
	// Del catálogo COMÚN: «Compartido conmigo» es el mismo rótulo en Notepads.
	SecCompartidos: "sharedWithMe.title",
	SecRepetidas:   "nav.duplicates", SecPapelera: "nav.trash",
}

var iconosNav = [...]iconos.Icono{
	SecFotos: iconos.Imagen, SecFavoritas: iconos.Corazon, SecAlbumes: iconos.Album,
	SecCompartidos: iconos.Usuarios,
	SecRepetidas:   iconos.Ninguno, SecPapelera: iconos.Papelera,
}

// deslizable es `overflow-x-auto [scrollbar-width:none]`: la fila se desplaza de lado
// si no cabe, sin barra.
func deslizable(o fyne.CanvasObject) *fyne.Container {
	s := container.NewHScroll(o)
	return container.New(desliza{s}, container.NewThemeOverride(s, tema.SinBarras{}))
}

// desliza da a un desplazamiento lateral el mínimo de su CONTENIDO, para que quien lo
// reparte (una fila que se parte) sepa lo que mide de verdad, y lo deja encoger a lo que
// le den: el `min-w-0` de la nav.
type desliza struct{ s *container.Scroll }

func (d desliza) MinSize([]fyne.CanvasObject) fyne.Size { return d.s.Content.MinSize() }

func (desliza) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
}

// ---- El recuadro ----

// recuadro es un `<div class="border rounded-* p-*">` con tokens: la caja de borde de
// `ui` (regla 4: el borde no es un trazo) y el hijo con su relleno. Un borde vacío es
// «sin borde»; un fondo vacío es el de la página (`ui.FondoHoja`), porque la caja de
// `ui` pinta el borde DEBAJO del relleno y con un relleno transparente se vería entero.
func recuadro(v Vista, fondo, borde string, radio float32, m ui.Margen, hijo fyne.CanvasObject) *fyne.Container {
	if fondo == "" {
		fondo = ui.FondoHoja
	}
	var b color.NRGBA
	if borde != "" {
		b = tema.Color(borde, v.Variante)
	}
	return recuadroCon(tema.Color(fondo, v.Variante), b, radio, m, hijo)
}

// sobre compone `arriba` encima de `abajo` (opaco), que es lo que hace el navegador con
// un `bg-bg/70` sobre la sección de debajo. Sirve para dar a la caja de `ui` un relleno
// OPACO donde la web pone uno translúcido sobre un fondo conocido.
func sobre(arriba, abajo color.NRGBA) color.NRGBA { return tokens.SobreSRGB(arriba, abajo) }

// recuadroCon es recuadro con los colores ya calculados: los literales de la web
// (`bg-black/85`, `border-white/15`) y los tokens con otra opacidad.
func recuadroCon(fondo, borde color.NRGBA, radio float32, m ui.Margen, hijo fyne.CanvasObject) *fyne.Container {
	caja := ui.NuevaCaja(fondo, borde, radio)
	if borde.A != 0 {
		// `border p-3` es el borde MÁS el relleno (`box-sizing: border-box`): el hijo
		// empieza un píxel más adentro por cada lado que lleve borde.
		m.Izq, m.Der, m.Arr, m.Abj = m.Izq+tema.Borde, m.Der+tema.Borde, m.Arr+tema.Borde, m.Abj+tema.Borde
	}
	return ui.DentroDeCaja(caja, m, hijo)
}

// Envolver pone el fondo de la página y la caja de contenido de una vista, como el `main`
// del AppShell en la web.
func Envolver(v Vista, galeria bool, dentro *fyne.Container) *fyne.Container {
	margen := margenDePagina(v.Ventana, galeria)
	return envolverSobre(v, ui.FondoHoja, &marco{
		caja:   func(hoja float32) (x, ancho float32) { return margen, max(hoja-2*margen, 0) },
		arriba: MargenPaginaArriba, abajo: MargenPaginaAbajo,
		hoja: ui.AnchoHoja(ventanaDe(v), ui.AnchoMenu(false), 0),
	}, dentro)
}

// envolverPublica es la de `/p/{token}`: no lleva AppShell ni hoja, pinta el `bg-bg` del
// `<body>` y centra su caja.
func envolverPublica(v Vista, dentro *fyne.Container) *fyne.Container {
	return envolverSobre(v, "bg", &marco{
		caja: CajaPublica, arriba: MargenPaginaAbajo, abajo: MargenPaginaAbajo, hoja: ventanaDe(v),
	}, dentro)
}

// ventanaDe es la de la vista; sin ella (los guardianes que no la dicen), la de escritorio.
func ventanaDe(v Vista) float32 {
	if v.Ventana <= 0 {
		return ui.CorteXL
	}
	return v.Ventana
}

func envolverSobre(v Vista, token string, m *marco, dentro *fyne.Container) *fyne.Container {
	m.dentro = dentro
	return container.New(m, canvas.NewRectangle(tema.Color(token, v.Variante)), dentro)
}

// marco coloca la caja de contenido con su relleno de arriba y de abajo.
//
// Su alto depende del ancho —cuántas columnas caben—, y `MinSize` no lo recibe: por eso
// recuerda el de la última vez que se colocó, que es el de la hoja. Quien lo mete en
// un desplazamiento vuelve a refrescarlo cuando la ventana cambia (ver `raizLayout`).
type marco struct {
	caja          func(hoja float32) (x, ancho float32)
	arriba, abajo float32
	dentro        *fyne.Container
	hoja          float32
}

var _ fyne.Layout = (*marco)(nil)

func (m *marco) altoDentro(ancho float32) float32 { return ui.AltoA(m.dentro, ancho) }

func (m *marco) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) < 2 {
		return fyne.NewSize(0, 0)
	}
	_, ancho := m.caja(m.hoja)
	return fyne.NewSize(0, m.altoDentro(ancho)+m.arriba+m.abajo)
}

func (m *marco) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) < 2 {
		return
	}
	m.hoja = t.Width
	objs[0].Resize(t)
	x, ancho := m.caja(t.Width)
	objs[1].Move(fyne.NewPos(x, m.arriba))
	objs[1].Resize(fyne.NewSize(ancho, m.altoDentro(ancho)))
}

// ---- La fila que se desplaza de lado ----

// filaDeLado es `max-md:flex-nowrap max-md:overflow-x-auto` con el MASCARA_SCROLL_X de
// la web: los últimos 24 px se funden con `fondo` mientras queda algo por la derecha.
func filaDeLado(fila fyne.CanvasObject, fondo string, v tema.Variante, afuera func() fyne.Scrollable) fyne.CanvasObject {
	c := tema.Color(fondo, v)
	lado := ui.NuevoDesplazaLado(fila, 0, afuera)
	mascara := canvas.NewHorizontalGradient(conAlfa(c, 0), c)
	l := &filaDeLadoLayout{lado: lado, mascara: mascara}
	caja := container.New(l, lado, mascara)
	lado.AlDesplazar = func() { l.Layout(caja.Objects, caja.Size()) }
	return caja
}

// AnchoMascaraLado es el `calc(100%-24px)` de MASCARA_SCROLL_X.
const AnchoMascaraLado float32 = 24

type filaDeLadoLayout struct {
	lado    *ui.DesplazaLado
	mascara *canvas.LinearGradient
}

func (l *filaDeLadoLayout) MinSize([]fyne.CanvasObject) fyne.Size { return l.lado.MinSize() }

func (l *filaDeLadoLayout) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	l.lado.Move(fyne.NewPos(0, 0))
	l.lado.Resize(t)
	// `barraSeleccion.queda`: hay más a la derecha de lo que se ve.
	queda := l.lado.AnchoContenido()-l.lado.X() > t.Width+0.5
	l.mascara.Hidden = !queda
	l.mascara.Move(fyne.NewPos(t.Width-AnchoMascaraLado, 0))
	l.mascara.Resize(fyne.NewSize(AnchoMascaraLado, t.Height))
	l.mascara.Refresh()
}
