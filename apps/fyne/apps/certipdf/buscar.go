// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

/*
El panel BUSCAR (`Buscar` de `Paneles.tsx`): buscar en el texto de TODO el documento y,
debajo, reemplazar.

Buscar lo hace el motor (`buscar-zonas`, en hallazgos.go), no sobre lo dibujado: el
buscador de un visor solo encontraría lo que ya está pintado, y aquí solo están pintadas
las páginas por las que se ha pasado. Reemplazar cuelga de la búsqueda porque es la misma
pregunta: primero se ve qué hay y qué cambiaría —y si el texto nuevo va a quedar apretado,
porque un PDF no tiene reflujo—, y solo después se cambia, en una copia.
*/

// Coincidencia es un fragmento que casa con la búsqueda, con lo que pasaría al cambiarlo.
type Coincidencia struct {
	Pagina  int    `json:"pagina"`
	ID      int    `json:"id"`
	Antes   string `json:"antes"`
	Despues string `json:"despues"`
	// Cabe es falso si el texto nuevo va a quedar apretado.
	Cabe bool `json:"cabe"`
}

// panelBuscar es el estado del panel: sobrevive a cambiar de pestaña y a recomponer.
type panelBuscar struct {
	l *PanelLateral

	campo, reemplazo *ui.Entrada
	consulta         string
	// filas son las de los resultados, desde el número `desde`; posicion repinta la cuenta.
	filas     []*filaResultado
	desde     int
	posicion  func()
	abierto   bool
	revisando bool
	// coincidencias es nil mientras no se haya preguntado qué cambiaría.
	coincidencias []Coincidencia
	revisadas     bool
	censurar      censurarBuscando
	marcar        marcarBuscando

	vista *fyne.Container
}

func (l *PanelLateral) buscar() fyne.CanvasObject {
	if l.buscarP == nil {
		b := &panelBuscar{l: l}
		// `rounded-md` en la clase, pero Chromium pinta el `type="search"` con su radio
		// propio: medido, 4.
		b.campo = nuevoCampoPanel(l.t("pdf.search.placeholder", nil), tema.Espacio(1.5), 4, anchoUtil())
		b.campo.Busqueda = true // `type="search"`
		if l.pant != nil {
			b.consulta = l.pant.halla.consulta // la de [Pantalla.buscarEsto]
			b.campo.PonerTexto(b.consulta)
		}
		b.campo.AlCambiar(b.alEscribir)
		b.campo.AlTeclear = b.teclaDeBuscar
		b.reemplazo = nuevoCampoPanel(l.t("pdf.replace.placeholder", nil), tema.Espacio(1.5), tema.RadioMD,
			anchoUtil()-2*tema.Borde-2*tema.Espacio(2))
		b.vista = container.New(ui.Columna{Hueco: tema.Espacio(2)})
		l.buscarP = b
	}
	if p := l.pant; p != nil && p.halla.consulta != strings.TrimSpace(l.buscarP.consulta) {
		p.resaltar(l.buscarP.consulta) // al salir de la pestaña se quitó de las hojas
	}
	l.buscarP.rehacer()
	// El foco entra en el campo al abrir la pestaña: es lo que hace que Ctrl+F sirva.
	campo := l.buscarP.campo
	fyne.Do(func() {
		if c := fyne.CurrentApp().Driver().CanvasForObject(campo); c != nil {
			c.Focus(campo)
		}
	})
	return l.buscarP.vista
}

func (b *panelBuscar) t(clave string) string { return b.l.t(clave, nil) }

func (b *panelBuscar) alEscribir(q string) {
	b.consulta = q
	b.l.pant.resaltar(q)
	b.rehacer()
}

