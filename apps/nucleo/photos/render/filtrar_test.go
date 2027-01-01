// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"encoding/json"
	"image"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// lasNuevas son las capas tal como las estrenan los editores, por su tipo.
func lasNuevas(t *testing.T) map[string]domain.Paso {
	t.Helper()
	crudo, err := os.ReadFile("../../../fyne/apps/photos/catalogo.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalogo struct{ Nuevas map[string]domain.Paso }
	if err := json.Unmarshal(crudo, &catalogo); err != nil {
		t.Fatal(err)
	}
	return catalogo.Nuevas
}

func alAzar(w, h int, semilla uint64) *image.NRGBA {
	r := rand.New(rand.NewPCG(semilla, 1)) //nolint:gosec // una foto de prueba
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for o := range m.Pix {
		m.Pix[o] = uint8(r.UintN(256)) //nolint:gosec // cabe
		if o%4 == 3 {
			m.Pix[o] = 255
		}
	}
	return m
}

func pintorDe(t *testing.T, m *image.NRGBA) *pintor {
	t.Helper()
	w, h := m.Rect.Dx(), m.Rect.Dy()
	return &pintor{parar: t.Context().Err, lienzos: enMemoria(), t: transformacionDe(w, h, domain.Receta{}), w: w, h: h}
}

// VISTO EN ROJO (2026-12-28): sin `domain.PasoCampo` en hayQueMiren, el desenfoque de una capa
// recortada a una forma pequeña se calculaba sobre el trozo, como si fuera la foto entera.
func TestLosQueMiranAlrededorPidenLaImagenEntera(t *testing.T) {
	t.Parallel()
	q := pintorDe(t, lisa(40, 30, 0, 0, 0, 255))
	for tipo, p := range lasNuevas(t) {
		if tipo == domain.PasoLUT || tipo == domain.PasoTexto || tipo == domain.PasoGrupo {
			continue
		}
		if q.capaDe(p).alrededor != nil && !hayQueMiren([]domain.Paso{p}) {
			t.Errorf("%s mira alrededor y se le da un trozo", tipo)
		}
	}
}

// TestLaCopiaReducidaSaleComoLaGrande: el radio de un filtro es una fracción de la foto, y no
// unos píxeles. Se compara cada capa sobre la foto entera, reducida después, con la misma capa
// sobre la foto reducida, que es lo que enseña el editor.
//
// VISTO EN ROJO (2026-12-28): con el radio de la mediana en píxeles fijos.
func TestLaCopiaReducidaSaleComoLaGrande(t *testing.T) {
	t.Parallel()
	const veces, w, h = 4, 160, 120
	grande := image.NewNRGBA(image.Rect(0, 0, veces*w, veces*h))
	for y := range veces * h {
		for x := range veces * w {
			u, v := float64(x)/(veces*w), float64(y)/(veces*h)
			c := rgb{0.5 + 0.4*math.Sin(7*u+3*v), 0.5 + 0.4*math.Cos(6*v-2*u), 0.3 + 0.5*u*v}
			if math.Hypot(u-0.6, v-0.4) < 0.15 {
				c = rgb{0.9, 0.2, 0.15}
			}
			o := grande.PixOffset(x, y)
			grande.Pix[o], grande.Pix[o+1], grande.Pix[o+2], grande.Pix[o+3] = a8(c[0]), a8(c[1]), a8(c[2]), 255
		}
	}
	reducir := func(m *image.NRGBA) *image.NRGBA {
		c := image.NewNRGBA(image.Rect(0, 0, w, h))
		for o := range c.Pix {
			x, y, s := veces*(o/4%w), veces*(o/4/w), 0
			for i := range veces * veces {
				s += int(m.Pix[m.PixOffset(x+i%veces, y+i/veces)+o%4])
			}
			c.Pix[o] = uint8(s / (veces * veces)) //nolint:gosec // una media de bytes
		}
		return c
	}
	chica := reducir(grande)
	// Los que cuentan píxeles a propósito, y uno con una trama que en la copia no cabe.
	dePixeles := []string{domain.PasoGrano, domain.PasoDifundir, domain.PasoDesentrelazar, domain.PasoTramado, domain.PasoSemitono}
	for tipo, p := range lasNuevas(t) {
		if slices.Contains(dePixeles, tipo) || tipo == domain.PasoTexto || tipo == domain.PasoLUT {
			continue
		}
		if radio, hay := p.Params["radio"]; hay { // con los de estreno, algunos no llegan a un píxel de la copia
			p.Params["radio"] = max(radio, 0.02)
		}
		r := domain.Receta{Version: 1, Pasos: []domain.Paso{p}}
		quiero := reducir(NRGBA(Capas(grande, r, grande.Rect.Size())))
		hay := NRGBA(Capas(chica, r, grande.Rect.Size()))
		suma := 0.0
		for i := range hay.Pix {
			suma += math.Abs(float64(hay.Pix[i]) - float64(quiero.Pix[i]))
		}
		if media := suma / float64(len(hay.Pix)); media > 2 {
			t.Errorf("%s: la previa se separa %.1f niveles de media de lo que se exporta", tipo, media)
		}
	}
}

// deFuerza cuenta un filtro de vecindad como se define, sin ningún atajo.
func deFuerza(m *image.NRGBA, r int, dentro func(dx, dy int) bool, de func(v []uint8) uint8) *image.NRGBA {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	out := image.NewNRGBA(m.Rect)
	for o := range out.Pix {
		x, y := o/4%w, o/4/w
		var v []uint8
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dentro(dx, dy) {
					v = append(v, m.Pix[m.PixOffset(min(w-1, max(0, x+dx)), min(h-1, max(0, y+dy)))+o%4])
				}
			}
		}
		out.Pix[o] = de(v)
	}
	return out
}

