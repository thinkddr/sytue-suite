// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

// Los segundos que se guardan son los de la web: los vectores comunes.
func TestSegundosDeRecorteComoLaWeb(t *testing.T) {
	t.Parallel()
	crudo, err := os.ReadFile("../../../frontend/packages/office/test/vectores/diapos-medios.json")
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Segundos []struct{ De, A float64 }
	}
	if err := json.Unmarshal(crudo, &v); err != nil || len(v.Segundos) == 0 {
		t.Fatal("sin vectores", err)
	}
	for _, c := range v.Segundos {
		if got := SegundosDeRecorte(c.De); got != c.A {
			t.Errorf("SegundosDeRecorte(%v) = %v, quiero %v", c.De, got, c.A)
		}
	}
	for _, mal := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if got := SegundosDeRecorte(mal); got != 0 {
			t.Errorf("SegundosDeRecorte(%v) = %v", mal, got)
		}
	}
}

func modeloConRecortes() slidesModel {
	return slidesModel{Slides: []slideT{{ID: "s1", Boxes: []slideBox{
		{ID: "v", X: 10, Y: 10, W: 60, H: 50, Kind: "media", MediaType: "video", Src: mp4Falso, TrimStart: 1.5, TrimEnd: 2.25},
		{ID: "a", X: 10, Y: 70, W: 60, H: 12, Kind: "media", MediaType: "audio", Src: "https://media.example.eu/voz.mp3", TrimEnd: 3},
		{ID: "e", X: 10, Y: 85, W: 60, H: 12, Kind: "media", MediaType: "audio", Src: "https://media.example.eu/entero.mp3"},
	}}}}
}

// Lo que se quita de cada punta va y vuelve, y el fichero viaja entero.
func TestElRecorteDeUnMedioIdaYVuelta(t *testing.T) {
	t.Parallel()
	comprobar := func(formato string, m slidesModel) {
		t.Helper()
		b := m.Slides[0].Boxes
		if len(b) != 3 {
			t.Fatalf("%s: cajas = %d", formato, len(b))
		}
		for i, quiero := range modeloConRecortes().Slides[0].Boxes {
			if b[i].TrimStart != quiero.TrimStart || b[i].TrimEnd != quiero.TrimEnd || b[i].Src != quiero.Src {
				t.Errorf("%s, caja %d: %v–%v de %.40q", formato, i, b[i].TrimStart, b[i].TrimEnd, b[i].Src)
			}
		}
	}
	data := exportarPptx(t, jsonDe(t, modeloConRecortes()))
	diapo := zipParts(t, data)["ppt/slides/slide1.xml"]
	mustContain(t, "vídeo", diapo, `<p14:trim st="1500" end="2250"/></p14:media>`)
	mustContain(t, "audio enlazado", diapo, `<p14:trim end="3000"/></p14:media>`)
	if n := strings.Count(diapo, "<p14:media "); n != 2 {
		t.Errorf("%d p14:media: el enlazado sin recortar no lo necesita", n)
	}
	comprobar("pptx", reimportar(t, "recorte.pptx", data))

	data = exportarOdp(t, jsonDe(t, modeloConRecortes()))
	mustContain(t, "odp", zipParts(t, data)["content.xml"], `<draw:param draw:name="SytueTrimStart" draw:value="1.5"/><draw:param draw:name="SytueTrimEnd" draw:value="2.25"/>`)
	comprobar("odp", reimportar(t, "recorte.odp", data))
}

// Un fichero ajeno: milisegundos con decimales, y lo que no es un número no recorta.
func TestSegundosP14(t *testing.T) {
	t.Parallel()
	for ms, quiero := range map[string]float64{"2480.7": 2.481, "": 0, "-5": 0, "nada": 0, "NaN": 0, "1e400": 0} {
		if got := segundosP14(ms); got != quiero {
			t.Errorf("segundosP14(%q) = %v, quiero %v", ms, got, quiero)
		}
	}
}
