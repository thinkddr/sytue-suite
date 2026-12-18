// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/i18n"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// La página de «Borrar mi cuenta» manda a escribir a privacidad. La dirección
// sale del issuer, no fija: con privacy@sytue.eu escrita en el catálogo, el
// efímero o staging mandaban a la de producción. Y en ningún idioma puede quedar
// el hueco sin rellenar.
//
// VISTO EN ROJO (2026-12-07): con conPrivacidad devolviendo el texto tal cual,
// «"delete.grace" en "en" no lleva privacy@staging.sytue.eu: … writing to
// {privacy}…», y lo mismo en los demás idiomas y claves.
func TestLaPaginaDeBajaDiceLaDireccionDePrivacidadDeSuSuite(t *testing.T) {
	s := &Server{cfg: Config{Issuer: "https://id.staging.sytue.eu"}}
	for _, clave := range []string{"delete.grace", "delete.done", "delete.failed"} {
		for _, loc := range i18n.Locales {
			texto := s.conPrivacidad(i18n.T(loc, clave))
			if !strings.Contains(texto, "privacy@staging.sytue.eu") || strings.Contains(texto, "{privacy}") {
				t.Errorf("%q en %q no lleva privacy@staging.sytue.eu: %s", clave, loc, texto)
			}
		}
	}
}

// bdConRevocacionEncolada es lo justo de pg.Database para la pregunta de
// store.RevocacionMatrixPendiente: contesta con la hora a la que se encoló la
// revocación sin confirmar. Cualquier otra consulta revienta.
type bdConRevocacionEncolada struct {
	pg.Database
	encolada time.Time
}

func (b bdConRevocacionEncolada) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	if !strings.Contains(sql, "min(e.created_at)") {
		panic("consulta inesperada: " + sql)
	}
	return filaDeHora{b.encolada}
}

type filaDeHora struct{ t time.Time }

func (f filaDeHora) Scan(dest ...any) error {
	d, ok := dest[0].(**time.Time)
	if !ok {
		return errors.New("destino inesperado")
	}
	t := f.t
	*d = &t
	return nil
}

// El aviso de una purga que espera a Rooms pasa a error a la semana, porque eso
// ya no es una caída sino un 409 que hay que resolver a mano. La semana se cuenta
// desde que se encoló la revocación, no desde la baja: una supresión RGPD sobre
// una cuenta cerrada hace meses encola una revocación nueva sin tocar closed_at,
// y con Rooms caído diez minutos la primera pasada del barrido ya escribía un
// error que mandaba a buscar un 409 inexistente.
//
// VISTO EN ROJO (2026-12-07): con la espera medida desde closed_at, «cuenta
// cerrada hace dos meses y revocación encolada hace diez minutos: el registro no
// dice level=WARN: … level=ERROR …».
func TestLaEsperaARoomsSeCuentaDesdeQueSeEncoloLaRevocacion(t *testing.T) {
	ahora := time.Now()
	for _, caso := range []struct {
		nombre            string
		cerrada, encolada time.Duration
		quiero, noQuiero  string
	}{
		{"cuenta cerrada hace dos meses y revocación encolada hace diez minutos", 60 * 24 * time.Hour, 10 * time.Minute, "level=WARN", "level=ERROR"},
		{"revocación que Rooms rechaza desde hace ocho días", 8 * 24 * time.Hour, 8 * 24 * time.Hour, "level=ERROR", "level=WARN"},
	} {
		st := store.New(nil).WithDatabase(bdConRevocacionEncolada{encolada: ahora.Add(-caso.encolada)})
		st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(context.Context, store.MatrixAccessChange) error { return nil }})
		var registro bytes.Buffer
		s := &Server{store: st, log: slog.New(slog.NewTextHandler(&registro, nil))}
		s.avisarSiEsperaARooms(t.Context(), store.CuentaPropiaPendiente{ID: "6f0e5c1a-1d2b-4f61-8a3e-0b7f2c9d4e15", ClosedAt: ahora.Add(-caso.cerrada)})
		if got := registro.String(); !strings.Contains(got, caso.quiero) || strings.Contains(got, caso.noQuiero) {
			t.Errorf("%s: el registro no dice %s: %s", caso.nombre, caso.quiero, got)
		}
	}
}
