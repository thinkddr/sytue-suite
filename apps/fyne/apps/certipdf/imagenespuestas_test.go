// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/pdfsimple"
)

func pngLiso(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, ancho, alto))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// conImagenes son tres páginas: un logotipo arriba a la izquierda de todas y, en la primera,
// un escaneo en dos tiras.
func conImagenes(t *testing.T) []byte {
	t.Helper()
	w := pdfsimple.Nuevo()
	w.Texto("con imágenes", "F1", 12)
	raw := w.Bytes()
	leer := func() *motor.PDFDoc {
		t.Helper()
		doc, err := motor.LeerPDF(raw)
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	var err error
	if raw, err = motor.InsertarPaginasPDF(leer(), motor.Insercion{Tras: 1, Blancas: 2}); err != nil {
		t.Fatal(err)
	}
	poner := func(paginas []int, rect Rect, ancho, alto int) {
		t.Helper()
		if raw, err = motor.PonerImagenPDF(leer(), paginas, 0, rect, pngLiso(t, ancho, alto)); err != nil {
			t.Fatal(err)
		}
	}
	poner([]int{0, 1, 2}, Rect{100, 700, 200, 750}, 100, 50)
	poner([]int{0}, Rect{100, 400, 300, 500}, 200, 100)
	poner([]int{0}, Rect{100, 300, 300, 400}, 200, 100)
	return raw
}

func conHerramientaDeImagenes(t *testing.T) (*Pantalla, fyne.Window, *cajaDeFormulario, chan struct{}) {
	t.Helper()
	p, w, caja, listo := abrirConMotor(t, conImagenes(t))
	elegir(p, EditarImagenes)
	esperarQue(t, listo, "leer las imágenes", func() bool { return len(p.puestas.de[0]) == 3 })
	return p, w, caja, listo
}

// trasGuardar espera a que se guarde esa vez y se vuelvan a leer las imágenes.
func trasGuardar(t *testing.T, p *Pantalla, caja *cajaDeFormulario, listo <-chan struct{}, veces int32) {
	t.Helper()
	esperarQue(t, listo, "guardar y volver a leer", func() bool {
		v := p.losDeLaHerramienta()
		return caja.guardados.Load() == veces && !p.Trabajando && v.alLeer == nil && v.de[0] != nil
	})
	if p.Error != "" {
		t.Fatal(p.Error)
	}
}

func casiRect(a, b Rect) bool {
	return casiIgual(a[0], b[0]) && casiIgual(a[1], b[1]) && casiIgual(a[2], b[2]) && casiIgual(a[3], b[3])
}

func pulsarOpcion(t *testing.T, m *marcoMovil, rotulo string) {
	t.Helper()
	hay := false
	todos(m.opciones, func(o fyne.CanvasObject) {
		if b, ok := o.(*ui.BotonIcono); ok && b.Rotulo == rotulo {
			hay = true
			b.AlPulsar()
		}
	})
	if !hay {
		accionDe(t, m.opciones, rotulo).AlPulsar()
	}
}

// Se coge a la primera y se mueve; sigue elegida y con el teclado; y sin guardarse, vuelve.
func TestCogerUnaImagenYMoverla(t *testing.T) {
	p, w, caja, listo := conHerramientaDeImagenes(t)
	h := p.hojas[0]
	if len(h.puestas) != 3 || len(p.hojas[1].puestas) != 1 {
		t.Fatalf("se ven %d y %d", len(h.puestas), len(p.hojas[1].puestas))
	}
	desde := enHoja(p, 150, 720)
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 20)}, false)
	if h.marco == nil || !h.marco.cogido || len(h.marco.mangos()) != 8 {
		t.Fatal("no se coge")
	}
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 20)}, true)
	trasGuardar(t, p, caja, listo, 1)
	if im := p.puestas.de[0][0]; !casiRect(im.Rect, Rect{130, 680, 230, 730}) {
		t.Errorf("queda en %v", im.Rect)
	}
	if im := p.puestas.de[1][0]; !casiRect(im.Rect, Rect{100, 700, 200, 750}) {
		t.Errorf("la de la otra página se mueve a %v", im.Rect)
	}
	if p.Copia != "" || p.Aviso != "Imagen cambiada" {
		t.Errorf("copia %q, aviso %q", p.Copia, p.Aviso)
	}
	esperarQue(t, listo, "tener el teclado tras guardar", func() bool {
		h = p.hojas[0]
		return h.marco != nil && w.Canvas().Focused() == fyne.Focusable(h.marco)
	})
	if got := p.puestas.elegidas.ids; !slices.Equal(got, []string{p.puestas.de[0][0].ID}) {
		t.Errorf("sigue elegida %q", got)
	}
	caja.falla = errors.New("sin sitio")
	desde = enHoja(p, 150, 700)
	h.AlGesto(h, Gesto{Desde: desde, Hasta: alLado(desde, 30, 20)}, true)
	esperarQue(t, listo, "fallar", func() bool { return p.Error != "" })
	if h = p.hojas[0]; h.marco == nil || h.marco.cogido || p.puestas.alLeer != nil {
		t.Error("sin guardarse se queda donde se soltó")
	}
}