func iguales(t *testing.T, que string, hay, quiero *image.NRGBA, margen int) {
	t.Helper()
	malos := 0
	for y := range hay.Rect.Dy() {
		for x := range hay.Rect.Dx() {
			if a, b := colorEn(hay, x, y), colorEn(quiero, x, y); !parecidos(a, b, margen) {
				malos++
				if malos == 1 {
					t.Errorf("%s: en %d,%d hay %v y tocaba %v", que, x, y, a, b)
				}
			}
		}
	}
	if malos > 1 {
		t.Errorf("%s: y otros %d", que, malos-1)
	}
}

// VISTO EN ROJO (2026-12-28): sin rehacer en medianaDeFranja el trozo que se ha quedado atrás,
// y con el tramo de extremoDeLinea en 2r.
func TestLosRapidosDanLoQueLosDeLibro(t *testing.T) {
	t.Parallel()
	todo := func(int, int) bool { return true }
	for _, medida := range []image.Point{{37, 90}, {5, 7}, {1, 20}} {
		m := alAzar(medida.X, medida.Y, 1)
		q := pintorDe(t, m)
		for _, r := range []int{1, 2, 6} {
			iguales(t, "mediana", q.mediana(m, r), deFuerza(m, r, todo, func(v []uint8) uint8 {
				slices.Sort(v)
				return v[len(v)/2]
			}), 0)
			iguales(t, "máximo", q.extremo(m, r, true, false), deFuerza(m, r, todo, slices.Max[[]uint8]), 0)
			iguales(t, "mínimo", q.extremo(m, r, false, false), deFuerza(m, r, todo, slices.Min[[]uint8]), 0)
			iguales(t, "caja", q.enCaja(m, float64(r)), deFuerza(m, r, todo, func(v []uint8) uint8 {
				s := 0.0
				for _, x := range v {
					s += float64(x)
				}
				return uint8(s/float64(len(v)) + 0.5)
			}), 1) // las filas se redondean antes de sumar las columnas
		}
	}
}

func TestElMaximoRedondoEsUnOctogono(t *testing.T) {
	t.Parallel()
	m := lisa(41, 41, 0, 0, 0, 255)
	m.Pix[m.PixOffset(20, 20)] = 255
	const r = 10
	hay := pintorDe(t, m).extremo(m, r, true, true)
	for y := range 41 {
		for x := range 41 {
			dx, dy := math.Abs(float64(x-20)), math.Abs(float64(y-20))
			lejos := max(dx, dy, (dx+dy)/math.Sqrt2)
			rojo := colorEn(hay, x, y)[0] == 255
			if (lejos < r-1 && !rojo) || (lejos > r+1 && rojo) {
				t.Fatalf("en %d,%d: %v", x-20, y-20, rojo)
			}
		}
	}
}

func TestAlisarNoCruzaLosBordes(t *testing.T) {
	t.Parallel()
	m := alAzar(120, 80, 2)
	for o := 0; o < len(m.Pix); o += 4 {
		base := 60
		if o/4%120 >= 60 {
			base = 180
		}
		v := uint8(base + int(m.Pix[o])/12) //nolint:gosec // de 60 a 201
		m.Pix[o], m.Pix[o+1], m.Pix[o+2] = v, v, v
	}
	dispersion := func(m *image.NRGBA, x0, x1 int) (media, s float64) {
		n := 0.0
		for y := range 80 {
			for x := x0; x < x1; x++ {
				v := float64(colorEn(m, x, y)[0])
				media, s, n = media+v, s+v*v, n+1
			}
		}
		media /= n
		return media, math.Sqrt(s/n - media*media)
	}
	_, antes := dispersion(m, 40, 60)
	hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoBilateral, Params: numeros{"radio": 0.1, "tolerancia": 0.3}})
	izquierda, queda := dispersion(hay, 40, 60)
	derecha, _ := dispersion(hay, 60, 80)
	if queda > antes/3 {
		t.Errorf("había %.1f de ruido y quedan %.1f", antes, queda)
	}
	if derecha-izquierda < 110 {
		t.Errorf("el borde de 120 niveles se ha quedado en %.0f", derecha-izquierda)
	}
}

