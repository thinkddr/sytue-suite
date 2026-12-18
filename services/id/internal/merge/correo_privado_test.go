// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// Lo privado de Mail solo se purga por la desaparición de la organización o por una
// supresión RGPD. La baja propia, también la ya anonimizada, se queda como estaba.
//
// VISTO EN ROJO (2026-12-14): con los cuatro motivos de la purga de lo muerto,
// account_deleted y account_purged pasaban.
func TestLaPurgaDelCorreoSoloAdmiteTenantPurgeYErasure(t *testing.T) {
	for motivo, quiero := range map[string]bool{
		pg.DepartedTenantPurge:    true,
		pg.DepartedErasure:        true,
		pg.DepartedAccountDeleted: false,
		pg.DepartedAccountPurged:  false,
		"":                        false,
		"purge":                   false,
	} {
		if got := MotivoDePurgaDeCorreo(motivo); got != quiero {
			t.Errorf("MotivoDePurgaDeCorreo(%q) = %v; quiero %v", motivo, got, quiero)
		}
	}
}

// Persona a persona, solo una supresión ejecutada sobre una cuenta que existe. Una
// baja propia (aunque esté anonimizada), una por administración, una cuenta viva o
// una que Sytue ID no conoce, no.
//
// VISTO EN ROJO (2026-12-14): aceptando también la baja propia y sin exigir que la
// cuenta exista, «baja propia», «baja propia anonimizada» y «cuenta desconocida con
// supresión» purgaban.
func TestSoloUnaSupresionPurgaElCorreoDeUnaPersona(t *testing.T) {
	borrada := QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted}
	casos := []struct {
		nombre string
		q      QuienSeFue
		quiero bool
	}{
		{"supresión", func() QuienSeFue { q := borrada; q.Supresion = true; return q }(), true},
		{"supresión de una baja propia", func() QuienSeFue { q := borrada; q.Supresion, q.BajaPropia = true, true; return q }(), true},
		{"baja propia", func() QuienSeFue { q := borrada; q.BajaPropia = true; return q }(), false},
		{"baja propia anonimizada", func() QuienSeFue { q := borrada; q.BajaPropia, q.Purgada = true, true; return q }(), false},
		{"cerrada por administración", borrada, false},
		{"cuenta viva", QuienSeFue{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive, Supresion: true}, false},
		{"cuenta desconocida con supresión", QuienSeFue{OrgExiste: true, Estado: domain.StatusDeleted, Supresion: true}, false},
	}
	for _, c := range casos {
		motivo, ok := DecidirPurgaDeCorreo(c.q)
		if ok != c.quiero || (ok && motivo != pg.DepartedErasure) || (!ok && motivo != "") {
			t.Errorf("%s: (%q, %v); quiero %v", c.nombre, motivo, ok, c.quiero)
		}
	}
}

// Lo mismo que exige el SQL, antes de tocar la base: la purga del tenant nunca lleva
// persona y la supresión siempre. Sin transacción tampoco se hace nada.
//
// VISTO EN ROJO (2026-12-14): sin las dos reglas de la persona y con los cuatro
// motivos de lo muerto, «tenant con persona», «supresión sin persona» y «baja
// propia» pasaban la validación.
func TestLaPurgaDelCorreoValidaTenantPersonaYMotivo(t *testing.T) {
	casos := []struct {
		nombre, tenant, owner, motivo string
		vale                          bool
	}{
		{"tenant", "acme", "", pg.DepartedTenantPurge, true},
		{"supresión", "acme", "u-1", pg.DepartedErasure, true},
		{"tenant con persona", "acme", "u-1", pg.DepartedTenantPurge, false},
		{"supresión sin persona", "acme", "", pg.DepartedErasure, false},
		{"baja propia", "acme", "u-1", pg.DepartedAccountDeleted, false},
		{"slug inválido", "Acme Corp", "", pg.DepartedTenantPurge, false},
		{"persona enorme", "acme", string(make([]byte, 1025)), pg.DepartedErasure, false},
	}
	for _, c := range casos {
		err := validarPurgaDeCorreo(c.tenant, c.owner, c.motivo)
		if (err == nil) != c.vale {
			t.Errorf("%s: %v; quiero válido=%v", c.nombre, err, c.vale)
		}
	}
	if _, err := PurgarCorreoPrivadoEn(t.Context(), nil, "acme", "", pg.DepartedTenantPurge); !errors.Is(err, pg.ErrPrivateStorageScope) {
		t.Errorf("sin transacción: %v", err)
	}
}

