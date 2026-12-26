// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/AdminShell.tsx
// paridad-web: apps/frontend/packages/ui/src/components/AppShell.tsx
// paridad-web: apps/frontend/packages/ui/src/components/ResizablePanel.tsx

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// El armazón de pantalla de la suite (AppShell.tsx): menú, panel de lista y contenido,
// en ese orden. Medido en `mail/bandeja.ancho.json` a 1280×800:
//
//	menú      0 → 260      (260, con su filete dentro)
//	panel   260 → 540      (280 = `md:w-80`, y el `section` de dentro mide 279:
//	                        el `border-r` se lo come)
//	contenido 540 → 1280   (740, lo que sobra)
//
// La barra de la suite (`BarraSuite`) va FUERA del armazón, encima: la monta cada `main`
// con `Montar`, así que el armazón empieza en y = 0 de lo que queda debajo.
//
// El panel crece por escalones con la ventana, como en la hoja: 280 hasta 1535, 336
// (`2xl:w-96`) desde 1536 y 364 (`min-[1920px]:w-[26rem]`) desde 1920. Más ancho antes
// dejaría el detalle en 640 px en un portátil de 1280.
const (
	// Estrecho es el `md` de la hoja: por debajo, el menú es un cajón y la lista y el
	// detalle se turnan la pantalla.
	Estrecho float32 = 768
	// AnchoPanelBase es `md:w-80`: 320 con el rem de 16.
	AnchoPanelBase = 20 * tema.Rem
	// AnchoPanel2XL es `2xl:w-96`, desde 1536.
	AnchoPanel2XL = 24 * tema.Rem
	// AnchoPanelAncho es `min-[1920px]:w-[26rem]`.
	AnchoPanelAncho = 26 * tema.Rem
	// AnchoPanelMinimo es el ancho mínimo del panel de lista (180 px, como en la web).
	AnchoPanelMinimo float32 = 180
	// AnchoSeparadorPanel es el área de agarre del separador (6 px, como en la web); lo
	// que se ve es un pelo de 1 px en su centro.
	AnchoSeparadorPanel float32 = 6
	// AnchoContenidoMinimo es el espacio mínimo reservado para el detalle (280 px, como en la web).
	AnchoContenidoMinimo float32 = 280
	// MargenCajonMovil deja siempre una franja de velo visible y pulsable a la derecha
	// del cajón en pantallas estrechas (56 px = 3,5 rem).
	MargenCajonMovil float32 = 56
)

// AnchoPanel es el escalón que le toca al panel de lista con esa anchura de ventana.
func AnchoPanel(ventana float32) float32 {
	switch {
	case ventana >= 1920:
		return AnchoPanelAncho
	case ventana >= 1536: // el `2xl` de la hoja, que va en px y no en el rem de la suite
		return AnchoPanel2XL
	}
	return AnchoPanelBase
}

// MargenContenido es el `p-6` del contenido restringido.
var MargenContenido = tema.Espacio(6)

// Armazon es AppShell: el marco de la ventana.
type Armazon struct {
	pulsable
	sinParada // el marco no es una parada de Tab

	// Menu es el carril de la izquierda. Puede ser nil (pantallas sin navegación).
	Menu fyne.CanvasObject
	// Panel es la lista de las apps de bandeja (Mail, Chat). Puede ser nil.
	Panel fyne.CanvasObject
	// Contenido es el detalle. Se lleva lo que sobra.
	Contenido fyne.CanvasObject
	// BarraMovil va sobre las columnas cuando la ventana es estrecha: el botón de menú
	// y el de volver. La pone la app, porque son botones y los botones son de otra
	// pieza. nil: no hay barra. OcultarBarraMovil la esconde en compacto horizontal.
	BarraMovil        fyne.CanvasObject
	OcultarBarraMovil func() bool
	// Restringido acota el contenido al ancho canónico (1280) con `p-6`, centrado.
	Restringido bool
	// DetalleAbierto solo cuenta con Panel y ventana estrecha: `true` enseña el
	// detalle y `false` la lista. Sin él, en estrecho el detalle sería inalcanzable.
	DetalleAbierto bool
	// MenuEnDetalle permite abrir el cajón por gesto también en el detalle cuando
	// este es la pantalla principal, como una conversación de Rooms. Por defecto
	// el borde conserva la navegación de volver de los detalles secundarios.
	MenuEnDetalle bool
	// CajonAbierto abre el menú como cajón superpuesto en móvil (o con carril de iconos).
	CajonAbierto bool
	// Titulo es el de la barra móvil que pone el propio armazón cuando la app no trae
	// la suya (el `title` de AppShell.tsx).
	Titulo string
	// AlCajon avisa cuando el cajón se abre o se cierra DESDE el armazón —el velo, su
	// barra móvil, la ventana que se ensancha—, para quien guarde ese estado. Solo debe
	// guardarlo: llega también desde Layout.
	AlCajon func(abierto bool)
	// AlVolver es el `onBack` de la barra móvil que pone el armazón: sin él, en
	// estrecho y con el detalle abierto no hay botón de volver, como en la web.
	AlVolver func()
	// SinBarraMovil es para la app que en Carril lleva su propio botón del cajón dentro del
	// contenido, como el ERP (`#erp-cajon-boton`, «el único mando de navegación que hay
	// por debajo de 768 px»): sin esto salían dos hamburguesas, la de la barra del
	// armazón y la suya (visto en una ventana real el 2026-09-27).
	SinBarraMovil bool
	// Carril es el carril de ICONOS de la app que lleva el menú en un cajón también en
	// ancho, como el ERP (`.erp-rail` y `#erp-cajon` de ErpApp.tsx): en ancho va a la
	// izquierda, y la hoja empieza donde él acaba; por debajo de 768 no se pinta
	// (`display: none`). Con él, el Menu es SIEMPRE cajón, y conserva su fondo.
	Carril fyne.CanvasObject
	// AnchoPanelPersonalizado es el ancho manual del panel (si > 0).
	// Si es 0, usa AnchoPanel(ventana) o el guardado en preferencias.
	AnchoPanelPersonalizado float32
	// ClavePreferenciaPanel es la clave en preferencias donde se persiste el ancho
	// del panel (por ejemplo "sytue.mail.panel-width").
	ClavePreferenciaPanel string
	// AlMedir avisa del ancho del armazón —el de la ventana— cada vez que CAMBIA, para
	// la pantalla que se compone distinto según él (el mes del teléfono de Calendar, por
	// debajo de `CorteSM`). Llega desde Layout: quien lo reciba no debe reconstruir el
	// árbol ahí mismo, sino pedirlo para después.
	AlMedir func(ancho float32)

	anchoMedido float32 // el último ancho avisado a AlMedir
	// detalleVisto es el último enDetalle colocado: al cambiar, se recoloca la capa del
	// botón flotante, que es hermana del armazón y no se entera sola.
	detalleVisto bool
	barra        *BarraMovil // la del armazón, cuando la app no trae ninguna
	// suite es la barra de la suite bajo la que lo ha colocado `BarraSuite.Montar`: en
	// un teléfono su barra móvil sube a ella (la barra única). Si la app rehace el
	// armazón sin que el montaje se vuelva a colocar, se busca en el lienzo.
	suite      *BarraSuite
	anchoPanel float32
	separador  *Separador
	// entrada es lo que le falta al cajón para llegar a su sitio (`<= 0`): `sytue-drawer-in`,
	// de `translateX(-100%)` a cero en 180 ms, el cierre inverso y el arrastre táctil.
	entrada          float32
	arrastrandoCajon bool
	cerrandoCajon    bool
	r                *armazonRenderer
}

