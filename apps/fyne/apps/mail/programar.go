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
	"fyne.io/fyne/v2/layout"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	privateMail "git.sytue.eu/sytue/one/apps/nucleo/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
)

// # Programar el envío y los envíos programados
//
// Es el mismo diferido que el «deshacer», con otra espera: el correo queda en la cola
// hasta la hora elegida y hasta entonces se ve en «Programados», se reprograma o se
// cancela.

// campoCuando es la fecha y la hora. En la web es UN `<input type="datetime-local">`
// cuyo selector pinta el navegador; aquí son los dos campos de la suite, fecha y hora,
// que es como se teclea en Fyne (`ui.CampoFecha`, `ui.CampoHora`).
type campoCuando struct {
	fecha, hora *ui.Entrada
	fila        *fyne.Container
}

func nuevoCampoCuando(t time.Time) *campoCuando {
	c := &campoCuando{fecha: ui.CampoFecha(ui.CampoMD), hora: ui.CampoHora(ui.CampoMD)}
	c.fecha.PonerTexto(ui.EscribirFecha(t))
	c.hora.PonerTexto(ui.EscribirHora(t))
	// `w-36` y `w-22.5`, sin contar el suelo táctil del alto: con él pedían 294 y al
	// reprogramar, en un teléfono de 360, la hora se salía de la caja.
	c.fecha.Ancho, c.hora.Ancho = tema.Espacio(36), tema.Espacio(22.5)
	c.fila = container.New(ui.Fila{Hueco: huecoFilaCab}, c.fecha, c.hora)
	return c
}

func (c *campoCuando) objeto() fyne.CanvasObject { return c.fila }

// leer devuelve la hora elegida y si vale.
func (c *campoCuando) leer() (time.Time, bool) {
	dia, vacia, ok := ui.LeerFecha(c.fecha.Texto(), time.Local)
	if vacia || !ok {
		return time.Time{}, false
	}
	h, m, vacia, ok := ui.LeerHora(c.hora.Texto())
	if vacia || !ok {
		return time.Time{}, false
	}
	return dia.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute), true
}

// programar es `handleSchedule`: la hora tiene que ser futura, el mensaje tiene que
// poder enviarse, y al programarse se cierra el redactor diciendo cuándo saldrá.
func (b *Buzon) programar(rd *redaccion, cuando time.Time, ok bool) {
	b.programarCon(rd, cuando, ok, false)
}

// programarCon es programar sabiendo si ya se contestó a lo de muchas direcciones a la vista.
func (b *Buzon) programarCon(rd *redaccion, cuando time.Time, ok, muchas bool) {
	if !b.redaccionVigente(rd) || rd.enviando || rd.preparando > 0 {
		return
	}
	if rd.privado != nil && rd.privado.outgoing != nil {
		huella := huellaEnvio(rd.r.B, true, cuando, 0)
		if b.enviarPrivadoDesde(rd, huella, func() { b.programarCon(rd, cuando, ok, muchas) }) {
			return
		}
	}
	if rd.guardando {
		if rd.auto {
			b.trasGuardar(rd, func() { b.programarCon(rd, cuando, ok, muchas) })
		}
		return
	}
	if !ok || !cuando.After(time.Now()) {
		b.avisar(ui.AvisoPeligro, "compose.scheduleFuture", nil)
		return
	}
	rd.r.soltarOriginal()
	br := rd.r.B
	if len(direccionesLaxas(br.Para)) == 0 {
		rd.r.PonerError(b.P.T.T("compose.toRequired", nil))
		return
	}
	sigue := func() { b.programarCon(rd, cuando, ok, true) }
	if !muchas && b.preguntoPorMuchas(rd, sigue) || b.preguntoPorFuera(rd, sigue) {
		return
	}
	de, s, crudo, err := b.componer(br, false)
	if err != nil {
		b.avisarEnvioCon(err, true)
		return
	}
	if rd.privado != nil {
		b.confirmarEnvioPrivado(rd, de, s.Destinatarios(), crudo, func() time.Time { return cuando }, true, huellaEnvio(br, true, cuando, 0))
		return
	}
	b.programarEnServidor(rd, br, de, s.Destinatarios(), crudo, cuando)
}

func (b *Buzon) programarEnServidor(rd *redaccion, br Borrador, de string, destinos []string, crudo []byte, cuando time.Time) {
	if rd.pararAuto != nil {
		rd.pararAuto()
	}
	rd.r.BotonProgramar.Cargando = true
	rd.r.BotonProgramar.Refresh()
	b.fijarEnviando(rd, true)
	pedir(b, func(ctx context.Context) (api.MailEnvio, error) {
		return b.S.Schedule(ctx, de, destinos, crudo, cuando)
	}, func(_ api.MailEnvio, err error) {
		rd.enviando = false
		rd.r.BotonProgramar.Cargando = false
		rd.r.BotonProgramar.Refresh()
		if err != nil {
			b.fijarEnviando(rd, false)
			if esFusionEnCurso(err) {
				b.avisarFusion()
				return
			}
			if !b.quedaSinRed(rd, err) {
				b.avisar(ui.AvisoPeligro, "compose.scheduleFailed", nil)
			}
			return
		}
		b.borrarCopia(br.Copia)
		b.borrarBorrador(br.ID)
		b.cerrar(rd)
		b.alGuardarBorrador()
		b.cargarProgramados()
		b.P.Avisar(ui.AvisoExito, b.P.T.T("compose.scheduled", nil), FechaLarga(b.P.Locale, cuando))
	})
}

