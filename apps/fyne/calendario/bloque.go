// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Los tres rectángulos de la rejilla horaria: `EventBlock` (el evento), `DragBlock` (el
// fantasma de lo que se arrastra o se está guardando) y `CreateDraft` (el rango que se
// pinta al crear). Los dos últimos no se pulsan: `pointer-events-none`.

// pinturaBloque calcula el fondo tintado y el borde de un bloque horario a partir del
// color del calendario de origen, mezclado contra `surface` y `border` para garantizar
// contraste AA con `text` en claro, translúcido y oscuro (`.sytue-cal-event` en app.css).
func pinturaBloque(o Ocurrencia, encima bool, v tema.Variante) (relleno, borde color.NRGBA) {
	sup, bor := tema.Color("surface", v), tema.Color("border", v)
	oscuro := v == tema.Oscuro
	var pFondo, pBorde float32
	switch {
	case o.Pasada:
		if oscuro {
			pFondo, pBorde = 0.12, 0.26
		} else {
			pFondo, pBorde = 0.07, 0.18
		}
	case Disponible(o):
		if oscuro {
			pFondo, pBorde = 0.10, 0.40
			if encima {
				pFondo, pBorde = 0.16, 0.56
			}
		} else {
			pFondo, pBorde = 0.06, 0.30
			if encima {
				pFondo, pBorde = 0.12, 0.48
			}
		}
	default:
		if oscuro {
			pFondo, pBorde = 0.22, 0.40
			if encima {
				pFondo, pBorde = 0.29, 0.56
			}
		} else {
			pFondo, pBorde = 0.13, 0.30
			if encima {
				pFondo, pBorde = 0.18, 0.48
			}
		}
	}
	return mezclar(sup, o.Color, pFondo), mezclar(bor, o.Color, pBorde)
}

// bloqueHorario es `EventBlock`:
//
//	sytue-cal-event text-text absolute rounded-md border (discontinuo si «Disponible»)
//	<span class="absolute inset-y-0 left-0 w-[3.5px]" style="background: color" />
//	<div class="py-0.5 pr-1.5 pl-2.5">título `text-xs leading-tight font-semibold` (+ video) ·
//	    franja `text-2xs leading-tight text-text-muted` (con 34 px de alto o más) ·
//	    lugar, igual que la franja (con 48 px —una hora— o más, si el evento lo tiene)
//
// En el día del teléfono, con 64 px o más, el título va en dos líneas (`line-clamp-2`).
//
// El arrastre no es suyo sino del cuerpo, que sabe qué bloque hay bajo el puntero: así
// los tres gestos se deciden en un sitio.
type bloqueHorario struct {
	widget.BaseWidget
	p         *Pantalla
	bl        Bloque[Ocurrencia]
	dia       int
	sinTitulo string
	// enTelefono es el día del teléfono: con alto de sobra, el título va en dos líneas.
	enTelefono bool
	// alPasar es el título entero al dejar el ratón encima, si va cortado.
	alPasar alPasar

	encima, enfocado bool
}

var (
	_ fyne.Tappable     = (*bloqueHorario)(nil)
	_ fyne.Focusable    = (*bloqueHorario)(nil)
	_ desktop.Hoverable = (*bloqueHorario)(nil)
)

func nuevoBloqueHorario(p *Pantalla, bl Bloque[Ocurrencia], dia int, sinTitulo string) *bloqueHorario {
	b := &bloqueHorario{p: p, bl: bl, dia: dia, sinTitulo: sinTitulo}
	b.ExtendBaseWidget(b)
	return b
}

// Tapped abre la vista rápida: es el «clic sin mover» de la web.
func (b *bloqueHorario) Tapped(*fyne.PointEvent) {
	b.alPasar.cerrar()
	if b.p.AlAbrirEvento != nil {
		b.p.AlAbrirEvento(b.bl.Item, b)
	}
}

func (b *bloqueHorario) FocusGained()                   { b.enfocado = true; b.Refresh() }
func (b *bloqueHorario) FocusLost()                     { b.enfocado = false; b.Refresh() }
func (b *bloqueHorario) TypedRune(rune)                 {}
func (b *bloqueHorario) TypedKey(e *fyne.KeyEvent)      { pulsarConTecla(b, e, func() { b.Tapped(nil) }) }
func (b *bloqueHorario) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *bloqueHorario) MouseMoved(*desktop.MouseEvent) {}
func (b *bloqueHorario) MouseOut()                      { b.encima = false; b.Refresh() }

