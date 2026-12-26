// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/BarraMovil.tsx

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// BarraMovil es la barra que AppShell.tsx pone bajo la topbar por debajo de 768: la
// ÚNICA vía de abrir el menú —y de volver del detalle a la lista— en un teléfono. Va en
// `Armazon.BarraMovil`, que ya la coloca y la esconde en ancho.
//
//	barra  `flex h-11 items-center gap-1.5 border-b bg-surface px-4`       hoja
//	botón  `ghost sm iconOnly` con el `menu` de 18, o el `chevronLeft` de  hoja
//	       18 si hay detalle abierto que cerrar
//	título `text-sm font-semibold text-text truncate`; con lista, SOLO en   hoja
//	       el detalle (con la lista a la vista, la lista trae el suyo y se leía
//	       dos veces). Sin lista, siempre.
//	       Sin menú y sin detalle que cerrar, no hay botón.
//
// Y lo que el mes del teléfono de Calendar le pide (`mobileBarCenter`,
// `mobileBarActions` y `mobileNavNotice` de AppShell):
//
//	TituloCentrado  el título en `text-md font-semibold`, centrado en el ancho ENTERO
//	                de la barra y no en el hueco que dejan los botones: no baila según
//	                cuántas acciones haya a cada lado
//	Acciones        a la derecha (`ml-auto flex items-center gap-1`), con el borde en
//	                el canalón `px-4` y la misma corrección táctil que la hamburguesa
//	Aviso           el nombre del ☰ cerrado y un punto de 8 en la esquina del ICONO
//	                (el color de señal: `sidebar-indicator` sobre el marco de color,
//	                `indicator` sobre la superficie de Carril)
//
// Sin ninguno de los tres, la barra es la de siempre.
// Los `px-4` son el mismo canalón que la topbar, para que la hamburguesa caiga en la
// vertical de la marca de arriba.
type BarraMovil struct {
	widget.BaseWidget

	// Titulo se enseña siempre sin lista (`ConLista`) y, con lista, solo con EnDetalle.
	Titulo string
	// ConLista es que el armazón tiene panel de lista: lo pone `Armazon`.
	ConLista bool
	// EnDetalle cambia el menú por «volver a la lista».
	EnDetalle bool
	// CajonAbierto cambia el nombre accesible del botón de menú.
	CajonAbierto bool
	// Los tres nombres accesibles, YA traducidos: `ui.openNav`, `ui.closeNav` y
	// `ui.backToList`.
	RotuloAbrir, RotuloCerrar, RotuloVolver string
	AlMenu, AlVolver                        func()
	// TituloCentrado pinta el título en `text-md font-semibold` centrado en el ancho de
	// la barra (`mobileBarCenter`) o, si así no cabe, lo más cerca del centro dentro del
	// hueco entre el ☰ y las acciones; si ni ahí cabe, en `text-sm` antes de truncar.
	TituloCentrado bool
	// Acciones van a la derecha, cada una con su MinSize (`mobileBarActions`). Las que
	// son botones de icono (`NuevoBotonBarraMovil`, o un widget que lo embebe) toman los
	// tonos de la barra, como la hamburguesa.
	Acciones []fyne.CanvasObject
	// Aviso es el nombre accesible, ya traducido, del botón de menú cerrado cuando hay
	// algo pendiente en el cajón, y pinta su punto (`mobileNavNotice`). Vacío: ni punto
	// ni cambio de nombre.
	Aviso string
	// Respaldo, ya traducido, sustituye al nombre de marca del producto en la barra
	// única cuando no hay título que enseñar. Fuera de la barra única no se pinta sobre
	// una lista, donde AppShell.tsx deja la barra móvil sin título.
	Respaldo string
	// AlTitulo convierte el título no centrado en el botón disparador del menú de la
	// vista —el nombre de canal con chevron de 14 px en Rooms (ChatApp.tsx)—.
	AlTitulo func()
	// RotuloTitulo es el nombre accesible del botón del título cuando difiere de Titulo
	// (p. ej. `channel.menuAria` en Rooms). Vacío usa el título visible.
	RotuloTitulo string
	// EstiloCircular pinta la barra móvil minimalista de 56 dp sobre `surface` sin filete,
	// con el botón izquierdo dentro de un círculo elevado y título de 19 px (estilos
	// modernized). Falso: la barra de 44 de siempre.
	EstiloCircular bool
	// TituloEnLista muestra `Titulo` también cuando `ConLista && !EnDetalle`.
	TituloEnLista bool
	// GlifoMenu sustituye al icono de menú por defecto cuando `EstiloCircular` está activo.
	GlifoMenu *iconos.Dibujo
	// ReservaDer reserva espacio a la derecha para los botones circulares de la barra de
	// la suite cuando comparte la fila con ella (`ConCabeceraMovilLimpia`).
	ReservaDer float32

	// enSuite: va DENTRO de la barra de la suite, la barra única del teléfono (lo pone el
	// armazón por orden de `BarraSuite.Montar`). Mide lo que la barra de la suite, pinta
	// el carril y deja a la derecha `reservaSuite` para la entrada a la suite (el avatar),
	// que pinta la barra de la suite por encima. Ver `TopBarMovil` en TopBar.tsx.
	enSuite      bool
	reservaSuite float32
	// tituloRespaldo es el nombre del producto: lo que se lee en la barra única cuando la
	// app no tiene título que enseñar (la lista de Mail, la de Contacts).
	tituloRespaldo string

	boton       *BotonIcono       // el de menú o volver: adonde vuelve el foco al cerrar el cajón
	botonTitulo *botonTituloMovil // el disparador cuando AlTitulo != nil
	// listaVisible conserva EnDetalle y su callback al girar, pero ofrece el menú
	// cuando lista y detalle ya se ven juntos.
	listaVisible bool
}

