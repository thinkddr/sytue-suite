// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// motorDeCapas finge el motor de un documento de cinco páginas con dos capas puestas, y
// rechaza los cambios mientras `falla`.
type motorDeCapas struct {
	mu      sync.Mutex
	sinLeer bool
	claves  []string
	pedidos []map[string]string
	// otras son las puestas, si no son las dos de siempre; ficheros, el que va en cada pedido.
	otras    string
	ficheros []string
}

const dosCapasPuestas = `{"id":"a1","clase":"encabezado-y-pie","texto":"","paginas":"","cuantas":5},
	{"id":"b2","clase":"bates","texto":"EXP000007","paginas":"2-4","cuantas":3,
	 "campos":{"texto":"EXP","desde":"7","digitos":"6","posicion":"superior-derecha"}}`

func (m *motorDeCapas) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(1 << 20)
	m.mu.Lock()
	defer m.mu.Unlock()
	switch r.URL.Path {
	case "/api/v1/pdf/content":
		_, _ = io.WriteString(w, `{"paginas":[`+strings.Repeat(`{"numero":1,"ancho":100,"alto":140,"caja":[0,0,100,140]},`, 4)+
			`{"numero":5,"ancho":100,"alto":140,"caja":[0,0,100,140]}],"total":5,"anotaciones":[{"tipo":"nota","pagina":1,"texto":"Falta la fecha"}]}`)
	case "/api/v1/pdf/edit":
		if m.sinLeer || r.FormValue("op") != "capas-puestas" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		m.claves = append(m.claves, r.FormValue("clave"))
		_, _ = io.WriteString(w, `{"capas":[`+cmp.Or(m.otras, dosCapasPuestas)+`]}`)
	case "/api/v1/pdf/pages":
		campos := map[string]string{}
		for k, v := range r.MultipartForm.Value {
			campos[k] = v[0]
		}
		delete(campos, "clave")
		m.pedidos = append(m.pedidos, campos)
		fichero := "—"
		if f, _, err := r.FormFile("fichero"); err == nil {
			datos, _ := io.ReadAll(f)
			fichero = string(datos)
		}
		m.ficheros = append(m.ficheros, fichero)
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = io.WriteString(w, `{"error":{"code":"pdf_failed","message":"no"}}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func dialogoConCapas(t *testing.T, m *motorDeCapas) (p *Pantalla, listo chan struct{}, objetos func() []fyne.CanvasObject) {
	t.Helper()
	p, listo, objetos = dialogoConMotor(t, m, DialogoCapas)
	esperarRed(t, listo) // al abrirse pregunta cuáles hay puestas
	return p, listo, objetos
}

// dialogoConMotor abre el diálogo sobre el documento de ese motor; objetos son los que se
// ven encima en cada momento.
func dialogoConMotor(t *testing.T, m http.Handler, d Dialogo) (p *Pantalla, listo chan struct{}, objetos func() []fyne.CanvasObject) {
	t.Helper()
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	p = NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	listo = make(chan struct{}, 16)
	p.trasRed = func() { listo <- struct{}{} }
	p.Abrir(&Documento{
		pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf",
		fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-"),
	})
	esperarRed(t, listo)
	esperarRed(t, listo)
	p.doc.clave = "abre"
	p.abrirDialogo(d)
	return p, listo, func() []fyne.CanvasObject {
		var objs []fyne.CanvasObject
		if capa := w.Canvas().Overlays().Top(); capa != nil {
			todos(capa, func(o fyne.CanvasObject) { objs = append(objs, o) })
		}
		return objs
	}
}

func casillasDe(objs []fyne.CanvasObject) (r []*casillaNativa) {
	for _, o := range objs {
		if c, ok := o.(*casillaNativa); ok {
			r = append(r, c)
		}
	}
	return r
}

func dice(objs []fyne.CanvasObject, texto string) bool {
	return slices.ContainsFunc(objs, func(o fyne.CanvasObject) bool {
		switch x := o.(type) {
		case *ui.Rotulo:
			return x.Texto == texto
		case *ui.Parrafo:
			return x.Texto == texto
		}
		return false
	})
}

// TestSeQuitanLasCapasMarcadas: el diálogo enseña las que el documento ya lleva, de una vez
// se quitan las marcadas, y si el motor no puede, sigue abierto.
func TestSeQuitanLasCapasMarcadas(t *testing.T) {
	m := &motorDeCapas{}
	p, listo, objetos := dialogoConCapas(t, m)
	if !slices.Equal(m.claves, []string{"abre"}) {
		t.Errorf("se preguntó con las claves %q", m.claves)
	}
	casillas := casillasDe(objetos())
	rotulos := make([]string, 0, len(casillas))
	for _, c := range casillas {
		rotulos = append(rotulos, c.rotulo)
	}
	if want := []string{"Encabezado y pie · Imagen o color", "Numeración Bates · EXP000007"}; !slices.Equal(rotulos, want) {
		t.Fatalf("se enseñan %q, y son %q", rotulos, want)
	}
	if !dice(objetos(), "Todas las páginas") || !dice(objetos(), "Páginas 2-4") {
		t.Error("no se dice en qué páginas está cada una")
	}
	quitar := func() *Accion { return accionesDe(objetos())["Quitar las marcadas"][0] }
	if !quitar().Inerte {
		t.Error("sin marcar ninguna no hay nada que quitar")
	}
	// Marcar y desmarcar la primera la deja fuera; luego vuelve, detrás.
	for _, i := range []int{0, 1, 0, 0} {
		casillas[i].AlPulsar()
	}
	if quitar().Inerte {
		t.Error("con dos marcadas no se puede quitar")
	}
	quitar().AlPulsar()
	esperarRed(t, listo)
	if want := []map[string]string{{"op": "quitar-capas", "capas": "b2,a1"}}; !reflect.DeepEqual(m.pedidos, want) {
		t.Errorf("se pidió %v; quería %v", m.pedidos, want)
	}
	if p.dialogo == nil {
		t.Error("ha fallado y el diálogo se ha cerrado")
	}
	k := nuevoDialogoCapas(p.dialogo, "marca-agua")
	if s := k.sinMarcadas().Sufijo; s != "sin marcas" {
		t.Errorf("la copia lleva detrás %q", s)
	}
}

// TestCambiarUnaCapaTraeLoQueTenia: «Cambiar» rellena el formulario y la sustituye; pulsado
// otra vez la suelta, y las de otros programas no lo llevan.
func TestCambiarUnaCapaTraeLoQueTenia(t *testing.T) {
	m := &motorDeCapas{}
	_, listo, objetos := dialogoConCapas(t, m)
	cambiar := func() []*Accion { return accionesDe(objetos())["Cambiar"] }
	if n := len(cambiar()); n != 1 {
		t.Fatalf("hay %d «Cambiar»: solo se cambian las nuestras", n)
	}
	// Sobre el papel del diálogo, que en oscuro no es el de los paneles.
	if s := cambiar()[0].Sobre; s != "surface-raised" {
		t.Errorf("«Cambiar» se pinta sobre %q", s)
	}
	for _, o := range objetos() {
		if c, ok := o.(*fyne.Container); ok {
			if l, ok := c.Layout.(*leyenda); ok && l.sobre != "surface-raised" {
				t.Errorf("el recuadro se pinta sobre %q", l.sobre)
			}
		}
	}
	const nota = "Se cambia la que ya está puesta. Vuelve a pulsar «Cambiar» para añadir una nueva."
	if dice(objetos(), nota) {
		t.Error("se dice que se cambia una sin haber pulsado")
	}
	aplicar := func() {
		t.Helper()
		botonesDe(objetos())["Aplicar"].AlPulsar()
		esperarRed(t, listo)
	}
	cambiar()[0].AlPulsar()
	if s, _ := primero[*ui.Selector](objetos()); s.Valor() != "Numeración Bates" {
		t.Errorf("el formulario es el de %q", s.Valor())
	}
	if !dice(objetos(), nota) {
		t.Error("no se dice que se cambia la que ya está")
	}
	aplicar()
	// Rechazado: lo que había sigue escrito y se puede mandar otra vez.
	cambiar()[0].AlPulsar()
	aplicar()
	campos := map[string]string{"op": "bates", "texto": "EXP", "desde": "7", "digitos": "6", "posicion": "superior-derecha", "paginas": "2-4"}
	sustituye := maps.Clone(campos)
	sustituye["sustituye"] = "b2"
	if want := []map[string]string{sustituye, campos}; !reflect.DeepEqual(m.pedidos, want) {
		t.Errorf("se pidió\n%v\ny quería\n%v", m.pedidos, want)
	}
}

// TestSiNoSePuedenLeerLasCapasSeDice, y poner una nueva sigue ahí.
func TestSiNoSePuedenLeerLasCapasSeDice(t *testing.T) {
	_, _, objetos := dialogoConCapas(t, &motorDeCapas{sinLeer: true})
	if !dice(objetos(), "No se ha podido aplicar el cambio.") {
		t.Error("no se dice que no se han podido leer")
	}
	if botonesDe(objetos())["Aplicar"] == nil {
		t.Error("no se puede poner una nueva")
	}
}
