// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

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

// Accion es un `<button>` que CertiPDF escribe a mano con clases de Tailwind y no con el
// `Button` de la suite: `px-2 py-1.5 text-xs font-medium rounded-md border`, con fondo,
// borde y tinta por token. La web de este producto tiene más de cuarenta así —los de
// la cinta, los de las franjas, los de los paneles—, cada uno con su combinación, y
// `ui.Boton` es otra pieza (`h-8 px-3`, semibold, cuatro variantes).
//
// Es de ESTA app a propósito: son las clases de `Paneles.tsx` y de `PdfApp.tsx`, no un
// componente de la suite, y la paridad manda sobre la reutilización.
type Accion struct {
	ui.Pulsable
	// Elige: es la opción de un grupo, y pulsarlo solo enseña lo suyo.
	Elige bool

	Texto   string
	Escalon tema.Escalon
	Peso    ui.Peso
	// PX y PY son el relleno (`px-*`, `py-*`).
	PX, PY float32
	Radio  float32
	// Fondo, FondoEncima, Tinta, TintaEncima y Borde son tokens; vacío es transparente
	// (o la tinta de reposo, en TintaEncima).
	Fondo, FondoEncima, Tinta, TintaEncima, Borde string
	// BordeAlfa es la opacidad del borde (`border-danger-text/30`); cero es opaco. En CSS
	// el fondo llega por debajo del borde (`background-clip: border-box`), así que se
	// mezcla con el fondo del PROPIO botón y no con lo que hay detrás.
	BordeAlfa float32
	// Subrayado es `underline`, y Tachado, `line-through`.
	Subrayado, Tachado bool
	// Ancho fija el ancho (`w-full`, `flex-1`); 0 es el del rótulo.
	Ancho float32
	// Envuelto reparte el rótulo en líneas centradas a lo que deje Ancho, como un
	// `<button>` al que una fila `flex` encoge por debajo de su texto (ver [repartirFila]).
	Envuelto bool
	// AlInicio pone el rótulo a la izquierda, tras el relleno, y no centrado: es una
	// `<label class="flex items-center">` y no un `<button>`.
	AlInicio bool
	// Alto fija el alto (el `align-items: stretch` de una fila); 0 es el del rótulo.
	Alto float32
	// Icono va delante del rótulo, con `Hueco` entre los dos. IconoEd es lo mismo con
	// un glifo del juego del editor.
	Icono    iconos.Icono
	IconoEd  iconos.Ed
	TamIcono float32
	Hueco    float32
	// Despliega pone detrás el galón de lo que abre un menú.
	Despliega bool
	// Opacidad es la de `disabled:opacity-*` cuando está Inerte. 0 vale 0,4, la de
	// este producto.
	Opacidad float32
	// Sobre es el token de lo que hay DEBAJO del botón: donde un fondo transparente o
	// translúcido se aplana. Vacío es `surface`; el panel lateral es `menu-surface`
	// (botonPanel) y un diálogo `surface-raised` (sobreElDialogo), que en oscuro son otro
	// color: (36,41,43) frente a (29,34,36).
	Sobre string
}

// NuevaAccion crea el botón con las clases más repetidas de la app: `text-text
// hover:bg-bg-subtle rounded-control px-2 py-1.5 text-xs font-medium`.
func NuevaAccion(texto string, alPulsar func()) *Accion {
	a := &Accion{
		Texto: texto, Escalon: tema.TextoXS, Peso: ui.Medio,
		PX: tema.Espacio(2), PY: tema.Espacio(1.5), Radio: tema.Forma("radius-control"),
		Tinta: "text", FondoEncima: "bg-subtle",
	}
	a.Nombre, a.AlPulsar = texto, alPulsar
	a.ExtendBaseWidget(a)
	return a
}

func (a *Accion) conIcono() bool { return a.Icono != iconos.Ninguno || a.IconoEd != iconos.EdNinguno }

// galonAccion y huecoGalon son el `chevronDown` de 12 y su `gap-0.5`.
const (
	galonAccion = 12
	huecoGalon  = 2
)

func (a *Accion) sobre() string {
	if a.Sobre == "" {
		return "surface"
	}
	return a.Sobre
}

// ConBorde le pone `border-border`.
func (a *Accion) ConBorde() *Accion { a.Borde = "border"; return a }

// bordeAccion es el grosor del borde, que en CSS va por fuera del relleno.
func bordeAccion(a *Accion) float32 {
	if a.Borde != "" {
		return tema.Borde
	}
	return 0
}

// lineasAccion es el rótulo repartido: una sola línea salvo que vaya Envuelto.
func lineasAccion(a *Accion) []string {
	if !a.Envuelto || a.Ancho <= 0 {
		return []string{a.Texto}
	}
	return ui.Repartir(a.Texto, a.Escalon, a.Peso, a.Ancho-2*a.PX-2*bordeAccion(a))
}

