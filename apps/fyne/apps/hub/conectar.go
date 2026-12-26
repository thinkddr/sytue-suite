// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"image/color"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # «Conectar almacenamiento externo»: un `Card` con un enlace dentro
//
// En la portada web (`Launcher.tsx`, `puedeAlmacenamientoExterno`) NO es una
// `ChoiceCard`, que es lo que pintaba esto hasta el 2026-12-13 (`ui.TarjetaEleccion`:
// `surface-raised`, borde `border`, chevron a la izquierda y el título en `text-base`).
// Es la tarjeta de la casa con un `<a>` que la llena:
//
//	<Card class="mb-4">                                  surface, border-subtle, shadow-xs
//	  <a class="sytue-focus-ring hover:bg-bg-subtle focus-visible:bg-bg-subtle
//	            flex items-center gap-3 rounded-[inherit] p-4">
//	    <Icon name="link" size={24} class="text-text-muted">
//	    <span class="min-w-0 flex-1">
//	      título       text-sm font-semibold text-text
//	      descripción  mt-1 text-sm text-text-muted
//	    <Icon name="chevronRight" size={16} class="text-text-muted">
//
// Medido en Chromium el 2026-12-13 (hoja del portal de este árbol, Card e Icon reales,
// deviceScaleFactor 1) a 560 de ancho: la tarjeta mide 74 = 1 + 16 + 18 + 4 + 18 + 16 + 1;
// el icono en (17, 25) de la tarjeta, el título en (53, 17), la descripción en (53, 39)
// con 462 de ancho y el chevron en (527, 29). Lo que viene debajo empieza 16 más abajo.
//
// El fondo del puntero y del foco es el del ENLACE, que va un píxel adentro, dentro del
// borde: el borde se queda como estaba, `border-subtle` sobre `surface`. Por eso es una
// caja aparte y no un `Pintar` de la tarjeta con otro relleno: `ui.Caja` compone el
// borde sobre su propio relleno, y con `bg-subtle` debajo saldría otro gris.
//
// El aro es el `sytue-focus-ring` del enlace: 2 px pegados a él, así que tapa el borde
// de la tarjeta y se sale uno por fuera.
//
// «Conectar una aplicación» no está en la portada web: es del Hub nativo, que autoriza
// las apps desde aquí. Va con la misma pieza, debajo, para que las dos se lean como una
// familia, y con el icono de `ob.next.apps` del alta (`grid`).
const (
	// RellenoConectar es el `p-4` del enlace y HuecoConectar su `gap-3`.
	RellenoConectar float32 = 4 * 0.25 * tema.Rem
	HuecoConectar   float32 = 3 * 0.25 * tema.Rem
	// LadoIconoConectar es el `size={24}` del icono y LadoChevronConectar el `size={16}`
	// del chevron.
	LadoIconoConectar   float32 = 24
	LadoChevronConectar float32 = 16
	// MargenDescConectar es el `mt-1` de la descripción.
	MargenDescConectar float32 = 1 * 0.25 * tema.Rem
	// MargenConectar es el `mb-4` del `Card`: lo que la separa de lo que viene debajo.
	MargenConectar float32 = 4 * 0.25 * tema.Rem
)

// tarjetaConectar es la tarjeta entera, pulsable: el enlace la llena, salvo el píxel del
// borde, y no hay nada más dentro que pulsar.
type tarjetaConectar struct {
	ui.Pulsable
	icono               iconos.Icono
	titulo, descripcion string
}

var (
	_ fyne.Widget     = (*tarjetaConectar)(nil)
	_ fyne.Accessible = (*tarjetaConectar)(nil)
)

func nuevaTarjetaConectar(i iconos.Icono, titulo, descripcion string, alPulsar func()) *tarjetaConectar {
	c := &tarjetaConectar{icono: i, titulo: titulo, descripcion: descripcion}
	c.Nombre, c.AlPulsar = titulo, alPulsar
	c.ExtendBaseWidget(c)
	return c
}

// AccessibilityLabel es el título con su descripción: el `aria-labelledby` y el
// `aria-describedby` del enlace, en lo único que Fyne 2.8 sabe anunciar.
func (c *tarjetaConectar) AccessibilityLabel() string {
	if c.descripcion == "" {
		return c.titulo
	}
	return c.titulo + ". " + c.descripcion
}

// AccessibilityRole: es un `<a href>`.
func (c *tarjetaConectar) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleLink
}

// cabe es el ancho de los textos: la tarjeta menos borde, relleno, icono, chevron y los
// dos huecos (`min-w-0 flex-1`).
func (c *tarjetaConectar) cabe(ancho float32) float32 {
	return max(ancho-2*(tema.Borde+RellenoConectar)-LadoIconoConectar-LadoChevronConectar-2*HuecoConectar, 0)
}

// altoTextos es la columna del título y la descripción a ese ancho de tarjeta.
func (c *tarjetaConectar) altoTextos(ancho float32) float32 {
	cabe := c.cabe(ancho)
	h := float32(len(ui.Repartir(c.titulo, tema.TextoSM, ui.SemiNegrita, cabe))) * tema.TextoSM.Linea
	if c.descripcion != "" {
		h += MargenDescConectar + float32(len(ui.Repartir(c.descripcion, tema.TextoSM, ui.Normal, cabe)))*tema.TextoSM.Linea
	}
	return h
}

