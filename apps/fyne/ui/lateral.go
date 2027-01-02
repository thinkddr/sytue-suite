// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/Sidebar.tsx

import (
	"image/color"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// El menú lateral de la suite (Sidebar.tsx), con las medidas tomadas del DOM de
// producción (corporate.sytue.eu/drive y /mail, 1280×800, rem 14).
//
// Es la pieza más portada de todo el cromo —seis aplicaciones montan la misma— y por
// eso sus números están aquí y no repartidos por las pantallas:
//
//	menú          260 de ancho, SIN filete a la derecha (el carril es de color y ya se
//	              separa del contenido) → con el canalón, 232 de ancho útil
//	cabecera      `px-4 py-3`  (42 en Rooms; 52,5 en Mail, que mete un botón `h-9`)
//	cuerpo        `px-4 py-2`
//	sección       encabezado `pt-1 pr-1 pb-1.5 pl-2.5` y `mb-4` debajo
//	fila          33,25 × 232, `px-2.5 py-2`, `rounded-md`, texto 12,25/19,25 peso 500
//	entre filas   1,75 (`gap-0.5`)
//	pie           filete de 1 arriba (`sidebar-border`) y `px-4 py-2`
//
// # El CARRIL
//
// El menú es de color de arriba abajo (`sidebar-bg`), con texto claro. En la web todo lo
// que cuelga de `bg-sidebar` recibe reasignada la familia del cromo (appearance.css): el
// indicador y el relleno de los glifos pasan a ámbar, el foco a blanco y el botón
// principal a blanco con rótulo del color del carril. Fyne no tiene cascada, así que
// aquí cada pieza del menú pide el token del carril POR SU NOMBRE —`sidebar-indicator`,
// `sidebar-focus`, `sidebar-border`, `sidebar-primary`— y no el del cromo, que es el de
// la barra clara. Una pieza propia de una app que vaya dentro del menú hace lo mismo.
//
// El 33,25 sale de `max(caja del icono, caja de línea del texto) + 2 × py-2`, o sea
// `max(17,5, 19,25) + 14`. La caja del icono son los 17,5 de `h-5 w-5`, aunque el
// glifo que va dentro mida 18 y asome un cuarto de píxel por cada lado: en la web
// tampoco cuenta, porque `overflow` es visible.
var (
	canalonMenu = tema.Espacio(4)   // px-4
	rellenoMenu = tema.Espacio(2)   // py-2 del cuerpo y del pie
	cabeceraPY  = tema.Espacio(3)   // py-3 de la cabecera
	filaPY      = tema.Espacio(2)   // py-2
	huecoFilas  = tema.Espacio(0.5) // gap-0.5
	huecoFila   = tema.Espacio(2)   // gap-2 entre icono, rótulo y contador
	margenAbajo = tema.Espacio(4)   // mb-4 al final de cada sección
)

// enTinta es el `disabled:opacity-50` de lo que va SOBRE EL CARRIL: `atenuar` contra lo
// que hay detrás, que es la tinta del menú (FondoCarril) y no `surface`. Contra `surface`
// aclaraba en vez de apagar: un rótulo casi blanco al 50 % sobre blanco sigue casi
// blanco, cuando en la web se hunde hacia la tinta.
func enTinta(c color.NRGBA, inerte bool) color.NRGBA {
	return atenuar(c, inerte, FondoCarril(tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
}

// TokenCarril es el token del color que hay DETRÁS de lo que va en el menú lateral. Es para
// quien compone sobre él o necesita una caja de su color.
const TokenCarril = "sidebar-bg"

// FondoCarril es el color de TokenCarril en ese tema.
func FondoCarril(v tema.Variante) color.NRGBA { return tema.Color(TokenCarril, v) }

// RellenoNav es el relleno horizontal de un ítem del menú, `px-[var(--sytue-nav-pad)]`.
// Lo comparte el rótulo de la sección, que cae
// en la misma vertical.
func RellenoNav() float32 { return tema.Forma("nav-pad") }

// BordeSobre es el borde `nombre` compuesto sobre el fondo `fondo`, que es donde lo pinta
// la web: un `rgba` de tinta —el alfa es del token— sobre lo que tenga detrás.
// `tema.Color` da los bordes aplanados sobre `surface`, y eso solo acierta sobre
// `surface`. Se midió el 2026-09-27 en oscuro, con la paleta de entonces: el pie de los
// diálogos y el separador de los menús, sobre `surface-raised`, salían #243339 donde la
// web pintaba #2a3b44 (Δ 11); el filete de la cabecera del ERP y el de las columnas de
// Drive, sobre `bg`, #2d3b42 donde la web pintaba #263035 (Δ 13). Con los tres grises
// del ADR 0092 la diferencia es de cuatro a seis niveles, y se sigue viendo.
func BordeSobre(nombre, fondo string, v tema.Variante) color.NRGBA {
	relleno := tema.Color(fondo, v)
	if relleno.A != 0xff {
		return tokens.SobreConAlfa(tokens.Crudo(nombre, v), relleno)
	}
	return tokens.SobreSRGB(tokens.Crudo(nombre, v), relleno)
}

// BordeConOpacidad es el `border-<nombre>/N` de Tailwind (`divide-border/60`): la tinta
// CRUDA del token con su alfa por `opacidad`, compuesta sobre `fondo`, que es lo que hay
// detrás de la línea. Chromium guarda el .14 de `border` como 36/255 y el modificador lo
// multiplica sin redondear (,0847), así que se aplana de una vez con `Aplanar`: con
// `ConAlfa` y luego `SobreSRGB` se cuantiza dos veces a byte y se va a un 8,6 %, que ya es
// un nivel. Sobre un fondo translúcido (o transparente: «lo que haya detrás») conserva el
// alfa combinado y la compone el pintor.
//
// Estaba escrito en Drive, Docus, Rooms, Notes, Mail, Contacts, «Compartir» y aquí, y la
// mitad partía del borde YA aplanado sobre `surface` y lo pintaba al 60 %, que solo
// acierta encima de `surface`.
func BordeConOpacidad(nombre string, opacidad float64, fondo color.NRGBA, v tema.Variante) color.NRGBA {
	crudo := tokens.Crudo(nombre, v)
	if fondo.A != 0xff {
		return tokens.SobreConAlfa(tokens.ConAlfa(crudo, opacidad), fondo)
	}
	return tokens.Aplanar(crudo, float64(crudo.A)/255*opacidad, fondo)
}

// Medidas de las piezas de dentro de una fila.
const (
	// CajaIcono es `grid h-5 w-5`: el hueco que el icono ocupa en el layout.
	CajaIcono float32 = 1.25 * tema.Rem
	// GlifoMenu es el `size={18}` del icono que va dentro de esa caja, y el alto que
	// manda en la fila COMPACTA, que no lleva caja: ahí el glifo es el elemento más
	// alto y por eso la fila mide 28,5 y no los 26,25 que daría su texto.
	GlifoMenu float32 = 18
	// PuntoEtiqueta es `h-2.5 w-2.5`: el punto de color de una etiqueta de correo,
	// centrado en la caja del icono.
	PuntoEtiqueta float32 = 0.625 * tema.Rem
	// AroPuntoEtiqueta es su `ring-[1.5px]`.
	AroPuntoEtiqueta float32 = 1.5
	// AltoContador es el `h-[18px] min-w-[18px]` de `<Badge count>`.
	AltoContador float32 = 18
)

// AnchoUtilMenu es el ancho que le queda a una fila dentro del menú desplegado: los
// 260 del carril menos el canalón de los dos lados: 232. Eran 231 mientras el menú llevó
// su filete a la derecha.
const AnchoUtilMenu = tema.AnchoLateral - 2*4*0.25*tema.Rem

// Lateral es el `<nav>` de Sidebar.tsx: el carril de tinta de 260 que se pliega a 64.
//
// El cuerpo desplaza como `overflow-y-auto` en la web: cabecera y pie conservan su
// sitio al girar un teléfono. Si la app ya aporta un Scroll, se reutiliza.
//
// # Este menú es de UNA aplicación
//
// Cada producto de la suite es una aplicación independiente también en escritorio y en
// móvil, así que aquí dentro solo van destinos de la app que lo monta. Una fila que
// lleve a OTRO producto —Drive abriendo un documento en Docs— no navega dentro de este
// proceso: su `AlPulsar` delega en el sistema por el camino de los deep links, igual
// que en la web sería ir a otro subdominio. La costura es justo esa función, y no hay
// nada aquí que aloje dos productos a la vez.
type Lateral struct {
	pulsable
	// sinParada: el menú no es una parada de Tab; el foco se le da por código al abrir
	// el cajón.
	sinParada

	// Cabecera es lo que va arriba con `px-4 py-3`: la marca de la app, el botón de
	// «Redactar». Puede ser nil.
	Cabecera fyne.CanvasObject
	// Cuerpo es la lista de secciones, con `px-4 py-2`. Se lleva el alto que sobra.
	Cuerpo fyne.CanvasObject
	// Pie va debajo de un filete, con `px-4 py-2`. Puede ser nil.
	Pie fyne.CanvasObject
	// Plegado es el carril estrecho de 64 (`data-collapsed`).
	Plegado bool
}

var _ fyne.Widget = (*Lateral)(nil)

// NuevoLateral crea el menú con su cuerpo. El nombre accesible es el `aria-label` del
// `<nav>`; la app lo pasa YA TRADUCIDO, porque el idioma es suyo y no de un widget.
func NuevoLateral(nombre string, cuerpo fyne.CanvasObject) *Lateral {
	l := &Lateral{Cuerpo: cuerpo}
	l.Nombre = nombre
	l.ExtendBaseWidget(l)
	return l
}

// ConCabecera pone el botón principal del menú y LO MARCA como «sobre cromo», que es
// lo que hace `Sidebar.tsx` reasignando `--color-primary` para todo lo que cuelga de
// él: en tema claro `primary` es la misma tinta que el fondo del carril, así que sin
// esto el botón de «Redactar» es texto suelto sobre tinta hasta pasarle el ratón.
//
// Lo pone el MENÚ y no cada app a propósito: seis apps repitiendo la variante es como
// se pierde en la séptima.
//
// Y le pone el aro BLANCO del carril, que en la web también pone el menú: la cabecera de
// `Sidebar.tsx` cambia `--sytue-focus-ring` en su hijo directo con aro de botón. El
// color de foco del tema no se ve sobre el carril.
func (l *Lateral) ConCabecera(b *Boton) *Lateral {
	if b != nil {
		b.SobreCromo, b.TokenAro = true, "sidebar-focus"
		if accion := b.AlPulsar; accion != nil {
			b.AlPulsar = func() {
				cerrarCajonMovil(b)
				accion()
			}
		}
	}
	l.Cabecera = b
	return l
}

// cerrarCajonMovil cierra el cajón abierto del armazón que contiene este control al
// elegir un destino o la acción principal del menú, como el delegador de `<aside>` en
// AppShell.tsx: en móvil el cajón tapa la pantalla y la vista nueva quedaría detrás.
func cerrarCajonMovil(o fyne.CanvasObject) {
	c := lienzoDe(o)
	if c == nil {
		return
	}
	if a := cajonDe(c); a != nil && a.CajonAbierto {
		a.cerrarDesdeMando()
	}
}

// azulSobreTinta es la otra mitad de esa reasignación: en la web `--color-primary`
// cambia para TODO lo que cuelga del `<nav>`, no solo para la cabecera. Así que cada
// botón PRINCIPAL del cuerpo o del pie —el «Reintentar» de un error de carpetas, el
// «Mejorar el plan» junto al medidor— pasa también al primario del carril, blanco con el
// rótulo de su color. El fantasma no usa `primary` de relleno, y en la web tampoco
// cambia; el secundario tampoco desde que es de contorno (`bg-surface text-text`, que la
// reasignación no toca).
//
// Se recorre el árbol del menú: contenedores, desplazadores y las
// piezas del lateral que dicen sus hijos.
//
// ponytail: solo `Boton`; el conmutador y la casilla también pintan `primary` y no se
// marcan, porque ningún menú de la suite los lleva. Y un widget propio de una app que no
// declare sus hijos corta el recorrido, como en el cajón.
func azulSobreTinta(o fyne.CanvasObject) {
	switch v := o.(type) {
	case nil:
	case *Boton:
		if v.Variante == Primario && !v.SobreCromo {
			v.SobreCromo = true
			v.Refresh()
		}
	case *fyne.Container:
		for _, h := range v.Objects {
			azulSobreTinta(h)
		}
	case *container.Scroll:
		azulSobreTinta(v.Content)
	case conHijos:
		for _, h := range v.hijosDeCajon() {
			azulSobreTinta(h)
		}
	}
}

// AccessibilityRole: el menú es una región, no un botón. Fyne no tiene rol de
// navegación, así que se anuncia como contenedor —pero CON su nombre, que es lo que un
// `*fyne.Container` a secas no puede dar.
func (l *Lateral) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// AnchoMenu es lo que mide el carril según esté desplegado o plegado.
func AnchoMenu(plegado bool) float32 {
	if plegado {
		return tema.LateralPlegado
	}
	return tema.AnchoLateral
}

// MedidaLateral es lo que ocupa el menú: ancho de token y, de alto, lo que suman sus
// tres franjas. En la pantalla se estira a todo lo alto; esto es su mínimo.
func MedidaLateral(l *Lateral) fyne.Size {
	alto := alto(l.Cuerpo) + 2*rellenoMenu
	if l.Cabecera != nil {
		alto += l.Cabecera.MinSize().Height + 2*cabeceraPY
	}
	if l.Pie != nil {
		alto += tema.Borde + l.Pie.MinSize().Height + 2*rellenoMenu
	}
	return fyne.NewSize(AnchoMenu(l.Plegado), alto)
}

func alto(o fyne.CanvasObject) float32 {
	if o == nil {
		return 0
	}
	return o.MinSize().Height
}

// CreateRenderer construye la geometría: el fondo de color y las franjas.
func (l *Lateral) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &lateralRenderer{
		l:     l,
		fondo: canvas.NewRectangle(tema.Color("sidebar-bg", v)),
	}
	r.objetos = []fyne.CanvasObject{r.fondo}
	for _, o := range []fyne.CanvasObject{l.Cabecera, r.cuerpo(), l.Pie} {
		if o != nil {
			r.objetos = append(r.objetos, o)
		}
	}
	if l.Pie != nil {
		r.filetePie = canvas.NewRectangle(colorFileteLateral(v))
		r.objetos = append(r.objetos, r.filetePie)
	}
	azulSobreTinta(l)
	return r
}

type lateralRenderer struct {
	l                *Lateral
	fondo, filetePie *canvas.Rectangle
	objetos          []fyne.CanvasObject
	desplaza         *container.Scroll
	pieDesplaza      *container.Scroll
}

func (r *lateralRenderer) pie(desborda bool) fyne.CanvasObject {
	o := r.l.Pie
	if o == nil {
		return nil
	}
	if !desborda {
		if r.pieDesplaza != nil {
			r.pieDesplaza.Content = nil
		}
		return o
	}
	if s, ya := o.(*container.Scroll); ya {
		alCanalDeLaBarra(s)
		RevelarFocoEnScroll(s, s.Content)
		return s
	}
	if r.pieDesplaza == nil {
		r.pieDesplaza = container.NewVScroll(o)
	} else if dentroDelCanal(r.pieDesplaza.Content) != o {
		r.pieDesplaza.Content = o
		r.pieDesplaza.Offset = fyne.Position{}
		r.pieDesplaza.Refresh()
	}
	alCanalDeLaBarra(r.pieDesplaza)
	RevelarFocoEnScroll(r.pieDesplaza, r.pieDesplaza.Content)
	return r.pieDesplaza
}

func (r *lateralRenderer) cuerpo() fyne.CanvasObject {
	o := r.l.Cuerpo
	if o == nil {
		return nil
	}
	if s, ya := o.(*container.Scroll); ya {
		alCanalDeLaBarra(s)
		RevelarFocoEnScroll(s, s.Content)
		return s
	}
	if r.desplaza == nil {
		r.desplaza = container.NewVScroll(o)
	} else if dentroDelCanal(r.desplaza.Content) != o {
		r.desplaza.Content = o
		r.desplaza.Offset = fyne.Position{}
		r.desplaza.Refresh()
	}
	alCanalDeLaBarra(r.desplaza)
	RevelarFocoEnScroll(r.desplaza, r.desplaza.Content)
	return r.desplaza
}

// cuerpoEnElCanal es el contenido del cuerpo que desplaza: tan ancho como lo que se ve
// menos el canalón derecho, que es donde va la barra.
//
// En la web el cuerpo es `overflow-y-auto px-4`: la barra se pinta en el borde del
// carril, DENTRO del relleno, y lo de dentro tiene `min-w-0` hasta el último rótulo.
// Aquí el desplazador iba dentro de los dos canalones y su contenido medía lo que
// pidiera la fila más ancha, así que en el cajón del teléfono —más estrecho que los 260
// del carril— la barra se pintaba ENCIMA de los contadores («2» cortado en Recibidos),
// una dirección larga se salía por la derecha y con ella los galones y los contadores
// de todas las filas. Ahora el desplazador llega al borde (la barra cae en el canalón,
// lejos de los contadores) y el contenido no pide ancho: se queda con el que hay y cada
// fila recorta su rótulo.
type cuerpoEnElCanal struct{ der float32 }

func (c cuerpoEnElCanal) MinSize(objetos []fyne.CanvasObject) fyne.Size {
	if len(objetos) == 0 || !objetos[0].Visible() {
		return fyne.Size{}
	}
	return fyne.NewSize(0, objetos[0].MinSize().Height)
}

func (c cuerpoEnElCanal) Layout(objetos []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objetos {
		o.Move(fyne.Position{})
		o.Resize(fyne.NewSize(max(t.Width-c.der, 0), t.Height))
	}
}

// alCanalDeLaBarra envuelve, una sola vez, el contenido del desplazador del cuerpo, y
// lo deja SOLO en vertical: un lateral nunca desplaza de lado (el `overflow-x-hidden`
// de Sidebar.tsx). Si una app monta su cuerpo con `container.NewScroll`, aquí deja de
// desplazar en horizontal y su contenido se ajusta al ancho del menú.
func alCanalDeLaBarra(s *container.Scroll) {
	if s.Direction != container.ScrollVerticalOnly {
		s.Direction = container.ScrollVerticalOnly
		s.Offset.X = 0
	}
	if c, ya := s.Content.(*fyne.Container); ya {
		if _, es := c.Layout.(cuerpoEnElCanal); es {
			return
		}
	}
	if s.Content != nil {
		s.Content = container.New(cuerpoEnElCanal{der: canalonMenu}, s.Content)
		// Sin esto, un desplazable ya pintado sigue enseñando el contenido de antes cuando
		// la app le cambia el cuerpo (Mail se quedaba en «No hay carpetas»).
		s.Refresh()
	}
}

// dentroDelCanal es lo que la app puso de cuerpo, sin el envoltorio del canal.
func dentroDelCanal(o fyne.CanvasObject) fyne.CanvasObject {
	if c, es := o.(*fyne.Container); es && len(c.Objects) == 1 {
		if _, canal := c.Layout.(cuerpoEnElCanal); canal {
			return c.Objects[0]
		}
	}
	return o
}

func (r *lateralRenderer) MinSize() fyne.Size           { return MedidaLateral(r.l) }
func (r *lateralRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *lateralRenderer) Destroy()                     {}

// Layout reparte el alto: cabecera y pie piden el suyo y el cuerpo se queda el resto,
// que es el `flex-1 min-h-0` de la web.
func (r *lateralRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t.AddWidthHeight(0, pieDelCajon(r.l)))

	// Sin filete a la derecha: 232 de útil con los 260 del carril.
	ancho := max(t.Width-2*canalonMenu, 0)
	r.objetos = []fyne.CanvasObject{r.fondo}
	y := float32(0)
	if r.l.Cabecera != nil {
		h := r.l.Cabecera.MinSize().Height
		r.l.Cabecera.Move(fyne.NewPos(canalonMenu, y+cabeceraPY))
		r.l.Cabecera.Resize(fyne.NewSize(ancho, h))
		r.objetos = append(r.objetos, r.l.Cabecera)
		y += h + 2*cabeceraPY
	}
	abajo := t.Height
	var pieObj fyne.CanvasObject
	if r.l.Pie != nil {
		if r.filetePie == nil {
			v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
			r.filetePie = canvas.NewRectangle(colorFileteLateral(v))
		}
		h := r.l.Pie.MinSize().Height
		exterior := h + 2*rellenoMenu + tema.Borde
		// `max-h-[60%] overflow-y-auto` de Sidebar.tsx: en una ventana baja (landscape
		// móvil) el pie no puede comerse el carril ni quedar cortado por abajo.
		topePie := t.Height * 0.6
		desbordaPie := t.Height > 0 && exterior > topePie
		altoPie := h
		anchoPie := ancho
		if desbordaPie {
			altoPie = max(topePie-2*rellenoMenu-tema.Borde, 0)
			anchoPie = ancho + canalonMenu
		}
		pieObj = r.pie(desbordaPie)
		abajo -= altoPie + 2*rellenoMenu
		r.filetePie.Move(fyne.NewPos(0, abajo-tema.Borde))
		r.filetePie.Resize(fyne.NewSize(t.Width, tema.Borde))
		pieObj.Move(fyne.NewPos(canalonMenu, abajo+rellenoMenu))
		pieObj.Resize(fyne.NewSize(anchoPie, altoPie))
		abajo -= tema.Borde
	}
	if cuerpo := r.cuerpo(); cuerpo != nil {
		// Hasta el borde derecho: el canalón de ese lado es el de la barra
		// (`cuerpoEnElCanal`), y el contenido sigue midiendo `ancho`.
		cuerpo.Move(fyne.NewPos(canalonMenu, y+rellenoMenu))
		cuerpo.Resize(fyne.NewSize(ancho+canalonMenu, max(abajo-y-2*rellenoMenu, 0)))
		r.objetos = append(r.objetos, cuerpo)
		s, _ := cuerpo.(*container.Scroll)
		if RevelarFocoEnScroll(s, r.l.Cuerpo) {
			MostrarFoco(s, lienzoDe(r.l), 0)
		}
	}
	// El orden de Tab sigue cabecera, destinos y cuenta, aunque el pie se mida
	// antes para reservarle su sitio fuera del desplazamiento.
	if pieObj != nil {
		r.objetos = append(r.objetos, pieObj, r.filetePie)
	}
}

// Refresh repinta con los colores del tema actual, y vuelve a marcar en azul lo que se
// haya colgado después (Mail rehace su cuerpo con cada dato).
func (r *lateralRenderer) Refresh() {
	azulSobreTinta(r.l)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("sidebar-bg", v)
	r.fondo.Refresh()
	if r.filetePie != nil {
		r.filetePie.FillColor = colorFileteLateral(v)
		r.filetePie.Refresh()
	}
	r.Layout(r.l.Size())
}

func colorFileteLateral(v tema.Variante) color.NRGBA {
	return BordeSobre("sidebar-border", TokenCarril, v)
}

// SeccionLateral es SidebarSection: un rótulo en versalitas, sus filas separadas por
// 1,75, y 14 de aire debajo.
//
// El rótulo se pliega si lleva AlPlegar, y entonces gana un galón delante. Cuando está
// plegada no pinta sus filas pero SÍ conserva el `mb-4`, como la web.
type SeccionLateral struct {
	pulsable

	// Titulo es el rótulo en versalitas. Vacío, no hay encabezado.
	Titulo string
	// Delantero va a la IZQUIERDA del título en el encabezado (p. ej. el asa de arrastre
	// `grip` de CategorySection.tsx en móvil). nil: nada.
	Delantero fyne.CanvasObject
	// Acciones son los botones del encabezado, a la derecha del rótulo: la rueda de
	// «gestionar carpetas», el «＋» de una categoría nueva. Van con AccionLateral.
	Acciones []fyne.CanvasObject
	// Filas son los elementos de la sección.
	Filas []fyne.CanvasObject
	// AlPlegar convierte el rótulo en el botón que pliega. nil: la sección se ve
	// siempre y el rótulo no es pulsable.
	AlPlegar func()
	// Abierta solo cuenta con AlPlegar.
	Abierta bool
	// Plegado es el carril estrecho: sin rótulo, como en la web.
	Plegado bool

	plegador *Plegador // el rótulo pulsable, para el Tab del cajón
	// AccionesAlPasar esconde las acciones hasta que el puntero pasa por el encabezado
	// o una de ellas tiene el foco: el `opacity-0 group-hover/cat:opacity-100
	// group-focus-within/cat:opacity-100` de las categorías de Sytue Rooms. En un
	// teléfono se ven siempre (`pointer-coarse:opacity-100`). Siguen en su sitio y
	// enfocables: solo se apaga el glifo, como el `opacity-0` de la web.
	AccionesAlPasar bool
	enCabecera      bool
	// Diana es el `ring-2 ring-indicator ring-inset rounded-md` de la sección sobre la
	// que se soltaría lo que se está arrastrando (un canal o una categoría de Rooms). El
	// `mb-4` queda fuera del aro, como en la web.
	Diana bool
}

// MouseIn, MouseMoved y MouseOut siguen si el puntero está sobre el ENCABEZADO: la
// web mira el `group/cat` de su fila de título, no la sección entera.
func (s *SeccionLateral) MouseIn(e *desktop.MouseEvent) {
	s.pulsable.MouseIn(e)
	s.mirarCabecera(e)
}

func (s *SeccionLateral) MouseMoved(e *desktop.MouseEvent) { s.mirarCabecera(e) }

func (s *SeccionLateral) MouseOut() {
	s.enCabecera = false
	s.pulsable.MouseOut()
}

func (s *SeccionLateral) mirarCabecera(e *desktop.MouseEvent) {
	en := e != nil && e.Position.Y < AltoEncabezadoSeccion(s)
	if en != s.enCabecera {
		s.enCabecera = en
		s.Refresh()
	}
}

// accionesVisibles dice si las acciones se ven ahora.
func (s *SeccionLateral) accionesVisibles() bool {
	if !s.AccionesAlPasar || EsTactil() || s.enCabecera {
		return true
	}
	if p := s.plegador; p != nil && (p.encima || p.enfocado) {
		return true
	}
	for _, o := range s.Acciones {
		if a, es := o.(*AccionLateral); es && (a.encima || a.enfocado) {
			return true
		}
	}
	return false
}

var _ fyne.Widget = (*SeccionLateral)(nil)

// hijosDeCajon son los controles de la sección: el rótulo plegable, las acciones y las
// filas.
func (s *SeccionLateral) hijosDeCajon() []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(s.Acciones)+len(s.Filas)+2)
	if s.Delantero != nil {
		out = append(out, s.Delantero)
	}
	out = append(out, s.Acciones...)
	if s.plegador != nil {
		out = append(out, s.plegador)
	}
	return append(out, s.Filas...)
}