// sinRuidoEnElAzul deja [fotoDePrueba] sin lo que cambia de un píxel a otro.
func sinRuidoEnElAzul(m *image.NRGBA) {
	for o := 0; o < len(m.Pix); o += 4 {
		m.Pix[o+2] = 90
	}
}

func TestElPolvoSeVaYLoDemasSeQueda(t *testing.T) {
	t.Parallel()
	m := fotoDePrueba(200, 120)
	sinRuidoEnElAzul(m)
	limpia := copia(m)
	for _, p := range []image.Point{{150, 20}, {30, 100}} {
		copy(m.Pix[m.PixOffset(p.X, p.Y):], []uint8{255, 255, 255, 255, 255, 255, 255, 255})
	}
	hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoPolvo, Params: numeros{"radio": 0.01, "tolerancia": 0.1}})
	for _, p := range []image.Point{{150, 20}, {151, 20}, {30, 100}, {31, 100}} {
		mirar(t, "la mota", hay, p.X, p.Y, colorEn(limpia, p.X, p.Y))
	}
	otros := 0
	for o := range len(hay.Pix) / 4 {
		if !parecidos(colorEn(hay, o%200, o/200), colorEn(limpia, o%200, o/200), 12) {
			otros++
		}
	}
	if otros > 40 { // las puntas del dibujo, que son finas como una mota
		t.Errorf("y cambia otros %d píxeles", otros)
	}
	if quieta := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoPolvo, Params: numeros{"radio": 0.01, "tolerancia": 1}}); colorEn(quieta, 150, 20) != [4]int{255, 255, 255, 255} {
		t.Error("quita lo que no pasa de la tolerancia")
	}
}

func TestElDesenfoqueVaPorZonas(t *testing.T) {
	t.Parallel()
	m := fotoDePrueba(720, 480)
	sinRuidoEnElAzul(m)
	desenfocada := func(radio float64) *image.NRGBA {
		return pintadaEn(t, m, domain.Paso{Tipo: domain.PasoDesenfoque, Params: numeros{"radio": radio}})
	}
	campana := desenfocada(0.05)
	hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoProfundidad, Params: numeros{
		"modo": 1, "radio": 0.05, "x": 0.5, "y": 0.5, "ancho": 0.1, "alto": 0.1, "angulo": 0, "difuminado": 0.2,
	}})
	for x := range 720 {
		for _, y := range []int{210, 240, 270} {
			mirar(t, "dentro de la franja", hay, x, y, colorEn(m, x, y))
		}
		for _, y := range []int{0, 30, 450} {
			mirar(t, "lejos de ella", hay, x, y, colorEn(campana, x, y))
		}
	}
	iguales(t, "un solo punto es el desenfoque de siempre",
		pintadaEn(t, m, domain.Paso{Tipo: domain.PasoCampo, Puntos: []float64{0.2, 0.2, 0.05}}), campana, 4)
	dos := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoCampo, Puntos: []float64{0.1, 0.5, 0, 0.9, 0.5, 0.05}})
	mirar(t, "donde se pidió nítido", dos, 72, 240, colorEn(m, 72, 240))
	mirar(t, "donde se pidió desenfocado", dos, 648, 240, colorEn(campana, 648, 240))
}

