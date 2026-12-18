// SPDX-License-Identifier: Apache-2.0

package http

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// En el progreso de la purga cuenta solo lo que de verdad se soltó, sumado a lo
// de intentos anteriores, y lo que falló se dice con su producto.
//
// VISTO EN ROJO (2026-12-13): contando toda anotación sin error, una fuente que
// ya estaba en legacy (época vacía) sumaba como soltada.
func TestLaPurgaSoloCuentaLoSoltado(t *testing.T) {
	e := store.ProgresoServicio{FuentesSoltadas: 2}
	anotarSueltasEnPurga(&e, []merge.SueltaEnPurga{
		{Producto: "calendar", Owner: "ada", Epoca: uuid.New()},
		{Producto: "calendar", Owner: "bea"},
		{Producto: "sheets", Err: errors.New("42883")},
	})
	if e.FuentesSoltadas != 3 {
		t.Fatalf("soltadas %d; quiero 3", e.FuentesSoltadas)
	}
	if !strings.Contains(e.FuentesSinSoltar, "sheets: 42883") || strings.Contains(e.FuentesSinSoltar, "calendar") {
		t.Fatalf("sin soltar: %q", e.FuentesSinSoltar)
	}
}

// Con el interruptor apagado, la purga no suelta fuentes, como antes de D6: el
// contrato de Notepads y el de lo muerto (D2, tanda 2), que no suelta nada.
// Encendido, entre los dos va el que las suelta.
//
// VISTO EN ROJO (2026-12-13): con el contrato de soltar siempre puesto, apagado
// salían tres contratos; y sin el de lo muerto (como estaba), apagado salía uno.
func TestLaPurgaSoloSueltaConElInterruptor(t *testing.T) {
	if n := len(contratosDePurga("docs", "acme", false, nil, nil)); n != 2 {
		t.Fatalf("apagado: %d contratos; quiero el de Notepads y el de lo muerto", n)
	}
	if n := len(contratosDePurga("docs", "acme", true, nil, nil)); n != 3 {
		t.Fatalf("encendido: %d contratos; quiero el de Notepads, el de soltar y el de lo muerto", n)
	}
}

// exMiembroEnGracia es la decisión de un ex miembro con la cuenta viva al que se le
// quitó hace un día: la clase de la organización espera la gracia de 30 días.
func exMiembroEnGracia(t *testing.T, ahora time.Time) merge.Suelta {
	t.Helper()
	salida := ahora.Add(-24 * time.Hour)
	dec := merge.DecidirSuelta(merge.QuienSeFue{
		OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive, SalidaEn: &salida,
	}, ahora, retencionBaja)
	if !dec.Espera(merge.ClaseOrganizacion) {
		t.Fatalf("la regla ya no hace esperar a un ex miembro reciente: %+v", dec)
	}
	return dec
}

// Lo de un ex miembro que espera la gracia sale en el recuento como «grace», nunca
// se intenta soltar (tampoco con el interruptor encendido), y el log dice cuántas
// PERSONAS esperan, no cuántas fuentes: la misma persona con dos productos es una.
//
// VISTO EN ROJO (2026-12-13): sin anotar a la dueña (r.esperaGracia), las personas
// en gracia eran 0.
func TestElBarridoCuentaLaGracia(t *testing.T) {
	ahora := time.Now()
	dec := exMiembroEnGracia(t, ahora)
	notes, _ := merge.FuentePorProducto("notes")
	calendar, _ := merge.FuentePorProducto("calendar")
	var r recuentoFuentes
	for _, c := range []struct {
		f     merge.FuenteRetenida
		owner string
	}{{notes, "ada"}, {calendar, "ada"}, {notes, "bea"}} {
		fila := pg.RetainedPrivateStorage{Tenant: "acme", Owner: c.owner, Mode: "frozen"}
		accion, intentar := r.decidir(fila, c.f.Clase, dec, true, true)
		if accion != "grace" || intentar {
			t.Fatalf("%s de %s: %q (intentar=%v); quiero «grace» sin soltar", c.f.Producto, c.owner, accion, intentar)
		}
		r.anotar(c.f, dec.Caso, accion)
	}
	if n := r.personasEnGracia(); n != 2 {
		t.Fatalf("personas en gracia: %d; quiero 2", n)
	}
	if got := r.String(); got != "calendar/former_member/grace=1 notes/former_member/grace=2" {
		t.Fatalf("recuento: %q", got)
	}
	var registro bytes.Buffer
	s := &Server{log: slog.New(slog.NewTextHandler(&registro, nil))}
	s.escribirRecuento(t.Context(), false, r)
	if !strings.Contains(registro.String(), "personas_en_gracia=2") || !strings.Contains(registro.String(), "grace=2") {
		t.Fatalf("el log no lo dice: %s", registro.String())
	}
}

