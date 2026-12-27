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
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// bdConRetiradas es lo justo de pg.Database para la pregunta de
// store.RetiradasSinConfirmar: contesta con las de `retiradas` encoladas antes del
// corte que se le pide, como el WHERE de la consulta. Cualquier otra consulta
// revienta.
type bdConRetiradas struct {
	pg.Database
	retiradas *[]store.RetiradaSinConfirmar
}

func (b bdConRetiradas) Query(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
	if !strings.Contains(sql, "GROUP BY") || len(args) != 1 {
		panic("consulta inesperada: " + sql)
	}
	corte, ok := args[0].(time.Time)
	if !ok {
		return nil, errors.New("corte que no es una hora")
	}
	var antes []store.RetiradaSinConfirmar
	for _, r := range *b.retiradas {
		if r.Desde.Before(corte) {
			antes = append(antes, r)
		}
	}
	return &filasDeRetiradas{filas: antes, i: -1}, nil
}

type filasDeRetiradas struct {
	pgx.Rows
	filas []store.RetiradaSinConfirmar
	i     int
}

func (f *filasDeRetiradas) Next() bool { f.i++; return f.i < len(f.filas) }
func (f *filasDeRetiradas) Err() error { return nil }
func (f *filasDeRetiradas) Close()     {}

func (f *filasDeRetiradas) Scan(dest ...any) error {
	r := f.filas[f.i]
	*dest[0].(*string), *dest[1].(*string), *dest[2].(*int) = r.Organizacion, r.EstadoOrganizacion, r.Personas
	*dest[3].(*time.Time), *dest[4].(*int) = r.Desde, r.Intentos
	*dest[5].(*string), *dest[6].(*string) = r.UltimoError, r.LaMasAntigua
	return nil
}

// conRetiradas monta un Server cuyo store contesta con `retiradas` y cuyo
// registro es el búfer que devuelve.
func conRetiradas(retiradas *[]store.RetiradaSinConfirmar) (*Server, *bytes.Buffer) {
	st := store.New(nil).WithDatabase(bdConRetiradas{retiradas: retiradas})
	st.SetExternalAccessGuard(store.ExternalAccessGuard{Apply: func(context.Context, store.MatrixAccessChange) error { return nil }})
	var registro bytes.Buffer
	return &Server{store: st, log: slog.New(slog.NewTextHandler(&registro, nil))}, &registro
}

// pasadaDeRetiradas es una pasada del barrido: lo que deja en el registro.
func pasadaDeRetiradas(t *testing.T, s *Server, registro *bytes.Buffer, nombre string) string {
	t.Helper()
	registro.Reset()
	if err := s.AvisarRetiradasSinConfirmar(t.Context()); err != nil {
		t.Fatalf("%s: %v", nombre, err)
	}
	return registro.String()
}

