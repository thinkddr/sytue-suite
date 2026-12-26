// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/contrato"
)

// conFechaEImagen abre un impreso con una fecha y su hora, un texto y un campo de imagen.
func conFechaEImagen(t *testing.T) (*Pantalla, fyne.Window, chan struct{}) {
	t.Helper()
	doc, err := motor.LeerPDF(paginasDeTexto(1, "Solicitud"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := motor.AnadirCamposPDF(doc, []motor.CampoNuevo{
		{Nombre: "cita", Tipo: "texto", Rect: [4]float64{50, 300, 200, 320}, Valor: "24/12/2026 09:30", Formato: &motor.FormatoPuesto{Clase: "fecha", Patron: "dd/mm/yyyy HH:MM"}},
		{Nombre: "nota", Tipo: "texto", Rect: [4]float64{50, 250, 200, 270}},
		{Nombre: "foto", Tipo: "boton", Imagen: true, Rect: [4]float64{50, 100, 150, 150}},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, w, _, listo := abrirConMotor(t, raw)
	return p, w, listo
}

// atajo manda un atajo a lo que tenga el foco.
func atajo(w fyne.Window, k fyne.KeyName, m fyne.KeyModifier) {
	if f, ok := w.Canvas().Focused().(fyne.Shortcutable); ok {
		f.TypedShortcut(&desktop.CustomShortcut{KeyName: k, Modifier: m})
	}
}

// losDeAlLado son los botones que hay en las hojas junto a un campo.
func losDeAlLado(p *Pantalla) (out []*botonDeCampo) {
	for _, h := range p.hojas {
		for _, o := range h.avisos {
			if b, es := o.(*botonDeCampo); es {
				out = append(out, b)
			}
		}
	}
	return out
}

func TestLaFechaDeUnCampoSeEligeEnUnCalendario(t *testing.T) {
	p, w, _ := conFechaEImagen(t)
	z := zona(t, p, "cita", 0)
	if len(losDeAlLado(p)) != 0 {
		t.Error("el botón sale sin estar en el campo")
	}
	test.Tap(zona(t, p, "nota", 0))
	if len(losDeAlLado(p)) != 0 {
		t.Error("un texto cualquiera lleva calendario")
	}
	test.Tap(z)
	botones := losDeAlLado(p)
	if len(botones) != 1 || botones[0].Nombre != "Elegir la fecha en el calendario" {
		t.Fatalf("junto al campo hay %v", botones)
	}
	b := botones[0]
	if b.Position().X < z.Position().X+z.Size().Width {
		t.Error("tapa lo escrito teniendo sitio fuera")
	}
	// Al apretarlo el foco se va del campo, y tiene que seguir ahí para soltarlo.
	b.MouseDown(&desktop.MouseEvent{})
	w.Canvas().Unfocus()
	if z.abierto || !slices.Contains(losDeAlLado(p), b) {
		t.Fatal("se quita antes de soltarlo")
	}
	b.MouseUp(&desktop.MouseEvent{})
	test.Tap(b)
	// Se abre en el día escrito, y con las flechas se cambia de día y de mes.
	tecla(w, fyne.KeyRight)
	tecla(w, fyne.KeyDown)
	tecla(w, fyne.KeyReturn)
	if v := z.r.valor(z.x); v != "01/01/2027 09:30" || w.Canvas().Overlays().Top() != nil {
		t.Errorf("elegido, queda %q", v)
	}
	if z.r.firme["cita"] != "01/01/2027 09:30" {
		t.Error("no echa las cuentas con el día elegido")
	}
	if len(losDeAlLado(p)) != 0 {
		t.Error("el botón se queda puesto")
	}

	// Con el teclado, desde el campo; Escape cierra sin cambiar nada.
	test.Tap(z)
	atajo(w, fyne.KeyUp, fyne.KeyModifierAlt)
	atajo(w, fyne.KeyDown, fyne.KeyModifierControl)
	if w.Canvas().Overlays().Top() != nil {
		t.Error("se abre con otra tecla")
	}
	atajo(w, fyne.KeyDown, fyne.KeyModifierAlt)
	if w.Canvas().Overlays().Top() == nil {
		t.Fatal("Alt y flecha abajo no lo abren")
	}
	tecla(w, fyne.KeyLeft)
	tecla(w, fyne.KeyEscape)
	if w.Canvas().Overlays().Top() != nil || z.r.valor(z.x) != "01/01/2027 09:30" || !z.abierto {
		t.Errorf("Escape deja %q, dentro del campo: %v", z.r.valor(z.x), z.abierto)
	}
	atajo(w, fyne.KeyDown, fyne.KeyModifierAlt)
	tecla(w, fyne.KeyPageDown)
	tecla(w, fyne.KeyReturn)
	if z.de.Texto() != "01/02/2027 09:30" {
		t.Errorf("en el campo se lee %q", z.de.Texto())
	}
}

func TestConElDedoElBotonDelCampoMide44(t *testing.T) {
	p, _, _ := conFechaEImagen(t)
	defer ui.TactilDePrueba(true)()
	z := zona(t, p, "cita", 0)
	test.Tap(z)
	b := losDeAlLado(p)[0]
	if b.Size().Width < 44 || b.Size().Height < 44 {
		t.Errorf("mide %v", b.Size())
	}
	// Con el campo pegado al borde de la hoja, no se sale de ella.
	ancho, _ := MedidaPapel(z.h.vista(), z.h.zoom)
	z.s.Rect[2] = float64(ancho) / z.h.zoom
	z.h.ponerAvisos()
	if fin := b.Position().X + b.Size().Width; fin > ancho+0.5 {
		t.Errorf("acaba en %v, y la hoja en %v", fin, ancho)
	}
	b.TouchDown(nil)
	b.TouchCancel(nil)
	if b.apretado {
		t.Error("sigue apretado sin dedo")
	}
}

func TestElCalendarioEnElPanel(t *testing.T) {
	p, w, _ := conFechaEImagen(t)
	p.abrirPanel(PanelCampos)
	var botones []*ui.Boton
	todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
		if b, es := o.(*ui.Boton); es && b.Rotulo == "Elegir la fecha en el calendario" {
			botones = append(botones, b)
		}
	})
	if len(botones) != 1 {
		t.Fatalf("hay %d calendarios", len(botones))
	}
	w.Canvas().Focus(botones[0])
	tecla(w, fyne.KeyReturn)
	tecla(w, fyne.KeyRight)
	tecla(w, fyne.KeyReturn)
	if v := p.panel.respuestas().cambios()["cita"]; v != "25/12/2026 09:30" {
		t.Errorf("elegido, queda %q", v)
	}
}

// mitades es una imagen roja por la izquierda y azul por la derecha.
func mitades(ancho, alto int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			img.Set(x, y, color.NRGBA{R: 220, G: 30, B: 30, A: 255})
			if x >= ancho/2 {
				img.Set(x, y, color.NRGBA{R: 30, G: 30, B: 220, A: 255})
			}
		}
	}
	return img
}

func enPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestUnCampoDeImagenSeRellena(t *testing.T) {
	p, w, listo := conFechaEImagen(t)
	antes := elegirImagen
	defer func() { elegirImagen = antes }()
	var titulo string
	datos := enPNG(t, mitades(40, 40))
	elegirImagen = func(s string, f func([]byte)) { titulo = s; f(datos) }

	z := zona(t, p, "foto", 0)
	if z.AccessibilityLabel() != "foto: Elegir una imagen" || !z.Visible() {
		t.Errorf("vacío, es %q", z.AccessibilityLabel())
	}
	w.Canvas().Focus(z)
	if len(losDeAlLado(p)) != 0 || z.loQuePide(tema.Claro) == nil {
		t.Error("deja quitar la imagen que no tiene, o no la pide")
	}
	// tapa dice si, en un campo sin fondo, su dibujo esconde lo que hay debajo en la página.
	tapa := func() bool {
		z.s.Fondo = ""
		var fondo *canvas.Rectangle
		todos(z.dibujar(), func(o fyne.CanvasObject) {
			if f, es := o.(*canvas.Rectangle); es && fondo == nil {
				fondo = f
			}
		})
		_, _, _, opaco := fondo.FillColor.RGBA()
		return opaco != 0
	}
	test.Tap(z)
	r := p.panel.respuestas()
	esperarQue(t, listo, "verse la imagen", func() bool { return r.hayImagen(z.x) })
	if titulo != "Elegir una imagen" || !p.HayRespuestas() || len(losDeAlLado(p)) != 1 {
		t.Errorf("elegida con %q; por guardar: %v; botones: %d", titulo, p.HayRespuestas(), len(losDeAlLado(p)))
	}
	// En puntos: ancho, x e y dentro de su hueco, que es de 96 × 46.
	comoSeDibuja := func() (out [][3]float64) {
		todos(z, func(o fyne.CanvasObject) {
			if f, es := o.(*canvas.Image); es && f.Image != nil {
				en := func(v float32) float64 { return math.Round(float64(v) / z.h.zoom) }
				out = append(out, [3]float64{en(f.Size().Width), en(f.Position().X), en(f.Position().Y)})
			}
		})
		return out
	}
	if got := comoSeDibuja(); !slices.Equal(got, [][3]float64{{46, 25, 0}}) {
		t.Fatalf("la cuadrada se dibuja en %v", got)
	}
	// Se cambia por una apaisada sin quitarla antes, en un campo que las pone arriba.
	z.s.Imagen.Y = 1
	datos = enPNG(t, mitades(40, 10))
	cuadrada := r.imagenes["foto"]
	test.Tap(z)
	esperarQue(t, listo, "cambiarla", func() bool { return r.imagenes["foto"] != cuadrada })
	if got := comoSeDibuja(); !slices.Equal(got, [][3]float64{{96, 0, 0}}) {
		t.Fatalf("la apaisada se dibuja en %v", got)
	}
	if tapa() {
		t.Error("pinta de blanco lo que no hay que tapar")
	}
	p.asomar(z)
	if tintaDe(w, z, color.NRGBA{R: 220, G: 30, B: 30, A: 255}) == 0 || tintaDe(w, z, color.NRGBA{R: 30, G: 30, B: 220, A: 255}) == 0 {
		t.Error("no se ve antes de guardarla")
	}

	test.Tap(losDeAlLado(p)[0])
	if p.HayRespuestas() || len(losDeAlLado(p)) != 0 {
		t.Error("quitada la elegida, no queda nada que guardar")
	}
	test.Tap(z)
	esperarQue(t, listo, "verse otra vez", func() bool { return r.hayImagen(z.x) })
	guardar := func(mientras func()) {
		t.Helper()
		antes := p.Contenido
		p.guardarRespuestas()
		mientras()
		esperarQue(t, listo, "guardarla", func() bool { return p.Contenido != antes || p.Error != "" })
		if p.Error != "" {
			t.Fatal(p.Error)
		}
		esperarQue(t, listo, "verse sus campos", func() bool { return hayZona(p, "foto") })
	}
	guardar(func() {})
	if !traeImagen(campoLeido(t, p, "foto")) || p.HayRespuestas() {
		t.Error("el documento no la lleva, o sigue por guardar")
	}
	z = zona(t, p, "foto", 0)
	w.Canvas().Focus(z)
	if len(losDeAlLado(p)) != 1 {
		t.Error("al llegar a ella con el teclado no sale su botón")
	}
	if z.loQuePide(tema.Claro) != nil {
		t.Error("pide la imagen que ya trae")
	}
	tecla(w, fyne.KeyDelete)
	if !tapa() {
		t.Error("quitada, se sigue viendo la del documento")
	}
	if !z.cambiado() || p.panel.respuestas().hayImagen(z.x) {
		t.Error("Suprimir no la quita")
	}
	guardar(func() { p.panel.respuestas().ponerImagen(z.x, cuadrada) })
	if traeImagen(campoLeido(t, p, "foto")) {
		t.Error("el documento la sigue llevando")
	}
	if p.panel.respuestas().imagenes["foto"] != cuadrada {
		t.Error("la elegida mientras se guardaba no sigue por guardar")
	}
	// Y si se quita mientras se guarda, habrá que quitarla del documento.
	mandada := p.panel.respuestas()
	guardar(func() { mandada.ponerImagen(z.x, nil) })
	if im, hay := p.panel.respuestas().imagenes["foto"]; !hay || im != nil || !traeImagen(campoLeido(t, p, "foto")) {
		t.Errorf("la quitada mientras se guardaba queda en %v, %v", im, hay)
	}
	// Lo que se elige desde un control de antes de leerlo va a lo de ahora.
	mandada.ponerImagen(z.x, cuadrada)
	if p.panel.respuestas().imagenes["foto"] != cuadrada {
		t.Error("la elegida desde lo de antes se pierde")
	}
	p.panel.respuestas().descartar()

	// La que llega cuando ya se ha abierto otro documento no es para él.
	x := z.x
	elegirImagen = func(_ string, f func([]byte)) {
		p.doc = &Documento{}
		f(datos)
	}
	p.elegirImagenDe(x)
	elegirImagen = func(_ string, f func([]byte)) { f(datos) }
	x.Nombre = "otra"
	p.elegirImagenDe(x)
	esperarQue(t, listo, "la otra", func() bool { return p.panel.respuestas().imagenes["otra"] != nil })
	if p.panel.respuestas().imagenes["foto"] != nil {
		t.Error("pone la imagen en un documento que no es el suyo")
	}
}

