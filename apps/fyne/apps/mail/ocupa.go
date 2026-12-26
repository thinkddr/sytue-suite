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
	o.d = ui.NuevoDialogo(t.T("largest.title", nil), o.caja).Con(ui.DialogoLG, nil)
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
	frase := func(texto, token string) fyne.CanvasObject {
		return ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, token, v).A(o.ancho)
	}
	mayores := losQueMasOcupan(slices.DeleteFunc(slices.Clone(o.vistos), func(m api.MailMessage) bool { return o.tirados[m.ID] }))
	objs := []fyne.CanvasObject{frase(t.T("largest.body", nil), "text-muted")}
	switch {
	case o.fallo:
		objs = append(objs, o.b.franjaReintentar("list.errorTitle", o.mirar))
	case o.mirando:
		rueda := ui.NuevaRueda(16, "text-subtle", v)
		rueda.Rotulo = t.T("common.loading", nil)
		objs = append(objs, container.New(ui.Fila{Hueco: tema.Espacio(2)}, rueda,
			ui.NuevoRotulo(t.T("largest.loading", i18n.Vars{"count": len(o.vistos)}), tema.TextoSM, ui.Normal, "text-subtle")))
	case !o.completo:
		objs = append(objs, frase(t.T("largest.partial", i18n.Vars{"count": len(o.vistos)}), "text-subtle"))
	}
	filas := make([]fyne.CanvasObject, 0, len(mayores))
	for _, m := range mayores {
		filas = append(filas, o.fila(m))
	}
	switch {
	case len(filas) > 0:
		objs = append(objs, enCajaConFiletes(filas), frase(t.T("largest.trashNote", nil), "text-subtle"))
	case !o.mirando && !o.fallo:
		objs = append(objs, frase(t.T("largest.empty", nil), "text-muted"))
	}
	o.caja.Objects = objs
	o.caja.Refresh()
	o.d.Recolocar()
}

func (o *ocupa) fila(x api.MailMessage) fyne.CanvasObject {
	b, t := o.b, o.b.P.T
	m := MensajeDe(x)
	asunto := cmp.Or(m.Asunto, t.T("common.noSubject", nil))
	sub := i18n.FormatBytes(b.P.Locale, float64(x.Size)) + " · " + NombreVisible(t, m.De)
	var papelera Carpeta
	enPapelera := false
	for _, c := range b.carpetas {
		if c.ID == m.CarpetaID {
			sub += " · " + RotuloCarpeta(t, c.Name, c.Role)
			enPapelera = c.Role == "trash"
		}
		if c.Role == "trash" {
			papelera = carpetaDe(c)
		}
	}
	abrir := ui.NuevoBoton(t.T("reader.goToMessage", nil), func() {
		o.d.AlCerrar()
		b.AbrirHilo(m.HiloID)
	}).Con(ui.Fantasma, ui.TallaSM)
	abrir.Rotulo = t.T("reader.goToMessage", nil) + ": " + asunto
	botones := []*ui.Boton{abrir}
	if papelera.ID != "" && !enPapelera {
		tirar := ui.NuevoBoton(t.T("action.trash", nil), func() { o.tirar(m, papelera) }).Con(ui.Fantasma, ui.TallaSM)
		tirar.Rotulo = tirar.Texto + ": " + asunto
		botones = append(botones, tirar)
	}
	return filaDeDialogo(o.ancho, asunto, sub, botones...)
}

// tirar mueve a la papelera ese mensaje, no el hilo entero: es el que ocupa.
func (o *ocupa) tirar(m Mensaje, papelera Carpeta) {
	b := o.b
	o.tirados[m.ID] = true
	o.pintar()
	carpeta := RotuloCarpeta(b.P.T, papelera.Nombre, papelera.Rol)
	pedir(b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, b.S.MoveMany(ctx, []string{m.ID}, papelera.ID)
	}, func(_ struct{}, err error) {
		if err != nil {
			delete(o.tirados, m.ID)
			if o.ctx.Err() == nil {
				o.pintar()
			}
			b.avisar(ui.AvisoPeligro, "error.move", i18n.Vars{"folder": carpeta})
			return
		}
		b.quitarMensajes([]string{m.ID})
		b.refrescarContadores()
		b.avisarDeshacer(carpeta, map[string][]string{m.CarpetaID: {m.ID}})
	})
}

// ---- El medidor, pulsable ----

// medidorPulsable es el medidor de almacenamiento convertido en botón.
type medidorPulsable struct {
	ui.Pulsable
	medidor fyne.CanvasObject
}

func nuevoMedidorPulsable(medidor fyne.CanvasObject, rotulo string, alPulsar func()) *medidorPulsable {
	m := &medidorPulsable{medidor: medidor}
	m.Nombre, m.AlPulsar = rotulo, alPulsar
	m.ExtendBaseWidget(m)
	return m
}

// AltoPara es el del medidor a ese ancho (`ui.AltoA`).
func (m *medidorPulsable) AltoPara(ancho float32) float32 { return ui.AltoA(m.medidor, ancho) }

func (m *medidorPulsable) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &medidorPulsableRenderer{
		m: m, fondo: canvas.NewRectangle(nil),
		aro: ui.NuevoAroCon("sidebar-focus", tema.Forma("radius-control"), ui.SinHueco, v),
	}
	r.objetos = append(r.aro.Antes(r.fondo), m.medidor)
	r.Refresh()
	return r
}

type medidorPulsableRenderer struct {
	m       *medidorPulsable
	fondo   *canvas.Rectangle
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *medidorPulsableRenderer) MinSize() fyne.Size           { return r.m.medidor.MinSize() }
func (r *medidorPulsableRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *medidorPulsableRenderer) Destroy()                     {}

func (r *medidorPulsableRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.aro.Colocar(t)
	r.m.medidor.Resize(t)
}

func (r *medidorPulsableRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.CornerRadius = tema.Forma("radius-control")
	r.fondo.FillColor = nil
	if r.m.Encima() {
		r.fondo.FillColor = tema.Color("sidebar-hover", v)
	}
	r.aro.Pintar(v)
	r.aro.Ver(r.m.Enfocado())
	r.fondo.Refresh()
	r.m.medidor.Refresh()
}
