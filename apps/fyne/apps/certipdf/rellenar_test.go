// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// motorDeRelleno finge el motor con un documento de una página y sus campos: contesta el
// contenido y apunta cada operación de `/pdf/form` con sus datos.
type motorDeRelleno struct {
	campos []Campo
	idioma string
	titulo func() string // lo que tarde en contestar

	mu   sync.Mutex
	hizo []string
	ult  map[string]string
}

func (m *motorDeRelleno) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(1 << 20)
	switch r.URL.Path {
	case "/api/v1/pdf/content":
		huella := Huella{Idioma: m.idioma}
		if m.titulo != nil {
			huella.Titulo = m.titulo()
		}
		_ = json.NewEncoder(w).Encode(Contenido{
			Paginas: []Pagina{{Numero: 1, Ancho: 300, Alto: 400, Caja: Rect{0, 0, 300, 400}}}, Total: 1, Campos: m.campos, Huella: huella,
			Permisos: Permisos{RellenarCampos: true, Anotar: true, Imprimir: true},
		})
	case "/api/v1/pdf/form":
		m.mu.Lock()
		m.hizo = append(m.hizo, r.FormValue("op"))
		m.ult = map[string]string{}
		_ = json.Unmarshal([]byte(r.FormValue("valores")), &m.ult)
		m.mu.Unlock()
		_, _ = w.Write([]byte("%PDF-1.7 rellenado"))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// abrirFormulario abre el documento fingido en una ventana y espera a que esté.
func abrirFormulario(t *testing.T, m *motorDeRelleno) (*Pantalla, fyne.Window, chan struct{}) {
	t.Helper()
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	pdf := api.NewPDF(srv.URL, srv.URL, nil, nil)
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	listo := make(chan struct{}, 16)
	p.trasRed = func() { listo <- struct{}{} }
	p.Abrir(&Documento{pdf: pdf, ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-")})
	esperarRed(t, listo) // el contenido
	esperarRed(t, listo) // el primer lote, que el motor fingido no dibuja
	return p, w, listo
}

// cajaDeFormulario es un Drive privado con `testdata/formulario.pdf`, que se deja guardar: lo
// rellena y lo dibuja el motor del dispositivo.
//
// El formulario tiene uno de cada: texto en dos sitios (el segundo, en una hoja girada), un
// peine, varias líneas, un precio con formato y el total que lo suma, desplegables —uno, en
// el que también se escribe—, una lista de varias, casilla, botones de opción, «Borrar», una
// firma y un campo girado.
type cajaDeFormulario struct {
	privateDocumentData
	guardados atomic.Int32 // guarda otra gorrutina, y la prueba lo mira mientras espera
	falla     error
	copia     []byte
}

func (d *cajaDeFormulario) ReplaceFile(_ context.Context, f api.File, _ string, r io.Reader, _ int64) (api.File, error) {
	if d.falla != nil {
		return f, d.falla
	}
	datos, err := io.ReadAll(r)
	d.raw = datos
	d.guardados.Add(1)
	return f, err
}

// Upload guarda la copia que dejan las operaciones que no escriben encima.
func (d *cajaDeFormulario) Upload(_ context.Context, _, name, _ string, r io.Reader, _ int64) (api.File, error) {
	datos, err := io.ReadAll(r)
	d.copia = datos
	return api.File{ID: "copia", Name: name}, err
}

// Versions: tras un cambio se mira a cuál se podría volver, y aquí a ninguna.
func (d *cajaDeFormulario) Versions(context.Context, string, string) ([]api.DriveVersion, string, error) {
	return nil, "", nil
}

func abrirElFormulario(t *testing.T) (*Pantalla, fyne.Window, *cajaDeFormulario, chan struct{}) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "formulario.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	return abrirConMotor(t, raw)
}

// abrirConMotor abre ese PDF, de no más de cuatro páginas, desde un Drive privado que se deja
// guardar: lo lee, lo cambia y lo dibuja el motor de verdad.
func abrirConMotor(t *testing.T, raw []byte) (*Pantalla, fyne.Window, *cajaDeFormulario, chan struct{}) {
	t.Helper()
	caja := &cajaDeFormulario{privateDocumentData: privateDocumentData{raw: raw}}
	pdf, err := api.NewPDF("http://127.0.0.1:1", "http://127.0.0.1:1", nil, nil).WithPrivateDrive(caja)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := AbrirDocumento(t.Context(), pdf, "/PDF/Private.pdf")
	if err != nil {
		t.Fatal(err)
	}
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(func() { soltar(p, w) })
	w.Resize(fyne.NewSize(1280, 900))
	listo := make(chan struct{}, 64)
	p.trasRed = func() { listo <- struct{}{} }
	p.Atajos(w.Canvas())
	p.Abrir(doc)
	esperarRed(t, listo) // el contenido
	esperarRed(t, listo) // sus hojas
	return p, w, caja, listo
}

// zona es un campo de la página por su nombre; de los que están en varios sitios, el cual.
func zona(t *testing.T, p *Pantalla, nombre string, cual int) *campoHoja {
	t.Helper()
	for _, h := range p.hojas {
		for _, z := range h.campos {
			if z.x.Nombre == nombre {
				if cual == 0 {
					return z
				}
				cual--
			}
		}
	}
	t.Fatalf("no está el campo %q en la página", nombre)
	return nil
}

// TestCtrlSGuardaLasRespuestas: Ctrl+S guarda lo escrito en el formulario, y sin nada que
// guardar no toca el documento.
func TestCtrlSGuardaLasRespuestas(t *testing.T) {
	m := &motorDeRelleno{campos: []Campo{{Nombre: "nombre", Tipo: "texto", Valor: "Ana"}}}
	p, w, listo := abrirFormulario(t, m)
	p.Atajos(w.Canvas())
	p.abrirPanel(PanelCampos)
	p.atajos[fyne.KeyS]()
	if len(m.hizo) != 0 || p.Trabajando {
		t.Fatalf("sin cambios se mandó %v", m.hizo)
	}
	var campo *ui.Entrada
	todos(w.Content(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			campo = e
		}
	})
	w.Canvas().Focus(campo)
	campo.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	campo.TypedRune('!')
	p.atajos[fyne.KeyS]()
	esperarRed(t, listo)
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.hizo) != 1 || m.hizo[0] != "rellenar" || m.ult["nombre"] != "Ana!" {
		t.Errorf("se mandó %v con %v", m.hizo, m.ult)
	}
}

