// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	officemodel "git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los casos son los de `fusionar3` en editor/state/fusion.test.ts de la web.
func TestConLoAjeno(t *testing.T) {
	for _, c := range []struct{ que, base, mio, suyo, quiero string }{
		{
			"celdas distintas de la misma hoja",
			`{"sheets":[{"name":"H","cells":{"A1":"1"}}]}`,
			`{"sheets":[{"name":"H","cells":{"A1":"1","B2":"mío"}}]}`,
			`{"sheets":[{"name":"H","cells":{"A1":"suyo"}}]}`,
			`{"sheets":[{"name":"H","cells":{"A1":"suyo","B2":"mío"}}]}`,
		},
		{
			"la misma celda: gana lo propio",
			`{"sheets":[{"name":"H","cells":{"A1":"1"}}]}`,
			`{"sheets":[{"name":"H","cells":{"A1":"mío"}}]}`,
			`{"sheets":[{"name":"H","cells":{"A1":"suyo"}}]}`,
			`{"sheets":[{"name":"H","cells":{"A1":"mío"}}]}`,
		},
		{
			"el primer estilo, creado a la vez en los dos lados",
			`{"sheets":[{"name":"H"}]}`,
			`{"sheets":[{"name":"H","styles":{"A1":{"fill":"#f00"}}}]}`,
			`{"sheets":[{"name":"H","styles":{"B1":{"u":true}}}]}`,
			`{"sheets":[{"name":"H","styles":{"A1":{"fill":"#f00"},"B1":{"u":true}}}]}`,
		},
		{
			"el otro sube una diapositiva; yo edito una y añado otra al final",
			`{"slides":[{"id":"s1","boxes":[{"id":"b1","html":"a"}]},{"id":"s2","boxes":[{"id":"b2","html":"b"}]}]}`,
			`{"slides":[{"id":"s1","boxes":[{"id":"b1","html":"A"}]},{"id":"s2","boxes":[{"id":"b2","html":"b"}]},{"id":"s3","boxes":[]}]}`,
			`{"slides":[{"id":"s2","boxes":[{"id":"b2","html":"B"}]},{"id":"s1","boxes":[{"id":"b1","html":"a"}]}]}`,
			`{"slides":[{"id":"s2","boxes":[{"id":"b2","html":"B"}]},{"id":"s1","boxes":[{"id":"b1","html":"A"}]},{"id":"s3","boxes":[]}]}`,
		},
		{
			"yo reordeno; el otro añade una y edita otra",
			`{"slides":[{"id":"s1"},{"id":"s2"},{"id":"s3"}]}`,
			`{"slides":[{"id":"s3"},{"id":"s1"},{"id":"s2"}]}`,
			`{"slides":[{"id":"s1"},{"id":"s2","notes":"suya"},{"id":"s3"},{"id":"s4"}]}`,
			`{"slides":[{"id":"s3"},{"id":"s1"},{"id":"s2","notes":"suya"},{"id":"s4"}]}`,
		},
		{
			"borrar frente a editar: gana lo propio, que es borrar",
			`{"slides":[{"id":"s1"},{"id":"s2","notes":"x"}]}`,
			`{"slides":[{"id":"s1"}]}`,
			`{"slides":[{"id":"s1"},{"id":"s2","notes":"y"}]}`,
			`{"slides":[{"id":"s1"}]}`,
		},
		{
			"una lista sin identidad es atómica, y un null no es una clave ausente",
			`{"v":[{"r":"A1"}],"n":1}`,
			`{"v":[{"r":"A2"}],"n":null}`,
			`{"v":[{"r":"A3"}],"n":1}`,
			`{"v":[{"r":"A2"}],"n":null}`,
		},
	} {
		t.Run(c.que, func(t *testing.T) {
			got, err := conLoAjeno(c.base, c.mio, c.suyo)
			if err != nil {
				t.Fatal(err)
			}
			if !mismoJSON(t, []byte(got), []byte(c.quiero)) {
				t.Errorf("sale   %s\nquiero %s", got, c.quiero)
			}
		})
	}

	// Sin nada ajeno sale lo propio letra a letra, aunque el servicio ordene las claves.
	mio := `{"slides":[{"id":"s1","notes":"<b>"}]}`
	if got, err := conLoAjeno(`{"b":1,"a":2}`, mio, `{"a":2,"b":1}`); err != nil || got != mio {
		t.Errorf("sin nada ajeno sale %s (%v)", got, err)
	}
	// Y lo fundido no escapa el HTML, que inflaría el cuerpo contra su tope.
	if got, err := conLoAjeno(`{}`, mio, `{"theme":"x"}`); err != nil || !strings.Contains(got, "<b>") {
		t.Errorf("lo fundido escapa el HTML: %s (%v)", got, err)
	}
	if _, err := conLoAjeno(`{}`, mio, `no es JSON`); err == nil {
		t.Error("con un registro ilegible hay que decir conflicto, no escribir encima")
	}
}

// docsConParches es un Docs que entiende parches y los funde con el registro que tiene,
// como el servicio, y que también acepta el registro entero.
type docsConParches struct {
	t       *testing.T
	clave   string
	valor   string
	dot     DocDot
	lamport uint64
	seq     int64
	enteros int
}