// ---- «Programados» (`ScheduledModal.tsx`) ----

// verProgramados abre la lista de los envíos que todavía no han salido, con su hora,
// para cambiarla o cancelar el envío.
func (b *Buzon) verProgramados() {
	lienzo := b.P.Lienzo()
	if lienzo == nil {
		return
	}
	t := b.P.T
	lista := &listaProgramados{b: b, ancho: AnchoCuerpoDialogo(ui.DialogoLG, lienzo.Size().Width)}
	lista.caja = container.New(ui.Columna{})
	var d *ui.Dialogo
	cerrar := ui.NuevoBoton(t.T("common.close", nil), func() { d.Cerrar() }).Con(ui.Secundario, ui.TallaMD)
	d = ui.NuevoDialogo(t.T("scheduled.title", nil), lista.caja).Con(ui.DialogoLG, cerrar)
	d.RotuloCerrar = t.T("ui.close", nil)
	lista.d = d
	d.Mostrar(lienzo)
	lista.cargar()
}

// ---- «No saldrán» (D12) y «Del servidor, sin enviar» (D27) ----

// textoSaltado traduce el motivo de un envío saltado (`TEXTO_SALTADO` de ScheduledModal.tsx).
func textoSaltado(motivo string) string {
	switch motivo {
	case api.MotivoSaltadoTraspaso:
		return "scheduled.skippedTraspaso"
	case api.MotivoSaltadoDudoso:
		return "scheduled.skippedDudoso"
	case api.MotivoSaltadoCancelando:
		return "scheduled.skippedCancelando"
	case api.MotivoSaltadoSalio:
		return "scheduled.skippedSalio"
	default:
		return "scheduled.skippedNoVale"
	}
}

// textoRetenido traduce la situación de un retenido que no se puede enviar.
func textoRetenido(situacion string) string {
	if situacion == privateMail.RetenidoNoLlego {
		return "scheduled.retainedNoLlego"
	}
	return "scheduled.retainedDudoso"
}

// retenidoVisible oculta lo que ya se pidió enviar o quitar (`retenidoVisible` de la web).
func retenidoVisible(r privateMail.RetainedOutbound) bool { return !r.Preparado }

// porRevisar cuenta los envíos que piden atención al cargar Mail: los saltados descartables
// y los retenidos visibles confirmados por el relevo (`porRevisar` de ScheduledModal.tsx).
func porRevisar(saltados []api.MailEnvioSaltado, retenidos []privateMail.RetainedOutbound) int {
	n := 0
	for _, s := range saltados {
		if s.Descartable {
			n++
		}
	}
	for _, r := range retenidos {
		if retenidoVisible(r) && !r.SinConfirmar {
			n++
		}
	}
	return n
}

// avisarEnviosPorRevisar dice una vez por sesión, con la bóveda, si hay envíos en «No
// saldrán» o «Del servidor, sin enviar» que revisar, ofreciendo «Ver» -> «Programados».
func (b *Buzon) avisarEnviosPorRevisar() {
	if b.porRevisarDicho {
		return
	}
	saltadosPort, retenidosPort := b.saltadosPrivados(), b.retenidosPrivados()
	if saltadosPort == nil && retenidosPort == nil {
		return
	}
	pedir(b, func(ctx context.Context) (int, error) {
		var saltados []api.MailEnvioSaltado
		var retenidos []privateMail.RetainedOutbound
		if saltadosPort != nil {
			if xs, err := saltadosPort.EnviosSaltados(ctx); err == nil {
				saltados = xs
			}
		}
		if retenidosPort != nil {
			if xs, err := retenidosPort.RetainedOutbounds(ctx); err == nil {
				retenidos = xs
			}
		}
		return porRevisar(saltados, retenidos), nil
	}, func(n int, _ error) {
		if n > 0 && !b.porRevisarDicho {
			b.porRevisarDicho = true
			b.avisarConAccion(ui.AvisoAdvertencia, b.P.T.T("scheduled.skippedNotice", nil), "", "scheduled.skippedView", b.verProgramados)
		}
	})
}

