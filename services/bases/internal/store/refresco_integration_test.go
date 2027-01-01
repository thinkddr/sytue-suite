// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build integration

package store

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"git.sytue.eu/sytue/one/platform/pkg/connectors"
	"git.sytue.eu/sytue/one/services/bases/internal/domain"
)

// alimentada crea en la base de prueba un origen y una tabla que se llena de él.
func (e *entorno) alimentada(ex EntradaAlimentacion, d Datos) (Origen, TablaConCampos) {
	e.t.Helper()
	o, err := e.s.CrearOrigen(e.ctx, ana, Origen{ID: uuid.NewString(), BaseID: e.base.ID, Name: "Ventas", Kind: connectors.KindPostgres, Config: json.RawMessage(`{}`)}, []byte("sellada"))
	e.ok(err)
	ex.Spec = json.RawMessage(`{"postgres":{"sql":"SELECT 1"}}`)
	t, _, err := e.s.CrearTablaAlimentada(e.ctx, ana, o.ID, "Pedidos", ex, d)
	e.ok(err)
	return o, t
}

func pedidos(filas ...[]any) Datos {
	return Datos{Columnas: []domain.ColumnaDeOrigen{{Name: "id", Type: "number"}, {Name: "cliente", Type: "text"}, {Name: "dia", Type: "timestamp"}}, Filas: filas}
}

// refrescar hace el ciclo entero de un refresco a mano con lo que «contesta» el origen.
func (e *entorno) refrescar(tabla string, d Datos) Refresco {
	e.t.Helper()
	t, err := e.s.TomarRefresco(e.ctx, ana, tabla, false)
	e.ok(err)
	r, err := e.s.AplicarRefresco(e.ctx, ana, t, d)
	e.ok(err)
	return r
}

func (e *entorno) filas(tabla string) []domain.Registro {
	e.t.Helper()
	p, err := e.s.ListarRegistros(e.ctx, ana, tabla, "", 0, "")
	e.ok(err)
	return p.Records
}

// Un refresco solo toca lo que cambia: lo que sigue en el origen conserva su id.
func TestRefrescoConservaLosRegistros(t *testing.T) {
	t.Parallel()
	for _, clave := range []string{"", "id"} {
		t.Run("clave="+clave, func(t *testing.T) {
			e := nuevo(t)
			_, tb := e.alimentada(EntradaAlimentacion{KeyColumn: clave}, pedidos(
				[]any{1, "Ana", "2026-01-02T10:00:00"}, []any{2, "Bea", nil}, []any{2, "Bea", nil}))
			if len(tb.Fields) != 3 || tb.Fields[0].Kind != domain.TipoNumero || tb.Fields[2].Kind != domain.TipoFecha {
				t.Fatalf("campos: %+v", tb.Fields)
			}
			nombre := tb.Fields[1].ID
			antes := e.filas(tb.ID)
			if len(antes) != 3 || string(antes[0].Data[nombre]) != `"Ana"` || string(antes[0].Data[tb.Fields[2].ID]) != `"2026-01-02"` {
				t.Fatalf("no han llegado en el orden del origen: %+v", antes)
			}
			if r := e.refrescar(tb.ID, pedidos([]any{1.0, "Ana", "2026-01-02"}, []any{2, "Bea", nil}, []any{2, "Bea", nil})); r.Added+r.Updated+r.Removed != 0 {
				t.Errorf("sin cambios en el origen no se toca nada: %+v", r)
			}
			r := e.refrescar(tb.ID, pedidos([]any{1, "Ana María", "2026-01-02"}, []any{2, "Bea", nil}, []any{3, "Cleo", nil}))
			despues := e.filas(tb.ID)
			mismo := slices.ContainsFunc(despues, func(x domain.Registro) bool {
				return x.ID == antes[0].ID && string(x.Data[nombre]) == `"Ana María"` && x.Rev == 2
			})
			if clave == "" && (r.Added != 2 || r.Removed != 2 || r.Updated != 0) {
				t.Errorf("sin clave, una fila distinta es otra: %+v", r)
			}
			if clave != "" && (r.Added != 1 || r.Removed != 1 || r.Updated != 1 || !mismo) {
				t.Errorf("con clave, la fila cambia y sigue siendo la misma: %+v %+v", r, despues)
			}
			if !slices.ContainsFunc(despues, func(x domain.Registro) bool { return x.ID == antes[1].ID }) {
				t.Error("un registro que sigue en el origen ha perdido su id")
			}
		})
	}
}

