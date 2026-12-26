// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// En la web: apps/frontend/apps/rooms/src/components/Recordatorios.tsx
//
// «Recordármelo…»: se elige cuándo y, llegada la hora, un aviso lleva al mensaje. La lista
// de pendientes está en el carril mientras haya alguno.

// opcionDeRecordatorio es una de las cuatro horas de siempre.
type opcionDeRecordatorio struct {
	clave  string
	cuando time.Time
}

func opcionesDeRecordatorio(ahora time.Time) []opcionDeRecordatorio {
	manana, lunes := PresetsProgramar(ahora)
	return []opcionDeRecordatorio{
		{"remind.in1h", ahora.Add(time.Hour)},
		{"remind.in3h", ahora.Add(3 * time.Hour)},
		{"schedule.tomorrow", manana},
		{"schedule.monday", lunes},
	}
}

// PedirRecordar abre «¿Cuándo te lo recordamos?».
func (sa *Sala) PedirRecordar(canal, mensaje string) {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(sa.P.Objeto())
	if lienzo == nil {
		return
	}
	t, v := sa.P.T, tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var d *ui.Dialogo
	elegir := func(cuando time.Time) {
		d.Cerrar()
		sa.ponerRecordatorio(Recordatorio{Canal: canal, Mensaje: mensaje, Cuando: cuando.UnixMilli()})
	}
	var filas []fyne.CanvasObject
	for _, o := range opcionesDeRecordatorio(sa.ahora()) {
		b := ui.NuevoBoton(t.T(o.clave, i18n.Vars{"time": i18n.FormatTime(sa.P.Locale, o.cuando)}), func() { elegir(o.cuando) }).
			Con(ui.Fantasma, ui.TallaMD)
		b.AlInicio, b.Icono, b.TamIcono = true, iconos.Reloj, iconos.TallaSM
		filas = append(filas, b)
	}
	campo := ui.NuevoCampoFechaHora(ui.CampoMD, time.Time{})
	ui.ConCalendario(campo.Fecha, sa.P.Locale, time.Local)
	campo.Fecha.Rotulo, campo.Hora.Rotulo = t.T("composer.customDateTime", nil), t.T("composer.customDateTime", nil)
	guardar := ui.NuevoBoton(t.T("action.save", nil), nil).Con(ui.Secundario, ui.TallaMD)
	vale := func() (time.Time, bool) {
		cuando, ok := campo.Leer(time.Local)
		return cuando, ok && cuando.After(sa.ahora())
	}
	confirmar := func() {
		if cuando, ok := vale(); ok {
			elegir(cuando)
		}
	}
	guardar.AlPulsar, guardar.Inerte = confirmar, true
	campo.AlConfirmar = func(time.Time) { confirmar() }
	for _, x := range []*ui.Entrada{campo.Fecha, campo.Hora} {
		x.AlCambiar(func(string) {
			_, ok := vale()
			guardar.Inerte = !ok
			guardar.Refresh()
		})
	}
	filas = append(filas,
		container.New(ui.Margen{Arr: tema.Espacio(3)}, ui.GrupoCampo(t.T("composer.customDateTime", nil), false,
			container.New(&envuelta{hueco: tema.Espacio(2)}, campo.Fecha, campo.Hora, guardar), "", "")),
		container.New(ui.Margen{Arr: tema.Espacio(3)},
			ui.NuevoParrafo(t.T("remind.help", nil), tema.TextoXS, ui.Normal, "text-muted", v)))
	d = ui.NuevoDialogo(t.T("remind.title", nil), container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...)).Con(ui.DialogoSM, nil)
	d.RotuloCerrar = t.T("action.close", nil)
	d.Foco, _ = filas[0].(fyne.Focusable)
	sa.pregunta = d
	d.Mostrar(lienzo)
}

func (sa *Sala) recordado(mensaje string) bool {
	return len(SinRecordatorio(sa.recordatorios, mensaje)) < len(sa.recordatorios)
}

func (sa *Sala) ponerRecordatorio(r Recordatorio) {
	sa.guardarRecordatorios(ConRecordatorio(sa.recordatorios, r))
	sa.P.Avisar(ui.AvisoExito, sa.P.T.T("remind.set", i18n.Vars{"when": sa.cuandoEs(r)}))
	sa.vigilarRecordatorios()
}

// QuitarRecordatorio olvida el de ese mensaje.
func (sa *Sala) QuitarRecordatorio(mensaje string) {
	sa.guardarRecordatorios(SinRecordatorio(sa.recordatorios, mensaje))
}

