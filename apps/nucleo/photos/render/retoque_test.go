// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// situada es una foto en la que el color de cada píxel dice de dónde es: rojo, su columna; verde, su
// fila.
func situada(w, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for o := 0; o < len(m.Pix); o += 4 {
		m.Pix[o], m.Pix[o+1], m.Pix[o+2], m.Pix[o+3] = uint8(o/4%w), uint8(o/4/w), 90, 255 //nolint:gosec // caben
	}
	return m
}

// pincelada es una de radio y puntos en fracciones de la foto, con el borde duro.
func pincelada(radio float64, puntos ...float64) *domain.Mascara {
	return &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Radio: radio, Dureza: 1, Puntos: puntos}}}
}

// solo es el pincel recortado a lo que cogen unas zonas.
func solo(pincel *domain.Mascara, zonas ...float64) *domain.Mascara {
	return &domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{*pincel, {
		Tipo: domain.MascaraPincel, Op: domain.OpCortar, Trazos: []domain.Trazo{{Puntos: zonas}},
	}}}
}

func ajustado(p domain.Paso, params numeros) domain.Paso {
	q := numeros{}
	for n, v := range p.Params {
		q[n] = v
	}
	for n, v := range params {
		q[n] = v
	}
	p.Params = q
	return p
}

func retoque(pasos ...domain.Paso) domain.Paso {
	return domain.Paso{Tipo: domain.PasoRetoque, Pasos: pasos}
}

// VISTO EN ROJO (2026-12-28): con el giro al revés, con la escala multiplicando y con los dos
// espejos cambiados.
func TestLoQueSeClonaPuedeIrGiradoYDelReves(t *testing.T) {
	t.Parallel()
	foto := situada(200, 160)
	// De (50, 40) a (120, 100).
	clon := domain.Paso{Tipo: domain.PasoClonar, Params: numeros{"dx": -70. / 200, "dy": -60. / 160}, Mascara: pincelada(0.12, 0.6, 0.625)}
	for _, c := range []struct {
		que    string
		params numeros
		// de dónde sale lo que queda 12 píxeles a la derecha y 5 por debajo del centro
		x, y int
	}{
		{"tal cual", nil, 62, 45},
		{"girado", numeros{"giro": 90}, 55, 28},
		{"al doble", numeros{"escala": 2}, 56, 42},
		{"a la mitad", numeros{"escala": 0.5}, 74, 50},
		{"espejado", numeros{"espejoh": 1}, 38, 45},
		{"boca abajo", numeros{"espejov": 1}, 62, 35},
		{"alrededor de otro punto", numeros{"escala": 2, "x": 0.5, "y": 0.5}, 46, 32},
	} {
		m := pintadaEn(t, foto, ajustado(clon, c.params))
		mirar(t, c.que, m, 132, 105, [4]int{c.x, c.y, 90, 255})
		mirar(t, c.que+", fuera", m, 150, 105, [4]int{150, 105, 90, 255})
	}
	// Pasar por el camino largo no cambia lo que hace el corto.
	iguales(t, "los dos caminos", pintadaEn(t, foto, ajustado(clon, numeros{"giro": 0})), pintadaEn(t, foto, clon), 1)
}

