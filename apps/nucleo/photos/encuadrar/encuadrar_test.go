// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/draw"
	"image/png"
	"maps"
	"math"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

type numeros = map[string]float64

func paso(tipo model.TipoPaso, params numeros) model.Paso {
	return model.Paso{Tipo: tipo, Params: params}
}

func receta(pasos ...model.Paso) model.Receta { return model.Receta{Version: 1, Pasos: pasos} }

func corte(x0, y0, x1, y1 int) image.Rectangle {
	return image.Rectangle{Min: image.Pt(x0, y0), Max: image.Pt(x1, y1)}
}

func tipos(r model.Receta) (t []model.TipoPaso) {
	for _, p := range r.Pasos {
		t = append(t, p.Tipo)
	}
	return t
}

// VISTO EN ROJO (2026-12-29): sin juntar las ventanas, sin pasar por el giro y juntando lienzos de
// dos colores.
func TestLasVentanasSeJuntan(t *testing.T) {
	foto := image.Pt(1000, 600)
	verde, azul := &Color{0, 1, 0}, &Color{0, 0, 1}
	con := func(r model.Receta, v image.Rectangle, c *Color) model.Receta { return Ventana(r, foto, v, c) }
	base := receta()
	recortada := con(base, corte(100, 50, 700, 450), nil)
	girada := Girar(recortada, foto, 90)
	for _, c := range []struct {
		que   string
		r     model.Receta
		mide  image.Point
		tipos []model.TipoPaso
		// en es un punto del marco, y de, de qué píxel de la foto sale.
		en, de image.Point
	}{
		{"recortar", recortada, image.Pt(600, 400), []model.TipoPaso{"recorte"}, image.Pt(0, 0), image.Pt(100, 50)},
		{"recortar lo recortado", con(recortada, corte(10, 20, 510, 320), nil), image.Pt(500, 300), []model.TipoPaso{"recorte"}, image.Pt(0, 0), image.Pt(110, 70)},
		{"volver a enseñar lo recortado", con(recortada, corte(-100, -50, 900, 550), nil), foto, nil, image.Pt(7, 9), image.Pt(7, 9)},
		{"un poco, y más allá de la foto", con(recortada, corte(-150, 0, 600, 400), nil), image.Pt(750, 400), []model.TipoPaso{"lienzo"}, image.Pt(0, 0), image.Pt(-50, 50)},
		{"agrandar el lienzo", con(base, corte(-10, -20, 1030, 640), verde), image.Pt(1040, 660), []model.TipoPaso{"lienzo"}, image.Pt(10, 20), image.Pt(0, 0)},
		{"y más, del mismo color", con(con(base, corte(-10, -20, 1030, 640), verde), corte(-5, 0, 1040, 660), &Color{0, 1, 0}), image.Pt(1045, 660), []model.TipoPaso{"lienzo"}, image.Pt(15, 20), image.Pt(0, 0)},
		{"y más, de otro", con(con(base, corte(-10, -20, 1030, 640), verde), corte(-5, 0, 1040, 660), azul), image.Pt(1045, 660), []model.TipoPaso{"lienzo", "lienzo"}, image.Pt(15, 20), image.Pt(0, 0)},
		{"recortar un lienzo de color", con(con(base, corte(-10, -20, 1030, 640), verde), corte(5, 0, 900, 660), nil), image.Pt(895, 660), []model.TipoPaso{"lienzo"}, image.Pt(5, 20), image.Pt(0, 0)},
		{"recortarlo hasta la foto", con(con(base, corte(-10, -20, 1030, 640), verde), corte(10, 20, 1010, 620), nil), foto, nil, image.Pt(0, 0), image.Pt(0, 0)},
		{"girada, recortar", con(girada, corte(0, 100, 400, 600), nil), image.Pt(400, 500), []model.TipoPaso{"recorte", "giro"}, image.Pt(0, 0), image.Pt(200, 450)},
		{"girada, volver a enseñar", con(girada, corte(-150, -100, 450, 900), nil), image.Pt(600, 1000), []model.TipoPaso{"giro"}, image.Pt(0, 0), image.Pt(0, 600)},
		{"del revés, volver a enseñar", con(Espejar(recortada, foto, "h"), corte(-300, -50, 700, 550), nil), foto, []model.TipoPaso{"espejo"}, image.Pt(0, 0), image.Pt(1000, 0)},
		{"girar cuatro veces", Girar(Girar(Girar(girada, foto, 90), foto, 90), foto, 90), image.Pt(600, 400), []model.TipoPaso{"recorte"}, image.Pt(0, 0), image.Pt(100, 50)},
		{"girar a la izquierda", Girar(base, foto, -90), image.Pt(600, 1000), []model.TipoPaso{"giro"}, image.Pt(0, 0), image.Pt(1000, 0)},
		{"dos espejos", Espejar(Espejar(recortada, foto, "v"), foto, "v"), image.Pt(600, 400), []model.TipoPaso{"recorte"}, image.Pt(0, 0), image.Pt(100, 50)},
		{"a la mitad, y recortar", con(Tamanyo(recortada, foto, image.Pt(300, 200), 1, 0), corte(10, 10, 111, 111), nil), image.Pt(101, 101), []model.TipoPaso{"recorte", "tamanyo", "recorte"}, image.Pt(0, 0), image.Pt(120, 70)},
		{"a la mitad, y volver a enseñar", con(Tamanyo(recortada, foto, image.Pt(300, 200), 1, 0), corte(-50, -25, 450, 275), nil), image.Pt(500, 300), []model.TipoPaso{"tamanyo"}, image.Pt(0, 0), image.Pt(0, 0)},
		{"con un tamaño que no es redondo", con(Tamanyo(recortada, foto, image.Pt(217, 145), 1, 0), corte(-13, -7, 230, 150), nil), image.Pt(243, 157), []model.TipoPaso{"recorte", "tamanyo"}, image.Pt(0, 0), image.Pt(64, 31)},
	} {
		if err := c.r.Valida(); err != nil {
			t.Errorf("%s: %v", c.que, err)
		}
		if m := Medidas(c.r, foto); m != c.mide {
			t.Errorf("%s: mide %v, y tocaba %v", c.que, m, c.mide)
		}
		if hay := tipos(c.r); !slices.Equal(hay, c.tipos) {
			t.Errorf("%s: %v, y tocaba %v", c.que, hay, c.tipos)
		}
		u, v := render.EncuadreDe(foto, c.r).AFoto(float64(c.en.X)/float64(c.mide.X), float64(c.en.Y)/float64(c.mide.Y))
		if x, y := u*1000, v*600; math.Hypot(x-float64(c.de.X), y-float64(c.de.Y)) > 1.5 {
			t.Errorf("%s: en %v está lo de (%.1f, %.1f), y tocaba %v", c.que, c.en, x, y, c.de)
		}
	}
	// Enderezar y corregir la perspectiva ya se han dejado fuera las esquinas: de ahí no se vuelve.
	torcida := receta(recortada.Pasos[0], paso(model.PasoEnderezar, numeros{"grados": 5}))
	m := Medidas(torcida, foto)
	if hay := tipos(con(torcida, corte(-5, 0, m.X, m.Y), nil)); !slices.Equal(hay, []model.TipoPaso{"recorte", "enderezar", "lienzo"}) {
		t.Errorf("enderezada: %v", hay)
	}
}

