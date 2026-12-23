// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hubhttp

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/services/hub/internal/config"
)

// La retirada del correo entra por la verja interna y llega al almacén con su
// organización, su persona y la fecha del evento.
func TestRetirarAvisosDeCorreoPorLaRutaInterna(t *testing.T) {
	st := &fakeStore{}
	h := newHandlers(nil, &fakeNotifier{}, st, nil, nil)
	h.cfg.InternalSecret = "s"
	mandar := func(secreto, cuerpo string) int {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/internal/notifications/mail-retired", strings.NewReader(cuerpo))
		req.Header.Set("Authorization", "Bearer "+secreto)
		h.internalAuth(http.HandlerFunc(h.RetirarAvisosDeCorreo)).ServeHTTP(rec, req)
		return rec.Code
	}
	bueno := `{"tenant":"acme","subject":"ana","at":"2026-12-22T09:30:00Z"}`

	if c := mandar("otro", bueno); c != http.StatusUnauthorized || st.retirado != "" {
		t.Fatalf("con otro secreto: HTTP %d, retirado %q", c, st.retirado)
	}
	if c := mandar("s", bueno); c != http.StatusNoContent || st.retirado != "acme ana 2026-12-22T09:30:00Z" {
		t.Fatalf("HTTP %d, retirado %q", c, st.retirado)
	}
	// Sin fecha no se adivina una: `now()` se llevaría los avisos de un correo posterior.
	for _, cuerpo := range []string{
		`{"tenant":"acme","subject":"ana"}`,
		`{"tenant":"acme","subject":" ","at":"2026-12-22T09:30:00Z"}`,
		`{"subject":"ana","at":"2026-12-22T09:30:00Z"}`,
	} {
		st.retirado = ""
		if c := mandar("s", cuerpo); c != http.StatusBadRequest || st.retirado != "" {
			t.Errorf("%s: HTTP %d, retirado %q; quiero 400 sin borrar", cuerpo, c, st.retirado)
		}
	}
	st.markErr = errors.New("base caída")
	if c := mandar("s", bueno); c < 500 {
		t.Errorf("con la base caída: HTTP %d, quiero un error que se reintente", c)
	}
}

// La ruta está en el enrutador del servicio, y solo con el secreto interno configurado:
// sin ella, Mail reintentaría un 404 sin fin.
func TestLaRutaDeCorreoRetiradoEstaMontada(t *testing.T) {
	for secreto, quiero := range map[string]int{"s": http.StatusUnauthorized, "": http.StatusNotFound} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/internal/notifications/mail-retired", strings.NewReader(`{}`))
		NewRouter(Deps{Cfg: config.Config{InternalSecret: secreto}}).ServeHTTP(rec, req)
		if rec.Code != quiero {
			t.Errorf("secreto %q: HTTP %d, quiero %d", secreto, rec.Code, quiero)
		}
	}
}