// enDetalle dice si el armazón enseña el detalle en lugar de la lista: con panel, en
// estrecho y con el detalle abierto.
func (a *Armazon) enDetalle() bool {
	return a.Panel != nil && a.DetalleAbierto && a.Size().Width > 0 && a.Size().Width < Estrecho
}

func (a *Armazon) anchoPanelActual() float32 {
	if a.anchoPanel > 0 {
		return a.anchoPanel
	}
	if a.AnchoPanelPersonalizado > 0 {
		return a.AnchoPanelPersonalizado
	}
	if a.ClavePreferenciaPanel != "" {
		if p := fyne.CurrentApp().Preferences(); p != nil {
			v := float32(p.FloatWithFallback(a.ClavePreferenciaPanel, 0))
			if v >= AnchoPanelMinimo {
				return v
			}
		}
	}
	return AnchoPanel(a.Size().Width)
}

func (a *Armazon) anchoHoja() float32 {
	menu, carril := float32(0), float32(0)
	if a.Menu != nil {
		menu = a.Menu.MinSize().Width
	}
	if a.Carril != nil {
		carril = a.Carril.MinSize().Width
	}
	return AnchoHoja(a.Size().Width, menu, carril)
}

func (a *Armazon) anchoMaximoPanel() float32 {
	return max(AnchoPanelMinimo, a.anchoHoja()-AnchoContenidoMinimo)
}

func (a *Armazon) fijarAnchoPanel(ancho float32) {
	minimo := AnchoPanelMinimo
	maximo := a.anchoMaximoPanel()
	if ancho < minimo {
		ancho = minimo
	}
	if ancho > maximo {
		ancho = maximo
	}
	a.anchoPanel = ancho
	a.AnchoPanelPersonalizado = ancho
	a.Refresh()
}

func (a *Armazon) guardarAnchoPreferencia() {
	if a.ClavePreferenciaPanel == "" {
		return
	}
	if p := fyne.CurrentApp().Preferences(); p != nil {
		p.SetFloat(a.ClavePreferenciaPanel, float64(a.anchoPanelActual()))
	}
}

func (a *Armazon) restablecerAnchoPanel() {
	a.anchoPanel = AnchoPanel(a.Size().Width)
	a.AnchoPanelPersonalizado = 0
	if a.ClavePreferenciaPanel != "" {
		if p := fyne.CurrentApp().Preferences(); p != nil {
			p.RemoveValue(a.ClavePreferenciaPanel)
		}
	}
	a.Refresh()
}

func (a *Armazon) separadorPanel() *Separador {
	if a.separador == nil {
		a.separador = nuevoSeparadorPanel(a)
	}
	return a.separador
}

// DuracionCajon es `sytue-drawer-in`.
const DuracionCajon = 180 * time.Millisecond

// anchoCajon acota el ancho del menú cuando sale como cajón en teléfono para conservar
// siempre velo libre a la derecha (`MargenCajonMovil`).
func (a *Armazon) anchoCajon(anchoVentana float32, estrecha bool) float32 {
	if a.Menu == nil {
		return 0
	}
	ancho := a.Menu.MinSize().Width
	if estrecha && anchoVentana > 0 {
		ancho = min(ancho, max(anchoVentana-MargenCajonMovil, 0))
	}
	return ancho
}