// VISTO EN ROJO (2026-12-29): juntando siempre y sin guardar los puntos por pulgada.
func TestLosCambiosDeTamanyoSeJuntan(t *testing.T) {
	foto := image.Pt(4000, 3000)
	chica := Tamanyo(receta(), foto, image.Pt(400, 300), model.RemuestreoLanczos, 0)
	entera := Tamanyo(chica, foto, foto, model.RemuestreoLanczos, 0)
	if len(entera.Pasos) != 0 {
		t.Errorf("reducir y volver: %+v", entera.Pasos)
	}
	otra := Tamanyo(chica, foto, image.Pt(801, 603), model.RemuestreoBicubico, 0)
	if len(otra.Pasos) != 1 || Medidas(otra, foto) != image.Pt(801, 603) || otra.Pasos[0].Params["modo"] != model.RemuestreoBicubico {
		t.Errorf("dos seguidos: %+v", otra.Pasos)
	}
	if r := Tamanyo(Tamanyo(receta(), foto, image.Pt(40, 30), model.RemuestreoVecino, 0), foto, image.Pt(4000, 3000), model.RemuestreoVecino, 0); len(r.Pasos) != 2 {
		t.Errorf("a cuadros: %+v", r.Pasos)
	}
	if r := Tamanyo(chica, foto, image.Pt(1600, 1200), model.RemuestreoXBR, 0); len(r.Pasos) != 2 || r.Pasos[1].Params["ancho"] != 4 {
		t.Errorf("un dibujo: %+v", r.Pasos)
	}
	impresa := Tamanyo(chica, foto, image.Pt(400, 300), 0, 300)
	if len(impresa.Pasos) != 1 || impresa.PPP() != 300 || Medidas(impresa, foto) != image.Pt(400, 300) || impresa.Pasos[0].Params["modo"] != model.RemuestreoLanczos {
		t.Errorf("solo los puntos por pulgada: %+v", impresa.Pasos)
	}
	if r := Tamanyo(impresa, foto, foto, model.RemuestreoLanczos, 0); r.PPP() != 300 || len(r.Pasos) != 1 {
		t.Errorf("los puntos por pulgada se pierden: %+v", r.Pasos)
	}
	// Al enorme no llega: se queda en lo que cabe.
	if m := Medidas(Tamanyo(receta(), foto, image.Pt(40000, 30000), 1, 0), foto); m.X*m.Y > model.MaxPixelesDelMarco || m.X < 7000 {
		t.Errorf("enorme: %v", m)
	}
}

