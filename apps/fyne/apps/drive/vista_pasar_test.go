// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"context"
	"fmt"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// servicioVista sirve el contenido de los ficheros y apunta cuántas veces se pidió cada
// uno. «lento.txt» no contesta hasta que se cancele la petición, y lo dice en `cortado`.
type servicioVista struct {
	mu      sync.Mutex
	pedidos map[string]int
	cortado chan struct{}
}

func (s *servicioVista) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	s.pedidos = map[string]int{}
	s.cortado = make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := strings.CutPrefix(r.URL.Path, "/api/v1/files/")
		id, ok2 := strings.CutSuffix(id, "/content")
		if !ok || !ok2 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		s.mu.Lock()
		s.pedidos[id]++
		s.mu.Unlock()
		if id == "lento" {
			<-r.Context().Done()
			s.cortado <- struct{}{}
			return
		}
		_, _ = io.WriteString(w, "contenido de "+id)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (s *servicioVista) veces(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pedidos[id]
}

// carpetaVista es una carpeta con una subcarpeta, dos textos, un PDF y un vídeo.
func carpetaVista() []Elemento {
	hoy := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	return []Elemento{
		{ID: "c1", Nombre: "Actas", Carpeta: true, Tamano: -1, Modificado: hoy},
		{ID: "a", Nombre: "a.txt", Tamano: 20, Modificado: hoy},
		{ID: "pdf", Nombre: "informe.pdf", Tamano: 1536000, Modificado: hoy},
		{ID: "b", Nombre: "b.txt", Tamano: 20, Modificado: hoy},
		{ID: "mp4", Nombre: "reunion.mp4", Tamano: 9_000_000, Modificado: hoy},
	}
}

// parrafoCon busca un párrafo por su texto entero: uno largo se reparte en varias
// líneas y `contieneTexto` solo ve cada línea.
func parrafoCon(o fyne.CanvasObject, texto string) bool {
	hallado := false
	recorrer(o, func(x fyne.CanvasObject) {
		if p, ok := x.(*ui.Parrafo); ok && p.Texto == texto {
			hallado = true
		}
	})
	return hallado
}

