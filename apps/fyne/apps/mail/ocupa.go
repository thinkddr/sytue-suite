// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"context"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # «Qué ocupa más»
//
// Se mira en el dispositivo, página a página: ni el servicio ni la bóveda ordenan por tamaño.

const (
	paginasDeOcupa = 40 // dos mil mensajes
	filasDeOcupa   = 50
)

// losQueMasOcupan ordena de mayor a menor y, a igual tamaño, el más reciente primero. Sin
// tamaño no se puede decir que ocupe: no sale.
func losQueMasOcupan(ms []api.MailMessage) []api.MailMessage {
	out := slices.DeleteFunc(slices.Clone(ms), func(m api.MailMessage) bool { return m.Size <= 0 })
	slices.SortStableFunc(out, func(a, b api.MailMessage) int {
		return cmp.Or(cmp.Compare(b.Size, a.Size), b.ReceivedAt.Compare(a.ReceivedAt))
	})
	return out[:min(len(out), filasDeOcupa)]
}

// ocupa es el diálogo abierto.
type ocupa struct {
	b        *Buzon
	d        *ui.Dialogo
	caja     *fyne.Container
	ancho    float32
	vistos   []api.MailMessage
	tirados  map[string]bool
	mirando  bool
	fallo    bool
	completo bool
	ctx      context.Context
	parar    context.CancelFunc
}

// verLoQueOcupa abre el diálogo desde el medidor o desde Ajustes. Cerrarlo para la búsqueda.
func (b *Buzon) verLoQueOcupa() *ocupa {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return nil
	}
	b.P.CerrarCajon()
	t := b.P.T
	o := &ocupa{
		b: b, ancho: AnchoCuerpoDialogo(ui.DialogoLG, lienzo.Size().Width),
		caja: container.New(ui.Columna{Hueco: tema.Espacio(3)}), tirados: map[string]bool{},
	}
	o.ctx, o.parar = context.WithCancel(b.ctx)
	cerrar := ui.NuevoBoton(t.T("common.close", nil), func() { o.d.AlCerrar() }).Con(ui.Secundario, ui.TallaMD)
	o.d = ui.NuevoDialogo(t.T("largest.title", nil), o.caja).Con(ui.DialogoLG, cerrar)
	o.d.RotuloCerrar = t.T("ui.close", nil)
	o.d.AlCerrar = func() {
		o.parar()
		o.d.Cerrar()
	}
	o.d.Mostrar(lienzo)
	o.mirar()
	return o
}

// mirar pide la página que sigue a lo ya visto, hasta acabar o llegar al tope.
func (o *ocupa) mirar() {
	o.mirando, o.fallo = true, false
	o.pintar()
	desde := len(o.vistos)
	pedir(o.b, func(context.Context) ([]api.MailMessage, error) {
		//nolint:contextcheck // o.ctx cuelga de b.ctx y además se corta al cerrar el diálogo.
		return o.b.S.Search(o.ctx, "has:attachment", desde, PorPagina)
	}, func(ms []api.MailMessage, err error) {
		if o.ctx.Err() != nil {
			return
		}
		o.mirando = false
		if err != nil {
			o.fallo = true
			o.pintar()
			return
		}
		o.vistos = append(o.vistos, ms...)
		o.completo = len(ms) < PorPagina
		if o.completo || len(o.vistos) >= paginasDeOcupa*PorPagina {
			o.pintar()
			return
		}
		o.mirar()
	})
}

func (o *ocupa) pintar() {
	t := o.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	meta := func(texto string) fyne.CanvasObject {
		return ui.NuevoParrafo(texto, tema.TextoXS, ui.Normal, "text-subtle", v).A(o.ancho)
	}
	mayores := losQueMasOcupan(slices.DeleteFunc(slices.Clone(o.vistos), func(m api.MailMessage) bool { return o.tirados[m.ID] }))
	objs := []fyne.CanvasObject{ui.NuevoParrafo(t.T("largest.body", nil), tema.TextoSM, ui.Normal, "text-muted", v).A(o.ancho)}
	switch {
	case o.fallo:
		objs = append(objs, o.b.franjaReintentar("list.errorTitle", o.mirar))
	case o.mirando:
		rueda := ui.NuevaRueda(16, "text-subtle", v)
		rueda.Rotulo = t.T("common.loading", nil)
		objs = append(objs, container.New(ui.Fila{Hueco: tema.Espacio(2)}, rueda,
			ui.NuevoRotulo(t.T("largest.loading", i18n.Vars{"count": len(o.vistos)}), tema.TextoSM, ui.Normal, "text-subtle")))
	}
	acabado := !o.mirando && !o.fallo
	filas := make([]fyne.CanvasObject, 0, len(mayores))
	for _, m := range mayores {
		filas = append(filas, o.fila(m))
	}
	switch {
	case len(filas) > 0:
		objs = append(objs, enCajaConFiletes(filas))
	case acabado:
		vacio := ui.NuevoVacio(t.T("largest.empty", nil), "")
		vacio.Compacto = true
		vacio.Glifo = iconos.Trazo(iconos.Clip, ui.LadoGlifoVacioCompacto, "text-subtle", v)
		objs = append(objs, vacio)
	}
	if acabado && !o.completo {
		objs = append(objs, meta(t.T("largest.partial", i18n.Vars{"count": len(o.vistos)})))
	}
	rehacer(o.caja, append(objs, meta(t.T("largest.trashNote", nil)))...)
	o.d.Recolocar()
}