// foto es distinta en cada sitio, y con rayas finas, que son lo que quita un desenfoque.
func foto(w, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			o := m.PixOffset(x, y)
			m.Pix[o] = uint8(40 + 120*x/w)
			m.Pix[o+1] = uint8(60 + 100*y/h)
			m.Pix[o+2] = uint8(120 + 70*math.Sin(float64(x+y)/2.5))
			m.Pix[o+3] = 255
		}
	}
	return m
}

func enVuelta(m *image.NRGBA) *image.NRGBA { // un cuarto a la derecha
	w, h := m.Rect.Dx(), m.Rect.Dy()
	d := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := range h {
		for x := range w {
			d.SetNRGBA(h-1-y, x, m.NRGBAAt(x, y))
		}
	}
	return d
}

func enEspejo(m *image.NRGBA, vertical bool) *image.NRGBA {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	d := image.NewNRGBA(m.Rect)
	for y := range h {
		for x := range w {
			if vertical {
				d.SetNRGBA(x, h-1-y, m.NRGBAAt(x, y))
			} else {
				d.SetNRGBA(w-1-x, y, m.NRGBAAt(x, y))
			}
		}
	}
	return d
}

func parte(m *image.NRGBA, r image.Rectangle) *image.NRGBA {
	d := image.NewNRGBA(r.Sub(r.Min))
	draw.Draw(d, d.Rect, m, r.Min, draw.Src)
	return d
}

// distintos es la parte de los píxeles que no se parecen.
func distintos(a, b *image.NRGBA) float64 {
	if a.Rect != b.Rect {
		return 1
	}
	n := 0
	for o := 0; o < len(a.Pix); o += 4 {
		for c := range 4 {
			if d := int(a.Pix[o+c]) - int(b.Pix[o+c]); d > 24 || d < -24 {
				n++
				break
			}
		}
	}
	return float64(4*n) / float64(len(a.Pix))
}