// AltoPara es lo que mide a ese ancho, sin el `mb-4`: el borde, el relleno y lo más alto
// de la fila (`items-center`), que es el icono de 24 o la columna de textos.
func (c *tarjetaConectar) AltoPara(ancho float32) float32 {
	return 2*(tema.Borde+RellenoConectar) + max(LadoIconoConectar, c.altoTextos(ancho))
}

// CreateRenderer compone la tarjeta. Los objetos se crean una vez y el estado solo
// cambia colores y visibilidad: rehacerlos al pasar el puntero le quitaría el foco.
func (c *tarjetaConectar) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &tarjetaConectarRenderer{
		c:       c,
		sombra:  ui.NuevaSombra(tema.SombraXS, RadioTarjeta()).SinInterior(),
		caja:    ui.NuevaCaja(tema.Color("surface", v), ui.BordeSobre("border-subtle", "surface", v), RadioTarjeta()).ConTrazo(),
		aro:     ui.NuevoAro(RadioTarjeta(), ui.SinHueco, v).Abierto(),
		enlace:  ui.NuevaCaja(tema.Color("bg-subtle", v), color.NRGBA{}, RadioTarjeta()),
		icono:   iconos.Trazo(c.icono, LadoIconoConectar, "text-muted", v),
		chevron: iconos.Trazo(iconos.ChevronDerecha, LadoChevronConectar, "text-muted", v),
		titulo:  ui.NuevoParrafo(c.titulo, tema.TextoSM, ui.SemiNegrita, "text", v),
		desc:    ui.NuevoParrafo(c.descripcion, tema.TextoSM, ui.Normal, "text-muted", v),
	}
	// La sombra, la primera: va detrás del relleno, como en `ui.Tarjeta`. El aro, sobre
	// la tarjeta, porque tapa su borde; el fondo del enlace, encima de los dos.
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.enlace.Objetos()...)
	r.objetos = append(r.objetos, r.icono.Objeto(), r.titulo, r.chevron.Objeto())
	if c.descripcion != "" {
		r.objetos = append(r.objetos, r.desc)
	}
	r.Refresh()
	return r
}

type tarjetaConectarRenderer struct {
	c              *tarjetaConectar
	sombra         *ui.Sombra
	caja, enlace   *ui.Caja
	aro            *ui.Aro
	icono, chevron *iconos.Dibujo
	titulo, desc   *ui.Parrafo
	objetos        []fyne.CanvasObject
}

func (r *tarjetaConectarRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, r.c.AltoPara(r.c.Size().Width))
}
func (r *tarjetaConectarRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *tarjetaConectarRenderer) Destroy()                     {}

// Layout coloca la fila del enlace: el icono a la izquierda, los textos y el chevron a
// la derecha, todos centrados en el alto de la fila.
func (r *tarjetaConectarRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, v)
	r.caja.Redimensionar(t)
	// El enlace va dentro del borde: un píxel adentro por cada lado.
	dentro := fyne.NewPos(tema.Borde, tema.Borde)
	enlace := fyne.NewSize(max(t.Width-2*tema.Borde, 0), max(t.Height-2*tema.Borde, 0))
	ui.MoverCaja(r.enlace, dentro, enlace)
	r.aro.ColocarEn(dentro, enlace)

	m := tema.Borde + RellenoConectar
	textos := r.c.altoTextos(t.Width)
	fila := max(LadoIconoConectar, textos)
	r.icono.Colocar(m, m+(fila-LadoIconoConectar)/2, LadoIconoConectar)
	r.chevron.Colocar(t.Width-m-LadoChevronConectar, m+(fila-LadoChevronConectar)/2, LadoChevronConectar)
	x, y, cabe := m+LadoIconoConectar+HuecoConectar, m+(fila-textos)/2, r.c.cabe(t.Width)
	y = ponerParrafo(r.titulo, x, y, cabe, true)
	if r.c.descripcion != "" {
		ponerParrafo(r.desc, x, y+MargenDescConectar, cabe, true)
	}
}

// Refresh pinta el `hover:bg-bg-subtle focus-visible:bg-bg-subtle` del enlace y el aro
// con el foco, con los colores del tema de ahora.
func (r *tarjetaConectarRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	// El radio es de la forma, que puede cambiar con la app abierta.
	r.sombra.CambiarRadio(RadioTarjeta())
	r.caja.CambiarRadio(RadioTarjeta())
	r.enlace.CambiarRadio(RadioTarjeta())
	r.aro.CambiarRadio(RadioTarjeta())
	r.caja.Pintar(tema.Color("surface", v), ui.BordeSobre("border-subtle", "surface", v))
	r.enlace.Pintar(tema.Color("bg-subtle", v), color.NRGBA{})
	r.enlace.Ver(r.c.Encima() || r.c.Enfocado())
	r.aro.Pintar(v)
	r.aro.Ver(r.c.Enfocado())
	r.icono.TenirCon(tema.Color("text-muted", v))
	r.chevron.TenirCon(tema.Color("text-muted", v))
	r.titulo.Refresh()
	r.desc.Refresh()
	r.Layout(r.c.Size())
}
