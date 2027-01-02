// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Fijar una conversación y «Avisar si no responden»
//
// Es `recordatorios.ts` y `AvisosDeRespuesta.tsx` de la web. Lo que se guarda está en
// `en_el_dispositivo.go`; aquí, lo que hay que leer del buzón para enseñarlo: los hilos
// fijados que no venían en la primera página y los envíos que siguen sin respuesta. Se lee
// del mismo servicio que la lista, así que con la bóveda no sale nada del dispositivo. Nada
// de esto envía: solo avisa aquí.

// AvisoDeRespuesta es un envío sin respuesta, como se enseña.
type AvisoDeRespuesta struct {
	Seguimiento
	Asunto string
}

// enRecibidos dice si a la vista está el Recibidos propio, que es donde las fijadas van
// delante y se avisa de lo que nadie ha contestado.
func (b *Buzon) enRecibidos() bool {
	return b.consulta == "" && b.externa == nil && b.compartido == nil && b.rolVista() == "inbox"
}

func (b *Buzon) entradaID() string {
	for _, m := range b.carpetas {
		if m.Role == "inbox" {
			return m.ID
		}
	}
	return ""
}

func mensajesDe(ms []api.MailMessage) []escrito {
	out := make([]escrito, 0, len(ms))
	for _, m := range ms {
		out = append(out, escrito{de: m.From, fecha: m.ReceivedAt})
	}
	return out
}

// leerRecordatorios lee los hilos fijados que faltan en la lista y los seguimientos
// vencidos. Al cargar Recibidos y no al quitar una fila: leer el hilo mientras se archiva
// lo devolvería a la lista antes de que el servicio lo hubiera movido.
func (b *Buzon) leerRecordatorios() {
	if !b.enRecibidos() {
		return
	}
	presentes := map[string]bool{}
	for _, m := range b.mensajes {
		presentes[m.ThreadID] = true
	}
	faltan := slices.DeleteFunc(b.fijadas(), func(h string) bool { return presentes[h] })
	plazos := vencidos(b.seguimientos(), b.P.Bandeja.ahora())
	if len(plazos) == 0 {
		b.sinResponder = nil
	}
	llegados := recordatoriosVencidos(b.recordatorios(), b.P.Bandeja.ahora())
	if len(llegados) == 0 {
		b.recordados = nil
	}
	if len(faltan) == 0 && len(plazos) == 0 && len(llegados) == 0 {
		return
	}
	hilos := slices.Clone(faltan)
	for _, s := range plazos {
		hilos = append(hilos, s.Hilo)
	}
	for _, r := range llegados {
		hilos = append(hilos, r.Hilo)
	}
	vista := b.vista
	pedir(b, func(ctx context.Context) (map[string][]api.MailMessage, error) {
		leidos := map[string][]api.MailMessage{}
		for _, h := range hilos {
			// Uno que no se puede leer se queda como está: sin red, nada se suelta.
			if ms, err := b.S.Thread(ctx, h); err == nil {
				leidos[h] = ms
			}
		}
		return leidos, nil
	}, func(leidos map[string][]api.MailMessage, _ error) {
		if vista != b.vista || !b.enRecibidos() {
			return
		}
		b.traerFijadas(faltan, leidos)
		b.ponerSinResponder(plazos, leidos)
		b.ponerVencidos(llegados, leidos)
		b.pintarLista()
	})
}

// traerFijadas mete en la lista los mensajes de Recibidos de los hilos fijados que no
// venían, y suelta los que ya no tienen ninguno ahí (se archivaron): fijar es para
// Recibidos, y dejarlos apuntados gastaría el tope con filas que no se ven.
func (b *Buzon) traerFijadas(faltan []string, leidos map[string][]api.MailMessage) {
	entrada := b.entradaID()
	sobran := map[string]bool{}
	for _, h := range faltan {
		ms, leido := leidos[h]
		if !leido {
			continue
		}
		suyos := slices.DeleteFunc(slices.Clone(ms), func(m api.MailMessage) bool { return m.MailboxID != entrada })
		sobran[h] = len(suyos) == 0
		b.mensajes = sinRepetir(b.mensajes, suyos)
	}
	masReciente(b.mensajes)
	quedan := slices.DeleteFunc(b.fijadas(), func(h string) bool { return sobran[h] })
	if len(quedan) != len(b.fijadas()) {
		b.guardarAqui(ClaveFijadas, quedan)
	}
}