// listaProgramados es el estado del diálogo: cargando, error, vacío o la lista, más las
// secciones de bóveda «No saldrán» y «Del servidor, sin enviar».
type listaProgramados struct {
	b         *Buzon
	d         *ui.Dialogo
	caja      *fyne.Container
	ancho     float32
	estado    Estado
	items     []api.MailScheduled
	saltados  []api.MailEnvioSaltado
	retenidos []privateMail.RetainedOutbound
	// editando es el que cambia de hora, y cuando, su campo: el mismo mientras dure, porque
	// la lista se repinta sola al llegar las otras dos y se llevaba lo escrito.
	editando string
	cuando   *campoCuando
	ocupado  string
	// adelantando es el que se va a enviar ahora, mientras se confirma en su fila.
	adelantando string
	foco        focoEnFila
}

// esperaEnviarAhora es lo que falta para la hora de un envío adelantado: el servicio solo
// admite una que no haya pasado.
const esperaEnviarAhora = 5 * time.Second

func (l *listaProgramados) cargar() {
	l.editando, l.cuando, l.adelantando = "", nil, ""
	l.pintar(Cargando)
	pedir(l.b, l.b.S.Scheduled, func(xs []api.MailScheduled, err error) {
		if err != nil {
			l.pintar(Error)
			return
		}
		l.items = xs
		l.contar()
		l.pintar(Listo)
	})
	l.cargarSaltados()
	l.cargarRetenidos()
}

// cargarSaltados pide «No saldrán» aparte: si falla, el diálogo sigue sin la sección.
func (l *listaProgramados) cargarSaltados() {
	port := l.b.saltadosPrivados()
	if port == nil {
		return
	}
	pedir(l.b, port.EnviosSaltados, func(xs []api.MailEnvioSaltado, err error) {
		if err != nil {
			l.saltados = nil
		} else {
			l.saltados = xs
		}
		if l.estado != Cargando {
			l.pintar(l.estado)
		}
	})
}

// cargarRetenidos pide «Del servidor, sin enviar» aparte: si falla, el diálogo sigue sin ella.
func (l *listaProgramados) cargarRetenidos() {
	port := l.b.retenidosPrivados()
	if port == nil {
		return
	}
	pedir(l.b, port.RetainedOutbounds, func(xs []privateMail.RetainedOutbound, err error) {
		if err != nil {
			l.retenidos = nil
		} else {
			vis := make([]privateMail.RetainedOutbound, 0, len(xs))
			for _, r := range xs {
				if retenidoVisible(r) {
					vis = append(vis, r)
				}
			}
			l.retenidos = vis
		}
		if l.estado != Cargando {
			l.pintar(l.estado)
		}
	})
}

// contar pone en el lateral los que quedan.
func (l *listaProgramados) contar() {
	l.b.P.Menu.Programados = len(l.items)
	l.b.P.Refrescar()
}