// teclear escribe en lo que tenga el foco.
func teclear(w fyne.Window, texto string) {
	for _, r := range texto {
		w.Canvas().Focused().TypedRune(r)
	}
}

func tecla(w fyne.Window, k fyne.KeyName) {
	w.Canvas().Focused().TypedKey(&fyne.KeyEvent{Name: k})
}

// enFoco es el campo de la página en el que se está, por su nombre.
func enFoco(p *Pantalla) string {
	for _, h := range p.hojas {
		for _, z := range h.campos {
			if z.abierto || z.Enfocado() {
				return z.x.Nombre
			}
		}
	}
	return ""
}

// esperarQue atiende las respuestas del motor hasta que pasa lo que se espera.
func esperarQue(t *testing.T, listo <-chan struct{}, que string, hecho func() bool) {
	t.Helper()
	plazo := time.Now().Add(plazoDeEspera)
	for !hecho() {
		if time.Now().After(plazo) {
			t.Fatalf("no llega a %s", que)
		}
		fyne.DoAndWait(func() {})
		select {
		case <-listo:
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func franjaDe(w fyne.Window, texto string) (hay bool) {
	todos(w.Content(), func(o fyne.CanvasObject) {
		if f, ok := o.(*franja); ok && f.texto == texto {
			hay = true
		}
	})
	return hay
}

// TestSeRellenaSobreLaPagina: se pulsa un campo de la página y se escribe en él; lo escrito
// se ve en sus otros sitios y en el panel, y Ctrl+S lo guarda en el PDF sin sacar del campo.
func TestSeRellenaSobreLaPagina(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	p.abrirPanel(PanelCampos)
	uno, otro := zona(t, p, "nombre", 0), zona(t, p, "nombre", 1)
	if franjaDe(w, "Hay respuestas sin guardar") {
		t.Error("dice que hay respuestas sin guardar antes de escribir nada")
	}
	test.Tap(uno)
	if enFoco(p) != "nombre" || !uno.abierto || otro.abierto {
		t.Fatalf("pulsar el campo no entra en él: foco en %q", enFoco(p))
	}
	teclear(w, " Pérez")
	if got := uno.de.Texto(); got != "Ana Pérez" {
		t.Errorf("se lee %q; se escribe detrás de lo que había", got)
	}
	if !otro.cambiado() || otro.r.visible(otro.x) != "Ana Pérez" {
		t.Error("el otro sitio del campo no se ha enterado")
	}
	var enPanel []string
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			enPanel = append(enPanel, e.Texto())
		}
	})
	if !slices.Contains(enPanel, "Ana Pérez") {
		t.Errorf("el panel lee %q", enPanel)
	}
	if !franjaDe(w, "Hay respuestas sin guardar") {
		t.Error("no dice que hay respuestas sin guardar")
	}
	if caja.guardados.Load() != 0 {
		t.Fatal("se ha guardado sin pedirlo")
	}

	p.atajos[fyne.KeyS]()
	teclear(w, "!") // mientras se guarda se sigue escribiendo
	esperarQue(t, listo, "guardar y volver a leer", func() bool {
		return caja.guardados.Load() == 1 && len(p.hojas[0].campos) > 0 && p.hojas[0].campos[0] != uno
	})
	c, err := p.doc.Contenido(t.Context())
	if err != nil || caja.guardados.Load() != 1 {
		t.Fatalf("guardado %d veces: %v", caja.guardados.Load(), err)
	}
	if i := slices.IndexFunc(c.Campos, func(x Campo) bool { return x.Nombre == "nombre" }); c.Campos[i].Valor != "Ana Pérez" {
		t.Errorf("el PDF guarda %q", c.Campos[i].Valor)
	}
	uno = zona(t, p, "nombre", 0)
	if !uno.abierto || uno.de.Texto() != "Ana Pérez!" {
		t.Errorf("al guardar se sale del campo o se pierde lo tecleado mientras: foco en %q", enFoco(p))
	}
	if !franjaDe(w, "Hay respuestas sin guardar") {
		t.Error("lo tecleado mientras se guardaba no consta como sin guardar")
	}
}

// TestAlGuardarSeSigueEscribiendo: al volver a leer el documento, el campo en el que se está sigue
// siendo el mismo, y el cursor, donde estaba. Lo que se teclea no borra ni desordena lo escrito.
func TestAlGuardarSeSigueEscribiendo(t *testing.T) {
	larga := "una nota que no cabe en un renglón del campo y se reparte en dos"
	for _, c := range []struct {
		nombre, campo, escribe string
		atras                  int
		mientras, despues      string
		quiero                 string
	}{
		{"al final", "nombre", " Pérez", 0, "", "!?", "Ana Pérez!?"},
		{"en medio", "nombre", " Pérez", 5, "", "de ", "Ana de Pérez"},
		{"y mientras se guarda", "nombre", " Pérez", 5, "d", "e ", "Ana de Pérez"},
		{"en varios renglones", "notas", larga, 4, "", "x", larga[:len(larga)-4] + "x" + larga[len(larga)-4:]},
	} {
		for _, donde := range []string{"en la página", "en el panel"} {
			t.Run(c.nombre+" "+donde, func(t *testing.T) {
				enPanel := donde == "en el panel"
				p, w, caja, listo := abrirElFormulario(t)
				p.abrirPanel(PanelCampos)
				if enPanel {
					w.Canvas().Focus(enElPanel(t, p, c.campo))
					tecla(w, fyne.KeyPageDown)
				} else {
					test.Tap(zona(t, p, c.campo, 0))
				}
				teclear(w, c.escribe)
				for range c.atras {
					tecla(w, fyne.KeyLeft)
				}
				antes := p.hojas[0]
				p.atajos[fyne.KeyS]()
				teclear(w, c.mientras)
				esperarQue(t, listo, "guardar y volver a leer", func() bool {
					return caja.guardados.Load() == 1 && p.hojas[0] != antes && len(p.hojas[0].campos) > 0
				})
				teclear(w, c.despues)
				x := zona(t, p, c.campo, 0).x
				if v := p.panel.respuestas().valor(x); v != c.quiero {
					t.Errorf("queda %q", v)
				}
				if dentro := enFoco(p) == c.campo; dentro == enPanel {
					t.Errorf("en la página se está en %q", enFoco(p))
				}
			})
		}
	}
}