func masReciente(ms []api.MailMessage) {
	slices.SortStableFunc(ms, func(a, x api.MailMessage) int { return x.FechaDeOrden().Compare(a.FechaDeOrden()) })
}

// ponerSinResponder deja los vencidos que siguen sin respuesta y olvida los demás: alguien
// contestó, o la conversación ya no está.
func (b *Buzon) ponerSinResponder(plazos []Seguimiento, leidos map[string][]api.MailMessage) {
	b.sinResponder = nil
	olvidar := map[string]bool{}
	for _, s := range plazos {
		ms, leido := leidos[s.Hilo]
		if !leido {
			continue
		}
		if len(ms) == 0 || s.contestado(mensajesDe(ms), b.direccionesPropias()) {
			olvidar[s.Hilo] = true
			continue
		}
		ultimo := slices.MaxFunc(ms, func(a, x api.MailMessage) int { return a.ReceivedAt.Compare(x.ReceivedAt) })
		b.sinResponder = append(b.sinResponder, AvisoDeRespuesta{Seguimiento: s, Asunto: ultimo.Subject})
	}
	if len(olvidar) > 0 {
		b.guardarAqui(ClaveSeguimiento, slices.DeleteFunc(b.seguimientos(), func(s Seguimiento) bool { return olvidar[s.Hilo] }))
	}
}

// ponerRecordatorios lleva lo guardado a la lista: las fijadas delante y los avisos de
// respuesta encima. Los que se han quitado o contestado con la lista delante ya no salen.
func (b *Buzon) ponerRecordatorios() {
	l := b.P.Bandeja
	l.Compacta = normalizarDensidad(b.guardado(ClaveDensidad)) == DensidadCompacta
	l.Fijadas, l.SinRespuesta, l.Recordatorios = nil, nil, nil
	if !b.enRecibidos() {
		return
	}
	l.Fijadas = map[string]bool{}
	for _, h := range b.fijadas() {
		l.Fijadas[h] = true
	}
	slices.SortStableFunc(l.Conversaciones, func(a, x Conversacion) int {
		return delanteSi(l.Fijadas[a.HiloID]) - delanteSi(l.Fijadas[x.HiloID])
	})
	vigentes := b.seguimientos()
	for _, a := range b.sinResponder {
		suyos := slices.DeleteFunc(slices.Clone(b.mensajes), func(m api.MailMessage) bool { return m.ThreadID != a.Hilo })
		if slices.Contains(vigentes, a.Seguimiento) && !a.contestado(mensajesDe(suyos), b.direccionesPropias()) {
			l.SinRespuesta = append(l.SinRespuesta, a)
		}
	}
	puestos := b.recordatorios()
	for _, r := range b.recordados {
		if slices.Contains(puestos, r.Recordatorio) {
			l.Recordatorios = append(l.Recordatorios, r)
		}
	}
}

func delanteSi(fijada bool) int {
	if fijada {
		return -1
	}
	return 0
}

// ponerSeguimientoDelHilo decide qué ofrece el lector para el hilo abierto. Fijar, a uno
// propio que esté en Recibidos (o ya fijado, para poder soltarlo); avisar, a uno cuyo último
// mensaje es de uno mismo, que es el que espera respuesta.
func (b *Buzon) ponerSeguimientoDelHilo() {
	l := b.P.Lector
	l.ATodos, l.Tamano = normalizarRespuesta(b.guardado(ClaveRespuesta)) == RespondeATodo, b.tamanoTexto()
	l.AlFijar, l.AlSeguir, l.Fijada, l.AvisaEl = nil, nil, false, time.Time{}
	l.AlRecordar, l.AlNoRecordar, l.RecordarEl = nil, nil, time.Time{}
	c := l.Conversacion
	if len(c.Mensajes) == 0 || l.SoloLectura || b.compartido != nil ||
		strings.HasPrefix(c.HiloID, "msg:") || esExterno(c.Mensajes[0].ID) {
		return
	}
	l.AlRecordar = func(cuando time.Time) { b.recordar(c.HiloID, cuando) }
	l.AlNoRecordar = func() { b.quitarRecordatorio(c.HiloID) }
	for _, r := range b.recordatorios() {
		if r.Hilo == c.HiloID {
			l.RecordarEl, _ = r.fecha()
		}
	}
	entrada := b.entradaID()
	l.Fijada = slices.Contains(b.fijadas(), c.HiloID)
	if l.Fijada || slices.ContainsFunc(c.Mensajes, func(m Mensaje) bool { return m.CarpetaID == entrada && entrada != "" }) {
		l.AlFijar = func() { b.fijar(c.HiloID) }
	}
	ultimo := c.Mensajes[0]
	if len(ultimo.De) == 0 || !slices.ContainsFunc(b.direccionesPropias(), func(p string) bool {
		return strings.EqualFold(p, ultimo.De[0].Correo)
	}) {
		return
	}
	dias := 0
	if i := slices.IndexFunc(b.seguimientos(), func(s Seguimiento) bool { return s.Hilo == c.HiloID }); i >= 0 {
		s := b.seguimientos()[i]
		dias, l.AvisaEl = s.Dias, s.avisa()
	}
	l.AlSeguir = func() { b.elegirSeguimiento(ultimo, dias) }
	l.AlNoSeguir = func() { b.seguir(ultimo, 0) }
}

