// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
)

// lasMediciones son las de geometría propia, en una hoja de 400 por 300 como se ve.
func lasMediciones(t *testing.T, d *PDFDoc) []Anotacion {
	t.Helper()
	p := func(v ...float64) [][2]float64 {
		var out [][2]float64
		for i := 0; i < len(v); i += 2 {
			c := enPagina(t, d, [4]float64{v[i], v[i+1], v[i], v[i+1]})
			out = append(out, [2]float64{c[0], c[1]})
		}
		return out
	}
	return []Anotacion{
		{Tipo: AnotAngulo, Puntos: p(120, 200, 20, 200, 20, 280)},                               // recto, y cabe dentro
		{Tipo: AnotAngulo, Puntos: p(260, 220, 180, 220, 258, 240)},                             // estrecho: por detrás
		{Tipo: AnotDiametro, Puntos: p(290, 250, 380, 250)},                                     //
		{Tipo: AnotRadio, Puntos: p(290, 200, 362, 200), Escala: 100},                           // 72 pt son 2,54 m
		{Tipo: AnotArco, Puntos: p(20, 100, 70, 150, 120, 100), Escala: 100},                    // de 50 pt de radio
		{Tipo: AnotArco, Puntos: p(150, 150, 164.64, 114.64, 200, 100)},                         // al revés y de un cuarto
		{Tipo: AnotCirculo, Puntos: p(270, 120, 306, 120), Grosor: 4},                           // de 36 pt de radio
		{Tipo: AnotVolumen, Puntos: p(20, 20, 20, 70, 120, 70, 120, 20), Escala: 50, Altura: 3}, // 1,556 m² de base
	}
}

func conSuTinta(marcas []Anotacion) []Anotacion {
	for i := range marcas {
		marcas[i].Color = [3]float64{0.1, 0.2, 0.8}
	}
	return marcas
}

// Cada una dice lo que mide, y otro lector sabe qué es.
func TestLoQueDiceCadaMedicion(t *testing.T) {
	t.Parallel()
	d := paginaEnBlanco(t, "0 0 400 300", 0)
	d = comentado(t, d, lasMediciones(t, d)...)
	visto := make([]string, 0, 8)
	for _, c := range d.comentariosEnumerados() {
		sub, _ := c.dict["Subtype"].(pdfName)
		it, _ := c.dict["IT"].(pdfName)
		visto = append(visto, string(sub)+" "+string(it)+" "+d.loQueDice(c.dict))
	}
	quiero := "PolyLine PolyLineAngle 90.0°|PolyLine PolyLineAngle 14.4°|Line LineDimension Ø 31.8 mm|Line LineDimension R 2.54 m|" +
		"PolyLine PolyLineRadius R 1.76 m|PolyLine PolyLineRadius R 17.6 mm|Circle CircleDimension 5.1 cm²|Polygon PolygonVolume 4.667 m³"
	if got := strings.Join(visto, "|"); got != quiero {
		t.Errorf("dicen\n%s\nquería\n%s", got, quiero)
	}
}

func TestLasUnidadesDeLoMedido(t *testing.T) {
	t.Parallel()
	for got, quiero := range map[string]string{
		enLongitud(999.94): "999.9 mm", enLongitud(1000): "1.00 m",
		enArea(999999): "10000.0 cm²", enArea(1e6): "1.00 m²",
		enVolumen(999999): "1000.0 cm³", enVolumen(1e6): "0.001 m³", enVolumen(2.5e9): "2.500 m³",
	} {
		if got != quiero {
			t.Errorf("sale %q; quería %q", got, quiero)
		}
	}
	for _, c := range []struct {
		puntos [][2]float64
		quiero float64
	}{
		{[][2]float64{{10, 0}, {0, 0}, {0, 5}}, 90},
		{[][2]float64{{0, 5}, {0, 0}, {10, 0}}, 90},
		{[][2]float64{{10, 0}, {0, 0}, {-7, 0}}, 180},
		{[][2]float64{{10, 0}, {0, 0}, {-3, -3}}, 135},
		{[][2]float64{{10, 0}, {0, 0}}, 0},
	} {
		if got := anguloDe(c.puntos); math.Abs(got-c.quiero) > 1e-9 {
			t.Errorf("%v abre %v grados; quería %v", c.puntos, got, c.quiero)
		}
	}
}