// desplazamientoCajon es lo que le queda al cajón para su posición de reposo: cero si el
// menú no es cajón o ya está completamente abierto.
func (a *Armazon) desplazamientoCajon(cajon bool) float32 {
	if cajon {
		return a.entrada
	}
	return 0
}

// progresoCajon devuelve la fracción visible del cajón (`0..1`) para sincronizar la
// opacidad del velo y la atenuación de botones flotantes.
func (a *Armazon) progresoCajon() float32 {
	if !a.CajonAbierto && !a.arrastrandoCajon && !a.cerrandoCajon {
		return 0
	}
	t := a.Size()
	ancho := a.anchoCajon(t.Width, t.Width < Estrecho)
	if ancho <= 0 {
		if a.CajonAbierto {
			return 1
		}
		return 0
	}
	posX := min(max(a.entrada, -ancho), 0)
	return min(max((ancho+posX)/ancho, 0), 1)
}

func (a *Armazon) moverCajonEnVivo() {
	r := a.r
	if r == nil || a.Menu == nil {
		return
	}
	t := a.Size()
	estrecha := t.Width < Estrecho
	ancho := a.anchoCajon(t.Width, estrecha)
	if ancho <= 0 {
		return
	}
	posX := min(max(a.entrada, -ancho), 0)
	progreso := min(max((ancho+posX)/ancho, 0), 1)
	desde := a.Menu.Position().Y // bajo la barra única, si la hay (colocarNavegacion)
	a.Menu.Move(fyne.NewPos(posX, desde))
	r.ponerFondoCajon(true, t.Width)
	r.colocarAdornosCajon(posX, desde, ancho, t.Height-desde+pieDelCajon(a), progreso, true)
	a.refrescarFlotantes()
}

func (a *Armazon) refrescarFlotantes() {
	c := lienzoDe(a)
	if c == nil {
		return
	}
	refrescarFlotantesEn(c.Content())
}

func refrescarFlotantesEn(o fyne.CanvasObject) {
	switch v := o.(type) {
	case nil:
	case *BotonFlotante:
		v.Refresh()
	case *raizGestos:
		refrescarFlotantesEn(v.content)
	case *fyne.Container:
		if _, es := v.Layout.(CapaFlotante); es {
			v.Refresh() // vuelve a decidir si el botón se ve (ver CapaFlotante)
		}
		for _, h := range v.Objects {
			refrescarFlotantesEn(h)
		}
	}
}

// animarHaciaAbierto desliza el cajón desde `desde` (`<= 0`) hasta `0`.
func (a *Armazon) animarHaciaAbierto(desde float32) {
	t := a.Size()
	ancho := a.anchoCajon(t.Width, t.Width < Estrecho)
	if a.Menu == nil || MenosMovimiento() || lienzoDe(a) == nil || ancho <= 0 || desde >= 0 {
		a.entrada = 0
		a.Refresh()
		a.refrescarFlotantes()
		return
	}
	a.entrada = desde
	a.Refresh()
	a.refrescarFlotantes()
	anim := fyne.NewAnimation(DuracionCajon, func(p float32) {
		if !a.CajonAbierto || a.arrastrandoCajon {
			return
		}
		if p >= 1 {
			a.entrada = 0
			a.moverCajonEnVivo()
			return
		}
		a.entrada = desde * (1 - p)
		a.moverCajonEnVivo()
	})
	anim.Curve = CurvaEstandar
	anim.Start()
}

// animarHaciaCerrado desliza el cajón desde `desde` (`<= 0`) hasta `-ancho` y lo oculta.
func (a *Armazon) animarHaciaCerrado(desde float32) {
	t := a.Size()
	ancho := a.anchoCajon(t.Width, t.Width < Estrecho)
	if a.Menu == nil || MenosMovimiento() || lienzoDe(a) == nil || ancho <= 0 || desde <= -ancho {
		a.cerrandoCajon = false
		a.entrada = 0
		a.Refresh()
		a.refrescarFlotantes()
		return
	}
	a.cerrandoCajon = true
	a.entrada = desde
	a.Refresh()
	a.refrescarFlotantes()
	anim := fyne.NewAnimation(DuracionCajon, func(p float32) {
		if a.CajonAbierto || a.arrastrandoCajon {
			return
		}
		if p >= 1 {
			a.cerrandoCajon = false
			a.entrada = 0
			a.Refresh()
			a.refrescarFlotantes()
			return
		}
		a.entrada = desde + (-ancho-desde)*p
		a.moverCajonEnVivo()
	})
	anim.Curve = CurvaEstandar
	anim.Start()
}

// arrastrarAperturaCajon sigue el dedo desde el borde izquierdo mientras abre el cajón.
func (a *Armazon) arrastrarAperturaCajon(dx float32) {
	t := a.Size()
	ancho := a.anchoCajon(t.Width, t.Width < Estrecho)
	if a.Menu == nil || ancho <= 0 {
		return
	}
	visibles := min(max(dx, 0), ancho)
	antes := a.arrastrandoCajon
	a.arrastrandoCajon = true
	a.cerrandoCajon = false
	a.entrada = visibles - ancho
	if !antes {
		a.Refresh()
		a.refrescarFlotantes()
		return
	}
	a.moverCajonEnVivo()
}

