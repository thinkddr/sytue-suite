// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// TestSoloUnaPistaPorDefecto: `withTrack` y `withoutTrack`. La primera lo es, cambiar la de un
// idioma no la duplica, y si se quita la de por defecto pasa a serlo la primera.
func TestSoloUnaPistaPorDefecto(t *testing.T) {
	ver := func(ps []Pista) string {
		var b strings.Builder
		for _, p := range ps {
			b.WriteString(p.Idioma)
			if cierto(p.Defecto) {
				b.WriteByte('*')
			}
			b.WriteByte(' ')
		}
		return b.String()
	}
	ps := ConPista(nil, Pista{Idioma: "es", VTT: "1"})
	ps = ConPista(ps, Pista{Idioma: "en", VTT: "2"})
	if got := ver(ps); got != "es* en " {
		t.Fatalf("pistas: %s", got)
	}
	ps = ConPista(ps, Pista{Idioma: "es", VTT: "3"})
	if got := ver(ps); got != "en es* " || ps[1].VTT != "3" {
		t.Errorf("al cambiar la de es: %s", got)
	}
	if got := ver(SinPista(ps, "es")); got != "en* " {
		t.Errorf("al quitar la de por defecto: %s", got)
	}
	if SinPista(ps[:1], "en") != nil {
		t.Error("sin pistas no queda el campo")
	}
}

// TestAnadirSubtitulosDiceQueFalla: el idioma sale del campo o del nombre del fichero; lo que no
// es WebVTT no entra; y la séptima pista tampoco.
func TestAnadirSubtitulosDiceQueFalla(t *testing.T) {
	const vtt = "WEBVTT\r\n\r\n00:00.000 --> 00:01.000\r\nHola\r\n"
	fyne.DoAndWait(func() {
		e, _, _ := montar(t, `{"slides":[{"id":"a","boxes":[{"id":"v","kind":"media","mediaType":"video",`+
			`"src":"https://sytue.eu/v.mp4","html":"","x":10,"y":10,"w":40,"h":40}]}]}`)
		e.SeleccionarSolo("v")
		pistas := func() []Pista { return e.m.caja(0, "v").Pistas }
		e.idiomaPista = "no es un idioma"
		e.añadirSubtitulos("v", "clip.vtt", []byte(vtt))
		if len(pistas()) != 0 || avisosCon(e, e.t("slides.subs.badLang")) != 1 {
			t.Error("sin idioma no se añade, y se dice")
		}
		e.añadirSubtitulos("v", "clip.en-gb.vtt", []byte(vtt))
		if ps := pistas(); len(ps) != 1 || ps[0].Idioma != "en-GB" || strings.Contains(ps[0].VTT, "\r") || !cierto(ps[0].Defecto) {
			t.Fatalf("pistas: %+v", ps)
		}
		e.idiomaPista = "es"
		e.añadirSubtitulos("v", "clip.vtt", []byte("1\n00:00:00,000 --> 00:00:01,000\nHola\n"))
		e.añadirSubtitulos("v", "clip.vtt", []byte("WEBVTT\n"+strings.Repeat("a", maxVTT)))
		e.añadirSubtitulos("v", "clip.vtt", []byte("WEBVTT\n\n\xff\xfe")) // su aviso espera en la cola: solo se ven tres
		if len(pistas()) != 1 || avisosCon(e, e.t("slides.subs.invalid")) == 0 || avisosCon(e, e.t("slides.subs.tooBig")) != 1 {
			t.Errorf("un .srt, uno que no es texto o uno enorme no entran: %d pistas", len(pistas()))
		}
		for _, id := range []string{"es", "fr", "de", "it", "pt", "ca"} {
			e.idiomaPista = id
			e.añadirSubtitulos("v", "x.vtt", []byte(vtt))
		}
		if len(pistas()) != MaxPistas {
			t.Errorf("hay %d pistas y caben %d", len(pistas()), MaxPistas)
		}
		e.añadirSubtitulos("borrada", "x.vtt", []byte(vtt)) // se borró con el selector abierto
	})
}

// TestLosSubtitulosAcompananAlMedio: al reproducirlo, el de por defecto queda con el nombre del
// medio y los demás con su idioma, que es donde los busca el reproductor. Un idioma que viene
// del documento con una ruta dentro no sale de la carpeta.
func TestLosSubtitulosAcompananAlMedio(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "medios")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	ruta, _, ok := destinoMedio(Caja{ID: "v", Tipo: "media", Src: "data:video/mp4;base64,SUQzBAA=", Pistas: []Pista{
		{Idioma: "es", VTT: "WEBVTT\n\nes", Defecto: siCierto(true)},
		{Idioma: "en", VTT: "WEBVTT\n\nen"},
		{Idioma: "../../fuera", VTT: "WEBVTT\n\nx"},
		{Idioma: "fr", VTT: "no es vtt"},
	}}, dir)
	if !ok {
		t.Fatal("el vídeo incrustado no se ha dejado en su carpeta")
	}
	sin := strings.TrimSuffix(ruta, filepath.Ext(ruta))
	for nombre, quiero := range map[string]string{sin + ".vtt": "WEBVTT\n\nes", sin + ".en.vtt": "WEBVTT\n\nen"} {
		if b, err := os.ReadFile(nombre); err != nil || string(b) != quiero {
			t.Errorf("%s: %q (%v)", filepath.Base(nombre), b, err)
		}
	}
	dentro, _ := os.ReadDir(dir)
	fuera, _ := os.ReadDir(base)
	if len(dentro) != 3 || len(fuera) != 1 {
		t.Errorf("hay %d ficheros en la carpeta (tocan 3) y %d fuera (toca 1)", len(dentro), len(fuera))
	}
}