// pintar rehace el cuerpo en el estado pedido y vuelve a medir el diálogo.
func (l *listaProgramados) pintar(e Estado) {
	t := l.b.P.T
	l.estado = e
	var objs []fyne.CanvasObject
	switch {
	case e == Cargando:
		// `flex items-center gap-2 py-6` con la rueda de 16 y «Cargando…».
		rueda := ui.NuevaRueda(16, "text-subtle", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		rueda.Rotulo = t.T("scheduled.loading", nil)
		objs = append(objs, container.New(ui.Margen{Arr: tema.Espacio(6), Abj: tema.Espacio(6)},
			container.New(extremosIzq{hueco: tema.Espacio(2)}, rueda,
				ui.NuevoRotulo(t.T("common.loading", nil), tema.TextoSM, ui.Normal, "text-subtle"))))
	case e == Error:
		objs = append(objs, errorConReintento(t.T("scheduled.loadError", nil), t.T("common.retry", nil), l.cargar,
			tema.Espacio(2), l.ancho, tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	case len(l.items) == 0:
		vacio := ui.NuevoVacio(t.T("scheduled.empty", nil), "")
		vacio.Compacto = true
		vacio.Glifo = iconos.Trazo(iconos.Reloj, ui.LadoGlifoVacioCompacto, "text-subtle",
			tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
		objs = append(objs, vacio)
	default:
		filas := make([]fyne.CanvasObject, 0, len(l.items))
		for _, x := range l.items {
			filas = append(filas, l.fila(x))
		}
		objs = append(objs, enCajaConFiletes(filas))
	}
	if e != Cargando {
		if s := l.seccionSaltados(); s != nil {
			objs = append(objs, s)
		}
		if r := l.seccionRetenidos(); r != nil {
			objs = append(objs, r)
		}
	}
	rehacer(l.caja, objs...)
	if l.d != nil {
		l.d.Recolocar() // el diálogo se vuelve a medir con su contenido nuevo
	}
	l.foco.dar(l.b)
}

// A dónde vuelve el foco al dejar de adelantar o de cambiar la hora de una fila.
const (
	focoAhora  = "/ahora"
	focoEditar = "/editar"
)

// editar abre el campo de la hora nueva de una fila; con id vacío lo cierra. El foco va al
// campo y vuelve a su botón.
func (l *listaProgramados) editar(id string, ahora time.Time) {
	l.foco.pedir(id)
	if id == "" {
		l.foco.pedir(l.editando + focoEditar)
		l.cuando = nil
	} else {
		l.cuando = nuevoCampoCuando(ahora)
		l.cuando.fila.Layout = extremos{hueco: huecoFilaCab} // la fecha, con lo que sobre
	}
	l.editando = id
	l.pintar(Listo)
}

// adelantar pregunta en la fila si se envía ya; con id vacío deja de preguntar. El foco va
// a lo que no envía nada y vuelve a su botón.
func (l *listaProgramados) adelantar(id string) {
	l.foco.pedir(id)
	if id == "" {
		l.foco.pedir(l.adelantando + focoAhora)
	}
	l.adelantando = id
	l.pintar(Listo)
}

func (l *listaProgramados) seccionSaltados() fyne.CanvasObject {
	if len(l.saltados) == 0 {
		return nil
	}
	t := l.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	filas := make([]fyne.CanvasObject, 0, len(l.saltados))
	for _, s := range l.saltados {
		filas = append(filas, l.filaSaltado(s, v))
	}
	return container.New(ui.Margen{Arr: tema.Espacio(6)},
		container.New(ui.Columna{Hueco: tema.Espacio(2)},
			ui.NuevoRotulo(t.T("scheduled.skippedTitle", nil), tema.TextoSM, ui.SemiNegrita, "text"),
			enCajaConFiletes(filas)))
}

func (l *listaProgramados) filaSaltado(s api.MailEnvioSaltado, v tema.Variante) fyne.CanvasObject {
	t := l.b.P.T
	asunto := s.Subject
	if asunto == "" {
		asunto = t.T("common.noSubject", nil)
	}
	var accion fyne.CanvasObject
	if s.Descartable {
		quitar := ui.NuevoBoton(t.T("scheduled.skippedDiscard", nil), func() { l.descartarSaltado(s.ID) }).Con(ui.Fantasma, ui.TallaSM)
		quitar.Cargando = l.ocupado == s.ID
		accion = quitar
	}
	col := []fyne.CanvasObject{
		ui.NuevoParrafo(asunto, tema.TextoSM, ui.Medio, "text", v).Recortado(1),
	}
	if len(s.Recipients) > 0 {
		col = append(col, ui.NuevoParrafo(t.T("scheduled.recipients", i18n.Vars{"addresses": joinComa(s.Recipients)}),
			tema.TextoXS, ui.Normal, "text-subtle", v).Recortado(1))
	}
	col = append(col, ui.NuevoParrafo(t.T(textoSaltado(s.Motivo), nil), tema.TextoXS, ui.Normal, "text-subtle", v).A(l.anchoTextoSeccion(accion)))
	texto := container.New(ui.Columna{}, col...)
	if accion == nil {
		return enFilaDeLista(l.cabezaDeFila(texto))
	}
	return enFilaDeLista(l.cabezaDeFila(texto, accion))
}

func (l *listaProgramados) seccionRetenidos() fyne.CanvasObject {
	if len(l.retenidos) == 0 {
		return nil
	}
	t := l.b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	filas := make([]fyne.CanvasObject, 0, len(l.retenidos))
	for _, r := range l.retenidos {
		filas = append(filas, l.filaRetenido(r, v))
	}
	return container.New(ui.Margen{Arr: tema.Espacio(6)},
		container.New(ui.Columna{Hueco: tema.Espacio(2)},
			container.New(ui.Columna{Hueco: tema.Espacio(1)},
				ui.NuevoRotulo(t.T("scheduled.retainedTitle", nil), tema.TextoSM, ui.SemiNegrita, "text"),
				ui.NuevoParrafo(t.T("scheduled.retainedBody", nil), tema.TextoXS, ui.Normal, "text-subtle", v).A(l.ancho)),
			enCajaConFiletes(filas)))
}

func (l *listaProgramados) filaRetenido(r privateMail.RetainedOutbound, v tema.Variante) fyne.CanvasObject {
	t, loc := l.b.P.T, l.b.P.Locale
	asunto := r.Subject
	if asunto == "" {
		asunto = t.T("common.noSubject", nil)
	}
	var botones []fyne.CanvasObject
	if r.Situacion == privateMail.RetenidoEnviar {
		enviar := ui.NuevoBoton(t.T("scheduled.retainedSend", nil), func() { l.pedirEnvioRetenido(r) }).Con(ui.Fantasma, ui.TallaSM)
		enviar.Cargando = l.ocupado == r.Source.ID
		botones = append(botones, enviar)
	}
	quitar := ui.NuevoBoton(t.T("scheduled.skippedDiscard", nil), func() { l.descartarRetenido(r.Source.ID) }).Con(ui.Fantasma, ui.TallaSM)
	quitar.Inerte = l.ocupado == r.Source.ID
	botones = append(botones, quitar)
	acciones := container.New(ui.Fila{Hueco: tema.Espacio(2)}, botones...)
	col := []fyne.CanvasObject{
		ui.NuevoParrafo(asunto, tema.TextoSM, ui.Medio, "text", v).Recortado(1),
	}
	if len(r.Recipients) > 0 {
		col = append(col, ui.NuevoParrafo(t.T("scheduled.recipients", i18n.Vars{"addresses": joinComa(r.Recipients)}),
			tema.TextoXS, ui.Normal, "text-subtle", v).Recortado(1))
	}
	if r.Situacion == privateMail.RetenidoEnviar {
		col = append(col, container.New(ui.Fila{Hueco: tema.Espacio(1.5)},
			iconos.Trazo(iconos.Campana, 14, "text-subtle", v).Objeto(),
			ui.NuevoRotulo(FechaLarga(loc, r.ReleaseAt.Local()), tema.TextoXS, ui.Normal, "text-subtle")))
	} else {
		col = append(col, ui.NuevoParrafo(t.T(textoRetenido(r.Situacion), nil), tema.TextoXS, ui.Normal, "text-subtle", v).A(l.anchoTextoSeccion(acciones)))
	}
	texto := container.New(ui.Columna{}, col...)
	return enFilaDeLista(l.cabezaDeFila(texto, botones...))
}

func (l *listaProgramados) anchoTextoSeccion(accion fyne.CanvasObject) float32 {
	w := l.ancho - 2*tema.Espacio(3) - 2*tema.Borde
	if accion != nil && !enTelefono(l.b) {
		w -= accion.MinSize().Width + tema.Espacio(3)
	}
	return max(w, 160)
}

// cabezaDeFila pone el texto con sus acciones a la derecha. En el teléfono
// (`max-md:flex-col`), el texto entero arriba y las acciones debajo, en las líneas que hagan
// falta: tres botones no caben en una y se salían del diálogo.
func (l *listaProgramados) cabezaDeFila(texto fyne.CanvasObject, acciones ...fyne.CanvasObject) fyne.CanvasObject {
	switch {
	case len(acciones) == 0:
		return container.New(&extremos{}, texto)
	case enTelefono(l.b):
		return container.New(ui.Columna{Hueco: tema.Espacio(2)}, texto,
			container.New(ui.FilaAuto{Hueco: tema.Espacio(2), SaltoFila: tema.Espacio(2), Partir: true, AlFinal: true}, acciones...))
	}
	return container.New(&extremos{}, texto, container.New(ui.Fila{Hueco: tema.Espacio(2)}, acciones...))
}

// enFilaDeLista es el `px-3 py-3 gap-2` de una fila.
func enFilaDeLista(partes ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.MargenXY(tema.Espacio(3), tema.Espacio(3)),
		container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...))
}

func (l *listaProgramados) descartarSaltado(id string) {
	port := l.b.saltadosPrivados()
	if port == nil {
		return
	}
	l.ocupado = id
	l.pintar(l.estado)
	pedir(l.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, port.DescartarEnvioSaltado(ctx, id)
	}, func(_ struct{}, err error) {
		l.ocupado = ""
		switch {
		case err == nil:
			l.saltados = slices.DeleteFunc(slices.Clone(l.saltados), func(s api.MailEnvioSaltado) bool { return s.ID == id })
		case esFusionEnCurso(err):
			l.b.avisarFusion()
		default:
			l.b.avisar(ui.AvisoPeligro, "scheduled.skippedDiscardError", nil)
		}
		l.pintar(l.estado)
		// Lo que cambió de motivo al intentarlo vuelve del núcleo con el suyo.
		l.cargarSaltados()
	})
}

func (l *listaProgramados) pedirEnvioRetenido(r privateMail.RetainedOutbound) {
	lienzo := l.b.P.Lienzo()
	if lienzo == nil {
		return
	}
	t, loc := l.b.P.T, l.b.P.Locale
	asunto := r.Subject
	if asunto == "" {
		asunto = t.T("common.noSubject", nil)
	}
	texto := t.T("scheduled.retainedConfirmAt", i18n.Vars{"date": FechaLarga(loc, r.ReleaseAt.Local())})
	if !r.ReleaseAt.After(time.Now()) {
		texto = t.T("scheduled.retainedConfirmNow", nil)
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := ui.NuevoParrafo(texto, tema.TextoSM, ui.Normal, "text", v).
		A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	var d *ui.Dialogo
	d = ui.Confirmacion(asunto, t.T("common.cancel", nil), t.T("scheduled.retainedSend", nil), false, cuerpo,
		func() { d.Cerrar() }, func() { d.Cerrar(); l.enviarRetenido(r.Source.ID) })
	d.RotuloCerrar = t.T("ui.close", nil)
	d.Mostrar(lienzo)
}

func (l *listaProgramados) enviarRetenido(id string) {
	outbox, ret := l.b.salidaPrivada(), l.b.retenidosPrivados()
	if outbox == nil || ret == nil {
		return
	}
	l.ocupado = id
	l.pintar(l.estado)
	type resultado struct {
		preparado bool
		status    api.MailOutgoingStatus
	}
	pedir(l.b, func(ctx context.Context) (resultado, error) {
		attempt, err := ret.PrepareRetainedOutbound(ctx, id, model.SMTPConsent)
		if err != nil {
			return resultado{}, err
		}
		status, err := outbox.CommitOutbound(ctx, attempt)
		return resultado{preparado: true, status: status}, err
	}, func(res resultado, err error) {
		l.ocupado = ""
		quitarLocal := func() {
			l.retenidos = slices.DeleteFunc(slices.Clone(l.retenidos), func(r privateMail.RetainedOutbound) bool { return r.Source.ID == id })
		}
		switch {
		case err != nil && !res.preparado:
			switch {
			case esRetenidoQuitado(err):
				quitarLocal()
				l.b.avisar(ui.AvisoAdvertencia, "scheduled.retainedRemoved", nil)
			case esRetenidoYaPedido(err):
				quitarLocal()
				l.b.avisar(ui.AvisoInfo, "scheduled.retainedAlready", nil)
			case esFusionEnCurso(err):
				l.b.avisarFusion()
			default:
				l.b.avisar(ui.AvisoPeligro, "scheduled.retainedError", nil)
			}
		case err != nil && res.preparado:
			// Preparado ya está pedido: el trabajador lo seguirá intentando.
			quitarLocal()
			l.b.avisar(ui.AvisoAdvertencia, "scheduled.retainedPending", nil)
		case res.status.Receipt.Canceled:
			quitarLocal()
			l.b.avisar(ui.AvisoAdvertencia, "scheduled.retainedRemovedDraft", nil)
		default:
			quitarLocal()
			l.b.avisar(ui.AvisoExito, "scheduled.retainedQueued", nil)
		}
		l.cargar()
	})
}

func (l *listaProgramados) descartarRetenido(id string) {
	ret := l.b.retenidosPrivados()
	if ret == nil {
		return
	}
	l.ocupado = id
	l.pintar(l.estado)
	pedir(l.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, ret.DescartarRetenido(ctx, id)
	}, func(_ struct{}, err error) {
		l.ocupado = ""
		switch {
		case err == nil:
			l.retenidos = slices.DeleteFunc(slices.Clone(l.retenidos), func(r privateMail.RetainedOutbound) bool { return r.Source.ID == id })
			l.pintar(l.estado)
		case esRetenidoYaPedido(err):
			l.retenidos = slices.DeleteFunc(slices.Clone(l.retenidos), func(r privateMail.RetainedOutbound) bool { return r.Source.ID == id })
			l.b.avisar(ui.AvisoInfo, "scheduled.retainedDiscardStarted", nil)
			l.cargar()
		case esFusionEnCurso(err):
			l.b.avisarFusion()
			l.pintar(l.estado)
		default:
			l.b.avisar(ui.AvisoPeligro, "scheduled.skippedDiscardError", nil)
			l.pintar(l.estado)
		}
	})
}

// fila es un programado: asunto, destinatarios y hora, con «Editar hora» y
// «Cancelar»; en edición, el campo de la hora nueva debajo.
func (l *listaProgramados) fila(x api.MailScheduled) fyne.CanvasObject {
	t, loc := l.b.P.T, l.b.P.Locale
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	asunto := x.Subject
	if asunto == "" {
		asunto = t.T("common.noSubject", nil)
	}
	// Asunto y destinatarios `truncate`, como la web: en una sola línea con «…». Con
	// rótulos de ancho fijo se pintaban por debajo de «Editar hora» y fuera del panel.
	texto := container.New(ui.Columna{},
		ui.NuevoParrafo(asunto, tema.TextoSM, ui.Medio, "text", v).Recortado(1),
		ui.NuevoParrafo(t.T("scheduled.recipients", i18n.Vars{"addresses": joinComa(x.Recipients)}), tema.TextoXS, ui.Normal, "text-subtle", v).Recortado(1),
		container.New(ui.Fila{Hueco: tema.Espacio(1.5)},
			iconos.Trazo(iconos.Campana, 14, "text-subtle", v).Objeto(),
			ui.NuevoRotulo(FechaLarga(loc, x.ReleaseAt.Local()), tema.TextoXS, ui.Normal, "text-subtle")))
	var acciones []fyne.CanvasObject
	sinRed := l.b.sinRed
	switch x.ID {
	case l.editando:
	case l.adelantando:
		si := ui.NuevoBoton(t.T("scheduled.sendNow", nil), func() { l.enviarAhora(x.ID) }).Con(ui.Primario, ui.TallaSM)
		si.Cargando, si.Inerte = l.ocupado == x.ID, sinRed
		no := ui.NuevoBoton(t.T("common.no", nil), func() { l.adelantar("") }).Con(ui.Secundario, ui.TallaSM)
		no.Inerte = l.ocupado == x.ID
		l.foco.aqui(x.ID, no)
		pregunta := preguntaEnFila(t.T("scheduled.retainedConfirmNow", nil), tema.TextoSM)
		if enTelefono(l.b) { // allí la fila ya centra
			pregunta = ui.NuevoRotulo(t.T("scheduled.retainedConfirmNow", nil), tema.TextoSM, ui.Normal, "text-muted")
		}
		acciones = append(acciones, pregunta, si, no)
	default:
		ahora := ui.NuevoBoton(t.T("scheduled.sendNow", nil), func() { l.adelantar(x.ID) }).
			Con(ui.Fantasma, ui.TallaSM)
		ahora.Inerte = sinRed || l.ocupado == x.ID
		editar := ui.NuevoBoton(t.T("scheduled.editTime", nil), func() { l.editar(x.ID, x.ReleaseAt.Local()) }).
			Con(ui.Fantasma, ui.TallaSM)
		editar.Inerte = l.ocupado == x.ID
		cancelar := ui.NuevoBoton(t.T("common.cancel", nil), func() { l.cancelar(x.ID) }).Con(ui.Fantasma, ui.TallaSM)
		cancelar.Cargando = l.ocupado == x.ID
		l.foco.aqui(x.ID+focoAhora, ahora)
		l.foco.aqui(x.ID+focoEditar, editar)
		acciones = append(acciones, ahora, editar, cancelar)
	}
	if l.editando != x.ID {
		return enFilaDeLista(l.cabezaDeFila(texto, acciones...))
	}
	cuando := l.cuando
	l.foco.aqui(x.ID, cuando.fecha)
	guardar := ui.NuevoBoton(t.T("scheduled.saveTime", nil), func() { l.reprogramar(x.ID, cuando) }).
		Con(ui.Primario, ui.TallaSM)
	guardar.Cargando = l.ocupado == x.ID
	campo := ui.GrupoCampo(t.T("scheduled.newDateTime", nil), false, cuando.objeto(), "", "")
	dejar := ui.NuevoBoton(t.T("common.discard", nil), func() { l.editar("", time.Time{}) }).Con(ui.Fantasma, ui.TallaSM)
	// `flex-wrap items-end`: los botones, al lado del campo; en el teléfono, debajo.
	botones := container.New(ui.Fila{Hueco: tema.Espacio(2)}, dejar, guardar)
	edicion := container.New(extremos{abajo: true}, campo, botones)
	if enTelefono(l.b) {
		edicion = container.New(ui.Columna{Hueco: tema.Espacio(3)}, campo, container.New(&extremos{}, layout.NewSpacer(), botones))
	}
	return enFilaDeLista(l.cabezaDeFila(texto), container.New(ui.Columna{Hueco: tema.Espacio(3)}, canvasFilete(v), edicion))
}

func (l *listaProgramados) cancelar(id string) {
	l.ocupado = id
	l.pintar(Listo)
	pedir(l.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, l.b.S.CancelOutbound(ctx, id)
	}, func(_ struct{}, err error) {
		l.ocupado = ""
		if err != nil {
			if esFusionEnCurso(err) {
				l.b.avisarFusion()
				l.pintar(Listo)
				return
			}
			l.b.avisar(ui.AvisoPeligro, "scheduled.cancelGone", nil)
			l.cargar()
			return
		}
		for i, x := range l.items {
			if x.ID == id {
				l.items = append(l.items[:i:i], l.items[i+1:]...)
				break
			}
		}
		l.contar()
		// El mensaje no se ha perdido: está entero en Borradores.
		if borradores, hay := l.b.carpetaDeRol("drafts"); hay {
			l.b.avisarConAccion(ui.AvisoExito, l.b.P.T.T("scheduled.canceled", nil), "", "shortcuts.goDrafts", func() {
				l.d.Cerrar()
				l.b.ElegirCarpeta(borradores)
			})
		} else {
			l.b.avisar(ui.AvisoExito, "scheduled.canceled", nil)
		}
		l.b.soltarFoco()
		l.pintar(Listo)
	})
}

