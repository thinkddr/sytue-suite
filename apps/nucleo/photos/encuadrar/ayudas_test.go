// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package encuadrar

import (
	"image"
	"maps"
	"math"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

func conAyudas(q numeros) model.Receta {
	r := receta()
	r.Ayudas = &model.Ayudas{Verticales: []float64{0.2}, Horizontales: []float64{0.7, 0.1}, Params: q}
	return r
}

type cambioDePrueba struct {
	que  string
	hace func(model.Receta, image.Point) model.Receta
}

var cambiosDePrueba = []cambioDePrueba{
	{"girar", func(r model.Receta, f image.Point) model.Receta { return Girar(r, f, 90) }},
	{"girar al revés", func(r model.Receta, f image.Point) model.Receta { return Girar(r, f, -90) }},
	{"media vuelta", func(r model.Receta, f image.Point) model.Receta { return Girar(r, f, 180) }},
	{"espejar", func(r model.Receta, f image.Point) model.Receta { return Espejar(r, f, "h") }},
	{"espejar de arriba abajo", func(r model.Receta, f image.Point) model.Receta { return Espejar(r, f, "v") }},
	{"girar y espejar", func(r model.Receta, f image.Point) model.Receta { return Espejar(Girar(r, f, 90), f, "h") }},
	{"recortar", func(r model.Receta, f image.Point) model.Receta { return Ventana(r, f, corte(100, 60, 500, 360), nil) }},
	{"a la mitad", func(r model.Receta, f image.Point) model.Receta { return Tamanyo(r, f, image.Pt(500, 300), 1, 0) }},
	{"estirar", func(r model.Receta, f image.Point) model.Receta { return Tamanyo(r, f, image.Pt(1000, 300), 1, 0) }},
	{"girar y estirar", func(r model.Receta, f image.Point) model.Receta {
		return Tamanyo(Girar(r, f, 90), f, image.Pt(600, 500), 1, 0)
	}},
}

// alEntero es lo que le falta a un número para ser entero.
func alEntero(v float64) float64 { return math.Abs(v - math.Round(v)) }

// lineaDe es en cuál cae un punto: con decimales, entre dos.
func lineaDe(f ayudas.Familia, x, y float64) float64 {
	sen, cos := math.Sincos(f.Rumbo)
	return ((y-f.Origen[1])*cos - (x-f.Origen[0])*sen) / f.Cada
}

// Las guías y las líneas de la cuadrícula siguen encima de lo mismo de la foto.
//
// VISTO EN ROJO (2026-12-29) sin cambiar de lado las guías al girar, y con un cubo estirado que sigue
// siendo un cubo.
func TestLaCuadriculaVaConLaFoto(t *testing.T) {
	foto := image.Pt(1000, 600)
	for nombre, q := range map[string]numeros{
		"cuadrada":     {"rejilla": 1, "cada1": 0.1, "centrox": 0.03, "centroy": 0.04},
		"otra vez":     {"rejilla": 1, "cada1": 0.1, "cada2": 0.04, "partes2": 7, "centrox": 0.03, "centroy": 0.04}, // antes era rectangular
		"sin medida":   {"rejilla": 1, "centrox": 0.013, "centroy": 0.4},
		"rectangular":  {"rejilla": 2, "cada1": 0.1, "cada2": 0.04, "partes1": 3, "partes2": 5, "centrox": 0.03},
		"dos ejes":     {"rejilla": 3, "cada1": 0.1, "angulo1": 10, "angulo2": 75, "cada2": 0.07, "partes2": 2, "centroy": 0.2},
		"isométrica":   {"rejilla": 4, "cada1": 0.1, "centrox": 0.013, "centroy": 0.4},
		"tres ejes":    {"rejilla": 4, "cada1": 0.1, "cada3": 0.05, "angulo1": 12, "angulo2": 100, "angulo3": -50, "centrox": 0.013, "centroy": 0.4},
		"un frente":    {"rejilla": 4, "cada1": 0.1, "plano": 2, "centrox": 0.013, "centroy": 0.4},
		"cubo":         {"rejilla": 5, "cada1": 0.1, "elevacion": 25, "orientacion": 30, "alabeo": 10, "centrox": 0.5},
		"cubo sin más": {"rejilla": 5, "centrox": 0.013, "centroy": 0.4},
	} {
		for _, c := range cambiosDePrueba {
			r := conAyudas(maps.Clone(q))
			sale := c.hace(r, foto)
			if err := sale.Valida(); err != nil {
				t.Errorf("%s al %s: %v", nombre, c.que, err)
				continue
			}
			antes, ahora := render.EncuadreDe(foto, r), render.EncuadreDe(foto, sale)
			w0, h0 := antes.Medidas()
			w1, h1 := ahora.Medidas()
			va := func(x, y float64) (float64, float64) {
				x, y = ahora.AMarco(antes.AFoto(x/w0, y/h0))
				return x * w1, y * h1
			}
			viejas := ayudas.Familias(r.Ayudas.Params, ayudas.Hoja{W: w0, H: h0}, [2]ayudas.Compas{})
			nuevas := ayudas.Familias(sale.Ayudas.Params, ayudas.Hoja{W: w1, H: h1}, [2]ayudas.Compas{})
			if len(viejas) != len(nuevas) {
				t.Errorf("%s al %s: %d familias, y eran %d", nombre, c.que, len(nuevas), len(viejas))
				continue
			}
			for i, f := range viejas {
				sen, cos := math.Sincos(f.Rumbo)
				esta := slices.ContainsFunc(nuevas, func(g ayudas.Familia) bool {
					for n := range 4 {
						// Un punto de la línea n, y otro más allá; la que venga después tiene que ser la vecina.
						d := float64(n) * f.Cada
						x0, y0 := va(f.Origen[0]-sen*d, f.Origen[1]+cos*d)
						x1, y1 := va(f.Origen[0]-sen*d+cos*90, f.Origen[1]+cos*d+sen*90)
						x2, y2 := va(f.Origen[0]-sen*(d+f.Cada), f.Origen[1]+cos*(d+f.Cada))
						a, b := lineaDe(g, x0, y0), lineaDe(g, x1, y1)
						if alEntero(a) > 1e-6 || math.Abs(a-b) > 1e-6 || math.Abs(math.Abs(lineaDe(g, x2, y2)-a)-1) > 1e-6 {
							return false
						}
					}
					return f.Partes == g.Partes
				})
				if !esta {
					t.Errorf("%s al %s: la familia %d, %+v, no está en %+v", nombre, c.que, i, f, sale.Ayudas.Params)
				}
			}
			if math.Abs(w1/h1-w0/h0) < 1e-9 && sale.Ayudas.Params["rejilla"] != q["rejilla"] {
				t.Errorf("%s al %s: ahora es de otra clase, %v", nombre, c.que, sale.Ayudas.Params["rejilla"])
			}
			// Cada guía, por dos de sus puntos.
			xs, ys := []float64{}, []float64{}
			for _, g := range [][4]float64{{0.2, 0, 0.2, 1}, {0, 0.7, 1, 0.7}, {0, 0.1, 1, 0.1}} {
				x0, y0 := va(g[0]*w0, g[1]*h0)
				if x1, _ := va(g[2]*w0, g[3]*h0); math.Abs(x1-x0) < 1e-6 {
					xs = append(xs, x0/w1)
				} else {
					ys = append(ys, y0/h1)
				}
			}
			if !casiIguales(sale.Ayudas.Verticales, xs) || !casiIguales(sale.Ayudas.Horizontales, ys) {
				t.Errorf("%s: las guías, en %v y %v; tenían que estar en %v y %v", c.que, sale.Ayudas.Verticales, sale.Ayudas.Horizontales, xs, ys)
			}
		}
	}
}

func casiIguales(a, b []float64) bool {
	return slices.EqualFunc(a, b, func(x, y float64) bool { return math.Abs(x-y) < 1e-9 })
}

// Los márgenes y las columnas son de la hoja: la misma distancia a los mismos bordes de lo que se ve.
//
// VISTO EN ROJO (2026-12-29) sin cambiar los márgenes de lado, y con la copia que comparte guías.
func TestLosMargenesVanConLaHoja(t *testing.T) {
	foto := image.Pt(1000, 600)
	q := numeros{"izquierda": 0.1, "arriba": 0.05, "derecha": 0.02, "columnas": 3, "filas": 2, "medianil": 0.01, "metros": 5, "origenx": 0.25, "fijas": 1}
	r := conAyudas(q)
	for _, c := range []struct {
		que    string
		sale   model.Receta
		quiere numeros
	}{
		{"girar", Girar(r, foto, 90), numeros{"derecha": 0.05, "arriba": 0.1, "abajo": 0.02, "columnas": 2, "filas": 3, "medianil": 0.01, "metros": 5, "origenx": 1, "origeny": 0.25, "fijas": 1}},
		{"girar al revés", Girar(r, foto, -90), numeros{"izquierda": 0.05, "abajo": 0.1, "arriba": 0.02, "columnas": 2, "filas": 3, "medianil": 0.01, "metros": 5, "origenx": 0, "origeny": 0.75, "fijas": 1}},
		{"espejar", Espejar(r, foto, "h"), numeros{"derecha": 0.1, "arriba": 0.05, "izquierda": 0.02, "columnas": 3, "filas": 2, "medianil": 0.01, "metros": 5, "origenx": 0.75, "origeny": 0, "fijas": 1}},
		{"recortar", Ventana(r, foto, corte(0, 0, 500, 500), nil), numeros{"izquierda": 0.2, "arriba": 0.1, "derecha": 0.04, "columnas": 3, "filas": 2, "medianil": 0.02, "metros": 2.5, "origenx": 0.5, "origeny": 0, "fijas": 1}},
		{"a la mitad", Tamanyo(r, foto, image.Pt(500, 300), 1, 0), numeros{"izquierda": 0.1, "arriba": 0.05, "derecha": 0.02, "columnas": 3, "filas": 2, "medianil": 0.01, "metros": 5, "origenx": 0.25, "origeny": 0, "fijas": 1}},
	} {
		if hay := c.sale.Ayudas.Params; !maps.EqualFunc(hay, c.quiere, func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }) {
			t.Errorf("%s: %v\ny tenía que ser %v", c.que, hay, c.quiere)
		}
	}
	if r.Ayudas.Params["origenx"] != 0.25 || r.Ayudas.Verticales[0] != 0.2 || r.Ayudas.Horizontales[0] != 0.7 {
		t.Error("ha cambiado la que se le dio")
	}
	// Una cuadrícula sin centro va con la esquina de la hoja, mida lo que mida.
	if q := Ventana(conAyudas(numeros{"rejilla": 1}), foto, corte(130, 0, 630, 600), nil).Ayudas.Params; q["centrox"] != 0 || math.Abs(q["cada1"]-0.05*1000/600) > 1e-9 {
		t.Errorf("la de la esquina: %v", q)
	}
	// Lo que se va demasiado lejos se queda en el límite.
	lejos := conAyudas(numeros{"izquierda": 0.9, "metros": 1e9})
	if err := Ventana(lejos, foto, corte(990, 590, 1000, 600), nil).Valida(); err != nil {
		t.Error(err)
	}
}

