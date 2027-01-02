// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// cobertura es lo que coge una máscara sobre una foto, de 0 a 255.
func cobertura(t *testing.T, foto *image.NRGBA, k domain.Mascara) *image.Alpha {
	t.Helper()
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{{Tipo: domain.PasoInvertir, Mascara: &k}}}
	if err := r.Valida(); err != nil {
		t.Fatal(err)
	}
	return Cobertura(foto, foto, domain.RecetaVacia(), &k, foto.Rect.Size(), nil)
}

func hasta(t *testing.T, que string, m *image.Alpha, x, y int, quiero, margen float64) {
	t.Helper()
	if hay := float64(m.AlphaAt(x, y).A); math.Abs(hay-quiero) > margen {
		t.Errorf("%s: en %d,%d coge %v y tocaba %v", que, x, y, hay, quiero)
	}
}

// caja es una zona rectangular, en fracciones de la foto.
func caja(op string, x0, y0, x1, y1 float64) domain.Mascara {
	return domain.Mascara{Tipo: domain.MascaraPincel, Op: op, Trazos: []domain.Trazo{{Puntos: []float64{x0, y0, x1, y0, x1, y1, x0, y1}}}}
}

func con(k domain.Mascara, params numeros) domain.Mascara {
	k.Params = params
	return k
}

// VISTO EN ROJO (2026-12-28), cada una quitando su cambio de `mascaraDe`.
func TestLoQueSeLeHaceAUnaSeleccion(t *testing.T) {
	t.Parallel()
	foto := lisa(1000, 1000, 100, 100, 100, 255)
	k := caja("", 0.4, 0.4, 0.6, 0.6)
	m := cobertura(t, foto, con(k, numeros{"crecer": 0.4})) // 20 píxeles
	hasta(t, "crecer", m, 385, 500, 255, 2)
	hasta(t, "crecer, más allá", m, 375, 500, 0, 2)
	hasta(t, "crecer, la esquina cuadrada", m, 384, 384, 255, 2)
	m = cobertura(t, foto, con(k, numeros{"crecer": 0.4, "redondo": 1}))
	hasta(t, "crecer redondo, el lado", m, 385, 500, 255, 2)
	hasta(t, "crecer redondo, la esquina", m, 384, 384, 0, 2)
	m = cobertura(t, foto, con(k, numeros{"crecer": -0.4}))
	hasta(t, "encoger, el borde", m, 415, 500, 0, 2)
	hasta(t, "encoger, dentro", m, 425, 500, 255, 2)

	for alineacion, sitios := range [][3]float64{{255, 0, 0}, {255, 255, 0}, {0, 255, 255}} {
		m = cobertura(t, foto, con(k, numeros{"contorno": 0.4, "alineacion": float64(alineacion)}))
		for i, x := range []int{395, 405, 415} {
			hasta(t, "contorno "+string(rune('0'+alineacion)), m, x, 500, sitios[i], 2)
		}
		hasta(t, "contorno, el centro", m, 500, 500, 0, 2)
	}

	// Alisar se come las esquinas y deja el borde igual de limpio.
	m = cobertura(t, foto, con(k, numeros{"alisado": 0.5}))
	hasta(t, "alisar, la esquina", m, 404, 404, 0, 8)
	hasta(t, "alisar, el lado por dentro", m, 404, 500, 255, 8)
	hasta(t, "alisar, el lado por fuera", m, 396, 500, 0, 8)

	suave := con(k, numeros{"suavizado": 1})
	antes := cobertura(t, foto, suave).AlphaAt(385, 500).A
	suave.Params["rampa"] = 0.8
	fuera := cobertura(t, foto, suave)
	suave.Params["rampa"] = -0.8
	dentro := cobertura(t, foto, suave)
	if a, b := fuera.AlphaAt(385, 500).A, dentro.AlphaAt(385, 500).A; antes < 30 || antes > 100 || a < 2*antes || b != 0 {
		t.Errorf("la rampa pasa de %d a %d hacia fuera y %d hacia dentro", antes, a, b)
	}
}

