// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/recoverywrap"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqc"
	"git.sytue.eu/sytue/one/services/drive/internal/domain"
	"git.sytue.eu/sytue/one/services/drive/internal/store"
)

// mailDePrueba contesta `estado` y `cuerpo`, y apunta por quién se le preguntó.
func mailDePrueba(t *testing.T, estado int, cuerpo string) (*RetencionesDeMail, *[]string) {
	t.Helper()
	var preguntas []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Tenant, Subject string }
		if r.Method != http.MethodPost || r.URL.Path != "/internal/legal-hold" || r.Header.Get("Authorization") != "Bearer secreto" ||
			json.NewDecoder(r.Body).Decode(&req) != nil {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		preguntas = append(preguntas, req.Tenant+"/"+req.Subject)
		w.WriteHeader(estado)
		_, _ = io.WriteString(w, cuerpo)
	}))
	t.Cleanup(srv.Close)
	return NuevasRetencionesDeMail(srv.URL+"/", "secreto"), &preguntas
}

func envoltorioDePrueba(t *testing.T, product string) recoverywrap.PQVaultWrapper {
	t.Helper()
	auk, err := recoverywrap.NewUnlockKey()
	if err != nil {
		t.Fatal(err)
	}
	id, err := pqc.GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}
	w, err := recoverywrap.WrapPQVault(auk, "acme", product, "alice", recoverywrap.PQVaultSecret{
		V: recoverywrap.PQVaultVersion, Profile: id.Profile(), Identity: id.String(),
		OwnerKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
	})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// Las tres formas de borrar de la bóveda del correo —/erase, un trozo y vaciarla— miran
// también las retenciones puestas solo en Mail, y sin respuesta de Mail no borran. Lo de
// los demás productos no pregunta a Mail.
//
// VISTO EN ROJO (2026-12-22), quitando la pregunta de cada una: «erase con una retención
// en Mail: <nil> (llegó=true)», lo mismo con «trozo», y con «vaciar».
func TestBorrarDelCorreoMiraLasRetencionesDeMail(t *testing.T) {
	ctx := store.WithOwner(tenantCtx(t), "alice")
	formas := map[string]func(*testing.T, *Service, string) (bool, error){
		"erase": func(_ *testing.T, s *Service, product string) (bool, error) {
			st := s.pqVault.(*fakePQVaultStore)
			_, err := s.ErasePQVault(ctx, product, PQVaultErase{VaultID: bovedaDePrueba})
			return st.borrado != nil, err
		},
		"trozo": func(_ *testing.T, s *Service, product string) (bool, error) {
			err := s.DeleteCipherBlob(ctx, product, letras(1))
			return s.cipher.(*memoryCipherBlobs).tombstone, err
		},
		"vaciar": func(t *testing.T, s *Service, product string) (bool, error) {
			_, err := s.PutPQVaultKey(ctx, product, envoltorioDePrueba(t, product), true, &PQVaultExpect{VaultID: bovedaDePrueba, Version: 3})
			return s.pqVault.(*fakePQVaultStore).reset != nil, err
		},
	}
	for forma, borrar := range formas {
		for _, tc := range []struct {
			nombre  string
			product string
			mail    func(*testing.T) (*RetencionesDeMail, *[]string)
			quiero  error
		}{
			{"nada retenido", "mail", func(t *testing.T) (*RetencionesDeMail, *[]string) { return mailDePrueba(t, 200, `{"held":false}`) }, nil},
			{"una retención en Mail", "mail", func(t *testing.T) (*RetencionesDeMail, *[]string) { return mailDePrueba(t, 200, `{"held":true}`) }, domain.ErrLegalHold},
			{"Mail caído", "mail", func(t *testing.T) (*RetencionesDeMail, *[]string) { return mailDePrueba(t, 503, ``) }, domain.ErrRetencionDesconocida},
			{"una respuesta a medias", "mail", func(t *testing.T) (*RetencionesDeMail, *[]string) { return mailDePrueba(t, 200, `{}`) }, domain.ErrRetencionDesconocida},
			{"Mail sin configurar", "mail", func(*testing.T) (*RetencionesDeMail, *[]string) { return NuevasRetencionesDeMail("", "secreto"), nil }, domain.ErrRetencionDesconocida},
			{"otro producto", "drive", func(t *testing.T) (*RetencionesDeMail, *[]string) { return mailDePrueba(t, 200, `{"held":true}`) }, nil},
		} {
			mail, preguntas := tc.mail(t)
			s := &Service{
				store: &fakeStore{}, pqVault: &fakePQVaultStore{state: store.PQVaultState{VaultID: bovedaDePrueba}},
				cipher: &memoryCipherBlobs{blob: domain.CipherBlob{StorageKey: "k"}}, blobs: &fakeBlobs{}, mail: mail,
			}
			llego, err := borrar(t, s, tc.product)
			if !errors.Is(err, tc.quiero) || llego != (tc.quiero == nil) {
				t.Errorf("%s con %s: %v (llegó=%v); quiero %v", forma, tc.nombre, err, llego, tc.quiero)
			}
			if preguntas != nil && len(*preguntas) > 0 && (tc.product != "mail" || !slices.Equal(*preguntas, []string{"acme/alice"})) {
				t.Errorf("%s con %s: se preguntó %v", forma, tc.nombre, *preguntas)
			}
		}
	}
}

