// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"math"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// deTrazado es un cuadrado de 100×100 en el centro de un marco de 200×200.
func deTrazado(q numeros, mas func(*domain.Paso)) domain.Paso {
	p := domain.Paso{Tipo: domain.PasoTrazado, Figura: domain.FiguraRectangulo, Params: numeros{"x": 0.5, "y": 0.5, "ancho": 0.5}}
	for k, v := range q {
		p.Params[k] = v
	}
	if mas != nil {
		mas(&p)
	}
	return p
}

func sobreNegro(t *testing.T, p ...domain.Paso) func(que string, x, y, r, g, b int) {
	m := pintadaEn(t, lisa(200, 200, 0, 0, 0, 255), p...)
	return func(que string, x, y, r, g, b int) {
		t.Helper()
		if sale := colorEn(m, x, y); !parecidos(sale, [4]int{r, g, b, 255}, 2) {
			t.Errorf("%s: en (%d, %d) hay %v y es %v", que, x, y, sale, []int{r, g, b})
		}
	}
}

// El relleno y la línea se juntan: la línea encima, o detrás; de dentro, en el medio o de fuera.
//
// VISTO EN ROJO (2026-12-30): con la línea siempre encima y con lo de debajo sin restar lo que tapa.
func TestUnaFormaConSuLinea(t *testing.T) {
	t.Parallel()
	roja := numeros{"tinta": 1, "r": 1}
	con := func(q numeros) numeros {
		for k, v := range roja {
			q[k] = v
		}
		q["lineatinta"], q["lb"], q["grosor"] = 1, 1, 0.1 // 20 píxeles, azul
		return q
	}
	hay := sobreNegro(t, deTrazado(numeros{"tinta": 1, "r": 1, "g": 0.5}, nil))
	hay("lisa", 100, 100, 255, 128, 0)
	hay("justo dentro", 50, 50, 255, 128, 0)
	hay("fuera", 49, 100, 0, 0, 0)

	hay = sobreNegro(t, deTrazado(con(numeros{}), nil))
	hay("la línea pisa el relleno", 55, 100, 0, 0, 255)
	hay("y sale por fuera", 45, 100, 0, 0, 255)
	hay("el relleno sigue", 62, 100, 255, 0, 0)

	hay = sobreNegro(t, deTrazado(con(numeros{"detras": 1}), nil))
	hay("detrás, el relleno la tapa", 55, 100, 255, 0, 0)
	hay("y por fuera se ve", 45, 100, 0, 0, 255)

	hay = sobreNegro(t, deTrazado(con(numeros{"lado": 1}), nil))
	hay("por dentro llega al doble", 68, 100, 0, 0, 255)
	hay("y no sale", 48, 100, 0, 0, 0)

	hay = sobreNegro(t, deTrazado(con(numeros{"lado": 2}), nil))
	hay("por fuera llega al doble", 32, 100, 0, 0, 255)
	hay("y no entra", 52, 100, 255, 0, 0)

	hay = sobreNegro(t, deTrazado(con(numeros{"tapa": 0.5, "ltapa": 0.4}), nil))
	hay("medio relleno", 100, 100, 128, 0, 0)
	hay("la línea deja ver el relleno, que deja ver el fondo", 55, 100, 77, 0, 102)
	hay("fuera, solo ella", 45, 100, 0, 0, 102)

	hay = sobreNegro(t, deTrazado(con(numeros{"opacidad": 0.5}), nil))
	hay("la capa entera a medias", 55, 100, 0, 0, 128)

	hay = sobreNegro(t, deTrazado(numeros{"lineatinta": 1, "lg": 1, "grosor": 0.1}, nil))
	hay("sin relleno", 100, 100, 0, 0, 0)
	hay("solo la línea", 50, 100, 0, 255, 0)
}