func TestUnaImagenQueNoSeLeeSeDiceEnSuCampo(t *testing.T) {
	p, _, listo := conFechaEImagen(t)
	antes := elegirImagen
	defer func() { elegirImagen = antes }()
	elegirImagen = func(_ string, f func([]byte)) { f([]byte("hola")) }
	z := zona(t, p, "foto", 0)
	test.Tap(z)
	esperarQue(t, listo, "decirlo", func() bool { return p.panel.problemaDeCampo(z.x) != "" })
	if got := p.panel.problemaDeCampo(z.x); got != "No se pudo leer la imagen" || p.HayRespuestas() {
		t.Errorf("dice %q; por guardar: %v", got, p.HayRespuestas())
	}
}

func TestLaImagenEnElPanel(t *testing.T) {
	p, _, listo := conFechaEImagen(t)
	antes := elegirImagen
	defer func() { elegirImagen = antes }()
	datos := enPNG(t, mitades(40, 20))
	elegirImagen = func(_ string, f func([]byte)) { f(datos) }
	p.abrirPanel(PanelCampos)
	hay := func(rotulo string) (a *Accion) {
		todos(p.panel.Objeto(), func(o fyne.CanvasObject) {
			if x, es := o.(*Accion); es && x.Texto == rotulo {
				a = x
			}
		})
		return a
	}
	if hay("Eliminar imagen") != nil {
		t.Error("deja quitar la que no hay")
	}
	test.Tap(hay("Elegir una imagen"))
	esperarQue(t, listo, "poder quitarla", func() bool { return hay("Eliminar imagen") != nil })
	test.Tap(hay("Eliminar imagen"))
	if hay("Eliminar imagen") != nil || p.HayRespuestas() {
		t.Error("no se quita")
	}
	test.Tap(hay("Elegir una imagen"))
	esperarQue(t, listo, "verse", func() bool { return p.HayRespuestas() })
	p.panel.respuestas().descartar()
	if p.HayRespuestas() || hay("Eliminar imagen") != nil {
		t.Error("descartar la deja")
	}
}

