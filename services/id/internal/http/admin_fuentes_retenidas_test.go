// SPDX-License-Identifier: Apache-2.0

package http

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
	"git.sytue.eu/sytue/one/services/id/internal/merge"
	"git.sytue.eu/sytue/one/services/id/internal/store"
)

// La petición del «soltar» de administración se rechaza entera antes de mirar
// ninguna base: Mail con su propio código (no es «un producto que no existe»,
// es uno que no se suelta nunca), sin la confirmación, con productos repetidos,
// de más o desconocidos, y lo propio de quien lo pide.
//
// VISTO EN ROJO (2026-12-13): quitando la comprobación de «mail», salía como
// unknown_product; y sin la de discard_private_writes, se aceptaba sin confirmar.
func TestLaPeticionDeSoltarSeValidaEntera(t *testing.T) {
	epoca := uuid.NewString()
	peticion := func(subject string, confirmar bool, items ...[2]string) peticionSoltarRetenida {
		p := peticionSoltarRetenida{Subject: subject, DiscardPrivateWrites: confirmar}
		for _, it := range items {
			p.Items = append(p.Items, struct {
				Product string `json:"product"`
				Epoch   string `json:"epoch"`
			}{it[0], it[1]})
		}
		return p
	}
	if items, err := validarPeticionSoltar(peticion("ana", true, [2]string{"calendar", epoca}, [2]string{"drive", epoca}), "admin"); err != nil || len(items) != 2 {
		t.Fatalf("una petición buena: %v %v", items, err)
	}
	muchos := make([][2]string, 0, topeItemsSoltar+1)
	for range topeItemsSoltar + 1 {
		muchos = append(muchos, [2]string{"calendar", epoca})
	}
	casos := []struct {
		nombre string
		p      peticionSoltarRetenida
		status int
		code   string
	}{
		{"mail", peticion("ana", true, [2]string{"mail", epoca}), http.StatusBadRequest, "retained_source_mail"},
		{"mail entre otros", peticion("ana", true, [2]string{"calendar", epoca}, [2]string{"mail", epoca}), http.StatusBadRequest, "retained_source_mail"},
		{"desconocido", peticion("ana", true, [2]string{"rooms", epoca}), http.StatusBadRequest, "unknown_product"},
		{"repetido", peticion("ana", true, [2]string{"notes", epoca}, [2]string{"notes", epoca}), http.StatusBadRequest, "unknown_product"},
		{"sin confirmar", peticion("ana", false, [2]string{"notes", epoca}), http.StatusBadRequest, "discard_private_writes_required"},
		{"sin items", peticion("ana", true), http.StatusBadRequest, "invalid_items"},
		{"de más", peticion("ana", true, muchos...), http.StatusBadRequest, "invalid_items"},
		{"época", peticion("ana", true, [2]string{"notes", "ayer"}), http.StatusBadRequest, "invalid_epoch"},
		{"época vacía", peticion("ana", true, [2]string{"notes", uuid.Nil.String()}), http.StatusBadRequest, "invalid_epoch"},
		{"sin persona", peticion("", true, [2]string{"notes", epoca}), http.StatusBadRequest, "invalid_subject"},
		{"persona enorme", peticion(strings.Repeat("a", 1025), true, [2]string{"notes", epoca}), http.StatusBadRequest, "invalid_subject"},
		{"lo propio", peticion("admin", true, [2]string{"notes", epoca}), http.StatusForbidden, "own_retained_source"},
	}
	for _, c := range casos {
		_, err := validarPeticionSoltar(c.p, "admin")
		if err == nil || err.Status != c.status || err.Code != c.code {
			t.Errorf("%s: %+v; quiero %d %s", c.nombre, err, c.status, c.code)
		}
	}
}

