// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package subir

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	privateCalendar "git.sytue.eu/sytue/one/apps/nucleo/calendar"
	"git.sytue.eu/sytue/one/apps/nucleo/local/agenda"
	"git.sytue.eu/sytue/one/apps/nucleo/local/almanaque"
	"git.sytue.eu/sytue/one/apps/nucleo/local/espacio"
)

// Evento es un evento o una serie sacado de un iCalendar, listo para crearlo.
type Evento struct{ UID, Titulo, ICS string }

// Importador son las dos mitades de «Importar un .ics» de Calendar, que son suyas.
type Importador struct {
	// Separar da los eventos de un iCalendar, ya sin invitados: importar no avisa a nadie.
	Separar func(ics string) []Evento
	// Crear guarda uno en un calendario de la cuenta y dice si ya estaba.
	Crear func(ctx context.Context, calendarios *api.Calendars, calendario, ics string) (yaEstaba bool, err error)
}

// calendario son los calendarios de este equipo camino de los de la cuenta.
type calendario struct {
	aqui    *privateCalendar.Repository
	destino *api.Calendars
	con     Importador
	cals    map[string]api.Calendar

	mu   sync.Mutex
	alla []api.Calendar
	hay  map[string]bool // los UID que la cuenta ya tiene
}

// Calendario son los calendarios propios de este equipo: cada evento sube al de la cuenta que
// se llame igual, que se crea con su color si falta. Uno que la cuenta ya tenga, en el
// calendario que sea, no se repite. No suben los que son de otra cuenta (Google, CalDAV), ni
// los de suscripción, ni el de cumpleaños, que sale de los contactos.
func Calendario(ctx context.Context, e *espacio.Espacio, destino *api.Calendars, con Importador) (*Lote, error) {
	dir := e.Rutas.Producto("calendar")
	x, err := almanaque.AbrirLectura(ctx, dir, e.ID)
	if errors.Is(err, almanaque.ErrSinMigrar) {
		return nil, nil //nolint:nilnil // nunca se usó sin cuenta
	}
	if err != nil {
		return nil, err
	}
	repo, err := privateCalendar.NewSobre(x.Scope(), x)
	if err != nil {
		x.Close()
		return nil, err
	}
	c := &calendario{aqui: repo, destino: destino, con: con, cals: map[string]api.Calendar{}, hay: map[string]bool{}}
	es, err := c.leer(ctx, agenda.Sincronizadas(filepath.Join(dir, "agenda")))
	if err != nil {
		repo.Close() //nolint:contextcheck // cerrar no depende de ctx
		return nil, err
	}
	return &Lote{Elementos: es, ALaVez: aLaVez, Antes: c.antes, Cerrar: repo.Close}, nil
}

func (c *calendario) leer(ctx context.Context, ajenos map[string]bool) ([]Elemento, error) {
	cals, err := c.aqui.List(ctx)
	if err != nil {
		return nil, err
	}
	var es []Elemento
	for _, cal := range cals {
		if cal.ReadOnly || ajenos[cal.ID] {
			continue
		}
		c.cals[cal.ID] = cal
		objetos, err := c.aqui.ObjetosCrudos(ctx, cal.ID)
		if err != nil {
			return nil, err
		}
		for _, o := range objetos {
			es = append(es, Elemento{
				Clave: o.ID, Nombre: resumenDe(o.Datos),
				Subir: func(ctx context.Context, _ *Memoria) (Resultado, error) { return c.subir(ctx, cal.ID, o.UID, o.Datos) },
			})
		}
	}
	return es, nil
}

func (c *calendario) antes(ctx context.Context) error {
	var err error
	if c.alla, err = c.destino.List(ctx); err != nil {
		return err
	}
	for _, cal := range c.alla {
		if cal.ReadOnly {
			continue
		}
		ics, err := c.destino.ExportICS(ctx, cal.ID)
		if err != nil {
			return err
		}
		for linea := range lineasDe(string(ics)) {
			if uid, ok := strings.CutPrefix(linea, "UID:"); ok {
				c.hay[strings.TrimSpace(uid)] = true
			}
		}
	}
	return nil
}

func (c *calendario) subir(ctx context.Context, cal, uid, datos string) (Resultado, error) {
	if c.hay[uid] {
		return Resultado{Destino: uid, YaEstaba: true}, nil
	}
	alla, err := c.calAlla(ctx, cal)
	if err != nil {
		return Resultado{}, err
	}
	eventos := c.con.Separar(datos)
	if len(eventos) == 0 {
		return Resultado{}, errors.New("subir: el evento no se entiende")
	}
	ya := true
	for _, e := range eventos {
		estaba, err := c.con.Crear(ctx, c.destino, alla, e.ICS)
		if err != nil {
			return Resultado{}, err
		}
		ya = ya && estaba
	}
	return Resultado{Destino: uid, YaEstaba: ya}, nil
}

// calAlla es el calendario de la cuenta al que va lo de uno de aquí, como [contactos.libroAlla].
func (c *calendario) calAlla(ctx context.Context, id string) (string, error) {
	cal := c.cals[id]
	c.mu.Lock()
	defer c.mu.Unlock()
	if cal.IsDefault {
		if i := slices.IndexFunc(c.alla, func(x api.Calendar) bool { return x.IsDefault && !x.ReadOnly }); i >= 0 {
			return c.alla[i].ID, nil
		}
	}
	if i := slices.IndexFunc(c.alla, func(x api.Calendar) bool { return !x.ReadOnly && igual(x.Title(), cal.Title()) }); i >= 0 {
		return c.alla[i].ID, nil
	}
	nuevo, err := c.destino.CreateCalendar(ctx, api.CalendarInput{Name: uuid.NewString(), DisplayName: cal.Title(), Color: cal.Color, Timezone: cal.Timezone})
	if err != nil {
		return "", err
	}
	c.alla = append(c.alla, nuevo)
	return nuevo.ID, nil
}

// lineasDe son las líneas de un iCalendar, desplegadas (RFC 5545 §3.1).
func lineasDe(ics string) func(func(string) bool) {
	ics = strings.ReplaceAll(ics, "\r\n", "\n")
	ics = strings.ReplaceAll(strings.ReplaceAll(ics, "\n ", ""), "\n\t", "")
	return strings.SplitSeq(ics, "\n")
}

// resumenDe es el título de un evento, para nombrarlo si no sube.
func resumenDe(ics string) string {
	dentro := false
	for linea := range lineasDe(ics) {
		if linea == "BEGIN:VEVENT" {
			dentro = true
		}
		nombre, valor, _ := strings.Cut(linea, ":")
		if dentro && (nombre == "SUMMARY" || strings.HasPrefix(nombre, "SUMMARY;")) {
			return strings.NewReplacer(`\n`, " ", `\N`, " ", `\,`, ",", `\;`, ";", `\\`, `\`).Replace(valor)
		}
	}
	return ""
}
