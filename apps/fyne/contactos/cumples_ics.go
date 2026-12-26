// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package contactos

import (
	"log/slog"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/ics"
)

// ICSDeCumpleanos es `icsDeCumpleanos`: un evento de todo el día que se repite cada año por
// cada cumpleaños y aniversario, para abrirlo en Sytue Calendar o en cualquier otro. El UID
// sale del contacto: importar el fichero dos veces actualiza, no duplica.
func ICSDeCumpleanos(cs []Cumpleanos, titulo func(Cumpleanos) string, sello time.Time) []byte {
	var b strings.Builder
	linea := func(s string) { b.WriteString(ics.Plegar(s) + "\r\n") }
	for _, l := range []string{"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Sytue One//Sytue Contacts//EN"} {
		linea(l)
	}
	for _, c := range cs {
		// Un 29 de febrero se repite «el último día de febrero»: `Fecha` ya lo ha corrido
		// al 1 de marzo si el año no es bisiesto, y desde ahí se quedaría en marzo para
		// siempre; y con YEARLY a secas solo saldría un año de cada cuatro.
		mes, dia, _, _ := cumpleDe(c.Contacto)
		que := "birthday"
		if a := c.Contacto.Anniversary; c.Aniversario && a != nil {
			que, mes, dia = "anniversary", a.Month(), a.Day()
		}
		inicio, regla := c.Fecha, "RRULE:FREQ=YEARLY"
		if mes == time.February && dia == 29 {
			inicio = time.Date(c.Fecha.Year(), time.March, 0, 0, 0, 0, 0, c.Fecha.Location())
			regla += ";BYMONTH=2;BYMONTHDAY=-1"
		}
		linea("BEGIN:VEVENT")
		linea("UID:" + ics.Escapar(api.CleanUID(c.Contacto.UID)) + "-" + que + "@contacts.sytue")
		linea("DTSTAMP:" + sello.UTC().Format("20060102T150405Z"))
		linea("DTSTART;VALUE=DATE:" + inicio.Format("20060102"))
		linea("DTEND;VALUE=DATE:" + inicio.AddDate(0, 0, 1).Format("20060102"))
		linea(regla)
		linea("SUMMARY:" + ics.Escapar(titulo(c)))
		linea("TRANSP:TRANSPARENT")
		linea("END:VEVENT")
	}
	linea("END:VCALENDAR")
	return []byte(b.String())
}

// exportarCumples es «Exportar al calendario»: el .ics, en la carpeta de descargas.
func (a *App) exportarCumples(cs []Cumpleanos) {
	p := a.Pantalla
	fichero := ICSDeCumpleanos(cs, func(c Cumpleanos) string {
		clave := "birthdays.eventBirthday"
		if c.Aniversario {
			clave = "birthdays.eventAnniversary"
		}
		return p.t(clave, i18n.Vars{"name": c.Contacto.DisplayName()})
	}, time.Now())
	if err := a.guardarDescarga(p.t("birthdays.exportFilename", nil), fichero); err != nil {
		slog.Warn("contactos: no se pudo exportar los cumpleaños", "error", err)
		a.avisar(ui.AvisoPeligro, "common.actionFailed", "common.tryAgainSoon")
	}
}