// enElPanel es donde se escribe ese campo en el panel: van en el mismo orden.
func enElPanel(t *testing.T, p *Pantalla, nombre string) (f fyne.Focusable) {
	t.Helper()
	var enOrden []fyne.Focusable
	todos(p.panel.camposP.vista, func(o fyne.CanvasObject) {
		switch e := o.(type) {
		case *ui.Entrada:
			enOrden = append(enOrden, e)
		case *ui.AreaTexto:
			enOrden = append(enOrden, e)
		}
	})
	for _, x := range p.Contenido.Campos {
		if x.Tipo != "texto" && !x.Editable {
			continue
		}
		if x.Nombre == nombre {
			return enOrden[0]
		}
		enOrden = enOrden[1:]
	}
	t.Fatalf("el campo %q no está en el panel", nombre)
	return nil
}

// TestAlGuardarSeSigueDondeSeEste, aunque mientras se haya pasado a otro sitio. Al que se llega
// con el tabulador, con lo que hay seleccionado.
func TestAlGuardarSeSigueDondeSeEste(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	p.abrirPanel(PanelCampos)
	guardar := func(luego func()) {
		t.Helper()
		van, antes := caja.guardados.Load(), p.hojas[0]
		p.atajos[fyne.KeyS]()
		luego()
		esperarQue(t, listo, "guardar y volver a leer", func() bool {
			return caja.guardados.Load() == van+1 && p.hojas[0] != antes && len(p.hojas[0].campos) > 0
		})
	}
	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, " P")
	guardar(func() { w.Canvas().Focus(zona(t, p, "precio", 0)) })
	if z := zona(t, p, "precio", 0); enFoco(p) != "precio" || !z.abierto || z.de.SelectedText() != "10" {
		t.Errorf("tras pasar a «precio» se está en %q", enFoco(p))
	}
	teclear(w, "2")
	guardar(func() {
		test.Tap(zona(t, p, "nif", 0))
		teclear(w, "12")
	})
	teclear(w, "3")
	if v := zona(t, p, "nif", 0).de; v == nil || v.Texto() != "123" {
		t.Errorf("de lo que se escribe en otro mientras se guarda queda %v", p.panel.respuestas().cambios())
	}
	guardar(func() { test.Tap(zona(t, p, "sexo", 1)) })
	if !zona(t, p, "sexo", 1).Enfocado() || p.panel.respuestas().cambios()["sexo"] == "" {
		t.Errorf("de lo que se elige queda %v, y se está en %q", p.panel.respuestas().cambios(), enFoco(p))
	}

	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, "é")
	guardar(func() { w.Canvas().Focus(enElPanel(t, p, "nombre")) })
	if enFoco(p) != "" || ui.CampoDe(w.Canvas().Focused()) == nil {
		t.Errorf("tras pasar al panel, el teclado vuelve a la página: %q", enFoco(p))
	}

	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, "r")
	guardar(func() { w.Canvas().Unfocus() })
	if w.Canvas().Focused() != nil {
		t.Errorf("sin estar en ningún sitio, se acaba en %q", enFoco(p))
	}
}

// TestDeshacerloMientrasSeGuardaTambienCuenta: vuelve a poner lo que traía el documento, que ya no es
// lo que hay guardado.
func TestDeshacerloMientrasSeGuardaTambienCuenta(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, "!")
	antes := p.hojas[0]
	p.atajos[fyne.KeyS]()
	tecla(w, fyne.KeyBackspace)
	esperarQue(t, listo, "guardar y volver a leer", func() bool {
		return caja.guardados.Load() == 1 && p.hojas[0] != antes && len(p.hojas[0].campos) > 0
	})
	if z := zona(t, p, "nombre", 0); z.x.Valor != "Ana!" || z.de.Texto() != "Ana" || !p.HayRespuestas() {
		t.Errorf("guardado %q, queda %q; por guardar: %v", z.x.Valor, z.de.Texto(), p.panel.respuestas().cambios())
	}
}

// TestLoQueSeDejaAbiertoAlGuardarSigueValiendo: la lista de un desplegable no se cierra al volver a
// leer el documento, y es la del campo de antes.
func TestLoQueSeDejaAbiertoAlGuardarSigueValiendo(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, "bel")
	antes := zona(t, p, "talla", 0)
	for veces := range int32(2) { // y aunque se lea otra vez
		test.Tap(zona(t, p, "acepto", 0))
		hoja := p.hojas[0]
		p.atajos[fyne.KeyS]()
		if veces == 0 {
			test.Tap(antes)
		}
		esperarQue(t, listo, "guardar y volver a leer", func() bool {
			return caja.guardados.Load() == veces+1 && p.hojas[0] != hoja && len(p.hojas[0].campos) > 0
		})
	}
	antes.lista().AlElegir(slices.Index(antes.x.Opciones, "Grande") + 1)
	if v := p.panel.respuestas().cambios()["talla"]; v != "Grande" {
		t.Errorf("queda %q", v)
	}
}

// TestFirmarEnLaPaginaEsperaASuTurno: mientras se guarda se rellena, pero no se firma.
func TestFirmarEnLaPaginaEsperaASuTurno(t *testing.T) {
	p, _, _, _ := abrirElFormulario(t)
	for _, trabajando := range []bool{true, false} {
		p.Trabajando = trabajando
		test.Tap(zona(t, p, "firma", 0))
		if (p.dialogo == nil) != trabajando {
			t.Errorf("trabajando es %v, y el diálogo se ha abierto: %v", trabajando, p.dialogo != nil)
		}
	}
}