// Lo que se había puesto encima se ve igual después de cambiar el marco: pintarlo y luego cambiar la
// imagen da lo mismo que cambiar el marco y pintarlo.
//
// VISTO EN ROJO (2026-12-29): sin mudar cada una de las cosas que lleva la lista, y con el espejo de
// una imagen al otro lado.
func TestLoDeEncimaSigueDondeEstaba(t *testing.T) {
	src := foto(400, 260)
	dentro := image.NewNRGBA(image.Rect(0, 0, 90, 60))
	for y := range 60 {
		for x := range 90 {
			copy(dentro.Pix[dentro.PixOffset(x, y):], []uint8{uint8(250 - 2*x), uint8(4 * y), 30, 255})
		}
	}
	color := numeros{"r": 1, "g": 0.9, "b": 0.1}
	con := func(q numeros) numeros {
		s := numeros{}
		for n, v := range color {
			s[n] = v
		}
		for n, v := range q {
			s[n] = v
		}
		return s
	}
	degradado := func(modo float64, q numeros) model.Paso {
		p := numeros{"modo": modo, "angulo": 30, "inicio": 0.1, "fin": 0.8, "r0": 1, "g0": 0, "b0": 0, "o0": 1, "r1": 0, "g1": 0.4, "b1": 1, "o1": 1}
		for n, v := range q {
			p[n] = v
		}
		return paso(model.PasoRampa, p)
	}
	cuadro := paso(model.PasoForma, con(numeros{"figura": 0, "x": 0.4, "y": 0.35, "ancho": 0.2, "alto": 0.2, "grosor": 0}))
	con2 := func(p model.Paso, q numeros) model.Paso {
		p = p.Clonar()
		for n, v := range q {
			p.Params[n] = v
		}
		return p
	}
	conEfectos := cuadro.Clonar()
	conEfectos.Efectos = []model.Efecto{
		{Tipo: model.EfectoSombra, Params: numeros{"r": 0, "g": 0, "b": 0, "opacidad": 1, "radio": 0.03, "distancia": 0.06, "angulo": 25}},
		{Tipo: model.EfectoContorno, Params: numeros{"r": 1, "g": 1, "b": 1, "opacidad": 1, "radio": 0.02, "alineacion": 0}},
		{Tipo: model.EfectoBisel, Params: numeros{
			"modo": 1, "radio": 0.04, "profundidad": 3, "angulo": 200, "elevacion": 30, "opacidad": 1,
			"r0": 1, "g0": 1, "b0": 1, "o0": 1, "r1": 0, "g1": 0, "b1": 0, "o1": 1,
		}},
	}
	conEfectos.Efectos[2].Params["angulo"] = -160
	silueta := paso(model.PasoInvertir, nil)
	silueta.Mascara = &model.Mascara{Tipo: model.MascaraSilueta, Params: numeros{"luz": 0}, Pasos: []model.Paso{cuadro}}
	grupo := model.Paso{Tipo: model.PasoGrupo, Params: numeros{"opacidad": 0.8}, Pasos: []model.Paso{cuadro}}
	otra := func(q numeros) model.Paso {
		p := numeros{"x": 0.5, "y": 0.45, "ancho": 0.3}
		for n, v := range q {
			p[n] = v
		}
		return model.Paso{Tipo: model.PasoImagen, Foto: "dentro", Params: p}
	}
	ordenada := func(p model.Paso, ordenes ...deformar.Orden) model.Paso {
		for _, o := range ordenes {
			var err error
			if p, err = deformar.Aplicar(p, o); err != nil {
				t.Fatal(err)
			}
		}
		return p
	}
	// Una malla que solo coge lo de en medio.
	malla := deformar.MallaNueva(3, 3)
	for i := range malla.Nudos {
		for _, c := range []*deformar.Cruz{&malla.Nudos[i].Vista, &malla.Nudos[i].Foto} {
			for eje := range 2 {
				c.En[eje] = 0.3 + 0.4*c.En[eje]
				for a := range c.Asas {
					c.Asas[a][eje] *= 0.4
				}
			}
		}
	}
	doblada := ordenada(malla.En(paso(model.PasoMalla, numeros{})), deformar.Orden{Que: "mover", Cuales: []int{4}, DX: 0.08, DY: 0.05},
		deformar.Orden{Que: "asa", Cuales: []int{1}, Asa: deformar.Derecha, X: 0.55, Y: 0.35})
	planos := paso(model.PasoPlanos, numeros{"caras": 2, "corta": 1})
	planos.Puntos = []float64{
		0.3, 0.35, 0.5, 0.3, 0.7, 0.4, 0.3, 0.6, 0.5, 0.7, 0.7, 0.65,
		0.4, 0.3, 0.5, 0.3, 0.6, 0.3, 0.4, 0.5, 0.5, 0.5, 0.6, 0.5,
	}
	vuelta := ordenada(deformar.PlanosNuevos(1).En(paso(model.PasoPlanos, numeros{})), deformar.Orden{Que: "espejar", Eje: "h"},
		deformar.Orden{Que: "girar", Cuartos: 1}, deformar.Orden{Que: "esquina", Cuales: []int{0}, X: 0.2, Y: 0.1})
	anclas := paso(model.PasoAnclas, numeros{"fuera": 0})
	anclas.Puntos = []float64{0.2, 0.2, 0.2, 0.2, 0.8, 0.3, 0.8, 0.3, 0.5, 0.5, 0.6, 0.45, 0.3, 0.9, 0.3, 0.9}
	proyeccion := paso(model.PasoProyeccion, numeros{"modo": model.ProyeccionPlano})
	proyeccion.Puntos = []float64{0.3, 0.3, 0.7, 0.4, 0.65, 0.7, 0.35, 0.6}
	proyeccion.Pasos = []model.Paso{con2(cuadro, numeros{"x": 0.1, "y": 0.2, "ancho": 0.6, "alto": 0.7})}
	trazo := func(figura string, q numeros) model.Paso {
		p := model.Paso{Tipo: model.PasoTrazado, Figura: figura, Params: numeros{
			"x": 0.5, "y": 0.45, "ancho": 0.3, "tinta": 2, "x1": 1, "lineatinta": 1, "lr": 1, "grosor": 0.015,
		}, Paradas: []float64{0, 0, 0, 0, 1, 1, 1, 1, 0, 1}}
		maps.Copy(p.Params, q)
		return p
	}
	dentroDe := func(figura string, x, ancho, op float64) model.Paso {
		return model.Paso{Tipo: model.PasoTrazado, Figura: figura, Params: numeros{"x": x, "y": 0.45, "ancho": ancho, "op": op}}
	}
	compuesta := trazo(model.FiguraCompuesta, nil)
	compuesta.Pasos = []model.Paso{dentroDe(model.FiguraRectangulo, 0.45, 0.2, model.JuntaSuma), dentroDe(model.FiguraElipse, 0.55, 0.1, model.JuntaResta)}
	compuesta = trazado.Cenyidas(nil, []model.Paso{compuesta}, 320, 240)[0]
	cosas := map[string]model.Paso{
		"una estrella":             trazo(model.FiguraEstrella, numeros{"lados": 5, "radio": 0.4, "angulo": 20}),
		"una luna torcida":         trazo(model.FiguraLuna, numeros{"izquierda": -1, "derecha": 0.2, "estirar": 0.7, "inclinar": 15, "espejov": 1}),
		"esquinas de una medida":   trazo(model.FiguraRectangulo, numeros{"fijas": 1, "esquina1": 0.05, "estirar": 0.6}),
		"un bocadillo":             trazo(model.FiguraBocadilloElipse, numeros{"fijas": 1, "cola": 0.06, "colaancho": 40, "colafin": -0.3}),
		"una gota":                 trazo(model.FiguraGota, numeros{"fijas": 1, "bola": 0.12, "curva": 0.6, "punta": 0.4}),
		"una compuesta":            compuesta,
		"una malla":                doblada,
		"en perspectiva":           planos,
		"de lado y en un espejo":   vuelta,
		"con anclas":               anclas,
		"una proyección":           proyeccion,
		"un rectángulo":            cuadro,
		"una flecha":               con2(cuadro, numeros{"figura": 3, "ancho": -0.15, "grosor": 0.03}),
		"una forma con su sombra":  con2(cuadro, numeros{"figura": 1, "borde": 0.02, "rb": 0, "gb": 0, "bb": 0, "sombra": 1, "sombraradio": 0.02, "sombradistancia": 0.05, "sombraangulo": 70, "rs": 0, "gs": 0, "bs": 0}),
		"con efectos":              conEfectos,
		"en un grupo":              grupo,
		"de máscara":               silueta,
		"otra foto":                otra(nil),
		"girada":                   otra(numeros{"angulo": 25}),
		"girada, estirada y torci": otra(numeros{"angulo": -40, "estirar": 1.5, "inclinar": 20, "espejoh": 1}),
		"un degradado recto":       degradado(0, nil),
		"movido y estirado":        degradado(0, numeros{"dx": 0.1, "dy": -0.05, "escala": 0.6}),
		"redondo":                  degradado(1, numeros{"dx": 0.1, "escala": 0.7, "escalay": 0.4}),
		"que gira":                 degradado(2, numeros{"dx": -0.05}),
		"en cuadro":                degradado(3, numeros{"escala": 0.5, "escalay": 0.8}),
		"luces": {
			Tipo: model.PasoIluminacion, Params: numeros{
				"difusa": 1.2, "ambiente": 0.2, "ra": 1, "ga": 1, "ba": 1, "especular": 0, "brillo": 10, "rs": 1, "gs": 1, "bs": 1, "textura": 0,
			}, Puntos: []float64{0, 0.45, 0.3, 0.6, 0.6, 0.3, 40, 0.5, 1, 1, 1, 2},
		},
		"un remolino": paso(model.PasoDeformar, numeros{"modo": 0, "x": 0.45, "y": 0.5, "radio": 0.25, "cantidad": 0.6}),
		"foco en una franja": paso(model.PasoProfundidad, numeros{
			"modo": 1, "radio": 0.06, "x": 0.5, "y": 0.5, "ancho": 0.1, "alto": 0.08, "angulo": 20, "difuminado": 0.4,
		}),
	}
	ctx := render.ConFotos(t.Context(), func(context.Context, string) (render.Original, error) {
		return render.Original{Imagen: dentro}, nil
	})
	var crudo bytes.Buffer
	if err := png.Encode(&crudo, src); err != nil {
		t.Fatal(err)
	}
	pinta := func(que string, r model.Receta) *image.NRGBA {
		if err := r.Valida(); err != nil {
			t.Fatalf("%s: %v", que, err)
		}
		m, err := render.Imagen(ctx, crudo.Bytes(), 1, r)
		if err != nil {
			t.Fatalf("%s: %v", que, err)
		}
		return render.NRGBA(m)
	}
	mide := src.Rect.Size()
	ventana := corte(70, 40, 330, 230)
	fuera := corte(-60, -30, 460, 300)
	for que, p := range cosas {
		de := receta(p)
		antes := pinta(que, de)
		if distintos(antes, src) < 0.01 {
			t.Errorf("%s: no se nota", que)
			continue
		}
		for _, c := range []struct {
			como      string
			r         model.Receta
			quiero    *image.NRGBA
			hay       func(*image.NRGBA) *image.NRGBA
			tolerable float64
		}{
			{"recortada", Ventana(de, mide, ventana, nil), parte(antes, ventana), nil, 0.012},
			{"con más lienzo", Ventana(de, mide, fuera, nil), antes, func(m *image.NRGBA) *image.NRGBA { return parte(m, image.Rect(60, 30, 460, 290)) }, 0.012},
			{"girada", Girar(de, mide, 90), enVuelta(antes), nil, 0.02},
			{"girada al revés", Girar(de, mide, -90), enVuelta(enVuelta(enVuelta(antes))), nil, 0.02},
			{"en un espejo", Espejar(de, mide, "h"), enEspejo(antes, false), nil, 0.02},
			{"boca abajo", Espejar(de, mide, "v"), enEspejo(antes, true), nil, 0.02},
			{"al doble", Tamanyo(de, mide, mide.Mul(2), 1, 0), antes, func(m *image.NRGBA) *image.NRGBA {
				d := image.NewNRGBA(antes.Rect)
				for y := range d.Rect.Dy() {
					for x := range d.Rect.Dx() {
						d.SetNRGBA(x, y, m.NRGBAAt(2*x, 2*y))
					}
				}
				return d
			}, 0.03},
			{"más ancha", Tamanyo(de, mide, image.Pt(800, 260), 1, 0), antes, func(m *image.NRGBA) *image.NRGBA {
				d := image.NewNRGBA(antes.Rect)
				for y := range d.Rect.Dy() {
					for x := range d.Rect.Dx() {
						d.SetNRGBA(x, y, m.NRGBAAt(2*x, y))
					}
				}
				return d
			}, 0.03},
		} {
			if c.como == "más ancha" && !slices.Contains([]string{"un rectángulo", "otra foto", "girada", "girada, estirada y torci", "un degradado recto", "movido y estirado", "redondo", "en un grupo", "de máscara", "una malla", "en perspectiva", "de lado y en un espejo", "una proyección"}, que) {
				continue // a lo ancho no se puede deshacer un círculo ni una sombra, ni bajar una luz
			}
			if (c.como == "con más lienzo" || c.como == "recortada") && (que == "de lado y en un espejo" || que == "con anclas") {
				continue // traen de donde ya no hay foto, o de donde no la había
			}
			if c.como == "con más lienzo" && que == "foco en una franja" {
				continue // lo desenfocado se mezcla con lo que hay fuera de la foto, que ahora no hay nada
			}
			hay := pinta(que+", "+c.como, c.r)
			if c.hay != nil {
				hay = c.hay(hay)
			}
			if d := distintos(hay, c.quiero); d > c.tolerable {
				t.Errorf("%s, %s: cambian %.1f de cada 100 píxeles", que, c.como, 100*d)
			}
		}
	}
}