// hijosDeCajon son la cabecera, el cuerpo y el pie del menú.
func (l *Lateral) hijosDeCajon() []fyne.CanvasObject {
	return []fyne.CanvasObject{l.Cabecera, l.Cuerpo, l.Pie}
}

// NuevaSeccionLateral crea una sección fija (sin plegar) con su rótulo y sus filas.
func NuevaSeccionLateral(titulo string, filas ...fyne.CanvasObject) *SeccionLateral {
	s := &SeccionLateral{Titulo: titulo, Filas: filas, Abierta: true}
	s.Nombre = titulo
	s.ExtendBaseWidget(s)
	return s
}

// SeccionLateralArrastrable es la sección cuya CABECERA se arrastra (el `draggable` de
// la fila del título de CategorySection.tsx): las categorías propias de Sytue Rooms, que
// se reordenan soltándolas sobre otra. Un arrastre que empieza en una fila no es de la
// sección y se ignora; las filas que se arrastran solas (un canal) lo reciben ellas.
type SeccionLateralArrastrable struct {
	SeccionLateral
	// AlArrastrar recibe el punto ABSOLUTO bajo el puntero; AlSoltar se llama al soltar.
	AlArrastrar func(fyne.Position)
	AlSoltar    func()

	arrastrando, ajeno bool
}