// DisparadorTitulo devuelve el control del título clicable para anclar un ui.Menu,
// o la propia barra si el título aún no tiene disparador creado.
func (b *BarraMovil) DisparadorTitulo() fyne.CanvasObject {
	if b.botonTitulo != nil {
		return b.botonTitulo
	}
	return b
}

var _ fyne.Widget = (*BarraMovil)(nil)

// AltoBarraMovil es el `h-11` (44 px).
var AltoBarraMovil = tema.Espacio(11)

// AltoBarraMovilCircular es el `h-14` (56 px) de la cabecera móvil estilo modernized.
const AltoBarraMovilCircular float32 = 56

var (
	canalonBarraMovil     = tema.Espacio(4)   // px-4
	huecoBarraMovil       = tema.Espacio(1.5) // gap-1.5
	huecoAccionesMovil    = tema.Espacio(1)   // gap-1 de las acciones
	tallaTituloModernized = tema.Escalon{Tam: 19, Linea: 24}
)

// ColorSuperficieFlotante pinta las píldoras y botones redondos flotantes estilo modernized
// (muelles, barras de lote, controles circulares) con una ligera traslucidez sobre la vista.
func ColorSuperficieFlotante(v tema.Variante, pulsado, encima bool) color.NRGBA {
	c := tema.Color("surface-raised", v)
	if pulsado || encima {
		c = tema.Color("bg-subtle", v)
	}
	if v == tema.Oscuro {
		c.A = 232
	} else {
		c.A = 242
	}
	return c
}

// ColorBordeFlotante es el borde translúcido de una superficie flotante estilo modernized.
func ColorBordeFlotante(v tema.Variante) color.NRGBA {
	if v == tema.Oscuro {
		c := tema.Color("text", v)
		c.A = 36
		return c
	}
	c := tema.Color("border-strong", v)
	c.A = 140
	return c
}

// LadoPuntoAvisoMovil es el `h-[8px] w-[8px]` del punto de pendientes del ☰, y
// DesvioPuntoAvisoMovil lo que su esquina de arriba a la derecha se separa del centro del
// botón (`top-[calc(50%-15px)] right-[calc(50%-15px)]`): la esquina del glifo de 18.
const (
	LadoPuntoAvisoMovil   float32 = 8
	DesvioPuntoAvisoMovil float32 = 15
	tamGalonTituloMovil   float32 = 14
)