// Un texto no se da la vuelta: sigue en su sitio, y se lee.
func TestUnTextoSeQuedaEnSuSitioYSeLee(t *testing.T) {
	mide := image.Pt(800, 400)
	texto := model.Paso{Tipo: model.PasoTexto, Texto: "hola", Params: numeros{"x": 0.75, "y": 0.25, "tamanyo": 0.1, "fuente": 0, "angulo": 30, "r": 1, "g": 1, "b": 1}}
	r := receta(texto)
	for _, c := range []struct {
		que                   string
		r                     model.Receta
		x, y, tamanyo, angulo float64
	}{
		{"recortada", Ventana(r, mide, corte(400, 0, 800, 200), nil), 0.5, 0.5, 0.2, 30},
		{"girada", Girar(r, mide, 90), 0.75, 0.75, 0.05, 120},
		{"en un espejo", Espejar(r, mide, "h"), 0.25, 0.25, 0.1, -30},
		{"boca abajo", Espejar(r, mide, "v"), 0.75, 0.75, 0.1, -30},
		{"al doble", Tamanyo(r, mide, mide.Mul(2), 1, 0), 0.75, 0.25, 0.1, 30},
		{"con lienzo", Ventana(r, mide, corte(0, 0, 800, 800), nil), 0.75, 0.125, 0.05, 30},
	} {
		q := c.r.Pasos[len(c.r.Pasos)-1].Params
		for n, v := range map[string]float64{"x": c.x, "y": c.y, "tamanyo": c.tamanyo, "angulo": c.angulo} {
			if math.Abs(q[n]-v) > 1e-6 {
				t.Errorf("%s: %s es %v, y tocaba %v", c.que, n, q[n], v)
			}
		}
	}
	if texto.Params["x"] != 0.75 || r.Pasos[0].Params["x"] != 0.75 {
		t.Error("cambia la receta que se le da")
	}
}