// VISTO EN ROJO (2026-12-28): sin sumar la luz de aquí al corregir, y sin mirar `transparente`.
func TestCorregirGuardaLaLuzDeAqui(t *testing.T) {
	t.Parallel()
	// A la izquierda, una pared clara con una letra oscura; a la derecha, la misma pared en sombra.
	foto := lisa(200, 100, 200, 190, 180, 255)
	for o := 0; o < len(foto.Pix); o += 4 {
		if x, y := o/4%200, o/4/200; x >= 100 {
			foto.Pix[o], foto.Pix[o+1], foto.Pix[o+2] = 100, 90, 80
		} else if x > 40 && x < 60 && y > 45 && y < 55 {
			foto.Pix[o], foto.Pix[o+1], foto.Pix[o+2] = 20, 20, 20
		}
	}
	corrige := domain.Paso{Tipo: domain.PasoCorregir, Params: numeros{"dx": -0.5, "dy": 0, "giro": 0}, Mascara: pincelada(0.1, 0.75, 0.5)}
	m := pintadaEn(t, foto, corrige)
	mirar(t, "la pared, con su sombra", m, 150, 38, [4]int{100, 90, 80, 255})
	mirar(t, "la letra", m, 150, 50, [4]int{0, 0, 0, 255})
	// Con una mancha donde se pega, lo transparente solo trae la letra.
	for o := foto.PixOffset(142, 40); o < foto.PixOffset(146, 40); o += 4 {
		foto.Pix[o] = 160
	}
	m = pintadaEn(t, foto, ajustado(corrige, numeros{"transparente": 1}))
	mirar(t, "la mancha sigue", m, 143, 40, [4]int{160, 90, 80, 255})
	mirar(t, "la letra, también transparente", m, 150, 50, [4]int{0, 0, 0, 255})
	if m = pintadaEn(t, foto, corrige); colorEn(m, 143, 40)[0] > 110 {
		t.Error("sin ser transparente, la mancha se tapa")
	}
	// Solo la textura: el color se queda.
	verde := lisa(200, 100, 60, 160, 60, 255)
	for y := 45; y < 55; y++ {
		for x := 40; x < 60; x++ {
			copy(verde.Pix[verde.PixOffset(x, y):], []uint8{200, 20, 20})
		}
	}
	c := colorEn(pintadaEn(t, verde, ajustado(corrige, numeros{"solotextura": 1})), 150, 50)
	if c[1] <= c[0] || c[1] >= 155 {
		t.Errorf("solo la textura deja %v", c)
	}
}

// VISTO EN ROJO (2026-12-28): moviendo al licuar lo que queda fuera de la selección.
func TestLoSeleccionadoRecortaElRetoque(t *testing.T) {
	t.Parallel()
	foto := alAzar(200, 160, 11)
	pincel := pincelada(0.1, 0.4, 0.5, 0.6, 0.5)
	izquierda := []float64{0, 0, 0.5, 0, 0.5, 1, 0, 1}
	for _, p := range []domain.Paso{
		{Tipo: domain.PasoClonar, Params: numeros{"dx": 0, "dy": 0.25}},
		{Tipo: domain.PasoCorregir, Params: numeros{"dx": 0.2, "dy": 0.25, "escala": 3}},
		{Tipo: domain.PasoLicuar, Params: numeros{"modo": 0, "fuerza": 1}},
		{Tipo: domain.PasoDedo, Params: numeros{"fuerza": 0.95}},
	} {
		p.Mascara = pincel
		entero := pintadaEn(t, foto, p)
		p.Mascara = solo(pincel, izquierda...)
		cortado := pintadaEn(t, foto, p)
		cambia := func(m *image.NRGBA, x0, x1 int) (n int) {
			for y := range 160 {
				for x := x0; x < x1; x++ {
					if !parecidos(colorEn(m, x, y), colorEn(foto, x, y), 1) {
						n++
					}
				}
			}
			return n
		}
		// Un par de columnas de margen: el corte tiene el borde suavizado.
		if a, b := cambia(entero, 103, 200), cambia(cortado, 103, 200); a < 100 || b > 0 {
			t.Errorf("%s: a la derecha cambian %d píxeles, y con la selección %d", p.Tipo, a, b)
		}
		if n := cambia(cortado, 0, 97); n < 100 {
			t.Errorf("%s: dentro de la selección solo cambian %d píxeles", p.Tipo, n)
		}
	}
}