// VISTO EN ROJO (2026-12-28): sin `Dentro` la caja no se mueve, y sin la guarda de fuera, lo que
// llega de más allá del marco coge.
func TestUnaSeleccionSeMueveConSuSitio(t *testing.T) {
	t.Parallel()
	foto := lisa(400, 200, 100, 100, 100, 255)
	k := caja("", 0.4, 0.4, 0.6, 0.6) // de 160 a 240, y de 80 a 120
	k.Sitio = numeros{"x": 0.75, "y": 0.5, "ancho": 1}
	m := cobertura(t, foto, k)
	hasta(t, "movida", m, 300, 100, 255, 2)
	hasta(t, "movida, donde estaba", m, 200, 100, 0, 2)
	k.Sitio = numeros{"x": 0.5, "y": 0.5, "ancho": 0.5, "angulo": 90}
	m = cobertura(t, foto, k) // ahora 20 de ancho y 40 de alto
	hasta(t, "girada, a lo alto", m, 200, 117, 255, 2)
	hasta(t, "girada, a lo ancho", m, 214, 100, 0, 2)
	k.Invertida = true
	hasta(t, "del revés, a lo ancho", cobertura(t, foto, k), 214, 100, 255, 2)

	// En la foto recortada se mueve sobre la foto entera, y no sobre el recorte.
	k = caja("", 0.4, 0.4, 0.6, 0.6)
	k.Sitio = numeros{"x": 0.75, "y": 0.5, "ancho": 1}
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{{Tipo: domain.PasoRecorte, Params: numeros{"x": 0.5, "y": 0, "ancho": 0.5, "alto": 1}}}}
	m = Cobertura(lisa(200, 200, 0, 0, 0, 255), nil, r, &k, image.Pt(400, 200), nil)
	hasta(t, "con recorte", m, 100, 100, 255, 2)
	hasta(t, "con recorte, el borde", m, 50, 100, 0, 2)

	todo := domain.Mascara{Tipo: domain.MascaraCompuesta, Sitio: numeros{"x": 0.5, "y": 0.5, "ancho": 0.5}}
	hasta(t, "todo, encogido", cobertura(t, foto, todo), 20, 100, 0, 2)
}

// VISTO EN ROJO (2026-12-28): con los canales de RGB, todos salvo el rojo.
func TestLosCanales(t *testing.T) {
	t.Parallel()
	foto := image.NewNRGBA(image.Rect(0, 0, 40, 40))
	for i := range 1600 {
		foto.SetNRGBA(i%40, i/40, color.NRGBA{R: 200, G: 100, B: 50, A: 128})
	}
	quiero := map[int]float64{
		0: 0.2126*200 + 0.7152*100 + 0.0722*50, 1: 200, 2: 100, 3: 50, domain.CanalOpacidad: 128,
		domain.CanalCMYK: 0, domain.CanalCMYK + 1: 127.5, domain.CanalCMYK + 2: 191.25, domain.CanalCMYK + 3: 55,
		domain.CanalLab: 0.5363 * 255, domain.CanalLab + 1: 128 + 36.3, domain.CanalLab + 2: 128 + 45.4,
	}
	for canal, v := range quiero {
		m := cobertura(t, foto, domain.Mascara{Tipo: domain.MascaraCanal, Params: numeros{"canal": float64(canal)}})
		if hay := float64(m.AlphaAt(20, 20).A); math.Abs(hay-v) > 2.5 {
			t.Errorf("canal %d: %v, y tocaba %.0f", canal, hay, v)
		}
	}
}