// La retirada de Rooms de una organización eliminada que lleva más de una semana
// en el outbox se dice como ERROR, como la revocación de una baja que espera la
// purga. Pero una vez al día por organización, no en cada pasada del barrido
// (cada diez minutos): una organización son tantas filas como personas. Una
// organización nueva que pasa la semana sí se dice en la pasada siguiente, una de
// menos de una semana no se dice (aún puede ser una caída de Rooms), y cumplidas
// las 24 h reales de periodoAvisoRetiradas todas se vuelven a decir: es un
// recordatorio diario, no uno por arranque. El reloj virtual de testing/synctest
// permite avanzar las 24 h exactas sin dormir en tiempo real ni depender de la
// carga del runner, y sin sustituir el freno de producción.
//
// VISTO EN ROJO (2026-12-14): sin el freno (primera siempre true), «segunda
// pasada del mismo periodo: 2 ERROR, quiero 0»; con el corte en time.Now() y no
// una semana atrás, «primera pasada: 3 ERROR, quiero 2».
// VISTO EN ROJO (2026-12-25): con periodoAvisoRetiradas acortado a 23 h, «antes
// de cumplirse el día: 3 ERROR, quiero 0»; alargado a 25 h, «cumplido el día: 0
// ERROR, quiero 3».
func TestLaRetiradaDeUnaOrganizacionQueRoomsNoConfirmaSeDiceUnaVezAlDia(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ahora := time.Now()
		retiradas := make([]store.RetiradaSinConfirmar, 0, 4)
		retiradas = append(retiradas,
			store.RetiradaSinConfirmar{Organizacion: "acme", EstadoOrganizacion: "deleted", Personas: 3, Desde: ahora.Add(-8 * 24 * time.Hour), Intentos: 2300, UltimoError: "rooms no confirmó la revocación de Matrix: respondió 409"},
			store.RetiradaSinConfirmar{Organizacion: "beta", EstadoOrganizacion: "deleted", Personas: 1, Desde: ahora.Add(-2 * 24 * time.Hour), Intentos: 600},
			store.RetiradaSinConfirmar{Organizacion: "gamma", EstadoOrganizacion: "deleted", Personas: 40, Desde: ahora.Add(-30 * 24 * time.Hour), Intentos: 9000, UltimoError: "rooms no confirmó la revocación de Matrix: respondió 400"},
		)
		s, registro := conRetiradas(&retiradas)

		pasada := func(nombre string, quiero ...string) string {
			t.Helper()
			got := pasadaDeRetiradas(t, s, registro, nombre)
			if n := strings.Count(got, "level=ERROR"); n != len(quiero) {
				t.Fatalf("%s: %d ERROR, quiero %d: %s", nombre, n, len(quiero), got)
			}
			for _, org := range quiero {
				if !strings.Contains(got, "organizacion="+org+" ") {
					t.Errorf("%s: el registro no dice %q: %s", nombre, org, got)
				}
			}
			if strings.Contains(got, "organizacion=beta") {
				t.Errorf("%s: el registro dice \"beta\", de hace dos días: %s", nombre, got)
			}
			return got
		}

		got := pasada("primera pasada", "acme", "gamma")
		if !strings.Contains(got, "una organización eliminada") || !strings.Contains(got, "personas=3") || !strings.Contains(got, "respondió 409") {
			t.Errorf("el ERROR de acme no dice que está eliminada, cuántas personas ni qué contestó Rooms: %s", got)
		}
		pasada("segunda pasada del mismo periodo")

		retiradas = append(retiradas, store.RetiradaSinConfirmar{Organizacion: "delta", EstadoOrganizacion: "deleted", Personas: 2, Desde: ahora.Add(-7*24*time.Hour - time.Minute)})
		pasada("pasada con una organización nueva que pasa la semana", "delta")

		time.Sleep(24*time.Hour - time.Nanosecond)
		pasada("antes de cumplirse el día")

		time.Sleep(time.Nanosecond)
		pasada("cumplido el día", "acme", "gamma", "delta")
	})
}

// TestPeriodoAvisoRetiradasEsUnDia vigila que el periodo de repetición del aviso
// de retiradas sin confirmar siga siendo exactamente 24 horas (una vez al día).
func TestPeriodoAvisoRetiradasEsUnDia(t *testing.T) {
	if periodoAvisoRetiradas != 24*time.Hour {
		t.Fatalf("periodoAvisoRetiradas = %v, quiero %v", periodoAvisoRetiradas, 24*time.Hour)
	}
}

