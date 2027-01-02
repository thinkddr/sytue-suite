// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"context"
	"image"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/deformar"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

func planosEn(caras int, params numeros, vista, foto []float64) domain.Paso {
	p := deformar.PlanosNuevos(caras).En(domain.Paso{Tipo: domain.PasoPlanos, Params: numeros{}})
	for n, v := range params {
		p.Params[n] = v
	}
	mitad := len(p.Puntos) / 2
	copy(p.Puntos[:mitad], vista)
	copy(p.Puntos[mitad:], foto)
	return p
}

func mallaEn(columnas, filas int, ordenes ...deformar.Orden) domain.Paso {
	p := deformar.MallaNueva(columnas, filas).En(domain.Paso{Tipo: domain.PasoMalla, Params: numeros{}})
	for _, o := range ordenes {
		var err error
		if p, err = deformar.Aplicar(p, o); err != nil {
			panic(err)
		}
	}
	return p
}

// corrida es una foto movida unos píxeles enteros, sin nada donde ya no llega.
func corrida(m *image.NRGBA, dx, dy int) *image.NRGBA {
	d := image.NewNRGBA(m.Rect)
	for y := range m.Rect.Dy() {
		for x := range m.Rect.Dx() {
			if p := image.Pt(x-dx, y-dy); p.In(m.Rect) {
				d.SetNRGBA(x, y, m.NRGBAAt(p.X, p.Y))
			}
		}
	}
	return d
}

// sinNada quita el color de donde no se ve.
func sinNada(m *image.NRGBA) *image.NRGBA {
	for o := 0; o < len(m.Pix); o += 4 {
		if m.Pix[o+3] == 0 {
			clear(m.Pix[o : o+4])
		}
	}
	return m
}

// Lo que mueve la foto píxeles enteros la deja igual, píxel a píxel.
//
// VISTO EN ROJO (2026-12-29): con los centros de los píxeles medio píxel más allá, en cada una.
func TestCambiarDeFormaPixelesEnteros(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(120, 80)
	todos := func(n int) (l []int) {
		for i := range n {
			l = append(l, i)
		}
		return l
	}
	vuelta := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	cuadrada := parteDe(foto, image.Rect(0, 0, 80, 80))
	for y := range 80 {
		for x := range 80 {
			vuelta.SetNRGBA(79-y, x, cuadrada.NRGBAAt(x, y))
		}
	}
	rueda := corrida(foto, 30, 0)
	for y := range 80 {
		for x := range 30 {
			rueda.SetNRGBA(x, y, foto.NRGBAAt(x+90, y))
		}
	}
	for _, c := range []struct {
		que    string
		foto   *image.NRGBA
		paso   domain.Paso
		quiero *image.NRGBA
		margen int
	}{
		{"una malla corrida", foto, mallaEn(3, 4, deformar.Orden{Que: "mover", Cuales: todos(12), DX: 0.1, DY: -0.05}), corrida(foto, 12, -4), 1},
		{"unos planos corridos", foto, planosEn(1, nil, []float64{0.1, 0.05, 1.1, 0.05, 0.1, 1.05, 1.1, 1.05}, nil), corrida(foto, 12, 4), 1},
		{"dos planos corridos", foto, planosEn(2, nil, []float64{0.1, 0.05, 0.6, 0.05, 1.1, 0.05, 0.1, 1.05, 0.6, 1.05, 1.1, 1.05}, nil), corrida(foto, 12, 4), 1},
		{"unos planos que traen de otro sitio", foto, planosEn(1, nil, nil, []float64{0.1, 0.05, 1.1, 0.05, 0.1, 1.05, 1.1, 1.05}), corrida(foto, -12, -4), 1},
		{"un cuarto de vuelta", cuadrada, planosEn(1, numeros{"cuartos": 1}, nil, nil), vuelta, 0},
		{"una esfera a un lado", foto, domain.Paso{Tipo: domain.PasoEsfera, Params: numeros{"giro": -90, "cabeceo": 0, "alabeo": 0}}, rueda, 1},
		{"un ancla", foto, domain.Paso{Tipo: domain.PasoAnclas, Params: numeros{"fuera": fueraNada}, Puntos: []float64{0.3, 0.3, 0.4, 0.35}}, corrida(foto, 12, 4), 1},
	} {
		iguales(t, c.que, sinNada(pintadaEn(t, c.foto, c.paso)), sinNada(c.quiero), c.margen)
	}
}