// Un owner dado de baja conserva su membresía y su rol: soltarle algo desde la
// consola es, como cerrarle la cuenta, cosa de otro owner (adminMayManage).
// Soltar no se deshace, y restaurarlo después le devolvería las apps sin lo
// escrito en la bóveda.
//
// VISTO EN ROJO (2026-12-13): sin adminMayManage en sueltaDeConsola, un admin
// soltaba la organización de un owner cerrado y aún restaurable.
func TestUnAdminNoSueltaLoDeUnOwner(t *testing.T) {
	ahora := time.Now()
	ayer := ahora.Add(-24 * time.Hour)
	cerrado := func(rol domain.Role) store.SituacionDeDuena {
		return store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Miembro: true, Rol: rol, Estado: domain.StatusDeleted, CerradaEn: &ayer}
	}
	admin, owner := []string{"admin"}, []string{"owner"}
	casos := []struct {
		nombre string
		roles  []string
		sit    store.SituacionDeDuena
		status int
		code   string
	}{
		{"admin sobre owner cerrado", admin, cerrado(domain.RoleOwner), http.StatusForbidden, "retained_source_owner_only"},
		{"owner sobre owner cerrado", owner, cerrado(domain.RoleOwner), 0, ""},
		{"admin sobre admin cerrado", admin, cerrado(domain.RoleAdmin), 0, ""},
		{"admin sobre ex miembro", admin, store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive}, 0, ""},
		{"owner sobre miembro activo", owner, store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Miembro: true, Rol: domain.RoleMember, Estado: domain.StatusActive}, http.StatusConflict, "retained_source_not_releasable"},
	}
	for _, c := range casos {
		s, e := sueltaDeConsola("yo", c.roles, "otra", c.sit, ahora)
		switch {
		case c.status == 0 && (e != nil || !s.Permite(merge.ClaseOrganizacion)):
			t.Errorf("%s: %+v %+v; quiero poder soltar la organización", c.nombre, s, e)
		case c.status != 0 && (e == nil || e.Status != c.status || e.Code != c.code):
			t.Errorf("%s: %+v; quiero %d %s", c.nombre, e, c.status, c.code)
		}
	}
}

// Lo que ya se empezó a soltar se audita y se avisa aunque la petición se corte
// a mitad, y lo que no se empezó no se toca: sale «error» (no se soltó).
//
// VISTO EN ROJO (2026-12-13): anotando con el contexto de la petición (como el
// handler de antes, que auditaba después con r.Context()), la anotación de lo ya
// soltado llegaba cancelada; y sin mirar la petición antes de cada una, se
// soltaban también las que venían detrás del corte.
func TestLoSoltadoSeAnotaAunqueLaPeticionSeCorte(t *testing.T) {
	peticion, cortar := context.WithCancel(t.Context())
	firme := context.WithoutCancel(peticion)
	var empezadas []int
	var anotadas []error
	res := soltarEnFila(peticion, firme, []string{"calendar", "docs", "notes"},
		func(ctx context.Context, i int) resultadoSoltar {
			empezadas = append(empezadas, i)
			cortar() // la petición se corta mientras se suelta la primera
			return resultadoSoltar{Product: "calendar", Result: "released"}
		},
		func(ctx context.Context, _ resultadoSoltar) { anotadas = append(anotadas, ctx.Err()) })
	if len(empezadas) != 1 || len(anotadas) != 1 || anotadas[0] != nil {
		t.Fatalf("empezadas %v, anotadas %v; quiero solo la primera, anotada sin cancelar", empezadas, anotadas)
	}
	if res[0].Result != "released" || res[1] != (resultadoSoltar{Product: "docs", Result: "error"}) || res[2].Result != "error" {
		t.Fatalf("resultados %+v", res)
	}
	// Sin tiempo para una suelta más (su espera de cerrojo), no se empieza ninguna.
	justa, cancelar := context.WithTimeout(t.Context(), margenParaSoltar/2)
	defer cancelar()
	res = soltarEnFila(justa, context.WithoutCancel(justa), []string{"calendar"},
		func(context.Context, int) resultadoSoltar { t.Fatal("empezó sin tiempo"); return resultadoSoltar{} },
		func(context.Context, resultadoSoltar) {})
	if res[0].Result != "error" {
		t.Fatalf("sin tiempo: %+v", res)
	}
}

// El listado enseña como mucho el tope de personas, por orden de bytes (el mismo
// COLLATE "C" con el que lee cada base), y dice si hay más.
//
// VISTO EN ROJO (2026-12-13): sin cortar en el tope, salían las tres y more=false.
func TestElListadoTieneTope(t *testing.T) {
	porPersona := map[string][]filaRetenida{"bea": nil, "Zoe": nil, "ana": nil}
	orden, mas := primerasPersonas(porPersona, 2)
	if !slices.Equal(orden, []string{"Zoe", "ana"}) || !mas {
		t.Fatalf("orden %v, more %v; quiero [Zoe ana] y more", orden, mas)
	}
	if orden, mas := primerasPersonas(porPersona, 3); len(orden) != 3 || mas {
		t.Fatalf("justo el tope: %v %v", orden, mas)
	}
}