func (sa *Sala) cuandoEs(r Recordatorio) string {
	return i18n.FormatDateTimeLong(sa.P.Locale, time.UnixMilli(r.Cuando))
}

// guardarRecordatorios los guarda y pone al día la fila del carril y el panel.
func (sa *Sala) guardarRecordatorios(lista []Recordatorio) {
	sa.recordatorios = lista
	sa.ponerJSON(ClaveRecordatorios, lista)
	sa.P.Lateral.Recordatorios = len(lista)
	if sa.panel == PanelRecordatorios && sa.lista != nil {
		sa.lista.Recordatorios = lista
		sa.lista.Refresh()
	}
	sa.P.Refrescar()
}

// vigilarRecordatorios mira cada poco si alguno ha vencido, mientras quede alguno. Una
// mirada y no un temporizador por aviso: con el equipo dormido, uno largo se retrasa.
func (sa *Sala) vigilarRecordatorios() {
	if len(sa.canales) == 0 || sa.pararRecordatorios != nil {
		return // sin canales aún no se sabe a dónde llevan
	}
	vencidos, quedan := RepartirRecordatorios(sa.recordatorios, sa.ahora().UnixMilli())
	if len(vencidos) > 0 {
		sa.guardarRecordatorios(quedan)
		for _, r := range vencidos {
			sa.avisarRecordatorio(r)
		}
	}
	if len(quedan) > 0 {
		sa.pararRecordatorios = sa.Esperar(CadaRecordatorio, func() {
			sa.pararRecordatorios = nil
			sa.vigilarRecordatorios()
		})
	}
}

// avisarRecordatorio lo dice en la app, hasta que se cierre —uno que se va solo no recuerda
// nada—, y al sistema si nadie la está mirando. El del sistema no dice de qué canal es:
// los de Rooms no cuentan nada de lo que hay dentro.
func (sa *Sala) avisarRecordatorio(r Recordatorio) {
	t := sa.P.T
	a := ui.NuevoAviso(ui.AvisoInfo, t.T("remind.due", nil), sa.nombresVisibles()[r.Canal])
	a.Duracion = -1
	a.RotuloAccion, a.AlPulsarAccion = t.T("message.goTo", nil), func() { sa.IrAMensaje(r.Canal, r.Mensaje) }
	sa.P.Avisos.Notificar(a)
	if sa.enFondo && sa.AvisarSistema != nil && !sa.AvisosEnPausa() && !EnNoMolestar(sa.prefsAviso, sa.ahora()) {
		sa.AvisarSistema(t.T("remind.due", nil), "")
	}
}

// EnNoMolestar es `inDndWindow`: si esa hora local cae en la franja de «No molestar», que
// puede cruzar la medianoche. Inicio igual a fin es que no hay.
func EnNoMolestar(p api.RoomsNotifyPrefs, ahora time.Time) bool {
	m := ahora.Local().Hour()*60 + ahora.Local().Minute()
	if p.DNDStart <= p.DNDEnd {
		return m >= p.DNDStart && m < p.DNDEnd
	}
	return m >= p.DNDStart || m < p.DNDEnd
}

// cuerpoRecordatorios son las filas del panel: cuándo y de qué canal. No dicen qué pone el
// mensaje, porque no se guarda.
func (p *PanelLista) cuerpoRecordatorios(v tema.Variante) []fyne.CanvasObject {
	t := p.T
	aLosLados := func(o fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Margen{Izq: tema.Espacio(4), Der: tema.Espacio(4), Abj: tema.Espacio(2)}, o)
	}
	out := []fyne.CanvasObject{aLosLados(ui.NuevoParrafo(t.T("remind.help", nil), tema.TextoXS, ui.Normal, "text-muted", v))}
	if len(p.Recordatorios) == 0 {
		vac := ui.NuevoVacio(t.T("remind.empty", nil), "")
		vac.Ilustracion = iconos.Pintar(iconos.VacioChat, v).A(LadoIlustracionBusqueda).Objeto()
		return append(out, vac)
	}
	for _, r := range p.Recordatorios {
		cuando := i18n.FormatDateTimeLong(p.Locale, time.UnixMilli(r.Cuando))
		canal := p.Canales[r.Canal]
		if canal == "" {
			canal = t.T("drafts.unknownChannel", nil)
		}
		fila := nuevaFilaDosLineas(cuando, canal, cuando+", "+canal, func() { p.AlIrARecordatorio(r) }).
			conBotones(botonDeFila(iconos.Papelera, t.T("remind.cancel", nil)+": "+cuando, func() { p.AlQuitarRecordatorio(r) }))
		out = append(out, container.New(ui.Margen{Izq: tema.Espacio(1)}, fila))
	}
	return out
}