// TestSiGuardarVaAntesDeOtraCosaSeSigue: el documento se vuelve a leer dos veces.
func TestSiGuardarVaAntesDeOtraCosaSeSigue(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, "bel")
	tecla(w, fyne.KeyLeft)
	p.Aplicar(api.PDFCambio{Op: "metadatos", Datos: map[string]string{"titulo": "Impreso"}}, "", nil)
	esperarQue(t, listo, "guardar y cambiar el título", func() bool {
		return p.Error != "" || caja.guardados.Load() == 2 && !p.Trabajando && p.Contenido.Huella.Titulo == "Impreso"
	})
	teclear(w, "e")
	if z := zona(t, p, "nombre", 0); p.Error != "" || !z.abierto || z.de.Texto() != "Anabeel" {
		t.Errorf("se sigue en %q (%s)", enFoco(p), p.Error)
	}
}

// TestUnaLecturaAtrasadaNoVale: con dos cambios seguidos el documento se lee dos veces, y la primera
// puede llegar la última. O cuando ya se ha dejado el documento.
func TestUnaLecturaAtrasadaNoVale(t *testing.T) {
	for _, seDeja := range []bool{false, true} {
		var lecturas atomic.Int32
		soltar := make(chan struct{})
		p, _, listo := abrirFormulario(t, &motorDeRelleno{titulo: func() string {
			if lecturas.Add(1) != 2 {
				return "el de ahora"
			}
			<-soltar
			return "el de antes"
		}})
		p.cargar("")
		esperarQue(t, listo, "pedir la primera", func() bool { return lecturas.Load() == 2 })
		if seDeja {
			p.Cargar()
		} else {
			p.cargar("")
			esperarRed(t, listo) // el contenido
			esperarRed(t, listo) // sus hojas
		}
		close(soltar)
		esperarRed(t, listo)
		if seDeja != (p.Contenido == nil) || !seDeja && p.Contenido.Huella.Titulo != "el de ahora" {
			t.Errorf("se deja: %v, y se ve %+v", seDeja, p.Contenido)
		}
	}
}

// TestSiElDibujoTardaNoSeQuitaElSitio: los campos llegan con el dibujo de su página. Se vuelve al
// que se tenía si sigue ahí y entre tanto no se ha ido a otra parte.
func TestSiElDibujoTardaNoSeQuitaElSitio(t *testing.T) {
	for _, c := range []struct {
		nombre, quiero string
		cambia         func(*Contenido)
		luego          func(p *Pantalla, w fyne.Window)
	}{
		{"sin más", "nombre", nil, nil},
		{"si se ha ido", "", nil, func(p *Pantalla, w fyne.Window) { w.Canvas().Focus(enElPanel(t, p, "nif")) }},
		{"si en su sitio hay otro", "", func(c *Contenido) {
			c.Campos = slices.Clone(c.Campos)
			c.Campos[slices.IndexFunc(c.Campos, func(x Campo) bool { return x.Nombre == "nombre" })].Nombre = "otro"
		}, nil},
	} {
		p, w, _, _ := abrirElFormulario(t)
		p.abrirPanel(PanelCampos)
		test.Tap(zona(t, p, "nombre", 0))
		girado := *p.Contenido
		girado.Paginas = slices.Clone(girado.Paginas)
		girado.Paginas[0].Rotacion = 90
		if c.cambia != nil {
			c.cambia(&girado)
		}
		dibujo := p.imagenes[1]
		p.PonerContenido(&girado)
		if n := len(p.hojas[0].campos); n > 0 || dibujo == nil {
			t.Fatalf("ya están sus %d campos", n)
		}
		if c.luego != nil {
			c.luego(p, w)
		}
		p.ponerImagen(1, dibujo)
		if len(p.hojas[0].campos) == 0 || enFoco(p) != c.quiero {
			t.Errorf("%s: se acaba en %q", c.nombre, enFoco(p))
		}
	}
}

// TestElTabuladorRecorreLosCampos: en el orden del documento, sin parar en los que no se
// rellenan (el total y el de solo lectura) y de vuelta con Mayús.
func TestElTabuladorRecorreLosCampos(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	quiero := []string{"nombre", "nif", "notas", "precio", "talla", "ciudad", "idiomas", "acepto", "sexo", "sexo", "sexo", "borrar", "firma", "lomo", "nombre"}
	test.Tap(zona(t, p, "nombre", 0))
	ida := make([]string, 0, len(quiero))
	for range quiero {
		ida = append(ida, enFoco(p))
		if f, ok := w.Canvas().Focused().(fyne.Tabbable); ok && f.AcceptsTab() {
			t.Fatalf("%s se queda con el tabulador", enFoco(p))
		}
		w.Canvas().FocusNext()
	}
	if !slices.Equal(ida, quiero) {
		t.Errorf("va por %q", ida)
	}
	w.Canvas().Focus(zona(t, p, "precio", 0))
	w.Canvas().FocusPrevious()
	if enFoco(p) != "notas" {
		t.Errorf("con Mayús, de «precio» pasa a %q", enFoco(p))
	}
	w.Canvas().FocusPrevious()
	if enFoco(p) != "nif" {
		t.Errorf("y de «notas», a %q", enFoco(p))
	}
}

// TestEscapeDeshaceLoEscritoEnElCampo: la primera vez vuelve a lo que había al entrar, y la
// segunda sale.
func TestEscapeDeshaceLoEscritoEnElCampo(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	z := zona(t, p, "nombre", 0)
	test.Tap(z)
	teclear(w, "bel")
	tecla(w, fyne.KeyEscape)
	if z.de.Texto() != "Ana" || !z.abierto || p.HayRespuestas() {
		t.Errorf("Escape deja %q (abierto: %v)", z.de.Texto(), z.abierto)
	}
	tecla(w, fyne.KeyEscape)
	if z.abierto || w.Canvas().Focused() != nil {
		t.Error("la segunda vez no sale del campo")
	}
}