// preguntaEnFila es la pregunta que va delante de sus botones `sm`, centrada con ellos.
func preguntaEnFila(texto string, letra tema.Escalon) fyne.CanvasObject {
	arriba := (ui.MedidaBoton("", ui.TallaSM, 1).Height - letra.Linea) / 2
	return container.New(ui.Margen{Arr: arriba}, ui.NuevoRotulo(texto, letra, ui.Normal, "text-muted"))
}

// enviarAhora adelanta un programado: le cambia la hora, no envía otro. Sale por el mismo
// sitio que si se hubiera esperado, así que no puede salir dos veces.
func (l *listaProgramados) enviarAhora(id string) {
	l.ocupado = id
	l.pintar(Listo)
	pedir(l.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, l.b.S.Reschedule(ctx, id, time.Now().Add(esperaEnviarAhora))
	}, func(_ struct{}, err error) {
		l.ocupado = ""
		switch {
		case err == nil:
			l.items = slices.DeleteFunc(slices.Clone(l.items), func(x api.MailScheduled) bool { return x.ID == id })
			l.contar()
			l.b.avisar(ui.AvisoExito, "scheduled.retainedConfirmNow", nil)
			l.b.soltarFoco()
			l.adelantando = ""
			l.pintar(Listo)
		case esFusionEnCurso(err):
			l.b.avisarFusion()
			l.adelantar("")
		case estadoDe(err) == SinConexion:
			l.b.avisar(ui.AvisoPeligro, "scheduled.retainedError", nil)
			l.adelantar("")
		default:
			l.b.avisar(ui.AvisoPeligro, "scheduled.rescheduleGone", nil)
			l.cargar()
		}
	})
}