func TestLosQueMuevenLosPixeles(t *testing.T) {
	t.Parallel()
	m := fotoDePrueba(120, 80)
	sinRuidoEnElAzul(m)
	con := func(tipo string, v numeros, texto string) *image.NRGBA {
		return pintadaEn(t, m, domain.Paso{Tipo: tipo, Params: v, Texto: texto})
	}
	quieto := numeros{"dx": 0, "dy": 0, "escala": 1, "escalay": 1, "angulo": 0, "fuera": 0}
	otro := func(mas numeros) numeros {
		p := numeros{}
		for _, de := range []numeros{quieto, mas} {
			for n, v := range de {
				p[n] = v
			}
		}
		return p
	}
	iguales(t, "sin moverla", con(domain.PasoAfin, quieto, ""), m, 0)
	// Un cuarto de su ancho a la derecha, y lo que entra por la izquierda, según `fuera`.
	for fuera, entra := range [][4]int{colorEn(m, 0, 40), colorEn(m, 90, 40), colorEn(m, 29, 40)} {
		hay := con(domain.PasoAfin, otro(numeros{"dx": 0.25, "fuera": float64(fuera)}), "")
		mirar(t, "lo que se ha movido", hay, 100, 40, colorEn(m, 70, 40))
		mirar(t, "lo que entra", hay, 0, 40, entra)
	}
	media := con(domain.PasoAfin, otro(numeros{"escala": 0.5, "escalay": 0.5, "angulo": 90, "fuera": 3}), "")
	if a, b := colorEn(media, 60, 40), colorEn(m, 60, 40); !parecidos(a, b, 8) {
		t.Errorf("el centro se mueve: %v y era %v", a, b)
	}
	if colorEn(media, 60, 15)[3] == 0 || colorEn(media, 25, 40)[3] != 0 {
		t.Error("girada y a la mitad ocupa lo que mide de ancho a lo alto, y al revés")
	}

	inclinada := con(domain.PasoCizalla, numeros{"horizontal": 0.5, "vertical": 0, "fuera": 0}, "")
	mirar(t, "arriba, un cuarto a la derecha", inclinada, 90, 0, colorEn(m, 60, 0))
	mirar(t, "en medio, donde estaba", inclinada, 60, 40, colorEn(m, 60, 40))
	recta := domain.Paso{Tipo: domain.PasoCizalla, Params: numeros{"horizontal": 0.5, "vertical": 0, "fuera": 0}, Puntos: []float64{0, 0.5, 1, 0.5}}
	iguales(t, "una curva plana en medio no inclina", pintadaEn(t, m, recta), m, 1)

	calida := lisa(120, 80, 0, 0, 0, 255)
	for o := 0; o < len(calida.Pix); o += 4 {
		calida.Pix[o] = uint8(o / 4 / 120 * 3) //nolint:gosec // hasta 237
	}
	rueda := pintadaEn(t, calida, domain.Paso{Tipo: domain.PasoPolar, Params: numeros{"modo": 0}})
	if a, b := colorEn(rueda, 60, 40)[0], colorEn(rueda, 60, 1)[0]; a > 12 || b < 220 {
		t.Errorf("lo de arriba tenía que ir al centro (%d) y lo de abajo al borde (%d)", a, b)
	}
	vuelta := pintadaEn(t, rueda, domain.Paso{Tipo: domain.PasoPolar, Params: numeros{"modo": 1}})
	for y := 8; y < 76; y++ {
		if d := colorEn(vuelta, 30, y)[0] - colorEn(calida, 30, y)[0]; d < -8 || d > 8 {
			t.Fatalf("de ida y vuelta, la fila %d cambia %d", y, d)
		}
	}

	seis := con(domain.PasoEspejos, numeros{"numero": 6, "x": 0.5, "y": 0.5, "angulo": 0, "giro": 20}, "")
	for i := range 6 {
		sen, cos := math.Sincos(float64(i)*math.Pi/3 + 0.2)
		a, b := colorEn(seis, 60+int(math.Round(20*cos)), 40+int(math.Round(20*sen))), colorEn(seis, 60+int(math.Round(20*math.Cos(0.2))), 40+int(math.Round(20*math.Sin(0.2))))
		if !parecidos([4]int{a[0], a[1]}, [4]int{b[0], b[1]}, 25) {
			t.Errorf("el gajo %d no es como el primero: %v y %v", i, a, b)
		}
	}

	gris := lisa(120, 80, 128, 128, 128, 255)
	copy(gris.Pix[gris.PixOffset(50, 40):], []uint8{255, 255, 255, 255})
	empujada := pintadaEn(t, gris, domain.Paso{Tipo: domain.PasoDesplazar, Params: numeros{"modo": 0, "dx": 0.1, "dy": 0, "radio": 0, "fuera": 0}})
	mirar(t, "lo gris no se mueve, y lo blanco coge lo de su derecha", empujada, 50, 40, [4]int{128, 128, 128, 255})

	espejo := domain.Paso{Tipo: domain.PasoEspejo, Eje: "h"}
	ceros := numeros{"p1": 0, "p2": 0, "p3": 0, "fuera": 0}
	iguales(t, "x = 1 - x", con(domain.PasoEcuaciones, ceros, "x = 1 - x"), pintadaEn(t, m, espejo), 1)
	iguales(t, "en polares, media vuelta", con(domain.PasoEcuaciones, ceros, "t = t + pi"),
		pintadaEn(t, m, domain.Paso{Tipo: domain.PasoGiro, Params: numeros{"grados": 180}}), 1)
	iguales(t, "una que no se entiende no hace nada", con(domain.PasoEcuaciones, ceros, "x = "), m, 0)
	if lejos := colorEn(con(domain.PasoEcuaciones, ceros, "x = 1 / 0"), 5, 5); lejos[3] != 0 {
		t.Errorf("de un sitio que no existe sale %v", lejos)
	}
}

func TestElColorPorFormula(t *testing.T) {
	t.Parallel()
	m := fotoDePrueba(60, 40)
	ceros := numeros{"p1": 0.25, "p2": 0, "p3": 0}
	hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoProcedural, Params: ceros, Texto: "g = r\nb = p1"})
	c := colorEn(m, 40, 10)
	mirar(t, "el verde es el rojo", hay, 40, 10, [4]int{c[0], c[0], 64, 255})
	iguales(t, "mal escrita", pintadaEn(t, m, domain.Paso{Tipo: domain.PasoProcedural, Params: ceros, Texto: "g ="}), m, 0)
	nada := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoProcedural, Params: ceros, Texto: "r = sqrt(0 - 1)\ng = 9\nb = 0 - 9"})
	mirar(t, "lo que no es un número, o no cabe", nada, 5, 5, [4]int{0, 255, 0, 255})
}

