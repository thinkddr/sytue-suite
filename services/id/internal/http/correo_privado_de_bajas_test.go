// SPDX-License-Identifier: Apache-2.0

package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/platform/pkg/pg"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// La purga del tenant solo añade el contrato del correo privado en la base de Mail:
// en las demás no hay nada que borrar con él, y la función no existe.
//
// VISTO EN ROJO (2026-12-14): devolviéndolo en todas las bases, «drive» (y las
// demás) salían con un contrato.
func TestElContratoDelCorreoPrivadoSoloVaEnMail(t *testing.T) {
	for _, svc := range merge.Services {
		n := len(contratoDeCorreoPrivado(svc, "acme", nil))
		quiero := 0
		if svc == "mail" {
			quiero = 1
		}
		if n != quiero {
			t.Errorf("%s: %d contratos; quiero %d", svc, n, quiero)
		}
	}
}

// Y la purga de cada base lo recibe de verdad: lo que purgarEnServicio pasa a
// pg.PurgarTenant (contratosDeLaBase) son los contratos de siempre más ese, solo en
// Mail, con y sin la suelta de D6.
//
// VISTO EN ROJO (2026-12-13): devolviendo solo contratosDePurga, «mail» salía con
// los mismos contratos que las demás bases (2 y 3 en vez de 3 y 4).
func TestLaPurgaDeMailPasaElContratoDelCorreoPrivado(t *testing.T) {
	for _, soltar := range []bool{false, true} {
		for _, svc := range merge.Services {
			base := len(contratosDePurga(svc, "acme", soltar, nil, nil))
			quiero := base
			if svc == "mail" {
				quiero = base + 1
			}
			if n := len(contratosDeLaBase(svc, "acme", soltar, nil, nil, nil)); n != quiero {
				t.Errorf("%s (soltar=%v): %d contratos; quiero %d", svc, soltar, n, quiero)
			}
		}
	}
}

// En el progreso, lo borrado solo cuenta si la purga confirmó (si no, su ROLLBACK lo
// deshizo), pero por qué no se pudo se anota siempre y una vez: explica la retención
// que viene después. Y lo de cada intento es la diferencia con el anterior.
//
// VISTO EN ROJO (2026-12-14): contando también sin confirmar, CorreoPrivado salía 9;
// y sin quitar los repetidos, la retención legal salía dos veces.
func TestLaPurgaCuentaElCorreoPrivadoConfirmado(t *testing.T) {
	hecho := merge.CorreoPrivadoEnPurga{Resultado: merge.CorreoPrivadoPurgado{Filas: 5, ColaCancelada: 2, EnviosSinTerminar: 1}}
	retenido := merge.CorreoPrivadoEnPurga{Err: pg.ErrPrivateStorageLegalHold}

	e := store.ProgresoServicio{CorreoPrivado: 4}
	anotarCorreoPrivadoEnPurga(&e, []merge.CorreoPrivadoEnPurga{hecho}, false)
	if e.CorreoPrivado != 4 || e.EnviosCancelados != 0 || e.CorreoPrivadoSinBorrar != "" {
		t.Fatalf("sin confirmar: %+v", e)
	}
	antes := e
	anotarCorreoPrivadoEnPurga(&e, []merge.CorreoPrivadoEnPurga{hecho}, true)
	if e.CorreoPrivado != 9 || e.EnviosCancelados != 2 || e.EnviosPrivadosSinTerminar != 1 {
		t.Fatalf("confirmada: %+v", e)
	}
	if d := correoDelIntento(antes, e); d.Filas != 5 || d.ColaCancelada != 2 || d.EnviosSinTerminar != 1 {
		t.Fatalf("lo del intento: %+v", d)
	}
	anotarCorreoPrivadoEnPurga(&e, []merge.CorreoPrivadoEnPurga{retenido, retenido}, false)
	if e.CorreoPrivadoSinBorrar != "una retención legal activa lo conserva" || e.CorreoPrivado != 9 {
		t.Fatalf("retenida: %+v", e)
	}
	anotarCorreoPrivadoEnPurga(&e, nil, true)
	if e.CorreoPrivadoSinBorrar != "" {
		t.Fatalf("un intento sin fallos deja el motivo anterior: %q", e.CorreoPrivadoSinBorrar)
	}
}