var (
	huecoGalonTituloMovil = tema.Espacio(1)   // gap-1 entre el título y el galón
	rellenoTituloMovilX   = tema.Espacio(1.5) // px-1.5 del botón del título
	rellenoTituloMovilY   = tema.Espacio(0.5) // py-0.5 del botón del título
)

// botonTituloMovil es la caja interactiva transparente bajo el título y su galón cuando
// BarraMovil.AlTitulo está definido: hover/press, anillo de foco y objetivo táctil.
type botonTituloMovil struct {
	pulsable
	carril bool
}

var (
	_ fyne.Widget       = (*botonTituloMovil)(nil)
	_ fyne.Tappable     = (*botonTituloMovil)(nil)
	_ fyne.Focusable    = (*botonTituloMovil)(nil)
	_ desktop.Hoverable = (*botonTituloMovil)(nil)
)

func nuevoBotonTituloMovil() *botonTituloMovil {
	bt := &botonTituloMovil{}
	bt.ExtendBaseWidget(bt)
	return bt
}

func (bt *botonTituloMovil) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	r := &botonTituloMovilRenderer{
		bt:   bt,
		aro:  NuevoAroCon("focus-ring", radio, SinHueco, v).Abierto(),
		velo: NuevaCaja(color.NRGBA{}, color.NRGBA{}, radio),
	}
	r.objetos = r.aro.Antes(r.velo.Objetos()...)
	r.Refresh()
	return r
}

type botonTituloMovilRenderer struct {
	bt      *botonTituloMovil
	aro     *Aro
	velo    *Caja
	objetos []fyne.CanvasObject
}

func (r *botonTituloMovilRenderer) MinSize() fyne.Size {
	return fyne.NewSize(SueloTactil(24), SueloTactil(24))
}
func (r *botonTituloMovilRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonTituloMovilRenderer) Destroy()                     {}

func (r *botonTituloMovilRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.velo.Redimensionar(t)
}

func (r *botonTituloMovilRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	fondoClave, aroClave := "selected", "focus-ring"
	if r.bt.carril {
		fondoClave, aroClave = "sidebar-hover-bg", "sidebar-focus"
		if r.bt.pulsado && !tema.EsPapel() {
			fondoClave = "sidebar-active-bg"
		}
	}
	velo := color.NRGBA{}
	if r.bt.pulsado || r.bt.encima {
		velo = tema.Color(fondoClave, v)
	}
	r.velo.CambiarRadio(radio)
	r.velo.Pintar(velo, color.NRGBA{})
	r.aro.CambiarRadio(radio)
	r.aro.token = aroClave
	r.aro.Ver(r.bt.enfocado)
	r.aro.Pintar(v)
	r.Layout(r.bt.Size())
}

// LadoBotonBarraMovil es la caja de un botón de la barra: `ghost sm iconOnly`, que con
// el dedo crece al objetivo táctil.
func LadoBotonBarraMovil() float32 {
	return MedidaBotonCon("", TallaSM, 0, 0, true, iconos.TallaMD).Width
}

// NuevoBotonBarraMovil es un botón de la barra móvil (`<Button variant="ghost" size="sm"
// iconOnly>`): el de la hamburguesa y las acciones. Los tonos se los pone la barra.
func NuevoBotonBarraMovil(icono iconos.Icono, nombre string, alPulsar func()) *BotonIcono {
	b := NuevoBotonIcono(icono, nombre, alPulsar)
	b.Lado = LadoBotonBarraMovil()
	b.TamIcono = iconos.TallaMD
	return b
}

// botonDeBarra lo cumple todo widget que embebe un BotonIcono: así una acción con dibujo
// propio (la hoja de «Hoy» de Calendar) toma los tonos de la barra igual que un botón.
type botonDeBarra interface{ botonIcono() *BotonIcono }

func (b *BotonIcono) botonIcono() *BotonIcono { return b }