// Estirar por un lado, girar y cambiar de orden: la misma imagen sigue elegida aunque ya no se
// llame igual.
func TestCambiarUnaImagenElegida(t *testing.T) {
	p, _, caja, listo := conHerramientaDeImagenes(t)
	h := p.hojas[0]
	h.AlGesto(h, Gesto{Desde: enHoja(p, 150, 720), Hasta: enHoja(p, 150, 720)}, true)
	if p.Trabajando || h.marco == nil {
		t.Fatal("un clic la mueve, o no la elige")
	}
	h.marco.llevar(5, 50, 0)
	h.marco.guardar(false)
	trasGuardar(t, p, caja, listo, 1)
	if im := p.puestas.de[0][0]; !casiRect(im.Rect, Rect{100, 700, 250, 750}) {
		t.Fatalf("estirada queda en %v", im.Rect)
	}
	pulsarOpcion(t, p.hojas[0].marco, "Girar 90° a la derecha")
	trasGuardar(t, p, caja, listo, 2)
	if im := p.puestas.de[0][0]; !casiRect(im.Rect, Rect{150, 650, 200, 800}) {
		t.Fatalf("girada queda en %v", im.Rect)
	}
	pulsarOpcion(t, p.hojas[0].marco, "Traer al frente")
	trasGuardar(t, p, caja, listo, 3)
	if e := p.puestas.elegidas; len(e.ids) != 1 || e.ids[0] != p.puestas.de[0][2].ID || !casiRect(p.puestas.de[0][2].Rect, Rect{150, 650, 200, 800}) {
		t.Fatalf("al frente, sigue elegida %+v de %+v", e, p.puestas.de[0])
	}
	pulsarOpcion(t, p.hojas[0].marco, "Quitar")
	trasGuardar(t, p, caja, listo, 4)
	if len(p.puestas.de[0]) != 2 || len(p.puestas.elegidas.ids) != 0 || p.hojas[0].marco != nil || p.Aviso != "Imagen quitada" {
		t.Errorf("quitada: %+v, elegidas %+v, aviso %q", p.puestas.de[0], p.puestas.elegidas, p.Aviso)
	}
}

// Los botones de girar y voltear mandan cada uno lo suyo, y nada mientras se guarda.
func TestLasOpcionesDeUnaImagen(t *testing.T) {
	p, _, _, _ := conHerramientaDeImagenes(t)
	e := elegidos{pagina: 0, ids: []string{p.puestas.de[0][0].ID}}
	p.elegirObjetos(&p.puestas, e)
	m := p.hojas[0].marco
	p.Trabajando = true
	for _, rotulo := range []string{"Girar 90° a la izquierda", "Girar 90° a la derecha", "Voltear horizontalmente", "Voltear verticalmente", "Traer al frente", "Enviar al fondo", "Sustituir…", "Quitar"} {
		pulsarOpcion(t, m, rotulo)
	}
	if p.puestas.alLeer != nil {
		t.Error("cambia algo mientras se guarda")
	}
	p.Trabajando = false
	// Una que no se puede sacar de su sitio solo se cambia por otra o se quita.
	p.puestas.de[0][0].Fija = true
	fija := p.marcoDeObjetos(&p.puestas, p.hojas[0])
	if len(fija.mangos()) != 0 {
		t.Error("una fija se estira")
	}
	var botones []string
	todos(fija.opciones, func(o fyne.CanvasObject) {
		switch x := o.(type) {
		case *ui.BotonIcono:
			botones = append(botones, x.Rotulo)
		case *Accion:
			botones = append(botones, x.Texto)
		}
	})
	if !slices.Equal(botones, []string{"Sustituir…", "Quitar"}) {
		t.Errorf("de una fija se ofrece %q", botones)
	}
	// Una torcida no se estira por los lados.
	p.puestas.de[0][0].Fija, p.puestas.de[0][0].Torcida = false, true
	if n := len(p.marcoDeObjetos(&p.puestas, p.hojas[0]).mangos()); n != 4 {
		t.Errorf("una torcida tiene %d tiradores", n)
	}
	if p.marcoDeObjetos(&p.puestas, p.hojas[1]) != nil {
		t.Error("el marco sale también en la otra hoja")
	}
}

