// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// escenaDePrueba es un dibujo de 400 × 200 con una de cada: una caja roja con su texto, un
// óvalo azul girado dentro de un grupo, una imagen verde, un conector y un renglón con emoji,
// que la fuente de la casa no trae.
func escenaDePrueba(t *testing.T) *escena.Escena {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 4, 2))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+1], img.Pix[i+3] = 0xff, 0xff
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	e, err := escena.Leer(`{"v":1,"ancho":400,"alto":200,"titulo":"Plano","capas":[{"id":"c1","nombre":"Capa 1","visible":true,"nodos":[
		{"id":"r","tipo":"forma","forma":"rect","x":20,"y":20,"w":100,"h":60,"texto":"Muelle","estilo":{"relleno":"#FF0000","trazo":"#000000"}},
		{"id":"g","tipo":"grupo","x":160,"y":10,"w":80,"h":80,"rot":90,"hijos":[{"id":"o","tipo":"forma","forma":"ellipse","x":0,"y":30,"w":80,"h":20,"estilo":{"relleno":"#0000FF","grosor":0}}]},
		{"id":"i","tipo":"imagen","x":280,"y":20,"w":80,"h":80,"href":"data:image/png;base64,` + base64.StdEncoding.EncodeToString(b.Bytes()) + `"},
		{"id":"k","tipo":"conector","trazado":"straight","desde":{"nodo":"r"},"hasta":{"x":70,"y":180},"flechaFin":true},
		{"id":"t","tipo":"texto","x":160,"y":120,"w":200,"h":40,"tamTexto":24,"texto":"😀 مرحبا"},
		{"id":"z","tipo":"forma","forma":"hexagon","x":280,"y":110,"w":90,"h":70}
	]},{"id":"c2","nombre":"Oculta","visible":false,"nodos":[{"id":"x","tipo":"forma","forma":"rect","x":0,"y":0,"w":400,"h":200,"estilo":{"relleno":"#00FFFF"}}]}]}`)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func guardarPNG(t *testing.T, img image.Image, variable string) {
	t.Helper()
	if ruta := os.Getenv(variable); ruta != "" {
		var b bytes.Buffer
		_ = png.Encode(&b, img)
		if err := os.WriteFile(ruta, b.Bytes(), 0o600); err != nil { //nolint:gosec // la ruta la pone quien lanza la captura
			t.Fatal(err)
		}
	}
}

// TestLaEscenaSePintaComoLaWeb: cada objeto en su sitio y con su color, por encima o por
// debajo según su orden; lo de una capa oculta no se ve, y lo que no tiene color va con la
// tinta que se dé.
func TestLaEscenaSePintaComoLaWeb(t *testing.T) {
	test.NewTempApp(t)
	img := pintarEscena(escenaDePrueba(t), color.NRGBA{A: 0xff}, 800, 400)
	guardarPNG(t, img, "SYTUE_CAPTURA_ESCENA")
	en := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(img.At(2*x, 2*y)).(color.NRGBA) }
	for _, c := range []struct {
		nombre string
		x, y   int
		quiero color.NRGBA
	}{
		{"la caja", 30, 30, color.NRGBA{R: 0xff, A: 0xff}},
		{"el óvalo, girado con su grupo", 200, 20, color.NRGBA{B: 0xff, A: 0xff}},
		{"donde estaría el óvalo sin girar", 168, 50, color.NRGBA{}},
		{"la imagen", 320, 60, color.NRGBA{G: 0xff, A: 0xff}},
		{"la imagen no se deforma", 320, 30, color.NRGBA{}},
		{"el conector", 70, 130, color.NRGBA{A: 0xff}},
		{"fuera, transparente", 395, 195, color.NRGBA{}},
	} {
		if got := en(c.x, c.y); got != c.quiero {
			t.Errorf("%s: en (%d, %d) hay %v; quiero %v", c.nombre, c.x, c.y, got, c.quiero)
		}
	}
	// El hexágono sin color va con la tinta tenue.
	if got := en(325, 145); got.A < 0x10 || got.A > 0x18 {
		t.Errorf("el relleno sin color es %v; quiero la tinta al 8 %%", got)
	}
	tinta := func(x0, y0, x1, y1 int) (n int) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if c := en(x, y); c.A > 0x80 && c.R < 0x40 && c.G < 0x40 && c.B < 0x40 {
					n++
				}
			}
		}
		return n
	}
	if n := tinta(45, 40, 95, 60); n < 20 {
		t.Errorf("el texto de la caja no se ve (%d píxeles de tinta)", n)
	}
	if n := tinta(185, 120, 260, 150); n < 20 {
		t.Errorf("el renglón que no está en la fuente de la casa no se ve (%d píxeles de tinta)", n)
	}
}