// textoDelVisor es lo que enseña el visor de texto, o "" si no hay.
func textoDelVisor(o fyne.CanvasObject) string {
	var lineas []string
	recorrer(o, func(x fyne.CanvasObject) {
		if c, ok := x.(*fyne.Container); ok {
			if tv, ok := c.Layout.(*textoVista); ok {
				lineas = tv.lineas
			}
		}
	})
	return strings.Join(lineas, "\n")
}

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): la vista previa de la app nativa pasa de un fichero a
// otro sin cerrarse, con «Anterior / Siguiente» y con ← →, entre los ficheros que se ven
// en la carpeta (sin las carpetas, con el filtro puesto), y dice «2 de 4». La web lo
// tiene en la bóveda desde el 2026-11-25. Visto en rojo con la vista de antes (un
// fichero y nada más) y sin cancelar la lectura al pasar.
func TestPasarDeUnFicheroAOtroEnLaVistaPrevia(t *testing.T) {
	s := &servicioVista{}
	p := pantallaDePrueba(t, s.servidor(t))
	p.explor.Elementos, p.explor.Fase = carpetaVista(), Exito
	tr := p.tr

	vp := p.pedirVista(p.explor.Elementos[1]) // a.txt
	if vp == nil || !vp.d.Abierto() {
		t.Fatal("la vista previa no se abre")
	}
	if len(vp.lista) != 4 || vp.i != 0 {
		t.Fatalf("pasa entre %d ficheros desde el %d; quiero los 4 sin la carpeta, desde el primero", len(vp.lista), vp.i)
	}
	if vp.contador.Text != tr.T("preview.position", map[string]any{"current": 1, "total": 4}) || vp.contador.Text != "1 de 4" {
		t.Errorf("el contador dice %q", vp.contador.Text)
	}
	if !vp.anterior.Disabled() || vp.siguiente.Disabled() {
		t.Error("en el primero, «Anterior» va apagado y «Siguiente» no")
	}
	if got := textoDelVisor(vp.d); got != "contenido de a" {
		t.Fatalf("el visor enseña %q", got)
	}
	if vp.d.Foco != vp.teclas {
		t.Error("el foco al abrir no es el de las flechas: iría al aspa, que no sabe de ellas")
	}

	// → al PDF: no tiene visor aquí. Su ficha, sin leer el fichero, y «Abrir en la
	// aplicación» porque CertiPDF lo abre.
	vp.teclas.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if vp.i != 1 || vp.d.Titulo != "informe.pdf" || vp.contador.Text != "2 de 4" {
		t.Fatalf("→ deja %d, %q, %q", vp.i, vp.d.Titulo, vp.contador.Text)
	}
	if !parrafoCon(vp.d, tr.T("preview.unsupported", nil)) || !parrafoCon(vp.d, "informe.pdf") {
		t.Error("el PDF no enseña su ficha con «No hay vista previa…»")
	}
	if !parrafoCon(vp.d, "1,5 MB · 05 dic 2026") {
		t.Error("la ficha no dice el tamaño y la fecha")
	}
	if botonCon(vp.d, tr.T("action.openInApp", nil)) == nil {
		t.Error("la ficha del PDF no ofrece «Abrir en la aplicación»")
	}
	if n := s.veces("pdf"); n != 0 {
		t.Errorf("la ficha leyó el PDF %d veces: no tiene que leer nada", n)
	}

	// «Siguiente» al texto de después, y otra vez al vídeo, que es el último.
	test.Tap(vp.siguiente)
	if got := textoDelVisor(vp.d); vp.i != 2 || got != "contenido de b" {
		t.Fatalf("«Siguiente» deja %d con %q", vp.i, got)
	}
	vp.pasar(1)
	if vp.i != 3 || !vp.siguiente.Disabled() || vp.anterior.Disabled() {
		t.Fatalf("en el último (%d), «Siguiente» va apagado y «Anterior» no", vp.i)
	}
	if botonCon(vp.d, tr.T("action.openInApp", nil)) == nil {
		t.Error("la ficha del vídeo no ofrece abrirlo en el reproductor")
	}
	vp.teclas.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	if vp.i != 3 {
		t.Error("→ en el último da la vuelta o se sale")
	}
	vp.teclas.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	if vp.i != 2 || s.veces("mp4") != 0 {
		t.Errorf("← deja %d; el vídeo se pidió %d veces", vp.i, s.veces("mp4"))
	}
	vp.teclas.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if vp.d.Abierto() {
		t.Error("Escape no cierra la vista previa")
	}

	// Con «Documentos» puesto, pasa entre los dos textos y nada más.
	p.explor.Tipo = FiltroDocumentos
	vp = p.pedirVista(p.explor.Elementos[3]) // b.txt
	if len(vp.lista) != 2 || vp.i != 1 || vp.contador.Text != "2 de 2" {
		t.Errorf("con el filtro: %d ficheros, en el %d, %q", len(vp.lista), vp.i, vp.contador.Text)
	}
	vp.d.Cerrar()

	// Un fichero que no está en la carpeta (de Recientes) va solo, sin botones de pasar.
	p.explor.Tipo = ""
	vp = p.pedirVista(Elemento{ID: "x", Nombre: "suelto.txt", Tamano: 3})
	if vp.pasa() || vp.anterior != nil || botonCon(vp.d, tr.T("preview.next", nil)) != nil {
		t.Error("un fichero suelto tiene botones de pasar")
	}
	vp.d.Cerrar()
}

