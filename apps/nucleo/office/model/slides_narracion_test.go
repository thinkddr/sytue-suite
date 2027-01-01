// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// vozDePrueba es lo mínimo que se reconoce como el audio de un MP4, más grande de lo que cabe en
// el modelo: si la narración fuera dentro, no se importaría.
func vozDePrueba(semilla byte) []byte {
	b := append([]byte("\x00\x00\x00\x20ftypM4A \x00\x00\x00\x00"), bytes.Repeat([]byte{semilla}, 700_000)...)
	return b
}

func medioDePrueba(t *testing.T, datos []byte) Medio {
	t.Helper()
	m, err := NuevoMedio(datos)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func estadoConNarracion(t *testing.T, a, b Medio) *State {
	t.Helper()
	return stateWithContent(t, "doc:slides", `{"slides":[`+
		`{"id":"a","advance":4.2,"narration":{"media":"`+a.ID+`","type":"audio/mp4","ms":4200},`+
		`"boxes":[{"id":"t","x":10,"y":10,"w":50,"h":20,"html":"<p>Uno</p>","anims":[{"type":"fade","order":1}]},`+
		`{"id":"u","x":10,"y":50,"w":20,"h":20,"html":"<p>Dos</p>"}],`+
		`"connectors":[{"id":"c","kind":"straight","from":{"boxId":"t"},"to":{"boxId":"u"}}]},`+
		`{"id":"b","boxes":[]},`+
		`{"id":"c","narration":{"media":"`+b.ID+`","type":"audio/webm","ms":900},"boxes":[]},`+
		`{"id":"d","narration":{"media":"../../otro","type":"audio/mp4"},"boxes":[]}]}`)
}

func TestTipoDeMedioPorSuContenido(t *testing.T) {
	t.Parallel()
	for nombre, c := range map[string]struct {
		datos string
		tipo  string
	}{
		"mp4":            {"\x00\x00\x00\x18ftypiso5\x00\x00\x00\x00", "audio/mp4"},
		"webm":           {"\x1a\x45\xdf\xa3\x9f\x42\x86\x81\x01\x42\xf7\x81", "audio/webm"},
		"ogg":            {"OggS\x00\x02\x00\x00\x00\x00\x00\x00", "audio/ogg"},
		"wav":            {"RIFF\x24\x00\x00\x00WAVEfmt ", "audio/wav"},
		"mp3 con ID3":    {"ID3\x04\x00\x00\x00\x00\x00\x00\x00\x00", "audio/mpeg"},
		"mp3 a secas":    {"\xff\xfb\x90\x64\x00\x00\x00\x00\x00\x00\x00\x00", "audio/mpeg"},
		"aac en ADTS":    {"\xff\xf1\x50\x80\x00\x00\x00\x00\x00\x00\x00\x00", ""},
		"RIFF que no":    {"RIFF\x24\x00\x00\x00AVI LIST", ""},
		"html":           {"<!doctype html><script>", ""},
		"svg":            {"<svg xmlns='http://www.w3.org'>", ""},
		"demasiado poco": {"ftyp", ""},
	} {
		if got := TipoDeMedio([]byte(c.datos)); got != c.tipo {
			t.Errorf("%s: %q, se esperaba %q", nombre, got, c.tipo)
		}
	}
	if _, err := NuevoMedio([]byte("<!doctype html><script>")); !errors.Is(err, ErrMedioNoValido) {
		t.Errorf("un HTML se guarda como audio: %v", err)
	}
	if _, err := NuevoMedio(append([]byte("ID3\x04\x00\x00\x00\x00\x00\x00\x00\x00"), make([]byte, MaxMedio)...)); !errors.Is(err, ErrMediosLlenos) {
		t.Errorf("sin tope: %v", err)
	}
}

func TestMediosDeCitaSoloLosQueValen(t *testing.T) {
	t.Parallel()
	a, b := medioDePrueba(t, vozDePrueba(1)), medioDePrueba(t, []byte("\x1a\x45\xdf\xa3\x9f\x42\x86\x81\x01\x42\xf7\x81"))
	s := estadoConNarracion(t, a, b)
	if got := MediosDe(KindPresentation, s); !slices.Equal(got, []string{a.ID, b.ID}) {
		t.Errorf("medios %v", got)
	}
	if got := MediosDe(KindDocument, s); got != nil {
		t.Errorf("un documento de texto no cita ninguno: %v", got)
	}
	// Los que ya no están se dejan; un almacén que falla, no.
	falla := errors.New("almacén caído")
	leidos := 0
	leer := func(id string) (Medio, error) {
		leidos++
		if id == b.ID {
			return Medio{}, ErrNotFound
		}
		return a, nil
	}
	if err := CargarMedios(KindPresentation, s, FormatPDF, leer); err != nil || leidos != 0 {
		t.Errorf("el PDF no los lleva: %v, %d leídos", err, leidos)
	}
	if err := CargarMedios(KindPresentation, s, FormatOOXML, leer); err != nil || len(s.medios) != 1 {
		t.Errorf("con uno que falta: %v, %d", err, len(s.medios))
	}
	if err := CargarMedios(KindPresentation, s, FormatODF, func(string) (Medio, error) { return Medio{}, falla }); !errors.Is(err, falla) {
		t.Errorf("un almacén que falla no se puede callar: %v", err)
	}
	// Los audios no se guardan con el estado.
	raw, err := s.JSON()
	if err != nil || len(raw) > 5000 {
		t.Errorf("el estado se guarda con %d bytes (%v)", len(raw), err)
	}
}

func TestLaNarracionVaYVuelveEnPptxYEnOdp(t *testing.T) {
	t.Parallel()
	a, b := medioDePrueba(t, vozDePrueba(1)), medioDePrueba(t, []byte("\x1a\x45\xdf\xa3\x9f\x42\x86\x81\x01\x42\xf7\x81"))
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		t.Run(string(f), func(t *testing.T) {
			s := estadoConNarracion(t, a, b)
			s.PonerMedios([]Medio{a, b})
			raw, _, ext, err := Export(KindPresentation, "voz", s, f)
			if err != nil {
				t.Fatal(err)
			}
			res, err := Import("voz."+ext, raw)
			if err != nil {
				t.Fatal(err)
			}
			var m slidesModel
			if err := json.Unmarshal([]byte(res.Content), &m); err != nil {
				t.Fatal(err)
			}
			n := m.Slides[0].Narration
			if n == nil || n.Media != a.ID || n.Type != "audio/mp4" || n.MS != 4200 {
				t.Fatalf("narración %+v", n)
			}
			if m.Slides[1].Narration != nil {
				t.Error("la que no tenía ahora tiene")
			}
			if n := m.Slides[2].Narration; n == nil || n.Media != b.ID || n.Type != "audio/webm" || n.MS != 900 {
				t.Errorf("la de WebM: %+v", n)
			}
			// No queda además como un audio suelto, y lo demás de la diapositiva sigue en su sitio.
			sl := m.Slides[0]
			if len(sl.Boxes) != 2 || len(sl.Boxes[0].Anims) != 1 || sl.Boxes[0].Autoplay || sl.Advance != 4.2 {
				t.Errorf("diapositiva %+v", sl)
			}
			if len(sl.Connectors) != 1 || sl.Connectors[0].From.BoxID != sl.Boxes[0].ID || sl.Connectors[0].To.BoxID != sl.Boxes[1].ID {
				t.Errorf("la línea se ha soltado: %+v", sl.Connectors)
			}
			if len(res.Media) != 2 || !bytes.Equal(res.Media[0].Data, a.Data) || res.Media[0].ID != a.ID {
				t.Errorf("%d audios importados", len(res.Media))
			}
		})
	}
}