// Lo que se llena desde fuera no lo escribe nadie, por ninguna vía; desligada, vuelve a ser
// una tabla como otra.
func TestTablaAlimentadaNoSeEscribe(t *testing.T) {
	t.Parallel()
	e := nuevo(t)
	o, tb := e.alimentada(EntradaAlimentacion{}, pedidos([]any{1, "Ana", nil}))
	reg := e.filas(tb.ID)[0]
	campo := tb.Fields[1].ID
	_, err := e.s.CrearRegistro(e.ctx, ana, tb.ID, dato(campo, `"x"`), nil)
	esperar(t, err, domain.ErrAlimentada, "alta")
	_, err = e.s.ActualizarRegistro(e.ctx, ana, reg.ID, reg.Rev, dato(campo, `"x"`), nil)
	esperar(t, err, domain.ErrAlimentada, "edición")
	esperar(t, e.s.BorrarRegistro(e.ctx, ana, reg.ID, false), domain.ErrAlimentada, "borrado")
	esperar(t, e.s.BorrarRegistro(e.ctx, ana, reg.ID, true), domain.ErrAlimentada, "borrado a la fuerza")
	_, err = e.s.CrearCampo(e.ctx, ana, tb.ID, domain.EntradaCampo{Name: "Nota", Kind: domain.TipoTexto})
	esperar(t, err, domain.ErrAlimentada, "campo que nadie podría rellenar")
	esperar(t, e.s.BorrarOrigen(e.ctx, ana, o.ID), domain.ErrReferenciado, "origen en uso")

	e.ok(e.s.Desligar(e.ctx, ana, tb.ID))
	if _, err = e.s.ActualizarRegistro(e.ctx, ana, reg.ID, reg.Rev, dato(campo, `"x"`), nil); err != nil {
		t.Errorf("desligada tiene que poderse escribir: %v", err)
	}
	e.ok(e.s.BorrarOrigen(e.ctx, ana, o.ID))
}

// Las fórmulas propias sobreviven y se recalculan; los enlaces de otras tablas se van con la
// fila que ya no está; un campo borrado no vuelve y una columna nueva sí llega.
func TestRefrescoConFormulasEnlacesYColumnas(t *testing.T) {
	t.Parallel()
	e := nuevo(t)
	_, tb := e.alimentada(EntradaAlimentacion{KeyColumn: "id"}, pedidos([]any{1, "Ana", nil}, []any{2, "Bea", nil}))
	doble, err := e.s.CrearCampo(e.ctx, ana, tb.ID, domain.EntradaCampo{Name: "Doble", Kind: domain.TipoFormula, Formula: "{" + tb.Fields[0].ID + "} * 2"})
	e.ok(err)
	enlace, err := e.s.CrearCampo(e.ctx, ana, e.tabl.ID, domain.EntradaCampo{Name: "Pedido", Kind: domain.TipoRelacion, LinkTableID: tb.ID})
	e.ok(err)
	f := e.filas(tb.ID)
	nota, err := e.s.CrearRegistro(e.ctx, ana, e.tabl.ID, nil, map[string][]string{enlace.ID: {f[0].ID, f[1].ID}})
	e.ok(err)
	e.ok(e.s.BorrarCampo(e.ctx, ana, tb.Fields[1].ID))

	d := pedidos([]any{2, "Bea", nil, "nuevo"}, []any{5, "Eva", nil, "nuevo"})
	d.Columnas = append(d.Columnas, domain.ColumnaDeOrigen{Name: "estado", Type: "text"})
	e.refrescar(tb.ID, d)
	tablas, err := e.s.ListarTablas(e.ctx, ana, e.base.ID)
	e.ok(err)
	i := slices.IndexFunc(tablas, func(x TablaConCampos) bool { return x.ID == tb.ID })
	nombres := make([]string, 0, len(tablas[i].Fields))
	for _, c := range tablas[i].Fields {
		nombres = append(nombres, c.Name)
	}
	if !slices.Equal(nombres, []string{"id", "dia", "Doble", "estado"}) || tablas[i].Feed == nil || tablas[i].Feed.Spec != nil {
		t.Errorf("campos: %v, alimentación %+v", nombres, tablas[i].Feed)
	}
	f = e.filas(tb.ID)
	if len(f) != 2 || string(f[0].Data[doble.ID]) != `4` || string(f[1].Data[doble.ID]) != `10` {
		t.Errorf("fórmulas: %+v", f)
	}
	n, err := e.s.ObtenerRegistro(e.ctx, ana, nota.ID)
	e.ok(err)
	if l := n.Links[enlace.ID]; len(l) != 1 || l[0] != f[0].ID {
		t.Errorf("enlaces tras irse una fila: %v", l)
	}
}

