// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"image/draw"
	"math"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func lienzo(x, y, ancho, alto float64) domain.Paso {
	return domain.Paso{Tipo: domain.PasoLienzo, Params: numeros{"x": x, "y": y, "ancho": ancho, "alto": alto}}
}

func aVeces(ancho, alto float64, modo int) domain.Paso {
	return domain.Paso{Tipo: domain.PasoTamanyo, Params: numeros{"ancho": ancho, "alto": alto, "modo": float64(modo)}}
}

func parteDe(m *image.NRGBA, r image.Rectangle) *image.NRGBA {
	dst := image.NewNRGBA(r.Sub(r.Min))
	draw.Draw(dst, dst.Rect, m, r.Min, draw.Src)
	return dst
}

// VISTO EN ROJO (2026-12-29): sin mover lo que había al sitio que le toca.
func TestElLienzoSeAgrandaYLoDeDentroNoCambia(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(100, 60)
	m := pintadaEn(t, foto, lienzo(-0.5, -0.25, 2, 1.5))
	if m.Rect != image.Rect(0, 0, 200, 90) {
		t.Fatalf("mide %v", m.Rect)
	}
	iguales(t, "la foto", parteDe(m, image.Rect(50, 15, 150, 75)), foto, 0)
	for _, p := range []image.Point{{0, 0}, {49, 40}, {150, 40}, {100, 14}, {100, 75}, {199, 89}} {
		if c := colorEn(m, p.X, p.Y); c != [4]int{} {
			t.Errorf("en %v, que es lo añadido, hay %v", p, c)
		}
	}
	verde := lienzo(-0.1, 0, 1, 1)
	verde.Params["r"], verde.Params["g"], verde.Params["b"] = 0, 1, 0
	m = pintadaEn(t, foto, verde)
	mirar(t, "lo añadido, de su color", m, 3, 30, [4]int{0, 255, 0, 255})
	iguales(t, "y lo que había", parteDe(m, image.Rect(10, 0, 100, 60)), parteDe(foto, image.Rect(0, 0, 90, 60)), 0)
}

// Lo que se pide de más se queda en lo que cabe, con su proporción.
//
// VISTO EN ROJO (2026-12-29): sin tope son 8000×8000.
func TestNiElTamanyoNiElLienzoSePasan(t *testing.T) {
	t.Parallel()
	for _, p := range []domain.Paso{aVeces(4, 4, domain.RemuestreoVecino), lienzo(-1, -1, 4, 4)} {
		e := EncuadreDe(image.Pt(4000, 2000), domain.Receta{Pasos: []domain.Paso{p}})
		w, h := e.Medidas()
		if w*h > domain.MaxPixelesDelMarco || w*h < 0.99*domain.MaxPixelesDelMarco || math.Abs(w/h-2) > 0.001 {
			t.Errorf("%s: %v×%v", p.Tipo, w, h)
		}
	}
	if w, h := EncuadreDe(image.Pt(4000, 10), domain.Receta{Pasos: []domain.Paso{aVeces(8, 8, 0)}}).Medidas(); w != domain.MaxLadoDelMarco || h != 40 {
		t.Errorf("una tira: %v×%v", w, h)
	}
	if w, h := EncuadreDe(image.Pt(3, 1000), domain.Receta{Pasos: []domain.Paso{aVeces(0.001, 0.5, 0)}}).Medidas(); w != 1 || h != 500 {
		t.Errorf("menos de un píxel: %v×%v", w, h)
	}
}

