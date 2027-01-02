// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// cuadros es una foto de cuatro colores, uno por cuarto: se ve si está girada o del revés.
func cuadros(w, h int) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.NRGBA{R: 200, A: 255}
			switch {
			case x >= w/2 && y < h/2:
				c = color.NRGBA{G: 200, A: 255}
			case x < w/2 && y >= h/2:
				c = color.NRGBA{B: 200, A: 255}
			case x >= w/2:
				c = color.NRGBA{R: 200, G: 200, B: 200, A: 255}
			}
			m.SetNRGBA(x, y, c)
		}
	}
	return m
}

func pasoImagen(foto string, params map[string]float64) domain.Paso {
	p := domain.Paso{Tipo: domain.PasoImagen, Foto: foto, Params: map[string]float64{"x": 0.5, "y": 0.5, "ancho": 1}}
	for n, v := range params {
		p.Params[n] = v
	}
	return p
}

// enLaMesa da las fotos de un mapa, y las que no están, no están.
func enLaMesa(fotos map[string]image.Image) Buscar {
	return func(_ context.Context, id string) (Original, error) {
		if m := fotos[id]; m != nil {
			return Original{Imagen: m}, nil
		}
		return Original{}, domain.ErrNotFound
	}
}

func conOtra(t *testing.T, src, otra image.Image, pasos ...domain.Paso) *image.NRGBA {
	t.Helper()
	r := domain.Receta{Version: 1, Pasos: pasos}
	if err := r.Valida(); err != nil {
		t.Fatal(err)
	}
	a := Avance{Otras: OtrasDeEditar(enLaMesa(map[string]image.Image{"a": otra}))}
	return NRGBA(a.Capas(src, r, src.Bounds().Size()))
}

// Donde cae cada esquina de la otra foto, que es lo que dice si el giro, el espejo y el centro
// son los que son.
//
// VISTO EN ROJO (2026-12-28) con el giro al revés, con el espejo antes que la inclinación y con
// el alto sin la proporción de la foto.
func TestUnaFotoEncimaCaeDondeSeLeDice(t *testing.T) {
	t.Parallel()
	fondo, otra := lisa(80, 60, 10, 10, 10, 255), cuadros(40, 20)
	const nada, rojo, verde, azul, gris = "nada", "rojo", "verde", "azul", "gris"
	colores := map[color.NRGBA]string{
		{R: 10, G: 10, B: 10, A: 255}: nada, {R: 200, A: 255}: rojo, {G: 200, A: 255}: verde, {B: 200, A: 255}: azul,
		{R: 200, G: 200, B: 200, A: 255}: gris,
	}
	for _, c := range []struct {
		que    string
		params map[string]float64
		en     map[image.Point]string
	}{
		{"la mitad de ancha, en medio", map[string]float64{"ancho": 0.5}, map[image.Point]string{
			{21, 21}: rojo, {58, 21}: verde, {21, 38}: azul, {58, 38}: gris, {18, 30}: nada, {61, 30}: nada, {40, 18}: nada, {40, 41}: nada,
		}},
		{"arriba a la izquierda, medio fuera", map[string]float64{"ancho": 0.5, "x": 0, "y": 0}, map[image.Point]string{
			{1, 1}: gris, {18, 8}: gris, {22, 5}: nada, {5, 12}: nada,
		}},
		{"girada un cuarto a la derecha", map[string]float64{"ancho": 0.5, "angulo": 90}, map[image.Point]string{
			{48, 12}: rojo, {48, 48}: verde, {32, 12}: azul, {32, 48}: gris, {28, 30}: nada, {40, 8}: nada,
		}},
		{"en el espejo", map[string]float64{"ancho": 0.5, "espejoh": 1}, map[image.Point]string{
			{21, 21}: verde, {58, 21}: rojo, {21, 38}: gris, {58, 38}: azul,
		}},
		{"boca abajo", map[string]float64{"ancho": 0.5, "espejov": 1}, map[image.Point]string{
			{21, 21}: azul, {58, 21}: gris, {21, 38}: rojo,
		}},
		{"el doble de alta", map[string]float64{"ancho": 0.5, "estirar": 2}, map[image.Point]string{
			{21, 11}: rojo, {58, 48}: gris, {40, 8}: nada,
		}},
		{"inclinada", map[string]float64{"ancho": 0.5, "inclinar": 45}, map[image.Point]string{
			{14, 21}: rojo, {48, 21}: verde, {52, 21}: nada, {31, 38}: azul, {66, 38}: gris, {26, 38}: nada,
		}},
		{"inclinada y en el espejo", map[string]float64{"ancho": 0.5, "inclinar": 45, "espejoh": 1}, map[image.Point]string{
			{14, 21}: verde, {48, 21}: rojo, {52, 21}: nada, {31, 38}: gris, {66, 38}: azul,
		}},
		{"repetida", map[string]float64{"ancho": 0.25, "motivo": 1}, map[image.Point]string{
			{31, 26}: rojo, {48, 26}: verde, {51, 26}: rojo, {31, 36}: rojo, {31, 33}: azul, {11, 6}: rojo,
		}},
		{"repetida en el espejo", map[string]float64{"ancho": 0.25, "motivo": 2}, map[image.Point]string{
			{31, 26}: rojo, {48, 26}: verde, {51, 26}: verde, {68, 26}: rojo, {31, 36}: azul,
		}},
		{"con su borde hasta el final", map[string]float64{"ancho": 0.25, "motivo": 3}, map[image.Point]string{
			{0, 0}: rojo, {79, 0}: verde, {0, 59}: azul, {79, 59}: gris,
		}},
	} {
		m := conOtra(t, fondo, otra, pasoImagen("a", c.params))
		for p, bien := range c.en {
			if sale := colores[m.NRGBAAt(p.X, p.Y)]; sale != bien {
				t.Errorf("%s: en %v hay %v y tocaba %s", c.que, p, m.NRGBAAt(p.X, p.Y), bien)
			}
		}
	}
}