// Con Mayúsculas se eligen varias, que se mueven como una; y pulsar de nuevo suelta esa.
func TestElegirVariasImagenes(t *testing.T) {
	p, _, caja, listo := conHerramientaDeImagenes(t)
	h := p.hojas[0]
	ims := p.puestas.de[0]
	uno, otro := enHoja(p, 150, 450), enHoja(p, 150, 350)
	h.AlGesto(h, Gesto{Desde: uno, Hasta: uno}, true)
	for i, quiero := range []int{2, 1, 2} { // la suma, la suelta y la vuelve a sumar
		p.gestoSobreImagen(h, Gesto{Desde: otro, Hasta: otro}, false, true)
		p.gestoSobreImagen(h, Gesto{Desde: otro, Hasta: otro}, true, true)
		if n := len(p.puestas.elegidas.ids); n != quiero {
			t.Fatalf("a la vez %d hay %d elegidas", i+1, n)
		}
	}
	if got := p.puestas.elegidas.ids; !slices.Equal(got, []string{ims[1].ID, ims[2].ID}) {
		t.Fatalf("elegidas %q", got)
	}
	if h.marco.rect != (Rect{100, 300, 300, 500}) {
		t.Fatalf("el marco va de %v", h.marco.rect)
	}
	// El marco de las dos las tapa: un clic en una la suelta, pero solo con Mayúsculas.
	enElMarco := &fyne.PointEvent{Position: fyne.NewPos(float32(uno[0]*h.zoom), float32(uno[1]*h.zoom)).Subtract(h.marco.Position())}
	h.marco.Tapped(enElMarco)
	if len(p.puestas.elegidas.ids) != 2 {
		t.Fatal("un clic en el marco suelta una")
	}
	conTecla(t, &mayusculas, true)
	h.marco.Tapped(enElMarco)
	if got := p.puestas.elegidas.ids; !slices.Equal(got, []string{ims[2].ID}) {
		t.Fatalf("con Mayúsculas quedan %q", got)
	}
	mayusculas = func() bool { return false }
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{ims[1].ID, ims[2].ID}})
	h.AlGesto(h, Gesto{Desde: otro, Hasta: alLado(otro, 10, 0)}, true)
	trasGuardar(t, p, caja, listo, 1)
	ims = p.puestas.de[0]
	if !casiRect(ims[1].Rect, Rect{110, 400, 310, 500}) || !casiRect(ims[2].Rect, Rect{110, 300, 310, 400}) || len(p.puestas.elegidas.ids) != 2 {
		t.Errorf("quedan en %v y %v, elegidas %q", ims[1].Rect, ims[2].Rect, p.puestas.elegidas.ids)
	}
	// Una de otra página empieza de nuevo.
	if e := p.puestas.elegidas.con(1, "7"); e.pagina != 1 || !slices.Equal(e.ids, []string{"7"}) {
		t.Errorf("%+v", e)
	}
}