func TestLaNarracionEnElPptxEsLaDePowerPoint(t *testing.T) {
	t.Parallel()
	a := medioDePrueba(t, vozDePrueba(1))
	s := estadoConNarracion(t, a, medioDePrueba(t, vozDePrueba(2)))
	s.PonerMedios([]Medio{a})
	raw, _, _, err := Export(KindPresentation, "voz", s, FormatOOXML)
	if err != nil {
		t.Fatal(err)
	}
	sl := unzipPart(t, raw, "ppt/slides/slide1.xml")
	for _, quiero := range []string{
		`advTm="4200"`, `<p:audio isNarration="1"><p:cMediaNode vol="80000" showWhenStopped="0">`, `cmd="playFrom(0.0)"`,
		`dur="4200" fill="hold"/>`, `<a:audioFile r:link=`, `<p14:media `,
	} {
		if !strings.Contains(sl, quiero) {
			t.Errorf("falta %s en\n%s", quiero, sl)
		}
	}
	if unzipPart(t, raw, "ppt/media/media1.m4a") != string(a.Data) {
		t.Error("el audio no va en el paquete")
	}
	if ct := unzipPart(t, raw, "[Content_Types].xml"); !strings.Contains(ct, `Extension="m4a" ContentType="audio/mp4"`) {
		t.Errorf("tipos %s", ct)
	}
	// Una cuyo audio no está no deja rastro que PowerPoint no pueda abrir.
	if sl := unzipPart(t, raw, "ppt/slides/slide3.xml"); strings.Contains(sl, "audio") {
		t.Errorf("sin audio: %s", sl)
	}
}

// Un audio que PowerPoint no marca como narración sigue siendo un audio de la diapositiva.
func TestUnAudioCualquieraNoEsLaNarracion(t *testing.T) {
	t.Parallel()
	voz := []byte("ID3\x04\x00\x00\x00\x00\x00\x00\x00\x00")
	s := stateWithContent(t, "doc:slides", `{"slides":[{"id":"a","boxes":[{"id":"m","kind":"media","mediaType":"audio","autoplay":true,"x":1,"y":1,"w":9,"h":9,"html":"","src":"data:audio/mpeg;base64,`+
		base64.StdEncoding.EncodeToString(voz)+`"}]}]}`)
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		raw, _, ext, err := Export(KindPresentation, "voz", s, f)
		if err != nil {
			t.Fatal(err)
		}
		res, err := Import("voz."+ext, raw)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(res.Content, "narration") || !strings.Contains(res.Content, `"mediaType":"audio"`) || len(res.Media) != 0 {
			t.Errorf("%s: %s", f, res.Content)
		}
	}
}