// Puesta del tamaño del marco es la foto tal cual, píxel por píxel; y al doble de resolución, lo
// que da reducirla, sin saltarse ninguno.
//
// VISTO EN ROJO (2026-12-28) mirando un solo píxel de la foto por cada uno del marco.
func TestUnaFotoEncimaNoPierdeNada(t *testing.T) {
	t.Parallel()
	otra := alAzar(64, 48, 3)
	if m := conOtra(t, lisa(64, 48, 0, 0, 0, 255), otra, pasoImagen("a", nil)); !bytes.Equal(m.Pix, otra.Pix) {
		t.Error("a su tamaño no es la misma")
	}
	m := conOtra(t, lisa(33, 25, 0, 0, 0, 255), otra, pasoImagen("a", nil))
	media := 0.0
	for o := 0; o < len(m.Pix); o += 4 {
		media += math.Abs(float64(m.Pix[o])-127.5) / float64(len(m.Pix)/4)
	}
	// Un ruido uniforme se separa 64 de su media; la media de cuatro, la mitad.
	if media > 40 {
		t.Errorf("al reducirla salta píxeles: se separa %.0f de la media", media)
	}
}

// La otra foto lleva lo que se le había hecho, y dentro puede haber otra más. Lo que falta no se
// pinta, y en cuanto llega, sí.
//
// VISTO EN ROJO (2026-12-28) sin mirar la edición y sin preparar las de dentro.
func TestLaOtraFotoLlevaSuEdicion(t *testing.T) {
	t.Parallel()
	fotos := map[string]image.Image{"a": lisa(30, 30, 100, 0, 0, 255), "b": lisa(30, 30, 0, 50, 0, 255)}
	dentro := pasoImagen("b", map[string]float64{"ancho": 0.5})
	p := pasoImagen("a", nil)
	p.Edicion = []domain.Paso{{Tipo: domain.PasoInvertir}, dentro}
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{p, {Tipo: domain.PasoInvertir, Oculto: true}}}
	fondo := lisa(30, 30, 9, 9, 9, 255)
	b := fotos["b"]
	delete(fotos, "b")
	a := Avance{Otras: OtrasDeEditar(enLaMesa(fotos))}
	ver := func(x, y int) color.NRGBA { return NRGBA(a.Capas(fondo, r, fondo.Rect.Size())).NRGBAAt(x, y) }
	if c := ver(15, 15); c != (color.NRGBA{155, 255, 255, 255}) {
		t.Errorf("sin la de dentro es %v", c)
	}
	fotos["b"] = b
	a.Otras.Olvidar()
	if c := ver(15, 15); c != (color.NRGBA{0, 50, 0, 255}) {
		t.Errorf("con la de dentro, en medio es %v", c)
	}
	if c := ver(2, 2); c != (color.NRGBA{155, 255, 255, 255}) {
		t.Errorf("con la de dentro, en la esquina es %v", c)
	}
	delete(fotos, "a")
	a.Otras.Olvidar()
	if c := ver(2, 2); c != (color.NRGBA{9, 9, 9, 255}) {
		t.Errorf("sin ninguna no queda la de debajo: %v", c)
	}
}