// VISTO EN ROJO (2026-12-29): sin ensanchar el núcleo al reducir, las rayas de un píxel salen con
// aguas; sin multiplicar por lo que tapan, el borde del cuadro sale negro.
func TestCambiarDeTamanyo(t *testing.T) {
	t.Parallel()
	modos := []int{domain.RemuestreoVecino, domain.RemuestreoBilineal, domain.RemuestreoBicubico, domain.RemuestreoLanczos, domain.RemuestreoLanczosRedondo}
	rayas := image.NewNRGBA(image.Rect(0, 0, 90, 90))
	for y := range 90 {
		for x := range 90 {
			v := uint8(255 * ((x + y) % 2))
			copy(rayas.Pix[rayas.PixOffset(x, y):], []uint8{v, v, v, 255})
		}
	}
	suelto := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	for y := 10; y < 30; y++ {
		for x := 10; x < 30; x++ {
			copy(suelto.Pix[suelto.PixOffset(x, y):], []uint8{250, 200, 20, 255})
		}
	}
	for _, modo := range modos {
		que := domain.Remuestreos[modo]
		m := pintadaEn(t, lisa(70, 50, 10, 120, 240, 255), aVeces(1.7, 0.3, modo))
		if m.Rect != image.Rect(0, 0, 119, 15) {
			t.Fatalf("%s: mide %v", que, m.Rect)
		}
		iguales(t, que+", de un color", m, lisa(119, 15, 10, 120, 240, 255), 1)

		m = pintadaEn(t, suelto, aVeces(2.5, 2.5, modo))
		mirar(t, que+", dentro", m, 50, 50, [4]int{250, 200, 20, 255})
		mirar(t, que+", fuera", m, 5, 5, [4]int{})
		for o := 0; o < len(m.Pix); o += 4 {
			if q := m.Pix[o : o+4]; q[3] > 40 && (q[0] < 240 || q[1] < 190) {
				t.Errorf("%s: el borde de lo transparente se ensucia: %v", que, q)
				break
			}
		}
		if modo == domain.RemuestreoVecino {
			continue
		}
		m = pintadaEn(t, rayas, aVeces(0.4, 0.4, modo))
		if a, b := colorEn(m, 18, 18), colorEn(m, 17, 20); !parecidos(a, [4]int{128, 128, 128, 255}, 14) || !parecidos(b, a, 14) {
			t.Errorf("%s: al reducir unas rayas de un píxel quedan %v y %v", que, a, b)
		}
	}
	// Una pendiente sigue siéndolo: cada método cae donde el de al lado.
	rampa := image.NewNRGBA(image.Rect(0, 0, 64, 4))
	for o := range 256 {
		rampa.Pix[4*o], rampa.Pix[4*o+1], rampa.Pix[4*o+2], rampa.Pix[4*o+3] = uint8(4*(o%64)), 0, 0, 255
	}
	for _, modo := range modos {
		m := pintadaEn(t, rampa, aVeces(4, 1, modo))
		for _, x := range []int{20, 100, 201, 230} {
			if hay, toca := colorEn(m, x, 2)[0], (float64(x)+0.5)/4*4-2; math.Abs(float64(hay)-toca) > 2.6 {
				t.Errorf("%s: en %d de la pendiente hay %d y tocaba %v", domain.Remuestreos[modo], x, hay, toca)
			}
		}
	}
}

// Un dibujo a píxeles, agrandado: una escalera pasa a ser una diagonal, y ninguno inventa colores
// donde todo es liso.
//
// VISTO EN ROJO (2026-12-29): con la esquina girada al revés.
func TestAgrandarUnDibujoAPixeles(t *testing.T) {
	t.Parallel()
	m := lisa(16, 16, 255, 255, 255, 255)
	for y := range 16 {
		for x := range y + 1 {
			copy(m.Pix[m.PixOffset(x, y):], []uint8{0, 0, 0, 255})
		}
	}
	for _, n := range []int{2, 3, 4} {
		xbr := pintadaEn(t, m, aVeces(float64(n), float64(n), domain.RemuestreoXBR))
		epx := pintadaEn(t, m, aVeces(float64(n), float64(n), domain.RemuestreoEPX))
		if xbr.Rect.Dx() != 16*n || epx.Rect.Dx() != 16*n {
			t.Fatalf("×%d miden %v y %v", n, xbr.Rect, epx.Rect)
		}
		// Lo que se aparta de la recta el borde de cada fila, en píxeles de los de antes.
		peor := func(m *image.NRGBA) (d float64) {
			for y := 4 * n; y < 12*n; y++ {
				negro := 0.0
				for x := range 16 * n {
					negro += 1 - float64(colorEn(m, x, y)[0])/255
				}
				d = max(d, math.Abs(negro-(float64(y)+0.5)-float64(n)/2)/float64(n))
			}
			return d
		}
		if a, b := peor(xbr), peor(epx); a > 0.13 || b > 0.35 {
			t.Errorf("×%d: el borde se aparta %.2f y %.2f", n, a, b)
		}
		grises := 0
		for o := 0; o < len(epx.Pix); o += 4 {
			if v := epx.Pix[o]; v != 0 && v != 255 {
				grises++
			}
		}
		if grises > 0 {
			t.Errorf("×%d: el que solo elige ha hecho %d grises", n, grises)
		}
		mirar(t, "lejos del borde", xbr, 14*n, 2*n, [4]int{255, 255, 255, 255})
		mirar(t, "y al otro lado", xbr, 2*n, 14*n, [4]int{0, 0, 0, 255})
	}
}