func (f *docsConParches) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_ = json.NewEncoder(w).Encode(map[string]any{"seq": f.seq, "state": map[string]any{
			"seq": f.seq, "lamport": f.lamport, "elements": nil,
			"registers": map[string]any{f.clave: map[string]any{"value": f.valor, "dot": f.dot, "lamport": f.lamport}},
		}})
		return
	}
	var in struct {
		Ops []struct {
			Kind    string               `json:"kind"`
			OpID    string               `json:"op_id"`
			Value   string               `json:"value"`
			Cambios []officemodel.Cambio `json:"cambios"`
			Dot     DocDot               `json:"dot"`
			Lamport uint64               `json:"lamport"`
		} `json:"ops"`
	}
	b, _ := io.ReadAll(r.Body)
	if err := json.Unmarshal(b, &in); err != nil || len(in.Ops) != 1 {
		f.t.Errorf("cuerpo ilegible: %s", b)
		return
	}
	op := in.Ops[0]
	f.seq++
	if op.Kind != "patch" {
		f.enteros++
		f.valor, f.dot, f.lamport = op.Value, op.Dot, op.Lamport
		_ = json.NewEncoder(w).Encode(map[string]any{"seq": f.seq, "ops": nil})
		return
	}
	fundido, err := officemodel.AplicarCambios(f.valor, op.Cambios)
	if err != nil {
		f.t.Error(err)
	}
	f.lamport++
	f.valor, f.dot = fundido, DocDot{Actor: "patch:" + op.OpID, Counter: 1}
	_ = json.NewEncoder(w).Encode(map[string]any{"seq": f.seq, "ops": []any{map[string]any{"seq": f.seq, "op": map[string]any{
		"op_id": op.OpID, "value": f.valor, "dot": f.dot, "lamport": f.lamport,
	}}}})
}

// Otra persona escribe, esta sesión guarda un cambio pequeño (un parche, que el servicio
// funde con lo ajeno) y después reordena, que no cabe en un parche: va el registro entero.
// VISTO EN ROJO sin conLoAjeno: el registro lo había escrito nuestro parche, no parecía
// haber conflicto, y lo de la otra persona desaparecía.
func TestElRegistroEnteroNoBorraLoQueFundioUnParche(t *testing.T) {
	for _, c := range []struct{ clave, base, ajeno, mio, reordenado, quiero, luego, alFinal string }{
		{
			clave:      officemodel.ClaveDiapos,
			base:       `{"slides":[{"id":"s1"},{"id":"s2"}]}`,
			ajeno:      `{"slides":[{"id":"s1"},{"id":"s2","notes":"suya"},{"id":"s9"}]}`,
			mio:        `{"slides":[{"id":"s1","notes":"mía"},{"id":"s2"}]}`,
			reordenado: `{"slides":[{"id":"s2"},{"id":"s1","notes":"mía"}]}`,
			quiero:     `{"slides":[{"id":"s2","notes":"suya"},{"id":"s1","notes":"mía"},{"id":"s9"}]}`,
			luego:      `{"slides":[{"id":"s2"},{"id":"s1","notes":"otra"}]}`,
			alFinal:    `{"slides":[{"id":"s2","notes":"suya"},{"id":"s1","notes":"otra"},{"id":"s9"}]}`,
		},
		{
			clave:      officemodel.ClaveHoja,
			base:       `{"sheets":[{"id":"h1","cells":{}},{"id":"h2","cells":{}}]}`,
			ajeno:      `{"sheets":[{"id":"h1","cells":{"A1":"suya"}},{"id":"h2","cells":{}}]}`,
			mio:        `{"sheets":[{"id":"h1","cells":{"B2":"mía"}},{"id":"h2","cells":{}}]}`,
			reordenado: `{"sheets":[{"id":"h2","cells":{}},{"id":"h1","cells":{"B2":"mía"}}]}`,
			quiero:     `{"sheets":[{"id":"h2","cells":{}},{"id":"h1","cells":{"A1":"suya","B2":"mía"}}]}`,
			luego:      `{"sheets":[{"id":"h2","cells":{}},{"id":"h1","cells":{"B2":"otra"}}]}`,
			alFinal:    `{"sheets":[{"id":"h2","cells":{}},{"id":"h1","cells":{"A1":"suya","B2":"otra"}}]}`,
		},
	} {
		t.Run(c.clave, func(t *testing.T) {
			f := &docsConParches{t: t, clave: c.clave, valor: c.ajeno, dot: DocDot{Actor: "web", Counter: 4}, lamport: 9, seq: 5}
			srv := httptest.NewServer(f)
			defer srv.Close()
			ctx := context.Background()

			// Lo que se cargó es anterior a lo ajeno.
			var guardar func(string) error
			if c.clave == officemodel.ClaveDiapos {
				s, base := NewSlides(srv.URL, nil, nil), SlidesContent{Modelo: c.base, Dot: SlidesDot{Actor: "web", Counter: 3}, Lamport: 8, Seq: 4}
				guardar = func(m string) (err error) { base, err = s.Save(ctx, "d1", base, "yo", 1, m); return err }
			} else {
				d, base := NewDocs(srv.URL, nil, nil), DocContent{Value: c.base, Dot: DocDot{Actor: "web", Counter: 3}, Lamport: 8, MaxLamport: 8, Seq: 4}
				guardar = func(m string) (err error) {
					base, err = d.SaveChecked(ctx, "d1", c.clave, m, base, DocDot{Actor: "yo", Counter: 1}, false)
					return err
				}
			}
			for _, paso := range []struct {
				modelo, quiero string
				enteros        int
			}{
				{c.mio, "", 0},
				{c.reordenado, c.quiero, 1},
				// El guardado siguiente vuelve a ser un parche y tampoco lo quita.
				{c.luego, c.alFinal, 1},
			} {
				if err := guardar(paso.modelo); err != nil {
					t.Fatal(err)
				}
				if f.enteros != paso.enteros {
					t.Fatalf("van %d registros enteros; quiero %d", f.enteros, paso.enteros)
				}
				if paso.quiero != "" && !mismoJSON(t, []byte(f.valor), []byte(paso.quiero)) {
					t.Errorf("queda  %s\nquiero %s", f.valor, paso.quiero)
				}
			}
		})
	}
}