// Los degradados se miden en la caja de la forma, y dan la vuelta con ella.
func TestTintasDeUnaForma(t *testing.T) {
	t.Parallel()
	aBlanco := []float64{0, 0, 0, 0, 1, 1, 1, 1, 1, 1}
	con := func(clase int, q numeros) func(string, int, int, int, int, int) {
		q["tinta"] = float64(clase)
		return sobreNegro(t, deTrazado(q, func(p *domain.Paso) { p.Paradas = aBlanco }))
	}
	gris := func(v float64) int { return int(math.Round(255 * v)) }
	hay := con(domain.TintaLineal, numeros{"x0": 0.2, "x1": 0.8})
	for x, v := range map[int]float64{52: 0, 80: (30.5 - 20) / 60, 100: (50.5 - 20) / 60, 145: 1} {
		hay("de lado a lado", x, 60, gris(v), gris(v), gris(v))
	}
	hay = con(domain.TintaLineal, numeros{"x0": 0.2, "x1": 0.8, "espejoh": 1})
	hay("en el espejo empieza por el otro lado", 119, 60, gris(10.5/60), gris(10.5/60), gris(10.5/60))
	hay = con(domain.TintaLineal, numeros{"x0": 0.2, "x1": 0.8, "angulo": 90})
	hay("girada, de arriba abajo", 60, 80, gris(10.5/60), gris(10.5/60), gris(10.5/60))

	hay = con(domain.TintaRadial, numeros{"x0": 0.5, "y0": 0.5, "x1": 1, "y1": 0.5})
	v := gris(math.Hypot(30.5, 0.5) / 50)
	hay("redondo, a la derecha", 130, 100, v, v, v)
	hay("redondo, abajo", 100, 130, v, v, v)

	hay = con(domain.TintaEliptica, numeros{"x0": 0.5, "y0": 0.5, "x1": 1, "y1": 0.5, "grueso": 0.5})
	hay("elíptico, a lo largo", 130, 100, v, v, v)
	v = gris(math.Hypot(0.5/50, 15.5/25))
	hay("elíptico, a lo ancho", 100, 115, v, v, v)

	hay = con(domain.TintaConica, numeros{"x0": 0.5, "y0": 0.5, "x1": 1, "y1": 0.5})
	hay("cónico, abajo", 100, 140, 64, 64, 64)
	hay("cónico, a la izquierda", 60, 99, 128, 128, 128)
	hay("cónico, arriba", 99, 60, 191, 191, 191)

	// La línea lleva el suyo, y uno transparente deja ver lo de debajo.
	hay = sobreNegro(t, deTrazado(numeros{"tinta": 1, "g": 1, "lineatinta": 2, "lx1": 1, "grosor": 0.1, "ltapa": 0.5}, func(p *domain.Paso) {
		p.ParadasLinea = []float64{0, 1, 0, 0, 0, 1, 1, 0, 0, 1}
	}))
	hay("donde empieza no tapa", 51, 100, 0, 254, 0)
	hay("a la mitad, un cuarto", 100, 55, 64, 191, 0)
	hay("donde acaba, la mitad", 148, 100, 127, 129, 0)
}

// Un QR con todo el texto que admite una receta cabe aguantando menos daño del que se pide, y uno que está fuera
// del marco no pinta nada.
func TestUnCodigoLlenoYUnaFormaDeFuera(t *testing.T) {
	t.Parallel()
	src := fotoDePrueba(60, 40)
	p := deTrazado(numeros{"tinta": 1, "nivel": 3}, func(p *domain.Paso) {
		p.Figura, p.Texto = domain.FiguraQR, string(bytes.Repeat([]byte("a"), domain.MaxTextoQR))
	})
	if bytes.Equal(pintadaEn(t, src, p).Pix, src.Pix) {
		t.Error("el código no se pinta")
	}
	if !bytes.Equal(pintadaEn(t, src, deTrazado(numeros{"tinta": 1, "x": 3}, nil)).Pix, src.Pix) {
		t.Error("una de fuera ha pintado algo")
	}
}

// Los efectos y el recorte de otra capa salen de lo que la forma tapa, como de cualquier otra.
func TestUnaFormaEsUnaCapa(t *testing.T) {
	t.Parallel()
	estrella := deTrazado(numeros{"tinta": 1, "r": 1, "g": 1, "b": 1, "lados": 5, "radio": 0.4}, func(p *domain.Paso) {
		p.Figura = domain.FiguraEstrella
		p.Efectos = []domain.Efecto{efecto(domain.EfectoContorno, numeros{"radio": 0.05, "r": 0, "g": 1, "alineacion": 0})}
	})
	recortada := domain.Paso{Tipo: domain.PasoRelleno, Params: numeros{"r": 1, "g": 0, "b": 0}, Recorta: true}
	hay := sobreNegro(t, estrella, recortada)
	hay("dentro", 100, 100, 255, 0, 0)
	hay("fuera", 55, 145, 0, 0, 0)
	suelta := sobreNegro(t, estrella)
	suelta("sin recortar nada", 100, 100, 255, 255, 255)
	suelta("el contorno", 100, 43, 0, 255, 0)
}