// AccessibilityLabel es «título, hora» (`grid.blockAria`).
func (b *bloqueHorario) AccessibilityLabel() string {
	ini, _ := ocurrenciaInstantes(b.bl.Item, b.p.zona())
	return conRechazo(b.p.t("grid.blockAria", i18n.Vars{
		"title": b.titulo(), "time": textoHora(b.p.locale(), ini),
	}), b.bl.Item, b.p.t("guests.status.declined", nil))
}
func (b *bloqueHorario) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (b *bloqueHorario) titulo() string { return resumenDe(b.bl.Item, b.sinTitulo) }

func (b *bloqueHorario) rango() string {
	ini, _ := ocurrenciaInstantes(b.bl.Item, b.p.zona())
	return rangoHoras(b.p, ini, b.bl.Desde, b.bl.Hasta, b.p.zona())
}

func (b *bloqueHorario) pesoTitulo() ui.Peso {
	if b.bl.Item.Pasada {
		return ui.Medio
	}
	return ui.SemiNegrita
}

func (b *bloqueHorario) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	libre := Disponible(b.bl.Item)
	relleno, borde := pinturaBloque(b.bl.Item, false, v)
	r := &bloqueRenderer{
		b:      b,
		libre:  libre,
		franja: canvas.NewRectangle(b.bl.Item.Color),
		titulo: ui.Texto(b.titulo(), tema.TextoXS, b.pesoTitulo(), tema.Color("text", v)),
		rango:  ui.Texto(b.rango(), tema.Texto2XS, ui.Normal, tema.Color("text-muted", v)),
		lugar:  ui.Texto("", tema.Texto2XS, ui.Normal, tema.Color("text-muted", v)),
		sigue:  ui.Texto("", tema.TextoXS, b.pesoTitulo(), tema.Color("text", v)),
		asa:    canvas.NewRectangle(color.NRGBA{}),
		aro:    ui.NuevoAro(tema.RadioMD, 0, v),
	}
	r.lugar.Hidden, r.sigue.Hidden = true, true
	r.asa.CornerRadius = 1.25
	r.asa.Hidden = true
	if libre {
		r.fondoLibre = canvas.NewRectangle(relleno)
		r.fondoLibre.CornerRadius = tema.RadioMD
		r.bordeLibre = ui.NuevoBordeDiscontinuo(tema.Borde, tema.RadioMD, "border")
	} else {
		r.caja = ui.NuevaCaja(relleno, borde, tema.RadioMD)
	}
	// La franja va DENTRO del borde y la recorta el `overflow-hidden` con el radio de
	// dentro, uno menos que el de la caja.
	r.franja.TopLeftCornerRadius = tema.RadioMD - tema.Borde
	r.franja.BottomLeftCornerRadius = tema.RadioMD - tema.Borde
	var objs []fyne.CanvasObject
	if libre {
		objs = append(objs, r.fondoLibre, r.bordeLibre)
	} else {
		objs = append(objs, r.caja.Objetos()...)
	}
	objs = append(objs, r.franja, r.titulo, r.sigue, r.rango, r.lugar)
	if strings.TrimSpace(b.bl.Item.Event.ConferenceURL) != "" {
		r.video = iconos.Trazo(iconos.Video, 11, "text-muted", v)
		objs = append(objs, r.video.Objeto())
	}
	objs = append(objs, r.asa)
	r.objetos = r.aro.Antes(objs...)
	r.Refresh()
	return r
}

type bloqueRenderer struct {
	b                    *bloqueHorario
	libre                bool
	caja                 *ui.Caja
	fondoLibre           *canvas.Rectangle
	bordeLibre           *ui.BordeDiscontinuo
	franja               *canvas.Rectangle
	titulo, rango, lugar *canvas.Text
	sigue                *canvas.Text // la segunda línea del título, en el teléfono
	video                *iconos.Dibujo
	asa                  *canvas.Rectangle
	aro                  *ui.Aro
	objetos              []fyne.CanvasObject
}

func (r *bloqueRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, 0) }
func (r *bloqueRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *bloqueRenderer) Destroy()                     {}

