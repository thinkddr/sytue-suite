// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"image"
	"math"
	"testing"

	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

type numeros = map[string]float64

// pintada es una foto lisa gris de 200×120 con la receta encima, después de validarla.
func pintada(t *testing.T, pasos ...domain.Paso) *image.NRGBA {
	t.Helper()
	return pintadaEn(t, lisa(200, 120, 100, 100, 100, 255), pasos...)
}

func pintadaEn(t *testing.T, src *image.NRGBA, pasos ...domain.Paso) *image.NRGBA {
	t.Helper()
	r := domain.Receta{Version: 1, Pasos: pasos}
	if err := r.Valida(); err != nil {
		t.Fatal(err)
	}
	return NRGBA(AplicarReceta(t.Context(), src, r))
}

func lisa(w, h int, r, g, b, a uint8) *image.NRGBA {
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for o := 0; o < len(m.Pix); o += 4 {
		m.Pix[o], m.Pix[o+1], m.Pix[o+2], m.Pix[o+3] = r, g, b, a
	}
	return m
}

func colorEn(m *image.NRGBA, x, y int) [4]int {
	o := m.PixOffset(x, y)
	return [4]int{int(m.Pix[o]), int(m.Pix[o+1]), int(m.Pix[o+2]), int(m.Pix[o+3])}
}

func parecidos(a, b [4]int, margen int) bool {
	for i := range a {
		if a[i]-b[i] > margen || b[i]-a[i] > margen {
			return false
		}
	}
	return true
}

func mirar(t *testing.T, que string, m *image.NRGBA, x, y int, quiero [4]int) {
	t.Helper()
	if hay := colorEn(m, x, y); !parecidos(hay, quiero, 2) {
		t.Errorf("%s: en %d,%d hay %v y tocaba %v", que, x, y, hay, quiero)
	}
}

// cuadro es un rectángulo rojo de 100×60 en el centro.
func cuadro(params numeros) domain.Paso {
	p := numeros{"figura": 0, "x": 0.25, "y": 0.25, "ancho": 0.5, "alto": 0.5, "grosor": 0, "r": 1, "g": 0, "b": 0}
	for n, v := range params {
		p[n] = v
	}
	return domain.Paso{Tipo: domain.PasoForma, Params: p}
}

func relleno(r, g, b float64) domain.Paso {
	return domain.Paso{Tipo: domain.PasoRelleno, Params: numeros{"r": r, "g": g, "b": b}}
}

func grupo(mezcla string, dentro ...domain.Paso) domain.Paso {
	return domain.Paso{Tipo: domain.PasoGrupo, Mezcla: mezcla, Pasos: dentro}
}

// VISTO EN ROJO (2026-12-28): sin el `Mezcla == ""` de «deja», el grupo que pasa aísla la
// exposición y la foto no se aclara.
func TestUnGrupoDejaPasarOAisla(t *testing.T) {
	t.Parallel()
	luz := pasoDe(domain.PasoExposicion, 1)
	sueltas := pintada(t, cuadro(nil), luz, desenfoque(0.02))
	juntas := pintada(t, grupo("", cuadro(nil), luz, desenfoque(0.02)))
	if !bytes.Equal(sueltas.Pix, juntas.Pix) {
		t.Error("un grupo que deja pasar no pinta lo mismo que sus capas sueltas")
	}

	medio := grupo("", luz)
	medio.Params = numeros{"opacidad": 0.5}
	mirar(t, "a media opacidad", pintada(t, medio), 5, 5, [4]int{150, 150, 150, 255})

	m := pintada(t, grupo(domain.MezclaNormal, cuadro(numeros{"r": 0.5}), luz))
	mirar(t, "aislado, fuera", m, 5, 5, [4]int{100, 100, 100, 255})
	mirar(t, "aislado, dentro", m, 100, 60, [4]int{255, 0, 0, 255})

	// Lo de dentro se funde entre sí antes de fundirse con la foto.
	m = pintada(t, grupo("multiplicar", cuadro(nil), cuadro(numeros{"r": 0.5, "g": 0.5, "b": 0.5})))
	mirar(t, "fundido de una vez", m, 100, 60, [4]int{50, 50, 50, 255})
	mirar(t, "fundido de una vez, fuera", m, 5, 5, [4]int{100, 100, 100, 255})
}