// Una capa que no cambia nada no toca ni un píxel, y una que no se puede pintar, tampoco.
func TestSinMoverNadaNoCambiaNada(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(90, 60)
	for que, p := range map[string]domain.Paso{
		"una malla con sus líneas puestas": mallaEn(2, 2, deformar.Orden{Que: "anyadir", X: 0.3, Y: 0.6}),
		"unos planos":                      planosEn(2, nil, nil, nil),
		"unos planos cruzados":             planosEn(1, nil, []float64{0, 0, 1, 0, 1, 1, 0, 1}, nil),
		"una esfera":                       {Tipo: domain.PasoEsfera, Params: numeros{"giro": 0, "cabeceo": 0, "alabeo": 0}},
		"unas anclas":                      {Tipo: domain.PasoAnclas, Params: numeros{"fuera": 0}, Puntos: []float64{0.3, 0.3, 0.3, 0.3, 0.7, 0.2, 0.7, 0.2}},
		"una proyección vacía":             proyeccion(nil, 0.1, 0.1, 0.8, 0.3, 0.7, 0.9, 0.2, 0.8),
		"una que se cruza":                 proyeccion([]domain.Paso{cuadro(nil)}, 0.1, 0.1, 0.8, 0.9, 0.8, 0.1, 0.1, 0.9),
	} {
		iguales(t, que, pintadaEn(t, foto, p), foto, 0)
	}
}

// Los triángulos en los que se parte la malla se tocan: no queda ni un píxel sin pintar entre ellos,
// ni se nota dónde estaba cada uno.
//
// VISTO EN ROJO (2026-12-29): sin contar los que caen justo en un lado, y sin alargar la malla por el
// borde.
func TestLaMallaNoDejaRajas(t *testing.T) {
	t.Parallel()
	lisa := lisa(300, 200, 90, 120, 150, 255)
	for vez := range 12 { // cada una parte la malla por otros sitios
		k := float64(vez) / 12
		m := pintadaEn(t, lisa, mallaEn(4, 4,
			deformar.Orden{Que: "mover", Cuales: []int{5}, DX: 0.07 - 0.1*k, DY: 0.09 * k},
			deformar.Orden{Que: "mover", Cuales: []int{10}, DX: -0.06 * k, DY: -0.04},
			deformar.Orden{Que: "asa", Cuales: []int{6}, Asa: deformar.Abajo, X: 0.6 + 0.1*k, Y: 0.45}))
		for y := range 200 {
			for x := range 300 {
				if hay := colorEn(m, x, y); !parecidos(hay, [4]int{90, 120, 150, 255}, 1) {
					t.Fatalf("la %d, en %d,%d hay %v", vez, x, y, hay)
				}
			}
		}
	}
	// Y se acaba poco a poco: lo que tapa de cada píxel.
	for _, c := range []struct {
		corre float64
		tapa  map[int]int
	}{
		{10.5, map[int]int{9: 0, 10: 128, 11: 255, 299: 255}},
		{10.75, map[int]int{9: 0, 10: 64, 11: 255}},
		{10.25, map[int]int{9: 0, 10: 191, 11: 255}},
	} {
		borde := pintadaEn(t, lisa, mallaEn(2, 2, deformar.Orden{Que: "mover", Cuales: []int{0, 1, 2, 3}, DX: c.corre / 300}))
		for x, quiero := range c.tapa {
			if hay := colorEn(borde, x, 100)[3]; hay < quiero-2 || hay > quiero+2 {
				t.Errorf("corrida %g, en la columna %d tapa %d, y tocaba %d", c.corre, x, hay, quiero)
			}
		}
	}
}

