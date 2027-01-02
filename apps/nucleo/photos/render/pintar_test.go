// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"image"
	"math"
	"slices"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Lo que tiene que hacer cada cosa de un pincel, mirado en la foto.
//
// VISTO EN ROJO (2026-12-29) cada una, rompiendo a mano lo que mira en puntas.go, formas.go,
// pintar.go y brocha.go.

var enRojo = numeros{"r": 1, "g": 0, "b": 0}

// dado es un trazo rojo y duro, de radio y puntos en fracciones de la foto.
func dado(radio float64, params numeros, puntos ...float64) domain.Trazo {
	t := domain.Trazo{Radio: radio, Dureza: 1, Puntos: puntos, Params: numeros{}}
	for _, de := range []numeros{enRojo, params} {
		for n, v := range de {
			t.Params[n] = v
		}
	}
	return t
}

func con1(t domain.Trazo) domain.Trazo { t.Punta = 1; return t }

func pintura1(trazos []domain.Trazo, puntas ...domain.Punta) domain.Paso {
	return domain.Paso{Tipo: domain.PasoPintura, Trazos: trazos, Puntas: puntas}
}

// tapado es cuánto se ha pintado de una foto en blanco, en cada sitio.
func tapado(t *testing.T, w, h int, trazo domain.Trazo, puntas ...domain.Punta) *image.NRGBA {
	t.Helper()
	return pintadaEn(t, lisa(w, h, 255, 255, 255, 255), pintura1([]domain.Trazo{trazo}, puntas...))
}

// falta es cuánto blanco le queda al verde: lo que NO se ha pintado de rojo.
func falta(m *image.NRGBA, x, y int) int { return int(m.Pix[m.PixOffset(x, y)+1]) }

func sumaDe(m *image.NRGBA) (n int) {
	for i := 1; i < len(m.Pix); i += 4 {
		n += 255 - int(m.Pix[i])
	}
	return n
}

func TestUnTrazoSinPuntaEsComoElDeSiempre(t *testing.T) {
	t.Parallel()
	// El de una máscara, sobre el mismo relleno, tapa lo mismo.
	trazo := dado(0.08, nil, 0.2, 0.3, 0.7, 0.6)
	trazo.Dureza = 0.4
	mascara := &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.08, Dureza: 0.4, Puntos: trazo.Puntos}}}
	foto := lisa(300, 200, 255, 255, 255, 255)
	iguales(t, "sin punta", pintadaEn(t, foto, pintura1([]domain.Trazo{trazo})),
		pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mascara: mascara}), 14)
	// Una zona es lo de dentro.
	zona := dado(0, nil, 0.25, 0.25, 0.75, 0.25, 0.75, 0.75, 0.25, 0.75)
	m := pintadaEn(t, foto, pintura1([]domain.Trazo{zona}))
	mirar(t, "dentro", m, 150, 100, [4]int{255, 0, 0, 255})
	mirar(t, "fuera", m, 50, 100, [4]int{255, 255, 255, 255})
}

func TestLoPintadoEsLoMismoEnGrande(t *testing.T) {
	t.Parallel()
	// Con el azar en todo: si dependiera del tamaño, las hojas caerían en otros sitios.
	punta := domain.Punta{
		Params: numeros{"separa": 0.6}, Dibujos: []domain.Dibujo{{Serie: "hoja"}, {Serie: "copo"}},
		Varia: []domain.Variacion{
			{Que: "x", Con: "azar", Cuanto: 0.6},
			{Que: "y", Con: "azar", Cuanto: 0.6},
			{Que: "angulo", Con: "azar", Cuanto: 1},
			{Que: "tamanyo", Con: "azar", Cuanto: 0.5},
			{Que: "tono", Con: "azar", Cuanto: 0.4},
			{Que: "dibujo", Con: "azar", Cuanto: 1},
		},
	}
	trazo := con1(dado(0.06, nil, 0.1, 0.5, 0.5, 0.3, 0.9, 0.7))
	pequenya, grande := tapado(t, 300, 200, trazo, punta), tapado(t, 1200, 800, trazo, punta)
	if d := diferencia(pequenya, reducidaCuatro(grande), pequenya.Rect); d > 6 {
		t.Errorf("la previa y la entera se separan %.1f", d)
	}
	if sumaDe(pequenya) < 200_000 {
		t.Error("no ha pintado nada")
	}

	// Y lo que mezcla, que se hace en pequeño.
	azul := dado(0.08, numeros{"r": 0, "b": 1}, 0.5, 0.1, 0.5, 0.9)
	brocha := dado(0.12, numeros{"g": 1, "brocha": 1, "arrastra": 0.8, "ryb": 1}, 0.1, 0.5, 0.9, 0.5)
	mezclado := func(w, h int) *image.NRGBA {
		return pintadaEn(t, lisa(w, h, 255, 255, 255, 255), pintura1([]domain.Trazo{azul, brocha}))
	}
	if pequenya, grande = mezclado(500, 300), mezclado(2000, 1200); diferencia(pequenya, reducidaCuatro(grande), pequenya.Rect) > 0.35 {
		t.Errorf("mezclando se separan %.2f", diferencia(pequenya, reducidaCuatro(grande), pequenya.Rect))
	}
}