func desenfoque(r float64) domain.Paso {
	return domain.Paso{Tipo: domain.PasoDesenfoque, Params: numeros{"radio": r}}
}

// VISTO EN ROJO (2026-12-28): con `fija` a falso en compuesta, el relleno tapa la foto entera;
// y sin saltar las recortadas de una oculta, sale suelto.
func TestUnaCapaRecortadaSoloSeVeEnLaDeDebajo(t *testing.T) {
	t.Parallel()
	azul := relleno(0, 0, 1)
	azul.Recorta = true
	otra := relleno(0, 1, 0)
	otra.Recorta, otra.Params["opacidad"] = true, 0.5
	// Una elipse, para mirar fuera de ella y dentro de lo que ocupa.
	m := pintada(t, cuadro(numeros{"figura": 1}), azul, otra)
	mirar(t, "dentro", m, 100, 60, [4]int{0, 128, 128, 255})
	mirar(t, "en la esquina", m, 54, 33, [4]int{100, 100, 100, 255})
	mirar(t, "fuera", m, 5, 5, [4]int{100, 100, 100, 255})

	oculta := cuadro(nil)
	oculta.Oculto = true
	mirar(t, "la base oculta esconde las suyas", pintada(t, oculta, azul), 100, 60, [4]int{100, 100, 100, 255})
	mirar(t, "sin base es una capa cualquiera", pintada(t, azul), 5, 5, [4]int{0, 0, 255, 255})

	// Un ajuste recortado solo cambia la de debajo; y recortado A un ajuste, donde él se nota.
	luz := pasoDe(domain.PasoExposicion, 1)
	luz.Recorta = true
	m = pintada(t, cuadro(numeros{"r": 0.2, "g": 0.2, "b": 0.2}), luz)
	mirar(t, "ajuste, dentro", m, 100, 60, [4]int{102, 102, 102, 255})
	mirar(t, "ajuste, fuera", m, 5, 5, [4]int{100, 100, 100, 255})
	base := domain.Paso{Tipo: domain.PasoInvertir}
	base.Mascara = &domain.Mascara{Tipo: domain.MascaraLineal, Params: numeros{"x0": 0.49, "y0": 0, "x1": 0.51, "y1": 0}}
	m = pintada(t, base, luz)
	mirar(t, "sobre un ajuste, donde se nota", m, 5, 5, [4]int{255, 255, 255, 255})
	mirar(t, "sobre un ajuste, donde no", m, 195, 5, [4]int{100, 100, 100, 255})
}

// VISTO EN ROJO (2026-12-28): sin la clase `borra`, el cuadro sale pintado y opaco.
func TestLaTransparenciaSeCompone(t *testing.T) {
	t.Parallel()
	goma := cuadro(nil)
	goma.Mezcla = "borrar"
	m := pintada(t, goma)
	mirar(t, "borrado", m, 100, 60, [4]int{100, 100, 100, 0})
	mirar(t, "sin borrar", m, 5, 5, [4]int{100, 100, 100, 255})

	clara := relleno(0, 0, 1)
	clara.Params["opacidad"] = 0.5
	mirar(t, "encima de lo borrado", pintada(t, goma, clara), 100, 60, [4]int{0, 0, 255, 128})

	// Sobre una foto con transparencia: poner tapa el hueco, ajustar no, y desenfocar no trae
	// el color de lo que no se ve.
	hueca := lisa(200, 120, 0, 255, 0, 0)
	for y := range 120 {
		for x := 100; x < 200; x++ {
			copy(hueca.Pix[hueca.PixOffset(x, y):], []uint8{200, 0, 0, 255})
		}
	}
	mirar(t, "poner en un hueco", pintadaEn(t, copia(hueca), clara), 5, 5, [4]int{0, 0, 255, 128})
	mirar(t, "ajustar un hueco", pintadaEn(t, copia(hueca), pasoDe(domain.PasoExposicion, 1)), 5, 5, [4]int{0, 255, 0, 0})
	m = pintadaEn(t, copia(hueca), desenfoque(0.05))
	if c := colorEn(m, 97, 60); c[1] > 3 || c[3] < 60 || c[3] > 128 {
		t.Errorf("el borde desenfocado de un hueco: %v", c)
	}
}