func TestLosAjustesQueSoloMiranSuPixel(t *testing.T) {
	t.Parallel()
	uno := func(tipo string, v numeros, r, g, b uint8) [4]int {
		return colorEn(pintadaEn(t, lisa(8, 8, r, g, b, 255), domain.Paso{Tipo: tipo, Params: v}), 4, 4)
	}
	for _, c := range []struct {
		que     string
		tipo    string
		v       numeros
		r, g, b uint8
		quiero  [4]int
	}{
		{"brillo, los extremos se quedan", domain.PasoBrillo, numeros{"valor": 1}, 0, 64, 255, [4]int{0, 128, 255, 255}},
		{"recolorear, a gris", domain.PasoRecolorear, numeros{"tono": 0, "saturacion": 0, "luminosidad": 0}, 255, 255, 255, [4]int{255, 255, 255, 255}},
		{"recolorear, a rojo", domain.PasoRecolorear, numeros{"tono": 0, "saturacion": 1, "luminosidad": 0}, 128, 128, 128, [4]int{255, 1, 1, 255}},
		{"recolorear, a oscuras", domain.PasoRecolorear, numeros{"tono": 0, "saturacion": 1, "luminosidad": -1}, 128, 128, 128, [4]int{0, 0, 0, 255}},
		{"solarizar lo claro", domain.PasoSolarizar, numeros{"umbral": 0.5}, 200, 200, 150, [4]int{55, 55, 105, 255}},
		{"y no lo oscuro", domain.PasoSolarizar, numeros{"umbral": 0.5}, 100, 90, 80, [4]int{100, 90, 80, 255}},
		{"normales, lo plano sigue plano", domain.PasoNormales, numeros{"fuerza": 3, "angulo": 90, "invertirx": 1, "invertiry": 0}, 128, 128, 255, [4]int{128, 128, 255, 255}},
		{"normales, del otro lado", domain.PasoNormales, numeros{"fuerza": 1, "angulo": 0, "invertirx": 1, "invertiry": 0}, 218, 128, 218, [4]int{37, 128, 218, 255}},
		{"normales, un cuarto de vuelta", domain.PasoNormales, numeros{"fuerza": 1, "angulo": 90, "invertirx": 0, "invertiry": 0}, 218, 128, 218, [4]int{127, 218, 218, 255}},
		{"un byn con sus tintas", domain.PasoByN, numeros{"rojo": 0.3, "verde": 0.3, "azul": 0.3, "amarillo": 0.4}, 200, 200, 0, [4]int{200, 200, 200, 255}},
	} {
		if hay := uno(c.tipo, c.v, c.r, c.g, c.b); !parecidos(hay, c.quiero, 2) {
			t.Errorf("%s: %v y tocaba %v", c.que, hay, c.quiero)
		}
	}
}

func TestLasSombrasYLasLucesCadaUnaPorSuLado(t *testing.T) {
	t.Parallel()
	m := lisa(200, 100, 40, 40, 40, 255)
	for y := range 100 {
		for x := 100; x < 200; x++ {
			copy(m.Pix[m.PixOffset(x, y):], []uint8{225, 225, 225})
		}
	}
	con := func(sombras, luces float64) (a, b int) {
		hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoLucesYSombras, Params: numeros{
			"sombras": sombras, "rangosombras": 0.6, "luces": luces, "rangoluces": 0.6, "radio": 0.03,
		}})
		return colorEn(hay, 30, 50)[0], colorEn(hay, 170, 50)[0]
	}
	if a, b := con(1, 0); a < 80 || b != 225 {
		t.Errorf("al subir las sombras, 40 y 225 pasan a %d y %d", a, b)
	}
	if a, b := con(0, -1); a != 40 || b > 200 {
		t.Errorf("al bajar las luces, 40 y 225 pasan a %d y %d", a, b)
	}
}

func TestElPapelDeUnRecorteSeVa(t *testing.T) {
	t.Parallel()
	con := func(modo float64, r, g, b, a uint8) [4]int {
		return colorEn(pintadaEn(t, lisa(8, 8, r, g, b, a), domain.Paso{Tipo: domain.PasoTransparencia, Params: numeros{"modo": modo}}), 4, 4)
	}
	for _, c := range []struct {
		que         string
		hay, quiero [4]int
	}{
		{"lo blanco no se ve", con(0, 255, 255, 255, 255), [4]int{0, 0, 0, 0}},
		{"un rosa es un rojo a medias", con(0, 255, 128, 128, 255), [4]int{255, 0, 0, 127}},
		{"un rojo mezclado con blanco", con(1, 255, 128, 128, 128), [4]int{255, 2, 2, 128}},
		{"un rojo mezclado con negro", con(2, 128, 0, 0, 128), [4]int{255, 0, 0, 128}},
		{"y al revés", con(3, 255, 0, 0, 128), [4]int{128, 0, 0, 128}},
	} {
		if c.hay[3] == 0 {
			c.hay = [4]int{}
		}
		if !parecidos(c.hay, c.quiero, 3) {
			t.Errorf("%s: %v y tocaba %v", c.que, c.hay, c.quiero)
		}
	}
}