// La brocha gorda pinta en su plano, pequeño, y cae en el mismo sitio.
func TestLoMezcladoCaeDondeSePasa(t *testing.T) {
	t.Parallel()
	m := tapado(t, 1000, 1000, dado(0.25, numeros{"brocha": 1, "arrastra": 1}, 0.4, 0.5, 0.6, 0.5))
	for y := range 500 {
		if a, b := falta(m, 500, y), falta(m, 500, 999-y); max(a-b, b-a) > 8 || (y < 245 && a < 255) || (y > 255 && a > 0) {
			t.Fatalf("a %d del borde de arriba falta %d, y del de abajo, %d", y, a, b)
		}
		if a, b := falta(m, y, 500), falta(m, 999-y, 500); max(a-b, b-a) > 8 {
			t.Fatalf("a %d del borde izquierdo falta %d, y del derecho, %d", y, a, b)
		}
	}
}

// reducidaCuatro es una foto a la cuarta parte.
func reducidaCuatro(m *image.NRGBA) *image.NRGBA {
	junta := image.NewNRGBA(image.Rect(0, 0, m.Rect.Dx()/4, m.Rect.Dy()/4))
	for i := range junta.Pix {
		x, y, n := i/4%junta.Rect.Dx(), i/junta.Stride, 0
		for k := range 16 {
			n += int(m.Pix[m.PixOffset(4*x+k%4, 4*y+k/4)+i%4])
		}
		junta.Pix[i] = uint8((n + 8) / 16) //nolint:gosec // de 0 a 255
	}
	return junta
}

func TestLaPintura(t *testing.T) {
	t.Parallel()
	blanca := lisa(200, 200, 255, 255, 255, 255)
	recta := func(params numeros) domain.Trazo { return con1(dado(0.05, params, 0.1, 0.5, 0.9, 0.5)) }

	// Cruzarse a sí mismo no pasa de la opacidad que se pidió; dos trazos, sí.
	cruz := dado(0.05, numeros{"opacidad": 0.5}, 0.1, 0.5, 0.9, 0.5, 0.5, 0.1, 0.5, 0.9)
	m := pintadaEn(t, blanca, pintura1([]domain.Trazo{cruz}))
	mirar(t, "en el cruce", m, 100, 100, [4]int{255, 127, 127, 255})
	m = pintadaEn(t, blanca, pintura1([]domain.Trazo{cruz, cruz}))
	mirar(t, "dos veces", m, 100, 100, [4]int{255, 64, 64, 255})

	// El flujo se va juntando, hasta donde diga lo que acumula.
	poco := tapado(t, 200, 200, recta(nil), domain.Punta{Params: numeros{"flujo": 0.05, "separa": 0.25}})
	mucho := tapado(t, 200, 200, recta(nil), domain.Punta{Params: numeros{"flujo": 0.9, "separa": 0.25, "acumula": 0.5}})
	if a, b := falta(poco, 100, 100), falta(mucho, 100, 100); a < 190 || a > 220 || b < 126 || b > 129 {
		t.Errorf("con poco flujo falta %d, y con tope, %d", a, b)
	}

	// Separados, quedan huecos; el pincel cuadrado llena sus esquinas.
	suelto := tapado(t, 200, 200, recta(nil), domain.Punta{Params: numeros{"separa": 2}})
	if a, b := falta(suelto, 20, 100), falta(suelto, 30, 100); a != 0 || b != 255 {
		t.Errorf("en un toque falta %d y entre dos %d", a, b)
	}
	punto := con1(dado(0.1, nil, 0.5, 0.5))
	if a, b := falta(tapado(t, 200, 200, punto, domain.Punta{Params: numeros{"cuadrada": 1}}), 116, 116), falta(tapado(t, 200, 200, punto, domain.Punta{}), 116, 116); a != 0 || b != 255 {
		t.Errorf("la esquina del cuadrado %d, y la del círculo %d", a, b)
	}
	// Aplastado y girado: largo de arriba abajo.
	oval := tapado(t, 200, 200, punto, domain.Punta{Params: numeros{"redondez": 0.2, "angulo": 90}})
	if a, b := falta(oval, 100, 115), falta(oval, 115, 100); a != 0 || b != 255 {
		t.Errorf("el óvalo: abajo %d, a la derecha %d", a, b)
	}
	// De píxeles: nada a medias.
	pixeles := tapado(t, 200, 200, con1(dado(0.043, nil, 0.1, 0.2, 0.9, 0.61)), domain.Punta{Params: numeros{"pixel": 1}})
	for i := 1; i < len(pixeles.Pix); i += 4 {
		if v := pixeles.Pix[i]; v != 0 && v != 255 {
			t.Fatalf("un píxel a medias: %d", v)
		}
	}
}