// VISTO EN ROJO (2026-12-28): moviendo lo congelado, sin invertir el hielo y con los lados cambiados.
func TestLicuarEntero(t *testing.T) {
	t.Parallel()
	foto := situada(200, 200)
	modo := func(m int, params numeros, puntos ...float64) domain.Paso {
		p := domain.Paso{Tipo: domain.PasoLicuar, Params: numeros{"modo": float64(m), "fuerza": 1}}
		if len(puntos) > 0 {
			p.Mascara = pincelada(0.1, puntos...)
			p.Mascara.Trazos[0].Dureza = 0
		}
		return ajustado(p, params)
	}
	arriba := []float64{0.5, 0.7, 0.5, 0.3}
	centro := func(pasos ...domain.Paso) [4]int { return colorEn(pintadaEn(t, foto, pasos...), 100, 100) }
	empuja := modo(domain.LicuarEmpujar, nil, arriba...)
	if c := centro(empuja); c[1] < 105 || c[0] != 100 {
		t.Errorf("empujar hacia arriba deja %v", c)
	}
	// Lo de cada lado se va hacia él: lo que se ve viene del otro.
	if izq, der := centro(modo(domain.LicuarIzquierda, nil, arriba...)), centro(modo(domain.LicuarDerecha, nil, arriba...)); izq[0] < 105 || der[0] > 95 {
		t.Errorf("a la izquierda y a la derecha de por donde va: %v y %v", izq, der)
	}
	if c := centro(modo(domain.LicuarCongelar, nil, arriba...), empuja); c != [4]int{100, 100, 90, 255} {
		t.Errorf("lo congelado se mueve: %v", c)
	}
	suelta := modo(domain.LicuarDescongelar, nil, arriba...)
	if c := centro(modo(domain.LicuarCongelarTodo, nil), empuja); c[1] != 100 {
		t.Errorf("con todo congelado se mueve: %v", c)
	}
	if c := centro(modo(domain.LicuarCongelarTodo, nil), suelta, empuja); c[1] < 105 {
		t.Errorf("descongelado no se mueve: %v", c)
	}
	if c := centro(modo(domain.LicuarCongelar, nil, arriba...), modo(domain.LicuarInvertirHielo, nil), empuja); c[1] < 105 {
		t.Errorf("con el hielo invertido no se mueve: %v", c)
	}
	// Deshacer con el pincel lo acerca; la malla a cero lo devuelve todo; al doble, lo aleja.
	if era, queda := centro(empuja), centro(empuja, modo(domain.LicuarDeshacer, nil, arriba...)); queda[1] >= era[1]-2 {
		t.Errorf("deshacer deja %v de %v", queda, era)
	}
	if !bytes.Equal(pintadaEn(t, foto, empuja, modo(domain.LicuarMalla, numeros{"malla": 0})).Pix, foto.Pix) {
		t.Error("la malla a cero no es la foto")
	}
	if era, doble := centro(empuja), centro(empuja, modo(domain.LicuarMalla, numeros{"malla": 2})); doble[1] < 100+2*(era[1]-100)-2 {
		t.Errorf("la malla al doble deja %v de %v", doble, era)
	}
	// La deformación de un sitio, en otro.
	aqui := modo(domain.LicuarClonar, numeros{"dx": 0.25, "dy": 0}, 0.25, 0.5, 0.25, 0.5)
	if c := colorEn(pintadaEn(t, foto, empuja, aqui), 50, 100); c[1] < 105 {
		t.Errorf("la malla copiada deja %v", c)
	}
	// La turbulencia desordena sin llevárselo a ningún lado, y siempre igual.
	revuelta := pintadaEn(t, foto, modo(domain.LicuarTurbulencia, nil, 0.5, 0.5, 0.52, 0.5))
	if !bytes.Equal(revuelta.Pix, pintadaEn(t, foto, modo(domain.LicuarTurbulencia, nil, 0.5, 0.5, 0.52, 0.5)).Pix) || bytes.Equal(revuelta.Pix, foto.Pix) {
		t.Error("la turbulencia no es siempre la misma, o no hace nada")
	}
	// A medio camino del borde, cada caída suelta más o menos.
	var salto [4]int
	for perfil := range salto {
		salto[perfil] = colorEn(pintadaEn(t, foto, ajustado(empuja, numeros{"perfil": float64(perfil)})), 112, 100)[1]
	}
	if salto[2] <= salto[0] || salto[0] <= salto[3] {
		t.Errorf("las caídas mueven %v", salto)
	}
	malla := MallaDe(foto, []domain.Paso{empuja, modo(domain.LicuarCongelar, nil, 0.1, 0.1)}, 20)
	if malla.NX != 21 || malla.NY != 21 || malla.Puntos[0] != [2]float64{0, 0} || malla.Hielo[2*21+2] < 0.9 || malla.Hielo[10*21+10] != 0 {
		t.Errorf("la malla mide %d×%d y empieza en %v", malla.NX, malla.NY, malla.Puntos[0])
	}
	// Lo que estaba en el centro se ha ido hacia arriba, y ahí es donde se ve.
	flojo := ajustado(empuja, numeros{"fuerza": 0.3})
	nudo := MallaDe(foto, []domain.Paso{flojo}, 20).Puntos[10*21+10]
	if c := colorEn(pintadaEn(t, foto, flojo), int(nudo[0]*200), int(nudo[1]*200)); nudo[1] > 0.47 || !parecidos(c, [4]int{100, 100, 90, 255}, 2) {
		t.Errorf("el nudo del centro está en %v, donde se ve %v", nudo, c)
	}
}

