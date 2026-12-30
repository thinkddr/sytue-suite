// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// fotoDePrueba son cuatro cuartos: rojo y verde arriba, azul y amarillo abajo.
func fotoDePrueba() image.Image {
	im := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	for y := range 20 {
		for x := range 40 {
			c := color.NRGBA{R: 0xff, A: 0xff}
			switch {
			case x >= 20 && y >= 10:
				c.G = 0xff
			case x >= 20:
				c = color.NRGBA{G: 0xff, A: 0xff}
			case y >= 10:
				c = color.NRGBA{B: 0xff, A: 0xff}
			}
			im.SetNRGBA(x, y, c)
		}
	}
	return im
}

// conFoto maqueta un correo en el que «foto» es fotoDePrueba y lo demás no está.
func conFoto(html string, ancho float32, v tema.Variante, o OpcionesCorreo) *Maquetado {
	d := LeerCorreo(html, o)
	d.Imagenes = func(src string) image.Image {
		if src == "foto" {
			return fotoDePrueba()
		}
		return nil
	}
	return Maquetar(d, ancho, v)
}

// fotoDelCorreo es el correo pintado sobre `fondo`, a un punto por px.
func fotoDelCorreo(t *testing.T, m *Maquetado, an, al float32, fondo color.Color) image.Image {
	t.Helper()
	papel := canvas.NewRectangle(fondo)
	papel.Resize(fyne.NewSize(an, al))
	w := test.NewTempWindow(t, container.NewWithoutLayout(append([]fyne.CanvasObject{papel}, PintarProsa(m, tema.Claro)...)...))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(an, al))
	return w.Canvas().Capture()
}

func parecido(a color.Color, quiero uint32, tol float64) bool {
	c := color.NRGBAModel.Convert(a).(color.NRGBA)
	for i, v := range [3]uint8{c.R, c.G, c.B} {
		if math.Abs(float64(v)-float64(uint8(quiero>>(16-8*i)))) > tol {
			return false
		}
	}
	return true
}

// Un fondo cae donde en Chromium y con sus colores: los puntos de esta prueba se leyeron allí,
// con la misma imagen y el mismo estilo.
//
// VISTO EN ROJO: sin imagen en el fondo, todos los casos quedaban del color o en blanco.
func TestElFondoDeUnCorreoCaeDondeEnElNavegador(t *testing.T) {
	puntos := [6]image.Point{{X: 20, Y: 20}, {X: 90, Y: 5}, {X: 180, Y: 20}, {X: 58, Y: 45}, {X: 156, Y: 88}, {X: 35, Y: 55}}
	for _, c := range []struct {
		nom, css string
		son      [6]uint32
	}{
		{"cubre", `width:200px;height:200px;background:url(foto) center/cover`, [6]uint32{0xff0000, 0xff0000, 0x00ff00, 0xff0000, 0x00ff00, 0xff0000}},
		{"cabe", `width:200px;height:200px;background:#eee url(foto) center/contain no-repeat`, [6]uint32{0xeeeeee, 0xeeeeee, 0xeeeeee, 0xeeeeee, 0x00ff00, 0xff0000}},
		{"suelta", `width:200px;height:100px;background:#eee url(foto) no-repeat right 10px bottom 5px`, [6]uint32{0xeeeeee, 0xeeeeee, 0xeeeeee, 0xeeeeee, 0x0000ff, 0xeeeeee}},
		{"de lado", `width:200px;height:100px;background:#eee url(foto) repeat-x 5px 50%`, [6]uint32{0xeeeeee, 0xeeeeee, 0xeeeeee, 0xff0000, 0xeeeeee, 0xffff00}},
		{"medida", `width:200px;height:100px;background-color:#eee;background-image:url(foto);background-size:50% 50px;background-repeat:no-repeat;background-position:100% 0`, [6]uint32{0xeeeeee, 0xeeeeee, 0x00ff00, 0xeeeeee, 0xeeeeee, 0xeeeeee}},
		{"borde", `width:180px;height:80px;border:10px solid #000;background:url(foto) 0 0/100% 100%`, [6]uint32{0xff0000, 0x000000, 0x00ff00, 0xff0000, 0xffff00, 0x0000ff}},
		{"degradado", `width:200px;height:100px;background:linear-gradient(to right,#ff0000,#0000ff 50%,#00ff00)`, [6]uint32{0xca0034, 0x1800e7, 0x00cd31, 0x6a0095, 0x00906e, 0xa4005a}},
		{"diagonal", `width:200px;height:100px;background:linear-gradient(45deg,#ff0000,#0000ff)`, [6]uint32{0xaa0055, 0x62009d, 0x2200dd, 0x9f0060, 0x70008e, 0xbb0044}},
		{"esquina", `width:200px;height:100px;background:linear-gradient(to bottom right,#ff0000,#0000ff)`, [6]uint32{0xd70027, 0xbf0041, 0x71008d, 0xa00060, 0x2a00d4, 0xa1005d}},
		{"capas", `width:200px;height:100px;background:linear-gradient(rgba(0,0,0,0.5),rgba(0,0,0,0.5)),url(foto) 0 0/100% 100%`, [6]uint32{0x7f0000, 0x7f0000, 0x007f00, 0x7f0000, 0x7f7f00, 0x00007f}},
	} {
		m := conFoto(`<div style="`+c.css+`"></div>`, 300, tema.Claro, OpcionesCorreo{ColoresPropios: true})
		im := fotoDelCorreo(t, m, 300, 300, color.White)
		for i, p := range puntos {
			if es := im.At(p.X, p.Y); !parecido(es, c.son[i], 6) {
				t.Errorf("%s: en %v es %v y tocaba %06x", c.nom, p, es, c.son[i])
			}
		}
	}
}