// VISTO EN ROJO (2026-12-28): midiendo todos los modelos en RGB, el azul oscuro no se parece al
// azul en tono, y el gris de la misma luz se parece menos de lo que toca.
func TestLaMuestraCogeLoQueSeParece(t *testing.T) {
	t.Parallel()
	colores := []color.NRGBA{{R: 60, G: 110, B: 220, A: 255}, {R: 20, G: 37, B: 74, A: 255}, {R: 109, G: 109, B: 109, A: 255}, {R: 160, G: 30, B: 20, A: 255}}
	foto := image.NewNRGBA(image.Rect(0, 0, 40, 10))
	for i := range 400 {
		foto.SetNRGBA(i%40, i/40, colores[i%40/10])
	}
	for modelo, coge := range [][4]bool{{true, false, false, false}, {true, true, false, false}, {true, false, false, false}, {true, false, true, false}, {true, false, false, false}} {
		m := cobertura(t, foto, domain.Mascara{Tipo: domain.MascaraMuestra, Params: numeros{
			"r": 60.0 / 255, "g": 110.0 / 255, "b": 220.0 / 255, "modelo": float64(modelo), "tolerancia": 0.08, "suavidad": 0.05,
		}})
		for i, si := range coge {
			if hay := m.AlphaAt(10*i+5, 5).A; (hay > 200) != si {
				t.Errorf("modelo %d, color %d: %d", modelo, i, hay)
			}
		}
	}
	m := cobertura(t, foto, domain.Mascara{Tipo: domain.MascaraMuestra, Params: numeros{"r": 0.5, "g": 0.5, "b": 0.5, "modelo": 1, "tolerancia": 0.1, "suavidad": 0}})
	if a, b := m.AlphaAt(25, 5).A, m.AlphaAt(5, 5).A; a < 250 || b != 0 {
		t.Errorf("el tono de un gris coge del gris %d y del azul %d", a, b)
	}
}

// VISTO EN ROJO (2026-12-28): pintando la capa oculta sale vacía, y sin `luz` brilla igual.
func TestLaSiluetaDeUnaCapa(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 120, 100, 100, 100, 255)
	p := cuadro(numeros{"r": 1, "g": 1, "b": 0})
	p.Oculto, p.Recorta = true, true
	k := domain.Mascara{Tipo: domain.MascaraSilueta, Params: numeros{"luz": 0}, Pasos: []domain.Paso{p}}
	m := cobertura(t, foto, k)
	hasta(t, "silueta, dentro", m, 100, 60, 255, 0)
	hasta(t, "silueta, fuera", m, 20, 60, 0, 0)
	k.Params["luz"] = 1
	hasta(t, "silueta con su luz", cobertura(t, foto, k), 100, 60, 0.9278*255, 2)
	// Sobre una copia reducida, la sombra de la capa mide lo que tiene que medir.
	p = conEfectos(numeros{"x": 0.4, "ancho": 0.2}, domain.Efecto{Tipo: domain.EfectoContorno, Params: numeros{"r": 1, "g": 1, "b": 1, "radio": 0.05, "alineacion": 0, "opacidad": 1}})
	k = domain.Mascara{Tipo: domain.MascaraSilueta, Params: numeros{"luz": 0}, Pasos: []domain.Paso{p}}
	m = cobertura(t, foto, k)
	hasta(t, "con su contorno", m, 74, 60, 255, 2)
	hasta(t, "y hasta ahí", m, 66, 60, 0, 2)
}

// VISTO EN ROJO (2026-12-28): sin `otra`, afinar y difuminar no cambian nada; sin su máscara,
// lo cambian todo.
func TestAfinarYDifuminarSoloDondeSePinta(t *testing.T) {
	t.Parallel()
	foto := lisa(1000, 1000, 100, 100, 100, 255)
	k := domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{
		caja("", 0, 0, 0.5, 1), con(caja(domain.OpDifuminar, 0, 0, 1, 0.5), numeros{"alcance": 1}),
	}}
	m := cobertura(t, foto, k)
	if a := m.AlphaAt(530, 250).A; a < 40 || a > 110 {
		t.Errorf("difuminado, donde se pinta coge %d", a)
	}
	hasta(t, "difuminado, donde no", m, 530, 750, 0, 0)
	aMedias := float64(m.AlphaAt(530, 250).A) / 2
	k.Partes[1].Params["densidad"] = 0.5
	hasta(t, "difuminado a medias", cobertura(t, foto, k), 530, 750, aMedias, 3)

	// Un cuadrado claro, y la máscara diez píxeles corrida: afinar la pega.
	for y := 300; y < 700; y++ {
		for x := 300; x < 700; x++ {
			foto.SetNRGBA(x, y, color.NRGBA{R: 250, G: 250, B: 250, A: 255})
		}
	}
	k = domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{
		caja("", 0.31, 0.3, 0.71, 0.7), con(caja(domain.OpAfinar, 0, 0, 1, 0.5), numeros{"alcance": 0.6}),
	}}
	m = cobertura(t, foto, k)
	if a, b := m.AlphaAt(303, 400).A, m.AlphaAt(706, 400).A; a < 190 || b > 70 {
		t.Errorf("afinado, dentro del cuadrado %d y fuera %d", a, b)
	}
	hasta(t, "afinado, donde no se pinta", m, 303, 600, 0, 0)
	hasta(t, "afinado, donde no se pinta", m, 706, 600, 255, 0)
}