func TestVolverADibujar(t *testing.T) {
	t.Parallel()
	m := fotoDePrueba(160, 120)
	media := func(m *image.NRGBA) (s float64) {
		for o := 0; o < len(m.Pix); o += 4 {
			s += luminancia(float64(m.Pix[o]), float64(m.Pix[o+1]), float64(m.Pix[o+2]))
		}
		return s / float64(len(m.Pix)/4)
	}
	for modo, vale := range []func(c [4]int) bool{
		func(c [4]int) bool { return c[0] == c[1] && c[1] == c[2] && c[0]%255 == 0 },
		func(c [4]int) bool { return c[0]%51 == 0 && c[1]%51 == 0 && c[2]%51 == 0 },
	} {
		hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoTramado, Params: numeros{"modo": float64(modo), "tamanyo": 0}})
		for o := range len(hay.Pix) / 4 {
			if c := colorEn(hay, o%160, o/160); !vale(c) {
				t.Fatalf("tramado %d: sale %v", modo, c)
			}
		}
		if a, b := media(m), media(hay); math.Abs(a-b) > 3 {
			t.Errorf("tramado %d: de lejos era %.0f y es %.0f", modo, a, b)
		}
	}

	mosaico := func(grosor float64) *image.NRGBA {
		return pintadaEn(t, m, domain.Paso{Tipo: domain.PasoVoronoi, Params: numeros{"tamanyo": 0.1, "grosor": grosor, "r": 0, "g": 0, "b": 1}})
	}
	colores := map[[4]int]int{}
	liso := mosaico(0)
	for o := range len(liso.Pix) / 4 {
		colores[colorEn(liso, o%160, o/160)]++
	}
	if len(colores) < 50 || len(colores) > 140 { // 160×120 en celdas de 16
		t.Errorf("el mosaico tiene %d colores", len(colores))
	}
	azules := 0
	con := mosaico(0.02)
	for o := range len(con.Pix) / 4 {
		if colorEn(con, o%160, o/160) == [4]int{0, 0, 255, 255} {
			azules++
		}
	}
	if azules < 1500 || azules > 9000 {
		t.Errorf("las líneas tapan %d de 19200 píxeles", azules)
	}

	// De frente y sin relieve, una luz de lejos deja la foto como estaba.
	luz := numeros{"difusa": 1, "ambiente": 0, "ra": 1, "ga": 1, "ba": 1, "especular": 0, "brillo": 20, "rs": 1, "gs": 1, "bs": 1, "textura": 0}
	deFrente := []float64{2, 0.5, 0.5, 0.5, 0.5, 1, 30, 0.5, 1, 1, 1, 1}
	iguales(t, "luz de frente", pintadaEn(t, m, domain.Paso{Tipo: domain.PasoIluminacion, Params: luz, Puntos: deFrente}), m, 1)
	foco := slices.Clone(deFrente)
	foco[0], foco[6] = 0, 10
	hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoIluminacion, Params: luz, Puntos: foco})
	mirar(t, "donde apunta el foco", hay, 80, 60, colorEn(m, 80, 60))
	mirar(t, "fuera de él", hay, 2, 2, [4]int{0, 0, 0, 255})
	luz["textura"] = 3
	deLado := []float64{2, 0, 0.5, 1, 0.5, 0.3, 30, 0.5, 1, 1, 1, 1}
	gris := lisa(160, 120, 90, 90, 90, 255)
	for y := range 120 {
		for x := 80; x < 160; x++ {
			copy(gris.Pix[gris.PixOffset(x, y):], []uint8{160, 160, 160})
		}
	}
	escalon := pintadaEn(t, gris, domain.Paso{Tipo: domain.PasoIluminacion, Params: luz, Puntos: deLado})
	if borde, llano := colorEn(escalon, 80, 60)[0], colorEn(escalon, 120, 60)[0]; borde <= llano {
		t.Errorf("la cuesta que mira a la luz (%d) no brilla más que lo llano (%d)", borde, llano)
	}
}