// MedidaAccion es la ÚNICA cuenta: rótulo (e icono) más relleno, más el borde si lo
// lleva, que en CSS va por fuera del relleno. Con el dedo, ningún botón baja de 44 × 44,
// como con el `data-suelo-tactil` de la web.
func MedidaAccion(a *Accion) fyne.Size {
	b := bordeAccion(a)
	alto := float32(len(lineasAccion(a)))*a.Escalon.Linea + 2*a.PY + 2*b
	if a.Alto > 0 {
		alto = a.Alto
	}
	alto = ui.SueloTactil(alto)
	if a.Ancho > 0 {
		return fyne.NewSize(a.Ancho, alto)
	}
	ancho := ui.Medir(a.Texto, a.Escalon, a.Peso).Width
	if a.conIcono() {
		ancho += a.TamIcono
		if a.Texto != "" {
			ancho += a.Hueco
		}
	}
	if a.Despliega {
		ancho += huecoGalon + galonAccion
	}
	return fyne.NewSize(ui.SueloTactil(ancho+2*a.PX+2*b), alto)
}

// MinSize es [MedidaAccion].
func (a *Accion) MinSize() fyne.Size { a.ExtendBaseWidget(a); return MedidaAccion(a) }

// CreateRenderer arma caja, glifo, rótulo, subrayado y anillo.
func (a *Accion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &accionRenderer{
		a:    a,
		aro:  ui.NuevoAro(a.Radio, ui.SinHueco, v).Abierto(),
		caja: ui.NuevaCaja(color.NRGBA{}, color.NRGBA{A: 1}, a.Radio),
	}
	if a.IconoEd != iconos.EdNinguno {
		r.glifo = iconos.TrazoEd(a.IconoEd, a.TamIcono, a.Tinta, v)
	}
	if a.Despliega {
		r.galon = iconos.Trazo(iconos.ChevronAbajo, galonAccion, a.Tinta, v)
	}
	r.Refresh()
	return r
}

type accionRenderer struct {
	a     *Accion
	aro   *ui.Aro
	caja  *ui.Caja
	glifo *iconos.Dibujo
	galon *iconos.Dibujo
	icono iconos.Icono // el del glifo
	// rotulos es una línea por renglón del rótulo; casi siempre, una.
	rotulos []*canvas.Text
}

func (r *accionRenderer) MinSize() fyne.Size { return MedidaAccion(r.a) }
func (r *accionRenderer) Destroy()           {}

func (r *accionRenderer) Objects() []fyne.CanvasObject {
	objs := append([]fyne.CanvasObject{}, r.caja.Objetos()...)
	if r.glifo != nil {
		objs = append(objs, r.glifo.Objeto())
	}
	if r.galon != nil {
		objs = append(objs, r.galon.Objeto())
	}
	for _, t := range r.rotulos {
		objs = append(objs, t)
	}
	return r.aro.Antes(objs...)
}

func (r *accionRenderer) Layout(t fyne.Size) {
	a := r.a
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	if len(r.rotulos) != 1 {
		// Envuelto: cada renglón centrado, y el bloque centrado en el alto.
		y := (t.Height - float32(len(r.rotulos))*a.Escalon.Linea) / 2
		for i, x := range r.rotulos {
			izq := (t.Width - ui.Medir(x.Text, a.Escalon, a.Peso).Width) / 2
			if a.AlInicio {
				izq = a.PX + bordeAccion(a)
			}
			ui.ColocarTexto(x, a.Escalon, izq, y+float32(i)*a.Escalon.Linea)
		}
		return
	}
	m := ui.Medir(a.Texto, a.Escalon, a.Peso)
	contenido := m.Width
	if r.glifo != nil {
		contenido += a.TamIcono
		if a.Texto != "" {
			contenido += a.Hueco
		}
	}
	if r.galon != nil {
		contenido += huecoGalon + galonAccion
	}
	// Centrado, que es lo que hace un `<button>` con su texto cuando le dan más ancho.
	x := (t.Width - contenido) / 2
	if a.AlInicio {
		x = a.PX + bordeAccion(a)
	}
	if r.glifo != nil {
		r.glifo.Colocar(x, (t.Height-a.TamIcono)/2, a.TamIcono)
		x += a.TamIcono
		if a.Texto != "" {
			x += a.Hueco
		}
	}
	if r.galon != nil {
		r.galon.Colocar(x+m.Width+huecoGalon, (t.Height-galonAccion)/2, galonAccion)
	}
	ui.ColocarTexto(r.rotulos[0], a.Escalon, x, (t.Height-a.Escalon.Linea)/2)
}