// rehacer recompone el panel con su estado; el campo es el MISMO objeto, así que no
// pierde el foco ni el cursor.
func (b *panelBuscar) rehacer() {
	l := b.l
	partes := append([]fyne.CanvasObject{b.campo}, b.mandosDeHallazgos()...)
	if l.pant != nil {
		partes = append(partes, container.New(alPrincipio{},
			paraElDedo(botonPanel(b.t("pdf.many.open"), tema.Texto2XS, tema.Espacio(1), l.pant.buscarEnVarios))))
	}
	if l.sinCapaDeTexto() {
		partes = append(partes, avisoAmbar(b.t("pdf.search.scanned"), anchoUtil()))
	}
	partes = append(partes, b.cajaReemplazar())
	partes = append(partes, b.cajaMarcar()...)
	partes = append(partes, b.cajaCensurar())
	partes = append(partes, b.resultados()...)
	b.vista.Objects = partes
	b.vista.Refresh()
}

// cajaReemplazar es el `<details>` de reemplazar en todo el documento.
func (b *panelBuscar) cajaReemplazar() fyne.CanvasObject {
	l := b.l
	resumen := nuevoDetalles(b.t("pdf.replace.title"), b.abierto, func(a bool) {
		b.abierto = a
		b.rehacer()
	})
	dentro := []fyne.CanvasObject{resumen}
	if b.abierto {
		ancho := anchoUtil() - 2*tema.Borde - 2*tema.Espacio(2)
		rotulo := "pdf.replace.check"
		if b.revisando {
			rotulo = "pdf.replace.checking"
		}
		revisar := botonPanel(b.t(rotulo), tema.Texto2XS, tema.Espacio(1), b.revisar)
		revisar.Inerte = b.revisando || l.trabajando() || strings.TrimSpace(b.consulta) == ""
		cuerpo := append([]fyne.CanvasObject{b.reemplazo, container.New(alPrincipio{}, revisar)}, b.coincidenciasVista(ancho)...)
		dentro = append(dentro, container.New(ui.Margen{Arr: tema.Espacio(2)},
			container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, cuerpo...)))
	}
	return nuevoRecuadroDe(container.New(ui.Columna{}, dentro...), anchoUtil())
}

func (b *panelBuscar) coincidenciasVista(ancho float32) []fyne.CanvasObject {
	l := b.l
	if !b.revisadas {
		return nil
	}
	if len(b.coincidencias) == 0 {
		return []fyne.CanvasObject{ui.NuevoRotulo(b.t("pdf.replace.none"), tema.Texto2XS, ui.Normal, "text-subtle")}
	}
	n := len(b.coincidencias)
	out := []fyne.CanvasObject{ui.NuevoRotulo(l.t("pdf.replace.found", i18n.Vars{"count": n}), tema.Texto2XS, ui.Normal, "text")}
	apretadas := 0
	for _, c := range b.coincidencias {
		if !c.Cabe {
			apretadas++
		}
	}
	// Sin reflujo, un texto más largo se aprieta hasta que se nota: decirlo ANTES.
	if apretadas > 0 {
		out = append(out, avisoAmbar(l.t("pdf.replace.tight", i18n.Vars{"count": apretadas}), ancho))
	}
	filas := make([]fyne.CanvasObject, 0, min(n, 40))
	for _, c := range b.coincidencias[:min(n, 40)] {
		filas = append(filas, b.filaCoincidencia(c, ancho))
	}
	// `max-h-40 overflow-auto space-y-1`.
	lista := container.NewVScroll(container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...))
	out = append(out, container.New(topeAlto{alto: tema.Espacio(40)}, lista))
	aplicar := botonPrimario(l.t("pdf.replace.apply", i18n.Vars{"count": n}), tema.TextoXS, tema.Espacio(3), tema.Espacio(1.5), b.aplicar)
	aplicar.Inerte = l.trabajando()
	return append(out, container.New(alPrincipio{}, aplicar))
}