func (r *bloqueRenderer) Layout(t fyne.Size) {
	if r.libre {
		r.fondoLibre.Move(fyne.NewPos(0, 0))
		r.fondoLibre.Resize(t)
		r.bordeLibre.Move(fyne.NewPos(0, 0))
		r.bordeLibre.Resize(t)
	} else {
		r.caja.Redimensionar(t)
	}
	var reservaVideo float32
	if r.video != nil && t.Width >= 40 {
		reservaVideo = 11 + tema.Espacio(1)
	}
	colocarContenidoBloque(t, r.franja, r.titulo, r.rango, r.b.titulo(), r.b.rango(), r.b.pesoTitulo(), t.Height >= AltoConRango, reservaVideo)
	if r.video != nil {
		if reservaVideo > 0 {
			r.video.Objeto().Show()
			x := t.Width - tema.Borde - espacio1p5 - 11
			y := yTituloBloque(t.Height) + (escalonTight(tema.TextoXS).Linea-11)/2
			r.video.Colocar(x, y, 11)
		} else {
			r.video.Objeto().Hide()
		}
	}
	r.colocarLugar(t, r.colocarSigue(t, reservaVideo))
	r.colocarAsa(t)
	r.aro.Colocar(t)
}

func (r *bloqueRenderer) colocarAsa(t fyne.Size) {
	mostrar := r.b.encima && !r.b.bl.Item.SoloLectura && !ui.EsTactil() && t.Height >= AltoConAsa && t.Width >= 36
	r.asa.Hidden = !mostrar
	if !mostrar {
		return
	}
	const w, h float32 = 28, 2.5
	r.asa.Move(fyne.NewPos((t.Width-w)/2, t.Height-tema.Borde-h-2))
	r.asa.Resize(fyne.NewSize(w, h))
}

// colocarSigue parte el título en dos líneas en el teléfono, si el bloque tiene alto y el
// título no cabe en una, y baja la franja horaria. Devuelve lo que ha bajado.
func (r *bloqueRenderer) colocarSigue(t fyne.Size, reservaVideo float32) float32 {
	r.sigue.Hidden = true
	if !r.b.enTelefono || t.Height < AltoDosLineas {
		return 0
	}
	x := tema.Borde + espacio2p5
	cabe := max(t.Width-x-espacio1p5-tema.Borde-reservaVideo, 0)
	titulo := ui.NuevoParrafoConTinta(r.b.titulo(), tema.TextoXS, r.b.pesoTitulo(), color.NRGBA{}).Recortado(2)
	lineas := ui.LineasDe(titulo, cabe)
	if len(lineas) < 2 {
		return 0
	}
	e := escalonTight(tema.TextoXS)
	y := yTituloBloque(t.Height)
	ui.Truncar(r.titulo, lineas[0], tema.TextoXS, r.b.pesoTitulo(), cabe)
	ui.Truncar(r.sigue, lineas[1], tema.TextoXS, r.b.pesoTitulo(), cabe)
	ui.ColocarTexto(r.titulo, e, x, y)
	ui.ColocarTexto(r.sigue, e, x, y+e.Linea)
	ui.ColocarTexto(r.rango, escalonTight(tema.Texto2XS), x, y+2*e.Linea)
	r.sigue.Hidden = false
	return e.Linea
}

// colocarLugar pone el lugar del evento en una tercera línea, bajo la franja horaria,
// cuando el bloque tiene alto para ella: así se sabe ADÓNDE hay que ir sin abrir el
// evento. `baja` es lo que ocupa la segunda línea del título.
func (r *bloqueRenderer) colocarLugar(t fyne.Size, baja float32) {
	lugar := strings.TrimSpace(r.b.bl.Item.Event.Location)
	r.lugar.Hidden = lugar == "" || t.Height < AltoConLugar
	if r.lugar.Hidden {
		return
	}
	x := tema.Borde + espacio2p5
	cabe := max(t.Width-x-espacio1p5-tema.Borde, 0)
	y := tema.Borde + espacio0p5 + escalonTight(tema.TextoXS).Linea + baja + escalonTight(tema.Texto2XS).Linea
	ui.Truncar(r.lugar, lugar, tema.Texto2XS, ui.Normal, cabe)
	ui.ColocarTexto(r.lugar, escalonTight(tema.Texto2XS), x, y)
}

