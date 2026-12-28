// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webref"
)

const fraseDePrueba = "facturas de Acme del mes pasado"

// TestSoloSeEntiendeLoQueNoSeEncuentra: la IA entra cuando la búsqueda de siempre vuelve
// vacía y la frase da para ello, y si falla se queda lo que ya había contestado.
func TestSoloSeEntiendeLoQueNoSeEncuentra(t *testing.T) {
	uno := []HubHit{{ID: "1", Source: "drive"}}
	for _, c := range []struct {
		nombre, texto string
		literales     []HubHit
		conIA         HubBusqueda
		falloIA       error
		vueltas       []bool // el `ia` de cada petición
		hits          int
		entendido     bool
	}{
		{"encuentra a la primera", fraseDePrueba, uno, HubBusqueda{}, nil, []bool{false}, 1, false},
		{"una palabra no se interpreta", "factura", nil, HubBusqueda{}, nil, []bool{false}, 0, false},
		{"lo que entiende la IA", fraseDePrueba, nil, HubBusqueda{Hits: uno, Interpretado: &HubInterpretado{Text: "factura"}}, nil, []bool{false, true}, 1, true},
		{"tampoco lo encuentra la IA", fraseDePrueba, nil, HubBusqueda{Interpretado: &HubInterpretado{Text: "factura"}}, nil, []bool{false, true}, 0, false},
		{"la IA no contesta", fraseDePrueba, nil, HubBusqueda{}, errors.New("no está"), []bool{false, true}, 0, false},
	} {
		var vueltas []bool
		avisos := 0
		res, err := BuscarEntendiendo(c.texto, HubFiltro{Origenes: []string{"drive"}}, func(f HubFiltro) (HubBusqueda, error) {
			if !slices.Equal(f.Origenes, []string{"drive"}) {
				t.Errorf("%s: se pierde el filtro puesto a mano: %+v", c.nombre, f)
			}
			vueltas = append(vueltas, f.IA)
			if f.IA {
				return c.conIA, c.falloIA
			}
			return HubBusqueda{Hits: c.literales}, nil
		}, func() { avisos++ })
		if err != nil || !slices.Equal(vueltas, c.vueltas) || len(res.Hits) != c.hits || (res.Interpretado != nil) != c.entendido {
			t.Errorf("%s: vueltas %v, %d resultados, entendido %v, %v", c.nombre, vueltas, len(res.Hits), res.Interpretado, err)
		}
		if avisos != len(c.vueltas)-1 {
			t.Errorf("%s: avisa %d veces de que está entendiendo", c.nombre, avisos)
		}
	}
	if MereceInterpretarse(strings.Repeat("x ", 400)) || MereceInterpretarse("  factura   acme ") {
		t.Error("se pregunta por lo que el servicio no va a interpretar")
	}
}

// TestLoEntendidoViaja: lo que manda y lo que lee el cliente es lo del servicio.
func TestLoEntendidoViaja(t *testing.T) {
	var pedidas []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidas = append(pedidas, r.URL.Query())
		_, _ = io.WriteString(w, `{"hits":[{"id":"1"}],"interpreted":{"text":"factura","sources":["drive"],"kinds":["file"],"from":"2026-08-01T00:00:00Z","to":"2026-08-31T00:00:00Z"}}`)
	}))
	defer srv.Close()
	h := NewHub(srv.URL, nil, nil)
	res, err := h.SearchCon(context.Background(), fraseDePrueba, HubFiltro{IA: true}, 20, 0)
	if err != nil || !res.Interpretado.Acota() || res.Interpretado.Text != "factura" {
		t.Fatalf("lo entendido no llega: %+v, %v", res.Interpretado, err)
	}
	if _, err := h.SearchCon(context.Background(), res.Interpretado.Text, res.Interpretado.Filtro(), 20, 20); err != nil {
		t.Fatal(err)
	}
	quiero := "from=2026-08-01T00%3A00%3A00Z&kinds=file&limit=20&offset=20&q=factura&sources=drive&to=2026-08-31T00%3A00%3A00Z"
	if len(pedidas) != 2 || pedidas[0].Get("ia") != "1" || pedidas[1].Encode() != quiero {
		t.Errorf("al Hub le llega %q", pedidas)
	}
	if (&HubInterpretado{Text: "factura"}).Acota() || (*HubInterpretado)(nil).Acota() {
		t.Error("sin filtros no hay nada que contar")
	}

	for fichero, literales := range map[string][]string{
		"services/hub/internal/domain/domain.go": {
			"`json:\"interpreted,omitempty\"`", "`json:\"kinds,omitempty\"`", "`json:\"from,omitempty\"`", "`json:\"to,omitempty\"`",
		},
		"services/hub/internal/http/handlers.go":           {`p.Get("ia") == "1"`, `splitCSV(p.Get("kinds"))`, `parseInstant(p, "to")`},
		"services/hub/internal/interpretar/interpretar.go": {"n >= 3", "MaxConsulta = 500"},
	} {
		texto := webref.Read(t, fichero)
		for _, l := range literales {
			if !strings.Contains(texto, l) {
				t.Errorf("%s ya no dice %s", fichero, l)
			}
		}
	}
}