// filaCoincidencia es `bg-bg-subtle rounded-sm px-2 py-1`: la página, lo de antes tachado
// y lo de después, en ámbar si va a quedar apretado.
func (b *panelBuscar) filaCoincidencia(c Coincidencia, ancho float32) fyne.CanvasObject {
	l := b.l
	dentro := ancho - 2*tema.Espacio(2)
	n := c.Pagina + 1
	ir := enlaceBoton(l.t("pdf.page.n", i18n.Vars{"n": l.c.NombreDePagina(n)}), "primary-text", func() {
		if l.AlIrA != nil {
			l.AlIrA(n)
		}
	})
	tinta := "text"
	if !c.Cabe {
		tinta = "warning-text"
	}
	fondo := ui.NuevoLiso("bg-subtle")
	fondo.Radio = tema.RadioSM
	return container.NewStack(fondo, container.New(ui.Margen{Izq: tema.Espacio(2), Arr: tema.Espacio(1), Der: tema.Espacio(2), Abj: tema.Espacio(1)},
		container.New(ui.Columna{}, container.New(alPrincipio{}, ir),
			nuevoTachado(c.Antes, tema.Texto2XS, "text-subtle", dentro),
			rotuloRecortado(c.Despues, tema.Texto2XS, ui.Normal, tinta, dentro))))
}

// revisar pide qué cambiaría, sin cambiar nada.
func (b *panelBuscar) revisar() {
	p := b.l.pant
	if p == nil || p.doc == nil || strings.TrimSpace(b.consulta) == "" {
		return
	}
	b.revisando = true
	b.rehacer()
	doc := p.doc
	busqueda, _ := json.Marshal(map[string]string{"buscar": b.consulta, "reemplazar": b.reemplazo.Texto()})
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r struct {
			Coincidencias []Coincidencia `json:"coincidencias"`
		}
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "buscar-reemplazar", "busqueda": string(busqueda)}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			b.revisando, b.revisadas = false, true
			b.coincidencias = r.Coincidencias
			if err != nil {
				b.coincidencias = nil
			}
			b.rehacer()
		})
	}()
}

// aplicar reemplaza en una copia (`reemplazar-texto` deja SIEMPRE copia).
func (b *panelBuscar) aplicar() {
	p := b.l.pant
	if p == nil {
		return
	}
	busqueda, _ := json.Marshal(map[string]string{"buscar": b.consulta, "reemplazar": b.reemplazo.Texto()})
	p.Aplicar(api.PDFCambio{
		Op:     "reemplazar-texto",
		Campos: map[string]string{"aplicar": "1", "busqueda": string(busqueda)},
		Sufijo: b.t("pdf.suffix.edited"),
	}, b.t("pdf.replace.done"), func(bool) {
		b.coincidencias, b.revisadas = nil, false
		b.rehacer()
	})
}

// ---- piezas de este panel ----

// filaResultado es `hover:bg-bg-subtle w-full rounded-md p-1.5 text-left`: la página en
// `text-2xs text-text-subtle` y el fragmento en `text-xs`, como mucho dos líneas.
type filaResultado struct {
	ui.Pulsable
	pagina string
	parr   *ui.Parrafo
	ancho  float32
	// actual es la del que se mira.
	actual bool
	// alMover, si está, es ir a la siguiente (1) o a la anterior (-1) con las flechas.
	alMover func(paso int)
}

// letrasPorDelante son las que se dejan ver: con más, lo encontrado se iría a la segunda línea.
const letrasPorDelante = 24

func nuevaFilaResultado(pagina string, z ZonaEncontrada, ancho float32, alPulsar func()) *filaResultado {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	antes := z.Antes
	if rs := []rune(antes); len(rs) > letrasPorDelante {
		antes = string(rs[len(rs)-letrasPorDelante:])
		if _, entera, hay := strings.Cut(antes, " "); hay {
			antes = entera
		}
		antes = "…" + antes
	}
	texto := antes + z.Texto + z.Despues
	f := &filaResultado{
		pagina: pagina, ancho: ancho,
		parr: ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text", v).Recortado(2).A(ancho-2*tema.Espacio(1.5)).
			Resaltando(z.Texto, fondoDeHallazgo(v)),
	}
	f.Nombre, f.AlPulsar = pagina+". "+texto, alPulsar
	f.ExtendBaseWidget(f)
	return f
}