// tonoBarraMovilEn pone los tokens de un botón de la barra: sobre la superficie en
// Carril, y sobre el carril de color en Marco (`.sytue-mobilebar`) y en la barra única.
func tonoBarraMovilEn(b *BotonIcono, carril bool) {
	b.Trazo, b.TrazoEncima = "primary-text", "primary-text"
	b.FondoEncima, b.FondoActivo, b.TokenAro = "selected", "selected", "focus-ring"
	if carril {
		b.Trazo, b.TrazoEncima = "sidebar-fg", "sidebar-fg"
		b.FondoEncima, b.FondoActivo, b.TokenAro = "sidebar-active-bg", "sidebar-active-bg", "sidebar-focus"
	}
}

// NuevaBarraMovil crea la barra.
func NuevaBarraMovil() *BarraMovil {
	b := &BarraMovil{}
	b.ExtendBaseWidget(b)
	return b
}

// MedidaBarraMovil es lo que ocupa: su alto, con el filete dentro.
func MedidaBarraMovil() fyne.Size { return fyne.NewSize(0, AltoBarraMovil) }

// CreateRenderer compone fondo, filete, botón y título. Termina en Refresh (regla 7).
func (b *BarraMovil) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	boton := NuevoBotonBarraMovil(iconos.Menu, "", nil)
	b.boton = boton
	bt := nuevoBotonTituloMovil()
	bt.Hide()
	b.botonTitulo = bt
	galon := iconos.Trazo(iconos.ChevronAbajo, tamGalonTituloMovil, "text", v)
	galon.Ver(false)
	circulo := canvas.NewRectangle(tema.Color("surface-raised", v))
	circulo.StrokeWidth = tema.Borde
	circulo.StrokeColor = tema.Color("border-subtle", v)
	circulo.CornerRadius = 20
	circulo.Hidden = true
	r := &barraMovilRenderer{
		b:            b,
		fondo:        canvas.NewRectangle(tema.Color("surface", v)),
		filete:       canvas.NewRectangle(tema.Color("border", v)),
		circuloBoton: circulo,
		boton:        boton,
		botonTitulo:  bt,
		titulo:       Texto("", tallaTituloMovil(b), SemiNegrita, tema.Color("text", v)),
		galonTitulo:  galon,
		punto:        canvas.NewCircle(color.NRGBA{}),
	}
	r.Refresh()
	return r
}

// tallaTituloMovil es la talla del título: `text-sm` junto al botón, `text-md` centrado
// o dentro de la barra única, y 19 px en la cabecera circular estilo modernized.
func tallaTituloMovil(b *BarraMovil) tema.Escalon {
	if b.EstiloCircular {
		return tallaTituloModernized
	}
	if b.TituloCentrado || b.enSuite {
		return tema.TextoMD
	}
	return tema.TextoSM
}

type barraMovilRenderer struct {
	b             *BarraMovil
	fondo, filete *canvas.Rectangle
	circuloBoton  *canvas.Rectangle
	boton         *BotonIcono
	botonTitulo   *botonTituloMovil
	titulo        *canvas.Text
	galonTitulo   *iconos.Dibujo
	punto         *canvas.Circle
}

func (r *barraMovilRenderer) MinSize() fyne.Size {
	if r.b.EstiloCircular {
		return fyne.NewSize(0, AltoBarraMovilCircular)
	}
	if r.b.enSuite {
		return fyne.NewSize(0, AltoBarraSuite())
	}
	return MedidaBarraMovil()
}

// Medidas de la barra única: en el teléfono el canalón lo pone el AIRE de los botones
// (`--sytue-topbar-pad: 0.25rem` y `gap-0.5` de TopBar.tsx), no la barra.
var (
	canalonBarraUnica = tema.Espacio(1)
	huecoBarraUnica   = tema.Espacio(0.5)
)

func (r *barraMovilRenderer) Objects() []fyne.CanvasObject {
	return append([]fyne.CanvasObject{
		r.fondo, r.filete, r.circuloBoton, r.boton, r.botonTitulo, r.titulo, r.galonTitulo.Objeto(), r.punto,
	}, r.b.Acciones...)
}
func (r *barraMovilRenderer) Destroy() {}