// Donde la foto encoge se mira más de un sitio por píxel: unas rayas finas dan su mezcla, y no unas
// rayas que no están.
//
// VISTO EN ROJO (2026-12-29): mirando siempre una sola vez.
func TestAlEncogerSeMezcla(t *testing.T) {
	t.Parallel()
	rayas := image.NewNRGBA(image.Rect(0, 0, 240, 160))
	for y := range 160 {
		for x := range 240 {
			v := uint8(x % 2 * 200)
			copy(rayas.Pix[rayas.PixOffset(x, y):], []uint8{v, v, v, 255})
		}
	}
	pequenyo := []float64{0.4, 0.4, 0.6, 0.4, 0.4, 0.6, 0.6, 0.6}
	todos := []int{0, 1, 2, 3}
	encogida := mallaEn(2, 2)
	malla := deformar.MallaDe(encogida)
	for i := range todos {
		n := &malla.Nudos[i].Vista
		for eje := range 2 {
			n.En[eje] = 0.4 + 0.2*n.En[eje]
			for a := range n.Asas {
				n.Asas[a][eje] *= 0.2
			}
		}
	}
	for que, p := range map[string]domain.Paso{
		"unos planos": planosEn(1, nil, pequenyo, nil),
		"una malla":   malla.En(encogida),
	} {
		m := pintadaEn(t, rayas, p)
		for x := 100; x < 140; x++ {
			if hay := colorEn(m, x, 80); !parecidos(hay, [4]int{100, 100, 100, 255}, 25) {
				t.Errorf("%s: en %d hay %v", que, x, hay)
				break
			}
		}
	}
}

// Recortada a la capa de debajo, le cambia también la silueta.
//
// VISTO EN ROJO (2026-12-29): con la silueta quieta, como en los demás filtros.
func TestRecortadaLeCambiaLaSiluetaALaDeDebajo(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 100, 100, 100, 100, 255)
	corre := planosEn(1, nil, []float64{0.25, 0, 1.25, 0, 0.25, 1, 1.25, 1}, nil)
	corre.Recorta = true
	base := cuadro(numeros{"opacidad": 1})
	m := pintadaEn(t, foto, base, corre)
	mirar(t, "de donde se ha ido", m, 60, 50, [4]int{100, 100, 100, 255})
	mirar(t, "donde sigue", m, 120, 50, [4]int{255, 0, 0, 255})
	mirar(t, "a donde ha ido", m, 180, 50, [4]int{255, 0, 0, 255})
	mirar(t, "lo que no es suyo", m, 20, 50, [4]int{100, 100, 100, 255})
}

// ── Las proyecciones ────────────────────────────────────────────────────────

func proyeccion(pasos []domain.Paso, puntos ...float64) domain.Paso {
	return domain.Paso{Tipo: domain.PasoProyeccion, Params: numeros{"modo": domain.ProyeccionPlano}, Puntos: puntos, Pasos: pasos}
}

// Con el marco entero de vista, lo que lleva dentro da lo mismo que puesto fuera: los ajustes, lo que
// se pone encima, el retoque, la foto de antes y las otras fotos.
//
// VISTO EN ROJO (2026-12-29): sin el retoque, con la edición de la capa de antes perdida y sin traer
// las fotos de dentro.
func TestUnaProyeccionDeTodoEsComoSinElla(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(160, 100)
	otra := fotoDePrueba(40, 30)
	ctx := ConFotos(t.Context(), func(ctx context.Context, _ string) (Original, error) { return Original{Imagen: otra}, ctx.Err() })
	antes := domain.Paso{Tipo: domain.PasoAntes, Edicion: []domain.Paso{{Tipo: domain.PasoInvertir}}, Mascara: pincelada(0.2, 0.3, 0.5)}
	pasos := []domain.Paso{
		{Tipo: domain.PasoClonar, Params: numeros{"dx": 0.3, "dy": 0.1}, Mascara: pincelada(0.12, 0.3, 0.4)},
		{Tipo: domain.PasoLicuar, Params: numeros{"modo": 0, "fuerza": 0.8}, Mascara: pincelada(0.2, 0.3, 0.4, 0.5, 0.6)},
		{Tipo: domain.PasoDesenfoque, Params: numeros{"radio": 0.02}},
		cuadro(numeros{"opacidad": 0.7}),
		{Tipo: domain.PasoImagen, Foto: "otra", Params: numeros{"x": 0.7, "y": 0.3, "ancho": 0.25, "angulo": 20}},
		antes,
	}
	pinta := func(pasos ...domain.Paso) *image.NRGBA {
		r := domain.Receta{Version: 1, Pasos: pasos}
		if err := r.Valida(); err != nil {
			t.Fatal(err)
		}
		m, err := otrasDe(ctx).pintar(ctx, Original{Imagen: foto}, r, func(int, int) int { return 0 })
		if err != nil {
			t.Fatal(err)
		}
		return NRGBA(m)
	}
	for i := range pasos {
		suelto := pinta(pasos[i])
		if bytes.Equal(suelto.Pix, foto.Pix) {
			t.Fatalf("%s no se nota: no prueba nada", pasos[i].Tipo)
		}
		iguales(t, pasos[i].Tipo, pinta(proyeccion(pasos[i:i+1], 0, 0, 1, 0, 1, 1, 0, 1)), suelto, 1)
	}
	iguales(t, "todos", pinta(proyeccion(pasos, 0, 0, 1, 0, 1, 1, 0, 1)), pinta(pasos...), 1)
}