func TestLaPuntaSigueALaMano(t *testing.T) {
	t.Parallel()
	va := con1(dado(0.05, nil, 0.1, 0.5, 0.9, 0.5))
	va.Canales = map[string][]byte{domain.CanalPresion: {0, 255}, domain.CanalVelocidad: {0, 255}}
	ancho := func(m *image.NRGBA, x int) (n int) {
		for y := range m.Rect.Dy() {
			if falta(m, x, y) < 128 {
				n++
			}
		}
		return n
	}
	con := func(v ...domain.Variacion) *image.NRGBA { return tapado(t, 400, 400, va, domain.Punta{Varia: v}) }
	m := con(domain.Variacion{Que: "tamanyo", Con: "presion", Cuanto: 1})
	if a, b := ancho(m, 120), ancho(m, 340); a < 8 || a > 14 || b < 34 || b > 40 {
		t.Errorf("apretando poco mide %d, y mucho, %d", a, b)
	}
	// Con una curva plana no cambia, y a la mitad, la mitad.
	m = con(domain.Variacion{Que: "tamanyo", Con: "presion", Cuanto: 1, Curva: []float64{0, 1, 1, 1}})
	if a, b := ancho(m, 60), ancho(m, 340); a != b {
		t.Errorf("con la curva plana mide %d y %d", a, b)
	}
	// Al revés que la velocidad, cuanto más deprisa más fino.
	m = con(domain.Variacion{Que: "tamanyo", Con: "lentitud", Cuanto: 1})
	if a, b := ancho(m, 60), ancho(m, 340); a < 2*b {
		t.Errorf("despacio mide %d, y deprisa, %d", a, b)
	}
	// Insistir sin apretar no quita lo que se puso apretando.
	vuelta := con1(dado(0.05, nil, 0.1, 0.5, 0.9, 0.5, 0.1, 0.5))
	vuelta.Canales = map[string][]byte{domain.CanalPresion: {255, 150, 150}}
	m = tapado(t, 400, 400, vuelta, domain.Punta{Params: numeros{"flujo": 0.9}, Varia: []domain.Variacion{{Que: "acumula", Con: "presion", Cuanto: 1}}})
	if a := falta(m, 80, 200); a > 60 {
		t.Errorf("al volver sin apretar falta %d", a)
	}
	// Sin presión, como si se apretara del todo.
	va.Canales = nil
	m = con(domain.Variacion{Que: "tamanyo", Con: "presion", Cuanto: 1})
	if a := ancho(m, 200); a < 38 {
		t.Errorf("con el ratón mide %d", a)
	}
	// Mirando hacia donde va: bajando, una raya de través queda acostada.
	raya := domain.Punta{Params: numeros{"redondez": 0.1, "angulo": 90}, Varia: []domain.Variacion{{Que: "angulo", Con: "direccion", Cuanto: 1}}}
	baja := tapado(t, 400, 400, con1(dado(0.1, nil, 0.5, 0.3, 0.5, 0.7)), raya)
	if a := falta(baja, 230, 200); a != 0 {
		t.Errorf("de través falta %d", a)
	}
}

func TestLaPinturaSeRepiteAlrededorDeUnPunto(t *testing.T) {
	t.Parallel()
	gesto := func(params numeros) *image.NRGBA {
		return tapado(t, 201, 201, dado(0.02, params, 0.6, 0.45, 0.8, 0.3))
	}
	igual := func(que string, m *image.NRGBA, x, y int, si bool) {
		t.Helper()
		if (falta(m, x, y) < 40) != si {
			t.Errorf("%s: en %d,%d falta %d", que, x, y, falta(m, x, y))
		}
	}
	// Con un eje y espejo, la mitad izquierda es la derecha.
	m := gesto(numeros{"simetria": 1, "espejo": 1})
	igual("el suyo", m, 160, 60, true)
	igual("el del espejo", m, 40, 60, true)
	igual("ninguno más", m, 160, 140, false)
	// Con un eje sin espejo, media vuelta.
	m = gesto(numeros{"simetria": 1})
	igual("media vuelta", m, 40, 140, true)
	igual("sin espejo", m, 40, 60, false)
	// Con el eje acostado, la mitad de abajo es la de arriba.
	m = gesto(numeros{"simetria": 1, "espejo": 1, "sangulo": 90})
	igual("el eje acostado", m, 160, 140, true)
	// Alrededor de otro punto.
	m = gesto(numeros{"simetria": 1, "espejo": 1, "sx": 0.9})
	igual("otro centro", m, 200, 60, true)
	// Con tres ejes y espejo son seis.
	uno := func(params numeros) float64 {
		return float64(sumaDe(tapado(t, 201, 201, dado(0.02, params, 0.8, 0.5))))
	}
	if n := uno(numeros{"simetria": 3, "espejo": 1}) / uno(nil); math.Abs(n-6) > 0.1 {
		t.Errorf("tres ejes pintan %.2f veces lo de uno", n)
	}
}