// La retención legal se distingue de cualquier otro fallo, y una base que aún no ha
// migrado también: la primera no es un error de la purga, la segunda se espera.
//
// VISTO EN ROJO (2026-12-14): sin traducir, los cuatro salían como el PgError tal
// cual y errors.Is no reconocía ninguno.
func TestLosErroresDeLaPurgaDelCorreoSeDistinguen(t *testing.T) {
	casos := []struct {
		err    error
		quiero error
	}{
		{&pgconn.PgError{Code: "PST03", Message: "mail_private_purge_held"}, pg.ErrPrivateStorageLegalHold},
		{fmt.Errorf("envuelto: %w", &pgconn.PgError{Code: "PST03", Message: "mail_private_purge_held"}), pg.ErrPrivateStorageLegalHold},
		{&pgconn.PgError{Code: "22023", Message: "mail_private_purge_scope_invalid"}, pg.ErrPrivateStorageScope},
		{&pgconn.PgError{Code: "42883", Message: "function mail_private_purge(text, text, text) does not exist"}, ErrCorreoPrivadoSinPurga},
	}
	for _, c := range casos {
		if got := mapearErrorDePurgaDeCorreo(c.err); !errors.Is(got, c.quiero) {
			t.Errorf("%v → %v; quiero %v", c.err, got, c.quiero)
		}
	}
	otro := &pgconn.PgError{Code: "PST03", Message: "private_storage_purge_held"}
	if got := mapearErrorDePurgaDeCorreo(otro); errors.Is(got, pg.ErrPrivateStorageLegalHold) {
		t.Errorf("un PST03 de otra función no es la retención de esta: %v", got)
	}
}

// Con la admisión del tenant cerrada o retirada, la puerta común de la entrada
// privada no deja borrar y mail_private_purge no borra nada (55000
// «private_ingress_purge_scope_not_open»). Se distingue de cualquier otro 55000 —el
// guardián de la entrada da ese mismo código sin la puerta— y conserva el tenant y
// el estado, que es lo que explica en el log por qué no se borró.
//
// VISTO EN ROJO (2026-12-14): sin el caso en mapearErrorDePurgaDeCorreo, salía el
// PgError tal cual y errors.Is no lo reconocía.
func TestLaAdmisionCerradaDelCorreoSeDistingue(t *testing.T) {
	cerrada := &pgconn.PgError{Code: "55000", Message: "private_ingress_purge_scope_not_open", Detail: "acme: retired"}
	got := mapearErrorDePurgaDeCorreo(fmt.Errorf("envuelto: %w", cerrada))
	if !errors.Is(got, ErrCorreoPrivadoAmbitoNoAbierto) || !strings.Contains(got.Error(), "acme: retired") {
		t.Fatalf("admisión retirada → %v", got)
	}
	guardian := &pgconn.PgError{Code: "55000", Message: "private ingress ciphertext is immutable and retained"}
	if got := mapearErrorDePurgaDeCorreo(guardian); errors.Is(got, ErrCorreoPrivadoAmbitoNoAbierto) {
		t.Fatalf("otro 55000 se tomó por la admisión cerrada: %v", got)
	}
}