// Lo que no cambia por dentro no se toca, aunque haya ido a la vista y vuelto; y lo que cambia cae
// donde se veía.
//
// VISTO EN ROJO (2026-12-29): devolviendo la vista entera.
func TestUnaProyeccionSoloTocaLoSuyo(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(200, 120)
	esquinas := []float64{0.2, 0.1, 0.8, 0.3, 0.7, 0.9, 0.3, 0.7}
	pequenyo := cuadro(numeros{"x": 0.4, "y": 0.4, "ancho": 0.2, "alto": 0.2, "opacidad": 1})
	m := pintadaEn(t, foto, proyeccion([]domain.Paso{pequenyo}, esquinas...))
	c := deformar.DelCuadro(deformar.Cuadro{{0.2, 0.1}, {0.8, 0.3}, {0.7, 0.9}, {0.3, 0.7}})
	x, y := c.Aplicar(0.5, 0.5)
	mirar(t, "en medio", m, int(x*200), int(y*120), [4]int{255, 0, 0, 255})
	vuelta := c.Inversa()
	for y := range 120 {
		for x := range 200 {
			u, v := vuelta.Aplicar((float64(x)+0.5)/200, (float64(y)+0.5)/120)
			if u > 0.36 && u < 0.64 && v > 0.35 && v < 0.65 {
				continue
			}
			if colorEn(m, x, y) != colorEn(foto, x, y) {
				t.Fatalf("en %d,%d (%.2f, %.2f de la vista) ha cambiado", x, y, u, v)
			}
		}
	}

	// En una de 360×180, lo que se pone en medio de la vista cae hacia donde se mira, y puede dar la
	// vuelta por el borde.
	mirando := domain.Paso{
		Tipo: domain.PasoProyeccion, Pasos: []domain.Paso{cuadro(numeros{"opacidad": 1})},
		Params: numeros{"modo": domain.ProyeccionEsfera, "giro": 180, "cabeceo": 30, "alabeo": 0, "campo": 60},
	}
	del := func(pasos ...domain.Paso) domain.Paso { p := mirando.Clonar(); p.Pasos = pasos; return p }
	redonda := pintadaEn(t, lisa(360, 180, 40, 80, 120, 255), del(domain.Paso{Tipo: domain.PasoInvertir}))
	for _, x := range []int{0, 359, 5, 354} { // por donde se junta, también
		mirar(t, "invertida", redonda, x, 60, [4]int{215, 175, 135, 255})
	}
	m = pintadaEn(t, fotoDePrueba(360, 180), mirando)
	mirar(t, "por un lado", m, 2, 60, [4]int{255, 0, 0, 255})
	mirar(t, "y por el otro", m, 357, 60, [4]int{255, 0, 0, 255})
	if hay := colorEn(m, 180, 60); hay != colorEn(fotoDePrueba(360, 180), 180, 60) {
		t.Errorf("por delante no se ha tocado, y hay %v", hay)
	}
}