func efecto(tipo string, params numeros) domain.Efecto {
	p := numeros{"r": 0, "g": 1, "b": 0, "opacidad": 1}
	for n, v := range params {
		p[n] = v
	}
	return domain.Efecto{Tipo: tipo, Params: p}
}

func conEfectos(params numeros, efectos ...domain.Efecto) domain.Paso {
	p := cuadro(params)
	p.Efectos = efectos
	return p
}

// El cuadro va de 50,30 a 150,90, y 0,05 del lado largo son diez píxeles.
//
// VISTO EN ROJO (2026-12-28): sin margenDe, el contorno de fuera se corta; sin la silueta
// entera en porDentro, con el interior a cero desaparece también el contorno.
func TestLosEfectosSalenDeLaSilueta(t *testing.T) {
	t.Parallel()
	const (
		dentro = 53 // a tres píxeles del borde, por dentro
		fuera  = 46
	)
	rojo, verde, gris := [4]int{255, 0, 0, 255}, [4]int{0, 255, 0, 255}, [4]int{100, 100, 100, 255}
	for i, sitio := range [][2][4]int{{rojo, verde}, {verde, verde}, {verde, gris}} {
		m := pintada(t, conEfectos(nil, efecto(domain.EfectoContorno, numeros{"radio": 0.06, "alineacion": float64(i)})))
		mirar(t, "contorno, por dentro", m, dentro, 60, sitio[0])
		mirar(t, "contorno, por fuera", m, fuera, 60, sitio[1])
		mirar(t, "contorno, en el centro", m, 100, 60, rojo)
		mirar(t, "contorno, lejos", m, 20, 60, gris)
	}
	hueco := pintada(t, conEfectos(numeros{"interior": 0}, efecto(domain.EfectoContorno, numeros{"radio": 0.06, "alineacion": 1})))
	mirar(t, "interior a cero", hueco, 100, 60, gris)
	mirar(t, "interior a cero, el contorno", hueco, dentro, 60, verde)

	// De dos iguales, el primero de la lista queda encima.
	azul := efecto(domain.EfectoContorno, numeros{"radio": 0.03, "alineacion": 0, "g": 0, "b": 1})
	m := pintada(t, conEfectos(nil, azul, efecto(domain.EfectoContorno, numeros{"radio": 0.06, "alineacion": 0})))
	mirar(t, "dos contornos, el de encima", m, 47, 60, [4]int{0, 0, 255, 255})
	mirar(t, "dos contornos, el de debajo", m, 40, 60, verde)

	m = pintada(t, conEfectos(nil, efecto(domain.EfectoColor, nil)))
	mirar(t, "color encima", m, 100, 60, verde)
	mirar(t, "color encima, fuera", m, fuera, 60, gris)

	m = pintada(t, conEfectos(nil, efecto(domain.EfectoSombra, numeros{"radio": 0, "distancia": 0.05, "angulo": 0})))
	mirar(t, "sombra a la derecha", m, 155, 60, verde)
	mirar(t, "sombra, a la izquierda no", m, fuera, 60, gris)
	mirar(t, "sombra, debajo de la capa", m, 100, 60, rojo)

	m = pintada(t, conEfectos(nil, efecto(domain.EfectoSombraInterior, numeros{"radio": 0, "distancia": 0.05, "angulo": 0})))
	mirar(t, "sombra interior", m, dentro, 60, verde)
	mirar(t, "sombra interior, al otro lado no", m, 145, 60, rojo)

	m = pintada(t, conEfectos(nil, efecto(domain.EfectoResplandor, numeros{"radio": 0.06, "intensidad": 1})))
	mirar(t, "resplandor duro", m, fuera, 60, verde)
	m = pintada(t, conEfectos(nil, efecto(domain.EfectoResplandor, numeros{"radio": 0.06})))
	if c := colorEn(m, 49, 60); c[1] <= 110 || c[1] >= 250 {
		t.Errorf("un resplandor blando se apaga poco a poco, y junto al borde hay %v", c)
	}

	m = pintada(t, conEfectos(nil, domain.Efecto{Tipo: domain.EfectoDegradado, Params: numeros{
		"modo": 0, "angulo": 0, "opacidad": 1, "r0": 0, "g0": 0, "b0": 0, "o0": 1, "r1": 1, "g1": 1, "b1": 1, "o1": 1,
	}}))
	mirar(t, "degradado, mide lo que la capa", m, 100, 60, [4]int{128, 128, 128, 255})
	mirar(t, "degradado, al principio", m, 52, 60, [4]int{6, 6, 6, 255})

	m = pintada(t, conEfectos(nil, domain.Efecto{Tipo: domain.EfectoDesenfoque, Params: numeros{"radio": 0.05}}))
	if a, b := colorEn(m, 47, 60), colorEn(m, 100, 60); a[0] < 110 || a[0] > 200 || b[0] < 250 {
		t.Errorf("desenfocar la capa: fuera %v, en medio %v", a, b)
	}
	m = pintada(t, conEfectos(nil, domain.Efecto{Tipo: domain.EfectoDesenfoque, Params: numeros{"radio": 0.05, "conserva": 1}}))
	mirar(t, "desenfocar sin tocar el borde", m, 47, 60, gris)
}