// PEDIDO (2026-12-05, «Aplica 20 mejoras…»): pasar no deja dos ficheros en memoria. La
// lectura del que se deja se cancela —en la bóveda, leer es descifrar, y descifrar
// ficheros enteros cerraba Drive en iOS—, y si aun así vuelve tarde, se tira y no pisa
// al que se ve. Visto en rojo sin el `parar()` de `mostrar` (la petición seguía viva) y
// sin el turno (el texto del primero tapaba al segundo).
func TestPasarCancelaLaLecturaDelAnterior(t *testing.T) {
	s := &servicioVista{}
	p := pantallaDePrueba(t, s.servidor(t))
	p.aparte = nil // de verdad aparte: la lectura lenta no puede bloquear el test
	hoy := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	p.explor.Elementos = []Elemento{
		{ID: "lento", Nombre: "lento.txt", Tamano: 20, Modificado: hoy},
		{ID: "b", Nombre: "b.txt", Tamano: 20, Modificado: hoy},
	}
	p.explor.Fase = Exito
	vp := p.pedirVista(p.explor.Elementos[0])
	// Hasta que el servicio tiene la petición del lento.
	for i := 0; s.veces("lento") == 0; i++ {
		if i > 200 {
			t.Fatal("no se pidió el fichero lento")
		}
		time.Sleep(5 * time.Millisecond)
	}
	vp.pasar(1)
	select {
	case <-s.cortado:
	case <-time.After(5 * time.Second):
		t.Fatal("pasar no canceló la lectura del fichero anterior")
	}
	for i := 0; textoDelVisor(vp.d) == ""; i++ {
		if i > 400 {
			t.Fatal("el segundo fichero no llega")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if got := textoDelVisor(vp.d); got != "contenido de b" {
		t.Errorf("se ve %q y quiero el segundo", got)
	}
	vp.d.Cerrar()

	// Una lectura que no atiende a la cancelación (un lector que descifra y no mira el
	// contexto) y vuelve tarde: se tira, no pisa al fichero que se ve.
	suelta, cerrado := make(chan struct{}), make(chan struct{})
	abrir := func(x Elemento) func(context.Context) (io.ReadCloser, error) {
		return func(context.Context) (io.ReadCloser, error) {
			if x.ID == "lento" {
				return &lectorTardio{suelta: suelta, cerrado: cerrado}, nil
			}
			return io.NopCloser(strings.NewReader("contenido de " + x.ID)), nil
		}
	}
	vp = p.abrirVistaEn(p.explor.Elementos, 0, false, abrir, func(Elemento) {})
	vp.pasar(1)
	for i := 0; textoDelVisor(vp.d) == ""; i++ {
		if i > 400 {
			t.Fatal("el segundo fichero no llega")
		}
		time.Sleep(5 * time.Millisecond)
	}
	close(suelta)
	<-cerrado
	fyne.DoAndWait(func() {}) // lo que la lectura vieja encoló, ya hecho
	if got := textoDelVisor(vp.d); got != "contenido de b" {
		t.Errorf("la lectura vieja pisó al fichero que se ve: %q", got)
	}
	vp.d.Cerrar()
}

// lectorTardio no da nada hasta que lo suelten, y avisa al cerrarse.
type lectorTardio struct {
	suelta, cerrado chan struct{}
	leido           bool
}

func (l *lectorTardio) Read(b []byte) (int, error) {
	<-l.suelta
	if l.leido {
		return 0, io.EOF
	}
	l.leido = true
	return copy(b, "contenido viejo"), nil
}

func (l *lectorTardio) Close() error { close(l.cerrado); return nil }

// TestCapturasDeLaVistaPrevia deja en SYTUE_CAPTURAS la vista previa de un texto con el
// «1 de 4» y la ficha de un PDF, a 1280 y a 360. Sin la variable no hace nada.
func TestCapturasDeLaVistaPrevia(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	s := &servicioVista{}
	for _, ancho := range []float32{1280, 360} {
		p := pantallaDePrueba(t, s.servidor(t))
		p.win.Resize(fyne.NewSize(ancho, 800))
		p.explor.Elementos, p.explor.Fase = carpetaVista(), Exito
		vp := p.pedirVista(p.explor.Elementos[1])
		guardar := func(nombre string) {
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("vista-%s-%d.png", nombre, int(ancho))))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, p.win.Canvas().Capture()); err != nil {
				t.Fatal(err)
			}
			_ = f.Close()
		}
		guardar("texto")
		vp.pasar(1)
		guardar("ficha")
		vp.d.Cerrar()
	}
}