func TestLoQueCaeSobreLoPintado(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 100, 255, 255, 255, 255)
	base := dado(0.2, nil, 0.2, 0.5, 0.5, 0.5)
	azul := numeros{"r": 0, "g": 0, "b": 1}
	encima := func(params numeros) domain.Trazo {
		t := dado(0.05, azul, 0.05, 0.5, 0.95, 0.5)
		for n, v := range params {
			t.Params[n] = v
		}
		return t
	}
	mirando := func(que string, otro domain.Trazo, dentro, fuera [4]int) {
		t.Helper()
		m := pintadaEn(t, foto, pintura1([]domain.Trazo{base, otro}))
		mirar(t, que+", dentro", m, 60, 50, dentro)
		mirar(t, que+", fuera", m, 180, 50, fuera)
	}
	blanco := [4]int{255, 255, 255, 255}
	mirando("encima", encima(nil), [4]int{0, 0, 255, 255}, [4]int{0, 0, 255, 255})
	mirando("protegiendo", encima(numeros{"protege": 1}), [4]int{0, 0, 255, 255}, blanco)
	quita := encima(nil)
	quita.Borrar = true
	mirando("borrando", quita, blanco, blanco)
	quita = encima(numeros{"opacidad": 0.5})
	quita.Mezcla = "borrar"
	mirando("borrando a medias", quita, [4]int{255, 127, 127, 255}, blanco)
	otro := encima(nil)
	otro.Mezcla = "multiplicar"
	mirando("multiplicando", otro, [4]int{0, 0, 0, 255}, [4]int{0, 0, 255, 255})
}

func TestElPapelElBordeMojadoYLasPuntasDeDentro(t *testing.T) {
	t.Parallel()
	ancho := con1(dado(0.15, nil, 0.1, 0.5, 0.9, 0.5))
	reparto := func(p domain.Punta) (medio, minimo, maximo float64) {
		m := tapado(t, 400, 400, ancho, p)
		minimo = 255
		n := 0.0
		for y := 170; y < 230; y++ {
			for x := 100; x < 300; x++ {
				v := 255 - float64(falta(m, x, y))
				medio, minimo, maximo, n = medio+v, min(minimo, v), max(maximo, v), n+1
			}
		}
		return medio / n, minimo, maximo
	}
	papel := &domain.Dibujo{Serie: "papel"}
	medio, minimo, maximo := reparto(domain.Punta{Textura: papel, Params: numeros{"texmodo": 2}})
	reves, _, _ := reparto(domain.Punta{Textura: papel, Params: numeros{"texmodo": 2, "texinvertida": 1}})
	if maximo-minimo < 150 || math.Abs(medio+reves-255) > 2 {
		t.Errorf("el papel va de %.0f a %.0f; del derecho %.0f y del revés %.0f", minimo, maximo, medio, reves)
	}
	if _, minimo, maximo = reparto(domain.Punta{Textura: papel}); minimo != maximo {
		t.Error("sin pedirlo se nota el papel")
	}
	// En cada toque se nota menos que en el trazo entero, que lo tapan los siguientes.
	if junto, _, _ := reparto(domain.Punta{Textura: papel, Params: numeros{"texmodo": 1, "flujo": 0.3}}); junto < medio {
		t.Errorf("en cada toque tapa %.0f, y en el trazo entero, %.0f", junto, medio)
	}

	blando := ancho
	blando.Dureza = 0.2
	m := tapado(t, 400, 400, blando, domain.Punta{Params: numeros{"mojado": 1}})
	orilla := 255
	for y := range 200 {
		orilla = min(orilla, falta(m, 200, y))
	}
	if centro := falta(m, 200, 200); centro < orilla+60 {
		t.Errorf("mojado, al centro le falta %d y a la orilla %d", centro, orilla)
	}

	// Una que borra el centro deja un tubo, y una detrás no tapa a la grande.
	tubo := tapado(t, 400, 400, ancho, domain.Punta{Otras: []domain.Punta{{Params: numeros{"escala": 0.5}, Mezcla: "borrar"}}})
	if a, b := falta(tubo, 200, 200), falta(tubo, 200, 245); a != 255 || b != 0 {
		t.Errorf("el tubo: en medio %d y en la pared %d", a, b)
	}
	detras := tapado(t, 400, 400, ancho, domain.Punta{Params: numeros{"acumula": 0.5}, Otras: []domain.Punta{{Params: numeros{"escala": 1.3, "detras": 1}, Mezcla: "borrar"}}})
	if a := falta(detras, 200, 200); a < 126 || a > 129 {
		t.Errorf("con una que borra por detrás falta %d", a)
	}
	mayor := tapado(t, 400, 400, ancho, domain.Punta{Params: numeros{"acumula": 0}, Otras: []domain.Punta{{Params: numeros{"escala": 1.3, "detras": 1}}}})
	if a := falta(mayor, 200, 270); a != 0 {
		t.Errorf("a la de detrás le falta %d", a)
	}
}