func (l *listaProgramados) reprogramar(id string, c *campoCuando) {
	cuando, ok := c.leer()
	if !ok || !cuando.After(time.Now()) {
		l.b.avisar(ui.AvisoPeligro, "compose.scheduleFuture", nil)
		return
	}
	l.ocupado = id
	l.pintar(Listo)
	pedir(l.b, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, l.b.S.Reschedule(ctx, id, cuando)
	}, func(_ struct{}, err error) {
		l.ocupado = ""
		if err != nil {
			if esFusionEnCurso(err) {
				l.b.avisarFusion()
				l.pintar(Listo)
				return
			}
			l.b.avisar(ui.AvisoPeligro, "scheduled.rescheduleGone", nil)
			l.cargar()
			return
		}
		for i := range l.items {
			if l.items[i].ID == id {
				l.items[i].ReleaseAt = cuando
			}
		}
		slices.SortFunc(l.items, func(a, x api.MailScheduled) int { return a.ReleaseAt.Compare(x.ReleaseAt) })
		l.b.avisar(ui.AvisoExito, "scheduled.timeUpdated", nil)
		l.editar("", time.Time{})
	})
}

func joinComa(xs []string) string { return strings.Join(xs, ", ") }

// extremos es `flex items-start justify-between gap-3`: el primero a la izquierda y el
// último pegado a la derecha, arriba los dos. El primero se queda con lo que sobra
// (`min-w-0 flex-1`). Con `hueco` otro `gap`, con `centro`, `items-center`, y con `abajo`,
// `items-end`.
type extremos struct {
	hueco         float32
	centro, abajo bool
}