// Un código QR del revés no se lee: en un espejo cambia de sitio, y sigue del derecho.
//
// VISTO EN ROJO (2026-12-30): dándole la vuelta como a otra forma.
func TestUnCodigoNoSeDaLaVuelta(t *testing.T) {
	codigo := model.Paso{Tipo: model.PasoTrazado, Figura: model.FiguraQR, Texto: "a", Params: numeros{"x": 0.2, "y": 0.4, "ancho": 0.25, "angulo": 30, "tinta": 1}}
	for eje, es := range map[string]numeros{
		"h": {"x": 0.8, "y": 0.4, "ancho": 0.25, "angulo": -30, "tinta": 1},
		"v": {"x": 0.2, "y": 0.6, "ancho": 0.25, "angulo": -30, "espejoh": 1, "espejov": 1, "tinta": 1}, // en los dos, es media vuelta
	} {
		sale := redondeada(Espejar(receta(codigo), image.Pt(600, 400), eje)).Pasos[1].Params
		if !maps.Equal(sale, es) {
			t.Errorf("en el espejo %s: %v y es %v", eje, sale, es)
		}
	}
	if g := Girar(receta(codigo), image.Pt(600, 400), 90).Pasos[1].Params; g["espejoh"] != 0 || g["angulo"] != 120 {
		t.Errorf("girado: %v", g)
	}
}