// Una capa que dice dónde se nota sigue en lo mismo aunque después se amplíe, se gire y se agrande.
func TestUnaMascaraSigueALaFotoPorElLienzo(t *testing.T) {
	t.Parallel()
	foto := situada(200, 160)
	manda := domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mascara: &domain.Mascara{
		Tipo: domain.MascaraRadial, Params: numeros{"x": 0.25, "y": 0.75, "rx": 0.1, "ry": 0.1, "angulo": 0, "difuminado": 0},
	}}
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{
		lienzo(-0.25, -0.5, 1.5, 2), {Tipo: domain.PasoGiro, Params: numeros{"grados": 90}}, aVeces(2, 2, domain.RemuestreoBilineal), manda,
	}}
	m := pintadaEn(t, foto, r.Pasos...)
	if m.Rect != image.Rect(0, 0, 640, 600) {
		t.Fatalf("mide %v", m.Rect)
	}
	x, y := EncuadreDe(foto.Rect.Size(), r).AMarco(0.25, 0.75)
	cx, cy := int(x*640), int(y*600)
	mirar(t, "el centro", m, cx, cy, [4]int{255, 0, 0, 255})
	for _, d := range []image.Point{{36, 0}, {-36, 0}, {0, 36}, {0, -36}} {
		mirar(t, "dentro", m, cx+d.X, cy+d.Y, [4]int{255, 0, 0, 255})
		if c := colorEn(m, cx+d.X*44/36, cy+d.Y*44/36); parecidos(c, [4]int{255, 0, 0, 255}, 30) {
			t.Errorf("el círculo no mide lo suyo: a %v hay %v", d, c)
		}
	}
}

// Agrandar el lienzo no mueve ni un píxel de lo que ya estaba pintado, y deja pintar en lo que añade.
//
// VISTO EN ROJO (2026-12-29): sin contar dónde empieza la foto en la simetría, en el papel, al
// mezclar, al difuminar una zona, al licuar y en la turbulencia.
func TestSePintaTambienFueraDeLaFoto(t *testing.T) {
	t.Parallel()
	foto := situada(200, 160)
	punta := domain.Punta{
		Params:  numeros{"separa": 0.3, "flujo": 0.6, "texmodo": 1, "texescala": 0.5},
		Varia:   []domain.Variacion{{Que: "tamanyo", Con: "azar", Cuanto: 0.5}, {Que: "x", Con: "azar", Cuanto: 0.7}},
		Textura: &domain.Dibujo{Serie: "papel"},
	}
	enLinea := func(t domain.Trazo) domain.Trazo {
		t.Linea, t.Alcance = domain.Apretada(t.Puntos)
		t.Puntos = nil
		return t
	}
	zona := dado(0, nil, 0.2, 0.2, 0.7, 0.3, 0.5, 0.8)
	borrosa := caja("", 0.2, 0.2, 0.6, 0.6)
	borrosa.Params = numeros{"difuminado": 0.4}
	licua := func(modo, dx float64) domain.Paso {
		return retoque(domain.Paso{
			Tipo: domain.PasoLicuar, Params: numeros{"modo": modo, "fuerza": 0.8, "dx": dx, "dy": 0},
			Mascara: &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.15, Dureza: 0.3, Puntos: []float64{0.4, 0.4, 0.55, 0.6}}}},
		})
	}
	for _, c := range []struct {
		que  string
		paso domain.Paso
	}{
		{"un trazo", pintura1([]domain.Trazo{dado(0.05, nil, 0.2, 0.2, 0.8, 0.7)})},
		{"con espejo", pintura1([]domain.Trazo{dado(0.03, numeros{"simetria": 3, "espejo": 1, "sx": 0.4, "sy": 0.6}, 0.2, 0.2, 0.3, 0.5)})},
		{"una punta con papel", pintura1([]domain.Trazo{con1(dado(0.12, nil, 0.2, 0.3, 0.8, 0.6))}, punta)},
		{"una zona", pintura1([]domain.Trazo{zona})},
		{"mezclando con lo de debajo", pintura1([]domain.Trazo{dado(0.2, numeros{"brocha": 1, "debajo": 1}, 0.3, 0.3, 0.7, 0.6)})},
		{"una selección difuminada", domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mascara: &borrosa}},
		{"por parecido", domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mascara: &domain.Mascara{
			Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.2, Dureza: 1, Puntos: []float64{0.5, 0.5}, Params: numeros{"tolerancia": 0.1}}},
		}}},
		{"empujar", licua(domain.LicuarEmpujar, 0)},
		{"turbulencia", licua(domain.LicuarTurbulencia, 0)},
	} {
		solo := pintadaEn(t, foto, c.paso)
		m := pintadaEn(t, foto, lienzo(-0.5, -0.25, 2, 1.5), c.paso)
		if sumaDe(solo) == sumaDe(foto) {
			t.Errorf("%s: no se nota", c.que)
		}
		iguales(t, c.que, parteDe(m, image.Rect(100, 40, 300, 200)), solo, 3)
	}
	fuera := domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mascara: &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.05, Dureza: 1, Puntos: []float64{-0.4, 0.5}}}}}
	for que, p := range map[string]domain.Paso{
		"un trazo":    pintura1([]domain.Trazo{dado(0.05, nil, -0.4, 0.5)}),
		"en línea":    pintura1([]domain.Trazo{enLinea(dado(0.05, nil, -0.4, 0.5))}),
		"una máscara": fuera,
	} {
		m := pintadaEn(t, foto, lienzo(-0.5, -0.25, 2, 1.5), p)
		mirar(t, que+" fuera de la foto", m, 20, 120, [4]int{255, 0, 0, 255})
		mirar(t, que+", y a su lado nada", m, 40, 120, [4]int{})
	}
	// En un lienzo enorme se pinta más en pequeño, pero en su sitio.
	lejos := pintura1([]domain.Trazo{enLinea(dado(0.5, nil, 25, -10))})
	m := pintadaEn(t, lisa(100, 80, 9, 9, 9, 255), lienzo(-30, -30, 60, 60), lejos)
	mirar(t, "a veinticinco fotos", m, 5500, 1600, [4]int{255, 0, 0, 255})
	mirar(t, "y al lado", m, 5700, 1600, [4]int{})
}