var _ fyne.Draggable = (*SeccionLateralArrastrable)(nil)

// NuevaSeccionLateralArrastrable es NuevaSeccionLateral que se arrastra por su cabecera.
func NuevaSeccionLateralArrastrable(titulo string, filas ...fyne.CanvasObject) *SeccionLateralArrastrable {
	s := &SeccionLateralArrastrable{Titulo: titulo, Filas: filas, Abierta: true}
	s.Nombre = titulo
	s.ExtendBaseWidget(s)
	return s
}

// Dragged sigue al puntero si el arrastre empezó en la cabecera.
func (s *SeccionLateralArrastrable) Dragged(e *fyne.DragEvent) {
	if !s.arrastrando && !s.ajeno {
		inicio := e.Position.Subtract(e.Dragged)
		s.ajeno = inicio.Y >= AltoEncabezadoSeccion(&s.SeccionLateral)
		s.arrastrando = !s.ajeno
	}
	if s.arrastrando && s.AlArrastrar != nil {
		s.AlArrastrar(e.AbsolutePosition)
	}
}

// DragEnd suelta la sección donde esté el puntero.
func (s *SeccionLateralArrastrable) DragEnd() {
	if s.arrastrando && s.AlSoltar != nil {
		s.AlSoltar()
	}
	s.arrastrando, s.ajeno = false, false
}

// AccessibilityRole: una sección agrupa, no se pulsa. El rótulo plegable sí se anuncia
// como botón, y es un widget aparte.
func (s *SeccionLateral) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

// AltoEncabezadoSeccion es lo que ocupa la línea del rótulo con su `pt-1 pb-1.5`. Con
// acciones manda el botón (24) y no el rótulo (14), que es la razón de que un menú con
// rueda de ajustes tenga las secciones más altas que otro sin ella.
func AltoEncabezadoSeccion(s *SeccionLateral) float32 {
	if s.Titulo == "" || s.Plegado {
		return 0
	}
	h := tema.TextoXS.Linea
	if len(s.Acciones) > 0 {
		h = max(h, LadoAccionLateral)
	}
	if s.Delantero != nil {
		h = max(h, s.Delantero.MinSize().Height)
	}
	return tema.Espacio(1) + h + tema.Espacio(1.5)
}

// MedidaSeccion es lo que ocupa la sección entera, `mb-4` incluido.
func MedidaSeccion(s *SeccionLateral) fyne.Size {
	alto := AltoEncabezadoSeccion(s) + margenAbajo
	ancho := float32(0)
	if s.AlPlegar == nil || s.Abierta {
		for i, f := range s.Filas {
			if i > 0 {
				alto += huecoFilas
			}
			m := f.MinSize()
			alto += m.Height
			ancho = max(ancho, m.Width)
		}
	}
	return fyne.NewSize(ancho, alto)
}

// CreateRenderer construye el encabezado y deja las filas tal cual.
func (s *SeccionLateral) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// El aro de la diana va DEBAJO de todo: `box-shadow inset` se pinta sobre el fondo
	// de la sección y bajo sus hijos.
	diana := canvas.NewRectangle(color.NRGBA{})
	diana.StrokeColor, diana.StrokeWidth, diana.CornerRadius = tema.Color("sidebar-indicator", v), 2, tema.RadioMD
	r := &seccionRenderer{s: s, diana: diana, objetos: []fyne.CanvasObject{diana}}
	if s.Titulo != "" && !s.Plegado {
		if s.Delantero != nil {
			r.objetos = append(r.objetos, s.Delantero)
		}
		if s.AlPlegar != nil {
			r.plegador = nuevoPlegador(s)
			r.plegador.alCambio = s.Refresh
			s.plegador = r.plegador
			r.objetos = append(r.objetos, r.plegador)
		} else {
			r.rotulo = NuevoVersal(s.Titulo, tema.TextoXS, SemiNegrita, tema.Color("sidebar-fg-muted", v))
			r.objetos = append(r.objetos, r.rotulo.Objetos()...)
		}
		r.objetos = append(r.objetos, s.Acciones...)
	}
	r.objetos = append(r.objetos, s.Filas...)
	return r
}

type seccionRenderer struct {
	s        *SeccionLateral
	diana    *canvas.Rectangle
	rotulo   *Versal
	plegador *Plegador
	objetos  []fyne.CanvasObject
}

func (r *seccionRenderer) MinSize() fyne.Size           { return MedidaSeccion(r.s) }
func (r *seccionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *seccionRenderer) Destroy()                     {}