// Las esquinas de una caja redonda recortan también su imagen, y un fondo más alto que una
// textura va en pedazos que casan.
func TestElFondoRedondoYElLargo(t *testing.T) {
	m := conFoto(`<div style="width:200px;height:100px;border-radius:40px;background:url(foto) 0 0/100% 100%"></div>`, 300, tema.Claro, OpcionesCorreo{})
	im := fotoDelCorreo(t, m, 300, 120, color.White)
	for _, p := range []image.Point{{X: 2, Y: 2}, {X: 197, Y: 2}, {X: 2, Y: 97}, {X: 197, Y: 97}} {
		if !parecido(im.At(p.X, p.Y), 0xffffff, 2) {
			t.Errorf("la esquina %v no está recortada: %v", p, im.At(p.X, p.Y))
		}
	}
	if !parecido(im.At(45, 3), 0xff0000, 2) || !parecido(im.At(3, 44), 0xff0000, 2) {
		t.Error("el recorte se come el lado")
	}

	m = conFoto(`<div style="width:20px;height:3000px;background:linear-gradient(#ff0000,#0000ff)"></div>`, 100, tema.Claro, OpcionesCorreo{})
	tiras := pintarAdornoCorreo(m.Adornos[0], tema.Claro)
	if len(tiras) != 3 {
		t.Fatalf("un fondo de 3000 px va en %d pedazos", len(tiras))
	}
	im = fotoDelCorreo(t, m, 100, 3000, color.White)
	for _, y := range []int{0, 1023, 1024, 1500, 2047, 2048, 2999} {
		azul := uint32(math.Round(float64(y) / 2999 * 255))
		if !parecido(im.At(10, y), (255-azul)<<16|azul, 3) {
			t.Errorf("en y=%d es %v", y, im.At(10, y))
		}
	}
}

// De noche, quien lleva una imagen en el fondo se queda con sus colores, con todo lo de dentro:
// si no, el blanco de su letra sería negro sobre la foto. Si la imagen no está —bloqueada— y
// debajo no hay color, es un texto como los demás.
func TestDeNocheElFondoConImagenGuardaSuLuz(t *testing.T) {
	blanco := color.NRGBA{0xff, 0xff, 0xff, 0xff}
	for _, c := range []struct {
		nom, css string
		suya     bool
	}{
		{"imagen", "background-image:url(foto)", true},
		{"atajo", "background:url(foto)", true},
		{"bloqueada", "background-image:url(otra)", false},
		{"bloqueada con color", "background-image:url(otra);background-color:#222222", true},
		{"color", "background:#222222", false},
		{"degradado", "background:linear-gradient(#222222,#444444)", false},
		{"degradado como imagen", "background-image:linear-gradient(#222222,#444444)", true},
	} {
		m := conFoto(`<div style="`+c.css+`"><p style="color:#ffffff">Hola</p></div><p style="color:#ffffff">fuera</p>`, 300, tema.Oscuro, OpcionesCorreo{ColoresPropios: true})
		if _, z := lineaCon(t, m, "Hola"); (z.estilo.tinta == blanco) != c.suya {
			t.Errorf("%s: la letra va de %v", c.nom, z.estilo.tinta)
		}
		if _, z := lineaCon(t, m, "fuera"); z.estilo.tinta == blanco {
			t.Errorf("%s: lo de fuera se ha quedado sin dar la vuelta", c.nom)
		}
	}
}

// `background-clip: text` pinta la letra con el fondo: sin él, lo que no puede ser es un bloque
// de color con la letra transparente.
func TestLaLetraRellenaDeSuFondo(t *testing.T) {
	m := conFoto(`<h1 style="background:linear-gradient(90deg,#0f766e,#f59e0b);background-clip:text;color:transparent">Oferta</h1>`, 300, tema.Claro, OpcionesCorreo{})
	if _, z := lineaCon(t, m, "Oferta"); z.estilo.tinta != (color.NRGBA{0x0f, 0x76, 0x6e, 0xff}) || len(m.Adornos) != 0 {
		t.Errorf("va de %v con %d fondos", z.estilo.tinta, len(m.Adornos))
	}
}