func (r *barraMovilRenderer) colocarBotonIzq(canalon, hueco, linea float32) float32 {
	x := canalon
	if r.b.enSuite && !r.boton.Visible() {
		// Sin ☰, la barra de la suite pone la marca del producto en su sitio (ver
		// `layoutTelefono`): el título empieza donde con ☰.
		return x + LadoBotonBarraMovil() + huecoBarraUnica
	}
	if !r.boton.Visible() {
		return x
	}
	lado := r.boton.MinSize()
	// Igual que BarraMovil.tsx (`px-4`): el botón empieza en el canalón también con
	// el suelo táctil de 44 px, sin desplazarse hacia el borde izquierdo.
	izquierda := canalon
	var cx, cy float32
	if r.b.EstiloCircular {
		const disco float32 = 40
		cyDisco := max((linea-disco)/2, 0)
		r.circuloBoton.Move(fyne.NewPos(izquierda, cyDisco))
		r.circuloBoton.Resize(fyne.NewSize(disco, disco))
		r.circuloBoton.CornerRadius = disco / 2
		r.boton.Move(fyne.NewPos(izquierda+(disco-lado.Width)/2, max((linea-lado.Height)/2, 0)))
		r.boton.Resize(lado)
		x = izquierda + disco + hueco
		cx, cy = izquierda+disco/2, cyDisco+disco/2
	} else {
		by := max((linea-lado.Height)/2, 0)
		r.boton.Move(fyne.NewPos(izquierda, by))
		r.boton.Resize(lado)
		x = izquierda + lado.Width + hueco
		// El punto de pendientes, en la esquina del glifo (no de la caja, que con el
		// dedo crece a 44).
		cx, cy = izquierda+lado.Width/2, by+lado.Height/2
	}
	r.punto.Move(fyne.NewPos(cx+DesvioPuntoAvisoMovil-LadoPuntoAvisoMovil, cy-DesvioPuntoAvisoMovil))
	r.punto.Resize(fyne.NewSize(LadoPuntoAvisoMovil, LadoPuntoAvisoMovil))
	return x
}

func (r *barraMovilRenderer) colocarTitulo(t fyne.Size, x, der, canalon, hueco, linea float32) {
	talla := tallaTituloMovil(r.b)
	texto := r.tituloVisible()
	if !r.b.TituloCentrado {
		margenDer := canalon
		if len(r.b.Acciones) > 0 || r.b.enSuite {
			margenDer = hueco
		}
		if r.b.ReservaDer > 0 {
			margenDer = tema.Espacio(2)
		}
		maxAncho := max(der-margenDer-x, 0)
		if r.b.AlTitulo != nil && texto != "" {
			extra := huecoGalonTituloMovil + tamGalonTituloMovil
			anchoTexto := Truncar(r.titulo, texto, talla, SemiNegrita, max(maxAncho-extra, 0))
			ColocarTexto(r.titulo, talla, x, (linea-talla.Linea)/2)
			r.galonTitulo.Colocar(x+anchoTexto+huecoGalonTituloMovil, (linea-tamGalonTituloMovil)/2, tamGalonTituloMovil)
			r.galonTitulo.Ver(true)
			bx := max(x-rellenoTituloMovilX, 0)
			bw := min(anchoTexto+extra+2*rellenoTituloMovilX, max(der-margenDer-bx, 0))
			bh := min(SueloTactil(max(talla.Linea+2*rellenoTituloMovilY, 24)), linea)
			r.botonTitulo.Move(fyne.NewPos(bx, max((linea-bh)/2, 0)))
			r.botonTitulo.Resize(fyne.NewSize(bw, bh))
			r.botonTitulo.Show()
			return
		}
		r.botonTitulo.Hide()
		r.galonTitulo.Ver(false)
		Truncar(r.titulo, texto, talla, SemiNegrita, maxAncho)
		ColocarTexto(r.titulo, talla, x, (linea-talla.Linea)/2)
		return
	}
	r.botonTitulo.Hide()
	r.galonTitulo.Ver(false)
	// Centrado en el ancho entero si cabe. Si no, lo más cerca del centro que deja el
	// lado más ocupado, dentro del hueco REAL entre el ☰ y las acciones, y truncado solo
	// si ni el hueco le basta (ni en `text-sm`). Es la rejilla `minmax(max-content,1fr) minmax(0,max-content)
	// minmax(max-content,1fr)` de AppShell. Hasta el 2026-11-07 truncaba a `ancho −
	// 2·ocupado` aunque hubiera sitio a un lado: a 320, «Σεπτέμβριος 20…» perdía el año.
	izq, dcha := x, der-hueco
	if len(r.b.Acciones) == 0 && !r.b.enSuite && r.b.ReservaDer == 0 {
		dcha = t.Width - canalon - hueco // la columna vacía y su `gap`
	}
	// Y si ni en el hueco cabe en `text-md`, baja a `text-sm` antes de truncar: a 320 el
	// año («2027») es lo que distingue otro año, y es lo primero que se comería el «…».
	libre := max(dcha-izq, 0)
	if Medir(texto, talla, SemiNegrita).Width > libre {
		talla = tema.TextoSM
	}
	r.titulo.TextSize = talla.Tam
	ancho := Truncar(r.titulo, texto, talla, SemiNegrita, libre)
	pos := min(max((t.Width-ancho)/2, izq), max(dcha-ancho, izq))
	ColocarTexto(r.titulo, talla, pos, (linea-talla.Linea)/2)
}