// VISTO EN ROJO (2026-12-28): sin guardar lo que lleva pegado de un toque a otro, y sin dar nunca por
// pintado lo que deja.
func TestElDedoArrastraElColor(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 100, 200, 0, 0, 255)
	for o := 0; o < len(foto.Pix); o += 4 {
		if o/4%200 >= 100 {
			foto.Pix[o], foto.Pix[o+2] = 0, 200
		}
	}
	dedo := func(fuerza float64) *image.NRGBA {
		return pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoDedo, Params: numeros{"fuerza": fuerza}, Mascara: pincelada(0.05, 0.4, 0.5, 0.7, 0.5)})
	}
	poco, mucho := colorEn(dedo(0.4), 125, 50), colorEn(dedo(0.95), 125, 50)
	if mucho[0] <= poco[0]+30 || mucho[2] >= poco[2] {
		t.Errorf("con más fuerza no llega más lejos: %v y %v", poco, mucho)
	}
	if !bytes.Equal(dedo(0).Pix, foto.Pix) {
		t.Error("sin fuerza cambia algo")
	}
	mirar(t, "fuera del pincel", dedo(0.95), 125, 70, [4]int{0, 0, 200, 255})
	// Al volver sobre lo pasado se lleva lo que dejó, y no lo que había.
	vuelta := pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoDedo, Params: numeros{"fuerza": 0.9}, Mascara: pincelada(0.05, 0.4, 0.5, 0.8, 0.5, 0.52, 0.5)})
	if c := colorEn(vuelta, 118, 50); c[0] < 40 {
		t.Errorf("al volver, solo queda %v", c)
	}
}

// ladrillos es una pared en la que se nota cualquier cosa que no encaje.
func ladrillos(w, h int, escala float64) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for o := 0; o < len(m.Pix); o += 4 {
		x, y := (float64(o/4%w)+0.5)/escala, (float64(o/4/w)+0.5)/escala
		fila := math.Floor(y / 12)
		u, v := math.Mod(x+math.Mod(fila, 2)*15, 30), math.Mod(y, 12)
		c := [3]uint8{170, 90, 70}
		if u < 3 || v < 3 {
			c = [3]uint8{210, 205, 195}
		}
		m.Pix[o], m.Pix[o+1], m.Pix[o+2], m.Pix[o+3] = c[0], c[1], c[2], 255
	}
	return m
}

func diferencia(a, b *image.NRGBA, caja image.Rectangle) float64 {
	suma := 0
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		for x := caja.Min.X; x < caja.Max.X; x++ {
			p, q := colorEn(a, x, y), colorEn(b, x, y)
			for c := range 3 {
				suma += max(p[c]-q[c], q[c]-p[c])
			}
		}
	}
	return float64(suma) / float64(3*caja.Dx()*caja.Dy())
}

// VISTO EN ROJO (2026-12-28): sin buscar de dónde sacar cada trozo.
func TestRellenarSigueLoDeAlrededor(t *testing.T) {
	t.Parallel()
	limpia := ladrillos(360, 240, 1)
	foto := copia(limpia)
	hueco := image.Rect(150, 90, 210, 140)
	for y := hueco.Min.Y; y < hueco.Max.Y; y++ {
		for x := hueco.Min.X; x < hueco.Max.X; x++ {
			copy(foto.Pix[foto.PixOffset(x, y):], []uint8{10, 200, 40})
		}
	}
	zona := &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Puntos: []float64{147. / 360, 87. / 240, 213. / 360, 87. / 240, 213. / 360, 143. / 240, 147. / 360, 143. / 240}}}}
	rellena := domain.Paso{Tipo: domain.PasoRellenar, Mascara: zona}
	m := pintadaEn(t, foto, rellena)
	if d := diferencia(m, limpia, hueco); d > 12 {
		t.Errorf("el relleno se separa %.1f niveles de media de la pared", d)
	}
	for y := hueco.Min.Y; y < hueco.Max.Y; y++ {
		for x := hueco.Min.X; x < hueco.Max.X; x++ {
			if c := colorEn(m, x, y); c[1] > c[0]+20 {
				t.Fatalf("en %d,%d queda algo de lo que se quitaba: %v", x, y, c)
			}
		}
	}
	mirar(t, "lo de fuera", m, 100, 100, colorEn(foto, 100, 100))
	if !bytes.Equal(m.Pix, pintadaEn(t, foto, rellena).Pix) {
		t.Error("dos veces lo mismo no dan lo mismo")
	}
	// Encima de otras capas, lo mismo.
	iguales(t, "en una capa", pintadaEn(t, foto, retoque(rellena)), m, 1)
}

