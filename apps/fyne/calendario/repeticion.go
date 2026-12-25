// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Cómo se NOMBRA una repetición: lo comparten el formulario y la vista rápida, que tienen
// que llamar igual a lo mismo (`components/repeticion.ts`).

var (
	cadaTantos = map[string]string{
		"DAILY": "repeat.everyDays", "WEEKLY": "repeat.everyWeeks",
		"MONTHLY": "repeat.everyMonths", "YEARLY": "repeat.everyYears",
	}
	cadaUno = map[string]string{
		"DAILY": "event.repeatDaily", "WEEKLY": "event.repeatWeekly",
		"MONTHLY": "event.repeatMonthly", "YEARLY": "event.repeatYearly",
	}
)

// etiquetaIntervalo es «Cada 2 semanas»; con 1, «Cada semana».
func (p *Pantalla) etiquetaIntervalo(freq string, n int) string {
	return p.t(cadaTantos[freq], i18n.Vars{"count": n})
}

// etiquetaPosicion es «2.º martes del mes», «Último día del mes»; con "", «Día 14 de cada
// mes».
func (p *Pantalla) etiquetaPosicion(posicion string, dia int) string {
	switch posicion {
	case "":
		return p.t("repeat.sameDay", i18n.Vars{"day": strconv.Itoa(dia)})
	case "-1":
		return p.t("repeat.lastDay", nil)
	}
	clave := map[byte]string{
		'1': "repeat.pos1", '2': "repeat.pos2", '3': "repeat.pos3", '4': "repeat.pos4", '-': "repeat.posLast",
	}[posicion[0]]
	dias := i18n.WeekdaysLong(p.locale())
	// En los idiomas en que el día va delante, con mayúscula.
	return capitalizar(p.t(clave, i18n.Vars{"weekday": dias[slices.Index(DiasSemana, posicion[len(posicion)-2:])]}))
}

// etiquetaRegla es la línea «se repite» de una regla que el formulario entiende: su opción
// («Semanalmente», «Cada día laborable…»), «Cada 2 semanas» si salta, y la posición de una
// mensual detrás.
func (p *Pantalla) etiquetaRegla(r Recurrencia) string {
	if r.EsLaborable() {
		return p.t("event.repeatWeekdays", nil)
	}
	cada := p.t(cadaUno[r.Freq], nil)
	if r.Intervalo > 1 {
		cada = p.etiquetaIntervalo(r.Freq, r.Intervalo)
	}
	if r.Posicion == "" {
		return cada
	}
	return cada + " · " + p.etiquetaPosicion(r.Posicion, 0)
}

// ---- En el formulario ----

// maxIntervalo es el «cada N» mayor que se ofrece.
const maxIntervalo = 99

// construirIntervalo es el campo «Repetir cada N».
func (f *formulario) construirIntervalo() {
	f.intervalo = ui.NuevaEntrada("")
	n := 1
	if r := f.e.Regla; r != nil {
		n = max(1, r.Intervalo)
	}
	f.intervalo.PonerTexto(strconv.Itoa(n))
	f.intervalo.AlCambiar(func(string) {
		if f.conIntervalo() && f.e.Regla.Intervalo != f.saltos() {
			f.e.Regla.Intervalo = f.saltos()
			f.rehacer() // la frase de debajo
		}
	})
}

// saltos es el INTERVAL escrito: de 1 a 99, y 1 mientras no haya un número. El 1 se dice 0,
// que es como lo deja LeerRRule.
func (f *formulario) saltos() int {
	n, _ := strconv.Atoi(strings.TrimSpace(f.intervalo.Texto()))
	if n = min(n, maxIntervalo); n <= 1 {
		return 0
	}
	return n
}

// mensual dice si «Repetir» está en «Mensualmente».
func (f *formulario) mensual() bool { return f.e.Regla != nil && f.e.Regla.Freq == "MONTHLY" }

// conIntervalo dice si la regla admite «Repetir cada N»: todas menos «cada día laborable»,
// que es siempre cada semana. Lo decide lo elegido y no los días: una semanal con los cinco
// marcados a mano sigue siendo semanal.
func (f *formulario) conIntervalo() bool {
	i := f.repetir.Elegida
	return f.e.Regla != nil && i >= 0 && i < len(frecuencias) && frecuencias[i] != "WEEKDAYS"
}