// Vaciar la bóveda del correo se niega también con una retención de este servicio: desde
// que Mail retira su copia, es el único correo que queda. Una bóveda que aún no existe no
// borra nada, así que no pregunta a nadie.
//
// VISTO EN ROJO (2026-12-22), sin mirar s.store.SujetoRetenido en vaciable: «retenida
// aquí: <nil>».
func TestVaciarElCorreoConUnaRetencionDeAqui(t *testing.T) {
	ctx := store.WithOwner(tenantCtx(t), "alice")
	mail, preguntas := mailDePrueba(t, 200, `{"held":false}`)
	st := &fakePQVaultStore{state: store.PQVaultState{VaultID: bovedaDePrueba}}
	s := &Service{store: &fakeStore{retenido: true}, pqVault: st, mail: mail}
	w := envoltorioDePrueba(t, "mail")
	if _, err := s.PutPQVaultKey(ctx, "mail", w, true, &PQVaultExpect{Unchecked: true}); !errors.Is(err, domain.ErrLegalHold) || st.reset != nil {
		t.Fatalf("retenida aquí: %v", err)
	}
	st.state = store.PQVaultState{}
	if _, err := s.PutPQVaultKey(ctx, "mail", w, true, &PQVaultExpect{}); err != nil || len(*preguntas) != 0 {
		t.Fatalf("una bóveda que no existe: %v %v", err, *preguntas)
	}
}

// El barrido de los trozos marcados tampoco se lleva los del correo de alguien a quien
// Mail ha puesto una retención después, y pregunta una vez por persona.
//
// VISTO EN ROJO (2026-12-22), sin la pregunta del barrido: «borradas=[acme/m1 acme/m2
// acme/d1]».
func TestElBarridoEsperaALaRetencionDeMail(t *testing.T) {
	trozo := func(product, clave string) store.CifradoBorrado {
		return store.CifradoBorrado{Organizacion: "acme", Blob: domain.CipherBlob{Product: product, OwnerSub: "alice", StorageKey: clave}}
	}
	mail, preguntas := mailDePrueba(t, 200, `{"held":true}`)
	almacen := &almacenDeTrozos{fakeBlobs: &fakeBlobs{}}
	cipher := &trozosMarcados{pendientes: []store.CifradoBorrado{trozo("mail", "m1"), trozo("mail", "m2"), trozo("drive", "d1")}}
	s := svcWithRetention(&fakeStore{}, almacen, 0)
	s.cipher, s.mail = cipher, mail
	if _, err := s.PurgeExpiredTrash(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(almacen.borradas, []string{"acme/d1"}) || cipher.resultado != (store.ResultadoDeCifrados{Borrados: 1, Esperando: 2}) {
		t.Fatalf("borradas=%v resultado=%+v", almacen.borradas, cipher.resultado)
	}
	if !slices.Equal(*preguntas, []string{"acme/alice"}) {
		t.Fatalf("se preguntó %v", *preguntas)
	}
}

// Lo que se le contesta a Mail es de la bóveda del correo de esa persona, y de ninguna
// otra. Una marca de copia caducada no es una copia.
func TestEstadoParaMail(t *testing.T) {
	scope := storage.Scope{Tenant: "acme", Subject: "alice", Product: "mail"}
	ctx := store.WithOwner(tenantCtx(t), "alice")
	st := &fakePQVaultStore{state: store.PQVaultState{VaultID: bovedaDePrueba, Copy: &store.PQVaultCopy{ID: "x", ExpiresAt: time.Now(), Active: true}}}
	s := &Service{store: &fakeStore{retenido: true}, pqVault: st}
	if v, err := s.EstadoParaMail(ctx, scope); err != nil || v != (EstadoParaMail{VaultID: bovedaDePrueba, Copying: true, Held: true}) {
		t.Fatalf("%+v %v", v, err)
	}
	st.state.Copy.Active = false
	s.store = &fakeStore{}
	if v, err := s.EstadoParaMail(ctx, scope); err != nil || v != (EstadoParaMail{VaultID: bovedaDePrueba}) {
		t.Fatalf("%+v %v", v, err)
	}
	otro := scope
	otro.Product = "drive"
	if _, err := s.EstadoParaMail(ctx, otro); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("de otro producto: %v", err)
	}
	if _, err := s.EstadoParaMail(store.WithOwner(ctx, "bob"), scope); !errors.Is(err, domain.ErrPermission) {
		t.Fatalf("de otra persona: %v", err)
	}
}