// Con muchas partes se hacen de una en una sobre el mismo plano, y sale lo mismo.
//
// VISTO EN ROJO (2026-12-28): partiendo siempre de nada, quitar primero da una máscara vacía.
func TestMuchasPartesCogenLoMismo(t *testing.T) {
	t.Parallel()
	foto := lisa(600, 400, 100, 100, 100, 255)
	partes := make([]domain.Mascara, 0, 9)
	partes = append(partes, con(caja(domain.OpRestar, 0, 0, 0.2, 1), numeros{"suavizado": 0.2}))
	for i := range 4 {
		x := 0.25 + 0.15*float64(i)
		partes = append(partes,
			con(caja(domain.OpXor, x, 0.2, x+0.1, 0.8), numeros{"crecer": 0.1, "refinado": 0.1}),
			con(caja(domain.OpDifuminar, x, 0.6, x+0.05, 0.9), numeros{"alcance": 0.3}))
	}
	k := domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: partes}
	if pesoDe(&k) <= maxPlanos {
		t.Fatal("estas caben a la vez")
	}
	junta := cobertura(t, foto, k)
	q := pintorDeFoto(sinParar, enMemoria(), nil, transformacionDe(600, 400, domain.RecetaVacia()), foto.Rect)
	var antes []func(*image.NRGBA)
	f := alfa(func(*rgb, int, int) float64 { return 1 })
	for i := range partes {
		f, antes = q.conParte(f, antes, &partes[i])
	}
	for _, prepara := range antes {
		prepara(foto)
	}
	peor := 0
	for i := range 600 * 400 {
		c := rgb{100.0 / 255, 100.0 / 255, 100.0 / 255}
		d := int(a8(f(&c, i%600, i/600))) - int(junta.Pix[i])
		peor = max(peor, d, -d)
	}
	if peor > 2 || slices.Max(junta.Pix) < 250 {
		t.Errorf("de una en una se separan %d", peor)
	}
}

// VISTO EN ROJO (2026-12-28): sin `quietos`, el relleno cambia los tres canales.
func TestUnaCapaTocaSoloSusCanales(t *testing.T) {
	t.Parallel()
	soloVerde := relleno(1, 1, 1)
	soloVerde.Params["canales"] = 2
	mirar(t, "solo el verde", pintada(t, soloVerde), 50, 50, [4]int{100, 255, 100, 255})
	g := grupo("", relleno(1, 1, 1))
	g.Params = numeros{"canales": 5}
	mirar(t, "un grupo, sin el verde", pintada(t, g), 50, 50, [4]int{255, 100, 255, 255})
	p := conEfectos(numeros{"canales": 1}, domain.Efecto{Tipo: domain.EfectoContorno, Params: numeros{"r": 1, "g": 1, "b": 1, "radio": 0.05, "alineacion": 0, "opacidad": 1}})
	m := pintada(t, p)
	mirar(t, "con su contorno", m, 45, 60, [4]int{255, 100, 100, 255})
	mirar(t, "y por dentro", m, 100, 60, [4]int{255, 100, 100, 255})
}