// Un refresco que llega tarde no pisa al que lo retomó ni a una consulta recién cambiada; y
// un fallo se anota y se reintenta solo si la tabla se actualiza sola.
func TestArrendamientoYFallos(t *testing.T) {
	t.Parallel()
	e := nuevo(t)
	cada := 15
	_, tb := e.alimentada(EntradaAlimentacion{RefreshMinutes: &cada}, pedidos([]any{1, "Ana", nil}))
	tarea, err := e.s.TomarRefresco(e.ctx, ana, tb.ID, false)
	e.ok(err)
	_, err = e.s.TomarRefresco(e.ctx, ana, tb.ID, false)
	esperar(t, err, ErrRefrescando, "dos a la vez")
	cambiar := func(minutos *int) {
		_, err := e.s.CambiarAlimentacion(e.ctx, ana, tb.ID, func(f Alimentacion) (EntradaAlimentacion, error) {
			return EntradaAlimentacion{Spec: f.Spec, RefreshMinutes: minutos}, nil
		})
		e.ok(err)
	}
	cambiar(&cada)
	_, err = e.s.AplicarRefresco(e.ctx, ana, tarea, pedidos())
	esperar(t, err, ErrRefrescando, "llega tarde")
	if n := len(e.filas(tb.ID)); n != 1 {
		t.Errorf("lo que llega tarde ha borrado la tabla: %d", n)
	}

	fallar := func() (Alimentacion, bool) {
		tarea, err := e.s.TomarRefresco(e.ctx, ana, tb.ID, false)
		e.ok(err)
		e.ok(e.s.FallarRefresco(e.ctx, ana, tarea, "upstream"))
		f, err := e.s.ObtenerAlimentacion(e.ctx, ana, tb.ID)
		e.ok(err)
		var programada bool
		e.ok(e.s.en(e.ctx, ana, func(tx pgx.Tx) error {
			return tx.QueryRow(e.ctx, `SELECT next_run_at IS NOT NULL FROM base_feeds WHERE tenant = $1 AND table_id = $2`, ana.Tenant, tb.ID).Scan(&programada)
		}))
		return f, programada
	}
	if f, prog := fallar(); f.LastError != "upstream" || f.Running || !prog {
		t.Errorf("fallo con programación: %+v %v", f, prog)
	}
	cambiar(nil)
	if _, prog := fallar(); prog {
		t.Error("una tabla que solo se actualiza a mano no se programa por fallar")
	}

	cambiar(&cada)
	if p, err := e.s.RefrescosPendientes(e.ctx); err != nil || len(p) != 0 {
		t.Errorf("todavía no le toca: %v %v", p, err)
	}
	e.ok(e.s.en(e.ctx, ana, func(tx pgx.Tx) error {
		_, err := tx.Exec(e.ctx, `UPDATE base_feeds SET next_run_at = now() - interval '1 minute' WHERE tenant = $1 AND table_id = $2`, ana.Tenant, tb.ID)
		return err
	}))
	p, err := e.s.RefrescosPendientes(e.ctx)
	if err != nil || len(p) != 1 || p[0] != (TablaPendiente{Tenant: "acme", Tabla: tb.ID}) {
		t.Errorf("pendientes: %v %v", p, err)
	}
}

// Los orígenes son del propietario y de su organización, y la credencial no sale en ninguna lectura.
func TestOrigenesPermisos(t *testing.T) {
	t.Parallel()
	e := nuevo(t)
	o, tb := e.alimentada(EntradaAlimentacion{}, pedidos([]any{1, "Ana", nil}))
	_, err := e.s.ConcederPermiso(e.ctx, ana, e.base.ID, domain.Permiso{PrincipalKind: domain.PrincipalUsuario, PrincipalID: "bea", Role: domain.RolEditor})
	e.ok(err)
	_, err = e.s.ConcederPermiso(e.ctx, ana, e.base.ID, domain.Permiso{PrincipalKind: domain.PrincipalUsuario, PrincipalID: "cleo", Role: domain.RolLector})
	e.ok(err)

	_, err = e.s.ListarOrigenes(e.ctx, bea, e.base.ID)
	esperar(t, err, domain.ErrSinPermiso, "editora lista orígenes")
	_, _, err = e.s.OrigenConCredencial(e.ctx, bea, o.ID)
	esperar(t, err, domain.ErrSinPermiso, "editora lee la credencial")
	_, _, err = e.s.OrigenConCredencial(e.ctx, gus, o.ID)
	esperar(t, err, domain.ErrNoExiste, "otra organización")
	_, err = e.s.TomarRefresco(e.ctx, cleo, tb.ID, false)
	esperar(t, err, domain.ErrSinPermiso, "lectora actualiza")
	if _, err = e.s.TomarRefresco(e.ctx, bea, tb.ID, false); err != nil {
		t.Errorf("la editora puede actualizar: %v", err)
	}
	os, err := e.s.ListarOrigenes(e.ctx, ana, e.base.ID)
	if err != nil || len(os) != 1 || !os[0].HasCredentials {
		t.Errorf("orígenes: %+v %v", os, err)
	}
	minutos := 5
	_, _, err = e.s.CrearTablaAlimentada(e.ctx, ana, o.ID, "X", EntradaAlimentacion{Spec: json.RawMessage(`{}`), RefreshMinutes: &minutos}, pedidos())
	if !errors.Is(err, domain.ErrInvalido) {
		t.Errorf("cada 5 minutos es demasiado a menudo: %v", err)
	}
}