// La luz viene de la izquierda: ese lado se aclara, el otro se oscurece y el llano no cambia.
//
// VISTO EN ROJO (2026-12-28): con las normales del revés se aclara el lado contrario.
func TestElBiselSeIluminaPorSuLado(t *testing.T) {
	t.Parallel()
	q := numeros{
		"radio": 0.05, "profundidad": 1, "angulo": 180, "elevacion": 30, "opacidad": 1,
		"r0": 1, "g0": 1, "b0": 1, "o0": 1, "r1": 0, "g1": 0, "b1": 0, "o1": 1,
	}
	gris := numeros{"r": 0.5, "g": 0.5, "b": 0.5}
	for modo, x := range []int{55, 45, 53, 55} {
		q["modo"] = float64(modo)
		m := pintada(t, conEfectos(gris, domain.Efecto{Tipo: domain.EfectoBisel, Params: q}))
		base := 128
		if modo == 1 {
			base = 100
		}
		a, b := colorEn(m, x, 60)[0], colorEn(m, 199-x, 60)[0]
		if a < base+15 || b > base-15 {
			t.Errorf("modo %d: del lado de la luz %d y del otro %d, con %d de base", modo, a, b, base)
		}
		mirar(t, "bisel, el llano", m, 100, 60, [4]int{128, 128, 128, 255})
	}
	m := pintada(t, conEfectos(gris, domain.Efecto{Tipo: domain.EfectoRelieve, Params: numeros{
		"radio": 0.05, "profundidad": 1, "angulo": 180, "elevacion": 45, "ambiente": 0.3, "difusa": 1, "especular": 0,
		"brillo": 20, "opacidad": 1, "r": 1, "g": 1, "b": 1,
	}}))
	if a, b, c := colorEn(m, 55, 60)[0], colorEn(m, 100, 60)[0], colorEn(m, 144, 60)[0]; a <= b || b <= c {
		t.Errorf("3D: de izquierda a derecha %d, %d, %d", a, b, c)
	}
}

func parte(op string, x, y, r float64) domain.Mascara {
	return domain.Mascara{Tipo: domain.MascaraRadial, Op: op, Params: numeros{"x": x, "y": y, "rx": r, "ry": r, "angulo": 0, "difuminado": 0}}
}

// VISTO EN ROJO (2026-12-28): con todas sumando, restar y cortar pintan el segundo círculo.
func TestUnaMascaraCompuestaJuntaSusPartes(t *testing.T) {
	t.Parallel()
	// Dos círculos de 40 px que se cruzan en el centro: solo A, los dos, solo B, ninguno.
	sitios := [4]int{70, 100, 130, 10}
	for _, c := range []struct {
		op   string
		tapa [4]bool
	}{
		{"", [4]bool{true, true, true, false}},
		{domain.OpRestar, [4]bool{true, false, false, false}},
		{domain.OpCortar, [4]bool{false, true, false, false}},
		{domain.OpXor, [4]bool{true, false, true, false}},
	} {
		p := relleno(1, 1, 1)
		p.Mascara = &domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{parte("", 0.4, 0.5, 0.2), parte(c.op, 0.6, 0.5, 0.2)}}
		m := pintada(t, p)
		for i, x := range sitios {
			if hay := colorEn(m, x, 60)[0] > 200; hay != c.tapa[i] {
				t.Errorf("%q: en %d tapa %v", c.op, x, hay)
			}
		}
	}
	p := relleno(1, 1, 1)
	oculta := parte("", 0.4, 0.5, 0.2)
	oculta.Oculta = true
	p.Mascara = &domain.Mascara{Tipo: domain.MascaraCompuesta, Partes: []domain.Mascara{oculta, parte("", 0.6, 0.5, 0.2)}}
	mirar(t, "una parte oculta", pintada(t, p), 70, 60, [4]int{100, 100, 100, 255})
}