// «En todas» cambia el logotipo en las tres, y sigue marcado para lo siguiente.
func TestCambiarUnaImagenEnTodasLasPaginas(t *testing.T) {
	p, _, caja, listo := conHerramientaDeImagenes(t)
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{p.puestas.de[0][1].ID}})
	casilla := func() (c *casillaNativa) {
		todos(p.hojas[0].marco.opciones, func(o fyne.CanvasObject) {
			if x, ok := o.(*casillaNativa); ok {
				c = x
			}
		})
		return c
	}
	if casilla() != nil {
		t.Error("ofrece cambiarla en todas y solo está en una")
	}
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{p.puestas.de[0][0].ID}})
	casilla().Tapped(nil)
	if !p.puestas.enTodas {
		t.Fatal("la casilla no hace nada")
	}
	p.hojas[0].marco.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	p.hojas[0].marco.guardar(true)
	trasGuardar(t, p, caja, listo, 1)
	esperarQue(t, listo, "leer las otras páginas", func() bool { return len(p.puestas.de[1]) == 1 && len(p.puestas.de[2]) == 1 })
	for i := range 3 {
		if im := p.puestas.de[i][0]; !casiRect(im.Rect, Rect{101, 700, 201, 750}) {
			t.Errorf("en la página %d queda en %v", i+1, im.Rect)
		}
	}
	if p.Aviso != "Páginas cambiadas: 3 · Imagen cambiada" || !casilla().marcada {
		t.Errorf("aviso %q, casilla %v", p.Aviso, casilla().marcada)
	}
	p.elegirObjetos(&p.puestas, elegidos{})
	if p.puestas.enTodas {
		t.Error("al soltarla sigue «en todas»")
	}
	// En otra página, el mismo nombre es de otra.
	id := p.puestas.de[0][0].ID
	p.puestas.elegidas, p.puestas.enTodas = elegidos{pagina: 1, ids: []string{id}}, true
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{id}})
	if p.puestas.enTodas {
		t.Error("al elegir otra, en otra página, sigue «en todas»")
	}
}

// Sustituir pone el fichero en su sitio, y dibujar fuera de todas añade otra ahí.
func TestSustituirYAnadirImagenes(t *testing.T) {
	p, w, caja, listo := conHerramientaDeImagenes(t)
	defer func(f func(string, func([]byte))) { elegirImagen = f }(elegirImagen)
	titulos := []string{}
	elegirImagen = func(titulo string, hecho func([]byte)) {
		titulos = append(titulos, titulo)
		hecho(pngLiso(t, 30, 30))
	}
	p.elegirObjetos(&p.puestas, elegidos{pagina: 0, ids: []string{p.puestas.de[0][2].ID, p.puestas.de[0][1].ID}})
	pulsarOpcion(t, p.hojas[0].marco, "Sustituir…")
	trasGuardar(t, p, caja, listo, 1)
	ims := p.puestas.de[0]
	if len(ims) != 2 || !casiRect(ims[1].Rect, Rect{100, 300, 300, 500}) || p.Aviso != "Imagen sustituida" {
		t.Fatalf("queda %+v, aviso %q", ims, p.Aviso)
	}
	if got := p.puestas.elegidas.ids; !slices.Equal(got, []string{ims[1].ID}) {
		t.Errorf("elegida %q", got)
	}
	h := p.hojas[0]
	h.AlGesto(h, Gesto{Desde: enHoja(p, 400, 200), Hasta: enHoja(p, 460, 140)}, true)
	trasGuardar(t, p, caja, listo, 2)
	ims = p.puestas.de[0]
	if len(ims) != 3 || !casiRect(ims[2].Rect, Rect{400, 140, 460, 200}) || !slices.Equal(p.puestas.elegidas.ids, []string{ims[2].ID}) || p.Aviso != "Imagen añadida" {
		t.Fatalf("añadida: %+v, elegidas %+v, aviso %q", ims, p.puestas.elegidas, p.Aviso)
	}
	// El botón de la franja la pone en el centro de la página que se mira, y solo en ella.
	p.puestas.enTodas = true
	accionDe(t, w.Content(), "Insertar imagen…").AlPulsar()
	trasGuardar(t, p, caja, listo, 3)
	pag := p.hojas[0].pagina
	ims = p.puestas.de[0]
	if r := ims[len(ims)-1].Rect; len(ims) != 4 || p.puestas.enTodas || !casiIgual((r[0]+r[2])/2, pag.Ancho/2) || !casiIgual((r[1]+r[3])/2, pag.Alto/2) {
		t.Errorf("queda en %v", r)
	}
	if !slices.Equal(titulos, []string{"Sustituir…", "Insertar imagen", "Insertar imagen"}) {
		t.Errorf("se pide %q", titulos)
	}
}

