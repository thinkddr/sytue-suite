// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"cmp"
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// LO QUE LA WEB Y FYNE ENTIENDEN IGUAL: las reglas de repetición, lo que se pega en
// «Invitar», los ajustes guardados, la copia a otro día, el .ics importado y la semana. Los
// casos están en UN fichero que leen las dos (`src/lib/comunes.test.ts` de la web).

type reglaComun struct {
	Freq     string   `json:"freq"`
	Interval int      `json:"interval"`
	ByDay    []string `json:"byday"`
	Posicion string   `json:"posicion"`
	Count    int      `json:"count"`
}

type casosComunes struct {
	Reglas []struct {
		Regla string
		Rec   *reglaComun
		Sale  string
	}
	Posiciones []struct {
		Dia string
		Son []string
	}
	Antes []struct {
		Regla, Inicio, Fecha string
		Son                  int
	}
	Correos []struct {
		Texto   string
		Correos []string
		Resto   string
	}
	Ajustes []struct {
		JSON  json.RawMessage
		Queda json.RawMessage
	}
	Copias []struct {
		Caso, Inicio, Fin, TZID, Dia string
		Sale                         []string
	}
	Importar []struct {
		Caso, ICS string
		Eventos   []struct {
			UID, Titulo string
			Inicio      time.Time
			Quitadas    []time.Time
			Fechas      []string
		}
	}
	PrimerDia []struct {
		Dia       string
		PrimerDia int
		Empieza   string
		Semana    int
	}
}