// TestLasCuentasSeEchanAlDejarElCampo: el total cambia al salir del precio, no a cada tecla,
// y el precio se lee con su formato; al volver a entrar se escribe el número a secas.
func TestLasCuentasSeEchanAlDejarElCampo(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	precio, total := zona(t, p, "precio", 0), zona(t, p, "total", 0)
	test.Tap(precio)
	teclear(w, "5")
	if total.cambiado() {
		t.Error("el total cambia antes de terminar de escribir")
	}
	test.Tap(total) // no se rellena: solo se sale del otro
	esperarRed(t, listo)
	if v := total.r.visible(total.x); v != "110,00 EUR" || !total.cambiado() || total.abierto {
		t.Errorf("el total se lee %q", v)
	}
	if v := precio.r.visible(precio.x); v != "105,00 EUR" {
		t.Errorf("el precio se lee %q", v)
	}
	test.Tap(precio)
	if v := precio.de.Texto(); v != "105" {
		t.Errorf("se vuelve a escribir en %q", v)
	}
	precio.r.descartar()
	if total.cambiado() || precio.cambiado() || precio.de.Texto() != "10" || p.HayRespuestas() {
		t.Error("descartar no vuelve a lo del documento")
	}
	if caja.guardados.Load() != 0 {
		t.Error("echar cuentas ha guardado el documento")
	}
}

// TestCasillasYOpcionesEnLaPagina: una casilla se marca y se desmarca; un botón de opción no
// se desmarca al pulsarlo otra vez, y las flechas pasan al de al lado.
func TestCasillasYOpcionesEnLaPagina(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	marcados := func(nombre string, n int) (out []bool) {
		for i := range n {
			z := zona(t, p, nombre, i)
			out = append(out, quedaMarcado(z.x, z.s, z.r.valor(z.x)))
		}
		return out
	}
	acepto := zona(t, p, "acepto", 0)
	test.Tap(acepto)
	if !marcados("acepto", 1)[0] || acepto.r.cambios()["acepto"] != "Yes" {
		t.Errorf("no se marca: %v", acepto.r.cambios())
	}
	teclear(w, " ")
	if marcados("acepto", 1)[0] || p.HayRespuestas() {
		t.Error("el espacio no la desmarca")
	}
	if got := marcados("sexo", 3); !slices.Equal(got, []bool{true, false, false}) {
		t.Fatalf("el documento trae %v", got)
	}
	for range 2 {
		test.Tap(zona(t, p, "sexo", 1))
		if got := marcados("sexo", 3); !slices.Equal(got, []bool{false, true, false}) {
			t.Errorf("al pulsar la segunda: %v", got)
		}
	}
	if zona(t, p, "sexo", 2).cambiado() || !zona(t, p, "sexo", 0).cambiado() {
		t.Error("se vuelve a dibujar una opción que sigue como estaba, o no la que se ha desmarcado")
	}
	tecla(w, fyne.KeyRight)
	if got := marcados("sexo", 3); !slices.Equal(got, []bool{false, false, true}) || !zona(t, p, "sexo", 2).Enfocado() {
		t.Errorf("la flecha derecha deja %v", got)
	}
	tecla(w, fyne.KeyDown)
	if got := marcados("sexo", 3); !slices.Equal(got, []bool{true, false, false}) {
		t.Errorf("y desde la última, a la primera: %v", got)
	}
}

// TestDesplegablesYListasEnLaPagina: se elige en la lista que se abre bajo el campo; en el que
// además deja escribir, también se escribe; y de una lista de varias se marcan varias.
func TestDesplegablesYListasEnLaPagina(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	r := p.panel.respuestas()
	talla := zona(t, p, "talla", 0)
	test.Tap(talla)
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("no se abre la lista")
	}
	tecla(w, fyne.KeyDown)
	tecla(w, fyne.KeyReturn)
	if got := r.cambios()["talla"]; got != "Grande" {
		t.Errorf("se elige %q", got)
	}
	ciudad := zona(t, p, "ciudad", 0)
	test.Tap(ciudad)
	teclear(w, "Ávila")
	if got := r.cambios()["ciudad"]; got != "Ávila" {
		t.Errorf("se escribe %q", got)
	}
	tecla(w, fyne.KeyDown)
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("la flecha abajo no abre sus opciones")
	}
	tecla(w, fyne.KeyDown)
	tecla(w, fyne.KeyReturn)
	if got := r.cambios()["ciudad"]; !slices.Contains(ciudad.x.Opciones, got) {
		t.Errorf("se elige %q de %q", got, ciudad.x.Opciones)
	}
	test.Tap(zona(t, p, "idiomas", 0))
	var casillas []*casillaNativa
	todos(w.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if c, ok := o.(*casillaNativa); ok {
			casillas = append(casillas, c)
		}
	})
	if len(casillas) != 4 || !casillas[1].marcada {
		t.Fatalf("hay %d casillas de 4 idiomas, o no marca el elegido", len(casillas))
	}
	test.Tap(casillas[3])
	if got := r.cambios()["idiomas"]; got != "Catalan\nGallego" {
		t.Errorf("quedan %q", got)
	}
}

// TestNoCabenMasLetrasDeLasQueAdmite: ni tecleadas ni pegadas.
func TestNoCabenMasLetrasDeLasQueAdmite(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	nif := zona(t, p, "nif", 0)
	test.Tap(nif)
	teclear(w, "12345678ZX")
	if got := nif.de.Texto(); got != "12345678Z" || nif.r.valor(nif.x) != got {
		t.Errorf("queda %q", got)
	}
}

// TestElBotonBorrarDelImpreso vuelve a los valores por defecto, sin guardar.
func TestElBotonBorrarDelImpreso(t *testing.T) {
	p, _, caja, _ := abrirElFormulario(t)
	test.Tap(zona(t, p, "borrar", 0))
	if got, hay := p.panel.respuestas().cambios()["nombre"]; !hay || got != "" || caja.guardados.Load() != 0 {
		t.Errorf("deja %v (guardado %d veces)", p.panel.respuestas().cambios(), caja.guardados.Load())
	}
}