// fijar fija la conversación arriba de Recibidos, o la suelta.
func (b *Buzon) fijar(hilo string) {
	nuevas, caben := alternarFijada(b.fijadas(), hilo)
	if !caben {
		b.avisar(ui.AvisoInfo, "reader.pinLimit", i18n.Vars{"count": TopeFijadas})
		return
	}
	b.guardarAqui(ClaveFijadas, nuevas)
	// Al soltarla vuelve a su sitio: la lista está por fecha.
	masReciente(b.mensajes)
	b.pintarLista()
}

// seguir guarda (o quita, con 0 días) el aviso de un envío sin respuesta.
func (b *Buzon) seguir(m Mensaje, dias int) {
	otros := slices.DeleteFunc(b.seguimientos(), func(s Seguimiento) bool { return s.Hilo == m.HiloID })
	if dias > 0 && len(otros) >= TopeSeguimientos {
		b.avisar(ui.AvisoInfo, "followUp.limit", i18n.Vars{"count": TopeSeguimientos})
		return
	}
	if dias == 0 {
		antes := b.seguimientos()
		b.guardarAqui(ClaveSeguimiento, otros)
		// Vuelve con su fecha y su plazo, y a su sitio: se guarda lo que había.
		b.avisarConDeshacer(b.P.T.T("followUp.removed", nil), func() {
			b.guardarAqui(ClaveSeguimiento, antes)
			b.pintarLista()
		})
	} else {
		s := Seguimiento{Hilo: m.HiloID, Desde: m.Recibido.UTC().Format(time.RFC3339Nano), Dias: dias}
		b.guardarAqui(ClaveSeguimiento, append([]Seguimiento{s}, otros...))
		b.avisar(ui.AvisoExito, "followUp.saved", i18n.Vars{"date": FechaLarga(b.P.Locale, s.avisa().In(time.Local))})
	}
	b.pintarLista()
}

// elegirSeguimiento es `DialogoSeguimiento`: cuántos días esperar. dias es el plazo que ya
// tiene; 0, aún no se sigue.
func (b *Buzon) elegirSeguimiento(m Mensaje, dias int) {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return
	}
	t := b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	ancho := AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width)
	plazo := max(slices.Index(DiasSeguimiento, dias), 0)
	opciones := make([]string, 0, len(DiasSeguimiento))
	for _, d := range DiasSeguimiento {
		opciones = append(opciones, t.T("followUp.days", i18n.Vars{"count": d}))
	}
	selector := ui.NuevoSelector(opciones, func(i int) { plazo = i })
	selector.Elegida, selector.Ancho = plazo, ancho
	cuerpo := container.New(ui.Columna{Hueco: tema.Espacio(4)},
		ui.NuevoParrafo(t.T("followUp.body", nil), tema.TextoSM, ui.Normal, "text-muted", v).A(ancho),
		ui.GrupoCampo(t.T("followUp.daysLabel", nil), false, selector, "", ""),
	)
	var d *ui.Dialogo
	otro := ui.NuevoBoton(t.T("common.cancel", nil), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)
	if dias > 0 {
		otro = ui.NuevoBoton(t.T("followUp.remove", nil), func() {
			d.Cerrar()
			b.seguir(m, 0)
		}).Con(ui.Fantasma, ui.TallaMD)
	}
	guardar := ui.NuevoBoton(t.T("common.save", nil), func() {
		d.Cerrar()
		b.seguir(m, DiasSeguimiento[plazo])
	}).Con(ui.Primario, ui.TallaMD)
	d = ui.NuevoDialogo(t.T("followUp.action", nil), cuerpo).
		Con(ui.DialogoSM, container.New(ui.Fila{Hueco: ui.HuecoPieDialogo}, otro, guardar))
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Foco = selector
	d.Mostrar(lienzo)
}

