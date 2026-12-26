// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// motorDeZonas finge `/pdf/edit` con `op: buscar-zonas`: apunta la búsqueda y contesta
// dos apariciones, una de ellas en dos renglones, y una página sin texto.
type motorDeZonas struct{ op, busqueda string }

func (m *motorDeZonas) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(1 << 20)
	switch r.URL.Path {
	case "/api/v1/pdf/content":
		_, _ = io.WriteString(w, `{"paginas":[{"numero":1,"ancho":100,"alto":140,"caja":[0,0,100,140]},
			{"numero":2,"ancho":100,"alto":140,"caja":[0,0,100,140]}],"total":2}`)
	case "/api/v1/pdf/edit":
		m.op, m.busqueda = r.FormValue("op"), r.FormValue("busqueda")
		_, _ = io.WriteString(w, `{"coincidencias":[{"pagina":0,"texto":"Ana Ruiz","zonas":[[1,2,30,8]]},
			{"pagina":1,"texto":"ana ruiz","zonas":[[5,60,40,66],[5,50,20,56]]}],"sin_texto":[1],"hay_mas":false}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// TestBuscarParaCensurarMarcaLoEncontrado: se busca el texto y los datos marcados; lo
// descartado no se marca, cada renglón es una marca, las que había se quedan y buscar
// otra vez no las repite.
func TestBuscarParaCensurarMarcaLoEncontrado(t *testing.T) {
	m := &motorDeZonas{}
	srv := httptest.NewServer(m)
	defer srv.Close()
	doc := &Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-")}
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	listo := make(chan struct{}, 8)
	p.trasRed = func() { listo <- struct{}{} }
	p.Abrir(doc)
	esperarRed(t, listo)
	esperarRed(t, listo)
	p.panel.Abrir(PanelBuscar)
	b := p.panel.buscarP
	c := &b.censurar
	c.abierto = true
	b.rehacer()

	casilla := func(rotulo string) *casillaNativa {
		t.Helper()
		var x *casillaNativa
		todos(b.vista, func(o fyne.CanvasObject) {
			if v, ok := o.(*casillaNativa); ok && v.rotulo == rotulo {
				x = v
			}
		})
		if x == nil {
			t.Fatalf("no hay casilla %q", rotulo)
		}
		return x
	}
	boton := func(empieza string) *Accion {
		t.Helper()
		var x *Accion
		todos(b.vista, func(o fyne.CanvasObject) {
			if v, ok := o.(*Accion); ok && strings.HasPrefix(v.Texto, empieza) {
				x = v
			}
		})
		if x == nil {
			t.Fatalf("no hay botón %q", empieza)
		}
		return x
	}
	if !boton("Buscar").Inerte {
		t.Error("sin texto ni datos marcados no hay nada que buscar")
	}
	casilla("Cuentas bancarias (IBAN)").AlPulsar()
	if boton("Buscar").Inerte {
		t.Error("con un dato marcado se puede buscar aunque no haya texto")
	}
	casilla("Solo palabras completas").AlPulsar()
	b.consulta = "Ana Ruiz"
	buscar := func() {
		t.Helper()
		b.buscarZonas()
		for c.buscando {
			esperarRed(t, listo)
		}
	}
	buscar()
	if m.op != "buscar-zonas" || m.busqueda != `{"palabra_entera":true,"patrones":["iban"],"textos":["Ana Ruiz"]}` {
		t.Errorf("se pidió op=%q busqueda=%s", m.op, m.busqueda)
	}
	if marcar := boton("Marcar para censurar"); marcar.Texto != "Marcar para censurar (2)" || marcar.Inerte {
		t.Errorf("el botón dice %q", marcar.Texto)
	}
	aMano := ZonaCensura{Pagina: 0, Rect: Rect{0, 0, 9, 9}}
	p.zonas = []ZonaCensura{aMano}
	casilla("Ana Ruiz").AlPulsar()
	marcar := boton("Marcar para censurar")
	if marcar.Texto != "Marcar para censurar (1)" {
		t.Errorf("tras descartar una, el botón dice %q", marcar.Texto)
	}
	marcar.AlPulsar()
	if len(p.zonas) != 3 || p.zonas[0] != aMano || p.zonas[1] != (ZonaCensura{Pagina: 1, Rect: Rect{5, 60, 40, 66}}) {
		t.Fatalf("las marcas son %+v", p.zonas)
	}
	buscar()
	boton("Marcar para censurar").AlPulsar()
	if len(p.zonas) != 4 {
		t.Errorf("buscar otra vez repite marcas: %+v", p.zonas)
	}
	buscar()
	casilla("Ana Ruiz").AlPulsar()
	casilla("ana ruiz").AlPulsar()
	if !boton("Marcar para censurar").Inerte {
		t.Error("sin ninguna elegida no hay nada que marcar")
	}

	// De muchas se enseñan las primeras y cuántas faltan; marcar, se marcan todas.
	c.hallado.Coincidencias = slices.Repeat(c.hallado.Coincidencias[:1], maxListaCensura+3)
	c.descartadas = map[int]bool{}
	b.rehacer()
	salen := 0
	for _, x := range casillasDe(objetosDe(b.vista)) {
		if x.rotulo == "Ana Ruiz" {
			salen++
		}
	}
	if marcar := boton("Marcar para censurar"); salen != maxListaCensura || !dice(objetosDe(b.vista), "+3") || marcar.Texto != "Marcar para censurar (203)" {
		t.Errorf("de 203 salen %d, y el botón dice %q", salen, marcar.Texto)
	}
}
