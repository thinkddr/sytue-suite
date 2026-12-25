// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Las acciones del día (`Launcher.tsx`, forma Marco)
//
// Bajo el saludo, los accesos rápidos de siempre en píldoras: «Escribir un correo» es la
// principal —el `Button` primario de talla `sm`, con su icono— y las demás son la
// píldora secundaria de abajo. La última es «Más», que despliega lo que no es de todos
// los días. «Buscar en toda la suite» no está: ya lo lleva la barra a cualquier ancho.

// AccionesDelDia son las píldoras, en su orden (`ACCIONES_DEL_DIA`): la primera es la
// principal. AccionesEnMas es lo que queda bajo «Más» (`ACCIONES_EN_MAS`).
var (
	AccionesDelDia = []string{"quick.compose", "quick.newDoc", "quick.upload", "quick.newEvent"}
	AccionesEnMas  = []string{
		"quick.newContact", "quick.newNote", "quick.newChannel", "quick.download", "quick.devices", "quick.data",
	}
)

// Medidas de la píldora secundaria, de la constante `PILDORA` de la web:
// `rounded-control border-border bg-surface text-text hover:bg-bg-subtle
// hover:border-border-strong active:bg-border inline-flex h-8 items-center gap-1.5
// border px-3 text-sm font-semibold shadow-xs pointer-coarse:min-h-[max(44px,2.75rem)]`.
const (
	// AltoPildoraDia es el `h-8`, con el borde dentro.
	AltoPildoraDia float32 = 8 * 0.25 * tema.Rem
	// PildoraDiaPX es el `px-3` y HuecoGalonPildora el `gap-1.5` con icono o galón.
	PildoraDiaPX      float32 = 3 * 0.25 * tema.Rem
	HuecoGalonPildora float32 = 1.5 * 0.25 * tema.Rem
	// LadoGalonPildora es el `<Icon name="chevronDown" size={14} />` de «Más».
	LadoGalonPildora float32 = 14
)

// PildoraDia es la píldora secundaria: superficie blanca con borde, del radio de control.
type PildoraDia struct {
	ui.Pulsable

	Rotulo string
	// Glifo es el icono delantero de 16 px en `text-muted` (Launcher.tsx:522-524).
	Glifo GlifoAcceso
	// Galon le pone el `chevronDown` detrás: es «Más», que despliega un menú.
	Galon bool

	apretado bool
}

var (
	_ fyne.Widget       = (*PildoraDia)(nil)
	_ desktop.Mouseable = (*PildoraDia)(nil)
)

// NuevaPildoraDia crea la píldora.
func NuevaPildoraDia(rotulo string, alPulsar func()) *PildoraDia {
	p := &PildoraDia{Rotulo: rotulo}
	p.Nombre, p.AlPulsar = rotulo, alPulsar
	p.ExtendBaseWidget(p)
	return p
}

func (p *PildoraDia) tieneGlifo() bool {
	return p.Glifo.Icono != iconos.Ninguno || p.Glifo.Ruta != ""
}

// MouseDown y MouseUp pintan `active:bg-border` mientras se mantiene pulsada.
func (p *PildoraDia) MouseDown(e *desktop.MouseEvent) {
	if !p.Inerte {
		p.apretado = true
	}
	p.Pulsable.MouseDown(e)
	p.Refresh()
}

func (p *PildoraDia) MouseUp(e *desktop.MouseEvent) {
	p.apretado = false
	p.Pulsable.MouseUp(e)
	p.Refresh()
}

// MinSize es el rótulo con su `px-3` y su borde, el icono delantero y el galón si los lleva.
func (p *PildoraDia) MinSize() fyne.Size {
	p.ExtendBaseWidget(p)
	ancho := 2*tema.Borde + 2*PildoraDiaPX + ui.Medir(p.Rotulo, tema.TextoSM, ui.SemiNegrita).Width
	if p.tieneGlifo() {
		ancho += LadoGlifo + HuecoGalonPildora
	}
	if p.Galon {
		ancho += HuecoGalonPildora + LadoGalonPildora
	}
	alto := AltoPildoraDia
	if ui.EsTactil() { // `pointer-coarse:min-h-[max(44px,2.75rem)]`
		alto = max(alto, ui.SueloTactilBarra)
	}
	return fyne.NewSize(ancho, alto)
}