// En una página girada se ven igual, con lo medido derecho.
func TestMedicionesEnPaginaGirada(t *testing.T) {
	t.Parallel()
	medida := func(giro int) *image.RGBA {
		d := paginaEnBlanco(t, hojasGiradas[giro], giro)
		return pintadaRGBA(t, comentado(t, d, conSuTinta(lasMediciones(t, d))...).buf)
	}
	quiero := medida(0)
	for _, giro := range []int{90, 180, 270} {
		mismaHoja(t, "girada", medida(giro), quiero)
	}
}

// Dónde queda lo dibujado: el arco pasa por sus tres puntos, el círculo llega a donde se midió y
// el ángulo lleva el suyo entre los lados.
func TestPorDondePasaCadaMedicion(t *testing.T) {
	t.Parallel()
	azul := [3]float64{0.1, 0.2, 0.8}
	for nombre, c := range map[string]struct {
		marca  Anotacion
		hay    [][2]float64
		vacios [][2]float64
	}{
		"arco": {
			Anotacion{Tipo: AnotArco, Puntos: [][2]float64{{100, 150}, {150, 200}, {200, 150}}},
			[][2]float64{{100, 152}, {150, 200}, {200, 152}, {114.64, 185.36}},
			[][2]float64{{150, 100}, {114.64, 114.64}, {125, 175}, {150, 150}},
		},
		"arco al revés, de más de media vuelta": {
			Anotacion{Tipo: AnotArco, Puntos: [][2]float64{{185.36, 185.36}, {200, 150}, {114.64, 185.36}}},
			[][2]float64{{200, 150}, {150, 100}, {100, 150}, {185.36, 114.64}},
			[][2]float64{{150, 200}, {150, 150}},
		},
		"círculo": {
			Anotacion{Tipo: AnotCirculo, Puntos: [][2]float64{{150, 150}, {150, 110}}, Grosor: 6},
			[][2]float64{{150, 110}, {150, 112}, {150, 108}, {190, 150}, {110, 150}},
			[][2]float64{{150, 105}, {150, 116}, {195, 150}},
		},
		"ángulo": {
			Anotacion{Tipo: AnotAngulo, Puntos: [][2]float64{{250, 100}, {150, 100}, {150, 200}}},
			[][2]float64{{200, 100}, {150, 150}, {150 + 24*math.Sqrt2/2, 100 + 24*math.Sqrt2/2}},
			[][2]float64{{150 - 24*math.Sqrt2/2, 100 - 24*math.Sqrt2/2}, {200, 150}},
		},
	} {
		c.marca.Color = azul
		d := comentado(t, paginaEnBlanco(t, "0 0 300 300", 0), c.marca)
		img := pintada(t, d, 0)
		tinta := func(p [2]float64) bool {
			r, _, _, _ := img.At(int(p[0]*2), int((300-p[1])*2)).RGBA()
			return r < 0x9000
		}
		for _, p := range c.hay {
			if !tinta(p) {
				t.Errorf("%s: no pasa por %v", nombre, p)
			}
		}
		for _, p := range c.vacios {
			if tinta(p) {
				t.Errorf("%s: pasa por %v", nombre, p)
			}
		}
		// La caja abarca el dibujo: sin ella, un lector que no lo redibuja lo recorta.
		caja, _ := (&lienzo{d: d}).rectangulo(d.comentariosEnumerados()[0].dict["Rect"])
		for _, p := range c.hay {
			if p[0] < caja[0] || p[0] > caja[2] || p[1] < caja[1] || p[1] > caja[3] {
				t.Errorf("%s: su caja %v deja fuera %v", nombre, caja, p)
			}
		}
	}
}