// Layout coloca encabezado y filas. Las filas ocupan TODO el ancho, que es el
// `flex flex-col` con `items-stretch` de la web.
func (r *seccionRenderer) Layout(t fyne.Size) {
	s := r.s
	// El trazo de Fyne va centrado en el contorno: 2 px hacia dentro son un rectángulo
	// metido 1 px con trazo de 2.
	r.diana.Hidden = !s.Diana
	r.diana.Move(fyne.NewPos(1, 1))
	r.diana.Resize(fyne.NewSize(max(t.Width-2, 0), max(t.Height-margenAbajo-2, 0)))
	y := AltoEncabezadoSeccion(s)
	if y > 0 {
		// pt-1 pr-1 pb-1.5 pl-2.5: el rótulo cae bajo el icono de las filas.
		linea := y - tema.Espacio(1) - tema.Espacio(1.5)
		inicio := RellenoNav()
		if s.Delantero != nil {
			m := s.Delantero.MinSize()
			s.Delantero.Move(fyne.NewPos(0, tema.Espacio(1)+(linea-m.Height)/2))
			s.Delantero.Resize(m)
			inicio = m.Width + tema.Espacio(1)
		}
		x := t.Width - tema.Espacio(1)
		for _, v := range slices.Backward(s.Acciones) {
			m := v.MinSize()
			x -= m.Width
			v.Move(fyne.NewPos(x, tema.Espacio(1)+(linea-m.Height)/2))
			v.Resize(m)
			x -= tema.Espacio(0.5) // gap-0.5 entre acciones
		}
		// El título fijo y el plegable de escritorio comparten la separación
		// hasta la primera acción.
		if len(s.Acciones) > 0 && (r.plegador == nil || !EsTactil()) {
			x += tema.Espacio(0.5) - tema.Espacio(2)
		}
		switch {
		case r.plegador != nil:
			m := r.plegador.MinSize()
			// `-ml-1 pl-1`: el galón se sale un paso a la izquierda para que la
			// primera letra caiga donde caería sin él. Y `min-h-[24px] -my-[5px]`: el
			// rótulo solo mide su línea (14) y es un botón, así que su zona pulsable
			// crece a los 24 de WCAG 2.5.8 y devuelve los 10 px con el margen; la
			// cabecera mide lo mismo que antes (web, PR #836).
			// Y `items-center`: la caja de 14 que deja el margen negativo se centra en
			// la línea, que con acciones mide 24.
			// Con el dedo la zona es de 44 y sigue saliéndose por igual: la cabecera no
			// crece (`pointer-coarse:min-h` con su `-my-[15px]`).
			alto := max(m.Height, SueloTactil(LadoIconoSM))
			px := max(inicio-tema.Espacio(1), 0)
			if s.Delantero != nil {
				px = inicio
			}
			r.plegador.Move(fyne.NewPos(px, tema.Espacio(1)+(linea-alto)/2))
			r.plegador.Resize(fyne.NewSize(min(m.Width, max(x-px, 0)), alto))
		case r.rotulo != nil:
			// `flex items-center`: con acciones la línea mide 24 y el rótulo va en su
			// centro, no arriba. Salía 5 px alto en las secciones con rueda o «+».
			r.rotulo.Colocar(inicio, tema.Espacio(1)+(linea-tema.TextoXS.Linea)/2)
			// `min-w-0 truncate`, con el `gap-2` hasta las acciones: en el cajón del
			// teléfono «CUENTAS DE CORREO EXTERNAS» llegaba al borde y se salía.
			r.rotulo.Recortar(x - inicio)
		}
	}
	if s.AlPlegar != nil && !s.Abierta {
		// ESCONDER, no encoger. Redimensionar a 0×0 es lo que había y no basta: un
		// `canvas.Text` a cero sigue pintando su cadena entera —el pintor no lo recorta
		// a la caja del objeto—, así que la lista de ajustes de Sytue Mail se veía
		// completa debajo del rótulo plegado. El `mb-4` se conserva igual, que lo pone
		// `MedidaSeccion` y no las filas.
		for _, f := range s.Filas {
			f.Hide()
		}
		return
	}
	for i, f := range s.Filas {
		f.Show()
		if i > 0 {
			y += huecoFilas
		}
		h := f.MinSize().Height
		f.Move(fyne.NewPos(0, y))
		f.Resize(fyne.NewSize(t.Width, h))
		y += h
	}
}