// Una vista que no cae en los píxeles de la foto la mezcla lo justo: en un borde a medio píxel, la mitad.
//
// VISTO EN ROJO (2026-12-29): sin contar los píxeles de alrededor de los que cambian.
func TestElBordeDeUnaProyeccionSeMezclaUnaVez(t *testing.T) {
	t.Parallel()
	// La vista va medio píxel a la derecha, y el cuadro acaba justo entre dos de los suyos.
	medio := 0.5 / 100
	p := proyeccion([]domain.Paso{cuadro(numeros{"x": 0.2, "y": 0.2, "ancho": 0.6, "alto": 0.6, "opacidad": 1})}, medio, 0, 1+medio, 0, 1+medio, 1, medio, 1)
	m := pintadaEn(t, lisa(100, 80, 0, 0, 0, 255), p)
	mirar(t, "dentro", m, 50, 40, [4]int{255, 0, 0, 255})
	mirar(t, "a la izquierda", m, 20, 40, [4]int{128, 0, 0, 255})
	mirar(t, "a la derecha", m, 80, 40, [4]int{128, 0, 0, 255})
	mirar(t, "fuera", m, 81, 40, [4]int{0, 0, 0, 255})
}

// Borrar dentro de la vista deja el agujero en la foto.
func TestDesdeUnaProyeccionSePuedeBorrar(t *testing.T) {
	t.Parallel()
	foto := lisa(100, 80, 50, 60, 70, 255)
	corre := planosEn(1, nil, []float64{0.5, 0, 1.5, 0, 0.5, 1, 1.5, 1}, nil)
	m := sinNada(pintadaEn(t, foto, proyeccion([]domain.Paso{corre}, 0.2, 0.2, 0.8, 0.2, 0.8, 0.8, 0.2, 0.8)))
	mirar(t, "de donde se ha ido", m, 30, 40, [4]int{0, 0, 0, 0})
	mirar(t, "donde sigue", m, 65, 40, [4]int{50, 60, 70, 255})
	mirar(t, "fuera", m, 10, 40, [4]int{50, 60, 70, 255})
}

// La vista previa enseña lo que va a salir.
func TestDeformadaPequenyaEsComoGrande(t *testing.T) {
	t.Parallel()
	foto := fotoDePrueba(600, 400)
	for y := range 400 { // sin el ruido, que encogido es otra cosa
		for x := range 600 {
			foto.Pix[foto.PixOffset(x, y)+2] = 90
		}
	}
	for que, p := range map[string]domain.Paso{
		"una malla":      mallaEn(3, 3, deformar.Orden{Que: "mover", Cuales: []int{4}, DX: 0.1, DY: 0.08}),
		"dos planos":     planosEn(2, nil, []float64{0, 0.2, 0.5, 0, 1, 0.15, 0, 0.8, 0.5, 1, 1, 0.85}, nil),
		"una proyección": proyeccion([]domain.Paso{{Tipo: domain.PasoInvertir}, cuadro(numeros{"borde": 0.05, "rb": 0, "gb": 1, "bb": 0})}, 0.2, 0.1, 0.8, 0.3, 0.7, 0.9, 0.3, 0.7),
	} {
		grande := pintadaEn(t, foto, p)
		r := domain.Receta{Version: 1, Pasos: []domain.Paso{p}}
		chica, err := otrasDe(t.Context()).pintar(t.Context(), Original{Imagen: foto}, r, func(int, int) int { return 150 })
		if err != nil {
			t.Fatal(err)
		}
		m, malos := NRGBA(chica), 0
		for y := range m.Rect.Dy() {
			for x := range m.Rect.Dx() {
				if !parecidos(colorEn(m, x, y), colorEn(grande, 4*x+2, 4*y+2), 40) {
					malos++
				}
			}
		}
		if m.Rect.Dx() != 150 || malos > 15000/40 {
			t.Errorf("%s: de %v cambian %d píxeles", que, m.Rect.Size(), malos)
		}
	}
}