// La misma foto dos veces, cada una con lo suyo; y lo ya pintado con una que ha cambiado no vale,
// aunque la capa que se toque sea la de encima.
//
// VISTO EN ROJO (2026-12-28) guardándolas solo por su foto, y sin mirar las que han cambiado.
func TestLasOtrasFotosNoSeConfunden(t *testing.T) {
	t.Parallel()
	fotos := map[string]image.Image{"a": lisa(30, 30, 100, 0, 0, 255)}
	una, otra := pasoImagen("a", map[string]float64{"ancho": 0.3, "x": 0.2}), pasoImagen("a", map[string]float64{"ancho": 0.3, "x": 0.8})
	otra.Edicion = []domain.Paso{{Tipo: domain.PasoInvertir}}
	encima := domain.Paso{Tipo: domain.PasoMediana, Params: map[string]float64{"radio": 0}}
	fondo := lisa(30, 30, 9, 9, 9, 255)
	a := Avance{Otras: OtrasDeEditar(enLaMesa(fotos))}
	ver := func(opacidad float64) (color.NRGBA, color.NRGBA) {
		encima.Params["opacidad"] = opacidad
		m := NRGBA(a.Capas(fondo, domain.Receta{Version: 1, Pasos: []domain.Paso{una, otra, encima}}, fondo.Rect.Size()))
		return m.NRGBAAt(6, 15), m.NRGBAAt(24, 15)
	}
	for _, opacidad := range []float64{0.1, 0.2, 0.3} {
		if x, y := ver(opacidad); x != (color.NRGBA{100, 0, 0, 255}) || y != (color.NRGBA{155, 255, 255, 255}) {
			t.Fatalf("son %v y %v", x, y)
		}
	}
	if a.img == nil {
		t.Fatal("no guarda lo de debajo, y no se prueba nada")
	}
	fotos["a"] = lisa(30, 30, 0, 0, 40, 255)
	a.Otras.Olvidar()
	if x, _ := ver(0.4); x != (color.NRGBA{0, 0, 40, 255}) {
		t.Errorf("sigue la de antes: %v", x)
	}
}

// VISTO EN ROJO (2026-12-28) con la fuente y lo de debajo cambiados, y con un encaje por otro.
func TestAplicarOtraFoto(t *testing.T) {
	t.Parallel()
	fondo, otra := lisa(40, 20, 100, 150, 200, 255), lisa(20, 20, 200, 100, 50, 255)
	aplica := func(texto string, encaje, espacio float64) *image.NRGBA {
		p := domain.Paso{Tipo: domain.PasoAplicar, Foto: "a", Texto: texto, Params: map[string]float64{"encaje": encaje, "espacio": espacio}}
		return conOtra(t, fondo, otra, p)
	}
	igual := func(que string, m *image.NRGBA, x, y int, r, g, b, a uint8) {
		t.Helper()
		c := m.NRGBAAt(x, y)
		for _, d := range [][2]uint8{{c.R, r}, {c.G, g}, {c.B, b}, {c.A, a}} {
			if math.Abs(float64(d[0])-float64(d[1])) > 1 {
				t.Errorf("%s: en %d,%d es %v", que, x, y, c)
				return
			}
		}
	}
	igual("tal cual", aplica("", 0, 0), 2, 2, 200, 100, 50, 255)
	igual("entera, en medio", aplica("", 2, 0), 20, 10, 200, 100, 50, 255)
	igual("entera, a los lados", aplica("", 2, 0), 2, 10, 100, 150, 200, 255)
	igual("una resta", aplica("r = sr - r\ng = g - sg", 0, 0), 5, 5, 100, 50, 200, 255)
	igual("lo que tapa", aplica("o = sr", 0, 0), 5, 5, 100, 150, 200, 200)
	igual("en gris", aplica("l = 0.5", 0, 1), 5, 5, 128, 128, 128, 255)
	igual("en CMYK, sin negro", aplica("k = 0", 0, 2), 5, 5, 128, 191, 255, 255)
	igual("en Lab, sin color", aplica("a = 0.501960784\nb = 0.501960784", 0, 3), 5, 5, 147, 147, 147, 255)
	igual("en Lab, la luz de la otra", aplica("l = sl\na = sa\nb = sb", 0, 3), 5, 5, 200, 100, 50, 255)
	igual("la que no se entiende", aplica("r = ", 0, 0), 5, 5, 100, 150, 200, 255)

	sola := conOtra(t, fondo, otra, domain.Paso{Tipo: domain.PasoAplicar, Mezcla: "multiplicar", Params: map[string]float64{"encaje": 0, "espacio": 0}})
	igual("consigo misma", sola, 5, 5, 39, 88, 157, 255)
}