func (r *barraMovilRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	linea := t.Height
	if !r.filete.Hidden {
		linea = t.Height - tema.Borde
	}
	canalon, hueco, huecoAcciones := canalonBarraMovil, huecoBarraMovil, huecoAccionesMovil
	if r.b.enSuite {
		canalon, hueco, huecoAcciones = canalonBarraUnica, huecoBarraUnica, huecoBarraUnica
	}
	if r.b.EstiloCircular {
		canalon, hueco = tema.Espacio(4), tema.Espacio(3)
	}
	x := r.colocarBotonIzq(canalon, hueco, linea)
	// Las acciones, de derecha a izquierda desde el canalón (en la barra única, desde
	// la entrada a la suite).
	der := t.Width
	if r.b.enSuite {
		der -= r.b.reservaSuite
	}
	if r.b.ReservaDer > 0 {
		der -= r.b.ReservaDer
	}
	for i, a := range slices.Backward(r.b.Acciones) {
		m := a.MinSize()
		switch {
		case i < len(r.b.Acciones)-1 || r.b.enSuite || r.b.ReservaDer > 0:
			der -= huecoAcciones
		default:
			der -= canalon
		}
		der -= m.Width
		a.Move(fyne.NewPos(der, max((linea-m.Height)/2, 0)))
		a.Resize(m)
	}
	r.colocarTitulo(t, x, der, canalon, hueco, linea)
}

func (r *barraMovilRenderer) tituloVisible() string {
	t := ""
	if r.b.EnDetalle || !r.b.ConLista || r.b.TituloEnLista {
		t = r.b.Titulo
	}
	// En la barra única o cabecera limpia se rellena con el nombre del producto (o
	// Respaldo) cuando la app no pone título propio.
	if t == "" && (r.b.enSuite || r.b.EstiloCircular) {
		if r.b.Respaldo != "" {
			return r.b.Respaldo
		}
		return r.b.tituloRespaldo
	}
	return t
}