// TestSeGuardaAntesDeNada: cambiar el documento o llevárselo guarda antes lo escrito.
func TestSeGuardaAntesDeNada(t *testing.T) {
	p, w, caja, listo := abrirElFormulario(t)
	test.Tap(zona(t, p, "nombre", 0))
	teclear(w, "bel")
	p.Aplicar(api.PDFCambio{Op: "metadatos", Datos: map[string]string{"titulo": "Impreso"}}, "", nil)
	esperarQue(t, listo, "guardar y cambiar el título", func() bool { return p.Error != "" || (caja.guardados.Load() == 2 && !p.Trabajando) })
	c, err := p.doc.Contenido(t.Context())
	if err != nil || p.Error != "" {
		t.Fatal(err, p.Error)
	}
	if c.Campos[0].Valor != "Anabel" || c.Huella.Titulo != "Impreso" {
		t.Errorf("queda %q, con el título %q", c.Campos[0].Valor, c.Huella.Titulo)
	}
}

// TestDondeNoSeRellenaSobreLaPagina: con otra herramienta, en un XFA dinámico y sin permiso.
func TestDondeNoSeRellenaSobreLaPagina(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	seVen := func() (n int) {
		todos(w.Content(), func(o fyne.CanvasObject) {
			if _, ok := o.(*campoHoja); ok {
				n++
			}
		})
		return n
	}
	if n := seVen(); n != 16 {
		t.Errorf("con la mano se ven %d campos", n)
	}
	p.barra.Herramienta = Lapiz
	p.Recomponer()
	if n := seVen(); n != 0 {
		t.Errorf("dibujando quedan %d campos que se comerían el trazo", n)
	}
	con := func(xfa string, pm Permisos) bool { return puedeRellenar(&Contenido{XFA: xfa, Permisos: pm}) }
	if con("dinamico", Permisos{RellenarCampos: true}) || con("", Permisos{SoloConClaveDeDueno: true}) {
		t.Error("se ofrece donde no se puede")
	}
	if !con("estatico", Permisos{}) || !con("", Permisos{SoloConClaveDeDueno: true, RellenarCampos: true}) {
		t.Error("no se ofrece donde se puede")
	}
}

// TestLoQueNoValeSeDiceEncimaDelCampo: el aviso no tapa lo que se escribe.
func TestLoQueNoValeSeDiceEncimaDelCampo(t *testing.T) {
	p, _, _, _ := abrirElFormulario(t)
	h, z := p.hojas[0], zona(t, p, "nif", 0)
	z.r.rechazar(&CampoRechazado{Campo: "nif", Aviso: "Falta la letra"})
	if len(h.avisos) != 1 {
		t.Fatalf("hay %d avisos", len(h.avisos))
	}
	a := h.avisos[0]
	if abajo := a.Position().Y + a.Size().Height; abajo > z.Position().Y || a.Position().X < z.Position().X-1 {
		t.Errorf("el aviso acaba en %v y el campo empieza en %v", abajo, z.Position())
	}
	z.r.poner(z.x, "12345678Z")
	if len(h.avisos) != 0 {
		t.Error("al cambiarlo sigue el aviso")
	}
}

// TestAbrirOtroPreguntaPorLasRespuestas: con algo sin guardar, abrir otro documento pregunta;
// cancelar lo deja como estaba y descartar sigue.
func TestAbrirOtroPreguntaPorLasRespuestas(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	boton := func(texto string) *ui.Boton {
		var b *ui.Boton
		if d := w.Canvas().Overlays().Top(); d != nil {
			todos(d, func(o fyne.CanvasObject) {
				if x, ok := o.(*ui.Boton); ok && x.Texto == texto {
					b = x
				}
			})
		}
		if b == nil {
			t.Fatalf("no pregunta con «%s»", texto)
		}
		return b
	}
	test.Tap(zona(t, p, "acepto", 0))
	antes := p.doc
	p.Abrir(&Documento{})
	test.Tap(boton("Cancelar"))
	if p.doc != antes || !p.HayRespuestas() {
		t.Error("cancelar no lo deja como estaba")
	}
	siguio := false
	if !p.PreguntarSiHayRespuestas(func() { siguio = true }) || siguio {
		t.Fatal("no pregunta la segunda vez")
	}
	test.Tap(boton("Descartar"))
	if !siguio || p.HayRespuestas() {
		t.Error("descartar no sigue")
	}
	if p.PreguntarSiHayRespuestas(nil) {
		t.Error("pregunta sin nada que guardar")
	}
}

// tintaDe cuenta los píxeles de un color, con holgura, donde está un campo.
func tintaDe(w fyne.Window, z fyne.CanvasObject, c color.NRGBA) (n int) {
	img, a := w.Canvas().Capture(), absoluta(z)
	b := image.Rect(int(a.X), int(a.Y), int(a.X+z.Size().Width), int(a.Y+z.Size().Height)).Intersect(img.Bounds())
	cerca := func(a, b uint8) bool { return max(a, b)-min(a, b) < 60 }
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			q := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			if cerca(q.R, c.R) && cerca(q.G, c.G) && cerca(q.B, c.B) {
				n++
			}
		}
	}
	return n
}

// TestLoCambiadoSeVeComoQuedara: con el color del documento, también en un campo girado, y
// lo que no se ha tocado sigue siendo el dibujo del documento.
func TestLoCambiadoSeVeComoQuedara(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	p.sinResaltar = true
	p.repintarCampos()
	azul, rojo := color.NRGBA{B: 153, A: 255}, color.NRGBA{R: 204, A: 255}
	for _, c := range []struct {
		nombre string
		cual   int
		valor  string
		tinta  color.NRGBA
	}{
		{"nif", 0, "88888888W", azul},
		{"notas", 0, "Una\ndos", azul},
		{"acepto", 0, "Yes", azul},
		{"sexo", 1, "F", azul},
		{"lomo", 0, "Lomo", azul},
		{"nombre", 1, "WWWW", rojo},
	} {
		z := zona(t, p, c.nombre, c.cual)
		p.asomar(z)
		if z.cambiado() {
			t.Errorf("%s consta como cambiado", c.nombre)
		}
		antes := tintaDe(w, z, c.tinta)
		z.r.poner(z.x, c.valor)
		if despues := tintaDe(w, z, c.tinta); despues < antes+20 {
			t.Errorf("%s: %d píxeles de tinta y luego %d", c.nombre, antes, despues)
		}
	}
	// Girado como la hoja: el nombre de la segunda ocupa más de alto que de ancho.
	z := zona(t, p, "nombre", 1)
	if z.giro() != 90 || z.Size().Height < z.Size().Width {
		t.Errorf("el de la hoja girada va a %d grados en %v", z.giro(), z.Size())
	}
	if g := zona(t, p, "lomo", 0).giro(); g != 270 {
		t.Errorf("el lomo va a %d grados", g)
	}
}