func leerComunes(t *testing.T) casosComunes {
	t.Helper()
	var c casosComunes
	datos, err := os.ReadFile("testdata/comunes.json")
	if err == nil {
		err = json.Unmarshal(datos, &c)
	}
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func fechaComun(t *testing.T, s string, loc *time.Location) time.Time {
	t.Helper()
	for _, f := range []string{time.DateOnly, "2006-01-02T15:04", "20060102T150405", "20060102"} {
		if d, err := time.ParseInLocation(f, s, loc); err == nil {
			return d
		}
	}
	t.Fatalf("fecha %q", s)
	return time.Time{}
}

// conAjustes pone unos ajustes de fecha y deja los de siempre al acabar.
func conAjustes(t *testing.T, a Ajustes) {
	t.Helper()
	ajustarFechas(a)
	t.Cleanup(func() { ajustarFechas(AjustesPorDefecto()) })
}

func TestComunesReglas(t *testing.T) {
	for _, c := range leerComunes(t).Reglas {
		r, ok := LeerRRule(c.Regla)
		if ok != (c.Rec != nil) {
			t.Errorf("%s: se entiende %v", c.Regla, ok)
			continue
		}
		if !ok {
			continue
		}
		quiero := Recurrencia{Freq: c.Rec.Freq, Intervalo: c.Rec.Interval, Dias: c.Rec.ByDay, Posicion: c.Rec.Posicion, Cuenta: c.Rec.Count}
		if !reflect.DeepEqual(r, quiero) {
			t.Errorf("%s: %+v, quiero %+v", c.Regla, r, quiero)
		}
		if sale := "RRULE:" + r.RRule(); sale != c.Sale {
			t.Errorf("%s sale como %s, quiero %s", c.Regla, sale, c.Sale)
		}
	}
}

func TestComunesPosiciones(t *testing.T) {
	for _, c := range leerComunes(t).Posiciones {
		if son := PosicionesMensuales(fechaComun(t, c.Dia, time.UTC)); !reflect.DeepEqual(son, c.Son) {
			t.Errorf("%s: %v, quiero %v", c.Dia, son, c.Son)
		}
	}
}

func TestComunesAntes(t *testing.T) {
	for _, c := range leerComunes(t).Antes {
		r, ok := LeerRRule(c.Regla)
		if n := contarAntes(fechaComun(t, c.Inicio, time.UTC), r, fechaComun(t, c.Fecha, time.UTC)); !ok || n != c.Son {
			t.Errorf("%s antes de %s: %d, quiero %d", c.Regla, c.Fecha, n, c.Son)
		}
	}
}

func TestComunesCorreos(t *testing.T) {
	for _, c := range leerComunes(t).Correos {
		correos, resto := CorreosDe(c.Texto)
		if strings.Join(correos, " ") != strings.Join(c.Correos, " ") || resto != c.Resto {
			t.Errorf("%q: %v y %q, quiero %v y %q", c.Texto, correos, resto, c.Correos, c.Resto)
		}
	}
}

func TestComunesAjustes(t *testing.T) {
	for _, c := range leerComunes(t).Ajustes {
		var quiero struct {
			FormatoHora string `json:"formatoHora"` //nolint:tagliatelle // el JSON es el de la web
			PrimerDia   int    `json:"primerDia"`   //nolint:tagliatelle // el JSON es el de la web
			ZonaExtra   string `json:"zonaExtra"`   //nolint:tagliatelle // el JSON es el de la web
			DiasVista   int    `json:"diasVista"`   //nolint:tagliatelle // el JSON es el de la web
			Calendario  string `json:"calendario"`
		}
		if err := json.Unmarshal(c.Queda, &quiero); err != nil {
			t.Fatal(err)
		}
		a := LeerAjustes(string(c.JSON))
		if a.FormatoHora != quiero.FormatoHora || a.PrimerDia != quiero.PrimerDia || a.ZonaExtra != quiero.ZonaExtra ||
			a.DiasVista != quiero.DiasVista || a.Calendario != quiero.Calendario {
			t.Errorf("%s queda en %+v, quiero %+v", c.JSON, a, quiero)
		}
		if vuelta := LeerAjustes(a.Texto()); !reflect.DeepEqual(vuelta, a) {
			t.Errorf("lo guardado no se lee igual: %+v y %+v", vuelta, a)
		}
	}
}

func TestComunesCopias(t *testing.T) {
	madrid, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range leerComunes(t).Copias {
		loc, err := time.LoadLocation(cmp.Or(c.TZID, "UTC"))
		if err != nil {
			t.Fatal(err)
		}
		ini, fin := fechaComun(t, c.Inicio, loc), fechaComun(t, c.Fin, loc)
		ev := api.Event{
			ID: "e", UID: "x", Summary: "x", DTStart: ini, DTEnd: fin, TZID: c.TZID, AllDay: c.TZID == "",
			RRule: "FREQ=DAILY", Attendees: []api.Attendee{{Email: "ana@x.eu"}}, Transparency: "TRANSPARENT",
		}
		in := CopiaEnDia(Ocurrencia{Instance: api.Instance{Event: ev, Start: ini.UTC(), End: fin.UTC()}}, fechaComun(t, c.Dia, madrid), madrid)
		if in.Start.In(loc).Format("2006-01-02T15:04") != c.Sale[0] || in.End.In(loc).Format("2006-01-02T15:04") != c.Sale[1] {
			t.Errorf("%s: %s–%s, quiero %v", c.Caso, in.Start, in.End, c.Sale)
		}
		// Ni invitados (se les escribiría) ni repetición, y es otro evento.
		if len(in.Attendees) > 0 || in.Send || in.RRule != "" || in.UID != "" {
			t.Errorf("%s: la copia arrastra invitados, serie o UID: %+v", c.Caso, in)
		}
		if in.Transparency != "TRANSPARENT" {
			t.Errorf("%s: la copia de «disponible» sale ocupada", c.Caso)
		}
	}
}

var icsFecha = regexp.MustCompile(`^(?:DTSTART|DTEND|RECURRENCE-ID|EXDATE|RDATE)[;:]`)

func TestComunesImportar(t *testing.T) {
	casos := leerComunes(t).Importar
	for _, c := range casos {
		eventos, ilegibles := EventosDeFichero(c.ICS)
		if len(eventos) != len(c.Eventos) || ilegibles != 0 {
			t.Fatalf("%s: %d eventos y %d ilegibles, quiero %d", c.Caso, len(eventos), ilegibles, len(c.Eventos))
		}
		for i, e := range eventos {
			if e.UID != c.Eventos[i].UID || e.Titulo != c.Eventos[i].Titulo {
				t.Errorf("%s: %q %q, quiero %+v", c.Caso, e.UID, e.Titulo, c.Eventos[i])
			}
			for _, malo := range []string{"ORGANIZER", "ATTENDEE", "METHOD", "ACTION:EMAIL"} {
				if strings.Contains(e.ICS, malo) {
					t.Errorf("%s: %s sigue con %s", c.Caso, e.UID, malo)
				}
			}
			m := e.obj.Master
			if len(m.Attendees) > 0 || m.Organizer != "" {
				t.Errorf("%s: %s sigue con invitados", c.Caso, e.UID)
			}
			quiero := c.Eventos[i]
			if quiero.Fechas == nil {
				continue
			}
			fechas := slices.DeleteFunc(lineasICS(e.ICS), func(l string) bool { return !icsFecha.MatchString(l) })
			if !slices.Equal(fechas, quiero.Fechas) {
				t.Errorf("%s: las fechas quedan\n%q\nquiero\n%q", c.Caso, fechas, quiero.Fechas)
			}
			if !m.DTStart.Equal(quiero.Inicio) || !slices.EqualFunc(m.ExDate, quiero.Quitadas, time.Time.Equal) {
				t.Errorf("%s: empieza %v sin %v, quiero %v sin %v", c.Caso, m.DTStart, m.ExDate, quiero.Inicio, quiero.Quitadas)
			}
			if strings.Contains(e.ICS, "Standard Time:") || strings.Contains(e.ICS, "TZID:") {
				t.Errorf("%s: queda la zona de Windows\n%s", c.Caso, e.ICS)
			}
		}
	}
	serie, _ := EventosDeFichero(casos[0].ICS)
	if len(serie[0].obj.Overrides) != 1 || !strings.Contains(serie[0].ICS, "ACTION:DISPLAY") {
		t.Error("la serie pierde su excepción o su aviso en pantalla")
	}
}

func TestComunesPrimerDia(t *testing.T) {
	for _, c := range leerComunes(t).PrimerDia {
		a := AjustesPorDefecto()
		a.PrimerDia = c.PrimerDia
		conAjustes(t, a)
		ini := InicioSemana(fechaComun(t, c.Dia, time.UTC))
		if ini.Format(time.DateOnly) != c.Empieza || numeroSemana(ini) != c.Semana {
			t.Errorf("%s con la semana en %d: empieza el %s (semana %d), quiero %s (%d)", c.Dia, c.PrimerDia, ini.Format(time.DateOnly), numeroSemana(ini), c.Empieza, c.Semana)
		}
	}
}

// La tabla de hora.go es la de `Intl`; que `Intl` diga eso lo mira la web.
func TestComunesHoraDe12(t *testing.T) {
	var f struct {
		Casos map[i18n.Locale][]string `json:"casos"`
	}
	datos, err := os.ReadFile("testdata/horas12.json")
	if err == nil {
		err = json.Unmarshal(datos, &f)
	}
	if err != nil || len(f.Casos) != len(i18n.Locales) {
		t.Fatalf("%d idiomas (%v)", len(f.Casos), err)
	}
	a := AjustesPorDefecto()
	a.FormatoHora = "12"
	conAjustes(t, a)
	for l, quiero := range f.Casos {
		a := func(h, m int) string { return textoHora(l, time.Date(2026, 1, 5, h, m, 0, 0, time.UTC)) }
		son := []string{a(0, 7), a(9, 30), a(12, 0), a(23, 59), horaEje(l, 9), horaEje(l, 15)}
		if !reflect.DeepEqual(son, quiero) {
			t.Errorf("%s: %q, quiero %q", l, son, quiero)
		}
	}
}
