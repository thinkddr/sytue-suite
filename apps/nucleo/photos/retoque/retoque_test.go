// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package retoque

import (
	"encoding/json"
	"image"
	"maps"
	"os"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

type mandos = map[string]float64

type casos struct {
	Desde  []struct{ Origen, P, Desfase, Pivote Punto }
	Params []struct {
		Tipo           model.TipoPaso
		Mandos, Params mandos
		Pivote         *Punto
	}
	Sitios []struct {
		Mandos   mandos
		P, Queda Punto
	}
	Parches []struct {
		Paso, Queda model.Paso
		D           Punto
		Copiando    bool
	}
	Cogidos []struct {
		En    Punto
		Tipo  model.TipoPaso
		Radio float64
		Si    bool
	}
	Mismos []struct {
		A, B model.Paso
		Si   bool
	}
	Dentro []struct {
		Radio           float64
		Puntos, Recorte []float64
		Medias, Motas   bool
		Todo            bool
		Si              bool
	}
}

// Los mismos que pasa `editor/catalogo-retoque.test.ts`.
// VISTO EN ROJO (2026-12-29) cada uno, rompiendo a mano lo que mira, aquí y en la web.
func TestLosCasosDeLaWeb(t *testing.T) {
	var c casos
	crudo, err := os.ReadFile("testdata/retoque.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(crudo, &c); err != nil {
		t.Fatal(err)
	}
	for _, x := range c.Desde {
		if de := Desde(x.Origen, x.P); de.Desfase != x.Desfase || de.Pivote != x.Pivote {
			t.Errorf("de %v a %v sale %v", x.Origen, x.P, de)
		}
	}
	for _, x := range c.Params {
		if q := Params(deOficio(x.Mandos), x.Tipo, x.Pivote); !maps.Equal(q, x.Params) {
			t.Errorf("%s con %v: %v, y no %v", x.Tipo, x.Mandos, q, x.Params)
		}
	}
	for _, x := range c.Sitios {
		q := Sitio(deOficio(x.Mandos), x.P, Copiando{Punto{0.2, 0.1}, Punto{0.25, 0.5}}, 400, 300)
		if q = (Punto{redondeado(q[0]), redondeado(q[1])}); q != x.Queda {
			t.Errorf("con %v, lo de %v sale de %v, y no de %v", x.Mandos, x.P, q, x.Queda)
		}
	}
	for _, x := range c.Parches {
		antes := canonico(x.Paso)
		if q := canonico(Llevado(x.Paso, x.D, x.Copiando)); q != canonico(x.Queda) {
			t.Errorf("llevado %v:\n %s\n y no %s", x.D, q, canonico(x.Queda))
		}
		if canonico(x.Paso) != antes {
			t.Error("ha tocado el de partida")
		}
	}
	for _, x := range c.Cogidos {
		p := c.Parches[0].Paso.Clonar()
		p.Params["dx"], p.Mascara.Trazos[0].Radio = 0.4, x.Radio
		if x.Tipo != "" {
			p.Tipo = x.Tipo
		}
		if si := EnElParche(p, x.En); si != x.Si {
			t.Errorf("%v (radio %v), en el parche: %v", x.En, x.Radio, si)
		}
	}
	for i, x := range c.Mismos {
		if si := Mismo(x.A, x.B); si != x.Si {
			t.Errorf("el %d es el mismo: %v", i, si)
		}
	}
	for _, x := range c.Dentro {
		// Cogida, la mitad derecha; a medias, con un agujero en medio o toda la foto.
		coge := image.NewAlpha(image.Rect(0, 0, 100, 50))
		for i := range coge.Pix {
			if agujero := x.Motas && i/100 >= 25 && i/100 < 27; (x.Todo || i%100 >= 50) && !agujero {
				coge.Pix[i] = 255
			}
			if x.Medias {
				coge.Pix[i] /= 2
			}
		}
		r := model.Receta{Version: 1}
		if q := x.Recorte; q != nil {
			r.Pasos = []model.Paso{{Tipo: model.PasoRecorte, Params: mandos{"x": q[0], "y": q[1], "ancho": q[2], "alto": q[3]}}}
		}
		if si := Dentro(coge, render.EncuadreDe(image.Pt(400, 200), r), model.Trazo{Radio: x.Radio, Puntos: x.Puntos}); si != x.Si {
			t.Errorf("%v (radio %v), dentro: %v", x.Puntos, x.Radio, si)
		}
	}
}

// deOficio son los mandos con lo que valen los que no se han tocado.
func deOficio(m mandos) mandos {
	todos := maps.Clone(deLoCopiado)
	maps.Copy(todos, m)
	return todos
}

func canonico(p model.Paso) string {
	return model.Receta{Version: 1, Pasos: []model.Paso{p}}.Canonica()
}

func TestUnTrazoMasVaEnElPincel(t *testing.T) {
	uno := model.Trazo{Radio: 0.1, Puntos: []float64{0.2, 0.4, 0.6, 0.2}}
	suelto := ConTrazo(model.Paso{Tipo: model.PasoDedo}, uno)
	recortado := ConTrazo(model.Paso{Tipo: model.PasoDedo, Mascara: &model.Mascara{
		Tipo: model.MascaraCompuesta, Partes: []model.Mascara{{Tipo: model.MascaraPincel, Trazos: []model.Trazo{uno}}, {Tipo: model.MascaraLuces, Op: model.OpCortar}},
	}}, uno)
	otro := ConTrazo(suelto, uno)
	if len(Pinceladas(suelto)) != 1 || len(Pinceladas(otro)) != 2 {
		t.Errorf("añadir otro toca el de partida: %v", suelto.Mascara)
	}
	if len(Pinceladas(suelto)) != 1 || len(Pinceladas(recortado)) != 2 || len(recortado.Mascara.Partes) != 2 {
		t.Errorf("salen %v y %v", suelto.Mascara, recortado.Mascara)
	}
	if c := Centro(Pinceladas(suelto)); redondeado(c[0]) != 0.4 || redondeado(c[1]) != 0.3 {
		t.Errorf("el centro es %v", c)
	}
	if c := Centro(nil); c != (Punto{0.5, 0.5}) {
		t.Errorf("el centro de nada es %v", c)
	}
}
