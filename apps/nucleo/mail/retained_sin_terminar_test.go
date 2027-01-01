// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// sinTerminarDelServidor contesta como services/mail (PrivateStorageUnfinishedOutbound)
// con la fuente del fixture: las filas 'outbound' y cuáles no estaban terminadas.
func (f *importFixture) sinTerminarDelServidor() model.EnviosSinTerminar {
	lista := model.EnviosSinTerminar{Epoch: f.source.state.Epoch, IDs: []string{}}
	for _, row := range f.source.rows {
		if row.Kind != "outbound" {
			continue
		}
		lista.Total++
		var envio struct {
			State string `json:"state"`
		}
		_ = json.Unmarshal(f.source.bodies[storage.LegacySourceCursor{Kind: row.Kind, ID: row.ID}], &envio)
		if !model.EnvioTerminado(envio.State) {
			lista.IDs = append(lista.IDs, row.ID)
		}
	}
	return lista
}

// setupHistorialDeEnvios es una cuenta con dos envíos sin terminar ("held", retenido y
// sin intentar, y "aplazado") y cuatro que el servidor ya había terminado.
func setupHistorialDeEnvios(t testing.TB) *importFixture {
	t.Helper()
	zero, one := 0, 1
	f := setupImport(t)
	release := time.Now().UTC().Add(-time.Hour)
	raw := revisionMIME(t, "Retained original with exact Message-ID")
	f.cuentaDeEnvios()
	f.ponerEnvio("held", "queued", "scheduled", &zero, release, raw)
	f.ponerEnvio("aplazado", "deferred", "", &one, release, raw)
	f.ponerEnvio("enviado1", "sent", "", &one, release, raw)
	f.ponerEnvio("enviado2", "sent", "", &one, release, raw)
	f.ponerEnvio("rebotado", "bounced", "", &one, release, raw)
	f.ponerEnvio("cancelado", "cancelled", "scheduled", &zero, release, raw)
	f.importarFuente(t)
	return f
}

// metadatosLeidos cuenta, por id de envío, las lecturas de sus metadatos en la bóveda.
func metadatosLeidos(f *importFixture, ids ...string) map[string]*atomic.Int32 {
	porObjeto := map[string]*atomic.Int32{}
	out := map[string]*atomic.Int32{}
	for _, id := range ids {
		typ, archivo := sourceArchive(storage.StreamSourceRow{Kind: "outbound", ID: id})
		contador := &atomic.Int32{}
		porObjeto[objectID(typ, archivo)] = contador
		out[id] = contador
	}
	f.crypto.alLeer = func(l lecturaFixture) error {
		if contador, ok := porObjeto[l.Objeto]; ok && (l.Fichero || l.Rol == "content") {
			contador.Add(1)
		}
		return nil
	}
	return out
}

func idsDeRetenidos(values []RetainedOutbound) []string {
	ids := make([]string, 0, len(values))
	for _, v := range values {
		ids = append(ids, v.Source.ID+"/"+v.Situacion)
	}
	return ids
}

// Un envío que se fue con su mensaje no estorba: ni cuando services/mail dice qué no estaba
// terminado ni cuando no contesta y se mira todo.
func TestRetenidosConUnEnvioEliminado(t *testing.T) {
	t.Parallel()
	for _, contesta := range []bool{true, false} {
		f := setupHistorialDeEnvios(t)
		f.repo.cfg.EnviosSinTerminar = func(context.Context) (model.EnviosSinTerminar, error) {
			if !contesta {
				return model.EnviosSinTerminar{}, api.ErrPrivateMailOperation
			}
			return f.sinTerminarDelServidor(), nil
		}
		for _, tipo := range []string{"outbound", "mime_outbound"} {
			typ, archivo := sourceArchive(storage.StreamSourceRow{Kind: tipo, ID: "enviado1"})
			f.crypto.eliminar(t, typ, archivo)
		}
		values, err := f.repo.RetainedOutbounds(t.Context())
		if got := idsDeRetenidos(values); err != nil || !slices.Equal(got, []string{"aplazado/" + RetenidoNoLlego, "held/" + RetenidoEnviar}) {
			t.Errorf("services/mail contesta: %v: %v %v", contesta, got, err)
		}
	}
}