// arrastrarCierreCajon sigue el dedo hacia la izquierda mientras recoge el cajón abierto.
func (a *Armazon) arrastrarCierreCajon(dx float32) {
	t := a.Size()
	ancho := a.anchoCajon(t.Width, t.Width < Estrecho)
	if a.Menu == nil || ancho <= 0 {
		return
	}
	desplaza := min(max(dx, -ancho), 0)
	antes := a.arrastrandoCajon
	a.arrastrandoCajon = true
	a.entrada = desplaza
	if !antes {
		a.Refresh()
		a.refrescarFlotantes()
		return
	}
	a.moverCajonEnVivo()
}

// cancelarArrastreCajon devuelve el cajón a su estado previo cuando el gesto no llega al
// umbral o se interrumpe.
func (a *Armazon) cancelarArrastreCajon() {
	if !a.arrastrandoCajon {
		return
	}
	desde := a.entrada
	a.arrastrandoCajon = false
	if a.CajonAbierto {
		a.animarHaciaAbierto(desde)
		return
	}
	a.animarHaciaCerrado(desde)
}

// CerrarCajon cierra el cajón con transición suave y devuelve el foco si procede.
func (a *Armazon) CerrarCajon() { a.cambiarCajon(false) }

// AbrirCajon lo abre, con su entrada y su teclado: es el botón de menú que la app lleva
// fuera de la barra móvil del armazón (el del carril de iconos del ERP o Rooms).
func (a *Armazon) AbrirCajon() { a.cambiarCajon(true) }

// cerrarDesdeMando cierra el cajón respetando el mando de la barra móvil propia de la
// app cuando existe (Mail, Notepads, Calendar, Contacts), para mantener sincronizado su
// estado interno.
func (a *Armazon) cerrarDesdeMando() {
	if !a.CajonAbierto {
		if a.arrastrandoCajon {
			a.cancelarArrastreCajon()
		}
		return
	}
	if a.BarraMovil != nil {
		if b, ok := a.BarraMovil.(*BarraMovil); ok && b.CajonAbierto && b.AlMenu != nil {
			b.AlMenu()
			if !a.CajonAbierto {
				if a.arrastrandoCajon {
					desde := a.entrada
					a.arrastrandoCajon = false
					a.animarHaciaCerrado(desde)
				}
				if c := lienzoDe(a); c != nil && cajones.de(c) == a {
					a.tecladoCajon(false)
				}
				if a.AlCajon != nil {
					a.AlCajon(false)
				}
				return
			}
		}
	}
	a.CerrarCajon()
}

func (a *Armazon) cambiarCajon(abierto bool) {
	if a.CajonAbierto == abierto && !a.arrastrandoCajon && !a.cerrandoCajon {
		return
	}
	t := a.Size()
	ancho := a.anchoCajon(t.Width, t.Width < Estrecho)
	desde := a.entrada
	enCurso := a.arrastrandoCajon || a.cerrandoCajon
	a.arrastrandoCajon = false
	a.cerrandoCajon = false
	a.CajonAbierto = abierto
	if a.AlCajon != nil {
		a.AlCajon(abierto)
	}
	if abierto {
		if !enCurso {
			desde = -ancho
		}
		a.animarHaciaAbierto(desde)
		if c := lienzoDe(a); c != nil && cajones.de(c) != a {
			a.tecladoCajon(true)
		}
		return
	}
	if !enCurso {
		desde = 0
	}
	a.animarHaciaCerrado(desde)
	if c := lienzoDe(a); c != nil && cajones.de(c) == a {
		a.tecladoCajon(false)
	}
}

// # El teclado del cajón (`useNavDrawer`)
//
// Al abrirlo, el foco entra en el menú; Escape lo cierra; el Tab da vueltas DENTRO; y al
// cerrarlo el foco vuelve al botón que lo abrió. El cajón no es una capa de Fyne —la
// barra de la suite tiene que seguir viva encima, como en la web—: el armazón se apunta
// como cajón abierto de su ventana, `Descartar` lo cierra si no hay capa encima, y el Tab
// lo encierra el gestor de foco del fork (FocusScope), sea cual sea el control.
var cajones porLienzo[Armazon]

// FocusScope es el gestor de foco POR SUBÁRBOL del fork de Fyne (desde
// `v2.8.1-sytue.5`): mientras el cajón está abierto, el Tab de la ventana solo recorre el
// menú, sea cual sea el control —un `widget.Entry` o un widget propio de una app que no
// dice sus hijos—, y la barra de la suite sigue viva encima para el puntero.
func (a *Armazon) FocusScope() fyne.CanvasObject {
	if a.CajonAbierto && a.Menu != nil && a.Menu.Visible() {
		return a.Menu
	}
	return nil
}

// cajonDe es el armazón con el cajón abierto en esa ventana, si lo hay.
func cajonDe(c fyne.Canvas) *Armazon { return cajones.de(c) }

func (a *Armazon) tecladoCajon(abierto bool) {
	c := lienzoDe(a)
	if c == nil {
		return
	}
	if !abierto {
		cajones.quitar(c)
		if b, es := a.barraMovil().(*BarraMovil); es && b.boton != nil {
			enfocar(c, b.boton) // `document.getElementById(toggleId)?.focus()`
		}
		return
	}
	cajones.poner(c, a)
	asegurarTeclas(c)
	switch m := a.Menu.(type) {
	case *Lateral:
		m.dar(c, m) // el menú, que no es parada: el Tab sigue a su primera fila
	case fyne.Focusable:
		enfocar(c, m)
	}
}