// VISTO EN ROJO (2026-12-28): con el seno cambiado de signo, la trama se dobla en vez de irse.
func TestLaTramaSeVa(t *testing.T) {
	t.Parallel()
	const w, h = 256, 192
	limpia := lisa(w, h, 120, 120, 120, 255)
	for y := range h {
		for x := range w {
			limpia.Pix[limpia.PixOffset(x, y)] = uint8(60 + x/3) //nolint:gosec // hasta 145
		}
	}
	m := copia(limpia)
	const u, v = 40.0, 25.0 // ciclos en el lado largo
	for y := range h {
		for x := range w {
			onda := 30 * math.Sin(2*math.Pi*(u*float64(x)+v*float64(y))/w+0.7)
			o := m.PixOffset(x, y)
			for c := range 3 {
				m.Pix[o+c] = uint8(float64(m.Pix[o+c]) + onda + 0.5)
			}
		}
	}
	paso := domain.Paso{Tipo: domain.PasoFrecuencias, Params: numeros{"cantidad": 1}, Puntos: []float64{u, v, 6}}
	hay := pintadaEn(t, m, paso)
	for y := 30; y < h-30; y += 7 {
		for x := 30; x < w-30; x += 5 {
			if a, b := colorEn(hay, x, y), colorEn(limpia, x, y); !parecidos(a, b, 4) {
				t.Fatalf("en %d,%d queda %v y era %v", x, y, a, b)
			}
		}
	}
	paso.Puntos = nil
	iguales(t, "sin elegir ninguna", pintadaEn(t, m, paso), m, 0)
}

func TestLasLineasDeUnVideoSeRehacen(t *testing.T) {
	t.Parallel()
	m := lisa(20, 21, 100, 100, 100, 255)
	for y := 1; y < 21; y += 2 {
		for x := range 20 {
			copy(m.Pix[m.PixOffset(x, y):], []uint8{200, 200, 200})
		}
	}
	for modo, quiero := range []uint8{100, 200} {
		hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoDesentrelazar, Params: numeros{"modo": float64(modo)}})
		iguales(t, "desentrelazar", hay, lisa(20, 21, quiero, quiero, quiero, 255), 0)
	}
}

func TestLaMatrizDejaUnColorLisoComoEstaba(t *testing.T) {
	t.Parallel()
	nitida := []float64{0, -1, 0, -1, 5, -1, 0, -1, 0}
	paso := domain.Paso{Tipo: domain.PasoMatriz, Params: numeros{"tamanyo": 0, "constante": 0}, Puntos: nitida}
	iguales(t, "lisa", pintadaEn(t, lisa(20, 20, 90, 140, 30, 255), paso), lisa(20, 20, 90, 140, 30, 255), 0)
	// Al lado de lo transparente, tampoco: ahí debajo no hay color.
	media := lisa(20, 20, 90, 140, 30, 255)
	for y := range 20 {
		clear(media.Pix[media.PixOffset(0, y):media.PixOffset(10, y)])
	}
	iguales(t, "junto a un hueco", pintadaEn(t, media, paso), media, 0)
	paso.Puntos = []float64{0, 0, 0, 0, 0, 1, 0, 0, 0}
	m := fotoDePrueba(30, 20)
	mirar(t, "el de la derecha", pintadaEn(t, m, paso), 10, 10, colorEn(m, 11, 10))
}

func TestLasNubesNoDependenDeLaFoto(t *testing.T) {
	t.Parallel()
	nubes := func(semilla float64) domain.Paso {
		return domain.Paso{Tipo: domain.PasoNubes, Params: numeros{
			"tamanyo": 0.3, "octavas": 3, "persistencia": 0.5, "semilla": semilla, "r0": 0.2, "g0": 0, "b0": 0, "r1": 0.8, "g1": 0, "b1": 1,
		}}
	}
	a, b := pintada(t, nubes(1)), pintadaEn(t, fotoDePrueba(200, 120), nubes(1))
	iguales(t, "sobre otra foto", a, b, 0)
	minimo, maximo := 255, 0
	for o := range len(a.Pix) / 4 {
		c := colorEn(a, o%200, o/200)
		minimo, maximo = min(minimo, c[0]), max(maximo, c[0])
	}
	if minimo < 51 || maximo > 204 || maximo-minimo < 60 {
		t.Errorf("van de %d a %d", minimo, maximo)
	}
	if c := pintada(t, nubes(2)); colorEn(c, 50, 50) == colorEn(a, 50, 50) && colorEn(c, 150, 90) == colorEn(a, 150, 90) {
		t.Error("otra semilla da las mismas")
	}
}