func TestLasPuntasDeColor(t *testing.T) {
	t.Parallel()
	// Media verde y media azul: pinta lo suyo, y no el color elegido.
	d := domain.NuevoDibujo(8, 8, true, func(x, _ int) [4]float64 {
		if x < 4 {
			return [4]float64{0, 1, 0, 1}
		}
		return [4]float64{0, 0, 1, 1}
	})
	punto := con1(dado(0.2, nil, 0.5, 0.5))
	m := tapado(t, 200, 200, punto, domain.Punta{Dibujos: []domain.Dibujo{d}})
	mirar(t, "la mitad verde", m, 80, 100, [4]int{0, 255, 0, 255})
	mirar(t, "la mitad azul", m, 120, 100, [4]int{0, 0, 255, 255})
	// Una de serie que esta versión no conoce pinta como una blanda, que es mejor que nada.
	m = tapado(t, 200, 200, punto, domain.Punta{Dibujos: []domain.Dibujo{{Serie: "nada"}}})
	if a, b, c := falta(m, 100, 100), falta(m, 130, 100), falta(m, 145, 100); a != 0 || b < 40 || b > 220 || c != 255 {
		t.Errorf("a una desconocida le falta %d, %d y %d", a, b, c)
	}
}

func TestLaBrochaMezclaLoQueToca(t *testing.T) {
	t.Parallel()
	azul := dado(0.03, numeros{"r": 0, "g": 0, "b": 1}, 0.7, 0.2, 0.7, 0.8)
	pasa := func(params numeros) domain.Trazo {
		return dado(0.05, params, 0.2, 0.5, 0.95, 0.5)
	}
	tras := func(trazos ...domain.Trazo) [4]int {
		return colorEn(pintadaEn(t, lisa(400, 400, 255, 255, 255, 255), pintura1(trazos)), 330, 200)
	}
	amarillo := numeros{"r": 1, "g": 1, "b": 0, "brocha": 1, "arrastra": 0.85}
	if c := tras(azul, pasa(amarillo)); c[2] < 30 || c[0] < 60 {
		t.Errorf("la brocha no se lleva el azul: %v", c)
	}
	conRYB := numeros{"ryb": 1}
	for n, v := range amarillo {
		conRYB[n] = v
	}
	if c := tras(azul, pasa(conRYB)); c[1] < c[0]+20 || c[1] < c[2]+20 {
		t.Errorf("azul y amarillo de pintor no dan verde: %v", c)
	}
	// Al volver a pasar por lo que dejó, lo coge: la punta azul se aclara en su propio amarillo.
	vuelve := dado(0.05, amarillo, 0.2, 0.3, 0.3, 0.3, 0.95, 0.3, 0.95, 0.9, 0.3, 0.9, 0.3, 0.1)
	m := pintadaEn(t, lisa(400, 400, 255, 255, 255, 255), pintura1([]domain.Trazo{azul, vuelve}))
	if antes, luego := colorEn(m, 120, 200), colorEn(m, 120, 60); antes[2] < 20 || luego[2] > antes[2]*2/3 {
		t.Errorf("antes de volver a su principio va de %v, y después, de %v", antes, luego)
	}
	// Con poco flujo deja ver lo de debajo.
	poco := con1(pasa(numeros{"r": 1, "g": 1, "b": 0, "brocha": 1, "arrastra": 1}))
	m = pintadaEn(t, lisa(400, 400, 255, 255, 255, 255), pintura1([]domain.Trazo{azul, poco}, domain.Punta{Params: numeros{"flujo": 0.05}}))
	if c := colorEn(m, 280, 200); c[0] < 60 || c[0] > 200 || max(c[0]+c[2]-255, 255-c[0]-c[2]) > 3 {
		t.Errorf("con poco flujo quedan %v", c)
	}
	// Limpia, arrastra solo lo que había.
	limpia := numeros{"brocha": 2, "arrastra": 0.95}
	if c := tras(azul, pasa(limpia)); c[2] < 250 || c[0] > 230 {
		t.Errorf("limpia deja %v", c)
	}
	if c := tras(pasa(limpia)); c != [4]int{255, 255, 255, 255} {
		t.Errorf("limpia y sin nada que coger pinta %v", c)
	}
	// Protegiendo, no pinta donde no hay nada, y con un modo, cae con él.
	protege := pasa(numeros{"r": 1, "g": 1, "b": 0, "brocha": 1, "arrastra": 0.95, "ryb": 1, "protege": 1})
	m = pintadaEn(t, lisa(400, 400, 255, 255, 255, 255), pintura1([]domain.Trazo{azul, protege}))
	if fuera, dentro := colorEn(m, 330, 200), colorEn(m, 280, 200); fuera != [4]int{255, 255, 255, 255} || dentro[1] < 60 || dentro[2] > 220 {
		t.Errorf("protegiendo deja %v dentro y %v fuera", dentro, fuera)
	}
	oscurece := pasa(numeros{"r": 1, "g": 1, "b": 0, "brocha": 1, "arrastra": 1, "ryb": 1})
	oscurece.Mezcla = "multiplicar"
	if c := colorEn(pintadaEn(t, lisa(400, 400, 255, 255, 255, 255), pintura1([]domain.Trazo{azul, oscurece})), 280, 200); c[0]+c[1]+c[2] > 20 {
		t.Errorf("multiplicando azul por azul y amarillo da %v", c)
	}
	for _, n := range []string{"r", "g", "b"} {
		oscurece.Params[n] = 1
	}
	m = pintadaEn(t, lisa(400, 400, 255, 255, 255, 255), pintura1([]domain.Trazo{azul, oscurece}))
	mirar(t, "multiplicando por blanco", m, 280, 200, [4]int{0, 0, 255, 255})
	// La que sigue con lo que llevaba: aquí ya no hay azul que coger.
	sigue := dado(0.05, numeros{"brocha": 3, "arrastra": 0.95}, 0.8, 0.5, 0.9, 0.5)
	corta := dado(0.05, limpia, 0.5, 0.3, 0.75, 0.3)
	if c := tras(azul, corta, sigue); c[2] < 250 || c[0] > 200 {
		t.Errorf("la que sigue deja %v", c)
	}
	// Con lo de debajo, se lleva los colores de la foto.
	foto := lisa(400, 400, 255, 255, 255, 255)
	for y := range 400 {
		for x := range 200 {
			foto.Pix[foto.PixOffset(x, y)+1] = 0
			foto.Pix[foto.PixOffset(x, y)+2] = 0
		}
	}
	m = pintadaEn(t, foto, pintura1([]domain.Trazo{dado(0.05, numeros{"brocha": 2, "arrastra": 0.95, "debajo": 1}, 0.3, 0.5, 0.95, 0.5)}))
	if c := colorEn(m, 240, 200); c[1] > 200 || c[0] != 255 {
		t.Errorf("de la foto se lleva %v", c)
	}
}

