// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package render

import (
	"bytes"
	"context"
	"image"
	"maps"
	"math"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/miniatura"
	domain "git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Lo que cuesta pintar una receta. El servicio lo hace de una en una, con 512 MB y una CPU:
// una receta que se pasa no es lenta, es una caída para todos.

func pasoTexto(tamanyo float64) domain.Paso {
	return domain.Paso{Tipo: domain.PasoTexto, Texto: "Hola", Params: map[string]float64{
		"x": 0.5, "y": 0.5, "tamanyo": tamanyo, "fuente": 0, "angulo": 0, "r": 1, "g": 0, "b": 0,
	}}
}

func pasoDe(tipo string, valor float64) domain.Paso {
	return domain.Paso{Tipo: tipo, Params: map[string]float64{"valor": valor}}
}

// TestPintarNoTocaLaFotoDePartida: las capas se pintan sobre la misma copia, y la de quien
// llama no es una de ellas (el editor nativo la guarda para el siguiente deslizador).
//
// VISTO EN ROJO (2026-12-28): con `nuestra` siempre a verdadero la cambia el primer caso.
func TestPintarNoTocaLaFotoDePartida(t *testing.T) {
	t.Parallel()
	nrgba := fotoDePrueba(64, 48)
	rgba := &image.RGBA{Pix: bytes.Clone(nrgba.Pix), Stride: nrgba.Stride, Rect: nrgba.Rect}
	for i := 3; i < len(rgba.Pix); i += 4 {
		rgba.Pix[i] = 255
	}
	antes, antesRGBA := bytes.Clone(nrgba.Pix), bytes.Clone(rgba.Pix)
	plana := domain.Paso{Tipo: domain.PasoPerspectiva, Params: map[string]float64{"vertical": 0, "horizontal": 0}}
	ojo := domain.Paso{Tipo: domain.PasoOjosRojos, Params: map[string]float64{"x": 0.5, "y": 0.5, "radio": 0.2}}
	for _, pasos := range [][]domain.Paso{
		{pasoDe(domain.PasoExposicion, 1)},
		{plana, pasoDe(domain.PasoExposicion, 1)},
		{ojo, pasoDe(domain.PasoClaridad, 1)},
	} {
		r := domain.Receta{Version: 1, Pasos: pasos}
		for _, src := range []image.Image{nrgba, rgba} {
			AplicarReceta(t.Context(), src, r)
			Capas(Fuente(src, r, Previa{}), r, src.Bounds().Size())
		}
		if !bytes.Equal(nrgba.Pix, antes) || !bytes.Equal(rgba.Pix, antesRGBA) {
			t.Fatalf("%v ha cambiado la foto de partida", pasos)
		}
	}
}

// TestCanceladaDejaDePintar: quien se va de una exportación deja libre el turno.
//
// VISTO EN ROJO (2026-12-28): sin mirar `ctx` en pintarCapas, la foto sale pintada.
func TestCanceladaDejaDePintar(t *testing.T) {
	t.Parallel()
	src := fotoDePrueba(64, 48)
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	ojo := domain.Paso{Tipo: domain.PasoOjosRojos, Params: map[string]float64{"x": 0.5, "y": 0.5, "radio": 0.25}}
	giro := domain.Paso{Tipo: domain.PasoGiro, Params: map[string]float64{"grados": 90}}
	m := NRGBA(AplicarReceta(ctx, src, domain.Receta{Version: 1, Pasos: []domain.Paso{ojo, giro, {Tipo: domain.PasoInvertir}, pasoTexto(0.5)}}))
	if m.Rect != src.Rect || !bytes.Equal(m.Pix, src.Pix) {
		t.Error("cancelada, sigue pintando")
	}
}

// TestUnTextoSoloGuardaLoQueOcupa: el plano es el trozo del marco con letras, y una letra
// mayor que el marco no pide más que él (en una foto alta y estrecha serían gigas).
//
// VISTO EN ROJO (2026-12-28): con el plano del tamaño del marco, el pequeño pesa 3 MB.
func TestUnTextoSoloGuardaLoQueOcupa(t *testing.T) {
	t.Parallel()
	if _, _, pesa := textoDe(sinParar, pasoTexto(0.05), 2000, 1500, 0); pesa == 0 || pesa > 60_000 {
		t.Errorf("un texto pequeño guarda %d bytes", pesa)
	}
	donde, _, pesa := textoDe(sinParar, pasoTexto(1), 40, 4000, 0)
	if pesa == 0 || pesa > 40*4000 {
		t.Errorf("uno mayor que el marco guarda %d bytes", pesa)
	}
	var c rgb
	if donde(&c, 0, 0) != 0 {
		t.Error("hay letras donde no las hay")
	}
}

// TestLasMiniaturasPartenDeLaFotoReducida: con capas, la receta se aplica a la foto al tamaño
// de la mayor derivada y sale lo mismo que aplicándola a la entera; con solo geometría, o si
// el recorte ya es menor, no se toca.
//
// VISTO EN ROJO (2026-12-28): sin contar el recorte la reduce a 160, y el marco se queda en 80.
func TestLasMiniaturasPartenDeLaFotoReducida(t *testing.T) {
	t.Parallel()
	src := image.NewNRGBA(image.Rect(0, 0, 640, 480))
	for y := range 480 {
		for x := range 640 {
			o := src.PixOffset(x, y)
			src.Pix[o], src.Pix[o+1], src.Pix[o+2], src.Pix[o+3] = uint8(60+x/5), uint8(60+y/4), uint8(90+40*math.Sin(float64(x+y)/40)), 255
		}
	}
	recorte := domain.Paso{Tipo: domain.PasoRecorte, Params: map[string]float64{"x": 0.25, "y": 0.1, "ancho": 0.5, "alto": 0.5}}
	pintada := pasoDe(domain.PasoExposicion, 1)
	pintada.Mascara = &domain.Mascara{Tipo: domain.MascaraRadial, Params: map[string]float64{"x": 0.5, "y": 0.4, "rx": 0.1, "ry": 0.1, "angulo": 0, "difuminado": 0.5}}
	r := domain.Receta{Version: 1, Pasos: []domain.Paso{recorte, pasoDe(domain.PasoClaridad, 0.5), pintada}}

	menor := reducidaPara(src, r, 160)
	if d := menor.Bounds().Dx(); d != 320 {
		t.Fatalf("la reduce a %d y tocaba 320", d)
	}
	a := NRGBA(AplicarReceta(t.Context(), menor, r))
	b := miniatura.Reducir(AplicarReceta(t.Context(), src, r), 160)
	if a.Rect != b.Rect {
		t.Fatalf("mide %v y tocaba %v", a.Rect, b.Rect)
	}
	suma := 0.0
	for i := range a.Pix {
		suma += math.Abs(float64(a.Pix[i]) - float64(b.Pix[i]))
	}
	if media := suma / float64(len(a.Pix)); media > 1.5 {
		t.Errorf("se separa %.2f niveles de media de aplicarla a la entera", media)
	}

	soloRecorte := domain.Receta{Version: 1, Pasos: []domain.Paso{recorte}}
	if reducidaPara(src, soloRecorte, 160) != image.Image(src) || reducidaPara(src, r, 400) != image.Image(src) || reducidaPara(src, r, 0) != image.Image(src) {
		t.Error("reduce cuando no toca")
	}
}

// TestLosLienzosQueNoCabenVanADisco: un grupo dentro de otro tiene dos lienzos vivos a la vez,
// y en el servicio no caben. Fuera de la memoria sale la misma foto, al píxel.
func TestLosLienzosQueNoCabenVanADisco(t *testing.T) {
	t.Parallel()
	const lienzo = 4 * 64 * 48
	a := &almacen{tope: lienzo}
	r := image.Rect(0, 0, 64, 48)
	_, soltar := a.nuevo(r)
	otro, soltarOtro := a.nuevo(r)
	if a.vivos != lienzo {
		t.Fatalf("hay %d bytes en memoria y caben %d", a.vivos, lienzo)
	}
	otro.Pix[len(otro.Pix)-1] = 7
	soltarOtro()
	soltar()
	if a.vivos != 0 {
		t.Fatalf("sin lienzos quedan %d bytes", a.vivos)
	}

	forma := domain.Paso{Tipo: domain.PasoForma, Params: map[string]float64{
		"figura": 1, "x": 0.1, "y": 0.1, "ancho": 0.6, "alto": 0.7, "grosor": 0, "r": 0.1, "g": 0.3, "b": 0.5,
	}, Efectos: []domain.Efecto{
		{Tipo: domain.EfectoSombra, Params: map[string]float64{"radio": 0.05, "distancia": 0.05, "angulo": 45, "opacidad": 1, "r": 0, "g": 0, "b": 0}},
		{Tipo: domain.EfectoDesenfoque, Params: map[string]float64{"radio": 0.05}},
	}}
	media := forma
	media.Params = map[string]float64{"interior": 0.4}
	maps.Copy(media.Params, forma.Params)
	grupo := domain.Paso{Tipo: domain.PasoGrupo, Mezcla: "multiplicar", Pasos: []domain.Paso{
		forma, pasoDe(domain.PasoClaridad, 1), {Tipo: domain.PasoGrupo, Params: map[string]float64{"opacidad": 0.5}, Pasos: []domain.Paso{media, {Tipo: domain.PasoInvertir}}},
	}}
	receta := domain.Receta{Version: 1, Pasos: []domain.Paso{grupo}}
	src := fotoDePrueba(64, 48)
	quiero := NRGBA(AplicarReceta(t.Context(), src, receta))
	if tengo := NRGBA(AplicarReceta(ConLienzosEnDisco(t.Context(), 0), src, receta)); !bytes.Equal(tengo.Pix, quiero.Pix) {
		t.Error("en disco sale otra foto")
	}
	if bytes.Equal(quiero.Pix, src.Pix) {
		t.Error("el grupo no pinta nada")
	}
}