// loRotuladoEn es dónde empieza lo escrito en el primer comentario.
func loRotuladoEn(t *testing.T, d *PDFDoc) (x, y float64) {
	t.Helper()
	ap, _ := d.resolver(d.comentariosEnumerados()[0].dict["AP"].(pdfDict)["N"]).(*pdfStream)
	datos, err := d.datosDeFlujo(ap)
	if err != nil {
		t.Fatal(err)
	}
	campos := strings.Fields(string(datos))
	for i, c := range campos {
		if c == "Tm" {
			return leido(t, campos[i-2]), leido(t, campos[i-1])
		}
	}
	t.Fatalf("no lleva nada escrito: %s", datos)
	return 0, 0
}

// Lo que abre un ángulo va entre sus lados si cabe, y si no, por detrás del vértice.
func TestElRotuloDeUnAnguloNoPisaSusLados(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		grados, largo float64
		dentro        bool
	}{{90, 100, true}, {150, 100, true}, {40, 100, true}, {15, 100, true}, {10, 100, false}, {90, 20, false}, {0.2, 100, false}} {
		s, co := math.Sincos(c.grados * math.Pi / 180)
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{
			Tipo: AnotAngulo, Puntos: [][2]float64{{200 + c.largo, 100}, {200, 100}, {200 + c.largo*co, 100 + c.largo*s}},
		})
		x, y := loRotuladoEn(t, d)
		ancho := nuevaLetraAnot().ancho(d.loQueDice(d.comentariosEnumerados()[0].dict), 11)
		cx, cy := x+ancho/2-200, y+0.35*11-100 // su centro, desde el vértice
		if dentro := cy > 0 && math.Atan2(cy, cx)*180/math.Pi < c.grados; dentro != c.dentro {
			t.Errorf("%v° con lados de %v: lo escrito está en (%.1f, %.1f)", c.grados, c.largo, cx, cy)
		}
		if c.dentro {
			// Ni la esquina de abajo pisa el primer lado, ni la de arriba el segundo.
			for _, e := range [4][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
				ex, ey := cx+e[0]*ancho/2, cy+e[1]*5.5
				if a := math.Atan2(ey, ex) * 180 / math.Pi; a < 0 || a > c.grados {
					t.Errorf("%v°: la esquina (%.1f, %.1f) se sale", c.grados, ex, ey)
				}
			}
		}
	}
}

// En pico, la línea gorda de un ángulo estrecho pincharía por detrás del vértice.
func TestElVerticeDeUnAnguloNoPincha(t *testing.T) {
	t.Parallel()
	s, co := math.Sincos(15 * math.Pi / 180)
	img := pintada(t, comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{
		Tipo: AnotAngulo, Puntos: [][2]float64{{300, 100}, {200, 100}, {200 + 100*co, 100 + 100*s}}, Grosor: 4,
	}), 0)
	if hay := img.RGBAAt(2*199, 2*200); hay.R > 200 && hay.G > 200 && hay.B > 200 {
		t.Fatalf("en el vértice no hay línea: %v", hay)
	}
	if hay := img.RGBAAt(393, 2*200); hay != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("por detrás del vértice, más allá de media línea, hay %v", hay)
	}
}

// En una línea corta, lo escrito va por encima: en su hueco pisaría las flechas.
func TestElRotuloNoPisaLasFlechas(t *testing.T) {
	t.Parallel()
	for largo, enLaLinea := range map[float64]bool{72: false, 100: true} {
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotRadio, Puntos: [][2]float64{{100, 100}, {100 + largo, 100}}})
		if _, y := loRotuladoEn(t, d); y < 100 != enLaLinea {
			t.Errorf("con %v puntos, lo escrito empieza en %v", largo, y)
		}
	}
}