// conHijos es la pieza del lateral que dice qué controles lleva dentro.
type conHijos interface{ hijosDeCajon() []fyne.CanvasObject }

// barraMovil es la barra que se coloca arriba en estrecho: la de la app si la trae y,
// si no, la del armazón, que es lo que hace AppShell.tsx por su cuenta en cuanto hay
// menú o panel. Sin ella, en un teléfono no había forma de abrir el menú en Mail,
// Notepads, Drive, Calendar ni el ERP.
func (a *Armazon) tieneBarraMovil() bool {
	if a == nil || (a.OcultarBarraMovil != nil && a.OcultarBarraMovil()) {
		return false
	}
	return a.BarraMovil != nil || (!a.SinBarraMovil && (a.Menu != nil || a.Panel != nil))
}

func (a *Armazon) barraMovil() fyne.CanvasObject {
	if a.BarraMovil != nil {
		return a.BarraMovil
	}
	if a.SinBarraMovil || (a.Menu == nil && a.Panel == nil) {
		return nil
	}
	if a.barra == nil {
		a.barra = NuevaBarraMovil()
	}
	b := a.barra
	b.Titulo = a.Titulo
	b.EnDetalle = a.Panel != nil && a.DetalleAbierto && a.AlVolver != nil
	b.CajonAbierto = a.CajonAbierto
	b.RotuloAbrir, b.RotuloCerrar, b.RotuloVolver =
		textoComun("ui.openNav"), textoComun("ui.closeNav"), textoComun("ui.backToList")
	b.AlMenu = nil
	if a.Menu != nil {
		b.AlMenu = func() { a.cambiarCajon(!a.CajonAbierto) }
	}
	if a.AlVolver != nil {
		b.AlVolver = func() {
			a.DetalleAbierto = false
			if a.AlVolver != nil {
				a.AlVolver()
			}
			a.Refresh()
		}
	} else {
		b.AlVolver = nil
	}
	return b
}

// volverAlPanel usa la misma acción que el botón visible, también después de
// girar el teléfono. Las apps que aportan su barra conservan sus callbacks.
func (a *Armazon) volverAlPanel() bool {
	b, ok := a.barraMovil().(*BarraMovil)
	if !ok || !b.EnDetalle || b.AlVolver == nil {
		return false
	}
	b.AlVolver()
	return true
}

var _ fyne.Widget = (*Armazon)(nil)

// NuevoArmazon crea el marco con su contenido.
func NuevoArmazon(contenido fyne.CanvasObject) *Armazon {
	a := &Armazon{Contenido: contenido}
	a.Nombre = "contenido"
	a.ExtendBaseWidget(a)
	return a
}

// AccessibilityRole: el marco agrupa.
func (a *Armazon) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// MedidaArmazon es el mínimo del marco: en la pantalla ocupa la ventana entera.
func MedidaArmazon(a *Armazon) fyne.Size {
	ancho := float32(0)
	switch {
	case a.Carril != nil: // el menú es un cajón: lo que ocupa sitio es el carril
		ancho += a.Carril.MinSize().Width
	case a.Menu != nil:
		ancho += a.Menu.MinSize().Width
	}
	if a.Panel != nil {
		ancho += AnchoPanelBase
	}
	return fyne.NewSize(ancho, 0)
}

// CreateRenderer construye el marco: fondo, velo del cajón y las tres columnas.
func (a *Armazon) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	sombra := NuevaSombra(tema.SombraXL, 0).SinInterior()
	sombra.Objeto().Hide()
	borde := canvas.NewRectangle(color.NRGBA{})
	borde.Hidden = true
	r := &armazonRenderer{
		a:     a,
		fondo: NuevoFondoSuite(v),
		// El velo del cajón SE PULSA y lo cierra, como el `onClick` del de AppShell.
		// Era un rectángulo y el toque lo atravesaba hasta el contenido de debajo.
		velo:        NuevoVelo(true, a.cerrarDesdeMando),
		sombraCajon: sombra,
		base:        canvas.NewRectangle(color.NRGBA{}),
		bordeCajon:  borde,
		marco:       nuevoMarco(),
		fondoCajon:  nuevoFondoMarco(),
	}
	r.fondoCajon.esconder()
	a.r = r
	if a.Panel != nil && a.Contenido != nil {
		r.separador = a.separadorPanel()
	}
	r.rehacer()
	return r
}

type armazonRenderer struct {
	a           *Armazon
	fondo       *FondoSuite
	velo        *Velo
	sombraCajon *Sombra
	// base es el suelo OPACO del cajón. El carril del traslúcido deja ver un punto de lo
	// que tiene debajo, que en escritorio es el fondo ambiental y en el cajón, el
	// contenido: el texto se colaba entre los rótulos del menú. La web le pone el mismo
	// color sobre `neutral-50` (`nav.bg-sidebar` por debajo de 768, appearance.css).
	base       *canvas.Rectangle
	bordeCajon *canvas.Rectangle
	fondoCajon *fondoMarco
	// marco es la forma «Marco»: el color continuo detrás del menú y la hoja en la que
	// van el panel y el contenido (ver marco.go). En Carril no se ve.
	marco     *marco
	separador *Separador
	objetos   []fyne.CanvasObject
}

