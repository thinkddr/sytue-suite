// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"git.sytue.eu/sytue/one/services/docs/internal/domain"
)

// El autor de un comentario sale con su nombre del directorio, no con el principio de
// su `sub` (medido en producción: «52135c44»). Lo resuelve el servicio con la sesión de
// quien lee, así que la web y Fyne lo reciben igual. Quien no se resuelve, sin nombre.
func TestLosComentariosLlevanElNombreDelAutor(t *testing.T) {
	pedidos := 0
	id := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos++
		var q struct {
			UserID string `json:"user_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&q)
		if r.URL.Path != "/api/v1/directory:resolve" || r.Header.Get("Authorization") != "Bearer tk" || q.UserID != "52135c44-ana" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"user_id":"52135c44-ana","email":"ana@acme.test","name":"Ana Pérez"}`))
	}))
	defer id.Close()
	h := newHandler(&fakeStore{doc: ownedDoc(), comments: []domain.Comment{
		{ID: "c1", AuthorSub: "52135c44-ana"}, {ID: "c2", AuthorSub: "52135c44-ana"}, {ID: "c3", AuthorSub: "de-fuera"},
	}})
	h.idBaseURL = id.URL

	rq := req(t, "GET", "/v1/documents/d1/comments", ownerClaims(), map[string]string{"id": "d1"}, "")
	rq.Header.Set("Authorization", "Bearer tk")
	rec := httptest.NewRecorder()
	h.listComments(rec, rq)
	var out struct {
		Comments []domain.Comment `json:"comments"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil || len(out.Comments) != 3 {
		t.Fatalf("listado: %d %v", rec.Code, err)
	}
	if out.Comments[0].AuthorName != "Ana Pérez" || out.Comments[1].AuthorName != "Ana Pérez" || out.Comments[2].AuthorName != "" {
		t.Errorf("nombres: %q %q %q", out.Comments[0].AuthorName, out.Comments[1].AuthorName, out.Comments[2].AuthorName)
	}
	if pedidos != 2 {
		t.Errorf("%d peticiones al directorio; una por autor distinto son 2", pedidos)
	}
}

// Los comentarios de un fichero importado los guarda quien importa, raíces antes que
// respuestas, y el servicio dice cuáles con ancla quedaron guardados (el cliente quita del
// HTML los marks de los demás).
func TestImportarComentariosGuardaRaicesYRespuestasYDiceLosAnclados(t *testing.T) {
	h := newHandler(&fakeStore{doc: ownedDoc()})
	cuerpo := `{"comments":[
		{"id":"bb","parent_id":"aa","text":"Marta, 2026-09-30: Hecho","resolved":true},
		{"id":"aa","text":"Lucía, 2026-09-30: Revisar","quote":"1200","anchored":true},
		{"id":"cc","text":"Ana: suelto","anchored":false},
		{"id":"<x>","text":"mal id","anchored":true},
		{"id":"dd","parent_id":"nadie","text":"huérfana"}]}`
	rq := req(t, "POST", "/v1/documents/d1/comments/import", ownerClaims(), map[string]string{"id": "d1"}, cuerpo)
	rec := httptest.NewRecorder()
	h.importComments(rec, rq)
	var out struct {
		Saved    int      `json:"saved"`
		Anchored []string `json:"anchored"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("respuesta: %d %v", rec.Code, err)
	}
	if out.Saved != 3 || len(out.Anchored) != 1 || out.Anchored[0] != "aa" {
		t.Errorf("guardados %d, anclados %v; quería 3 y [aa]", out.Saved, out.Anchored)
	}
}

// anclasStore apunta el ancla de cada comentario que se guarda.
type anclasStore struct {
	*fakeStore
	anclas []string
}

func (s *anclasStore) CreateComment(ctx context.Context, p domain.CreateCommentParams) (*domain.Comment, error) {
	s.anclas = append(s.anclas, string(p.Anchor))
	return s.fakeStore.CreateComment(ctx, p)
}

// Un comentario de una celda de un .xlsx/.ods se guarda anclado a su celda con la identidad de
// su fila y de su columna (`{hoja, fila, col, text}`), la que sigue a la celda si se insertan
// filas. Un ancla de celda con una fila que no es un id se queda en el texto citado. Y el de una
// diapositiva traída de otra presentación, a ella.
func TestImportarComentariosDeCeldasLosAnclaASuCelda(t *testing.T) {
	fs := &anclasStore{fakeStore: &fakeStore{doc: ownedDoc()}}
	h := newHandler(fs.fakeStore)
	h.store = fs
	cuerpo := `{"comments":[
		{"id":"aa","text":"Ana: ¿Cifra?","quote":"B4","cell":{"hoja":"h:Ventas","fila":"t3","col":"t1","text":"B4"}},
		{"id":"bb","parent_id":"aa","text":"Bea: Sí","quote":"B4"},
		{"id":"cc","text":"mala","quote":"C1","cell":{"hoja":"h:Ventas","fila":"<script>","col":"t2","text":"C1"}},
		{"id":"dd","text":"Ana: Más grande","quote":"Diapositiva 3","slide":"s3"}]}`
	rq := req(t, "POST", "/v1/documents/d1/comments/import", ownerClaims(), map[string]string{"id": "d1"}, cuerpo)
	rec := httptest.NewRecorder()
	h.importComments(rec, rq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("respuesta: %d %s", rec.Code, rec.Body)
	}
	quiero := []string{`{"col":"t1","fila":"t3","hoja":"h:Ventas","text":"B4"}`, `{"text":"C1"}`, `{"slide":"s3","text":"Diapositiva 3"}`, `{"text":"B4"}`}
	if len(fs.anclas) != 4 {
		t.Fatalf("anclas = %v", fs.anclas)
	}
	for i, w := range quiero {
		if fs.anclas[i] != w {
			t.Errorf("ancla %d = %s, quiero %s", i, fs.anclas[i], w)
		}
	}
}