// Escape y el atrás del sistema sueltan antes la imagen que la herramienta; con otra
// herramienta no queda nada elegido; y con el tabulador e Intro se eligen.
func TestSoltarLaImagenElegida(t *testing.T) {
	p, w, _, _ := conHerramientaDeImagenes(t)
	h := p.hojas[0]
	una := elegidos{pagina: 0, ids: []string{p.puestas.de[0][0].ID}}
	z := h.puestas[0].(*enlaceHoja)
	z.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !p.puestas.elegidas.son(una) || w.Canvas().Focused() != fyne.Focusable(h.marco) {
		t.Fatalf("Intro elige %+v, y el teclado queda en %T", p.puestas.elegidas, w.Canvas().Focused())
	}
	p.Tecla(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(p.puestas.elegidas.ids) != 0 || p.barra.Herramienta != EditarImagenes {
		t.Error("Escape suelta la herramienta antes que la imagen")
	}
	p.elegirObjetos(&p.puestas, una)
	if !p.atras() || len(p.puestas.elegidas.ids) != 0 || p.barra.Herramienta != EditarImagenes {
		t.Error("el atrás del sistema suelta la herramienta antes que la imagen")
	}
	p.elegirObjetos(&p.puestas, una)
	h.AlGesto(h, Gesto{Desde: enHoja(p, 500, 100), Hasta: enHoja(p, 500, 100)}, true)
	if len(p.puestas.elegidas.ids) != 0 || h.marco != nil {
		t.Error("un clic fuera no la suelta")
	}
	p.elegirObjetos(&p.puestas, una)
	if franja := p.t("pdf.image.hint"); !franjaDe(w, franja) {
		t.Error("no dice qué se puede hacer")
	}
	elegir(p, Mano)
	if len(p.puestas.elegidas.ids) != 0 || p.hojas[0].marco != nil || franjaDe(w, p.t("pdf.image.hint")) {
		t.Error("con la mano sigue elegida")
	}
	for _, o := range test.WidgetRenderer(p.hojas[0]).Objects() {
		if o == fyne.CanvasObject(z) {
			t.Error("con la mano se siguen viendo")
		}
	}
}

// motorDeImagenes finge un documento de nueve páginas con esos objetos, o una imagen en la
// segunda. Apunta de cuáles se piden y lo que se le manda cambiar, que nunca lo hace.
type motorDeImagenes struct {
	xfa     string
	suyos   []ObjetoPuesto
	pedidas atomic.Pointer[[]string]
	cambio  atomic.Pointer[string]
	falla   atomic.Bool
}

func (m *motorDeImagenes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(1 << 20)
	switch {
	case r.URL.Path == "/api/v1/pdf/content":
		c := Contenido{Total: 9, XFA: m.xfa, Permisos: Permisos{Anotar: true}}
		for i := range c.Total {
			c.Paginas = append(c.Paginas, Pagina{Numero: i + 1, Ancho: 300, Alto: 400, Caja: Rect{0, 0, 300, 400}})
		}
		_ = json.NewEncoder(w).Encode(c)
	case r.FormValue("cambio") != "":
		s := r.FormValue("cambio")
		m.cambio.Store(&s)
		w.WriteHeader(http.StatusBadGateway)
	case r.FormValue("op") == "imagenes" || r.FormValue("op") == "objetos":
		ya := append(slices.Clone(m.lista()), r.FormValue("paginas"))
		m.pedidas.Store(&ya)
		if m.falla.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		suyos := m.suyos
		if suyos == nil {
			suyos = []ObjetoPuesto{{ID: "x", Pagina: 1, Rect: Rect{0, 0, 10, 10}}}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{r.FormValue("op"): suyos})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (m *motorDeImagenes) lista() []string {
	if p := m.pedidas.Load(); p != nil {
		return *p
	}
	return nil
}

func abrirConImagenesFingidas(t *testing.T, m *motorDeImagenes) (*Pantalla, chan struct{}) {
	t.Helper()
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	p := NuevaPantalla(traductorES(t))
	w := ventanaSinRelleno(p.Objeto())
	t.Cleanup(w.Close)
	w.Resize(fyne.NewSize(1280, 800))
	listo := make(chan struct{}, 64)
	p.trasRed = func() { listo <- struct{}{} }
	p.Abrir(&Documento{pdf: api.NewPDF(srv.URL, srv.URL, nil, nil), ruta: "/PDF/a.pdf", fichero: api.File{Name: "a.pdf"}, datos: []byte("%PDF-")})
	esperarQue(t, listo, "el contenido", func() bool { return p.Contenido != nil })
	return p, listo
}

// Se piden las de alrededor, una sola vez, también si no hay ninguna o no se pueden leer.
func TestLasImagenesSePidenUnaVez(t *testing.T) {
	m := &motorDeImagenes{}
	p, listo := abrirConImagenesFingidas(t, m)
	p.pedirLoPuesto()
	elegir(p, EditarImagenes)
	p.pedirLoPuesto() // aún en camino
	esperarQue(t, listo, "leerlas", func() bool { return p.puestas.de[2] != nil })
	p.pedirLoPuesto()
	if len(p.puestas.de[1]) != 1 || len(p.puestas.de[0]) != 0 {
		t.Errorf("%+v", p.puestas.de)
	}
	m.falla.Store(true)
	dicho, avisar := false, p.trasRed
	p.trasRed = func() { // después, lo de las hojas, que aquí no se dibujan, pone otro error
		dicho = dicho || p.puestas.de[4] != nil && p.Error == p.t("pdf.edit.failed")
		avisar()
	}
	p.PaginaActual = 5
	p.pedirLoPuesto()
	esperarQue(t, listo, "decir que no", func() bool { return dicho })
	p.pedirLoPuesto()
	if got := m.lista(); !slices.Equal(got, []string{"1,2,3", "4,5,6,7"}) {
		t.Errorf("pide %q", got)
	}
	if len(p.puestas.de[1]) != 1 {
		t.Error("se olvidan las de antes")
	}
	// La que se acaba de cambiar se lee aunque ya se mire otra.
	p.olvidarLoPuesto()
	p.puestas.alLeer = &porElegir{pagina: 0, total: 1}
	p.pedirLoPuesto()
	esperarQue(t, listo, "leer la que se cambió", func() bool { return p.puestas.alLeer == nil })
	if got := m.lista(); got[len(got)-1] != "4,5,6,7,1" {
		t.Errorf("pide %q", got)
	}
}

// Las de un XFA dinámico salen de su plantilla: no están en el PDF.
func TestLasImagenesDeUnXFADinamicoNoSePiden(t *testing.T) {
	m := &motorDeImagenes{xfa: "dinamico"}
	p, _ := abrirConImagenesFingidas(t, m)
	elegir(p, EditarImagenes)
	if p.puestas.pidiendo != nil {
		t.Error("se piden")
	}
}

// Lo que se pidió del documento de antes no vale para el de ahora.
func TestLasImagenesDeOtroDocumentoNoSePonen(t *testing.T) {
	m := &motorDeImagenes{}
	p, listo := abrirConImagenesFingidas(t, m)
	elegir(p, EditarImagenes)
	p.barra.Herramienta = Mano // para que no se pidan las del nuevo
	p.puestas = objetosDelVisor{}
	p.versionTramos++
	esperarQue(t, listo, "la petición", func() bool { return len(m.lista()) == 1 })
	for range 40 {
		time.Sleep(5 * time.Millisecond)
		fyne.DoAndWait(func() {})
	}
	if len(p.puestas.de) > 0 {
		t.Errorf("se ponen las del documento de antes: %+v", p.puestas.de)
	}
}

// Los puestos que ocupan tras cada cambio son los que deja el motor.
func TestTrasElCambio(t *testing.T) {
	t.Parallel()
	for _, x := range []struct {
		puestos   []int
		total     int
		cambio    map[string]any
		sustituye bool
		quedan    []int
		hay       int
	}{
		{[]int{2, 0}, 4, map[string]any{"rect": 1}, false, []int{0, 2}, 4},
		{[]int{2, 0}, 4, map[string]any{"orden": "frente"}, false, []int{2, 3}, 4},
		{[]int{2, 3}, 4, map[string]any{"orden": "fondo"}, false, []int{0, 1}, 4},
		{[]int{2, 1}, 4, nil, true, []int{1}, 3},
		{[]int{2, 1}, 4, map[string]any{"quitar": true}, false, nil, 2},
	} {
		if quedan, hay := trasElCambio(x.puestos, x.total, x.cambio, x.sustituye); !slices.Equal(quedan, x.quedan) || hay != x.hay {
			t.Errorf("%+v: %v de %d", x, quedan, hay)
		}
	}
}

// El panel de editar dice cuántas hay y lleva a la herramienta.
func TestDelPanelALaHerramientaDeImagenes(t *testing.T) {
	e, w := panelEditarCon(t, analisisDePrueba())
	defer w.Close()
	accionDe(t, e.l.raiz, "Editar imágenes").AlPulsar()
	if p := e.l.pant; p.barra.Herramienta != EditarImagenes {
		t.Error("no coge la herramienta")
	}
}