// rehacer compone el árbol visual en orden de profundidad: marco y hoja abajo, contenido
// en medio, y el cajón con su velo, sombra y filete por encima.
func (r *armazonRenderer) rehacer() {
	a := r.a
	r.objetos = append([]fyne.CanvasObject{r.fondo}, r.marco.detras()...)
	if barra := a.barraMovil(); barra != nil {
		r.objetos = append(r.objetos, barra)
	}
	for _, o := range []fyne.CanvasObject{a.Panel, a.Contenido} {
		if o != nil {
			r.objetos = append(r.objetos, o)
		}
	}
	if a.Panel != nil && a.Contenido != nil {
		if r.separador == nil {
			r.separador = a.separadorPanel()
		}
		r.objetos = append(r.objetos, r.separador)
	}
	// Las máscaras de la hoja y su sombra, DESPUÉS de lo que va dentro de ella y antes
	// del menú, que va fuera.
	r.objetos = append(r.objetos, r.marco.delante()...)
	if a.Carril != nil { // bajo el velo: el cajón abierto lo tapa, como en la web
		r.objetos = append(r.objetos, a.Carril)
	}
	if a.Menu != nil {
		r.objetos = append(r.objetos, r.velo, r.sombraCajon.Objeto(), r.base)
		r.objetos = append(r.objetos, r.fondoCajon.objetos()...)
		r.objetos = append(r.objetos, a.Menu, r.bordeCajon)
	}
}

// separacionHoja es lo que la hoja de Marco se separa del borde de la ventana
// (`--sytue-sheet-gap`): nada en Carril, y nada en estrecho, donde va a sangre.
func (a *Armazon) separacionHoja(estrecha bool) float32 {
	if estrecha || !tema.EsMarco() {
		return 0
	}
	return tema.Forma("sheet-gap")
}

// colocarMarco pinta la forma Marco: el color continuo detrás de todo y la hoja desde
// `x` —donde acaba el menú— hasta lo que se separa del borde. En Carril lo quita y deja
// el lienzo de siempre. El menú deja ver el marco tanto fijo como en el cajón: en
// este último, fondoCajon conserva ese mismo fondo por encima del velo.
func (r *armazonRenderer) colocarMarco(t fyne.Size, x, arriba, separa float32, estrecha bool) {
	enMarco := tema.EsMarco()
	sinFondo := enMarco
	if l := lateralEn(r.a.Menu); l != nil && l.SinFondo != sinFondo {
		l.SinFondo = sinFondo
		l.Refresh()
	}
	if !enMarco {
		r.fondo.Show()
		r.marco.esconder()
		return
	}
	r.fondo.Hide()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	hoja := fyne.NewSize(max(t.Width-x-separa, 0), max(t.Height-arriba-separa, 0))
	if estrecha {
		hoja.Height += pieDelCajon(r.a)
	}
	r.marco.colocar(fyne.NewPos(0, 0), t, fyne.NewPos(x, arriba), hoja, estrecha, v)
}

// ponerFondoCajon conserva la continuidad de Marco bajo el menú transparente. Sólo
// pinta el tramo visible: al arrastrar, el color queda anclado a la ventana. Carril
// mantiene su suelo opaco bajo el sidebar translúcido.
func (r *armazonRenderer) ponerFondoCajon(conCajon bool, anchoVentana float32) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	enMarco := tema.EsMarco()
	pos, tam := r.a.Menu.Position(), r.a.Menu.Size()
	x := max(pos.X, 0)
	visible := max(tam.Width+min(pos.X, 0), 0)
	pie := pieDelCajon(r.a)
	if conCajon {
		tam.Height += pie
	}
	if conCajon && enMarco && visible > 0 {
		r.fondoCajon.pintarTramo(v, x, visible, anchoVentana)
		r.fondoCajon.colocar(fyne.NewPos(x, pos.Y), fyne.NewSize(visible, tam.Height))
	} else {
		r.fondoCajon.esconder()
	}
	// Un carril opaco solo necesita la base para el pie: el menú de una app acaba donde sus
	// mandos, y hasta el borde de la pantalla sigue su suelo.
	suelo := tema.Color("sidebar-bg", v)
	esconder(r.base, !conCajon || enMarco || (suelo.A == 0xff && pie == 0))
	if suelo.A != 0xff {
		suelo = tema.Color("neutral-50", v)
	}
	r.base.FillColor = suelo
	r.base.Move(r.a.Menu.Position())
	r.base.Resize(tam)
}

func (r *armazonRenderer) MinSize() fyne.Size           { return MedidaArmazon(r.a) }
func (r *armazonRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *armazonRenderer) Destroy()                     {}