// La previa y el original eligen lo mismo: lo que se ve es lo que se guarda.
// VISTO EN ROJO (2026-12-28): midiendo la ventana en píxeles, y sin repartir los que caen entre dos
// casillas.
func TestRellenarEligeLoMismoEnPequenyo(t *testing.T) {
	t.Parallel()
	const w, h = 900, 600
	pared := func(veces int) *image.NRGBA {
		m := ladrillos(veces*w, veces*h, float64(3*veces))
		// Cada ladrillo, de su tono: hay muchas maneras de rellenar que encajan, y no valen todas igual.
		for o := 0; o < len(m.Pix); o += 4 {
			x, y := o/4%(veces*w)/(90*veces), o/4/(veces*w)/(36*veces)
			for c := range 3 {
				m.Pix[o+c] -= uint8((x*7 + y*13) % 40) //nolint:gosec // cabe
			}
		}
		return m
	}
	rellena := domain.Paso{Tipo: domain.PasoRellenar, Mascara: pincelada(0.05, 0.4, 0.5, 0.55, 0.55)}
	chica, grande := pintadaEn(t, pared(1), rellena), pintadaEn(t, pared(2), rellena)
	reducida := image.NewNRGBA(chica.Rect)
	for o := range reducida.Pix {
		x, y, c := 2*(o/4%w), 2*(o/4/w), o%4
		s := 0
		for i := range 4 {
			s += int(grande.Pix[grande.PixOffset(x+i%2, y+i/2)+c])
		}
		reducida.Pix[o] = uint8(s / 4) //nolint:gosec // una media de bytes
	}
	caja := image.Rect(330, 250, 530, 380)
	if d := diferencia(chica, reducida, caja); d > 4 {
		t.Errorf("la previa y el original se separan %.1f niveles de media", d)
	}
}

// Un cable de lado a lado ocupa poco aunque su caja sea casi la foto: se rellena con el mismo detalle
// que una mancha.
// VISTO EN ROJO (2026-12-28): midiendo las casillas por el lado largo del hueco.
func TestUnCableSeQuitaSinDejarRastro(t *testing.T) {
	t.Parallel()
	// Un tejido fino y sin repetirse: a lo basto se queda liso por donde iba el cable.
	limpia := image.NewNRGBA(image.Rect(0, 0, 900, 600))
	for o := 0; o < len(limpia.Pix); o += 4 {
		x, y := float64(o/4%900), float64(o/4/900)
		v := 128 + 60*math.Sin(x/2.7)*math.Sin(y/3.1) + 40*math.Sin(x/90+y/70)
		limpia.Pix[o], limpia.Pix[o+1], limpia.Pix[o+2], limpia.Pix[o+3] = uint8(v), uint8(v), uint8(v), 255
	}
	foto := copia(limpia)
	donde := pincelada(0.004, 0.05, 0.3, 0.5, 0.35, 0.95, 0.42)
	tinta := pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoRelleno, Params: numeros{"r": 0, "g": 0, "b": 0}, Mascara: donde})
	caja := image.Rect(45, 170, 855, 262)
	m := pintadaEn(t, tinta, domain.Paso{Tipo: domain.PasoRellenar, Mascara: pincelada(0.006, donde.Trazos[0].Puntos...)})
	if antes, d := diferencia(tinta, limpia, caja), diferencia(m, limpia, caja); antes < 8 || d > 0.65 {
		t.Errorf("con el cable se separa %.2f niveles de media de la pared, y sin él, %.2f", antes, d)
	}
}