// Con services/mail diciendo qué no estaba terminado, «Del servidor, sin enviar» lee de
// la bóveda solo los metadatos de eso: en la web, con su índice borrado en cada sesión,
// una cuenta con miles de envíos leía todos cada vez. La lista es la misma que leyendo
// todos.
//
// VISTO EN ROJO (2026-12-13), sin llamar a soloSinTerminar: «se leyeron los metadatos de
// enviado1 (1 veces), que el servidor ya había terminado».
func TestRetenidosSoloLeenLoQueElServidorNoTermino(t *testing.T) {
	t.Parallel()
	f := setupHistorialDeEnvios(t)
	var preguntas atomic.Int32
	f.repo.cfg.EnviosSinTerminar = func(context.Context) (model.EnviosSinTerminar, error) {
		preguntas.Add(1)
		return f.sinTerminarDelServidor(), nil
	}
	terminados := []string{"enviado1", "enviado2", "rebotado", "cancelado"}
	leidos := metadatosLeidos(f, append(slices.Clone(terminados), "held", "aplazado")...)
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	conPista := idsDeRetenidos(values)
	if !slices.Equal(conPista, []string{"aplazado/" + RetenidoNoLlego, "held/" + RetenidoEnviar}) {
		t.Fatal("lista", conPista)
	}
	for _, id := range terminados {
		if n := leidos[id].Load(); n != 0 {
			t.Fatalf("se leyeron los metadatos de %s (%d veces), que el servidor ya había terminado", id, n)
		}
	}
	if leidos["held"].Load() == 0 || leidos["aplazado"].Load() == 0 || preguntas.Load() != 1 {
		t.Fatal("no se leyó lo que se enseña, o no se preguntó una vez", leidos["held"].Load(), leidos["aplazado"].Load(), preguntas.Load())
	}
	// Sin la pista, y sin el índice que dejó la primera, sale lo mismo.
	if err := f.repo.cfg.Journal.Delete(f.repo.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID); err != nil {
		t.Fatal(err)
	}
	f.repo.cfg.EnviosSinTerminar = nil
	values, err = f.repo.RetainedOutbounds(t.Context())
	if err != nil || !slices.Equal(idsDeRetenidos(values), conPista) {
		t.Fatal("leyendo todos sale otra lista", idsDeRetenidos(values), err)
	}
}

// Lo que el servidor contesta es una pista: si no cuadra con la captura de este recibo,
// se leen todos, como contra un services/mail anterior. Nunca se calla un envío sin
// terminar por una respuesta que no es de aquí. Y lo que se enseña es lo que dice la
// bóveda: un envío terminado que el servidor diese por pendiente no aparece.
//
// VISTO EN ROJO (2026-12-13), sin comparar el total con el recibo: «otro total: lista
// [held/enviar], se esperaba también aplazado»; y saltándose los ids que el recibo no
// tiene: «un id que el recibo no tiene: lista [held/enviar], se esperaba también
// aplazado».
func TestRetenidosConUnaRespuestaQueNoCuadraLeenTodos(t *testing.T) {
	t.Parallel()
	const otraEpoca = "87654321-1234-1234-1234-123456789abc"
	for nombre, contestar := range map[string]func(model.EnviosSinTerminar) (model.EnviosSinTerminar, error){
		"un services/mail anterior (404)": func(model.EnviosSinTerminar) (model.EnviosSinTerminar, error) {
			return model.EnviosSinTerminar{}, &api.Error{Status: http.StatusNotFound}
		},
		"otra época": func(l model.EnviosSinTerminar) (model.EnviosSinTerminar, error) {
			l.Epoch, l.IDs = otraEpoca, []string{"held"}
			return l, nil
		},
		"otro total": func(l model.EnviosSinTerminar) (model.EnviosSinTerminar, error) {
			l.Total, l.IDs = 99, []string{"held"}
			return l, nil
		},
		"un id que el recibo no tiene": func(l model.EnviosSinTerminar) (model.EnviosSinTerminar, error) {
			l.IDs = []string{"held", "otro"}
			return l, nil
		},
		"desordenada": func(l model.EnviosSinTerminar) (model.EnviosSinTerminar, error) {
			l.IDs = []string{"held", "aplazado"}
			return l, nil
		},
		"da por pendiente uno terminado": func(l model.EnviosSinTerminar) (model.EnviosSinTerminar, error) {
			l.IDs = []string{"aplazado", "enviado1", "held"}
			return l, nil
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			f := setupHistorialDeEnvios(t)
			f.repo.cfg.EnviosSinTerminar = func(context.Context) (model.EnviosSinTerminar, error) {
				return contestar(f.sinTerminarDelServidor())
			}
			values, err := f.repo.RetainedOutbounds(t.Context())
			if got := idsDeRetenidos(values); err != nil || !slices.Equal(got, []string{"aplazado/" + RetenidoNoLlego, "held/" + RetenidoEnviar}) {
				t.Fatalf("%s: lista %v, se esperaba también aplazado (%v)", nombre, got, err)
			}
		})
	}
}
