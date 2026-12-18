// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package jmap

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/auditlog"
	"git.sytue.eu/sytue/one/platform/pkg/httpx"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// Cada regla de la traza casa con una ruta que existe: una ruta renombrada
// dejaría de anotarse en silencio.
func TestReglasDeTrazaExisten(t *testing.T) {
	a := newAPI(&fakeStore{}, nil, nil)
	r := chi.NewRouter()
	a.Mount(r, nil)
	if faltan := auditlog.ReglasSinRuta(r, ReglasDeTraza); len(faltan) > 0 {
		t.Fatalf("reglas de la traza sin ruta: %+v", faltan)
	}
}

// Lo que se lee por el lote JMAP deja traza como lo que se lee por la REST: cada
// correo entregado, con de quién era el buzón si no era el propio, una vez al día
// por equipo. Un id que no se entrega (ajeno sin permiso) no consta.
func TestElEmailGetDelLoteDejaTraza(t *testing.T) {
	propia := domain.Account{ID: uuid.New()}
	mio := domain.Message{ID: uuid.New(), AccountID: propia.ID}
	delegado := domain.Message{ID: uuid.New(), AccountID: uuid.New()}
	st := &fakeStore{bySubject: propia, acc: propia, getMsgsRet: []domain.Message{mio, delegado}, granteePerm: domain.PermRead}
	a := newAPI(st, nil, nil)
	reg, traza := auditlog.RegistroDePrueba()
	r := httpx.NewRouter(httpx.RouterOptions{Traza: reg.Middleware(ReglasDeTraza...)})
	r.Post("/jmap", a.handleJMAP)
	lote := `{"methodCalls":[["Email/get",{"ids":["` + mio.ID.String() + `","` + delegado.ID.String() + `"]},"c0"]]}`
	for range 2 {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req(http.MethodPost, "/jmap", lote, true, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /jmap: %d %s", rec.Code, rec.Body)
		}
	}
	evs := traza()
	got := make([]string, 0, len(evs))
	for _, e := range evs {
		got = append(got, e.Accion+"|"+e.Objetivo+"|"+e.Detalle["via"].(string)+"|"+stringDe(e.Detalle["account"]))
	}
	quiero := []string{
		"acceso.mail.message.get|" + mio.ID.String() + "|jmap|",
		"acceso.mail.message.get|" + delegado.ID.String() + "|jmap|" + delegado.AccountID.String(),
	}
	if strings.Join(got, "\n") != strings.Join(quiero, "\n") {
		t.Fatalf("traza del lote:\n%s\nquiero:\n%s", strings.Join(got, "\n"), strings.Join(quiero, "\n"))
	}
}

func stringDe(v any) string {
	s, _ := v.(string)
	return s
}
