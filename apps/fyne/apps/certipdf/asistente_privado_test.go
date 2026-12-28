// SPDX-License-Identifier: Apache-2.0
package certipdf

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

// TestElAsistenteContestaConLaBoveda: el documento cifrado se consulta como en la web (ADR 0098).
// El panel salía entero y todas las preguntas acababan en «no se ha podido». Avisa antes de lo que
// sale del cifrado, no manda nada hasta que se le pide, y ni entonces el nombre del fichero.
func TestElAsistenteContestaConLaBoveda(t *testing.T) {
	var pedidos []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cuerpo, _ := io.ReadAll(r.Body)
		pedidos = append(pedidos, string(cuerpo))
		_, _ = w.Write([]byte(`{"text":"Lo que dice."}`))
	}))
	defer srv.Close()
	escrito := pdfsimple.Nuevo()
	escrito.Texto("Contrato", "F1", 14)
	pdf, err := api.NewPDF(srv.URL, srv.URL, nil, srv.Client()).WithPrivateDrive(&privateDocumentData{raw: escrito.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := AbrirDocumento(t.Context(), pdf, "/PDF/Private.pdf")
	if err != nil {
		t.Fatal(err)
	}

	p, w := pantallaConPanel(t, PanelAsistente)
	defer w.Close()
	listo := make(chan struct{}, 4)
	p.trasRed = func() { listo <- struct{}{} }
	a := p.panel.asistenteP
	aviso := a.t("vault.aiNote")
	avisa := func() (hay bool) {
		a.rehacer()
		todos(w.Content(), func(o fyne.CanvasObject) {
			if x, es := o.(*ui.Parrafo); es && x.Texto == aviso {
				hay = true
			}
		})
		return hay
	}
	p.IA = api.NewIA(srv.URL, nil, srv.Client())
	p.doc = &Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, srv.Client())}
	if avisa() {
		t.Error("sin la bóveda no sale nada del cifrado y lo avisa")
	}
	p.doc = doc
	if !avisa() {
		t.Error("con la bóveda no dice que el texto sale del cifrado")
	}
	if len(pedidos) != 0 {
		t.Fatalf("manda algo sin que se le pida: %v", pedidos)
	}

	p.textos = [][]Fragmento{{{Texto: "Contrato de obra"}}}
	a.preguntar(instruccionResumen, "resumir")
	esperarRed(t, listo)
	if a.error != "" || len(a.respuesta) != 1 || len(pedidos) != 1 || !strings.Contains(pedidos[0], "Contrato de obra") {
		t.Errorf("contesta %v (%q) tras pedir %v", a.respuesta, a.error, pedidos)
	}
	if texto := transcribir(t.Context(), doc, p.consulta(), 1); texto != "Lo que dice." || len(pedidos) != 2 {
		t.Errorf("la página del escaneo da %q tras %d peticiones", texto, len(pedidos))
	}
	for _, q := range pedidos {
		if strings.Contains(q, "Private") || strings.Contains(q, "private-doc") {
			t.Errorf("viaja el nombre o el identificador del fichero: %s", q)
		}
	}
}