// Repintar solo el último trazo tiene que dar lo mismo que pintarlos todos.
func TestSeguirPintandoEsLoMismoQueEmpezar(t *testing.T) {
	t.Parallel()
	foto := situada(240, 200)
	trazos := []domain.Trazo{
		dado(0.1, nil, 0.2, 0.2, 0.8, 0.8),
		con1(dado(0.05, numeros{"g": 1}, 0.1, 0.5, 0.9, 0.5)),
		dado(0.04, numeros{"brocha": 1, "arrastra": 0.9, "debajo": 1, "b": 1}, 0.1, 0.8, 0.9, 0.2),
		dado(0.04, numeros{"brocha": 3, "arrastra": 0.9}, 0.5, 0.1, 0.5, 0.9),
		{Radio: 0.05, Dureza: 0.5, Puntos: []float64{0.3, 0, 0.3, 1}, Borrar: true},
	}
	punta := domain.Punta{Dibujos: []domain.Dibujo{{Serie: "tiza"}}, Params: numeros{"separa": 0.3}}
	paso := func(n int) []domain.Paso {
		return []domain.Paso{{Tipo: domain.PasoExposicion, Params: numeros{"valor": 0.5}}, pintura1(trazos[:n], punta)}
	}
	a := &Avance{}
	pinta := func(pasos []domain.Paso) *image.NRGBA {
		return NRGBA(a.Capas(foto, receta(pasos...), foto.Rect.Size()))
	}
	for n := 1; n <= len(trazos); n++ {
		iguales(t, "el trazo de más", pinta(paso(n)), pintadaEn(t, foto, paso(n)...), 0)
	}
	// El último va creciendo mientras se pinta.
	for _, x := range []float64{0.8, 0.6, 0.4} {
		vivo := paso(2)
		vivo[1].Trazos = []domain.Trazo{trazos[1], trazos[0], dado(0.05, nil, 0.1, 0.1, x, 0.1)}
		iguales(t, "mientras se pinta", pinta(vivo), pintadaEn(t, foto, vivo...), 0)
	}
	// Deshacer, y cambiar lo que hay debajo, que la brocha mira.
	iguales(t, "deshacer dos", pinta(paso(3)), pintadaEn(t, foto, paso(3)...), 0)
	otra := paso(4)
	otra[0].Params = numeros{"valor": -1}
	iguales(t, "otra luz debajo", pinta(otra), pintadaEn(t, foto, otra...), 0)
	// Y se repinta de verdad solo el último: los demás están guardados.
	if n := len(a.pintado.hechas); n < 2 || n > maxPinturas {
		t.Errorf("se acuerda de %d", n)
	}
}

func TestLaPinturaVaConLaFoto(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 100, 255, 255, 255, 255)
	pinta := pintura1([]domain.Trazo{dado(0.05, nil, 0.75, 0.25)})
	corte := domain.Paso{Tipo: domain.PasoRecorte, Params: numeros{"x": 0.5, "y": 0, "ancho": 0.5, "alto": 0.5}}
	m := pintadaEn(t, foto, corte, pinta)
	if m.Rect.Dx() != 100 || m.Rect.Dy() != 50 {
		t.Fatalf("mide %v", m.Rect)
	}
	mirar(t, "recortada", m, 50, 25, [4]int{255, 0, 0, 255})
	m = pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoGiro, Params: numeros{"grados": 90}}, pinta)
	mirar(t, "girada", m, 75, 150, [4]int{255, 0, 0, 255})
	mirar(t, "girada, en su reflejo", m, 25, 150, [4]int{255, 255, 255, 255})
}