// yTituloBloque es dónde empieza la línea del título: arriba, dentro de `py-0.5`. Si el
// bloque no tiene alto para el borde, el `py-0.5` y la línea —uno de 20 minutos ocupa
// 16 px y eso pide 21—, centrada, como el `justify-center` de la web: arriba, el borde de
// abajo le pisaba la letra.
func yTituloBloque(alto float32) float32 {
	linea := escalonTight(tema.TextoXS).Linea
	if alto < 2*(tema.Borde+espacio0p5)+linea {
		return (alto - linea) / 2
	}
	return tema.Borde + espacio0p5
}

// colocarContenidoBloque reparte lo de dentro de un bloque: la franja de color pegada al
// borde de la izquierda, y el título y la franja horaria dentro de `py-0.5 pr-1.5 pl-2.5`.
func colocarContenidoBloque(t fyne.Size, franja *canvas.Rectangle, titulo, rango *canvas.Text, tt, rt string, peso ui.Peso, conRango bool, reservaDer float32) {
	franja.Move(fyne.NewPos(tema.Borde, tema.Borde))
	franja.Resize(fyne.NewSize(AnchoFranjaColor, max(t.Height-2*tema.Borde, 0)))
	x := tema.Borde + espacio2p5
	cabe := max(t.Width-x-espacio1p5-tema.Borde, 0)
	y := yTituloBloque(t.Height)
	ui.Truncar(titulo, tt, tema.TextoXS, peso, max(cabe-reservaDer, 0))
	ui.ColocarTexto(titulo, escalonTight(tema.TextoXS), x, y)
	rango.Hidden = !conRango
	if conRango {
		ui.Truncar(rango, rt, tema.Texto2XS, ui.Normal, cabe)
		ui.ColocarTexto(rango, escalonTight(tema.Texto2XS), x, y+escalonTight(tema.TextoXS).Linea)
	}
}

func (r *bloqueRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	relleno, borde := pinturaBloque(r.b.bl.Item, r.b.encima, v)
	if r.libre {
		r.fondoLibre.FillColor = relleno
		r.fondoLibre.Refresh()
		r.bordeLibre.Refresh()
	} else {
		r.caja.Pintar(relleno, borde)
	}
	// Lo que ya pasó, en tenue, y lo rechazado, tachado (`apagados.go`).
	r.franja.FillColor = tintaPunto(r.b.bl.Item, relleno)
	r.franja.Refresh()
	r.titulo.Color = tintaTitulo(r.b.bl.Item, v)
	tachar(r.titulo, r.b.bl.Item)
	r.sigue.Color = r.titulo.Color
	tachar(r.sigue, r.b.bl.Item)
	r.rango.Color = tema.Color("text-muted", v)
	r.lugar.Color = r.rango.Color
	if r.video != nil {
		r.video.Tenir("text-muted", v)
	}
	r.asa.FillColor = mezclar(relleno, tema.Color("text-subtle", v), 0.5)
	r.colocarAsa(r.b.Size())
	r.asa.Refresh()
	r.titulo.Refresh()
	r.sigue.Refresh()
	r.rango.Refresh()
	r.lugar.Refresh()
	r.aro.Ver(r.b.enfocado)
	visto := []string{r.titulo.Text}
	if !r.sigue.Hidden {
		visto = append(visto, r.sigue.Text)
	}
	r.objetos = r.b.alPasar.poner(r.objetos, r.b.encima, siCortado(r.b.titulo(), visto...), r.b.Size())
}

// bloqueFantasma es `DragBlock`: `bg-surface border shadow-sm`, con la franja en el
// acento por defecto y siempre con su rango. Al guardar va al 70 % (`opacity-70`).
//
// ponytail: Fyne no tiene opacidad de grupo, así que el 70 % se aplana contra la
// superficie; sobre una línea de hora el píxel de debajo no se ve a través. Es el mismo
// aplanado que la cortina de recarga y no se nota fuera de ese píxel.
type bloqueFantasma struct {
	widget.BaseWidget
	titulo, rango string
	guardando     bool
}

func nuevoBloqueFantasma() *bloqueFantasma {
	f := &bloqueFantasma{}
	f.ExtendBaseWidget(f)
	f.Hide()
	return f
}