// Eliminar una organización se deshace reactivándola. Si su retirada sigue sin
// confirmar a la semana (Rooms caído, o rechazando también la activación que vino
// después), el atasco se dice, pero no como «una organización eliminada»: quien
// opera creería que sus personas están fuera de Rooms. Con la organización activa
// es un WARN: nadie conserva un acceso que no le toque. Sin ninguna organización
// con ese slug (se renombró después) no se sabe en qué estado quedó, y en la duda
// es ERROR, tampoco «eliminada».
//
// VISTO EN ROJO (2026-12-14): sin mirar el estado (todas por la rama de la
// eliminada), «dice «organización eliminada» de una que no consta como
// eliminada» en las dos, acme-activa como level=ERROR y «no dice en qué estado
// está la reactivada»; con el sin estado como WARN, «antes-renombrada: ...
// level=WARN ..., quiero level=ERROR».
func TestLaRetiradaDeUnaOrganizacionQueYaNoEstaEliminadaNoSeDiceEliminada(t *testing.T) {
	ocho := time.Now().Add(-8 * 24 * time.Hour)
	retiradas := []store.RetiradaSinConfirmar{
		{Organizacion: "acme-activa", EstadoOrganizacion: "active", Personas: 2, Desde: ocho, Intentos: 40},
		{Organizacion: "antes-renombrada", Personas: 1, Desde: ocho, Intentos: 40},
	}
	s, registro := conRetiradas(&retiradas)
	got := pasadaDeRetiradas(t, s, registro, "pasada")

	lineas := strings.Split(strings.TrimSpace(got), "\n")
	if len(lineas) != 2 {
		t.Fatalf("quiero una línea por organización: %s", got)
	}
	for _, l := range lineas {
		if strings.Contains(l, "organización eliminada") {
			t.Errorf("dice «organización eliminada» de una que no consta como eliminada: %s", l)
		}
		if !strings.Contains(l, "no consta como eliminada") {
			t.Errorf("no dice que no consta como eliminada: %s", l)
		}
	}
	quiero := map[string]string{"acme-activa": "level=WARN", "antes-renombrada": "level=ERROR"}
	for org, nivel := range quiero {
		var linea string
		for _, l := range lineas {
			if strings.Contains(l, "organizacion="+org+" ") {
				linea = l
			}
		}
		if !strings.Contains(linea, nivel) {
			t.Errorf("%s: %q, quiero %s", org, linea, nivel)
		}
	}
	if !strings.Contains(got, "estado=active") {
		t.Errorf("no dice en qué estado está la reactivada: %s", got)
	}
}

// El «deleted» de las cuentas purgadas (la purga, `id matrix-delete-purged`)
// tampoco lo espera ninguna purga, y mientras Rooms no lo confirme conserva su
// clave de recuperación de Matrix y sus envoltorios. Se dice como un único ERROR
// para todas, con cuántas cuentas y la más antigua para buscarla en el outbox, y
// no como una organización.
//
// VISTO EN ROJO (2026-12-14): sin su rama, «el borrado de las cuentas purgadas
// no se dice como tal», dicho como «la retirada de una organización que no consta
// como eliminada»; sin el freno, «la segunda pasada del día lo repite».
func TestElBorradoDeCuentasPurgadasQueRoomsNoConfirmaSeDice(t *testing.T) {
	retiradas := []store.RetiradaSinConfirmar{
		{
			Personas: 120, Desde: time.Now().Add(-9 * 24 * time.Hour), Intentos: 800,
			UltimoError: "rooms no confirmó la revocación de Matrix: respondió 409", LaMasAntigua: "0b7a1e9c-1111-4f00-8000-000000000001",
		},
	}
	s, registro := conRetiradas(&retiradas)
	got := pasadaDeRetiradas(t, s, registro, "pasada")
	if strings.Count(got, "level=ERROR") != 1 || !strings.Contains(got, "cuentas purgadas") ||
		!strings.Contains(got, "cuentas=120") || !strings.Contains(got, "user_id=0b7a1e9c-1111-4f00-8000-000000000001") ||
		strings.Contains(got, "organizacion=") {
		t.Fatalf("el borrado de las cuentas purgadas no se dice como tal: %s", got)
	}
	if got := pasadaDeRetiradas(t, s, registro, "segunda pasada"); got != "" {
		t.Fatalf("la segunda pasada del día lo repite: %s", got)
	}
}