// En el listado, un miembro activo no sale; un owner dado de baja sale sin nada
// que marcar si quien mira no es owner; y con el interruptor apagado nada se
// puede marcar, aunque se liste para contar.
//
// VISTO EN ROJO (2026-12-13): sin mirar el interruptor en vistaDePersona,
// apagado salía calendar marcable.
func TestElListadoSoloOfreceLoQueSePuedeSoltar(t *testing.T) {
	fila := []filaRetenida{{f: merge.FuenteRetenida{Producto: "calendar", Clase: merge.ClaseOrganizacion}, conFuncion: true}}
	ahora := time.Now()
	ayer := ahora.Add(-24 * time.Hour)
	decidir := func(roles []string) func(store.SituacionDeDuena) (merge.Suelta, *httpx.Error) {
		return func(sit store.SituacionDeDuena) (merge.Suelta, *httpx.Error) {
			return sueltaDeConsola("yo", roles, "otra", sit, ahora)
		}
	}
	ex := store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive}
	ownerCerrado := store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Miembro: true, Rol: domain.RoleOwner, Estado: domain.StatusDeleted, CerradaEn: &ayer}
	activo := store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Miembro: true, Rol: domain.RoleMember, Estado: domain.StatusActive}
	marcable := func(p personaRetenidaVista) bool { return len(p.Sources) == 1 && p.Sources[0].Releasable }

	if p, ok := vistaDePersona("otra", ex, fila, decidir([]string{"admin"}), true); !ok || !marcable(p) {
		t.Fatalf("ex miembro, encendido: %+v %v", p, ok)
	}
	if p, ok := vistaDePersona("otra", ex, fila, decidir([]string{"admin"}), false); !ok || marcable(p) {
		t.Fatalf("ex miembro, apagado: %+v %v; quiero listado sin nada que marcar", p, ok)
	}
	if p, ok := vistaDePersona("otra", ownerCerrado, fila, decidir([]string{"admin"}), true); !ok || marcable(p) {
		t.Fatalf("owner cerrado visto por un admin: %+v %v", p, ok)
	}
	if p, ok := vistaDePersona("otra", ownerCerrado, fila, decidir([]string{"owner"}), true); !ok || !marcable(p) {
		t.Fatalf("owner cerrado visto por otro owner: %+v %v", p, ok)
	}
	if _, ok := vistaDePersona("otra", activo, fila, decidir([]string{"owner"}), true); ok {
		t.Fatal("un miembro activo sale en el listado")
	}
}

// El listado dice cuándo salió un ex miembro y hasta cuándo la suelta automática
// espera a que vuelva, para que quien suelta sepa que el «soltar» de aquí no
// espera; y sigue ofreciendo soltarlo. Sin fecha anotada, dice desde cuándo se
// anotan. Las demás situaciones no llevan salida.
//
// VISTO EN ROJO (2026-12-13): sin `Departure` en vistaDePersona, «quitado ayer»
// salía sin salida; y poniendo Before siempre, también lo llevaba quien tiene
// fecha.
func TestElListadoDiceCuandoSalio(t *testing.T) {
	fila := []filaRetenida{{f: merge.FuenteRetenida{Producto: "calendar", Clase: merge.ClaseOrganizacion}, conFuncion: true}}
	ahora := time.Now()
	ayer, hace90 := ahora.Add(-24*time.Hour), ahora.Add(-90*24*time.Hour)
	decidir := func(sit store.SituacionDeDuena) (merge.Suelta, *httpx.Error) {
		return sueltaDeConsola("yo", []string{"admin"}, "otra", sit, ahora)
	}
	ex := store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive, SalidasDesde: &hace90}

	conFecha := ex
	conFecha.SalidaEn = &ayer
	p, ok := vistaDePersona("otra", conFecha, fila, decidir, true)
	switch {
	case !ok || len(p.Sources) != 1 || !p.Sources[0].Releasable:
		t.Fatalf("quitado ayer: %+v %v; la consola no espera la gracia", p, ok)
	case p.Departure == nil || p.Departure.At == nil || !p.Departure.At.Equal(ayer) || p.Departure.Before != nil ||
		!p.Departure.GraceUntil.Equal(ayer.Add(merge.GraciaExMiembro)):
		t.Fatalf("quitado ayer: salida %+v", p.Departure)
	}

	p, _ = vistaDePersona("otra", ex, fila, decidir, true)
	if p.Departure == nil || p.Departure.At != nil || p.Departure.Before == nil || !p.Departure.Before.Equal(hace90) ||
		!p.Departure.GraceUntil.Equal(hace90.Add(merge.GraciaExMiembro)) {
		t.Fatalf("se fue antes de anotarse: salida %+v", p.Departure)
	}

	sinNada := store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusActive}
	if p, _ := vistaDePersona("otra", sinNada, fila, decidir, true); p.Departure != nil {
		t.Fatalf("sin saber nada de la salida: %+v", p.Departure)
	}
	cerrada := store.SituacionDeDuena{OrgExiste: true, CuentaExiste: true, Estado: domain.StatusDeleted, CerradaEn: &ayer, SalidaEn: &ayer}
	if p, _ := vistaDePersona("otra", cerrada, fila, decidir, true); p.Departure != nil {
		t.Fatalf("una cuenta cerrada no es un ex miembro: %+v", p.Departure)
	}
}