func TestLoQueSeAnyadioALosDeAntes(t *testing.T) {
	t.Parallel()
	m := fotoDePrueba(120, 80)
	media := colorMedio(m)
	hay := pintadaEn(t, m, domain.Paso{Tipo: domain.PasoDesenfoque, Params: numeros{"radio": 0, "modo": 2}})
	iguales(t, "la media de toda la foto", hay, lisa(120, 80, a8(media[0]), a8(media[1]), a8(media[2]), 255), 0)

	raya := lisa(60, 60, 0, 0, 0, 255)
	for x := range 60 {
		copy(raya.Pix[raya.PixOffset(x, 30):], []uint8{255, 255, 255})
	}
	bordes := func(modo float64) int {
		return colorEn(pintadaEn(t, raya, domain.Paso{Tipo: domain.PasoBordes, Params: numeros{"radio": 0.017, "cantidad": 2, "modo": modo}}), 30, 29)[0]
	}
	if h, v := bordes(1), bordes(2); h < 200 || v != 0 {
		t.Errorf("de una raya horizontal, los horizontales dan %d y los verticales %d", h, v)
	}

	gris := lisa(200, 120, 128, 128, 128, 255)
	for _, modo := range []float64{0, 1, 2} {
		c := colorEn(pintadaEn(t, gris, domain.Paso{Tipo: domain.PasoGrano, Params: numeros{"valor": 1, "tamanyo": 8, "modo": modo, "encolor": 1}}), 50, 50)
		if c[0] == c[1] && c[1] == c[2] {
			t.Errorf("grano %.0f: en color sale gris, %v", modo, c)
		}
	}
	// Una trama tapa, de lejos, lo que oscurecía lo que había.
	for _, modo := range []float64{0, 1, 2} {
		p := domain.Paso{Tipo: domain.PasoSemitono, Params: numeros{"tamanyo": 0.05, "angulo": 0, "suavidad": 0, "modo": modo, "encolor": 0}}
		if v := colorMedio(pintadaEn(t, gris, p)); math.Abs(v[0]-0.5) > 0.06 {
			t.Errorf("semitono %.0f: un gris medio se queda en %.2f", modo, v[0])
		}
	}
	color := pintadaEn(t, lisa(200, 120, 230, 60, 60, 255), domain.Paso{Tipo: domain.PasoSemitono, Params: numeros{
		"tamanyo": 0.05, "angulo": 0, "suavidad": 0, "modo": 0, "encolor": 1,
	}})
	if v := colorMedio(color); v[0] < 0.75 || v[1] > 0.45 || v[2] > 0.45 {
		t.Errorf("un rojo impreso se ve %v", v)
	}

	// El ruido de color se va; el dibujo, no.
	sucia := lisa(200, 120, 100, 100, 100, 255)
	azar := alAzar(200, 120, 5)
	for o := range sucia.Pix {
		if o%4 != 3 {
			sucia.Pix[o] = uint8(80 + int(azar.Pix[o])/6 + 60*(o/4%200/100)) //nolint:gosec // hasta 182
		}
	}
	croma := func(m *image.NRGBA) (s float64) {
		for o := 0; o < len(m.Pix); o += 4 {
			s += math.Abs(float64(m.Pix[o]) - float64(m.Pix[o+2]))
		}
		return s / float64(len(m.Pix)/4)
	}
	limpia := pintadaEn(t, sucia, domain.Paso{Tipo: domain.PasoRuido, Params: numeros{"valor": 0, "color": 1}})
	if a, b := croma(sucia), croma(limpia); b > a/2 {
		t.Errorf("había %.1f de ruido de color y quedan %.1f", a, b)
	}
	if a, b := colorEn(limpia, 20, 60)[1], colorEn(limpia, 180, 60)[1]; b-a < 40 {
		t.Errorf("se ha comido el dibujo: %d y %d", a, b)
	}
}

// TestLosFiltrosConTransparencia: en un hueco no hay nada que filtrar, y de él no puede salir
// el color que tenga escondido debajo.
//
// VISTO EN ROJO (2026-12-28): sin pesar cada muestra por su opacidad, al difundir y al pasar a
// polares asomaba el rojo de debajo del hueco.
func TestLosFiltrosConTransparencia(t *testing.T) {
	t.Parallel()
	m := lisa(120, 80, 40, 90, 40, 255)
	for y := range 80 {
		for x := range 50 {
			copy(m.Pix[m.PixOffset(x, y):], []uint8{255, 0, 0, 0}) // rojo, pero no se ve
		}
	}
	quitanColor := []string{domain.PasoNubes, domain.PasoIluminacion}
	for tipo, p := range lasNuevas(t) {
		if !slices.Contains(soloDeGo, tipo) || slices.Contains(quitanColor, tipo) {
			continue
		}
		hay := pintadaEn(t, m, p)
		for o := range len(hay.Pix) / 4 {
			if c := colorEn(hay, o%120, o/120); c[3] > 8 && c[0] > c[1]+50 && tipo != domain.PasoRecolorear && tipo != domain.PasoProcedural {
				t.Errorf("%s: en %d,%d asoma %v", tipo, o%120, o/120, c)
				break
			}
		}
	}
}

var soloDeGo = []string{
	domain.PasoBrillo, domain.PasoLucesYSombras, domain.PasoMediana, domain.PasoBilateral, domain.PasoExtremo, domain.PasoPolvo,
	domain.PasoMatriz, domain.PasoDesentrelazar, domain.PasoDifundir, domain.PasoProfundidad, domain.PasoCampo, domain.PasoAfin,
	domain.PasoCizalla, domain.PasoPolar, domain.PasoEspejos, domain.PasoDesplazar, domain.PasoEcuaciones, domain.PasoVoronoi, domain.PasoTramado,
}