func TestLoQueSeLeHaceAUnaMascara(t *testing.T) {
	t.Parallel()
	con := func(k domain.Mascara) domain.Paso {
		p := relleno(1, 1, 1)
		p.Mascara = &k
		return p
	}
	k := parte("", 0.5, 0.5, 0.2)
	k.Params["densidad"] = 0.5
	m := pintada(t, con(k))
	mirar(t, "densidad, dentro", m, 100, 60, [4]int{255, 255, 255, 255})
	mirar(t, "densidad, fuera", m, 5, 5, [4]int{178, 178, 178, 255})

	k = parte("", 0.5, 0.5, 0.2)
	k.Params["suavizado"] = 1
	m = pintada(t, con(k))
	if a := colorEn(m, 60, 60)[0]; a < 130 || a > 230 {
		t.Errorf("suavizada, en su borde hay %d", a)
	}

	canal := domain.Mascara{Tipo: domain.MascaraCanal, Params: numeros{"canal": 1}, Puntos: []float64{0, 1, 0.5, 0, 1, 0}}
	m = pintada(t, cuadro(nil), con(canal))
	mirar(t, "canal con curva: el rojo del cuadro no", m, 100, 60, [4]int{255, 0, 0, 255})
	if a := colorEn(m, 5, 5)[0]; a < 105 {
		t.Errorf("canal con curva: donde hay menos rojo se nota, y hay %d", a)
	}

	// La banda se queda con el borde del cuadro y no con lo llano.
	banda := domain.Mascara{Tipo: domain.MascaraBanda, Params: numeros{"fino": 0, "grueso": 0.05, "cantidad": 10}}
	m = pintada(t, cuadro(nil), con(banda))
	mirar(t, "banda, en lo llano", m, 5, 5, [4]int{100, 100, 100, 255})
	if a := colorEn(m, 51, 60); a[1] < 100 {
		t.Errorf("banda, en el borde hay %v", a)
	}
}

// Una máscara redonda sobre un cuadrado de la foto acaba con su forma.
//
// VISTO EN ROJO (2026-12-28): sin `refinado`, la esquina se queda sin tapar.
func TestRefinarPegaLaMascaraALaFoto(t *testing.T) {
	t.Parallel()
	foto := pintada(t, cuadro(numeros{"r": 1, "g": 1, "b": 1}))
	k := parte("", 0.5, 0.5, 0.27)
	k.Params["ry"] = 0.16
	tapa := func(refinado float64) [4]int {
		c := k
		c.Params = numeros{"refinado": refinado}
		for n, v := range k.Params {
			c.Params[n] = v
		}
		p := relleno(1, 0, 0)
		p.Mascara = &c
		m := pintadaEn(t, foto, p)
		return [4]int{colorEn(m, 53, 33)[1], colorEn(m, 100, 60)[1], colorEn(m, 46, 60)[1], 0}
	}
	antes, despues := tapa(0), tapa(1)
	if antes[0] < 250 || antes[2] > 5 {
		t.Fatalf("la prueba no parte de donde debía: %v", antes)
	}
	if despues[0] > 128 || despues[1] > 30 || despues[2] < 60 {
		t.Errorf("la esquina, el centro y lo de fuera quedan en %v", despues)
	}
}