// Refresh repinta el rótulo y rehace la disposición: plegar una sección no cambia el
// tamaño que Fyne le dio, y sin el Layout las filas se quedarían donde estaban.
func (r *seccionRenderer) Refresh() {
	r.diana.StrokeColor = tema.Color("sidebar-indicator", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.diana.Refresh()
	r.Layout(r.s.Size())
	ver := r.s.accionesVisibles()
	for _, o := range r.s.Acciones {
		if a, es := o.(*AccionLateral); es {
			a.alCambio = r.s.Refresh
			if a.apagada == ver {
				a.apagada = !ver
				a.Refresh()
			}
		}
	}
	if r.rotulo == nil {
		return
	}
	r.rotulo.Pintar(tema.Color("sidebar-fg-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
}

// RamaLateral es lo que cambia en una fila del ÁRBOL del menú (NotebookTree.tsx): la
// sangría la pone el nivel en vez del canalón fijo, el relleno vertical es menor, y la
// fila activa se tiñe entera SIN la barra de cobre —la web no la pinta ahí, y con ella
// dos niveles seguidos parecían dos secciones distintas—.
//
// Los dos números no se declaran aquí porque no son del menú sino del árbol de cada
// app: Notepads usa `py-1.5` y `0,5 + (nivel−1) × 0,85 rem` para un cuaderno, y `py-1`
// con `0,75 + nivel × 0,85 rem` para la nota que cuelga de él.
type RamaLateral struct {
	// Sangria es el relleno izquierdo de este nivel.
	Sangria float32
	// RellenoY es el `py-*` de la rama.
	RellenoY float32
	// Hoja atenúa el texto y, al estar activa, deja el fondo al 60 %.
	Hoja bool
	// CajaIcono es el hueco que ocupa la marca de la izquierda. Cero: los 17,5 de
	// `h-5 w-5` del menú.
	//
	// Una rama NO siempre envuelve su glifo en esa caja: la nota que cuelga de un
	// cuaderno en Notepads lleva un `<Glyph size={12}>` suelto, y con los 17,5 la fila
	// salía 24,5 donde producción mide 21. El alto de una fila es
	// `max(caja de línea, caja del icono, cola) + 2 × py`, así que este número entra
	// directo en la medida.
	CajaIcono float32
	// Cola es lo que va pegado al borde derecho de la rama, a su medida mínima: en
	// Notepads son el distintivo de visibilidad, el contador y los dos botones de
	// acción que aparecen al pasar por encima.
	//
	// No es `Contador`, que es el `<Badge count>` de 18 del menú de Mail. Y ENTRA EN EL
	// ALTO: los dos botones de acción del árbol de cuadernos son `p-1` sobre un icono
	// de 13, o sea 20, y son EXACTAMENTE los 0,75 que separan los 29,75 que dan
	// `py-1.5` + `text-base` de los 30,5 medidos en producción el 2026-09-21. Van en el
	// layout aunque estén a `opacity-0`, que es lo que hace que la fila no cambie de
	// alto al pasar el ratón.
	Cola fyne.CanvasObject
	// ColaAlPasar es la PARTE de la cola que solo se ve al pasar por encima o al
	// enfocar la fila: el `opacity-0 group-hover:opacity-100` de la web, que envuelve
	// los botones de acción y NO el contador ni el distintivo de visibilidad.
	//
	// Tiene que ser un hijo de `Cola` —esta fila solo lo muestra y lo oculta— y la
	// medida de `Cola` tiene que contarlo AUNQUE ESTÉ OCULTO, o la fila daría un salto
	// de alto cada vez que el ratón la cruza. En la web es `opacity-0` y no
	// `display:none` por exactamente lo mismo, y de ahí salen los 0,75 de los 30,5.
	ColaAlPasar fyne.CanvasObject
	// Pliegue es el chevron de una rama con hijos, en su hueco de `LadoPliegue` a la
	// izquierda de la marca y a `gap-1.5` de ella (el `w-[13px]` de NotebookTree.tsx). Con
	// `LadoPliegue` y sin Pliegue, el hueco se queda vacío: así los nombres de un nivel
	// caen en la misma vertical tengan hijos o no. El botón NO cuenta en el alto: en la
	// web lleva `-m-1 p-1` y ocupa sus 13.
	//
	// Si es un `*BotonIcono`, pasarle el puntero no apaga el `:hover` de la fila, que es lo
	// que hace el navegador con un hijo: las acciones de la cola siguen a la vista.
	Pliegue     fyne.CanvasObject
	LadoPliegue float32
}

// FilaLateral es una fila del menú: `SidebarItem`, la fila compacta del pie o una rama
// del árbol, según cómo se declare.
type FilaLateral struct {
	pulsable

	// Rotulo es el texto de la fila y también su nombre accesible.
	Rotulo string
	// Icono es el glifo de la izquierda, que se pinta en una caja de 17,5. nil: sin
	// icono. Lo trae quien monta la pantalla: el juego de iconos no es de esta pieza.
	Icono fyne.CanvasObject
	// Punto sustituye al icono por un círculo de 10 con aro centrado en la misma caja: es
	// como la web marca una etiqueta de correo, cuyo color es un DATO y no un token.
	// Alfa cero: no hay punto.
	Punto color.NRGBA
	// Contador es el `<Badge count>` de la derecha: los no leídos. Vacío, no se pinta.
	Contador string
	// RotuloContador es lo que oye un lector de pantalla tras el rótulo cuando el número no
	// son los no leídos («12 mensajes» en Borradores). Vacío: solo el rótulo.
	RotuloContador string
	// Activa es `aria-current="page"`: fondo propio y barra de cobre a la izquierda.
	Activa bool
	// Plegada es el carril estrecho: solo el icono, centrado.
	Plegada bool
	// Compacta es la fila del PIE (`px-1.5 py-1.5 text-sm`): «Ver estos archivos en tu
	// ordenador», el medidor de espacio. Medida en producción: 28,5 de alto contra los
	// 33,25 de un destino de navegación, que es lo que la separa de la lista de arriba.
	Compacta bool
	// Borde es el token del filete de la fila. Vacío: sin filete, que es lo normal.
	// Lo lleva la caja de «Ir a un canal…» de Sytue Rooms, que es un BOTÓN con pinta
	// de campo —`border-sidebar-fg-muted/40`— porque lo que abre es el conmutador
	// rápido y no un filtro de la lista.
	Borde string
	// Opacidad del filete, para lo que la hoja escribe con `/N`. Cero es opaco.
	OpacidadBorde float32
	// CajaIcono sustituye el hueco del icono. Cero es el de siempre: `grid h-5 w-5`,
	// 17,5. Sytue Rooms escribe `grid h-6 w-6` en TODAS sus filas y por eso las suyas
	// miden 35 y no 33,25 —medido en producción, `rooms/canal.ancho.json`—: el hueco
	// del icono (21) pasa a mandar sobre la caja de línea del texto (19,25).
	CajaIcono float32
	// Cola es lo que va PEGADO A LA DERECHA de la fila, después del contador: hoy la
	// pastilla del atajo («Ctrl+G» en «Ir a un canal…» de Sytue Rooms, que la web
	// pinta con un `<kbd>`). nil: nada. Una fila del árbol trae la suya en `Rama`, y
	// esa manda.
	Cola fyne.CanvasObject
	// Rama convierte la fila en una del árbol. nil: la fila de siempre.
	Rama *RamaLateral
	// Tachada es el `line-through` del rótulo: la tarea hecha del árbol de Notepads.
	Tachada bool
	// Accion es el `action` de SidebarItem: el botón PROPIO de la fila —«Actualizar» la
	// carpeta que se está viendo en Sytue Mail—, HERMANO del enlace y no dentro, en
	// `absolute right-1` y centrado en alto. La fila le deja su hueco con `pr-9`, así que
	// cae en la misma columna que las acciones del encabezado de sección. No se pinta en
	// el carril plegado (`action && !collapsed`).
	Accion *AccionLateral
	// MantieneCajon impide que pulsar la fila cierre automáticamente el cajón móvil del
	// armazón (por defecto `false`: todo destino de navegación recoge el cajón).
	MantieneCajon bool
	// RecorteEnMedio pone el rótulo en UNA línea y, si no cabe, con los puntos
	// suspensivos en medio y el dominio entero (`recortaEnMedio`): es la fila de una
	// dirección de correo, que partida en dos líneas o cortada por el final ya no dice
	// de qué cuenta es. El rótulo entero sigue siendo el nombre accesible y sale en la
	// pista al pasar el puntero, como el `title` de la web.
	RecorteEnMedio bool
	// Desplegable es una rama que se pliega (`aria-expanded` en la web), y Desplegada,
	// cómo está. Con el foco en la fila, → la despliega y ← la pliega llamando a
	// AlDesplegar; Intro y Espacio siguen siendo pulsarla. Lo pone RamaDesplegable.
	Desplegable, Desplegada bool
	AlDesplegar             func()
	// AlPulsarSecundario es el clic derecho del escritorio y la pulsación larga del
	// táctil (Fyne entrega las dos como `TappedSecondary`): el menú contextual de la
	// fila. nil: la fila no tiene menú y el gesto no hace nada.
	AlPulsarSecundario func()

	// encimaHijo es que el puntero está sobre el pliegue: para la fila cuenta como
	// encima, igual que el `:hover` de un padre en la web.
	encimaHijo bool
	// titulo es la pista del carril plegado (el `title` de la web), que abre la fila.
	titulo *Pista
	// recortado es que el último Layout no pudo pintar el rótulo entero: solo entonces
	// sale la pista de una fila desplegada.
	recortado bool
}

// MouseIn es el `:hover`, y en el carril plegado —o con el rótulo recortado— arranca
// además su `title`.
func (f *FilaLateral) MouseIn(e *desktop.MouseEvent) {
	f.pulsable.MouseIn(e)
	f.titulo.alPuntero(!f.Inerte && (f.Plegada || f.recortado))
}

// MouseOut devuelve la fila al reposo y recoge el `title`.
func (f *FilaLateral) MouseOut() {
	f.pulsable.MouseOut()
	f.titulo.alPuntero(false)
}

// Tapped recoge el cajón móvil cuando la fila actúa como destino de navegación antes de
// ejecutar su acción, para que los diálogos o vistas que abra reciban el foco limpio.
func (f *FilaLateral) Tapped(e *fyne.PointEvent) {
	if f.Inerte {
		return
	}
	if !f.MantieneCajon && f.AlPulsar != nil {
		cerrarCajonMovil(f)
	}
	f.pulsable.Tapped(e)
	// La pista del carril plegado no es la del `pulsable`, sino la caja de ancho cero
	// del borde: se cierra aparte o se quedaba a la derecha del carril tras navegar.
	if f.AlPulsar != nil {
		f.titulo.alPulsar()
	}
}

// TappedSecondary abre el menú de la fila, si lo tiene. No recoge el cajón: lo que se
// abre es un menú encima de la fila, no un destino.
func (f *FilaLateral) TappedSecondary(*fyne.PointEvent) {
	if !f.Inerte && f.AlPulsarSecundario != nil {
		f.AlPulsarSecundario()
	}
}

// TypedKey recoge el cajón móvil al activar la fila con Intro o Espacio. En una rama
// plegable, → despliega y ← pliega, como un `treeitem`; la flecha que no cambia nada
// no hace nada (no se convierte en pulsar).
func (f *FilaLateral) TypedKey(e *fyne.KeyEvent) {
	if f.Desplegable && !f.Inerte && f.AlDesplegar != nil &&
		(e.Name == fyne.KeyRight || e.Name == fyne.KeyLeft) {
		if (e.Name == fyne.KeyRight) != f.Desplegada {
			f.AlDesplegar()
		}
		return
	}
	if !f.Inerte && !f.MantieneCajon && f.AlPulsar != nil &&
		(e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter || e.Name == fyne.KeySpace) {
		cerrarCajonMovil(f)
	}
	f.pulsable.TypedKey(e)
}

// hijosDeCajon son el pliegue, la cola y la acción de la fila.
func (f *FilaLateral) hijosDeCajon() []fyne.CanvasObject {
	out := []fyne.CanvasObject{f.Cola}
	if f.Accion != nil {
		out = append(out, f.Accion)
	}
	if f.Rama != nil {
		out = append(out, f.Rama.Pliegue, f.Rama.Cola)
	}
	return out
}

// pliegue es el hueco del chevron de una rama: su ancho con el `gap`, o cero.
func (f *FilaLateral) pliegue(m metricaFila) float32 {
	if f.Rama == nil || f.Rama.LadoPliegue == 0 {
		return 0
	}
	return f.Rama.LadoPliegue + m.hueco
}

// avisaEncima es el control que le cuenta a su fila si tiene el puntero encima.
type avisaEncima interface{ avisarEncima(func(bool)) }

// cola es lo que se pinta a la derecha del todo: la de la rama si la fila es del
// árbol, y si no la suya.
func (f *FilaLateral) cola() fyne.CanvasObject {
	if f.Rama != nil {
		return f.Rama.Cola
	}
	return f.Cola
}

var _ fyne.Widget = (*FilaLateral)(nil)

// NuevaFilaLateral crea una fila de navegación con su rótulo.
func NuevaFilaLateral(rotulo string, icono fyne.CanvasObject, alPulsar func()) *FilaLateral {
	f := &FilaLateral{Rotulo: rotulo, Icono: icono}
	f.AlPulsar = alPulsar
	f.ExtendBaseWidget(f)
	return f
}

// AccessibilityLabel es el rótulo, que es lo que anuncia la web con su `title`.
func (f *FilaLateral) AccessibilityLabel() string {
	if f.RotuloContador != "" {
		return f.Rotulo + ". " + f.RotuloContador
	}
	return f.Rotulo
}

// metrica son los cinco números que cambian entre las tres clases de fila.
type metricaFila struct {
	px, py, hueco float32
	// pxDer es el relleno DERECHO cuando no es el mismo que el izquierdo: una rama
	// del árbol lleva `pr-1` fijo y una sangría que crece con el nivel.
	pxDer float32
	texto tema.Escalon
	peso  Peso
	// cajaIcono es el alto que el icono aporta: 17,5 con su `span`, 18 a pelo.
	cajaIcono float32
}

func (f *FilaLateral) metrica() metricaFila {
	m := f.metricaBase()
	if f.CajaIcono > 0 {
		m.cajaIcono = f.CajaIcono
	}
	if f.Compacta && !f.Plegada && !EsTactil() {
		// El pie comparte ejes con los destinos. Centrar el glifo pequeño en su
		// columna sin estirarlo ni aumentar la altura de la fila compacta.
		m.px, m.pxDer = RellenoNav(), RellenoNav()
		if f.Icono != nil || f.Punto.A > 0 {
			ajuste := (CajaIcono - m.cajaIcono) / 2
			m.px += ajuste
			m.hueco += ajuste
		}
	}
	if f.conAccion() {
		m.pxDer = tema.Espacio(9) // `action && !collapsed && 'pr-9'`
		if EsTactil() {
			m.pxDer = MargenAccionFila + SueloTactil(LadoAccionLateral) // `pointer-coarse:pr-12`
		}
	}
	return m
}

// conAccion dice si la acción de la fila se pinta: no en el carril plegado.
func (f *FilaLateral) conAccion() bool { return f.Accion != nil && !f.Plegada }

// MargenAccionFila es el `right-1` de la acción de una fila.
var MargenAccionFila = tema.Espacio(1)

func (f *FilaLateral) metricaBase() metricaFila {
	switch {
	case f.Compacta:
		// `px-1.5 py-1.5 gap-2 text-sm` con un glifo de 18 SIN caja: por eso 28,5.
		return metricaFila{
			px: tema.Espacio(1.5), py: tema.Espacio(1.5), hueco: huecoFila,
			texto: tema.TextoSM, peso: Normal, cajaIcono: GlifoMenu,
		}
	case f.Rama != nil:
		// sangría · `pr-1` · `gap-1.5`, y el `py` que traiga la rama.
		caja := f.Rama.CajaIcono
		if caja == 0 {
			caja = CajaIcono
		}
		texto := tema.TextoBase
		if f.Rama.Hoja {
			texto = tema.TextoXS // la nota que cuelga va en `text-xs`
		}
		return metricaFila{
			px: f.Rama.Sangria, pxDer: tema.Espacio(1), py: f.Rama.RellenoY,
			hueco: tema.Espacio(1.5), texto: texto, peso: Normal, cajaIcono: caja,
		}
	}
	// `px-2.5 py-2 gap-2 text-base font-medium`: la fila de 33,25. El activo, con el peso
	// de «estás aquí» de la forma (`[font-weight:var(--sytue-nav-active-weight)]`).
	peso := Medio
	if f.Activa {
		peso = PesoNavActivo()
	}
	return metricaFila{
		px: RellenoNav(), pxDer: RellenoNav(), py: filaPY, hueco: huecoFila,
		texto: tema.TextoBase, peso: peso, cajaIcono: CajaIcono,
	}
}

// MedidaFilaLateral es lo que va a ocupar la fila. Es la ÚNICA cuenta: el `MinSize()`
// del renderer la llama y el guardián compara contra ella y contra los píxeles.
//
// El ancho es el mínimo; en el menú la fila se estira a los 231 de ancho útil.
// Con el dedo, también las filas compactas y plegadas conservan los 44 px de alto
// del resto de controles de navegación; el cuerpo se desplaza en vez de encogerlas.
func MedidaFilaLateral(f *FilaLateral) fyne.Size {
	m := f.metrica()
	alto, ancho := m.texto.Linea, f.pliegue(m)
	conMarca := f.Icono != nil || f.Punto.A > 0
	if conMarca {
		alto = max(alto, m.cajaIcono)
		ancho += m.cajaIcono
	}
	if f.Plegada {
		return fyne.NewSize(ancho+2*m.px, SueloTactil(alto+2*m.py))
	}
	if conMarca {
		ancho += m.hueco
	}
	if f.Contador != "" {
		alto = max(alto, AltoContador)
		ancho += m.hueco + MedidaContador(f.Contador).Width
	}
	if cola := f.cola(); cola != nil {
		c := cola.MinSize()
		alto = max(alto, c.Height)
		ancho += m.hueco + c.Width
	}
	// El rótulo, en las líneas que ocupe en el ancho útil del menú, que es fijo: la
	// fila crece solo cuando no cabe en una.
	cabe := AnchoUtilMenu - ancho - m.px - m.pxDer
	lineas := f.lineasRotulo(m, cabe)
	alto = max(alto, float32(len(lineas))*m.texto.Linea)
	// De ancho, el rótulo pide lo que ocupa pero NUNCA más que el ancho útil: es el
	// `min-w-0` de la web. Sin ese tope, un rótulo largo ensanchaba el menú entero y se
	// salía por la derecha en vez de pasar a la segunda línea.
	rotulo := Medir(f.Rotulo, m.texto, m.peso).Width
	if f.Rama == nil {
		rotulo = min(rotulo, max(cabe, 0))
	}
	ancho += rotulo
	return fyne.NewSize(ancho+m.px+m.pxDer, SueloTactil(alto+2*m.py))
}

// lineasRotulo reparte el rótulo en `cabe`. Una fila del menú va en `line-clamp-2
// break-words`: hasta DOS líneas y solo después la elipsis. Era `truncate`, y con los
// veintiséis idiomas cortaba rótulos fijos de la suite —«Buzones compartidos y
// delegación» en alemán, «Ver estos archivos en tu ordenador» en neerlandés— (web, PR
// #844). Las ramas de un árbol (Notepads) siguen en una línea, como en la web.
// En escritorio también se parten los nombres de carpetas sin espacios para
// que nunca se pinten sobre el contador o la acción.
func (f *FilaLateral) lineasRotulo(m metricaFila, cabe float32) []string {
	if f.Rama != nil {
		return []string{recorta(f.Rotulo, m.texto, m.peso, cabe)}
	}
	if f.RecorteEnMedio {
		return []string{recortaEnMedio(f.Rotulo, m.texto, m.peso, cabe)}
	}
	if !EsTactil() && cabe <= 0 {
		return []string{""}
	}
	if l := LineasDe(&Parrafo{Texto: f.Rotulo, Escalon: m.texto, Peso: m.peso, Lineas: 2, PartirPalabras: !EsTactil()}, cabe); len(l) > 0 {
		return l
	}
	return []string{""}
}

// colores devuelve fondo y color de texto según el estado, con los tokens de
// Sidebar.tsx uno a uno.
func (f *FilaLateral) colores(v tema.Variante) (fondo, texto color.NRGBA) {
	// En reposo, ATENUADA (`text-sidebar-fg-muted hover:text-sidebar-fg`): sobre el
	// carril todo es blanco, y si las filas fueran tan blancas como la activa, a esa solo
	// la delataría el velo. La fila compacta del pie y las ramas de un árbol no son
	// `SidebarItem` y conservan su tinta.
	texto = tema.Color("sidebar-fg", v)
	destino := f.Rama == nil && !f.Compacta
	if destino || f.Rama != nil && f.Rama.Hoja {
		texto = tema.Color("sidebar-fg-muted", v)
	}
	velo := func(c color.NRGBA, x float32) color.NRGBA {
		c.A = uint8(float32(c.A) * x)
		return c
	}
	switch {
	case f.Activa:
		// `bg-sidebar-active text-sidebar-active-fg`, que theme.css saca de los tokens de
		// la forma (`--sytue-nav-active-*`): el velo del menú con su texto, en las dos.
		fondo, texto = tema.Color("nav-active-bg", v), tema.Color("nav-active-fg", v)
		if f.Rama != nil && f.Rama.Hoja {
			fondo = velo(fondo, 0.6) // `bg-sidebar-active/60`
		}
	case f.Inerte: // `disabled:` congela el reposo y luego baja la opacidad
	case f.pulsado:
		fondo = velo(tema.Color("nav-active-bg", v), 0.6) // `active:bg-sidebar-active/60`
	case f.encima || f.encimaHijo:
		fondo = tema.Color("sidebar-hover-bg", v)
		if destino {
			texto = tema.Color("sidebar-fg", v)
		}
	}
	return fondo, texto
}

// AnchoSenal es el `before:w-[var(--sytue-nav-indicator)]` de la barra ámbar de «estás
// aquí»: 3 px.
func AnchoSenal() float32 { return tema.Forma("nav-indicator") }

// radio es el de la caja de la fila: `rounded-nav` (6) en un destino del menú; la fila compacta del pie y las ramas de un árbol
// siguen en `rounded-sm`.
func (f *FilaLateral) radio() float32 {
	if f.Rama == nil && !f.Compacta {
		return tema.Forma("radius-nav")
	}
	return tema.RadioSM
}

// borde es el color del filete de la fila, ya con su opacidad. Alfa cero: sin filete,
// y entonces `Caja` no pinta ni el rectángulo de fuera.
func (f *FilaLateral) borde(v tema.Variante) color.NRGBA {
	if f.Borde == "" {
		return color.NRGBA{}
	}
	c := tema.Color(f.Borde, v)
	if f.OpacidadBorde > 0 {
		c.A = uint8(float32(c.A) * f.OpacidadBorde)
	}
	return enTinta(c, f.Inerte)
}

// CreateRenderer construye la geometría. Solo primitivas y el icono que le den.
func (f *FilaLateral) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := f.metrica()
	fondo, texto := f.colores(v)
	r := &filaRenderer{
		f:       f,
		aro:     NuevoAroCon("sidebar-focus", f.radio(), SinHueco, v).Abierto(), // transparente en reposo
		caja:    NuevaCaja(enTinta(fondo, f.Inerte), f.borde(v), f.radio()),
		rotulo:  Texto(f.Rotulo, m.texto, m.peso, enTinta(texto, f.Inerte)),
		rotulo2: Texto("", m.texto, m.peso, enTinta(texto, f.Inerte)),
	}
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.caja.Objetos()...)
	r.prepararSeleccion(v)
	r.pintarContacto(v)
	switch {
	case f.Icono != nil:
		r.objetos = append(r.objetos, f.Icono)
	case f.Punto.A > 0:
		r.aroPunto, r.punto = canvas.NewCircle(tema.Color("sidebar-fg", v)), canvas.NewCircle(f.Punto)
		r.objetos = append(r.objetos, r.aroPunto, r.punto)
	}
	if f.Rama != nil && f.Rama.Pliegue != nil {
		if a, es := f.Rama.Pliegue.(avisaEncima); es {
			a.avisarEncima(func(si bool) { f.encimaHijo = si; f.Refresh() })
		}
		r.objetos = append(r.objetos, f.Rama.Pliegue)
	}
	if !f.Plegada {
		r.tacha, r.tacha2 = canvas.NewRectangle(texto), canvas.NewRectangle(texto)
		r.objetos = append(r.objetos, r.rotulo, r.rotulo2, r.tacha, r.tacha2)
		if f.Contador != "" {
			r.contador = NuevoContador(f.Contador)
			r.contador.SobreCromo = true
			r.objetos = append(r.objetos, r.contador)
		}
		if cola := f.cola(); cola != nil {
			r.objetos = append(r.objetos, cola)
		}
		if f.conAccion() {
			r.objetos = append(r.objetos, f.Accion)
		}
	}
	if f.Plegada || f.RecorteEnMedio {
		// El `title={label}` de SidebarItem: en el carril plegado solo se ve el icono, y
		// el rótulo sale al pasar el ratón. La pista va en una caja de ANCHO CERO pegada
		// al borde derecho de la fila, para que el puntero no la encuentre nunca y siga
		// siendo de la fila (el `:hover`), y la burbuja cae a la derecha del carril.
		r.titulo = NuevaPista(f.Rotulo, canvas.NewRectangle(color.NRGBA{}))
		r.titulo.Derecha = true
		f.titulo = r.titulo
		r.objetos = append(r.objetos, r.titulo)
	}
	r.fondo.hacia(enTinta(fondo, f.Inerte), r.pintarFondo)
	r.tenirIcono(texto)
	return r
}

type filaRenderer struct {
	f     *FilaLateral
	aro   *Aro
	caja  *Caja
	barra *canvas.Rectangle
	// contacto y filete asientan la fila activa en cromo «papel» (`.sytue-nav-current` de
	// appearance.css): `0 0 0 1px border-subtle` y `shadow-xs`, por fuera de su caja.
	contacto *Sombra
	filete   *canvas.Rectangle
	punto    *canvas.Circle
	aroPunto *canvas.Circle // `ring-[1.5px] ring-sidebar-fg`: un punto del tono del carril se perdía
	rotulo   *canvas.Text
	rotulo2  *canvas.Text // la segunda línea del rótulo, cuando no cabe en una
	// tacha y tacha2 son el `line-through` de cada línea del rótulo.
	tacha, tacha2 *canvas.Rectangle
	contador      *Contador
	objetos       []fyne.CanvasObject
	// fondo es el `transition-colors duration-150` de SidebarItem.
	fondo transicion
	// titulo es el `title` del carril plegado.
	titulo *Pista
}

// tenirIcono: el icono de un destino sigue a la tinta del rótulo —atenuado en reposo, claro
// al pasar y en el activo—, que es lo que hace `currentColor` en la web. Solo si es un icono
// del menú: uno con color propio (el de un calendario, una estrella) no se toca. También al
// nacer: el carril recién hecho salía con todos los iconos encendidos hasta que algo lo
// repintaba.
func (r *filaRenderer) tenirIcono(texto color.NRGBA) {
	f := r.f
	if d := iconos.De(f.Icono); d != nil && d.DelCarril() && f.Rama == nil && !f.Compacta {
		d.TenirCon(enTinta(texto, f.Inerte))
	}
}

// prepararSeleccion conserva el orden de las capas incluso si la fila se
// selecciona después de su primer dibujo. Solo las filas que se han seleccionado
// llegan a necesitar sombra, filete e indicador.
func (r *filaRenderer) prepararSeleccion(v tema.Variante) {
	if !r.f.Activa || r.f.Rama != nil || r.barra != nil {
		return
	}
	r.barra = canvas.NewRectangle(tema.Color("sidebar-indicator", v))
	r.contacto = NuevaSombra(tema.SombraXS, r.f.radio())
	r.filete = canvas.NewRectangle(nil)
	i := len(r.aro.Objetos()) + len(r.caja.Objetos())
	r.objetos = slices.Insert(r.objetos, i, fyne.CanvasObject(r.barra))
	r.objetos = slices.Insert(r.objetos, 0, r.contacto.Objeto(), fyne.CanvasObject(r.filete))
}

// pintarContacto enseña el filete y la sombra de la fila activa: solo en «papel», y no con
// el foco (`:not(:focus-visible)`), que ahí va el aro.
func (r *filaRenderer) pintarContacto(v tema.Variante) {
	if r.filete == nil {
		return
	}
	no := !tema.EsPapel() || r.f.enfocado || (!EsTactil() && !r.f.Activa)
	r.filete.FillColor, r.filete.Hidden = BordeSobre("border-subtle", "sidebar-bg", v), no
	r.filete.CornerRadius = r.f.radio() + tema.Borde
	r.contacto.CambiarRadio(r.f.radio())
	esconder(r.contacto.Objeto(), no)
}

func (r *filaRenderer) pintarFondo(c color.NRGBA) {
	r.caja.Pintar(c, r.f.borde(tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
}

func (r *filaRenderer) MinSize() fyne.Size           { return MedidaFilaLateral(r.f) }
func (r *filaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaRenderer) Destroy()                     {}

// Layout coloca marca, rótulo y contador dentro de la caja, todo centrado en vertical
// (`items-center`).
func (r *filaRenderer) Layout(t fyne.Size) {
	f, m := r.f, r.f.metrica()
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	r.colocarSeleccion(t)
	centrado := func(o fyne.CanvasObject, x, lado float32) {
		o.Move(fyne.NewPos(x, (t.Height-lado)/2))
		o.Resize(fyne.NewSize(lado, lado))
	}
	x := m.px
	if f.Plegada { // `justify-center`
		x = (t.Width - m.cajaIcono) / 2
	}
	if p := f.pliegue(m); p > 0 {
		if b := f.Rama.Pliegue; b != nil {
			s := b.MinSize()
			b.Move(fyne.NewPos(x+(f.Rama.LadoPliegue-s.Width)/2, (t.Height-s.Height)/2))
			b.Resize(s)
		}
		x += p
	}
	switch {
	case f.Icono != nil:
		centrado(f.Icono, x, m.cajaIcono)
		x += m.cajaIcono + m.hueco
	case f.Punto.A > 0:
		centrado(r.aroPunto, x+(m.cajaIcono-PuntoEtiqueta)/2-AroPuntoEtiqueta, PuntoEtiqueta+2*AroPuntoEtiqueta)
		centrado(r.punto, x+(m.cajaIcono-PuntoEtiqueta)/2, PuntoEtiqueta)
		x += m.cajaIcono + m.hueco
	}
	if r.titulo != nil {
		r.titulo.Move(fyne.NewPos(t.Width, 0))
		r.titulo.Resize(fyne.NewSize(0, t.Height))
	}
	if f.Plegada {
		return
	}
	if f.conAccion() {
		s := f.Accion.MinSize()
		f.Accion.Move(fyne.NewPos(t.Width-MargenAccionFila-s.Width, (t.Height-s.Height)/2))
		f.Accion.Resize(s)
	}
	der := t.Width - m.pxDer
	if cola := f.cola(); cola != nil {
		c := cola.MinSize()
		der -= c.Width
		cola.Move(fyne.NewPos(der, (t.Height-c.Height)/2))
		cola.Resize(c)
		der -= m.hueco
	}
	if r.contador != nil {
		c := MedidaContador(f.Contador)
		der -= c.Width
		r.contador.Move(fyne.NewPos(der, (t.Height-c.Height)/2))
		r.contador.Resize(c)
		der -= m.hueco
	}
	lineas := f.lineasRotulo(m, der-x)
	// Los hijos con sangría reciben menos ancho que el menú al medirlos.
	// Si solo queda una línea de alto, la segunda invadiría las filas vecinas.
	if !EsTactil() && len(lineas) > 1 && t.Height < 2*m.texto.Linea {
		lineas = []string{recorta(f.Rotulo, m.texto, m.peso, der-x)}
	}
	f.recortado = len(lineas) == 1 && lineas[0] != f.Rotulo
	y := (t.Height - float32(len(lineas))*m.texto.Linea) / 2
	r.rotulo.Text = lineas[0]
	ColocarTexto(r.rotulo, m.texto, x, y)
	r.rotulo2.Hidden = len(lineas) < 2
	if len(lineas) > 1 {
		r.rotulo2.Text = lineas[1]
		ColocarTexto(r.rotulo2, m.texto, x, y+m.texto.Linea)
	}
	tachar(r.tacha, f.Tachada, lineas[0], m, x, y)
	tachar(r.tacha2, f.Tachada && len(lineas) > 1, ultima(lineas), m, x, y+m.texto.Linea)
}

func (r *filaRenderer) colocarSeleccion(t fyne.Size) {
	if r.barra != nil {
		// «Estás aquí»: `before:top-2 before:bottom-2 before:left-0 before:w-[3px]`.
		margen := tema.Espacio(2)
		r.barra.Move(fyne.NewPos(0, margen))
		r.barra.Resize(fyne.NewSize(AnchoSenal(), max(t.Height-2*margen, 0)))
		r.barra.CornerRadius = AnchoSenal() / 2 // `rounded-full`
		r.barra.Hidden = AnchoSenal() <= 0 || (!EsTactil() && !r.f.Activa)
		r.filete.Move(fyne.NewPos(-tema.Borde, -tema.Borde))
		r.filete.Resize(fyne.NewSize(t.Width+2*tema.Borde, t.Height+2*tema.Borde))
		if !r.filete.Hidden {
			r.contacto.Ajustar(fyne.NewPos(0, 0), t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		}
	}
}

func ultima(l []string) string { return l[len(l)-1] }

// tachar pone el `line-through` sobre una línea del rótulo que empieza en (x, y). Va
// donde lo pone el navegador, en el `yStrikeoutPosition` de la fuente —0,31 em sobre la
// línea base en IBM Plex Sans, con 0,06 em de grueso, que a estos tamaños es un píxel—.
// La línea base es la de `ColocarTexto` (LineaBase), que sale de las métricas de la cara
// y no de un número escrito aquí: con las de Figtree (1,2 em de caja, 0,95 de ascenso) la
// raya subía un tercio de píxel al cambiar de fuente.
func tachar(r *canvas.Rectangle, si bool, texto string, m metricaFila, x, y float32) {
	if !si || texto == "" {
		r.Hide()
		return
	}
	base := y + LineaBase(m.texto, m.peso)
	r.Move(fyne.NewPos(x, base-TachadoLetra*m.texto.Tam))
	r.Resize(fyne.NewSize(Medir(texto, m.texto, m.peso).Width, tema.Borde))
	r.Show()
}

// Refresh repinta con los colores del estado actual sin reconstruir la geometría.
func (r *filaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f := r.f
	fondo, texto := f.colores(v)
	r.caja.CambiarRadio(f.radio())
	r.aro.CambiarRadio(f.radio())
	r.aro.Ver(f.enfocado)
	r.aro.Pintar(v)
	r.fondo.hacia(enTinta(fondo, f.Inerte), r.pintarFondo)
	if !EsTactil() {
		r.prepararSeleccion(v)
	}
	if r.barra != nil {
		r.barra.FillColor = tema.Color("sidebar-indicator", v)
		r.barra.Refresh()
		r.pintarContacto(v)
		r.Layout(f.Size())
		r.filete.Refresh()
	}
	if r.aroPunto != nil {
		r.aroPunto.FillColor = tema.Color("sidebar-fg", v)
		r.aroPunto.Refresh()
	}
	r.rotulo.Color = enTinta(texto, f.Inerte)
	// La cara sigue al estado: el activo cambia de peso con la forma.
	cara := f.metrica().peso.cara()
	r.rotulo.FontSource, r.rotulo2.FontSource = cara, cara
	r.tenirIcono(texto)
	r.rotulo.Refresh()
	r.rotulo2.Color = r.rotulo.Color
	r.rotulo2.Refresh()
	if r.tacha != nil {
		r.tacha.FillColor, r.tacha2.FillColor = r.rotulo.Color, r.rotulo.Color
		r.Layout(f.Size())
	}
	if f.Rama != nil && f.Rama.ColaAlPasar != nil {
		if EsTactil() || f.encima || f.encimaHijo || f.enfocado {
			f.Rama.ColaAlPasar.Show()
		} else {
			f.Rama.ColaAlPasar.Hide()
		}
	}
}

// LadoAccionLateral es SIDEBAR_ACTION_CLASS: `h-6 w-6 min-h-[24px] min-w-[24px]`, o
// sea 24 px FIJOS y no 1,5 rem. Hasta el 2026-09-22 la web decía 24 y medía 21 —el rem
// de la suite es 14—, y dos acciones pegadas con `gap-0.5` no cabían en la excepción de
// separación de WCAG 2.5.8; la web le puso el suelo en px de `IconButton sm` (PR #834)
// y aquí es la misma constante que aquel.
const LadoAccionLateral = LadoIconoSM

// AccionLateral es el botón de solo icono del encabezado de una sección: la rueda de
// «gestionar carpetas», el «＋» de una categoría nueva. Va sobre la tinta y sin texto,
// así que el nombre accesible es obligatorio.
type AccionLateral struct {
	pulsable

	// Icono es el glifo, a su tamaño (el `<Icon size>` de la web) y centrado en la caja de 24.
	// Lo pinta quien lo trae, con su color: para el de la hoja va Glifo.
	Icono fyne.CanvasObject
	// Glifo es el mismo icono dejando el COLOR a la acción, que es lo que hace la web:
	// `text-sidebar-fg-muted hover:text-sidebar-fg` en SIDEBAR_ACTION_CLASS, heredado por
	// `currentColor`. Gana a Icono. Ver NuevaAccionLateralCon.
	Glifo *iconos.Dibujo
	// Girando es el `animate-spin` del glifo: el «Actualizar» de Sytue Mail mientras la
	// carpeta carga («sin eso, pulsar sobre una bandeja que no cambia no se distingue de
	// un botón que no hace nada»). Con «menos movimiento» (MenosMovimiento) se queda quieto.
	Girando bool
	// apagada es el `opacity-0` de una acción que solo se ve al pasar (ver
	// `SeccionLateral.AccionesAlPasar`): el glifo no se pinta y el botón sigue ahí.
	apagada bool
	// giro es el `animate-spin`, que se duerme solo cuando la acción deja de pintarse
	// (animacionSinFin): un menú rehecho deja la acción vieja fuera del árbol, y Fyne no
	// destruye su renderer hasta pasado un minuto. girando es que está arrancado, aunque
	// duerma.
	giro    animacionSinFin
	girando bool
}

// DuracionGiro es el `animate-spin` de Tailwind: `spin 1s linear infinite`.
const DuracionGiro = time.Second

// NuevaAccionLateralCon crea el botón con un glifo que tiñe ÉL, como la web: apagado en
// reposo y en `sidebar-fg` al pasar el ratón.
func NuevaAccionLateralCon(nombre string, glifo *iconos.Dibujo, alPulsar func()) *AccionLateral {
	a := NuevaAccionLateral(nombre, nil, alPulsar)
	a.Glifo = glifo
	return a
}

// icono es lo que se coloca en la caja: el glifo que tiñe la acción o el que trae su color.
func (a *AccionLateral) icono() fyne.CanvasObject {
	if a.Glifo != nil {
		return a.Glifo.Objeto()
	}
	return a.Icono
}

// girar arranca o para el `animate-spin`. Una animación por acción que gira, y solo
// mientras gira: la web no anima lo que está quieto.
func (a *AccionLateral) girar() {
	quiere := a.Girando && a.Glifo != nil && !MenosMovimiento()
	switch {
	case quiere && !a.girando:
		a.girando = true
		glifo := a.Glifo
		a.giro.arrancar(DuracionGiro, func(p float32) { glifo.Girar(360 * p) })
	case !quiere && a.girando:
		a.girando = false
		a.giro.parar()
		if a.Glifo != nil {
			a.Glifo.Girar(0)
		}
	}
}

var _ fyne.Widget = (*AccionLateral)(nil)

// NuevaAccionLateral crea el botón. `nombre` es su `aria-label`, ya traducido.
func NuevaAccionLateral(nombre string, icono fyne.CanvasObject, alPulsar func()) *AccionLateral {
	a := &AccionLateral{Icono: icono}
	a.Nombre, a.AlPulsar = nombre, alPulsar
	a.ExtendBaseWidget(a)
	return a
}

// MedidaAccionLateral es el cuadrado de 24 de SIDEBAR_ACTION_CLASS, y de 44 con el dedo
// (`pointer-coarse:min-h/min-w-[max(44px,2.75rem)]`). El encabezado de la sección no crece
// con él: su línea sigue en [LadoAccionLateral] y el botón sobresale lo mismo por arriba
// que por abajo (el `pointer-coarse:-my-2.5` de la hoja).
func MedidaAccionLateral() fyne.Size {
	return fyne.NewSquareSize(SueloTactil(LadoAccionLateral))
}

// CreateRenderer construye el botón: fondo, anillo y el icono centrado.
func (a *AccionLateral) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &accionRenderer{
		a:    a,
		aro:  NuevoAroCon("sidebar-focus", tema.RadioSM, SinHueco, v).Abierto(), // transparente en reposo
		caja: NuevaCaja(color.NRGBA{}, color.NRGBA{}, tema.RadioSM),
	}
	r.objetos = append(r.aro.Objetos(), r.caja.Objetos()...)
	if a.Glifo != nil {
		// La acción tiñe el glifo entre dos tintas con una transición, así que por el
		// color no se le reconoce el carril: se le dice.
		a.Glifo.EnCarril()
	}
	if o := a.icono(); o != nil {
		r.objetos = append(r.objetos, o)
	}
	r.Refresh()
	return r
}

type accionRenderer struct {
	a       *AccionLateral
	aro     *Aro
	caja    *Caja
	objetos []fyne.CanvasObject
	// fondo y tinta son el `transition-colors` de SIDEBAR_ACTION_CLASS.
	fondo, tinta transicion
}

func (r *accionRenderer) MinSize() fyne.Size { return MedidaAccionLateral() }

// Objects es también el aviso del pintor al giro: mientras se pinta, gira; fuera del
// árbol o escondida, se duerme sola (animacionSinFin).
func (r *accionRenderer) Objects() []fyne.CanvasObject {
	r.a.giro.pintada()
	return r.objetos
}

// Destroy para el giro del todo: el renderer se tira cuando la acción lleva un minuto
// fuera de la pantalla (Mail rehace su menú con cada dato). Si vuelve a pintarse, el
// renderer nuevo lo arranca otra vez.
func (r *accionRenderer) Destroy() {
	r.a.giro.parar()
	r.a.girando = false
}

// Layout centra el icono en la caja, a SU tamaño: quien llama pasa el `<Icon size>` de
// la web (16 en Mail, Calendar y Notepads). Se forzaba a 17,5 y el glifo salía un 9 %
// más grande.
func (r *accionRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	if o := r.a.icono(); o != nil {
		m := o.MinSize()
		if m.Width == 0 || m.Height == 0 {
			m = fyne.NewSize(CajaIcono, CajaIcono)
		}
		o.Move(fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2))
		o.Resize(m)
	}
}

// Refresh repinta fondo y glifo según el puntero (`hover:bg-sidebar-hover
// hover:text-sidebar-fg`), con su transición de 150 ms.
func (r *accionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo, tinta := color.NRGBA{}, tema.Color("sidebar-fg-muted", v)
	if !r.a.Inerte && (r.a.encima || r.a.pulsado) {
		fondo, tinta = tema.Color("sidebar-hover-bg", v), tema.Color("sidebar-fg", v)
	}
	r.aro.Ver(r.a.enfocado)
	r.aro.Pintar(v)
	r.fondo.hacia(enTinta(fondo, r.a.Inerte), r.pintarFondo)
	if r.a.Glifo != nil {
		r.tinta.hacia(enTinta(tinta, r.a.Inerte), r.a.Glifo.TenirCon) // `disabled:opacity-50`
	}
	r.a.girar()
	if o := r.a.icono(); o != nil {
		if r.a.apagada {
			o.Hide()
		} else {
			o.Show()
		}
	}
}

func (r *accionRenderer) pintarFondo(c color.NRGBA) { r.caja.Pintar(c, color.NRGBA{}) }

// Plegador es el rótulo de una sección cuando se puede plegar: un galón de 14 y el
// texto en versalitas, con el galón cayendo donde caería la primera letra.
type Plegador struct {
	pulsable

	s *SeccionLateral
}

var _ fyne.Widget = (*Plegador)(nil)

func nuevoPlegador(s *SeccionLateral) *Plegador {
	p := &Plegador{s: s}
	p.Nombre, p.AlPulsar, p.SubeTeclas = s.Titulo, s.AlPlegar, s.SubeTeclas
	p.ExtendBaseWidget(p)
	return p
}

// LadoGalon es el `size={14}` del chevron del rótulo plegable.
const LadoGalon float32 = 14

// RamaDesplegable convierte una fila del menú en una RAMA que se despliega en el sitio:
// el `SidebarItem` con `expanded`/`children` de la web (688cdc3cc). Lleva el galón
// derecha/abajo de LadoGalon en la Cola, NO cierra el cajón al pulsarla (es un
// conmutador, `data-mantiene-nav`), y abierta pone sus hijos debajo con `ml-7` y el
// `gap-0.5` de la lista. Devuelve lo que se añade a las filas de la sección: la fila sola
// o la fila con sus hijos. Nació como `(*Menu).rama` de Mail; Calendar la necesitaba
// igual (los recordatorios del cajón del teléfono) y habría sido la segunda copia.
func RamaDesplegable(f *FilaLateral, abierta bool, alPlegar func(), v tema.Variante, hijos ...fyne.CanvasObject) []fyne.CanvasObject {
	return RamaDesplegableCon(f, abierta, alPlegar, SangriaRama, v, hijos...)
}

// SangriaRama es el `ml-7` de lo que cuelga de una rama: el hueco del icono y el
// `gap-2`, así el icono de cada hijo cae bajo el rótulo de su rama.
var SangriaRama = tema.Espacio(7)

// SangriaRamaCompacta es el `ml-3` de `SidebarItem` con `compactChildren`: la cuenta
// de correo externa con sus carpetas. Con `ml-7` el icono de cada carpeta caía bajo la
// dirección y, en el cajón del teléfono, la doble sangría se comía el ancho que hace
// falta para el rótulo y el contador; con 10,5 la jerarquía se sigue leyendo porque la
// rama lleva su galón y su propio icono.
var SangriaRamaCompacta = tema.Espacio(3)

// RamaDesplegableCon es RamaDesplegable con otra sangría para los hijos.
func RamaDesplegableCon(f *FilaLateral, abierta bool, alPlegar func(), sangria float32, v tema.Variante, hijos ...fyne.CanvasObject) []fyne.CanvasObject {
	f.Cola = iconos.Trazo(galonDe(abierta), LadoGalon, "sidebar-fg-muted", v).Objeto()
	f.MantieneCajon = true
	f.AlPulsar = alPlegar
	f.Desplegable, f.Desplegada, f.AlDesplegar = true, abierta, alPlegar
	if !abierta || len(hijos) == 0 {
		return []fyne.CanvasObject{f}
	}
	return []fyne.CanvasObject{f, container.New(Margen{Izq: sangria},
		container.New(Columna{Hueco: tema.Espacio(0.5)}, hijos...))}
}

// galonDe es qué chevron toca. NO es una rotación: el `-rotate-90` que la web aplica al
// plegar es, punto por punto, el `chevronRight` del mismo juego de iconos.
func galonDe(abierta bool) iconos.Icono {
	if abierta {
		return iconos.ChevronAbajo
	}
	return iconos.ChevronDerecha
}

// columnasPlegador mantiene la distribución compacta del cajón táctil. En
// escritorio el galón y el título caen sobre el icono y el texto de los destinos.
func columnasPlegador() (galon, titulo float32) {
	inicio := tema.Espacio(1)
	if EsTactil() {
		return inicio, inicio + LadoGalon + tema.Espacio(1)
	}
	return inicio + (CajaIcono-LadoGalon)/2, inicio + CajaIcono + huecoFila
}

// MedidaPlegador incluye el galón y el rótulo.
func MedidaPlegador(titulo string) fyne.Size {
	_, x := columnasPlegador()
	ancho := x + MedirVersal(titulo, tema.TextoXS, SemiNegrita)
	return fyne.NewSize(ancho, max(tema.TextoXS.Linea, LadoGalon))
}

// CreateRenderer construye galón y rótulo.
func (p *Plegador) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &plegadorRenderer{
		p:      p,
		aro:    NuevoAroCon("sidebar-focus", tema.RadioSM, SinHueco, v).Abierto(), // no tiene caja
		galon:  iconos.Trazo(galonDe(p.s.Abierta), LadoGalon, "sidebar-fg-muted", v),
		rotulo: NuevoVersal(p.s.Titulo, tema.TextoXS, SemiNegrita, tema.Color("sidebar-fg-muted", v)),
	}
	r.objetos = append(r.aro.Objetos(), r.galon.Objeto())
	r.objetos = append(r.objetos, r.rotulo.Objetos()...)
	return r
}

type plegadorRenderer struct {
	p       *Plegador
	aro     *Aro
	galon   *iconos.Dibujo
	rotulo  *Versal
	objetos []fyne.CanvasObject
}

func (r *plegadorRenderer) MinSize() fyne.Size           { return MedidaPlegador(r.p.s.Titulo) }
func (r *plegadorRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *plegadorRenderer) Destroy()                     {}

// Layout pone el galón y el rótulo dentro del espacio que dejan las acciones.
func (r *plegadorRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	galon, x := columnasPlegador()
	r.galon.Colocar(galon, (t.Height-LadoGalon)/2, LadoGalon)
	if !EsTactil() {
		r.rotulo.Recortar(max(t.Width-x, 0))
		if t.Width-x < Medir("…", tema.TextoXS, SemiNegrita).Width {
			for _, letra := range r.rotulo.letras {
				letra.Hide()
			}
		}
	}
	r.rotulo.Colocar(x, (t.Height-tema.TextoXS.Linea)/2)
}

// Refresh gira el galón y repinta. El galón NO rota: el `-rotate-90` de un chevron
// hacia abajo es el chevron hacia la derecha del mismo juego.
func (r *plegadorRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	tono := tema.Color("sidebar-fg-muted", v)
	if r.p.encima || r.p.pulsado {
		tono = tema.Color("sidebar-fg", v) // hover:text-sidebar-fg / active
	}
	r.aro.Ver(r.p.enfocado)
	r.aro.Pintar(v)
	r.galon.Cambiar(galonDe(r.p.s.Abierta), tono)
	r.rotulo.Pintar(tono)
}