// TestElDibujoSePintaDesdeSuEscena: en el folio manda la escena, no el PNG de respaldo ni el
// SVG que traiga dentro, que puede ser viejo o haberlo escrito cualquiera.
func TestElDibujoSePintaDesdeSuEscena(t *testing.T) {
	test.NewTempApp(t)
	d := rico.Dibujo{ID: "d1", Escena: escenaDePrueba(t), Etiqueta: "Dibujo", Respaldo: pngRojo(t, 8, 4)}
	bloque := strings.Replace(d.HTML(), "</svg>", `<rect width="400" height="200" fill="#FF0000"/></svg>`, 1)
	f := folioCon(t, `<p>Antes</p>`+bloque+`<p>Después</p>`)
	c := f.cajas[1]
	if abs(c.alto-c.ancho/2) > 0.01 {
		t.Fatalf("la caja del dibujo mide %v × %v y es de medio ancho de alto", c.ancho, c.alto)
	}
	img, en := capturaFolio(t, f, "SYTUE_CAPTURA_DIBUJO_ESCENA")
	tono := func(x, y float32) [3]uint32 {
		px, py := en(c.izq+c.ancho*x/400, c.y+c.alto*y/200)
		r, g, b, _ := img.At(px, py).RGBA()
		return [3]uint32{r >> 8, g >> 8, b >> 8}
	}
	for _, p := range []struct {
		nombre string
		x, y   float32
		quiero [3]uint32
	}{{"la caja", 30, 30, [3]uint32{0xff, 0, 0}}, {"la imagen", 320, 60, [3]uint32{0, 0xff, 0}}, {"el fondo", 390, 10, [3]uint32{0xff, 0xff, 0xff}}} {
		if got := tono(p.x, p.y); got != p.quiero {
			t.Errorf("%s: %v; quiero %v", p.nombre, got, p.quiero)
		}
	}
}

// TestElRespaldoDelDibujoEsUnPNG: el que leen los exportadores del servicio, al doble y sin
// pasar del tope.
func TestElRespaldoDelDibujoEsUnPNG(t *testing.T) {
	test.NewTempApp(t)
	for _, c := range []struct{ ancho, alto, w, h float64 }{{400, 200, 800, 400}, {4000, 100, 4096, 102}} {
		e := *escenaDePrueba(t)
		e.Ancho, e.Alto = c.ancho, c.alto
		s, ok := strings.CutPrefix(respaldoPNG(&e), "data:image/png;base64,")
		if !ok {
			t.Fatalf("no es un PNG: %.40s", s)
		}
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(b))
		if err != nil || float64(cfg.Width) != c.w || float64(cfg.Height) != c.h {
			t.Errorf("mide %d × %d (%v); quiero %v × %v", cfg.Width, cfg.Height, err, c.w, c.h)
		}
	}
}