// La previa de una foto que se va a quedar en nada enseña esos píxeles, y la de una que crece no
// pinta más de los que hacen falta.
//
// VISTO EN ROJO (2026-12-29): contando los de la copia, y no los de la foto, sale a 30 y a 1000.
func TestLaPreviaDeUnTamanyo(t *testing.T) {
	t.Parallel()
	copia := fotoDePrueba(200, 100) // de una de 2000×1000
	de := Previa{Origen: image.Pt(2000, 1000), Lado: 200}
	mide := func(que string, w, h int, de Previa, pasos ...domain.Paso) {
		t.Helper()
		r := domain.Receta{Version: 1, Pasos: pasos}
		if m := Fuente(copia, r, de).Bounds(); m.Dx() != w || m.Dy() != h {
			t.Errorf("%s: %v, y tocaba %d×%d", que, m, w, h)
		}
	}
	mide("a 40 px", 40, 20, de, aVeces(0.02, 0.02, 1))
	mide("a la mitad", 200, 100, de, aVeces(0.5, 0.5, 1))
	mide("cinco veces", 200, 100, de, aVeces(5, 5, 1))
	mide("a 40 y vuelta", 200, 100, de, aVeces(0.02, 0.02, 1), aVeces(20, 20, 0))
	mide("un lienzo doble, sin pasarse", 200, 100, de, lienzo(-0.5, -0.5, 2, 2))
	mide("y para guardarla, entera", 400, 200, Previa{}, lienzo(-0.5, -0.5, 2, 2))

	// Lo que se pinta encima cae donde en la grande.
	grande := fotoDePrueba(800, 400)
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{
		lienzo(-0.25, 0, 1.25, 1), aVeces(0.5, 0.5, 1), pintura1([]domain.Trazo{dado(0.05, nil, 0.5, 0.5)}),
	}}
	x, y := EncuadreDe(grande.Rect.Size(), r).AMarco(0.5, 0.5)
	for _, lado := range []int{0, 250} {
		img, err := otrasDe(t.Context()).pintar(t.Context(), Original{Imagen: grande}, r, func(int, int) int { return lado })
		if err != nil {
			t.Fatal(err)
		}
		m := NRGBA(img)
		mirar(t, "el trazo", m, int(x*float64(m.Rect.Dx())), int(y*float64(m.Rect.Dy())), [4]int{255, 0, 0, 255})
	}
}