// quitarAviso es el aspa de un «Sin respuesta».
func (b *Buzon) quitarAviso(hilo string) {
	b.seguir(Mensaje{HiloID: hilo}, 0)
}

// ---- «Sin respuesta», encima de Recibidos ----

// filaDeAviso es una fila de las franjas de encima de Recibidos: el hilo, su asunto y la
// fecha que se enseña.
type filaDeAviso struct {
	Hilo, Asunto string
	Fecha        time.Time
}

func filasSinRespuesta(xs []AvisoDeRespuesta) []filaDeAviso {
	out := make([]filaDeAviso, 0, len(xs))
	for _, a := range xs {
		desde, _ := a.enviado()
		out = append(out, filaDeAviso{a.Hilo, a.Asunto, desde})
	}
	return out
}

func filasDeRecordatorio(xs []AvisoDeRecordatorio) []filaDeAviso {
	out := make([]filaDeAviso, 0, len(xs))
	for _, a := range xs {
		cuando, _ := a.fecha()
		out = append(out, filaDeAviso{a.Hilo, a.Asunto, cuando})
	}
	return out
}

// avisosRespuesta es la franja con lo enviado que nadie ha contestado en su plazo, y la de
// los recordatorios que han llegado. Va
// aparte de la lista porque lo suyo está en Enviados: mezclado con ella, archivar la fila
// movería lo enviado. Enseña tres y el resto se desplaza, que la lista es de lo recibido.
type avisosRespuesta struct {
	widget.BaseWidget
	b     *Bandeja
	lista []filaDeAviso
	// titulo y quitar son las claves de su rótulo y del aspa de cada fila, y alQuitar lo que
	// hace esta.
	titulo, quitar string
	alQuitar       func(hilo string)
}

const filasAvisoVisibles = 3

func nuevosAvisosRespuesta(b *Bandeja) *avisosRespuesta {
	return nuevaFranjaDeAvisos(b, "followUp.groupTitle", "followUp.removeNamed", func(h string) {
		if b.AlQuitarAviso != nil {
			b.AlQuitarAviso(h)
		}
	})
}

func nuevosRecordatorios(b *Bandeja) *avisosRespuesta {
	return nuevaFranjaDeAvisos(b, "remind.groupTitle", "remind.removeNamed", func(h string) {
		if b.AlQuitarRecordatorio != nil {
			b.AlQuitarRecordatorio(h)
		}
	})
}

func nuevaFranjaDeAvisos(b *Bandeja, titulo, quitar string, alQuitar func(string)) *avisosRespuesta {
	a := &avisosRespuesta{b: b, titulo: titulo, quitar: quitar, alQuitar: alQuitar}
	a.ExtendBaseWidget(a)
	a.Hide()
	return a
}

// AccessibilityLabel es el título de la franja.
func (a *avisosRespuesta) AccessibilityLabel() string { return a.b.T.T(a.titulo, nil) }

// AccessibilityRole implementa fyne.Accessible.
func (a *avisosRespuesta) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

func (a *avisosRespuesta) poner(lista []filaDeAviso) {
	verlo(a, len(lista) > 0)
	if !slices.Equal(lista, a.lista) {
		a.lista = slices.Clone(lista)
		a.Refresh()
	}
}

func altoFilaAviso() float32 { return ui.MedidaBoton("", ui.TallaSM, 0).Height }

func (a *avisosRespuesta) alto() float32 {
	if len(a.lista) == 0 {
		return 0
	}
	return 2*tema.Espacio(2) + tema.Texto2XS.Linea +
		float32(min(len(a.lista), filasAvisoVisibles))*altoFilaAviso() + tema.Borde
}

func (a *avisosRespuesta) CreateRenderer() fyne.WidgetRenderer {
	r := &avisosRespuestaRenderer{a: a, fondo: canvas.NewRectangle(nil), filete: canvas.NewRectangle(nil)}
	r.Refresh()
	return r
}