func (e extremos) gap() float32 {
	if e.hueco == 0 {
		return tema.Espacio(3)
	}
	return e.hueco
}

func (e extremos) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	for i, o := range objs {
		m := o.MinSize()
		if i > 0 {
			w += e.gap()
		}
		w += m.Width
		h = max(h, m.Height)
	}
	return fyne.NewSize(w, h)
}

func (e extremos) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) == 0 {
		return
	}
	y := func(m fyne.Size) float32 {
		if e.centro {
			return (t.Height - m.Height) / 2
		}
		if e.abajo {
			return t.Height - m.Height
		}
		return 0
	}
	x := t.Width
	for i := len(objs) - 1; i >= 1; i-- {
		m := objs[i].MinSize()
		x -= m.Width
		objs[i].Move(fyne.NewPos(x, y(m)))
		objs[i].Resize(m)
		x -= e.gap()
	}
	m := objs[0].MinSize()
	objs[0].Move(fyne.NewPos(0, y(m)))
	objs[0].Resize(fyne.NewSize(max(x, 0), m.Height))
}

// canvasFilete es el `border-t` de un bloque: una línea de un píxel.
func canvasFilete(v tema.Variante) fyne.CanvasObject {
	f := canvas.NewRectangle(tema.Color("border", v))
	f.SetMinSize(fyne.NewSize(0, tema.Borde))
	return f
}

// enCajaConFiletes es `divide-y border rounded-md`: las filas en una caja con borde y
// un filete entre cada dos.
func enCajaConFiletes(filas []fyne.CanvasObject) fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	objs := make([]fyne.CanvasObject, 0, 2*len(filas))
	for i, f := range filas {
		if i > 0 {
			objs = append(objs, canvasFilete(v))
		}
		objs = append(objs, f)
	}
	caja := ui.NuevaCaja(tema.Color("surface-raised", v), tema.Color("border", v), tema.RadioMD)
	dentro := container.New(ui.Columna{}, objs...)
	return ui.DentroDeCaja(caja, ui.MargenXY(tema.Borde, tema.Borde), dentro)
}