// Dar una vuelta entera, o ir y volver, deja la receta como estaba, y los números de siempre no se
// escriben.
func TestIrYVolverNoDejaRastro(t *testing.T) {
	mide := image.Pt(900, 500)
	r := receta(
		paso(model.PasoForma, numeros{"figura": 1, "x": 0.2, "y": 0.3, "ancho": 0.25, "alto": 0.5, "grosor": 0.01, "r": 1, "g": 1, "b": 1}),
		model.Paso{Tipo: model.PasoImagen, Foto: "a", Params: numeros{"x": 0.3, "y": 0.6, "ancho": 0.4, "angulo": 12, "inclinar": 10}},
		model.Paso{Tipo: model.PasoTrazado, Figura: model.FiguraRectangulo, Params: numeros{
			"x": 0.4, "y": 0.6, "ancho": 0.3, "angulo": 12, "inclinar": 5, "estirar": 0.5, "grosor": 0.02, "esquina1": 0.05, "fijas": 1,
		}},
		paso(model.PasoRampa, numeros{"modo": 0, "angulo": 30, "dx": 0.1, "escala": 0.7, "inicio": 0, "fin": 1, "r0": 1, "g0": 0, "b0": 0, "o0": 1, "r1": 0, "g1": 0.4, "b1": 1, "o1": 1}),
	)
	igual := func(que string, hay model.Receta) {
		t.Helper()
		a, _ := json.Marshal(redondeada(hay))
		b, _ := json.Marshal(redondeada(r))
		if !bytes.Equal(a, b) {
			t.Errorf("%s:\n%s\n%s", que, a, b)
		}
	}
	vuelta := r
	for range 4 {
		vuelta = Girar(vuelta, mide, 90)
	}
	igual("cuatro giros", vuelta)
	igual("dos espejos", Espejar(Espejar(r, mide, "h"), mide, "h"))
	igual("dos de los otros", Espejar(Espejar(r, mide, "v"), mide, "v"))
	igual("un lienzo y vuelta", Ventana(Ventana(r, mide, corte(-100, -50, 1000, 600), nil), mide, corte(100, 50, 1000, 550), nil))
	igual("un tamaño y vuelta", Tamanyo(Tamanyo(r, mide, image.Pt(300, 200), 1, 0), mide, mide, 1, 0))
}