func (r *barraMovilRenderer) pintarTono(v tema.Variante, carril bool) string {
	b := r.b
	if b.EstiloCircular {
		r.boton.Lado = max(40, SueloTactil(40))
		r.boton.TamIcono = 20
		r.boton.Radio = r.boton.Lado / 2
		r.boton.Trazo, r.boton.TrazoEncima = "text", "text"
		r.boton.FondoEncima, r.boton.FondoActivo, r.boton.TokenAro = "bg-subtle", "selected", "focus-ring"
		r.circuloBoton.FillColor = tema.Color("surface-raised", v)
		r.circuloBoton.StrokeColor = tema.Color("border-subtle", v)
		r.circuloBoton.StrokeWidth = tema.Borde
		return "text"
	}
	if carril {
		// En Marco esta fila prolonga la barra de la suite (`.sytue-mobilebar`): el fondo
		// lo pinta el armazón con el mismo degradado horizontal y la hoja empieza debajo.
		// En la barra única ES la barra de la suite, del carril (`.sytue-topbar-carril`
		// por debajo de 768).
		r.fondo.FillColor = tema.Color(tokenFondoBarra(true), v)
		r.fondo.Hidden = tema.EsMarco()
		r.titulo.Color = tema.Color("sidebar-fg", v)
		r.punto.FillColor = tema.Color("sidebar-indicator", v)
		return "sidebar-fg"
	}
	return "text"
}

func (r *barraMovilRenderer) actualizarBoton() {
	b := r.b
	r.boton.Show()
	r.boton.Glifo = nil
	iconoMenu := iconos.Menu
	if b.EstiloCircular {
		iconoMenu = iconos.MenuCorto
	}
	switch {
	case b.EnDetalle && !b.listaVisible:
		r.boton.Icono, r.boton.Rotulo, r.boton.AlPulsar = iconos.ChevronIzquierda, b.RotuloVolver, b.AlVolver
		return
	case b.AlMenu == nil:
		r.boton.Hide() // ni menú ni detalle: AppShell no pinta botón
		return
	case b.CajonAbierto:
		r.boton.Icono, r.boton.Rotulo, r.boton.AlPulsar = iconoMenu, b.RotuloCerrar, b.AlMenu
	case b.Aviso != "":
		r.boton.Icono, r.boton.Rotulo, r.boton.AlPulsar = iconoMenu, b.Aviso, b.AlMenu
	default:
		r.boton.Icono, r.boton.Rotulo, r.boton.AlPulsar = iconoMenu, b.RotuloAbrir, b.AlMenu
	}
	if b.EstiloCircular && b.GlifoMenu != nil {
		r.boton.Glifo = b.GlifoMenu
	}
}

func (r *barraMovilRenderer) Refresh() {
	b := r.b
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.boton.Lado = MedidaBotonCon("", TallaSM, 0, 0, true, iconos.TallaMD).Width
	r.fondo.FillColor = tema.Color("surface", v)
	r.filete.FillColor = tema.Color("border", v)
	r.titulo.Color = tema.Color("text", v)
	r.titulo.TextSize = tallaTituloMovil(b).Tam
	carril := !b.EstiloCircular && (tema.EsMarco() || b.enSuite)
	tonoBarraMovilEn(r.boton, carril)
	r.fondo.Show()
	r.titulo.Show()
	r.punto.FillColor = tema.Color("indicator", v)
	tintaTitulo := r.pintarTono(v, carril)
	r.galonTitulo.Tenir(tintaTitulo, v)
	r.botonTitulo.carril = carril
	r.botonTitulo.AlPulsar = b.AlTitulo
	rotuloTitulo := b.RotuloTitulo
	if rotuloTitulo == "" {
		rotuloTitulo = r.tituloVisible()
	}
	r.botonTitulo.Nombre = rotuloTitulo
	r.botonTitulo.Refresh()
	r.filete.Hidden = carril || b.EstiloCircular
	for _, a := range b.Acciones {
		if bi, es := a.(botonDeBarra); es {
			tonoBarraMovilEn(bi.botonIcono(), carril)
			a.Refresh()
		}
	}
	r.actualizarBoton()
	esconder(r.circuloBoton, !b.EstiloCircular || !r.boton.Visible())
	// El punto acompaña al nombre: solo con el menú cerrado y algo pendiente.
	esMenu := r.boton.Icono == iconos.Menu || r.boton.Icono == iconos.MenuCorto
	esconder(r.punto, b.Aviso == "" || !r.boton.Visible() || !esMenu || b.CajonAbierto)
	r.circuloBoton.Refresh()
	r.punto.Refresh()
	r.fondo.Refresh()
	r.filete.Refresh()
	r.boton.Refresh()
	r.Layout(b.Size())
	r.titulo.Refresh()
}