// Layout reparte la ventana. Ancha: menú, panel y contenido en fila. Estrecha: la barra
// móvil va arriba a todo el ancho, panel y contenido se turnan debajo, y el menú sale
// como cajón elevado sobre su velo.
func (r *armazonRenderer) Layout(t fyne.Size) {
	defer func() { sincronizarExclusionMenuMovil(lienzoDe(r.a)) }()
	a := r.a
	defer a.enlazarCajonMovil()
	if a.AlMedir != nil && t.Width > 0 && t.Width != a.anchoMedido {
		a.anchoMedido = t.Width
		defer a.AlMedir(t.Width)
	}
	r.fondo.Resize(t)
	estrecha := t.Width < Estrecho
	if d := a.enDetalle(); d != a.detalleVisto {
		a.detalleVisto = d
		defer a.refrescarFlotantes()
	}
	// En Marco el panel y el contenido van en la HOJA, que se separa del borde derecho y
	// del de abajo (el `margin` de `.sytue-sheet`) y, sin menú a su izquierda, también de ese.
	// En estrecho llega al borde y conserva las cuatro esquinas.
	separa := a.separacionHoja(estrecha)

	esCajon := estrecha || a.Carril != nil
	if !esCajon {
		a.cerrarCajonEnAncho()
	}
	arriba := a.colocarBarraMovil(t, estrecha)
	alto := max(t.Height-arriba-separa, 0)

	// Con la barra única o cabecera limpia el armazón empieza arriba del todo y su barra ES
	// la de la suite: el cajón y el velo arrancan DEBAJO de ella (`BAJO_LA_TOPBAR`).
	desde := float32(0)
	if b, es := a.barraMovil().(*BarraMovil); es && (b.enSuite || b.ReservaDer > 0) {
		desde = arriba
	}
	x := r.colocarNavegacion(t, separa, estrecha, esCajon, desde)

	r.colocarMarco(t, x, arriba, separa, estrecha)

	verDetalle := a.Panel == nil || !estrecha || a.DetalleAbierto
	x = r.colocarPanel(t, x, arriba, alto, estrecha, verDetalle)
	if a.Contenido == nil {
		return
	}
	esconder(a.Contenido, !verDetalle)
	ancho := max(t.Width-x-separa, 0)
	if !a.Restringido {
		a.Contenido.Move(fyne.NewPos(x, arriba))
		a.Contenido.Resize(fyne.NewSize(ancho, alto))
		return
	}
	// `mx-auto w-full p-6` con `max-width: var(--container-content)`.
	util := min(ancho-2*MargenContenido, tema.AnchoContenido)
	a.Contenido.Move(fyne.NewPos(x+(ancho-util)/2, arriba+MargenContenido))
	a.Contenido.Resize(fyne.NewSize(max(util, 0), max(alto-2*MargenContenido, 0)))
}

// cerrarCajonEnAncho cierra el cajón al pasar a ancho, que es lo que hace
// `useNavDrawer`: si no, al volver a estrecho aparecía abierto sin que nadie lo
// hubiera pedido.
func (a *Armazon) cerrarCajonEnAncho() {
	if !a.CajonAbierto && !a.arrastrandoCajon && !a.cerrandoCajon {
		return
	}
	estabaAbierto := a.CajonAbierto
	a.CajonAbierto = false
	a.arrastrandoCajon = false
	a.cerrandoCajon = false
	a.entrada = 0
	if estabaAbierto && a.AlCajon != nil {
		a.AlCajon(false)
	}
}

// colocarBarraMovil prepara la barra móvil y, en estrecho, la pone arriba a todo el
// ancho; en ancho la esconde. Devuelve lo que ocupa arriba.
func (a *Armazon) colocarBarraMovil(t fyne.Size, estrecha bool) float32 {
	bm := a.barraMovil()
	if bm == nil {
		return 0
	}
	if b, es := bm.(*BarraMovil); es {
		a.prepararBarraMovil(b, estrecha)
	}
	h := bm.MinSize().Height
	ocultar := !estrecha || (a.OcultarBarraMovil != nil && a.OcultarBarraMovil())
	esconder(bm, ocultar)
	if ocultar {
		return 0
	}
	bm.Move(fyne.NewPos(0, 0))
	bm.Resize(fyne.NewSize(t.Width, h))
	return h
}

// prepararBarraMovil le dice a la barra móvil lo que depende del ancho: si hay lista, si
// se ve, el cajón y —en un teléfono con la barra de la suite encima— que va DENTRO de
// ella (la barra única), con la reserva de la entrada y el nombre del producto.
func (a *Armazon) prepararBarraMovil(b *BarraMovil, estrecha bool) {
	b.ConLista = a.Panel != nil
	b.listaVisible = a.Panel != nil && !estrecha
	b.CajonAbierto = a.CajonAbierto
	b.enSuite, b.reservaSuite, b.tituloRespaldo = false, 0, ""
	if c := lienzoDe(a); c != nil {
		a.suite = barraSuiteDe(c)
	}
	b.ReservaDer = 0
	if a.suite != nil && a.suite.cabeceraMovilLimpia && estrecha {
		b.EstiloCircular = true
		b.TituloEnLista = true
		b.ReservaDer = a.suite.anchoControlesMovilLimpia()
		b.tituloRespaldo = a.suite.Producto().NombreCorto()
		// Si el armazón llegó después de montar la barra (p. ej. al terminar de cargar
		// Calendar o Mail), avisamos al montaje para pasar de cabecera completa a superpuesta.
		if !a.suite.cabeceraConApp {
			a.suite.recolocarMontaje()
		}
	}
	b.Refresh()
}

// Las barras que configura cada app también pueden cambiar CajonAbierto y
// refrescar directamente. Comparten el mismo Escape, foco inicial, retorno y
// atenuación de botones flotantes.
func (a *Armazon) enlazarCajonMovil() {
	c := lienzoDe(a)
	if c == nil {
		return
	}
	esCajon := a.Size().Width < Estrecho || a.Carril != nil
	registrado := cajones.de(c) == a
	if esCajon && a.CajonAbierto && !registrado {
		a.tecladoCajon(true)
		a.refrescarFlotantes()
	} else if registrado && (!a.CajonAbierto || !esCajon) {
		a.tecladoCajon(false)
		a.refrescarFlotantes()
	}
}