// TestElZoomLlevaLosCampos: están donde el dibujo a cualquier tamaño, y la letra crece con él.
func TestElZoomLlevaLosCampos(t *testing.T) {
	p, _, _, _ := abrirElFormulario(t)
	z := zona(t, p, "nombre", 0)
	for _, zoom := range []float64{1, 2} {
		p.Ajuste = AjusteLibre
		p.ponerZoom(zoom)
		p.Recomponer()
		x, y := float64(z.Position().X), float64(z.Position().Y)
		if math.Abs(x-150*zoom) > 0.5 || math.Abs(y-40*zoom) > 0.5 || math.Abs(float64(z.Size().Width)-250*zoom) > 0.5 {
			t.Errorf("a %v está en %v,%v y mide %v", zoom, x, y, z.Size())
		}
		if e := z.escalon("Ana"); math.Abs(float64(e.Tam)-11*zoom) > 0.01 {
			t.Errorf("a %v la letra va a %v", zoom, e.Tam)
		}
	}
}

// TestIrDesdeElPanelEntraEnElCampo: «Página 1» lleva a la hoja y deja escribir en él.
func TestIrDesdeElPanelEntraEnElCampo(t *testing.T) {
	p, w, _, _ := abrirElFormulario(t)
	p.abrirPanel(PanelCampos)
	var ir []*Accion
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if a, ok := o.(*Accion); ok && a.Texto == "Página 1" {
			ir = append(ir, a)
		}
	})
	test.Tap(ir[2])
	if enFoco(p) != "notas" {
		t.Errorf("deja el foco en %q", enFoco(p))
	}
	teclear(w, "x")
	if !p.HayRespuestas() {
		t.Error("no se escribe en él")
	}
}

// TestLasCuentasSonDeLoUltimo: lo que se elige de golpe echa las cuentas sin esperar a dejar
// el campo, una respuesta que llega tarde no pisa la de ahora, y se repinta solo quien se lee
// distinto.
func TestLasCuentasSonDeLoUltimo(t *testing.T) {
	talla := Campo{Nombre: "talla", Tipo: "desplegable", Opciones: []string{"S", "L"}}
	total := Campo{Nombre: "total", Tipo: "texto", Calculado: true, Valor: "0"}
	otro := Campo{Nombre: "otro", Tipo: "texto"}
	r := nuevoRelleno([]Campo{talla, total, otro, {Nombre: "ir", Tipo: "boton"}})
	var pedidas []map[string]string
	var contestar []func(formularioCalculado, error)
	r.calcular = func(d map[string]string, listo func(formularioCalculado, error)) {
		pedidas, contestar = append(pedidas, d), append(contestar, listo)
	}
	repintados := map[string]int{}
	for _, n := range []string{"talla", "total", "otro"} {
		r.enPagina[n] = append(r.enPagina[n], func() { repintados[n]++ })
	}
	r.poner(talla, "S")
	r.poner(talla, "L")
	if len(pedidas) != 2 || pedidas[1]["talla"] != "L" {
		t.Fatalf("al elegir pide %v", pedidas)
	}
	contestar[1](formularioCalculado{Valores: map[string]string{"total": "20"}, Visibles: map[string]string{"total": "20 €"}}, nil)
	if r.valor(total) != "20" || r.visible(total) != "20 €" || repintados["total"] != 1 || repintados["otro"] != 0 {
		t.Errorf("se lee %q (repintados: %v)", r.visible(total), repintados)
	}
	contestar[0](formularioCalculado{Valores: map[string]string{"total": "10"}}, nil)
	if r.valor(total) != "20" {
		t.Errorf("la respuesta de antes pisa la de ahora: %q", r.valor(total))
	}
	r.poner(otro, "a")
	if len(pedidas) != 2 {
		t.Error("echa cuentas a mitad de escribir")
	}
	r.dejar()
	r.dejar()
	if len(pedidas) != 3 {
		t.Errorf("al dejar el campo pide %d veces", len(pedidas)-2)
	}
	contestar[2](formularioCalculado{}, errors.New("sin red"))
	if r.rechazo != nil {
		t.Error("un fallo de red señala un campo")
	}
}

// TestSiNoSePuedenGuardarNoSeSigue: el cambio que venía detrás no se hace, quien lo pidió se
// entera y lo escrito sigue ahí.
func TestSiNoSePuedenGuardarNoSeSigue(t *testing.T) {
	p, _, caja, listo := abrirElFormulario(t)
	caja.falla = errors.New("sin sitio")
	test.Tap(zona(t, p, "acepto", 0))
	contesta, bien := false, true
	p.Aplicar(api.PDFCambio{Op: "metadatos", Datos: map[string]string{"titulo": "Impreso"}}, "", func(ok bool) { contesta, bien = true, ok })
	esperarQue(t, listo, "contestar", func() bool { return contesta })
	if bien || p.Error == "" || !p.HayRespuestas() || p.Trabajando {
		t.Errorf("bien: %v, error %q, siguen: %v", bien, p.Error, p.HayRespuestas())
	}
}