// Una vista guardada sigue mirando al mismo sitio de la foto e igual de cerca; si se recorta ese sitio, al
// borde.
func TestLasVistasGuardadasMiranALoMismo(t *testing.T) {
	foto := image.Pt(1000, 600)
	for _, c := range cambiosDePrueba {
		r := conAyudas(numeros{"rejilla": 1})
		r.Ayudas.Vistas = []model.VistaGuardada{{Nombre: "a", Params: numeros{"x": 0.6, "y": 0.4, "z": 3, "giro": 5}}}
		sale := c.hace(r, foto)
		if err := sale.Valida(); err != nil {
			t.Fatalf("%s: %v", c.que, err)
		}
		antes, ahora := render.EncuadreDe(foto, r), render.EncuadreDe(foto, sale)
		w0, h0 := antes.Medidas()
		w1, h1 := ahora.Medidas()
		va := func(x, y float64) (float64, float64) { return ahora.AMarco(antes.AFoto(x, y)) }
		x, y := va(0.6, 0.4)
		x2, y2 := va(0.7, 0.4)
		x3, y3 := va(0.6, 0.5)
		// Lo que ocupa en la mesa un trozo de antes, y lo que ocupa ahora.
		ocupa := math.Abs((x2-x)*(y3-y)-(x3-x)*(y2-y)) * w1 * h1 / (max(w1, h1) * max(w1, h1))
		z := 3 * math.Sqrt(0.01*w0*h0/(max(w0, h0)*max(w0, h0))/ocupa)
		x = min(1, x)
		q := sale.Ayudas.Vistas[0].Params
		if !casiIguales([]float64{q["x"], q["y"], q["z"], q["giro"]}, []float64{x, y, z, 5}) {
			t.Errorf("%s: mira a %v; tenía que mirar a %v", c.que, q, []float64{x, y, z})
		}
		if v := r.Ayudas.Vistas[0].Params; v["x"] != 0.6 || v["z"] != 3 {
			t.Errorf("%s: ha cambiado la receta de antes: %v", c.que, v)
		}
	}
}