// Ida y vuelta: ningún espacio cambia un color que la fórmula deja como está.
func TestLosEspaciosVuelvenAlMismoColor(t *testing.T) {
	t.Parallel()
	src := alAzar(40, 40, 9)
	for espacio := range canales {
		if espacio == domain.EspacioGris {
			continue
		}
		p := domain.Paso{Tipo: domain.PasoAplicar, Texto: "o = o", Params: map[string]float64{"encaje": 0, "espacio": float64(espacio)}}
		if m := conOtra(t, src, src, p); !bytes.Equal(m.Pix, src.Pix) {
			t.Errorf("el espacio %d cambia los colores", espacio)
		}
	}
}

// VISTO EN ROJO (2026-12-28) mirando la foto de debajo en vez del mapa.
func TestDesplazarPorOtraFoto(t *testing.T) {
	t.Parallel()
	src := fotoDePrueba(40, 30)
	p := domain.Paso{Tipo: domain.PasoDesplazar, Foto: "a", Params: map[string]float64{"modo": 0, "dx": 0.25, "dy": 0, "radio": 0, "fuera": 0}}
	gris := lisa(10, 10, 128, 128, 128, 255)
	if m := conOtra(t, src, gris, p); m.NRGBAAt(15, 15) != src.NRGBAAt(15, 15) {
		t.Error("un mapa gris mueve la foto")
	}
	if m := conOtra(t, src, lisa(10, 10, 255, 255, 255, 255), p); m.NRGBAAt(15, 3) != src.NRGBAAt(25, 3) {
		t.Errorf("uno blanco no trae lo que hay diez píxeles a la derecha: %v", m.NRGBAAt(15, 3))
	}
	if m := conOtra(t, src, lisa(10, 10, 255, 255, 255, 0), p); m.NRGBAAt(15, 3) != src.NRGBAAt(15, 3) {
		t.Error("donde el mapa es transparente también mueve")
	}
}