type avisosRespuestaRenderer struct {
	a             *avisosRespuesta
	fondo, filete *canvas.Rectangle
	reloj         *iconos.Dibujo
	titulo        *ui.Versal
	filas         *container.Scroll
	objetos       []fyne.CanvasObject
}

func (r *avisosRespuestaRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, r.a.alto()) }
func (r *avisosRespuestaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *avisosRespuestaRenderer) Destroy()                     {}

func (r *avisosRespuestaRenderer) Refresh() {
	a, t := r.a, r.a.b.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor, r.filete.FillColor = tema.Color("bg-subtle", v), tema.Color("border-subtle", v)
	r.reloj = Glifo(RelojD, TallaMarca, "text-subtle", v)
	r.titulo = ui.NuevoEspaciado(ui.Versalitas(t.T(a.titulo, nil)), tema.Texto2XS, ui.SemiNegrita,
		tema.Color("text-subtle", v), trackingGrupo)
	filas := container.New(ui.Columna{})
	for _, aviso := range a.lista {
		asunto := aviso.Asunto
		if asunto == "" {
			asunto = t.T("common.noSubject", nil)
		}
		abrir := ui.NuevoBoton(asunto, func() {
			if a.b.AlAbrirAviso != nil {
				a.b.AlAbrirAviso(aviso.Hilo)
			}
		}).Con(ui.Fantasma, ui.TallaSM)
		abrir.AlInicio = true
		hace := i18n.FormatTimeAgo(a.b.Locale, aviso.Fecha, a.b.ahora())
		abrir.Rotulo = asunto + ". " + hace
		quitar := botonQuitar(t.T(a.quitar, i18n.Vars{"subject": asunto}), func() { a.alQuitar(aviso.Hilo) })
		filas.Add(container.New(filaConCola{}, abrir,
			ui.NuevoRotulo(hace, tema.TextoXS, ui.Normal, "text-subtle"), quitar))
	}
	r.filas = container.NewVScroll(filas)
	ui.DejarSubirTeclas(filas)
	r.objetos = append([]fyne.CanvasObject{r.fondo, r.reloj.Objeto()}, r.titulo.Objetos()...)
	r.objetos = append(r.objetos, r.filas, r.filete)
	r.Layout(a.Size())
	canvas.Refresh(a)
}

func (r *avisosRespuestaRenderer) Layout(t fyne.Size) {
	x, y := MargenBusqueda, tema.Espacio(2)
	r.fondo.Resize(t)
	r.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	r.reloj.Colocar(x, y+(tema.Texto2XS.Linea-TallaMarca)/2, TallaMarca)
	r.titulo.Colocar(x+TallaMarca+tema.Espacio(1.5), y)
	y += tema.Texto2XS.Linea
	// Los botones llevan su propio relleno: el texto de la fila empieza donde el título.
	r.filas.Move(fyne.NewPos(x-tema.Espacio(3), y))
	r.filas.Resize(fyne.NewSize(max(t.Width-2*x+tema.Espacio(4), 0), max(t.Height-y-tema.Espacio(2)-tema.Borde, 0)))
}

// botonQuitar es el aspa `iconOnly` de una fila.
func botonQuitar(rotulo string, alPulsar func()) *ui.Boton {
	b := ui.NuevoBoton(rotulo, alPulsar).Con(ui.Fantasma, ui.TallaSM)
	b.Rotulo, b.SoloIcono, b.Icono, b.TamIcono = rotulo, true, iconos.Cerrar, 14
	return b
}

// filaConCola es `flex items-center gap-1`: el primero se queda con lo que sobra y se
// recorta, y los demás van a la derecha a su medida.
type filaConCola struct{}

func (filaConCola) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var alto float32
	for _, o := range objs {
		alto = max(alto, o.MinSize().Height)
	}
	return fyne.NewSize(0, alto)
}

func (filaConCola) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	x := t.Width
	for i := len(objs) - 1; i > 0; i-- {
		m := objs[i].MinSize()
		x -= m.Width
		objs[i].Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		objs[i].Resize(m)
		x -= tema.Espacio(1)
	}
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(0, (t.Height-m.Height)/2))
	objs[0].Resize(fyne.NewSize(max(x, 0), m.Height))
}
