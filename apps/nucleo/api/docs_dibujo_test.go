// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/office/ancla"
)

// TestElComentarioDeUnDibujoLlevaElAnclaDeLaWeb: la petición es la de `anclaDibujo`, a una
// forma o a un punto redondeado a una décima; el servicio la da por buena, y leída vuelve la
// misma.
func TestElComentarioDeUnDibujoLlevaElAnclaDeLaWeb(t *testing.T) {
	var visto []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		visto = append(visto, r.Method+" "+r.URL.Path+" "+string(cuerpo))
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"comment":{"id":"c2","body":"Sí"}}`)
	}))
	defer srv.Close()
	d, ctx := NewDocs(srv.URL, nil, nil), context.Background()
	anclas := []AnclaDibujo{AnclaDeForma("dib-1", "n1", "Rectángulo 1"), AnclaDePunto("dib-1", 320.26, 0)}
	for _, a := range anclas {
		if c, err := d.CreateDrawingComment(ctx, "d1", " Sube esto ", a); err != nil || c.ID != "c2" {
			t.Fatalf("%+v: %+v, %v", a, c, err)
		}
		crudo, _ := json.Marshal(a)
		if motivo := ancla.Validar(crudo); motivo != "" {
			t.Errorf("el servicio rechaza %s: %s", crudo, motivo)
		}
		if leida, ok := (DocComment{Anchor: crudo}).AnclaDibujo(); !ok || !reflect.DeepEqual(leida, a) {
			t.Errorf("%s se lee como %+v", crudo, leida)
		}
	}
	if quiero := []string{
		`POST /api/v1/documents/d1/comments {"anchor":{"dibujo":"dib-1","nodo":"n1","text":"Rectángulo 1"},"body":"Sube esto"}`,
		`POST /api/v1/documents/d1/comments {"anchor":{"dibujo":"dib-1","x":320.3,"y":0,"text":"320.3, 0"},"body":"Sube esto"}`,
	}; !slices.Equal(visto, quiero) {
		t.Errorf("peticiones:\n%q\nquiero:\n%q", visto, quiero)
	}
	for _, no := range []string{``, `null`, `{"mark":"a","text":"b"}`, `{"dibujo":7}`, `{"dibujo":"con espacio"}`, `{"hoja":"h","fila":"t1","col":"t2"}`} {
		if _, ok := (DocComment{Anchor: json.RawMessage(no)}).AnclaDibujo(); ok {
			t.Errorf("%q no es el ancla de un dibujo", no)
		}
	}
}