func TestLaFusionMiraLosTonos(t *testing.T) {
	t.Parallel()
	foto := lisa(200, 120, 220, 220, 220, 255)
	for y := range 120 {
		for x := range 100 {
			copy(foto.Pix[foto.PixOffset(x, y):], []uint8{30, 30, 30})
		}
	}
	p := relleno(1, 0, 0)
	p.Fusion = &domain.Fusion{Rangos: []domain.Rango{{Fondo: []float64{0, 0, 0.5, 0, 0.6, 1, 1, 1}}}}
	m := pintadaEn(t, foto, p)
	mirar(t, "fondo oscuro", m, 5, 5, [4]int{30, 30, 30, 255})
	mirar(t, "fondo claro", m, 150, 5, [4]int{255, 0, 0, 255})
	p.Fusion = &domain.Fusion{Rangos: []domain.Rango{{Canal: 1, Capa: []float64{0, 1, 1, 0}}}}
	mirar(t, "por su propio rojo", pintadaEn(t, foto, p), 150, 5, [4]int{220, 220, 220, 255})

	blanco := relleno(1, 1, 1)
	blanco.Params["opacidad"] = 0.5
	blanco.Fusion = &domain.Fusion{Gamma: 1}
	mirar(t, "en luz lineal", pintadaEn(t, lisa(200, 120, 0, 0, 0, 255), blanco), 5, 5, [4]int{186, 186, 186, 255})

	// Una cobertura en escalón quita los bordes a medias.
	redondo := cuadro(numeros{"figura": 1, "r": 1, "g": 1, "b": 1})
	redondo.Fusion = &domain.Fusion{Cobertura: []float64{0.49, 0, 0.5, 1}}
	m = pintadaEn(t, lisa(200, 120, 0, 0, 0, 255), redondo)
	for o := 0; o < len(m.Pix); o += 4 {
		if v := m.Pix[o]; v > 2 && v < 253 {
			t.Fatalf("con la cobertura en escalón queda un borde a medias: %d", v)
		}
	}
}

func TestLasDistanciasSonLasDeVerdad(t *testing.T) {
	t.Parallel()
	p := planoDe(image.Rect(0, 0, 40, 30), ladoPlano)
	dentro := func(i, j int) bool { return (i-15)*(i-15)+(j-14)*(j-14) < 49 || i > 33 }
	p.llenar(func(i, j int) float64 {
		if dentro(i, j) {
			return 1
		}
		return 0
	})
	d := p.distancias()
	for j := range 30 {
		for i := range 40 {
			cerca := math.Inf(1)
			for v := range 30 {
				for u := range 40 {
					if dentro(u, v) != dentro(i, j) {
						cerca = min(cerca, math.Hypot(float64(u-i), float64(v-j)))
					}
				}
			}
			if dentro(i, j) {
				cerca = -cerca
			}
			if hay := float64(d.v[j*40+i]); math.Abs(hay-cerca) > 1e-3 {
				t.Fatalf("en %d,%d sale %g y son %g", i, j, hay, cerca)
			}
		}
	}
}

// La previa pinta una copia reducida: grupos, recortes y efectos caen en el mismo sitio.
func TestLasCompuestasEnUnaCopiaReducida(t *testing.T) {
	t.Parallel()
	foto := lisa(1200, 720, 100, 100, 100, 255)
	azul := relleno(0, 0, 1)
	azul.Recorta = true
	azul.Mascara = &domain.Mascara{Tipo: domain.MascaraLineal, Params: numeros{"x0": 0.4, "y0": 0, "x1": 0.6, "y1": 0}}
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{
		conEfectos(nil, efecto(domain.EfectoSombra, numeros{"radio": 0.03, "distancia": 0.02, "angulo": 45}), efecto(domain.EfectoContorno, numeros{"radio": 0.01, "alineacion": 0})),
		azul,
		grupo("trama", cuadro(numeros{"figura": 1, "r": 0.3, "x": 0.6})),
	}}
	grande, chica := NRGBA(Capas(foto, r, foto.Rect.Size())), NRGBA(Capas(lisa(200, 120, 100, 100, 100, 255), r, foto.Rect.Size()))
	distintos := 0
	for y := range 120 {
		for x := range 200 {
			if !parecidos(colorEn(chica, x, y), colorEn(grande, 6*x+3, 6*y+3), 12) {
				distintos++
			}
		}
	}
	if distintos > 600 { // los bordes, que caen a mitad de un píxel de la copia
		t.Errorf("la copia y la grande no coinciden en %d de 24000 píxeles", distintos)
	}
}