// conLaSuya es [pintadaEn] sabiendo cuál es la foto de partida, como al exportar.
func conLaSuya(t *testing.T, foto *image.NRGBA, pasos ...domain.Paso) *image.NRGBA {
	t.Helper()
	m, err := otrasDe(t.Context()).pintar(t.Context(), Original{Imagen: foto}, receta(pasos...), func(int, int) int { return 0 })
	if err != nil {
		t.Fatal(err)
	}
	return NRGBA(m)
}

func TestElPincelDeDeshacer(t *testing.T) {
	t.Parallel()
	foto := situada(200, 100)
	antes := domain.Paso{Tipo: domain.PasoAntes, Mascara: pincelada(0.1, 0.5, 0.5)}
	negra := domain.Paso{Tipo: domain.PasoExposicion, Params: numeros{"valor": -5}}
	m := conLaSuya(t, foto, negra, antes)
	mirar(t, "donde se ha pasado", m, 100, 50, [4]int{100, 50, 90, 255})
	if c := colorEn(m, 20, 50); c[2] > 10 {
		t.Errorf("fuera queda %v", c)
	}
	// Con lo que llevaba entonces, y aunque se haya recortado después.
	antes.Edicion = []domain.Paso{{Tipo: domain.PasoInvertir}}
	corte := domain.Paso{Tipo: domain.PasoRecorte, Params: numeros{"x": 0.25, "y": 0, "ancho": 0.5, "alto": 1}}
	m = conLaSuya(t, foto, corte, negra, antes)
	mirar(t, "invertida y recortada", m, 50, 50, [4]int{155, 205, 165, 255})
	// Entonces estaba recortada: lo de fuera no se veía, y no hay nada que devolver.
	antes = domain.Paso{Tipo: domain.PasoAntes, Edicion: []domain.Paso{corte}}
	m = conLaSuya(t, foto, negra, antes)
	mirar(t, "lo que se veía", m, 60, 50, [4]int{60, 50, 90, 255})
	if c := colorEn(m, 20, 50); c[2] > 10 {
		t.Errorf("lo que no se veía vuelve: %v", c)
	}
}

func TestElPincelQueMiraLaFoto(t *testing.T) {
	t.Parallel()
	// Dos mitades, roja y azul, y un cuadro azul suelto en la roja.
	foto := lisa(200, 100, 200, 30, 30, 255)
	for y := range 100 {
		for x := range 200 {
			if x >= 100 || (x >= 70 && x < 80 && y >= 40 && y < 60) {
				copy(foto.Pix[foto.PixOffset(x, y):], []uint8{30, 30, 200, 255})
			}
		}
	}
	quita := func(params numeros) *image.NRGBA {
		k := &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0.25, Dureza: 1, Puntos: []float64{0.6, 0.5}, Params: params}}}
		return pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mezcla: "borrar", Mascara: k})
	}
	seVe := func(que string, m *image.NRGBA, x int, si bool) {
		t.Helper()
		if (colorEn(m, x, 50)[3] > 200) != si {
			t.Errorf("%s: en %d queda %v", que, x, colorEn(m, x, 50))
		}
	}
	m := quita(numeros{"tolerancia": 0.1})
	seVe("lo parecido", m, 120, false)
	seVe("lo otro", m, 90, true)
	seVe("parecido, pero suelto", m, 75, true)
	m = quita(numeros{"tolerancia": 0.1, "suelto": 1})
	seVe("suelto", m, 75, false)
	seVe("lo otro", m, 90, true)
	if m = quita(numeros{"tolerancia": 1}); colorEn(m, 90, 50)[3] != 0 {
		t.Error("tolerándolo todo se queda algo")
	}
	// De un lado al otro: mirando siempre al centro cambia de color por el camino; al empezar, no.
	pasada := func(continuo float64) *image.NRGBA {
		k := &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{
			Radio: 0.05, Dureza: 1, Puntos: []float64{0.1, 0.2, 0.9, 0.2}, Params: numeros{"tolerancia": 0.1, "continuo": continuo},
		}}}
		return pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mezcla: "borrar", Mascara: k})
	}
	for continuo, si := range []bool{true, false} {
		if m := pasada(float64(continuo)); (colorEn(m, 150, 20)[3] > 200) != si || colorEn(m, 50, 20)[3] > 50 {
			t.Errorf("continuo %d: %v y %v", continuo, colorEn(m, 50, 20), colorEn(m, 150, 20))
		}
	}
}