// VISTO EN ROJO (2026-12-28): devolviendo el detalle a la mitad de fuerza, y con sus capas en la otra
// mitad.
func TestLasDosMitadesDeUnaFoto(t *testing.T) {
	t.Parallel()
	// Rayas finas sobre una mancha de color grande.
	foto := image.NewNRGBA(image.Rect(0, 0, 200, 160))
	for o := 0; o < len(foto.Pix); o += 4 {
		x := o / 4 % 200
		raya := uint8(20 * (x / 2 % 2)) //nolint:gosec // cero o veinte
		foto.Pix[o], foto.Pix[o+1], foto.Pix[o+2], foto.Pix[o+3] = 120+raya, 80+raya, 60+raya, 255
	}
	separa := func(params numeros, pasos ...domain.Paso) domain.Paso {
		return ajustado(domain.Paso{Tipo: domain.PasoSeparacion, Params: numeros{"metodo": 0, "radio": 0.03}, Pasos: pasos}, params)
	}
	alta := func(pasos ...domain.Paso) domain.Paso {
		return domain.Paso{Tipo: domain.PasoGrupo, Params: numeros{"alta": 1}, Pasos: pasos}
	}
	nada := domain.Paso{Tipo: domain.PasoExposicion, Params: numeros{"valor": 0, "opacidad": 1}}
	for metodo := range 3 {
		m := pintadaEn(t, foto, separa(numeros{"metodo": float64(metodo)}, nada, alta(nada)))
		if !bytes.Equal(m.Pix, foto.Pix) {
			t.Errorf("método %d: sin tocar nada, cambia", metodo)
		}
	}
	rayas := func(m *image.NRGBA) int { return colorEn(m, 98, 80)[0] - colorEn(m, 101, 80)[0] }
	verde := domain.Paso{Tipo: domain.PasoRelleno, Params: numeros{"r": 0.2, "g": 0.6, "b": 0.2}}
	if m := pintadaEn(t, foto, separa(nil, verde)); rayas(m) < 15 || colorEn(m, 100, 80)[1] < 140 {
		t.Errorf("de otro color, las rayas son de %d y el centro %v", rayas(m), colorEn(m, 100, 80))
	}
	gris := domain.Paso{Tipo: domain.PasoRelleno, Params: numeros{"r": 128. / 255, "g": 128. / 255, "b": 128. / 255}}
	if m := pintadaEn(t, foto, separa(nil, alta(gris))); rayas(m) > 3 || rayas(foto) != 20 || !parecidos(colorEn(m, 100, 80), [4]int{130, 90, 70, 255}, 4) {
		t.Errorf("sin detalle quedan rayas de %d, y el centro %v", rayas(m), colorEn(m, 100, 80))
	}
	// Cada mitad, para verla.
	if m := pintadaEn(t, foto, separa(numeros{"ver": 1})); rayas(m) > 3 {
		t.Errorf("la mitad de la luz tiene rayas de %d", rayas(m))
	}
	if m := pintadaEn(t, foto, separa(numeros{"ver": 2})); !parecidos(colorEn(m, 98, 80), [4]int{133, 133, 133, 255}, 1) {
		t.Errorf("la mitad del detalle es %v", colorEn(m, 98, 80))
	}
}

// VISTO EN ROJO (2026-12-28): con el mismo peso para los tres rangos, y sin devolver el color.
func TestLosTonosPorRangos(t *testing.T) {
	t.Parallel()
	foto := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	copy(foto.Pix, []uint8{30, 20, 10, 255, 130, 120, 100, 255, 235, 225, 215, 255})
	luz := func(rango int, params numeros) (v [3]int) {
		m := pintadaEn(t, foto, ajustado(domain.Paso{Tipo: domain.PasoTonos, Params: numeros{"rango": float64(rango), "valor": 0.5}}, params))
		for x := range v {
			v[x] = colorEn(m, x, 0)[0] - colorEn(foto, x, 0)[0]
		}
		return v
	}
	s, m, l := luz(0, nil), luz(1, nil), luz(2, nil)
	if s[0] <= l[0] || m[1] <= max(s[1], 5) || l[2] <= s[2] {
		t.Errorf("las sombras suben %v, los medios %v y las luces %v", s, m, l)
	}
	if o := luz(1, numeros{"valor": -0.5}); o[1] >= 0 {
		t.Errorf("oscurecer sube %v", o)
	}
	rojo := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	copy(rojo.Pix, []uint8{180, 60, 60, 255})
	quema := domain.Paso{Tipo: domain.PasoTonos, Params: numeros{"rango": 1, "valor": 0.5}}
	suelto, conserva := colorEn(pintadaEn(t, rojo, quema), 0, 0), colorEn(pintadaEn(t, rojo, ajustado(quema, numeros{"conserva": 1})), 0, 0)
	razon := func(c [4]int) float64 { return float64(c[1]) / float64(c[0]) }
	if math.Abs(razon(conserva)-1./3) > 0.05 || razon(suelto) < 0.45 || conserva[0] <= 180 {
		t.Errorf("conservar el color deja %v, y sin conservarlo %v", conserva, suelto)
	}
}