// Lo escrito y sin guardar se lleva bien con lo demás del visor: se imprime, no lo borra
// «Deshacer», y se ve y se rellena también con la vista girada y con otro papel.
func TestLoEscritoYSinGuardarConLaVista(t *testing.T) {
	var al atomic.Pointer[[]byte]
	imprimirPDF = func(_ string, datos []byte) error { al.Store(&datos); return nil }
	defer func() { imprimirPDF = ficheros.ImprimirDatos }()
	p, w, caja, listo := abrirElFormulario(t)
	p.panel.respuestas().poner(zona(t, p, "nombre", 0).x, "Berta Ruiz")

	p.vuelta = vuelta{dejada: 2, previa: 1}
	p.deshacer()
	if p.Aviso != p.t("pdf.fill.pending") || p.Trabajando || !p.HayRespuestas() || p.vuelta.previa != 1 {
		t.Fatalf("deshacer dice %q, trabajando: %v, siguen: %v", p.Aviso, p.Trabajando, p.HayRespuestas())
	}

	z := zona(t, p, "nombre", 0)
	antes := z.Size()
	se := func() (si bool) {
		todos(w.Content(), func(o fyne.CanvasObject) { si = si || o == fyne.CanvasObject(z) })
		return si
	}
	p.girarVista()
	// Al girar cambia el zoom: lo que se compara es la forma.
	if tam := z.Size(); !se() || z.giro() != 90 || math.Abs(float64(tam.Height/tam.Width-antes.Width/antes.Height)) > 0.01 {
		t.Errorf("girada: se ve %v, a %d grados, en %v (antes, %v)", se(), z.giro(), tam, antes)
	}
	z.pulsar()
	if e := z.editor.Size(); !z.abierto || e != fyne.NewSize(z.Size().Height, z.Size().Width) {
		t.Errorf("girada no se escribe derecho: abierto %v, en %v", z.abierto, e)
	}
	w.Canvas().Unfocus()
	p.ponerPapel(papelNoche)
	if z.fondo().R > 60 || z.tinta().R < 200 {
		t.Errorf("de noche va en %v sobre %v", z.tinta(), z.fondo())
	}
	if !p.HayRespuestas() || caja.guardados.Load() != 0 {
		t.Fatal("mirarlo de otro modo ha tocado lo escrito")
	}

	p.imprimirPaginas(map[string]string{"paginas": "1"})
	esperarQue(t, listo, "imprimir", func() bool { return al.Load() != nil && !p.Trabajando })
	doc, err := motor.LeerPDF(*al.Load())
	if err != nil {
		t.Fatal(err)
	}
	con := slices.ContainsFunc(doc.CamposDelFormulario(), func(x motor.CampoFormulario) bool { return x.Valor == "Berta Ruiz" })
	if caja.guardados.Load() != 1 || doc.NumPaginas() != 1 || !con {
		t.Errorf("guardado %d veces; en papel, %d páginas y lo escrito: %v", caja.guardados.Load(), doc.NumPaginas(), con)
	}
}

// Los campos con fuente propia en /DA se pintan y se editan con esa cara (remate, negrita,
// cursiva o ancho fijo).
func TestFuentesDADeLosCampos(t *testing.T) {
	p, _, _, _ := abrirElFormulario(t)
	c := *p.Contenido
	c.Campos = slices.Clone(c.Campos)
	i := slices.IndexFunc(c.Campos, func(x Campo) bool { return x.Nombre == "nombre" })
	c.Campos[i].Sitios = []SitioDeCampo{
		{Pagina: 0, Rect: Rect{50, 700, 260, 730}, Tamano: 12, Fuente: "Times-Bold", Negrita: true, Remate: true},
		{Pagina: 0, Rect: Rect{50, 650, 260, 680}, Tamano: 12, Fuente: "Courier", AnchoFijo: true},
	}
	p.PonerContenido(&c)
	serifBold := zona(t, p, "nombre", 0)
	mono := zona(t, p, "nombre", 1)
	p.panel.respuestas().poner(serifBold.x, "Hola")

	// Al dibujar sobre la hoja, cada sitio usa su propia FontSource (Times-Bold vs Courier).
	fuenteDe := func(z *campoHoja) fyne.Resource {
		var src fyne.Resource
		todos(z.dibujar(), func(o fyne.CanvasObject) {
			if tx, ok := o.(*canvas.Text); ok && tx.Text == "Hola" {
				src = tx.FontSource
			}
		})
		return src
	}
	f0, f1 := fuenteDe(serifBold), fuenteDe(mono)
	if f0 == nil || f1 == nil || f0 == f1 {
		t.Fatalf("fuentes dibujadas: serifBold=%v mono=%v", f0, f1)
	}
	// Al editar en su sitio, el editor aplica negrita / ancho fijo.
	serifBold.pulsar()
	if serifBold.de.Propia == nil || serifBold.de.Propia.Peso != ui.Negrita || serifBold.de.Propia.Mono {
		t.Errorf("serifBold editor: Propia=%+v", serifBold.de.Propia)
	}
	mono.pulsar()
	if mono.de.Propia == nil || mono.de.Propia.Peso != ui.Normal || !mono.de.Propia.Mono {
		t.Errorf("mono editor: Propia=%+v", mono.de.Propia)
	}
}

// En pantalla táctil las franjas y paneles de campos y texto usan el texto táctil en vez de
// hablar de Mayús o doble clic.
func TestFranjasTactilesCamposYTextos(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, w, _, _ := abrirElFormulario(t)
	elegir(p, CampoNuevo)
	if !franjaDe(w, p.t("pdf.field.hint.touch")) {
		t.Errorf("la franja de campos en táctil no enseña %q", p.t("pdf.field.hint.touch"))
	}
	elegir(p, EditarTexto)
	if !franjaDe(w, p.t("pdf.block.hint.touch")) {
		t.Errorf("la franja de textos en táctil no enseña %q", p.t("pdf.block.hint.touch"))
	}
	fyne.DoAndWait(func() { p.abrirPanel(PanelEditar) })
	hasta(t, func() bool { return !p.panel.editarP.cargando }) // antes solo dice que está mirando la página
	var diceTactil bool
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if q, ok := o.(*ui.Parrafo); ok && q.Texto == p.t("pdf.block.hint.touch") {
			diceTactil = true
		}
	})
	if !diceTactil {
		t.Errorf("el panel Editar en táctil no enseña %q", p.t("pdf.block.hint.touch"))
	}
}
