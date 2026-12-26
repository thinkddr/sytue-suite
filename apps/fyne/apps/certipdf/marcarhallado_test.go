// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// motorQueMarca contesta a la búsqueda con seis apariciones: dos en el texto, una de ellas en dos
// renglones, y las demás en un comentario, en el índice, debajo de un texto puesto encima y sin sitio.
type motorQueMarca struct {
	puestas [][]AnotacionNueva
}

func (m *motorQueMarca) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(1 << 20)
	switch r.URL.Path {
	case "/api/v1/pdf/content":
		_, _ = io.WriteString(w, `{"paginas":[{"numero":1,"ancho":100,"alto":140,"caja":[0,0,100,140]},
			{"numero":2,"ancho":100,"alto":140,"caja":[0,0,100,140]}],"total":2,"anotaciones":[
			{"pagina":0,"tipo":"FreeText","rect":[50,100,90,120],"texto":"ana"}]}`)
	case "/api/v1/pdf/edit":
		_, _ = io.WriteString(w, `{"coincidencias":[{"pagina":0,"texto":"Ana","zonas":[[1,2,30,8]]},
			{"pagina":1,"texto":"ana","zonas":[[5,60,40,66],[5,50,20,56]]},
			{"pagina":0,"texto":"ANA","zonas":[[55,102,70,110]]},
			{"pagina":0,"texto":"anA","zonas":[[1,2,30,8]],"comentario":0},
			{"pagina":0,"texto":"aNa","zonas":[[1,2,30,8]],"marcador":0},
			{"pagina":1,"texto":"AnA","zonas":[]}]}`)
	case "/api/v1/pdf/annotate":
		var a []AnotacionNueva
		_ = json.Unmarshal([]byte(r.FormValue("anotaciones")), &a)
		m.puestas = append(m.puestas, a)
		_, _ = io.WriteString(w, "%PDF-")
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestMarcarLoEncontrado(t *testing.T) {
	m := &motorQueMarca{}
	srv := httptest.NewServer(m)
	defer srv.Close()
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	defer w.Close()
	w.Resize(fyne.NewSize(1280, 800))
	listo := make(chan struct{}, 8)
	p.trasRed = func() { listo <- struct{}{} }
	p.Abrir(&Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-")})
	esperarRed(t, listo)
	esperarRed(t, listo)
	p.panel.Abrir(PanelBuscar)
	b := p.panel.buscarP
	hay := func(que func(fyne.CanvasObject) bool) (x fyne.CanvasObject) {
		todos(b.vista, func(o fyne.CanvasObject) {
			if que(o) {
				x = o
			}
		})
		return x
	}
	boton := func() *Accion {
		x, _ := hay(func(o fyne.CanvasObject) bool {
			a, ok := o.(*Accion)
			return ok && strings.HasPrefix(a.Texto, "Marcar (")
		}).(*Accion)
		return x
	}
	bloque := func() *detalles {
		x, _ := hay(func(o fyne.CanvasObject) bool {
			d, ok := o.(*detalles)
			return ok && d.resumen == "Marcar lo encontrado"
		}).(*detalles)
		return x
	}
	marcaDe := func(texto string) *casillaNativa {
		return hay(func(o fyne.CanvasObject) bool {
			c, ok := o.(*casillaNativa)
			return ok && c.rotulo == texto
		}).(*casillaNativa)
	}
	if bloque() != nil {
		t.Error("sin nada encontrado no hay nada que marcar")
	}
	b.campo.PonerTexto("ana")
	p.halla.consulta = "ana"
	p.buscarHallazgos(-1, 0)
	for p.halla.buscando {
		esperarRed(t, listo)
	}
	b.marcar.abierto = true
	b.rehacer()
	if x := boton(); x == nil || x.Texto != "Marcar (2)" || x.Inerte {
		t.Fatalf("el botón es %+v", x)
	}
	for i, quiere := range []string{"Marcar (1)", "Marcar (2)", "Marcar (1)"} {
		marcaDe("Ana").AlPulsar()
		if x := boton(); x.Texto != quiere {
			t.Errorf("al pulsarla %d veces, dice %q", i+1, x.Texto)
		}
	}
	p.Trabajando = true
	b.rehacer()
	if !boton().Inerte {
		t.Error("mientras se guarda no se puede marcar")
	}
	p.Trabajando = false
	color := hay(func(o fyne.CanvasObject) bool {
		m, ok := o.(*ui.MuestraColor)
		return ok && m.AccessibilityLabel() == "Otro color"
	}).(*ui.MuestraColor)
	color.Tapped(nil)
	entradaLlamada(objetosDe(w.Canvas().Overlays().Top()), "Otro color").PonerTexto("#ff0000")
	botonDeDialogo(t, w.Canvas().Overlays().Top(), "Aplicar").AlPulsar()
	if p.barra.trazos.de(Resaltar).color != "#ff0000" {
		t.Error("el color elegido no es el del resaltador")
	}
	boton().AlPulsar()
	dos := AnotacionNueva{Pagina: 1, Tipo: "resaltado", Cuadros: []Rect{{5, 60, 40, 66}, {5, 50, 20, 56}}, Color: [3]float64{1, 0, 0}, Opacidad: 0.4, Grosor: 1, Autor: p.Autor}
	for p.Trabajando || p.halla.buscando {
		esperarRed(t, listo)
	}
	if !reflect.DeepEqual(m.puestas, [][]AnotacionNueva{{dos}}) {
		t.Fatalf("se pone %+v", m.puestas)
	}
	p.buscarHallazgos(-1, 0)
	for p.halla.buscando {
		esperarRed(t, listo)
	}
	p.Trabajando = false
	b.rehacer()

	for i, h := range []Herramienta{Resaltar, Subrayar, Ondular, Tachar} {
		if marcasDeHallazgo[i].con != h {
			t.Errorf("%s va con lo de otra herramienta", marcasDeHallazgo[i].tipo)
		}
	}
	// Con otra marca vuelven a estar todas.
	tipo := hay(func(o fyne.CanvasObject) bool {
		s, ok := o.(*ui.Selector)
		return ok && s.Rotulo == "Tipo de marca"
	}).(*ui.Selector)
	tipo.AlElegir(3)
	if x := boton(); x.Texto != "Marcar (2)" {
		t.Errorf("con otra marca, dice %q", x.Texto)
	}
	for _, r := range []string{"Ana", "ana"} {
		marcaDe(r).AlPulsar()
	}
	if !boton().Inerte {
		t.Error("con todas quitadas no hay nada que marcar")
	}

	// Lo que ya lleva la marca no se ofrece, y sin permiso no se ofrece nada.
	p.Contenido.Anotaciones = append(p.Contenido.Anotaciones,
		AnotacionLeida{Pagina: 0, Tipo: "StrikeOut", Rect: Rect{0, 1, 31, 9}},
		AnotacionLeida{Pagina: 1, Tipo: "StrikeOut", Rect: Rect{5, 50, 40, 66}},
		AnotacionLeida{Pagina: 1, Tipo: "Highlight", Rect: Rect{5, 50, 43, 66}},
		AnotacionLeida{Pagina: 1, Tipo: "Highlight", Rect: Rect{1, 2, 30, 8}})
	b.rehacer()
	if boton() != nil || bloque() == nil {
		t.Error("todas están ya tachadas")
	}
	b.marcar.cual = 0
	b.rehacer()
	if x := boton(); x == nil || x.Texto != "Marcar (2)" {
		t.Errorf("sin resaltar quedan las dos: %+v", x)
	}
	p.barra.PuedeAnotar = false
	b.rehacer()
	if bloque() != nil {
		t.Error("el documento no deja comentar")
	}
}