// VISTO EN ROJO (2026-12-28): sin volver a la foto de partida en `llevada`, y dejando en su sitio lo
// que se lleva.
func TestLoSeleccionadoSeCopiaYSeMueve(t *testing.T) {
	t.Parallel()
	foto := situada(200, 100)
	for y := 40; y < 60; y++ {
		for x := 40; x < 60; x++ {
			copy(foto.Pix[foto.PixOffset(x, y):], []uint8{250, 250, 0})
		}
	}
	zona := &domain.Mascara{Tipo: domain.MascaraPincel, Trazos: []domain.Trazo{{Puntos: []float64{0.2, 0.4, 0.3, 0.4, 0.3, 0.6, 0.2, 0.6}}}}
	pasa := func(params numeros) domain.Paso {
		return ajustado(domain.Paso{Tipo: domain.PasoCopia, Params: numeros{"x": 0.5, "y": 0.5, "ancho": 1}, Mascara: zona}, params)
	}
	amarillo := [4]int{250, 250, 0, 255}
	if !bytes.Equal(pintadaEn(t, foto, pasa(nil)).Pix, foto.Pix) {
		t.Error("la copia sin mover se nota")
	}
	m := pintadaEn(t, foto, pasa(numeros{"x": 0.8}))
	mirar(t, "la copia", m, 110, 50, amarillo)
	mirar(t, "el original", m, 50, 50, amarillo)
	mirar(t, "al lado", m, 125, 50, [4]int{125, 50, 90, 255})
	m = pintadaEn(t, foto, pasa(numeros{"x": 0.8, "hueco": 1}))
	mirar(t, "movida", m, 110, 50, amarillo)
	if a := colorEn(m, 50, 50)[3]; a != 0 {
		t.Errorf("en su sitio queda algo: %d", a)
	}
	m = pintadaEn(t, foto, pasa(numeros{"x": 0.8, "hueco": 2}))
	if c := colorEn(m, 50, 50); c[3] != 255 || c[2] < 80 || c[0] > 100 {
		t.Errorf("en su sitio se rellena con %v", c)
	}
	// A la mitad, alrededor del centro de la foto; y con ella recortada, en el mismo sitio de la escena.
	m = pintadaEn(t, foto, pasa(numeros{"ancho": 0.5}))
	mirar(t, "a la mitad", m, 75, 50, amarillo)
	mirar(t, "a la mitad, fuera", m, 82, 50, [4]int{82, 50, 90, 255})
	recorte := domain.Paso{Tipo: domain.PasoRecorte, Params: numeros{"x": 0.25, "y": 0, "ancho": 0.75, "alto": 1}}
	mirar(t, "con un recorte", pintadaEn(t, foto, recorte, pasa(numeros{"espejoh": 1})), 145-50, 50, amarillo)
}