// El log y la auditoría de la organización solo llevan números, el motivo y el
// tenant: ni contenido, ni asuntos, ni direcciones, ni siquiera qué tablas.
//
// VISTO EN ROJO (2026-12-14): añadiendo las tablas (`"tables": r.PorTabla`) al
// detalle de la auditoría, salía la clave «tables» junto a las cinco esperadas.
//
// VISTO EN ROJO (2026-12-13): sin la cuenta cerrada ni los objetos encolados de la
// supresión, faltaban «closed_accounts» y «queued_objects» en la auditoría y
// «cuentas_cerradas» y «objetos_encolados» en el log.
func TestElRegistroDelCorreoPrivadoSoloLlevaNumeros(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	var auditadas []store.AuditEntry
	r := merge.CorreoPrivadoPurgado{
		Filas: 7, ColaCancelada: 2, EnviosSinTerminar: 1, CuentasCerradas: 1, ObjetosEncolados: 3,
		PorTabla: map[string]int{"mail_private_storage_states": 1, "private_ingress_tasks": 6},
	}
	registrarCorreoPrivado(t.Context(), log, func(e store.AuditEntry) error {
		auditadas = append(auditadas, e)
		return nil
	}, "org-1", "u-1", "acme", pg.DepartedErasure, r)

	if len(auditadas) != 1 {
		t.Fatalf("%d entradas de auditoría", len(auditadas))
	}
	a := auditadas[0]
	if a.OrgID != "org-1" || a.Action != "org.private_mail.purged" || a.Target != "u-1" {
		t.Fatalf("entrada %+v", a)
	}
	claves := slices.Sorted(maps.Keys(a.Detail))
	if !slices.Equal(claves, []string{"cancelled_sends", "closed_accounts", "queued_objects", "reason", "rows", "tenant", "unfinished_private_sends"}) {
		t.Fatalf("detalle con claves %v", claves)
	}
	for k, v := range a.Detail {
		if _, ok := v.(int); !ok && k != "reason" && k != "tenant" {
			t.Errorf("%s no es un número: %#v", k, v)
		}
	}

	var linea map[string]any
	if err := json.Unmarshal(buf.Bytes(), &linea); err != nil {
		t.Fatalf("log: %v (%s)", err, buf.String())
	}
	quiero := map[string]any{
		"motivo": "erasure", "tenant": "acme", "objetivo": "u-1",
		"filas": 7.0, "envios_cancelados": 2.0, "envios_privados_sin_terminar": 1.0,
		"cuentas_cerradas": 1.0, "objetos_encolados": 3.0,
	}
	for k, v := range quiero {
		if linea[k] != v {
			t.Errorf("log %s = %#v; quiero %#v", k, linea[k], v)
		}
	}
	delete(linea, "time")
	delete(linea, "level")
	delete(linea, "msg")
	if len(linea) != len(quiero) {
		t.Errorf("el log lleva más de lo que debe: %v", linea)
	}
}

// Solo es «solo una retención legal» si TODO lo que falló lo es: una retención junto
// a cualquier otro fallo sigue siendo un error.
//
// VISTO EN ROJO (2026-12-14): con un errors.Is suelto, «retención y otro fallo» y
// «envuelto con otro fallo» salían como solo retención.
func TestSoloPorRetencionLegal(t *testing.T) {
	otro := errors.New("lock timeout")
	envuelta := fmt.Errorf("correo privado de la supresión en acme: %w", pg.ErrPrivateStorageLegalHold)
	casos := []struct {
		nombre string
		err    error
		quiero bool
	}{
		{"nada", nil, false},
		{"retención", pg.ErrPrivateStorageLegalHold, true},
		{"retención envuelta", envuelta, true},
		{"dos retenciones", errors.Join(envuelta, pg.ErrPrivateStorageLegalHold), true},
		{"retención y otro fallo", errors.Join(envuelta, otro), false},
		{"envuelto con otro fallo", fmt.Errorf("supresión: %w", errors.Join(otro, envuelta)), false},
		{"otro fallo", otro, false},
	}
	for _, c := range casos {
		if got := soloPorRetencionLegal(c.err); got != c.quiero {
			t.Errorf("%s: %v; quiero %v", c.nombre, got, c.quiero)
		}
	}
}

// Con la admisión del tenant cerrada o retirada, la purga del tenant anota por qué
// no se borró lo privado de Mail —una vez, sea cual sea el tenant y el estado— y
// sin contar nada; y la supresión que se para por eso no pasa por una retención
// legal: es un fallo que se ve como error hasta que la fusión termina o alguien
// decide sobre el nombre retirado.
//
// VISTO EN ROJO (2026-12-14): sin el caso en motivoCorreoSinBorrar, el motivo salía
// dos veces, con el texto de cada error («… (acme: closed)», «… (acme: retired)»).
func TestLaAdmisionCerradaSeAnotaUnaVezYNoEsRetencion(t *testing.T) {
	cerrada := merge.CorreoPrivadoEnPurga{Err: fmt.Errorf("%w (acme: closed)", merge.ErrCorreoPrivadoAmbitoNoAbierto)}
	retirada := merge.CorreoPrivadoEnPurga{Err: fmt.Errorf("%w (acme: retired)", merge.ErrCorreoPrivadoAmbitoNoAbierto)}
	var e store.ProgresoServicio
	anotarCorreoPrivadoEnPurga(&e, []merge.CorreoPrivadoEnPurga{cerrada, retirada}, false)
	if e.CorreoPrivado != 0 || e.CorreoPrivadoSinBorrar != motivoCorreoSinBorrar(merge.ErrCorreoPrivadoAmbitoNoAbierto) ||
		e.CorreoPrivadoSinBorrar == merge.ErrCorreoPrivadoAmbitoNoAbierto.Error() {
		t.Fatalf("progreso con la admisión cerrada: %+v", e)
	}
	if soloPorRetencionLegal(cerrada.Err) {
		t.Fatal("la admisión cerrada se tomó por una retención legal")
	}
}