// Lo que devuelve la base se resume en números por clase, y una acción que no se
// conoce hace fallar la purga en vez de contarse mal.
//
// VISTO EN ROJO (2026-12-14): contando todo como borrado, Filas salía 11, con la cola
// cancelada y los envíos sin terminar dentro; e ignorando lo desconocido,
// «renombrada» se dio por buena.
//
// VISTO EN ROJO (2026-12-13): sin las dos acciones de la supresión en el resumen,
// la purga fallaba con «acción desconocida "cerrada"».
func TestElResumenDeLaPurgaDelCorreoSoloCuenta(t *testing.T) {
	r, err := resumirPurgaDeCorreo([]filaDePurgaDeCorreo{
		{"sin_terminar", "mail_private_submissions", 2},
		{"borrada", "private_ingress_tasks", 5},
		{"borrada", "mail_private_storage_states", 1},
		{"cancelada", "outbound", 3},
		{"cerrada", "accounts", 1},
		{"encolada", "mail_private_purge_objects", 4},
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Filas != 6 || r.ColaCancelada != 3 || r.EnviosSinTerminar != 2 || r.PorTabla["private_ingress_tasks"] != 5 ||
		r.CuentasCerradas != 1 || r.ObjetosEncolados != 4 || !r.Algo() {
		t.Fatalf("resumen %+v", r)
	}
	if !(CorreoPrivadoPurgado{CuentasCerradas: 1}).Algo() || !(CorreoPrivadoPurgado{ObjetosEncolados: 1}).Algo() {
		t.Fatal("cerrar una cuenta o encolar sus objetos no cuenta como hacer algo")
	}
	if _, err := resumirPurgaDeCorreo([]filaDePurgaDeCorreo{{"renombrada", "x", 1}}); err == nil {
		t.Fatal("una acción desconocida se dio por buena")
	}
	if (CorreoPrivadoPurgado{}).Algo() {
		t.Fatal("una purga sin nada dice que hizo algo")
	}
}

// txDeMail es una transacción de la base de Mail de mentira: contesta a cada
// consulta por un trozo de su SQL y apunta lo que se ejecuta.
type txDeMail struct {
	pgx.Tx
	respuestas map[string][]any
	vistas     []string
}

var errLlamoALaPurga = errors.New("llamó a mail_private_purge")

type filaDeMentira struct {
	vals []any
	err  error
}

func (f filaDeMentira) Scan(dest ...any) error {
	if f.err != nil {
		return f.err
	}
	for i, d := range dest {
		switch p := d.(type) {
		case *bool:
			*p = f.vals[i].(bool)
		case *string:
			*p = f.vals[i].(string)
		}
	}
	return nil
}

func (t *txDeMail) QueryRow(_ context.Context, sql string, _ ...any) pgx.Row {
	t.vistas = append(t.vistas, sql)
	for trozo, vals := range t.respuestas {
		if strings.Contains(sql, trozo) {
			return filaDeMentira{vals: vals}
		}
	}
	return filaDeMentira{err: fmt.Errorf("consulta inesperada: %s", sql)}
}

func (t *txDeMail) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	t.vistas = append(t.vistas, sql)
	return pgconn.CommandTag{}, nil
}

func (t *txDeMail) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	t.vistas = append(t.vistas, sql)
	return nil, errLlamoALaPurga
}

// Con Sytue ID desplegado antes que la 0047 de Mail, una base sin
// mail_private_purge no para la supresión ni la purga del tenant si no hay ninguna
// cuenta fuera de `legacy` (casi toda persona con buzón tiene su fila `legacy`); sí
// las para si hay algo congelado. Y nunca se llama a una función que no existe, que
// dejaría abortada la transacción de la purga.
//
// VISTO EN ROJO (2026-12-13): llamando a mail_private_purge sin mirar antes si
// existe, los tres casos sin función acababan en la llamada.
func TestUnaBaseDeMailSinLaPurgaSoloParaSiHayAlgoCongelado(t *testing.T) {
	ctx := t.Context()
	casos := []struct {
		nombre              string
		funcion, tabla, hay bool
		quiero              error
	}{
		{"sin función ni tabla", false, false, false, nil},
		{"sin función y todo en legacy", false, true, false, nil},
		{"sin función y algo congelado", false, true, true, ErrCorreoPrivadoSinPurga},
		{"con función", true, true, true, errLlamoALaPurga},
	}
	for _, c := range casos {
		for _, owner := range []string{"", "u-1"} {
			motivo := pg.DepartedTenantPurge
			if owner != "" {
				motivo = pg.DepartedErasure
			}
			tx := &txDeMail{respuestas: map[string][]any{
				"to_regprocedure('mail_private_purge(text,text,text)')": {c.funcion},
				"to_regclass('mail_private_storage_states')":            {c.tabla},
				"current_setting('app.merge',true)":                     {""},
				"mode<>'legacy'":                                        {c.hay},
			}}
			r, err := PurgarCorreoPrivadoEn(ctx, tx, "acme", owner, motivo)
			if !errors.Is(err, c.quiero) || (c.quiero == nil && err != nil) || r.Algo() {
				t.Errorf("%s (%q): %+v %v; quiero %v", c.nombre, motivo, r, err, c.quiero)
			}
			if !c.funcion && slices.ContainsFunc(tx.vistas, func(s string) bool { return strings.Contains(s, "FROM mail_private_purge(") }) {
				t.Errorf("%s (%q): llamó a una función que no existe", c.nombre, motivo)
			}
			if c.tabla && !c.funcion && tx.vistas[len(tx.vistas)-1] != `SELECT set_config('app.merge',$1,true)` {
				t.Errorf("%s (%q): no dejó app.merge como estaba: %q", c.nombre, motivo, tx.vistas[len(tx.vistas)-1])
			}
		}
	}
}