// Ni un azulejo de un punto, ni una medida disparatada, ni mil capas cuelgan el lector.
func TestUnFondoRetorcidoNoCuelga(t *testing.T) {
	for nom, css := range map[string]string{
		"azulejo mínimo": "height:9000px;background:url(foto);background-size:0.01px 0.01px",
		"cero":           "height:100px;background:url(foto);background-size:0 0",
		"enorme":         "height:100px;background:url(foto) 1e30px -1e30px/1e30px 1e30px",
		"nan":            "height:nanpx;width:infpx;background:url(foto) nanpx inf%/nan% nanpx",
		"alta":           "height:1e30px;background:url(foto)",
		"capas":          "height:100px;background-image:url(foto)" + strings.Repeat(",linear-gradient(#fff,#000)", 5000),
		"paradas":        "height:100px;background:linear-gradient(#fff" + strings.Repeat(",#000 1%,#fff nan%", 5000) + ")",
		"repetido":       "height:9000px;background:repeating-linear-gradient(33deg,#fff 0,#000 0.0001px)",
		"sin cerrar":     "height:100px;background:url(foto",
		"girado":         "height:100px;background:linear-gradient(1e300deg,#fff,#000)",
	} {
		empieza := time.Now()
		m := conFoto(`<div style="`+css+`">a</div>`, 326, tema.Claro, OpcionesCorreo{ColoresPropios: true})
		objs := PintarProsa(m, tema.Claro)
		if len(objs) > 200 {
			t.Errorf("%s: son %d objetos", nom, len(objs))
		}
		for _, o := range objs[:min(len(objs), 12)] { // los que se ven a la vez, y de sobra
			if r, ok := o.(*canvas.Raster); ok {
				r.Generator(int(min(2*r.Size().Width, 1e6)), int(min(2*r.Size().Height, 1e6)))
			}
		}
		if d := time.Since(empieza); d > 5*time.Second && !conRaza {
			t.Errorf("%s: tarda %v", nom, d)
		}
	}
}

// Un `<img>` lleva sus esquinas, su borde, su relleno y su fondo, solo en su renglón y dentro de
// una línea: el avatar redondo y la foto que encabeza una tarjeta. Los puntos se leyeron en
// Chromium.
//
// VISTO EN ROJO: salían cuadradas y sin nada alrededor.
func TestLaImagenDeUnCorreoLlevaSuCaja(t *testing.T) {
	puntos := [8]image.Point{{X: 2, Y: 2}, {X: 10, Y: 10}, {X: 60, Y: 20}, {X: 20, Y: 60}, {X: 197, Y: 2}, {X: 197, Y: 97}, {X: 78, Y: 78}, {X: 42, Y: 12}}
	for _, c := range []struct {
		nom, img string
		son      [8]uint32
	}{
		{"avatar", `width=80 height=80 style="border-radius:50%"`, [8]uint32{0xffffff, 0xffffff, 0x00ff00, 0x0000ff, 0xffffff, 0xffffff, 0xffffff, 0x00ff00}},
		{"avatar grande", `width=240 height=240 style="border-radius:50%;display:block"`, [8]uint32{0xffffff, 0xffffff, 0xff0000, 0xff0000, 0xffffff, 0x00ff00, 0xff0000, 0xffffff}},
		{"arriba", `style="width:200px;height:100px;border-radius:20px 20px 0 0;display:block"`, [8]uint32{0xffffff, 0xff0000, 0xff0000, 0x0000ff, 0xffffff, 0xffff00, 0x0000ff, 0xff0000}},
		{"marco", `style="width:60px;height:60px;border:5px solid #000;padding:5px;background:#eee;border-radius:50%"`, [8]uint32{0xffffff, 0xffffff, 0x00ff00, 0x0000ff, 0xffffff, 0xffffff, 0xffffff, 0x00ff00}},
		{"borde", `style="width:100px;height:50px;border:4px solid #000"`, [8]uint32{0x000000, 0xff0000, 0x00ff00, 0xffffff, 0xffffff, 0xffffff, 0xffffff, 0xff0000}},
	} {
		m := conFoto(`<img src=foto alt="" `+c.img+`>`, 300, tema.Claro, OpcionesCorreo{ColoresPropios: true})
		im := fotoDelCorreo(t, m, 300, 300, color.White)
		for i, p := range puntos {
			if es := im.At(p.X, p.Y); !parecido(es, c.son[i], 8) {
				t.Errorf("%s: en %v es %v y tocaba %06x", c.nom, p, es, c.son[i])
			}
		}
	}
}