// La foto de un móvil no cabe y viene girada: se manda más pequeña, y derecha.
func TestUnaFotoGrandeSeReduceDerecha(t *testing.T) {
	img := mitades(2400, 1600)
	for y := range 1600 {
		for x := range 2400 {
			c := img.NRGBAAt(x, y)
			c.G = uint8(rand.IntN(60)) //nolint:gosec // ruido, para que pese
			img.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	im, err := leerImagenDeCampo(contrato.ConExif(b.Bytes(), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 6, nil))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(im.datos); n > motor.MaxOperationFileBytes || n < motor.MaxOperationFileBytes/8 {
		t.Errorf("pesa %d", n)
	}
	mandada, _, err := image.Decode(bytes.NewReader(im.datos))
	if err != nil {
		t.Fatal(err)
	}
	m := mandada.Bounds()
	if m != im.vista.Bounds() || m.Dy()*2 != m.Dx()*3 {
		t.Fatalf("queda de %v, y se ve de %v", m, im.vista.Bounds())
	}
	// Con un cuarto de vuelta, lo de la izquierda queda arriba.
	if r, _, az, _ := mandada.At(m.Dx()/2, m.Dy()/4).RGBA(); r < az {
		t.Error("no está derecha")
	}
	if _, err := leerImagenDeCampo([]byte("hola")); err == nil {
		t.Error("lee lo que no es una imagen")
	}
}

// «Fecha» e «Imagen» se eligen como tipo al dibujar el campo.
func TestSeCreanCamposDeFechaYDeImagen(t *testing.T) {
	p, _, caja, listo := conHerramientaDeCampos(t)
	p.Idioma = "es"
	p.tipoCampo = "fecha"
	p.marcarCampo(0, Rect{400, 60, 500, 80})
	contestar(t, p, "alta")
	p.tipoCampo = "imagen"
	p.marcarCampo(0, Rect{400, 100, 500, 200})
	contestar(t, p, "retrato")
	if len(p.camposNuevos) != 2 {
		t.Fatalf("queda por contestar algo: %+v", p.camposNuevos)
	}
	p.crearCampos()
	esperarQue(t, listo, "la copia", func() bool { return p.Copia != "" })
	p, _, _, _ = abrirConMotor(t, caja.copia)
	if x := campoLeido(t, p, "alta"); !eligeDia(x) || x.Formato.Patron != "dd/mm/yyyy" {
		t.Errorf("la fecha queda %+v", x)
	}
	if x := campoLeido(t, p, "retrato"); !deImagen(x) || x.Sitios[0].Accion.Hace != "imagen" {
		t.Errorf("la imagen queda %+v", x)
	}
	d := dialogoDe(t, p, "retrato")
	if s := selectorDe(t, d.a, "Al pulsarlo"); s.Opciones[s.Elegida] != "Elegir una imagen" {
		t.Error("sus propiedades no dicen que pide una imagen")
	}
}