// fondoToken es `bg-surface` en reposo, `hover:bg-bg-subtle` encima y `active:bg-border` pulsada.
func (p *PildoraDia) fondoToken() string {
	switch {
	case p.apretado:
		return "border"
	case p.Encima():
		return "bg-subtle"
	}
	return "surface"
}

// borde es `border-border` y, con el puntero encima, `hover:border-border-strong`.
func (p *PildoraDia) borde(v tema.Variante) color.NRGBA {
	nombre := "border"
	if p.Encima() {
		nombre = "border-strong"
	}
	return ui.BordeSobre(nombre, p.fondoToken(), v)
}

// CreateRenderer compone la sombra, la caja, el glifo, el rótulo y el galón.
func (p *PildoraDia) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	r := &pildoraDiaRenderer{
		p:      p,
		sombra: ui.NuevaSombra(tema.SombraXS, radio).SinInterior(),
		aro:    ui.NuevoAro(radio, ui.SinHueco, v),
		caja:   ui.NuevaCaja(tema.Color(p.fondoToken(), v), p.borde(v), radio).ConTrazo(),
		rotulo: ui.Texto(p.Rotulo, tema.TextoSM, ui.SemiNegrita, tema.Color("text", v)),
	}
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.aro.Objetos()...)
	r.objetos = append(r.objetos, r.caja.Objetos()...)
	if p.tieneGlifo() {
		r.glifo = p.Glifo.dibujo(tema.Color("text-muted", v))
		r.objetos = append(r.objetos, r.glifo.Objeto())
	}
	r.objetos = append(r.objetos, r.rotulo)
	if p.Galon {
		r.galon = iconos.Trazo(iconos.ChevronAbajo, LadoGalonPildora, "text", v)
		r.objetos = append(r.objetos, r.galon.Objeto())
	}
	r.Refresh() // regla 7 de `ui.go`
	return r
}

type pildoraDiaRenderer struct {
	p       *PildoraDia
	v       tema.Variante
	sombra  *ui.Sombra
	aro     *ui.Aro
	caja    *ui.Caja
	glifo   *iconos.Dibujo
	rotulo  *canvas.Text
	galon   *iconos.Dibujo
	objetos []fyne.CanvasObject
}

func (r *pildoraDiaRenderer) MinSize() fyne.Size           { return r.p.MinSize() }
func (r *pildoraDiaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pildoraDiaRenderer) Destroy()                     {}

func (r *pildoraDiaRenderer) Layout(t fyne.Size) {
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, r.v)
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	// `justify-center`: en el teléfono la píldora es más ancha que su rótulo.
	x := (t.Width-r.p.MinSize().Width)/2 + tema.Borde + PildoraDiaPX
	if r.glifo != nil {
		r.glifo.Colocar(x, (t.Height-LadoGlifo)/2, LadoGlifo)
		x += LadoGlifo + HuecoGalonPildora
	}
	ui.ColocarTexto(r.rotulo, tema.TextoSM, x, (t.Height-tema.TextoSM.Linea)/2)
	if r.galon != nil {
		x += ui.Medir(r.p.Rotulo, tema.TextoSM, ui.SemiNegrita).Width + HuecoGalonPildora
		r.galon.Colocar(x, (t.Height-LadoGalonPildora)/2, LadoGalonPildora)
	}
}

// Refresh repinta con el estado del puntero y del foco.
func (r *pildoraDiaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.v = v
	radio := tema.Forma("radius-control") // la forma se cambia en caliente
	r.sombra.CambiarRadio(radio)
	r.aro.CambiarRadio(radio)
	r.caja.CambiarRadio(radio)
	r.caja.Pintar(tema.Color(r.p.fondoToken(), v), r.p.borde(v))
	r.aro.Pintar(v)
	r.aro.Ver(r.p.Enfocado())
	if r.glifo != nil {
		r.glifo.Tenir("text-muted", v)
	}
	r.rotulo.Color = tema.Color("text", v)
	r.rotulo.Refresh()
	if r.galon != nil {
		r.galon.Tenir("text", v)
	}
	r.Layout(r.p.Size())
}

// accion es un acceso rápido: su clave del catálogo, su dibujo y lo que hace. Es la
// misma lista para la tarjeta de Carril y para las píldoras de Marco.
type accion struct {
	clave  string
	glifo  GlifoAcceso
	pulsar func()
}