func (r *accionRenderer) Refresh() {
	a := r.a
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	token := func(nombre string) color.NRGBA {
		if nombre == "" {
			return color.NRGBA{}
		}
		return tema.Color(nombre, v)
	}
	fondo, tinta := token(a.Fondo), token(a.Tinta)
	if a.Encima() && !a.Inerte {
		if a.FondoEncima != "" {
			fondo = token(a.FondoEncima)
		}
		if a.TintaEncima != "" {
			tinta = token(a.TintaEncima)
		}
	}
	borde := token(a.Borde)
	if a.BordeAlfa > 0 && a.Borde != "" {
		borde.A = uint8(float32(borde.A)*a.BordeAlfa + 0.5)
		if fondo.A == 255 {
			borde = tokens.SobreSRGB(borde, fondo)
		}
	}
	if a.Inerte {
		o := a.Opacidad
		if o == 0 {
			o = 0.4
		}
		// `disabled:opacity-*` sin opacidad de grupo: cada color, compuesto sobre lo que
		// tiene el botón debajo (ui.AtenuarSobre).
		s := a.sobre()
		fondo, tinta, borde = ui.AtenuarSobre(fondo, o, s, v), ui.AtenuarSobre(tinta, o, s, v), ui.AtenuarSobre(borde, o, s, v)
	}
	switch {
	case a.Borde == "":
		// Sin borde, la caja es UN rectángulo del color del fondo: el de fuera con él y el
		// de dentro vacío. Con los dos pintados, un fondo translúcido (`bg-selected`) se
		// sumaría dos veces y saldría más oscuro que en la web.
		borde, fondo = fondo, color.NRGBA{}
	case fondo.A > 0 && fondo.A < 255:
		// Con borde, un fondo translúcido (`bg-selected`) se aplana sobre la superficie:
		// la caja es el rectángulo del borde con el relleno encima, y a través de un
		// relleno translúcido se vería el borde entero.
		fondo = tokens.SobreSRGB(fondo, tema.Color(a.sobre(), v))
	case fondo.A == 0:
		// Con borde y sin fondo, la caja se pinta como un rectángulo del color del borde
		// con el relleno encima: un relleno transparente dejaría ver el borde ENTERO,
		// como un botón gris. Se pinta del color de lo que hay debajo.
		fondo = tema.Color(a.sobre(), v)
	}
	r.caja.Pintar(fondo, borde)
	lineas := lineasAccion(a)
	if len(r.rotulos) != len(lineas) {
		r.rotulos = r.rotulos[:0]
		for range lineas {
			r.rotulos = append(r.rotulos, ui.Texto("", a.Escalon, a.Peso, tinta))
		}
	}
	for i, x := range r.rotulos {
		x.Text, x.Color, x.TextStyle.Underline, x.TextStyle.Strikethrough = lineas[i], tinta, a.Subrayado, a.Tachado
		x.Refresh()
	}
	r.pintarGlifo(tinta, v)
	r.aro.Pintar(v)
	r.aro.Ver(a.Enfocado())
	r.Layout(a.Size())
}

// pintarGlifo lo rehace si es otro.
func (r *accionRenderer) pintarGlifo(tinta color.NRGBA, v tema.Variante) {
	a := r.a
	if a.Icono != r.icono {
		r.icono, r.glifo = a.Icono, nil
		if a.Icono != iconos.Ninguno {
			r.glifo = iconos.Trazo(a.Icono, a.TamIcono, a.Tinta, v)
		}
	}
	for _, g := range []*iconos.Dibujo{r.glifo, r.galon} {
		if g != nil {
			g.TenirCon(tinta)
		}
	}
}

// deslizableCon es `overflow-x-auto`: la fila se desliza de lado (con rueda, trackpad o
// dedo) y mide de alto lo que su contenido, sin la barra ni la pista superpuesta de
// `container.Scroll` (`ui.DesplazaLado`, `docs/CONVENTIONS.md` §13.2). Devuelve también
// su desplazador, para el aviso de [conMascara].
func deslizableCon(o fyne.CanvasObject) (fyne.CanvasObject, *ui.DesplazaLado) {
	d := ui.NuevoDesplazaLado(o, 0, nil)
	return d, d
}

// conMascara es `mascaraScrollX` con las flechas de `FlechasTira`: mientras en la tira
// `s` quede contenido por un lado, ese lado de `caja` —el elemento que la web enmascara,
// con su fondo y su borde— se funde en `fondo`, y con puntero lleva la flecha que la
// corre. Es ui.ConFundidos, que es de todas las tiras que se deslizan; se apaga al
// llegar al final para no anunciar lo que ya no hay.
func conMascara(caja fyne.CanvasObject, s *ui.DesplazaLado, fondo string) fyne.CanvasObject {
	return ui.ConFundidos(caja, s, fondo)
}

// contenidoDe es el tamaño mínimo de lo que va dentro de un desplazador.
func contenidoDe(o fyne.CanvasObject) fyne.Size {
	if d, ok := ui.TiraDe(o); ok {
		return d.Contenido.MinSize()
	}
	if s, ok := o.(*container.Scroll); ok {
		return s.Content.MinSize()
	}
	return o.MinSize()
}