func redondeada(r model.Receta) model.Receta {
	r = r.Clonar()
	for _, p := range r.Pasos {
		for n, v := range p.Params {
			p.Params[n] = math.Round(v*1e6) / 1e6
		}
	}
	return r
}

// Un recorte muy pequeño manda lejos lo que llevaba encima: la receta sigue valiendo.
//
// VISTO EN ROJO (2026-12-29): sin dejar cada número en lo que admite.
func TestLoQueSeVaMuyLejosSigueValiendo(t *testing.T) {
	mide := image.Pt(4000, 3000)
	efecto := paso(model.PasoForma, numeros{"figura": 0, "x": 0.8, "y": 0.8, "ancho": 0.2, "alto": 0.2, "grosor": 0, "r": 1, "g": 1, "b": 1, "sombra": 1, "sombraradio": 0.1, "sombradistancia": 0.2})
	efecto.Efectos = []model.Efecto{{Tipo: model.EfectoSombra, Params: numeros{"r": 0, "g": 0, "b": 0, "opacidad": 1, "radio": 0.1, "distancia": 0.2, "angulo": 0}}}
	r := receta(efecto,
		model.Paso{Tipo: model.PasoTexto, Texto: "a", Params: numeros{"x": 0.9, "y": 0.9, "tamanyo": 0.5, "fuente": 0, "angulo": 0, "r": 1, "g": 1, "b": 1}},
		model.Paso{Tipo: model.PasoCampo, Puntos: []float64{0.9, 0.1, 0.02}},
	)
	m := Ventana(r, mide, corte(3, 5, 23, 15), nil)
	if err := m.Valida(); err != nil {
		t.Fatal(err)
	}
	if img := render.AplicarReceta(t.Context(), foto(400, 300), m); img.Bounds().Dx() != 2 {
		t.Errorf("mide %v", img.Bounds())
	}
}