// Con el interruptor apagado solo se intenta soltar lo de una supresión RGPD ya
// ejecutada; la baja propia, la cuenta cerrada por administración y el ex miembro
// pasada la gracia solo se cuentan, como antes. Encendido, todas. Lo que no se
// puede soltar (una clase que no toca, una base sin la función, el tope de la
// pasada) no se intenta nunca.
//
// VISTO EN ROJO (2026-12-13): con la condición de antes (`!dec.Permite(clase) ||
// !soltar`), la supresión con el interruptor apagado se quedaba en «erasure» sin
// intentarse.
func TestLaSupresionSeSueltaSinInterruptor(t *testing.T) {
	ahora := time.Now()
	hace40 := ahora.Add(-40 * 24 * time.Hour)
	decidir := func(q merge.QuienSeFue) merge.Suelta {
		q.OrgExiste, q.CuentaExiste = true, true
		return merge.DecidirSuelta(q, ahora, retencionBaja)
	}
	supresion := decidir(merge.QuienSeFue{Estado: domain.StatusDeleted, Supresion: true, CerradaEn: &hace40, DatosBorrados: true})
	propia := decidir(merge.QuienSeFue{Estado: domain.StatusDeleted, BajaPropia: true, CerradaEn: &hace40, DatosBorrados: true})
	cerrada := decidir(merge.QuienSeFue{Estado: domain.StatusDeleted, CerradaEn: &hace40})
	exMiembro := decidir(merge.QuienSeFue{Estado: domain.StatusActive, SalidaEn: &hace40})
	fila := pg.RetainedPrivateStorage{Tenant: "acme", Owner: "ada", Mode: "frozen"}
	casos := []struct {
		nombre      string
		dec         merge.Suelta
		interruptor bool
		quiero      bool
	}{
		{"supresión, apagado", supresion, false, true},
		{"supresión, encendido", supresion, true, true},
		{"baja propia, apagado", propia, false, false},
		{"baja propia, encendido", propia, true, true},
		{"cerrada, apagado", cerrada, false, false},
		{"ex miembro, apagado", exMiembro, false, false},
		{"ex miembro, encendido", exMiembro, true, true},
	}
	for _, c := range casos {
		var r recuentoFuentes
		accion, intentar := r.decidir(fila, merge.ClaseOrganizacion, c.dec, c.interruptor, true)
		if intentar != c.quiero || accion != c.dec.Motivo {
			t.Errorf("%s: %q (intentar=%v); quiero %q (intentar=%v)", c.nombre, accion, intentar, c.dec.Motivo, c.quiero)
		}
	}
	var r recuentoFuentes
	if accion, intentar := r.decidir(fila, merge.ClaseOrganizacion, supresion, false, false); intentar || accion != "no_function" {
		t.Errorf("sin la función: %q (intentar=%v)", accion, intentar)
	}
	r.soltadas = topeSueltasPorPasada
	if accion, intentar := r.decidir(fila, merge.ClaseOrganizacion, supresion, false, true); intentar || accion != "next_pass" {
		t.Errorf("con el tope de la pasada: %q (intentar=%v)", accion, intentar)
	}
	if accion, intentar := r.decidir(fila, merge.ClaseOrganizacion, merge.Suelta{Caso: merge.CasoBorrandose}, true, true); intentar || accion != "keep" {
		t.Errorf("una supresión sin los datos borrados: %q (intentar=%v)", accion, intentar)
	}
}

// Una supresión no se da por terminada si sus fuentes retenidas no se han podido
// mirar ni soltar: el error llega a BarrerCuentasBorradas, que la deja abierta. Y lo
// muerto se intenta igual en todas las bases.
//
// VISTO EN ROJO (2026-12-13): devolviendo solo el error de lo muerto (sin juntar los
// de soltar), con Drive caído al soltar y de vuelta para lo muerto, la supresión se
// daba por terminada. Desde que basesAbiertas recuerda una base que no se pudo
// abrir, Drive «vuelve» en su segunda transacción y no en una segunda conexión;
// vuelto a ver en rojo así el mismo día.
func TestLaSupresionEsperaASoltarSusFuentes(t *testing.T) {
	caida := errors.New("drive caído")
	drive := &driveQueVuelve{err: caida}
	var abiertas []string
	s := &Server{log: slog.New(slog.NewTextHandler(io.Discard, nil)), basesDeServicio: func(_ context.Context, base string) (pg.Database, func(), error) {
		abiertas = append(abiertas, base)
		if base == "drive" {
			return drive, func() {}, nil
		}
		return nil, nil, &pgconn.PgError{Code: "3D000"}
	}}
	err := s.soltarFuentesDeLaSupresion(t.Context(), s.basesUnaVez(), "0b8f3a2e-9d1c-4f6a-8e2b-7c5d4a3b2e1f")
	if !errors.Is(err, caida) {
		t.Fatalf("la supresión siguió con Drive caído: %v", err)
	}
	if drive.veces != 2 {
		t.Fatalf("Drive se miró %d veces; quiero 2: una para soltar y otra para lo muerto", drive.veces)
	}
	// Cada base, una vez por pasada.
	slices.Sort(abiertas)
	if quiero := slices.Sorted(slices.Values(basesConFuentes())); !slices.Equal(abiertas, quiero) {
		t.Fatalf("abrió %v; quiero %v", abiertas, quiero)
	}
}

// driveQueVuelve es una base de Drive que falla su primera transacción (la de
// soltar) y contesta sin nada a las siguientes (la de lo muerto).
type driveQueVuelve struct {
	pg.Database
	err   error
	veces int
}

func (d *driveQueVuelve) InMergeTx(context.Context, func(pgx.Tx) error) error {
	d.veces++
	if d.veces == 1 {
		return d.err
	}
	return nil
}