// TypedKey lleva las flechas a la fila de al lado.
func (f *filaResultado) TypedKey(e *fyne.KeyEvent) {
	switch {
	case f.alMover != nil && e.Name == fyne.KeyDown:
		f.alMover(1)
	case f.alMover != nil && e.Name == fyne.KeyUp:
		f.alMover(-1)
	default:
		f.Pulsable.TypedKey(e)
	}
}

func (f *filaResultado) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSize(f.ancho, tema.Texto2XS.Linea+f.parr.MinSize().Height+2*tema.Espacio(1.5))
}

func (f *filaResultado) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaResultadoRenderer{
		f: f, fondo: canvas.NewRectangle(tema.Color("bg-subtle", v)),
		aro:    ui.NuevoAro(tema.RadioMD, ui.SinHueco, v).Abierto(),
		pagina: ui.Texto(f.pagina, tema.Texto2XS, ui.Normal, tema.Color("text-subtle", v)),
	}
	r.fondo.CornerRadius = tema.RadioMD
	r.Refresh()
	return r
}

type filaResultadoRenderer struct {
	f      *filaResultado
	fondo  *canvas.Rectangle
	aro    *ui.Aro
	pagina *canvas.Text
}

func (r *filaResultadoRenderer) MinSize() fyne.Size { return r.f.MinSize() }
func (r *filaResultadoRenderer) Destroy()           {}
func (r *filaResultadoRenderer) Objects() []fyne.CanvasObject {
	return r.aro.Antes(r.fondo, r.pagina, r.f.parr)
}

func (r *filaResultadoRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Resize(t)
	m := tema.Espacio(1.5)
	ui.ColocarTexto(r.pagina, tema.Texto2XS, m, m)
	r.f.parr.Move(fyne.NewPos(m, m+tema.Texto2XS.Linea))
	r.f.parr.Resize(fyne.NewSize(t.Width-2*m, r.f.parr.MinSize().Height))
}

func (r *filaResultadoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.Hidden = !r.f.Encima() && !r.f.actual
	r.fondo.FillColor = tema.Color("bg-subtle", v)
	if r.f.actual {
		r.fondo.FillColor = tema.Color("selected", v)
	}
	r.fondo.Refresh()
	r.pagina.Color = tema.Color("text-subtle", v)
	r.pagina.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.Layout(r.f.Size())
}

// alPrincipio es `self-start`: el hijo a su ancho, pegado a la izquierda.
type alPrincipio struct{}

func (alPrincipio) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (alPrincipio) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(objs[0].MinSize())
}

// topeAlto es `max-h-*`: el hijo mide lo que pida, hasta el tope; pasado, se desplaza.
type topeAlto struct{ alto float32 }

func (t topeAlto) MinSize(objs []fyne.CanvasObject) fyne.Size {
	m := contenidoDe(objs[0])
	return fyne.NewSize(m.Width, min(m.Height, t.alto))
}

func (t topeAlto) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(s)
}

// recuadroDe es un [recuadro] (`border rounded-md p-2`) que llena el ancho del panel.
func nuevoRecuadroDe(dentro fyne.CanvasObject, ancho float32) fyne.CanvasObject {
	return container.New(anchoFijo{ancho: ancho}, nuevoRecuadro(dentro))
}

// anchoFijo le da al hijo un ancho fijo y su alto mínimo.
type anchoFijo struct{ ancho float32 }

func (a anchoFijo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(a.ancho, objs[0].MinSize().Height)
}

func (a anchoFijo) Layout(objs []fyne.CanvasObject, s fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(a.ancho, s.Height))
}

var _ fyne.Widget = (*filaResultado)(nil)