// colocarPanel posiciona el panel de lista y su separador arrastrable, devolviendo
// la coordenada X donde empieza el detalle.
func (r *armazonRenderer) colocarPanel(t fyne.Size, x, arriba, alto float32, estrecha, verDetalle bool) float32 {
	a := r.a
	if a.Panel == nil {
		if r.separador != nil {
			esconder(r.separador, true)
		}
		return x
	}
	ancho := a.anchoPanelActual()
	if estrecha {
		ancho = t.Width
	} else {
		ancho = AcotarAnchoPanel(ancho, a.anchoHoja())
	}
	esconder(a.Panel, estrecha && verDetalle)
	a.Panel.Move(fyne.NewPos(x, arriba))
	a.Panel.Resize(fyne.NewSize(ancho, alto))
	if !estrecha {
		if r.separador != nil {
			esconder(r.separador, a.Contenido == nil)
			if a.Contenido != nil {
				r.separador.Move(fyne.NewPos(x+ancho-AnchoSeparadorPanel/2, arriba))
				r.separador.Resize(fyne.NewSize(AnchoSeparadorPanel, alto))
			}
		}
		return x + ancho
	}
	if r.separador != nil {
		esconder(r.separador, true)
	}
	return x
}

// colocarNavegacion pone el carril de iconos y el menú —fijo a la izquierda o cajón sobre
// su velo— y devuelve dónde empieza lo que va a su derecha.
func (r *armazonRenderer) colocarNavegacion(t fyne.Size, separa float32, estrecha, esCajon bool, desde float32) float32 {
	a := r.a
	x := separa
	if a.Carril != nil {
		esconder(a.Carril, estrecha)
		if !estrecha {
			x = a.Carril.MinSize().Width
			a.Carril.Move(fyne.NewPos(0, 0))
			a.Carril.Resize(fyne.NewSize(x, t.Height))
		}
	}
	if a.Menu == nil {
		return x
	}
	ancho := a.anchoCajon(t.Width, estrecha)
	conCajon := esCajon && (a.CajonAbierto || a.arrastrandoCajon || a.cerrandoCajon)
	visible := !esCajon || conCajon
	esconder(a.Menu, !visible)
	esconder(r.velo, !conCajon)
	// El cajón y su velo arrancan ARRIBA, justo bajo la barra de la suite, y tapan
	// la barra móvil, como en AppShell.tsx (`BAJO_LA_TOPBAR`): con desfase la barra
	// quedaría viva y sin velo entre la de la suite y el cajón.
	posX := float32(0)
	if visible {
		if conCajon {
			posX = min(max(a.desplazamientoCajon(true), -ancho), 0)
		}
		a.Menu.Move(fyne.NewPos(posX, desde))
		a.Menu.Resize(fyne.NewSize(ancho, t.Height-desde))
	}
	r.ponerFondoCajon(conCajon, t.Width)
	progreso := float32(0)
	if conCajon && ancho > 0 {
		progreso = min(max((ancho+posX)/ancho, 0), 1)
	}
	alto := t.Height - desde + pieDelCajon(a)
	r.colocarAdornosCajon(posX, desde, ancho, alto, progreso, conCajon)
	if !esCajon {
		return ancho
	}
	// El cajón tapa el contenido, pero el contenido sigue ocupando su sitio: al
	// cerrarlo no se recoloca nada.
	r.velo.Move(fyne.NewPos(0, desde))
	r.velo.Resize(fyne.NewSize(t.Width, alto))
	return x
}

func (r *armazonRenderer) colocarAdornosCajon(posX, desde, ancho, alto, progreso float32, conCajon bool) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	activo := conCajon && progreso > 0
	if activo {
		r.sombraCajon.Objeto().Show()
		r.sombraCajon.Ajustar(fyne.NewPos(posX, desde), fyne.NewSize(ancho, alto), v)
	} else {
		r.sombraCajon.Objeto().Hide()
	}
	conBorde := activo && ancho >= tema.Borde
	esconder(r.bordeCajon, !conBorde)
	if conBorde {
		r.bordeCajon.FillColor = colorFileteLateral(v)
		r.bordeCajon.Move(fyne.NewPos(posX+ancho-tema.Borde, desde))
		r.bordeCajon.Resize(fyne.NewSize(tema.Borde, alto))
		r.bordeCajon.Refresh()
	}
	if conCajon {
		r.velo.PonerOpacidad(progreso)
	}
}

// esconder es el `hidden` de la web: un objeto invisible no se pinta y tampoco recibe
// el puntero, que es lo que hace falta con el cajón cerrado.
func esconder(o fyne.CanvasObject, oculto bool) {
	if oculto {
		o.Hide()
		return
	}
	o.Show()
}

// Refresh repinta fondo y velo, y REHACE la disposición.
//
// Lo segundo hace falta y no es una precaución: abrir el detalle o el cajón no cambia
// el tamaño del marco, y Fyne solo llama a Layout cuando el tamaño cambia. Sin esto,
// pulsar un correo en el teléfono no enseña nada.
func (r *armazonRenderer) Refresh() {
	// Y REHACE la lista de objetos: quien cambia el menú, el panel o el contenido
	// después del primer pintado —Mail reconstruye su lateral con cada dato que llega—
	// dejaba el nuevo fuera de `Objects()`, y un objeto que no está ahí no se pinta: el
	// carril se quedaba en blanco.
	r.rehacer()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.PonerVariante(v)
	r.velo.Refresh()
	if r.separador != nil {
		r.separador.Refresh()
	}
	r.Layout(r.a.Size())
}