func enPNG(t *testing.T, m image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// Los originales se traen de uno en uno y cada uno se borra antes de pedir el siguiente, menos
// los que esperan a los suyos; y si uno falla por otra cosa que no sea que ya no está, no se da
// por buena una foto a la que le falta.
//
// VISTO EN ROJO (2026-12-28) sin borrar los bytes, y tragándose el error.
func TestExportarConOtrasFotos(t *testing.T) {
	t.Parallel()
	fotos := map[string][]byte{"a": enPNG(t, cuadros(40, 20)), "b": enPNG(t, lisa(20, 20, 0, 50, 0, 255))}
	pedidas, prestados := []string{}, [][]byte{}
	falla := errors.New("no hay red")
	ctx := ConFotos(t.Context(), func(_ context.Context, id string) (Original, error) {
		if id == "rota" {
			return Original{}, falla
		}
		if fotos[id] == nil {
			return Original{}, domain.ErrNotFound
		}
		return Original{Orientacion: 6, Cargar: func(context.Context) ([]byte, error) {
			pedidas = append(pedidas, id)
			prestados = append(prestados, bytes.Clone(fotos[id]))
			return prestados[len(prestados)-1], nil
		}}, nil
	})
	carga := func(context.Context) ([]byte, error) { return enPNG(t, lisa(60, 60, 9, 9, 9, 255)), nil }
	exporta := func(ctx context.Context, pasos ...domain.Paso) (*image.NRGBA, error) {
		var out bytes.Buffer
		if err := Exportar(ctx, &out, carga, 1, domain.Receta{Version: 1, Pasos: pasos}, "png"); err != nil {
			return nil, err
		}
		m, err := png.Decode(&out)
		if err != nil {
			t.Fatal(err)
		}
		return NRGBA(m), nil
	}
	una := pasoImagen("a", map[string]float64{"ancho": 0.5})
	una.Edicion = []domain.Paso{pasoImagen("b", map[string]float64{"ancho": 0.25})}
	m, err := exporta(ctx, una, pasoImagen("nadie", nil))
	if err != nil {
		t.Fatal(err)
	}
	// Derecha con su orientación, la foto mide 20×40: su esquina de arriba a la izquierda es la
	// de abajo a la izquierda del fichero, y el marco le da 30 de ancho y 60 de alto.
	for p, bien := range map[image.Point]color.NRGBA{
		{17, 3}: {B: 200, A: 255}, {42, 3}: {R: 200, A: 255}, {17, 57}: {200, 200, 200, 255}, {30, 30}: {G: 50, A: 255}, {5, 5}: {9, 9, 9, 255},
	} {
		if c := m.NRGBAAt(p.X, p.Y); c != bien {
			t.Errorf("en %v hay %v y tocaba %v", p, c, bien)
		}
	}
	if !slices.Equal(pedidas, []string{"a", "b"}) {
		t.Errorf("ha pedido %v", pedidas)
	}
	for i, b := range prestados {
		if !bytes.Equal(b, make([]byte, len(b))) {
			t.Errorf("no ha borrado los bytes de la %d", i)
		}
	}
	if _, err := exporta(ctx, pasoImagen("rota", nil)); !errors.Is(err, falla) {
		t.Errorf("sin red da %v", err)
	}
	if _, err := exporta(t.Context(), una); !errors.Is(err, ErrSinFotos) {
		t.Errorf("sin decir de dónde salen da %v", err)
	}
	oculta := una
	oculta.Oculto = true
	if _, err := exporta(t.Context(), oculta); err != nil {
		t.Errorf("la que no se ve no hay que traerla: %v", err)
	}
	defer func(antes int) { maxEsperando = antes }(maxEsperando)
	maxEsperando = 10
	pedidas = nil
	if otraVez, err := exporta(ctx, una); err != nil || !bytes.Equal(otraVez.Pix, m.Pix) || !slices.Equal(pedidas, []string{"a", "b", "a"}) {
		t.Errorf("la que pesa mucho no se suelta mientras se preparan las suyas: %v %v", pedidas, err)
	}
	fotos["a"] = []byte("esto no es una foto")
	if m, err := exporta(ctx, una); err != nil || m.NRGBAAt(17, 3) != (color.NRGBA{9, 9, 9, 255}) {
		t.Errorf("la que no se puede abrir es como la que no está: %v", err)
	}
}

// Con los lienzos en disco, lo que se guarda de cada foto también va allí, y el resultado es el
// mismo; y las miniaturas piden cada una al tamaño al que se ve.
//
// VISTO EN ROJO (2026-12-28) sin pasar las preparadas por el almacén.
func TestLasOtrasFotosCabenEnElServicio(t *testing.T) {
	t.Parallel()
	grande := alAzar(600, 400, 5)
	ctx := ConFotos(t.Context(), enLaMesa(map[string]image.Image{"a": grande}))
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{pasoImagen("a", map[string]float64{"angulo": 10, "ancho": 0.8})}}
	src := enPNG(t, lisa(500, 500, 9, 9, 9, 255))
	bien, err := Imagen(ctx, src, 1, r)
	if err != nil {
		t.Fatal(err)
	}
	o := otrasDe(ConLienzosEnDisco(ctx, 1000))
	defer o.cerrar()
	m, err := o.pintar(ctx, Original{Bytes: src, Orientacion: 1}, r, func(int, int) int { return 0 })
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(NRGBA(m).Pix, NRGBA(bien).Pix) {
		t.Error("en disco no da lo mismo")
	}
	if len(o.soltar) != 1 || o.lienzos.vivos != 0 {
		t.Errorf("la preparada se queda en memoria: %d lienzos, %d bytes", len(o.soltar), o.lienzos.vivos)
	}
	if l := ladosDe(o); !slices.Equal(l, []int{400}) {
		t.Errorf("la guarda a %d, y se ve a 400", l)
	}

	// De una foto girada cuentan las medidas ya derecha: este marco es de 50×100.
	o = otrasDe(ctx)
	r.Pasos = []domain.Paso{{Tipo: domain.PasoAplicar, Foto: "a", Params: map[string]float64{"encaje": 1, "espacio": 0}}}
	if _, err := o.pintar(ctx, Original{Bytes: enPNG(t, lisa(100, 50, 9, 9, 9, 255)), Orientacion: 6}, r, func(int, int) int { return 0 }); err != nil {
		t.Fatal(err)
	}
	if l := ladosDe(o); !slices.Equal(l, []int{150}) {
		t.Errorf("para llenar 100 de alto con una de 600×400 hacen falta 150, y la guarda a %d", l)
	}
}

func ladosDe(o *Otras) (lados []int) {
	for _, x := range o.hechas {
		for _, z := range x.a {
			lados = append(lados, z.img.Rect.Dx())
		}
	}
	return lados
}