func TestLasMuestrasSiguenEnSuPuntoDeLaFoto(t *testing.T) {
	foto := image.Pt(1000, 600)
	for _, c := range cambiosDePrueba {
		r := conAyudas(nil)
		r.Ayudas.Muestras = []model.Muestra{
			{Params: numeros{"x": 0.6, "y": 0.4, "modelo": 5}},
			{Params: numeros{"x": 0.01, "y": 0.99, "modelo": 0}}, // en la esquina: al recortar, se va
		}
		sale := c.hace(r, foto)
		if err := sale.Valida(); err != nil {
			t.Fatalf("%s: %v", c.que, err)
		}
		antes, ahora := render.EncuadreDe(foto, r), render.EncuadreDe(foto, sale)
		var esperadas []model.Muestra
		for _, m := range r.Ayudas.Muestras {
			x, y := ahora.AMarco(antes.AFoto(m.Params["x"], m.Params["y"]))
			if min(x, y) >= 0 && max(x, y) <= 1 {
				esperadas = append(esperadas, model.Muestra{Params: numeros{"x": x, "y": y, "modelo": m.Params["modelo"]}})
			}
		}
		if len(sale.Ayudas.Muestras) != len(esperadas) {
			t.Errorf("%s: quedan %v, y tenían que quedar %v", c.que, sale.Ayudas.Muestras, esperadas)
			continue
		}
		for i, m := range sale.Ayudas.Muestras {
			q, si := m.Params, esperadas[i].Params
			if !casiIguales([]float64{q["x"], q["y"], q["modelo"]}, []float64{si["x"], si["y"], si["modelo"]}) {
				t.Errorf("%s: la muestra %d está en %v; tenía que estar en %v", c.que, i, q, si)
			}
		}
		if v := r.Ayudas.Muestras; len(v) != 2 || v[0].Params["x"] != 0.6 || v[1].Params["y"] != 0.99 {
			t.Errorf("%s: ha cambiado la receta de antes: %v", c.que, v)
		}
	}
}