// bloqueIntervalo es «Repetir cada N», con la frase entera debajo y en vivo («Cada 2
// semanas» no se confunde con «2 veces por semana»), y en una mensual en qué día cae.
func (f *formulario) bloqueIntervalo() fyne.CanvasObject {
	p := f.p
	fila := []fyne.CanvasObject{ui.GrupoCampo(p.t("event.repeatInterval", nil), false, f.intervalo,
		p.etiquetaIntervalo(f.e.Regla.Freq, max(1, f.e.Regla.Intervalo)), "")}
	if f.mensual() {
		inicio := f.e.Inicio.In(p.zona())
		// La que trae la regla se ofrece siempre: una serie importada puede no empezar en su
		// propia posición, y no ofrecerla sería cambiarla sin decirlo.
		hay := append([]string{""}, PosicionesMensuales(inicio)...)
		if !slices.Contains(hay, f.posicion) {
			hay = append(hay, f.posicion)
		}
		rotulos := make([]string, len(hay))
		for i, x := range hay {
			rotulos[i] = p.etiquetaPosicion(x, inicio.Day())
		}
		s := ui.NuevoSelector(rotulos, func(i int) {
			f.posicion = hay[i]
			f.e.Regla.Posicion = hay[i]
			f.rehacer()
		})
		s.Elegida = slices.Index(hay, f.posicion)
		s.Rotulo = p.t("event.repeatOn", nil)
		s.Inerte(f.e.SoloLectura)
		fila = append(fila, ui.GrupoCampo(p.t("event.repeatOn", nil), false, s, "", ""))
	}
	return container.New(&dosColumnas{Hueco: tema.Espacio(4), Corte: CorteSM, ventana: f.ventana}, fila...)
}

// construirDuraciones son los botones de la duración: lo normal es saber cuánto dura, no a
// qué hora acaba.
func (f *formulario) construirDuraciones() {
	for _, m := range DuracionesRapidas {
		b := ui.NuevoBoton(f.p.etiquetaDuracion(m), func() { f.ponerDuracion(m) }).Con(ui.Secundario, ui.TallaXS)
		b.Rotulo = f.p.t("event.duration", nil) + ": " + b.Texto
		if w := b.MinSize().Width; ui.EsTactil() && w < ui.SueloTactilBarra {
			b.Ancho = ui.SueloTactilBarra // «1 h» medía 33 (`pointer-coarse:min-w-…`)
		}
		f.duraciones = append(f.duraciones, b)
	}
	f.marcarDuracion()
}

// marcarDuracion enciende la que hay puesta, si es una de las rápidas.
func (f *formulario) marcarDuracion() {
	dura := f.e.Fin.Sub(f.e.Inicio)
	for i, b := range f.duraciones {
		v := ui.Secundario
		if dura == time.Duration(DuracionesRapidas[i])*time.Minute {
			v = ui.Primario
		}
		b.Con(v, ui.TallaXS)
		b.Refresh()
	}
}

func (f *formulario) bloqueDuracion() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	hijos := make([]fyne.CanvasObject, 0, 1+len(f.duraciones))
	rotulo := alto(ui.Texto(f.p.t("event.duration", nil), tema.TextoXS, ui.Normal, tema.Color("text-muted", v)), f.duraciones[0].MinSize().Height)
	hijos = append(hijos, container.New(ui.Margen{Der: espacio1}, rotulo)) // `mr-1`
	for _, b := range f.duraciones {
		hijos = append(hijos, b)
	}
	// `flex flex-wrap gap-1` de EventModal.tsx.
	return container.New(ui.Flujo{Hueco: espacio1}, hijos...)
}

// ponerDuracion deja el fin a `minutos` del inicio.
func (f *formulario) ponerDuracion(minutos int) {
	f.leerFechas()
	f.e.Fin = f.e.Inicio.Add(time.Duration(minutos) * time.Minute)
	f.errFin, f.fin.Invalida = "", false
	f.escribirFechas()
	f.marcarDuracion()
	f.aviso = f.textoChoques()
	f.rehacer()
	f.pedirRecursos()
}