// Al borrarle el fondo a una capa, lo que se parece es lo que lleva ella.
func TestElPincelMiraLaCapaQueRecorta(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 100, 200, 30, 30, 255)
	pintura := pintura1([]domain.Trazo{
		dado(0.5, numeros{"r": 0, "g": 1}, 0.25, 0.5, 0.26, 0.5),
		{Radio: 0, Puntos: []float64{0.5, 0, 1, 0, 1, 1, 0.5, 1}, Params: numeros{"b": 1}},
	})
	quita := []domain.Trazo{{Radio: 0.4, Dureza: 1, Puntos: []float64{0.65, 0.5}, Params: numeros{"tolerancia": 0.1}}}
	pintura.Mascara = &domain.Mascara{Tipo: domain.MascaraPincel, Invertida: true, Trazos: quita}
	m := pintadaEn(t, foto, pintura)
	mirar(t, "lo parecido", m, 120, 50, [4]int{200, 30, 30, 255})
	mirar(t, "lo otro", m, 80, 50, [4]int{0, 255, 0, 255})
	// Dentro de una máscara compuesta es igual.
	pintura.Mascara = &domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{
		{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: 0, Puntos: []float64{0, 0, 1, 0, 1, 1, 0, 1}}}},
		{Tipo: domain.MascaraPincel, Op: domain.OpRestar, Trazos: quita},
	}}
	m = pintadaEn(t, foto, pintura)
	mirar(t, "lo parecido, en una compuesta", m, 120, 50, [4]int{200, 30, 30, 255})
	mirar(t, "lo otro, en una compuesta", m, 80, 50, [4]int{0, 255, 0, 255})
	// Y en una que ocupa solo un trozo.
	forma := domain.Paso{
		Tipo: domain.PasoForma, Params: numeros{"figura": 0, "x": 0.2, "y": 0.2, "ancho": 0.3, "alto": 0.6, "grosor": 0, "r": 0, "g": 0, "b": 1, "opacidad": 1},
		Mascara: &domain.Mascara{Tipo: domain.MascaraPincel, Invertida: true, Trazos: []domain.Trazo{
			{Radio: 0.15, Dureza: 1, Puntos: []float64{0.35, 0.5}, Params: numeros{"tolerancia": 0.1}},
		}},
	}
	m = pintadaEn(t, foto, forma)
	mirar(t, "la forma, donde se borra", m, 45, 50, [4]int{200, 30, 30, 255})
	mirar(t, "la forma, donde no", m, 42, 22, [4]int{0, 0, 255, 255})
}

func TestUnaMascaraConPunta(t *testing.T) {
	t.Parallel()
	k := &domain.Mascara{
		Tipo: domain.MascaraPincel, Puntas: []domain.Punta{{Params: numeros{"separa": 2}}},
		Trazos: []domain.Trazo{{Radio: 0.05, Dureza: 1, Punta: 1, Puntos: []float64{0.1, 0.5, 0.9, 0.5}, Params: numeros{"opacidad": 0.5}}},
	}
	m := pintadaEn(t, lisa(200, 200, 255, 255, 255, 255), domain.Paso{Tipo: domain.PasoRelleno, Params: enRojo, Mascara: k})
	if a, b := falta(m, 20, 100), falta(m, 30, 100); a < 125 || a > 130 || b != 255 {
		t.Errorf("en un toque falta %d y entre dos %d", a, b)
	}
}

func TestUnaPinturaAMalaIdeaSePintaEnPequenyo(t *testing.T) {
	t.Parallel()
	antes := maxPosado
	defer func() { maxPosado = antes }()
	trazo := dado(0.4, numeros{"simetria": 16}, slices.Repeat([]float64{0.1, 0.1, 0.9, 0.9}, 20)...)
	q := transformacionDe(4000, 4000, domain.Receta{})
	entero := medioDePintura(q, 64, []domain.Trazo{dado(0.01, nil, 0.1, 0.1, 0.9, 0.9)}, nil).lado
	menos := medioDePintura(q, 64, []domain.Trazo{trazo}, nil).lado
	if entero != 4000 || menos > 1000 {
		t.Errorf("un trazo fino va a %.0f, y uno que toca toda la foto mil veces, a %.0f", entero, menos)
	}
	// La que mezcla lo hace en su plano: gorda cuesta poco.
	brocha := dado(0.3, numeros{"brocha": 1}, slices.Repeat([]float64{0.1, 0.1, 0.9, 0.9}, 20)...)
	if n := medioDePintura(q, 64, []domain.Trazo{brocha}, nil).lado; n != 4000 {
		t.Errorf("una brocha gorda va a %.0f", n)
	}
	maxPosado = 1e5
	if m := pintadaEn(t, lisa(300, 300, 255, 255, 255, 255), pintura1([]domain.Trazo{dado(0.1, nil, 0.1, 0.5, 0.9, 0.5)})); falta(m, 150, 150) != 0 {
		t.Error("en pequeño no se pinta")
	}
}

func TestLaMuestraDeUnaPunta(t *testing.T) {
	t.Parallel()
	m := Muestra(domain.Punta{Varia: []domain.Variacion{{Que: "tamanyo", Con: "presion", Cuanto: 1}}}, 0.5, 1, [3]float64{0, 0, 1}, 160, 40)
	ancho := func(x int) (n int) {
		for y := range 40 {
			c := colorEn(m, x, y)
			if c[3] <= 128 {
				continue
			}
			n++
			if c[2] != 255 || c[0] != 0 {
				t.Fatalf("no es de su color: %v", c)
			}
		}
		return n
	}
	if m.Rect != image.Rect(0, 0, 160, 40) || ancho(80) < 2*ancho(35) || ancho(35) == 0 {
		t.Errorf("%v: mide %d en medio y %d en la orilla", m.Rect, ancho(80), ancho(35))
	}
}