func TestDuracionDeLaNarracion(t *testing.T) {
	t.Parallel()
	for ms, quiero := range map[float64]int{0: 0, -5: 0, 12.6: 13, 9e9: maxNarracionMS} {
		if got := (&slideNarracion{MS: ms}).duracion(); got != quiero {
			t.Errorf("%s ms → %d", strconv.FormatFloat(ms, 'f', -1, 64), got)
		}
	}
	if (*slideNarracion)(nil).duracion() != 0 {
		t.Error("sin narración dura algo")
	}
}

// Las animaciones que se enseñaron hablando salen solas en su momento, en vez de esperar al clic, y
// al volver son otra vez los pasos de antes con su momento.
func TestLasAnimacionesVanConLaNarracion(t *testing.T) {
	t.Parallel()
	a := medioDePrueba(t, vozDePrueba(1))
	caja := func(id, anims string) string {
		return `{"id":"` + id + `","x":10,"y":10,"w":20,"h":20,"html":"<p>` + id + `</p>","anims":[` + anims + `]}`
	}
	con := func(pasos string) *State {
		s := stateWithContent(t, "doc:slides", `{"slides":[{"id":"a","advance":9,"narration":{"media":"`+a.ID+`","type":"audio/mp4","ms":9000,"steps":`+pasos+`},"boxes":[`+
			caja("t", `{"type":"fade","order":1}`)+`,`+caja("u", `{"type":"fly","order":2,"trigger":"with","dur":1000}`)+`,`+
			caja("v", `{"type":"spin","order":3,"trigger":"after"},{"type":"disappear","order":4}`)+`]}]}`)
		s.PonerMedios([]Medio{a})
		return s
	}
	for _, f := range []BlobFormat{FormatOOXML, FormatODF} {
		raw, _, ext, err := Export(KindPresentation, "voz", con(`[1500,6000]`), f)
		if err != nil {
			t.Fatal(err)
		}
		if f == FormatOOXML {
			sl := unzipPart(t, raw, "ppt/slides/slide1.xml")
			// La voz, a los 1500 dos a la vez, el giro cuando acaba el más largo y el último a los 6000.
			for _, quiero := range []string{
				`presetClass="entr" presetSubtype="0" fill="hold" grpId="0" nodeType="withEffect"><p:stCondLst><p:cond delay="1500"/>`,
				`presetClass="entr" presetSubtype="4" fill="hold" grpId="0" nodeType="withEffect"><p:stCondLst><p:cond delay="1500"/>`,
				`presetClass="emph" presetSubtype="0" fill="hold" grpId="0" nodeType="withEffect"><p:stCondLst><p:cond delay="2500"/>`,
				`presetClass="exit" presetSubtype="0" fill="hold" grpId="0" nodeType="withEffect"><p:stCondLst><p:cond delay="6000"/>`,
			} {
				if !strings.Contains(sl, quiero) {
					t.Errorf("falta %s en\n%s", quiero, sl)
				}
			}
			if strings.Contains(sl, "clickEffect") || strings.Count(sl, `evt="onBegin"`) != 1 {
				t.Errorf("algo espera al clic:\n%s", sl)
			}
		}
		res, err := Import("voz."+ext, raw)
		if err != nil {
			t.Fatal(err)
		}
		var m slidesModel
		if err := json.Unmarshal([]byte(res.Content), &m); err != nil {
			t.Fatal(err)
		}
		sl := m.Slides[0]
		if sl.Narration == nil || !slices.Equal(sl.Narration.Steps, []float64{1500, 6000}) {
			t.Fatalf("%s: narración %+v", ext, sl.Narration)
		}
		orden := ""
		for _, paso := range animSteps(sl.Boxes) {
			for _, grupo := range paso {
				for _, r := range grupo {
					orden += r.anim.Type + strconv.Itoa(duracionAnim(r.anim)) + " "
				}
				orden += "/"
			}
			orden += "|"
		}
		if orden != "fade0 fly1000 /spin0 /|disappear0 /|" {
			t.Errorf("%s: pasos %s", ext, orden)
		}
	}

	// Si no se sabe cuándo salió cada una, o ya son otras, siguen con su clic.
	for _, pasos := range []string{`[]`, `[1500]`, `[6000,1500]`, `[-1,1500]`} {
		raw, _, _, err := Export(KindPresentation, "voz", con(pasos), FormatOOXML)
		if err != nil {
			t.Fatal(err)
		}
		if sl := unzipPart(t, raw, "ppt/slides/slide1.xml"); strings.Count(sl, "clickEffect") != 2 {
			t.Errorf("con %s no esperan al clic", pasos)
		}
	}
}