// accionDe busca una por su clave.
func accionDe(acciones []accion, clave string) (accion, bool) {
	for _, a := range acciones {
		if a.clave == clave {
			return a, true
		}
	}
	return accion{}, false
}

// pildorasDe son las acciones del día: la principal, las otras tres y «Más».
func (r *lanzadorRenderer) pildorasDe(v tema.Variante) []fyne.CanvasObject {
	t, acciones := r.l.T, r.acciones()
	var out []fyne.CanvasObject
	for _, clave := range AccionesDelDia {
		a, ok := accionDe(acciones, clave)
		if !ok {
			continue
		}
		if len(out) > 0 {
			p := NuevaPildoraDia(t.T(clave, nil), a.pulsar)
			p.Glifo = a.glifo
			out = append(out, p)
			continue
		}
		// La principal: `<Button size="sm" leadingIcon={qa.icon()}>`.
		b := ui.NuevoBoton(t.T(clave, nil), a.pulsar).Con(ui.Primario, ui.TallaSM)
		b.Glifo, b.TamIcono = a.glifo.dibujo(tema.Color("on-primary", v)), LadoGlifo
		out = append(out, b)
	}
	mas := NuevaPildoraDia(t.T("launcher.more", nil), nil)
	mas.Galon = true
	mas.AlPulsar = func() { r.menu = r.menuMas(mas, acciones) }
	return append(out, mas)
}

// repartirPildoras las pone en líneas de `ancho` (`flex flex-wrap gap-2`) y devuelve el
// grupo y lo que ocupa. Por debajo de `sm` van de dos en dos (`max-sm:`).
func repartirPildoras(pildoras []fyne.CanvasObject, ancho float32, deDos bool) (fyne.CanvasObject, float32) {
	anchos := make([]float32, len(pildoras))
	for i, p := range pildoras {
		anchos[i] = p.MinSize().Width
	}
	if deDos {
		anchos = deDosEnDos(anchos, ancho)
		ancho += 0.01 // una pareja mide justo la línea: que el redondeo no la parta
	}
	piezas := make([]ui.PiezaFlujo, 0, len(pildoras))
	var linea float32
	for i, p := range pildoras {
		alto := p.MinSize().Height
		linea = max(linea, alto)
		piezas = append(piezas, ui.PiezaFlujo{O: p, Ancho: anchos[i], Alto: alto, Sep: HuecoPildoras})
	}
	return ui.Fluir(piezas, ancho, linea, HuecoPildoras)
}

// deDosEnDos es el reparto del teléfono: la principal a lo ancho y las demás por parejas
// que llenan la línea, a mitades salvo que un rótulo pida más. La que no cabe con la
// siguiente ocupa la suya entera. A su ancho natural, «Más» caía sola en una tercera línea.
// Es el `max-sm:grow max-sm:basis-2/5` de la web.
func deDosEnDos(anchos []float32, ancho float32) []float32 {
	libre := ancho - HuecoPildoras
	out := make([]float32, len(anchos))
	for i := range out {
		out[i] = ancho
	}
	for i := 1; i+1 < len(anchos); i++ {
		a, b := anchos[i], anchos[i+1]
		if max(a, ancho*2/5)+max(b, ancho*2/5) > libre {
			continue
		}
		out[i] = min(max(a, libre/2), libre-b)
		out[i+1] = libre - out[i]
		i++
	}
	return out
}

// menuMas despliega lo que queda bajo «Más», alineado con su borde izquierdo
// (`align="start"`). El menú lleva el foco a su primera opción y Escape lo devuelve a la
// píldora, como el `Dropdown` de la web.
func (r *lanzadorRenderer) menuMas(disparador fyne.CanvasObject, acciones []accion) *ui.Menu {
	t := r.l.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var elementos []fyne.CanvasObject
	for _, clave := range AccionesEnMas {
		a, ok := accionDe(acciones, clave)
		if !ok {
			continue
		}
		e := ui.NuevoElementoMenu(t.T(clave, nil), iconos.Ninguno, a.pulsar)
		e.Glifo, e.TamIcono = a.glifo.dibujo(tema.Color("text-muted", v)), LadoGlifo // el de un `MenuItem`
		elementos = append(elementos, e)
	}
	m := ui.NuevoMenu(elementos...)
	m.Rotulo, m.AlInicio = t.T("launcher.more", nil), true
	m.Mostrar(disparador)
	return m
}