// dosTonos es un disco naranja, con su textura, delante de un fondo azulado con la suya.
func dosTonos(w, h int, cx, cy, r float64) *image.NRGBA {
	foto := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range w * h {
		x, y := i%w, i/w
		ruido := uint8(14 * (0.5 + 0.5*math.Sin(float64(x)*0.7)*math.Cos(float64(y)*0.45)))
		c := color.NRGBA{R: 90 + ruido, G: 120 + ruido, B: 150 + ruido, A: 255}
		if math.Hypot(float64(x)-cx, float64(y)-cy) < r {
			c = color.NRGBA{R: 205 + ruido, G: 120 + ruido, B: 40 + ruido, A: 255}
		}
		foto.SetNRGBA(x, y, c)
	}
	return foto
}

// aciertos es la intersección entre la unión de lo que coge y el disco.
func aciertos(m *image.Alpha, cx, cy, r float64) float64 {
	los2, alguno := 0.0, 0.0
	for i, a := range m.Pix {
		es, si := math.Hypot(float64(i%m.Stride)-cx, float64(i/m.Stride)-cy) < r, a >= 128
		if es && si {
			los2++
		}
		if es || si {
			alguno++
		}
	}
	return los2 / alguno
}

// VISTO EN ROJO (2026-12-28): sin volver a aprender los colores, la caja entera es el objeto; y sin
// lo que destaca, no hay sujeto.
func TestSujetoYObjeto(t *testing.T) {
	t.Parallel()
	foto := dosTonos(600, 400, 260, 210, 90)
	if a := aciertos(Sujeto(foto), 260, 210, 90); a < 0.95 {
		t.Errorf("del sujeto acierta %.2f", a)
	}
	if a := aciertos(Objeto(foto, image.Rect(120, 80, 420, 340)), 260, 210, 90); a < 0.95 {
		t.Errorf("del objeto acierta %.2f", a)
	}
	// Donde no hay nada que destaque, algo que rodear no es un fallo, pero no se cae.
	Sujeto(lisa(80, 60, 10, 10, 10, 255))
	Objeto(lisa(80, 60, 10, 10, 10, 255), image.Rect(70, 50, 300, 300))
	Objeto(lisa(1, 1, 10, 10, 10, 255), image.Rectangle{})
}

// Lo que se coge por su color no cambia al cambiárselo la capa de debajo.
//
// VISTO EN ROJO (2026-12-28): sin mirar la original, a la segunda ya no le parece rojo.
func TestLaMascaraQueMiraLaFotoOriginal(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 120, 200, 0, 0, 255)
	rojos := domain.Mascara{Tipo: domain.MascaraMuestra, Params: numeros{
		"r": 200.0 / 255, "g": 0, "b": 0, "modelo": 0, "tolerancia": 0.1, "suavidad": 0, "original": 1,
	}}
	verde, azul := relleno(0, 1, 0), relleno(0, 0, 1)
	azul.Mascara = &rojos
	mirar(t, "original", pintadaEn(t, foto, verde, azul), 100, 60, [4]int{0, 0, 255, 255})
	var a Avance
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{verde, azul}}
	mirar(t, "original, en el editor", NRGBA(a.Capas(foto, r, foto.Rect.Size())), 100, 60, [4]int{0, 0, 255, 255})
	// Dentro de otra también, y si es de la silueta de una capa.
	junta := domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{rojos}}
	azul.Mascara = &junta
	mirar(t, "original, por partes", pintadaEn(t, foto, verde, azul), 100, 60, [4]int{0, 0, 255, 255})
	suya := cuadro(nil)
	suya.Mascara = &rojos
	azul.Mascara = &domain.Mascara{Tipo: domain.MascaraSilueta, Params: numeros{"luz": 0}, Pasos: []domain.Paso{suya}}
	mirar(t, "original, en una silueta", pintadaEn(t, foto, verde, azul), 100, 60, [4]int{0, 0, 255, 255})
	delete(rojos.Params, "original")
	azul.Mascara = &rojos
	mirar(t, "lo de debajo", pintadaEn(t, foto, verde, azul), 100, 60, [4]int{0, 255, 0, 255})
}