func (f *bloqueFantasma) poner(titulo, rango string, guardando bool) {
	f.titulo, f.rango, f.guardando = titulo, rango, guardando
	f.Refresh()
}

func (f *bloqueFantasma) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &fantasmaRenderer{
		f:      f,
		sombra: ui.NuevaSombra(tema.SombraSM, tema.RadioMD),
		caja:   ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioMD),
		franja: canvas.NewRectangle(AcentoPorDefecto),
		titulo: ui.Texto("", tema.TextoXS, ui.SemiNegrita, tema.Color("text", v)),
		rango:  ui.Texto("", tema.Texto2XS, ui.Normal, tema.Color("text-muted", v)),
	}
	r.franja.TopLeftCornerRadius = tema.RadioMD - tema.Borde
	r.franja.BottomLeftCornerRadius = tema.RadioMD - tema.Borde
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.franja, r.titulo, r.rango)
	r.Refresh()
	return r
}

type fantasmaRenderer struct {
	f             *bloqueFantasma
	sombra        *ui.Sombra
	caja          *ui.Caja
	franja        *canvas.Rectangle
	titulo, rango *canvas.Text
	objetos       []fyne.CanvasObject
}

func (r *fantasmaRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, 0) }
func (r *fantasmaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *fantasmaRenderer) Destroy()                     {}

func (r *fantasmaRenderer) Layout(t fyne.Size) {
	r.sombra.Ajustar(fyne.NewPos(0, 0), t, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.caja.Redimensionar(t)
	colocarContenidoBloque(t, r.franja, r.titulo, r.rango, r.f.titulo, r.f.rango, ui.SemiNegrita, true, 0)
}

func (r *fantasmaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := tema.Color("surface", v)
	tinta := func(c color.NRGBA) color.NRGBA {
		if r.f.guardando {
			return mezclar(fondo, c, 0.7)
		}
		return c
	}
	r.caja.Pintar(fondo, tinta(tema.Color("border", v)))
	r.franja.FillColor = tinta(AcentoPorDefecto)
	r.titulo.Text, r.rango.Text = r.f.titulo, r.f.rango
	r.titulo.Color, r.rango.Color = tinta(tema.Color("text", v)), tinta(tema.Color("text-muted", v))
	r.Layout(r.f.Size())
	for _, o := range []fyne.CanvasObject{r.franja, r.titulo, r.rango} {
		o.Refresh()
	}
}

// borrador es `CreateDraft`: el rango que se pinta al crear arrastrando.
//
//	border-primary bg-primary/10 absolute inset-x-0.5 rounded-md border
//	<div class="text-primary-text text-2xs px-2 py-0.5 font-medium tabular-nums">
type borrador struct {
	widget.BaseWidget
	rotulo string
}

func nuevoBorrador() *borrador {
	b := &borrador{}
	b.ExtendBaseWidget(b)
	b.Hide()
	return b
}

func (b *borrador) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &borradorRenderer{
		b:     b,
		caja:  ui.NuevaCaja(color.NRGBA{}, tema.Color("primary", v), tema.RadioMD),
		texto: ui.Texto("", tema.Texto2XS, ui.Medio, tema.Color("primary-text", v)),
	}
	r.objetos = append(r.caja.Objetos(), r.texto)
	r.Refresh()
	return r
}

type borradorRenderer struct {
	b       *borrador
	caja    *ui.Caja
	texto   *canvas.Text
	objetos []fyne.CanvasObject
}

func (r *borradorRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, 0) }
func (r *borradorRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *borradorRenderer) Destroy()                     {}

func (r *borradorRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	ui.ColocarTexto(r.texto, tema.Texto2XS, tema.Borde+espacio2, tema.Borde+espacio0p5)
}

// Refresh: `bg-primary/10` es el token al 10 % de su alfa, y como la caja pinta el borde
// como un rectángulo lleno por debajo del relleno, el relleno se compone YA sobre la
// superficie para que el borde no asome por dentro.
func (r *borradorRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.caja.Pintar(mezclar(tema.Color("surface", v), tema.Color("primary", v), 0.1), tema.Color("primary", v))
	r.texto.Text = r.b.rotulo
	r.texto.Color = tema.Color("primary-text", v)
	r.texto.Refresh()
	r.Layout(r.b.Size())
}
