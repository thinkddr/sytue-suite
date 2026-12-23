// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

var _ Guardado = sesion.PorPersona{}

// leerPortada son los casos que comparten la web (`lib/portada.test.ts`) y Fyne.
func leerPortada[T any](t *testing.T, seccion string) (v T) {
	t.Helper()
	crudo, err := os.ReadFile("testdata/portada.json")
	if err != nil {
		t.Fatal(err)
	}
	var todo map[string]json.RawMessage
	if err := json.Unmarshal(crudo, &todo); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(todo[seccion], &v); err != nil {
		t.Fatalf("%s: %v", seccion, err)
	}
	return v
}

// caso es una fila de una sección: cada campo, de su tipo.
type caso []json.RawMessage

func (c caso) en(t *testing.T, i int, v any) {
	t.Helper()
	if err := json.Unmarshal(c[i], v); err != nil {
		t.Fatalf("%s: %v", c, err)
	}
}

func (c caso) texto(t *testing.T, i int) (s string) {
	t.Helper()
	c.en(t, i, &s)
	return s
}

func (c caso) hora(t *testing.T, i int) (h time.Time) {
	t.Helper()
	c.en(t, i, &h)
	return h
}

func dia(t *testing.T, s string) time.Time {
	t.Helper()
	if s == "" {
		return time.Time{}
	}
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestPortadaAgenda(t *testing.T) {
	for _, c := range leerPortada[[]caso](t, "reuniones") {
		var quiere *string
		c.en(t, 1, &quiere)
		href, host := api.EnlaceDeReunion(c.texto(t, 0))
		if quiere == nil && href != "" || quiere != nil && (host != *quiere || href != c.texto(t, 0)) {
			t.Errorf("EnlaceDeReunion(%s) = %q, %q", c[0], href, host)
		}
	}
	for _, c := range leerPortada[[]caso](t, "rangos") {
		z, err := time.LoadLocation(c.texto(t, 0))
		if err != nil {
			t.Fatal(err)
		}
		desde, hasta := api.AlcanceDeAgenda(c.texto(t, 3)).Rango(c.hora(t, 1).In(z), i18n.Locale(c.texto(t, 2)))
		if !desde.Equal(c.hora(t, 4)) || !hasta.Equal(c.hora(t, 5)) ||
			desde.Format(time.DateOnly) != c.texto(t, 6) || hasta.Format(time.DateOnly) != c.texto(t, 7) {
			t.Errorf("%s: sale %s – %s", c, desde, hasta)
		}
	}
	for _, c := range leerPortada[[]caso](t, "deEsosDias") {
		var quiere bool
		c.en(t, 4, &quiere)
		e := api.EventoDeHoy{TodoElDia: true, Inicio: dia(t, c.texto(t, 0)), Fin: dia(t, c.texto(t, 1))}
		if e.EsDeEsosDias(c.texto(t, 2), c.texto(t, 3)) != quiere {
			t.Errorf("EsDeEsosDias %s", c)
		}
	}
	for _, c := range leerPortada[[]caso](t, "cuentas") {
		var quiere int
		c.en(t, 2, &quiere)
		n, u, ok := api.EventoDeHoy{Inicio: c.hora(t, 0)}.CuentaAtras(c.hora(t, 1))
		if n != quiere || string(u) != c.texto(t, 3) || ok != (quiere > 0) {
			t.Errorf("%s: sale %d %s", c, n, u)
		}
	}
}

func TestPortadaDias(t *testing.T) {
	for _, c := range leerPortada[[][2]string](t, "hosts") {
		if sale := rotuloDeHost(c[0]); sale != c[1] {
			t.Errorf("rotuloDeHost(%q) = %q", c[0], sale)
		}
	}
	v := leerPortada[struct {
		Zona, Desde string
		Eventos     []struct {
			ID, Start string
			AllDay    bool
		}
		Dias []caso
	}](t, "porDias")
	z, err := time.LoadLocation(v.Zona)
	if err != nil {
		t.Fatal(err)
	}
	ahora, err := time.ParseInLocation(time.DateOnly, v.Desde, z)
	if err != nil {
		t.Fatal(err)
	}
	eventos := make([]EventoDeHoy, 0, len(v.Eventos))
	for _, e := range v.Eventos {
		formato := time.RFC3339
		if e.AllDay {
			formato = time.DateOnly
		}
		inicio, err := time.Parse(formato, e.Start)
		if err != nil {
			t.Fatal(err)
		}
		eventos = append(eventos, EventoDeHoy{ID: e.ID, Inicio: inicio, TodoElDia: e.AllDay})
	}
	dias := agendaPorDias(eventos, ahora)
	if len(dias) != len(v.Dias) {
		t.Fatalf("salen %d días y son %d: %+v", len(dias), len(v.Dias), dias)
	}
	for i, d := range dias {
		var quiere, ids []string
		v.Dias[i].en(t, 1, &quiere)
		for _, e := range d.Eventos {
			ids = append(ids, e.ID)
		}
		if d.Dia != v.Dias[i].texto(t, 0) || !slices.Equal(ids, quiere) {
			t.Errorf("%s: sale %s %v", v.Dias[i], d.Dia, ids)
		}
	}
}

func TestPortadaApps(t *testing.T) {
	for _, c := range leerPortada[[][3][]string](t, "ordenes") {
		if sale := OrdenarApps(c[0], c[1]); !slices.Equal(sale, c[2]) {
			t.Errorf("OrdenarApps(%v, %v) = %v", c[0], c[1], sale)
		}
	}
	for _, c := range leerPortada[[]caso](t, "mover") {
		var lista, quiere []string
		var paso int
		c.en(t, 0, &lista)
		c.en(t, 2, &paso)
		c.en(t, 3, &quiere)
		if sale := MoverApp(lista, c.texto(t, 1), paso); !slices.Equal(sale, quiere) {
			t.Errorf("%s: sale %v", c, sale)
		}
	}
}

func TestPortadaAvisosYBusqueda(t *testing.T) {
	rep := leerPortada[struct {
		Avisos []api.HubNotification
		Grupos [][]string
	}](t, "repetidos")
	agrupados := AgruparRepetidos(rep.Avisos)
	grupos := make([][]string, 0, len(agrupados))
	for _, g := range agrupados {
		var ids []string
		for _, n := range g {
			ids = append(ids, n.ID)
		}
		grupos = append(grupos, ids)
	}
	if !slices.EqualFunc(grupos, rep.Grupos, slices.Equal[[]string]) {
		t.Errorf("AgruparRepetidos: %v, y son %v", grupos, rep.Grupos)
	}
	for _, c := range leerPortada[[]caso](t, "textos") {
		var quiere bool
		c.en(t, 2, &quiere)
		if CasaConTodo(c.texto(t, 0), c.texto(t, 1)) != quiere {
			t.Errorf("CasaConTodo %s", c)
		}
	}
	for _, c := range leerPortada[[]caso](t, "busquedas") {
		var lista, quiere []string
		c.en(t, 0, &lista)
		c.en(t, 2, &quiere)
		if sale := ConBusqueda(lista, c.texto(t, 1)); !slices.Equal(sale, quiere) {
			t.Errorf("%s: sale %v", c, sale)
		}
	}
	for _, c := range leerPortada[[]caso](t, "periodos") {
		if sale := Periodo(c.texto(t, 0)).Desde(c.hora(t, 1)); !sale.Equal(c.hora(t, 2)) {
			t.Errorf("%s: sale %s", c, sale)
		}
	}
}

func TestPortadaRelojes(t *testing.T) {
	for _, c := range leerPortada[[]caso](t, "relojes") {
		aqui, err := time.LoadLocation(c.texto(t, 0))
		if err != nil {
			t.Fatal(err)
		}
		var quiere *int
		c.en(t, 3, &quiere)
		d, ok := DesfaseDeDia(c.texto(t, 2), c.hora(t, 1).In(aqui))
		if ok != (quiere != nil) || (ok && d != *quiere) {
			t.Errorf("%s: sale %d, %v", c, d, ok)
		}
	}
	for _, c := range leerPortada[[][2]string](t, "ciudades") {
		if sale := CiudadDe(c[0]); sale != c[1] {
			t.Errorf("CiudadDe(%s) = %s", c[0], sale)
		}
	}
}

func TestPortadaRecientes(t *testing.T) {
	v := leerPortada[struct {
		Llegan, Fijados, Quitados, SalenFijados, SalenDetras []string
		QuitadosDeEstos                                      int
	}](t, "recientes")
	de := func(clave string) api.HubHit {
		source, id, _ := strings.Cut(clave, ":")
		return api.HubHit{Source: source, ID: id, Title: clave, URL: "https://x.example/" + id}
	}
	claves := func(hs []api.HubHit) (out []string) {
		for _, h := range hs {
			out = append(out, ClaveReciente(h.Source, h.ID))
		}
		return out
	}
	mios := RecientesMios{Quitados: v.Quitados}
	for _, k := range slices.Backward(v.Fijados) {
		mios = mios.AlternarFijado(de(k))
	}
	llegan := make([]api.HubHit, 0, len(v.Llegan))
	for _, k := range v.Llegan {
		llegan = append(llegan, de(k))
	}
	fijados, detras, quitados := mios.Componer(llegan)
	if !slices.Equal(claves(fijados), v.SalenFijados) || !slices.Equal(claves(detras), v.SalenDetras) ||
		quitados != v.QuitadosDeEstos {
		t.Errorf("Componer: %v, %v, %d", claves(fijados), claves(detras), quitados)
	}
	// Fijar lo quitado lo devuelve, y quitar lo fijado lo suelta.
	if m := mios.AlternarFijado(de("mail:2")); slices.Contains(m.Quitados, "mail:2") || !m.EstaFijado(de("mail:2")) {
		t.Errorf("fijar lo quitado: %+v", m)
	}
	if m := mios.Quitar(de("drive:3")); m.EstaFijado(de("drive:3")) || m.Quitados[0] != "drive:3" {
		t.Errorf("quitar lo fijado: %+v", m)
	}
	// «Deshacer» lo devuelve como estaba, sin llevarse lo que se haya quitado después.
	despues := mios.Quitar(de("drive:3")).Quitar(de("mail:9"))
	for _, fijado := range []bool{true, false} {
		m := despues.Devolver(de("drive:3"), fijado)
		if m.EstaFijado(de("drive:3")) != fijado || slices.Contains(m.Quitados, "drive:3") || !slices.Contains(m.Quitados, "mail:9") {
			t.Errorf("devolver (fijado: %v): %+v", fijado, m)
		}
	}
}

// personalDe son las preferencias de esa persona en esa organización, sobre las de `a`.
func personalDe(a fyne.App, sujeto, org *string) Personal {
	return Personal{
		Guardado: sesion.NuevoPorPersona(a.Preferences(), func() sesion.Alcance {
			return sesion.Alcance{Emisor: "https://id.example", Sujeto: *sujeto, Organizacion: *org}
		}),
		Prefs:  a.Preferences(),
		Sujeto: func() string { return *sujeto },
	}
}

func TestLoPersonalEsDeCadaUno(t *testing.T) {
	a := test.NewTempApp(t)
	sujeto, org := "ana", "acme"
	p := personalDe(a, &sujeto, &org)

	p.PonerOrden(OrdenDeApps{Orden: []string{"mail"}, Ocultas: []string{"cast"}})
	p.PonerRelojes([]string{"Asia/Tokyo", "Europa/Inventada"})
	p.PonerRecientes(RecientesMios{Fijados: []Fijado{
		{ID: "1", Source: "docs", Title: "Acta", URL: "https://docs.example/1"},
		{ID: "2", Source: "docs", Title: "Mala", URL: "javascript:alert(1)"},
		{ID: "3", Source: "docs", Title: "Peor", URL: "//malo.example"},
	}})
	p.PonerBusquedas([]string{"nómina"})
	if o := p.Orden(); !slices.Equal(o.Orden, []string{"mail"}) || !slices.Equal(o.Ocultas, []string{"cast"}) {
		t.Errorf("orden: %+v", o)
	}
	if z := p.Relojes(); !slices.Equal(z, []string{"Asia/Tokyo"}) {
		t.Errorf("relojes: %v", z)
	}
	if r := p.Recientes(); len(r.Fijados) != 1 || r.Fijados[0].Title != "Acta" {
		t.Errorf("recientes: %+v", r)
	}

	org = "otra"
	if p.Busquedas() != nil || p.Orden().Orden != nil || p.Relojes() != nil {
		t.Error("lo de una organización sale en otra")
	}
	org = "acme"
	if b := p.Busquedas(); !slices.Equal(b, []string{"nómina"}) {
		t.Errorf("al volver: %v", b)
	}

	// Entra otra persona sin que la primera saliera: ni las ve ni se quedan guardadas.
	sujeto = "luis"
	if b := p.Busquedas(); b != nil {
		t.Errorf("luis ve lo que buscó ana: %v", b)
	}
	if crudo := a.Preferences().String(cajonBusquedas); crudo != "" {
		t.Errorf("siguen guardadas: %s", crudo)
	}

	// Al salir ya no hay nadie dentro, y se borran igual.
	p.PonerBusquedas([]string{"médico"})
	sujeto = ""
	p.OlvidarBusquedas()
	if crudo := a.Preferences().String(cajonBusquedas); crudo != "" {
		t.Errorf("tras salir siguen guardadas: %s", crudo)
	}
}