// TestNingunaParteSeSaleDeSuCaja: cada objeto se rasteriza solo en su recuadro, así que lo que
// se saliera se vería cortado. Se pinta cada parte suelta sobre todo el lienzo y no puede haber
// tinta fuera de su caja, salvo el píxel del suavizado; y a trozos sale lo mismo que entero.
func TestNingunaParteSeSaleDeSuCaja(t *testing.T) {
	const w, h = 640, 400
	gordo, media := 14.0, 0.5
	trazo := &escena.Estilo{Trazo: "#000000", Grosor: &gordo}
	e := escena.Vacia(w, h, "Capa 1")
	e.Fondo = "#FFEEDD"
	for i, f := range []string{"rect", "ellipse", "triangle", "diamond", "pentagon", "hexagon", "star", "cylinder", "callout"} {
		e = escena.Agregar(e, "capa1", &escena.Nodo{
			ID: "f" + f, Tipo: escena.Forma, Forma: f, X: float64(30 + i*66), Y: 30, W: 50, H: 60, Rot: float64(i * 17), Estilo: trazo,
			Texto: "Un rótulo que no cabe dentro",
		})
	}
	for _, n := range []*escena.Nodo{
		{ID: "l", Tipo: escena.Linea, X1: 40, Y1: 350, X2: 160, Y2: 370, FlechaIni: true, FlechaFin: true, Estilo: trazo},
		{ID: "z", Tipo: escena.Trazo, Puntos: []float64{200, 350, 230, 300, 260, 380, 290, 340}, Estilo: &escena.Estilo{Grosor: &gordo, Opacidad: &media}},
		{ID: "k1", Tipo: escena.Conector, Trazado: "curved", Desde: escena.Extremo{Nodo: "frect"}, Hasta: escena.Extremo{X: 400, Y: 300}, FlechaFin: true},
		{ID: "k2", Tipo: escena.Conector, Trazado: "elbow", Desde: escena.Extremo{Nodo: "fstar"}, Hasta: escena.Extremo{X: 100, Y: 200}, FlechaIni: true, Estilo: trazo},
		{ID: "g", Tipo: escena.Grupo, X: 450, Y: 250, W: 120, H: 100, Rot: 40, Hijos: []*escena.Nodo{{ID: "h", Tipo: escena.Forma, Forma: "ellipse", W: 120, H: 50, Estilo: trazo}}},
		{ID: "t", Tipo: escena.Texto, X: 300, Y: 200, W: 40, H: 20, Texto: "Ágil y grande", TamTexto: 30, Alinear: "end", Rot: 20},
	} {
		e = escena.Agregar(e, "capa1", n)
	}
	todo := escena.Rect{W: w, H: h}
	entero := image.NewRGBA(image.Rect(0, 0, w, h))
	partes := escena.Partes(e, "#112233")
	if len(partes) < 30 {
		t.Fatalf("solo hay %d partes", len(partes))
	}
	for _, p := range partes {
		capa := iconos.RasterizarSVG([]byte(p.Documento(todo)), w, h)
		draw.Draw(entero, entero.Bounds(), capa, image.Point{}, draw.Over)
		c, fuera := p.Caja, 0
		for y := range h {
			for x := range w {
				if fx, fy := float64(x), float64(y); capa.NRGBAAt(x, y).A > 0 && (fx < c.X-2 || fx > c.X+c.W+1 || fy < c.Y-2 || fy > c.Y+c.H+1) {
					fuera++
				}
			}
		}
		if fuera > 0 {
			t.Errorf("%d píxeles fuera de %+v: %.120s", fuera, c, p.SVG)
		}
	}
	img, peor, donde := pintarEscena(e, color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}, w, h), 0, image.Point{}
	for i, v := range img.Pix {
		if d := max(int(v)-int(entero.Pix[i]), int(entero.Pix[i])-int(v)); d > peor {
			peor, donde = d, image.Pt(i/4%w, i/4/w)
		}
	}
	// El suavizado redondea a 1/64 de píxel y en un cruce de trazos se nota algo; un corte
	// cambia el píxel entero.
	if peor > 40 {
		t.Errorf("a trozos cambia hasta en %d de 255, en %v", peor, donde)
	}
}