// Una capa de retoque da lo mismo que darlo en la foto, y le llega lo que haya debajo.
// VISTO EN ROJO (2026-12-28): mirando el sitio de los trazos en el marco.
func TestElRetoqueComoCapa(t *testing.T) {
	t.Parallel()
	foto := situada(200, 160)
	clon := domain.Paso{Tipo: domain.PasoClonar, Params: numeros{"dx": -0.3, "dy": -0.2, "giro": 0}, Mascara: pincelada(0.1, 0.6, 0.6)}
	pasos := []domain.Paso{
		clon,
		{Tipo: domain.PasoLicuar, Params: numeros{"modo": 0, "fuerza": 1}, Mascara: pincelada(0.1, 0.3, 0.3, 0.4, 0.3)},
		{Tipo: domain.PasoDedo, Params: numeros{"fuerza": 0.9}, Mascara: pincelada(0.05, 0.3, 0.7, 0.5, 0.7)},
	}
	iguales(t, "en la foto y en una capa", pintadaEn(t, foto, retoque(pasos...)), pintadaEn(t, foto, pasos...), 2)
	// Recortada y girada la foto, sobre lo mismo.
	recorte := domain.Paso{Tipo: domain.PasoRecorte, Params: numeros{"x": 0.25, "y": 0.25, "ancho": 0.7, "alto": 0.7}}
	giro := domain.Paso{Tipo: domain.PasoGiro, Params: numeros{"grados": 90}}
	a, b := pintadaEn(t, foto, recorte, giro, retoque(clon)), pintadaEn(t, foto, recorte, giro, clon)
	if d := diferencia(a, b, a.Rect); d > 0.3 { // en el borde del pincel, un píxel cae a un lado o al otro
		t.Errorf("recortada y girada, se separan %.2f niveles de media", d)
	}
	// Lo que copia es lo de debajo, con su color.
	m := pintadaEn(t, foto, domain.Paso{Tipo: domain.PasoInvertir}, retoque(clon))
	c := colorEn(foto, 60, 64)
	mirar(t, "encima de una capa", m, 120, 96, [4]int{255 - c[0], 255 - c[1], 255 - c[2], 255})
	// Con máscara, solo ahí; y a media opacidad, a medias.
	capa := retoque(clon)
	capa.Mascara = &domain.Mascara{Tipo: domain.MascaraPincel}
	if !bytes.Equal(pintadaEn(t, foto, capa).Pix, foto.Pix) {
		t.Error("con la máscara vacía se nota")
	}
	capa = ajustado(retoque(clon), numeros{"opacidad": 0.5})
	mirar(t, "a media opacidad", pintadaEn(t, foto, capa), 120, 96, [4]int{90, 80, 90, 255})
}

// Retocar siguiendo donde se dejó da lo mismo que retocar desde el principio.
// VISTO EN ROJO (2026-12-28): partiendo una tanda de licuar y sin comparar los pasos de antes.
func TestElRetoqueYaDadoNoSeNota(t *testing.T) {
	t.Parallel()
	foto := alAzar(120, 80, 3)
	azar := rand.New(rand.NewPCG(4, 5))
	una := func() domain.Paso {
		m := pincelada(0.05, azar.Float64(), azar.Float64(), azar.Float64(), azar.Float64())
		return []domain.Paso{
			{Tipo: domain.PasoClonar, Params: numeros{"dx": 0.2, "dy": 0.1}, Mascara: m},
			{Tipo: domain.PasoLicuar, Params: numeros{"modo": 0, "fuerza": 1}, Mascara: m},
			{Tipo: domain.PasoLicuar, Params: numeros{"modo": 1, "fuerza": 0.5}, Mascara: m},
			{Tipo: domain.PasoOjosRojos, Params: numeros{"x": azar.Float64(), "y": 0.5, "radio": 0.1}},
			{Tipo: domain.PasoExposicion, Params: numeros{"valor": 1}},
		}[azar.IntN(5)]
	}
	var a AvanceDeRetoque
	r := domain.Receta{Version: 1}
	for vez := range 200 {
		n, que := len(r.Pasos), azar.IntN(4)
		switch {
		case n < 3 || que == 0:
			r.Pasos = append(r.Pasos, una())
		case que == 1:
			r.Pasos = r.Pasos[:n-1]
		case que == 2:
			r.Pasos = slices.Clone(r.Pasos)
			r.Pasos[azar.IntN(n)] = una()
		default:
			r.Pasos[n-1].Oculto = !r.Pasos[n-1].Oculto
		}
		if len(r.Pasos) > 8 {
			r.Pasos = r.Pasos[3:]
		}
		hay, quiero := a.Foto(t.Context(), foto, r), NRGBA(Fuente(foto, r, Previa{}))
		if !bytes.Equal(hay.Pix, quiero.Pix) {
			t.Fatalf("a la vuelta %d, con %d pasos, no sale lo mismo", vez, len(r.Pasos))
		}
	}
	if !bytes.Equal(foto.Pix, alAzar(120, 80, 3).Pix) {
		t.Error("retocar ha cambiado la foto de partida")
	}
}