// Estirada, dice lo nuevo: un radio al doble, su área y su volumen por cuatro, y un ángulo, lo que
// abra. Y rizar el borde de lo medido no borra lo que mide.
func TestLasMedicionesSeRecalculan(t *testing.T) {
	t.Parallel()
	doble := [][2]float64{{20, 20}, {20, 120}, {120, 120}}
	for _, c := range []struct {
		marca         Anotacion
		cambio        ComentarioCambiado
		antes, quiero string
	}{
		{Anotacion{Tipo: AnotCirculo, Puntos: [][2]float64{{100, 100}, {136, 100}}}, ComentarioCambiado{Rect: &[4]float64{27, 27, 173, 173}}, "5.1 cm²", "20.4 cm²"},
		{Anotacion{Tipo: AnotArco, Puntos: [][2]float64{{20, 20}, {20, 70}, {70, 70}}}, ComentarioCambiado{Puntos: doble}, "R 12.5 mm", "R 25.0 mm"},
		{Anotacion{Tipo: AnotAngulo, Puntos: [][2]float64{{70, 20}, {20, 20}, {20, 70}}}, ComentarioCambiado{Puntos: [][2]float64{{70, 20}, {20, 20}, {70, 70}}}, "90.0°", "45.0°"},
		{Anotacion{Tipo: AnotVolumen, Puntos: [][2]float64{{20, 20}, {20, 70}, {70, 70}}, Escala: 100, Altura: 2}, ComentarioCambiado{Puntos: doble}, "3.111 m³", "12.444 m³"},
		{Anotacion{Tipo: AnotRadio, Puntos: [][2]float64{{20, 20}, {92, 20}}}, ComentarioCambiado{Puntos: [][2]float64{{20, 20}, {20, 164}}}, "R 25.4 mm", "R 50.8 mm"},
	} {
		d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), c.marca)
		antes := d.AnotacionesDelDocumento()[0].Texto
		if ahora := cambiado(t, d, c.cambio).AnotacionesDelDocumento()[0].Texto; antes != c.antes || ahora != c.quiero {
			t.Errorf("%s: de %q a %q; quería de %q a %q", c.marca.Tipo, antes, ahora, c.antes, c.quiero)
		}
	}
	nube := 1.0
	for _, marca := range []Anotacion{
		{Tipo: AnotArea, Puntos: [][2]float64{{20, 20}, {20, 120}, {120, 120}, {120, 20}}},
		{Tipo: AnotCirculo, Puntos: [][2]float64{{100, 100}, {160, 100}}},
	} {
		c := ComentarioCambiado{}
		c.Nube = &nube
		loRotuladoEn(t, cambiado(t, comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), marca), c))
	}
	d := comentado(t, paginaEnBlanco(t, "0 0 400 300", 0), Anotacion{Tipo: AnotAngulo, Puntos: [][2]float64{{70, 20}, {20, 20}, {20, 70}}})
	if _, err := CambiarComentariosPDF(d, []ComentarioCambiado{{Puntos: [][2]float64{{1, 1}, {2, 2}}}}); err == nil {
		t.Error("un ángulo se queda con dos puntos")
	}
}

func TestLoQueNoSePuedeMedir(t *testing.T) {
	t.Parallel()
	d := paginaEnBlanco(t, "0 0 400 300", 0)
	base := [][2]float64{{20, 20}, {20, 70}, {70, 70}}
	for _, a := range []Anotacion{
		{Tipo: AnotAngulo, Puntos: base[:2]},
		{Tipo: AnotAngulo, Puntos: [][2]float64{{20, 20}, {20, 20}, {70, 70}}},
		{Tipo: AnotAngulo, Puntos: [][2]float64{{20, 20}, {70, 70}, {70, 70}}},
		{Tipo: AnotArco, Puntos: base[:2]},
		{Tipo: AnotArco, Puntos: [][2]float64{{20, 20}, {40, 40}, {70, 70}}},
		{Tipo: AnotDiametro, Puntos: [][2]float64{{20, 20}, {20, 20}}},
		{Tipo: AnotRadio, Puntos: base},
		{Tipo: AnotCirculo, Puntos: base[:1]},
		{Tipo: AnotVolumen, Puntos: base},
		{Tipo: AnotVolumen, Puntos: base[:2], Altura: 1},
		{Tipo: AnotVolumen, Puntos: base, Altura: -1},
		{Tipo: AnotVolumen, Puntos: base, Altura: math.Inf(1)},
	} {
		if _, err := AnadirAnotacionesPDF(d, []Anotacion{a}); err == nil {
			t.Errorf("%s con %v se da por buena", a.Tipo, a.Puntos)
		}
	}
}

func leido(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