// fila es la de un mensaje: se pulsa entera para abrirlo, con el tamaño y la papelera a la
// derecha.
func (o *ocupa) fila(x api.MailMessage) fyne.CanvasObject {
	b, t := o.b, o.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	m := MensajeDe(x)
	asunto := cmp.Or(m.Asunto, t.T("common.noSubject", nil))
	sub := NombreVisible(t, m.De)
	for _, c := range b.carpetas {
		if c.ID == m.CarpetaID {
			sub += " · " + RotuloCarpeta(t, c.Name, c.Role)
		}
	}
	peso := i18n.FormatBytes(b.P.Locale, float64(x.Size))
	tamano := ui.NuevoRotulo(peso, tema.TextoSM, ui.Normal, "text")
	util := o.ancho - 2*tema.Borde - tema.Espacio(1+2) - 2*tema.Espacio(2) - tamano.MinSize().Width - tema.Espacio(3)
	var alLado []fyne.CanvasObject
	if papelera, hay := b.carpetaDeRol("trash"); hay && papelera.ID != m.CarpetaID && !b.sinRed {
		tirar := ui.NuevoBoton(t.T("action.trash", nil), func() { o.tirar(m, papelera) }).Con(ui.Fantasma, ui.TallaSM)
		tirar.Rotulo = tirar.Texto + ": " + asunto
		tirar.SoloIcono, tirar.Icono, tirar.TamIcono = true, iconos.Papelera, 16
		util -= tirar.MinSize().Width + tema.Espacio(2)
		alLado = append(alLado, tirar)
	}
	textos := container.New(ui.Columna{},
		ui.NuevoParrafo(asunto, tema.TextoSM, ui.Medio, "text", v).A(util).Recortado(1),
		ui.NuevoParrafo(sub, tema.TextoXS, ui.Normal, "text-subtle", v).A(util).Recortado(1))
	abrir := nuevoTodoPulsable(container.New(ui.MargenXY(tema.Espacio(2), tema.Espacio(1.5)),
		container.New(extremos{centro: true}, textos, tamano)), asunto+", "+sub+", "+peso, func() {
		o.d.AlCerrar()
		b.AbrirHilo(m.HiloID)
	})
	return container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(2), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
		container.New(extremos{hueco: tema.Espacio(2), centro: true}, append([]fyne.CanvasObject{abrir}, alLado...)...))
}

// tirar mueve a la papelera ese mensaje, no el hilo entero: es el que ocupa.
func (o *ocupa) tirar(m Mensaje, papelera Carpeta) {
	o.tirados[m.ID] = true
	o.b.soltarFoco() // si no, pasaría a la papelera de la fila siguiente
	o.pintar()
	o.b.moverSueltos([]string{m.ID}, papelera, map[string][]string{m.CarpetaID: {m.ID}}, func() {
		delete(o.tirados, m.ID)
		if o.ctx.Err() == nil {
			o.pintar()
		}
	})
}

// ---- Un trozo entero, pulsable ----

// todoPulsable es un trozo de página convertido en botón: el medidor de almacenamiento del
// lateral o la fila de un mensaje. `foco` y `encima` son los tokens de su aro y su velo; sin
// `encima` no se tiñe.
type todoPulsable struct {
	ui.Pulsable
	dentro       fyne.CanvasObject
	foco, encima string
}

func nuevoTodoPulsable(dentro fyne.CanvasObject, rotulo string, alPulsar func()) *todoPulsable {
	m := &todoPulsable{dentro: dentro, foco: "focus-ring", encima: "bg-subtle"}
	m.Nombre, m.AlPulsar = rotulo, alPulsar
	m.ExtendBaseWidget(m)
	return m
}

// AltoPara es el de lo de dentro a ese ancho (`ui.AltoA`).
func (m *todoPulsable) AltoPara(ancho float32) float32 { return ui.AltoA(m.dentro, ancho) }

func (m *todoPulsable) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &todoPulsableRenderer{
		m: m, fondo: canvas.NewRectangle(nil),
		aro: ui.NuevoAroCon(m.foco, tema.Forma("radius-control"), ui.SinHueco, v).Abierto(),
	}
	r.objetos = append(r.aro.Antes(r.fondo), m.dentro)
	r.Refresh()
	return r
}

type todoPulsableRenderer struct {
	m       *todoPulsable
	fondo   *canvas.Rectangle
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *todoPulsableRenderer) MinSize() fyne.Size           { return r.m.dentro.MinSize() }
func (r *todoPulsableRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *todoPulsableRenderer) Destroy()                     {}

func (r *todoPulsableRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.aro.Colocar(t)
	r.m.dentro.Resize(t)
}

func (r *todoPulsableRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.CornerRadius = tema.Forma("radius-control")
	r.fondo.FillColor = nil
	if r.m.encima != "" && r.m.Encima() {
		r.fondo.FillColor = tema.Color(r.m.encima, v)
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.m.Enfocado())
	r.fondo.Refresh()
	r.m.dentro.Refresh()
}
