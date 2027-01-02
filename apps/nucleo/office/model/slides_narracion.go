// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// # La narración
//
// La voz grabada de cada diapositiva NO va dentro del modelo, que tiene un tope de
// [MaxContenidoSembrado]: en la diapositiva solo está cuál es, qué formato tiene y lo que dura
// (`narration`). El audio es un [Medio] del documento, que guarda quien guarda el documento
// —el servicio en Object Storage, la app local en un fichero a su lado— con los permisos del
// documento.
//
// Un medio se llama por la huella de lo que contiene. Así la copia de un documento se lleva
// sus medios sin reescribir el contenido, subir dos veces el mismo no ocupa el doble y lo que
// se guarda bajo un nombre no cambia nunca.

const (
	// MaxMedio es lo que ocupa como mucho un medio: lo mismo que un fichero importado, para
	// que la narración de cualquier .pptx que se abre quepa y guardarlo no la pierda.
	MaxMedio = MaxImportBytes
	// MaxMediosDocumento es lo que ocupan como mucho los de un documento: a los 32 kbit/s con
	// los que se graba, más de cuatro horas.
	MaxMediosDocumento = 64 << 20
	// maxNarracionMS es lo que dura como mucho una narración: lo que el avance automático.
	maxNarracionMS = 3600 * 1000
	// maxPasosNarracion son los pasos de animación que se apuntan como mucho en una diapositiva.
	maxPasosNarracion = 500
)

var (
	// ErrMedioNoValido: el fichero no es un audio de los que se guardan.
	ErrMedioNoValido = errors.New("docs: no es un audio que se pueda guardar")
	// ErrMediosLlenos: los medios del documento ya ocupan [MaxMediosDocumento].
	ErrMediosLlenos = errors.New("docs: los medios del documento no caben")
)

// Medio es un audio guardado junto al documento.
type Medio struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data []byte `json:"data,omitempty"`
}

// NuevoMedio comprueba por su CONTENIDO que los datos son un audio de los que se guardan y les
// pone nombre. Lo que diga quien los manda no cuenta.
func NuevoMedio(datos []byte) (Medio, error) {
	tipo := TipoDeMedio(datos)
	if tipo == "" {
		return Medio{}, ErrMedioNoValido
	}
	if len(datos) > MaxMedio {
		return Medio{}, fmt.Errorf("%w: máx %d MiB", ErrMediosLlenos, MaxMedio>>20)
	}
	suma := sha256.Sum256(datos)
	return Medio{ID: hex.EncodeToString(suma[:]), Type: tipo, Data: datos}, nil
}

// TipoDeMedio es el tipo de un audio por sus primeros bytes, o "" si no es de los que se
// guardan. Un MP4 y un WebM pueden llevar además vídeo: aquí solo se oyen.
func TipoDeMedio(d []byte) string {
	switch {
	case len(d) < 12:
		return ""
	case string(d[4:8]) == "ftyp":
		return "audio/mp4"
	case bytes.HasPrefix(d, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return "audio/webm"
	case string(d[:4]) == "OggS":
		return "audio/ogg"
	case string(d[:4]) == "RIFF" && string(d[8:12]) == "WAVE":
		return "audio/wav"
	// Un MP3 empieza por su etiqueta ID3 o por la marca de un cuadro MPEG de capa 1 a 3 (la
	// capa 0 es la de AAC en ADTS).
	case string(d[:3]) == "ID3", d[0] == 0xFF && d[1]&0xE0 == 0xE0 && d[1]&0x06 != 0:
		return "audio/mpeg"
	}
	return ""
}

// ExtensionDeMedio es la extensión (sin punto) del fichero de un medio de ese tipo.
func ExtensionDeMedio(tipo string) string {
	if tipo == "audio/webm" {
		return "weba" // `webm` es la del vídeo, y en un .pptx cada extensión tiene un solo tipo
	}
	return mediaExtFor(tipo)
}

var reIDMedio = expresion.Perezosa(`^[0-9a-f]{64}$`)

// IDDeMedio dice si es el nombre de un medio.
func IDDeMedio(id string) bool { return reIDMedio.MatchString(id) }

// slideNarracion es `SlideNarration` de la web: el audio de la diapositiva, lo que dura y en qué
// momento (ms) se enseñó cada paso de sus animaciones al grabarla.
type slideNarracion struct {
	Media string    `json:"media"`
	Type  string    `json:"type"`
	MS    float64   `json:"ms,omitempty"`
	Steps []float64 `json:"steps,omitempty"`
	// efectos son los que un fichero saca mientras suena (repartirPorVoz).
	efectos []efectoConVoz
}

// valida dice si lo guardado sirve (`narracionDe` de la web).
func (n *slideNarracion) valida() bool {
	return n != nil && IDDeMedio(n.Media) && strings.HasPrefix(n.Type, "audio/") && ExtensionDeMedio(n.Type) != ""
}

// duracion son sus milisegundos; 0 si no se sabe.
func (n *slideNarracion) duracion() int {
	if n == nil || !(n.MS > 0) {
		return 0
	}
	return int(math.Round(min(n.MS, maxNarracionMS)))
}

// momentos son los de Steps, si son de verdad: números que no van hacia atrás (`momentosDe` de la
// web).
func (n *slideNarracion) momentos() []int {
	if n == nil || len(n.Steps) == 0 || len(n.Steps) > maxPasosNarracion {
		return nil
	}
	out := make([]int, len(n.Steps))
	antes := 0
	for i, x := range n.Steps {
		out[i] = int(math.Round(max(-1, min(x, maxNarracionMS))))
		if out[i] < antes {
			return nil
		}
		antes = out[i]
	}
	return out
}

// MediosDe son los medios que cita el documento, sin repetir y en el orden en que salen.
func MediosDe(kind Kind, s *State) []string {
	if kind != KindPresentation || s == nil {
		return nil
	}
	var out []string
	for _, sl := range slidesModelOf("", s).Slides {
		if sl.Narration.valida() && !slices.Contains(out, sl.Narration.Media) {
			out = append(out, sl.Narration.Media)
		}
	}
	return out
}

// PonerMedios deja en el estado los medios que cita, para exportarlo: sin ellos, un .pptx sale
// sin su narración. No se guardan con él.
func (s *State) PonerMedios(medios []Medio) {
	s.medios = make(map[string]Medio, len(medios))
	for _, m := range medios {
		s.medios[m.ID] = m
	}
}

// LlevaMedios dice si los ficheros de ese formato llevan dentro los medios del documento.
func (f BlobFormat) LlevaMedios() bool { return f == FormatOOXML || f == FormatODF }

// CargarMedios lee con `leer` los medios que cita el documento, si el formato los lleva. Uno
// que ya no está se deja (el fichero sale sin él); un almacén que falla es un error: el fichero
// no puede salir sin voz y sin decirlo.
func CargarMedios(kind Kind, s *State, f BlobFormat, leer func(id string) (Medio, error)) error {
	if !f.LlevaMedios() || leer == nil {
		return nil
	}
	var medios []Medio
	for _, id := range MediosDe(kind, s) {
		m, err := leer(id)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		medios = append(medios, m)
	}
	s.PonerMedios(medios)
	return nil
}

// --- En un fichero ---

// conNarracion son las cajas de la diapositiva y, encima, su narración como la escribe
// PowerPoint: un audio en la esquina que empieza con la diapositiva y no se ve al presentar.
func (sl slideT) conNarracion(medios map[string]Medio) []slideBox {
	if !sl.Narration.valida() {
		return sl.Boxes
	}
	m, ok := medios[sl.Narration.Media]
	if !ok || len(m.Data) == 0 {
		return sl.Boxes
	}
	return append(slices.Clone(sl.Boxes), slideBox{
		X: 92.5, Y: 87, W: 5, H: 8.9, Kind: "media", MediaType: "audio", Autoplay: true,
		Poster: altavozPNG(), audio: m.Data, narracion: sl.Narration,
	})
}

// medioIncrustado es el fichero de un medio que va dentro del documento.
func (b *slideBox) medioIncrustado() (ext, mime string, datos []byte, ok bool) {
	if b.narracion != nil {
		mime = TipoDeMedio(b.audio)
		return ExtensionDeMedio(mime), mime, b.audio, mime != ""
	}
	return decodeMediaDataURL(b.Src)
}

// recogerNarracion pasa a ser la narración de la diapositiva el audio que el fichero marca
// como tal. Una que no se puede guardar se queda como estaba: un audio en la diapositiva.
func (sl *slideT) recogerNarracion(p *presupuesto) {
	i := slices.IndexFunc(sl.Boxes, func(b slideBox) bool { return b.narracion != nil })
	if i < 0 {
		return
	}
	m, err := NuevoMedio(sl.Boxes[i].audio)
	if err != nil {
		return
	}
	p.guardarMedio(m)
	sl.Narration = &slideNarracion{Media: m.ID, Type: m.Type, MS: float64(sl.Boxes[i].narracion.duracion())}
	if sl.Narration.MS == 0 {
		sl.Narration.MS = math.Round(sl.Advance * 1000)
	}
	sl.Narration.Steps = repartirPorVoz(sl.Boxes[i].narracion.efectos, sl.Boxes)
	sl.Boxes = slices.Delete(sl.Boxes, i, i+1)
}

// efectoConVoz es un efecto que sale solo mientras suena la narración: la animación `n` de la caja
// `box`, a los `en` ms de empezar, y lo que dura.
type efectoConVoz struct {
	box, n   int
	anim     slideAnim
	en, dura int
}

// efectosConVoz son las animaciones de la diapositiva cuando se sabe en qué momento de la
// narración salió cada una: en un fichero van «con la anterior», que es la voz, con ese retardo.
// Es como las sincroniza PowerPoint, y ya no esperan al clic. nil si no se sabe.
func efectosConVoz(boxes []slideBox, spids []int) []efectoConVoz {
	i := slices.IndexFunc(boxes, func(b slideBox) bool { return b.narracion != nil })
	if i < 0 || spids[i] == 0 {
		return nil
	}
	pasos, momentos := animSteps(boxes), boxes[i].narracion.momentos()
	if len(momentos) != len(pasos) {
		return nil
	}
	var out []efectoConVoz
	for k, paso := range pasos {
		en := momentos[k]
		for _, grupo := range paso {
			largo := 0
			for _, r := range grupo {
				if spids[r.box] == 0 || !animExportable(r.anim) {
					continue
				}
				retardo, dura := retardoAnim(r.anim), efectoDe(r.anim).dur
				out = append(out, efectoConVoz{box: r.box, anim: r.anim, en: en + retardo, dura: dura})
				largo = max(largo, retardo+dura)
			}
			en += largo
		}
	}
	return out
}

// repartirPorVoz es el camino de vuelta: pone en pasos los efectos que un fichero saca solos
// mientras suena la narración, y dice el momento de cada paso. Los que empiezan a la vez son del
// mismo; el que empieza al acabar los de antes va tras ellos, y cualquier otro abre el suyo.
func repartirPorVoz(efectos []efectoConVoz, boxes []slideBox) []float64 {
	slices.SortStableFunc(efectos, func(a, b efectoConVoz) int { return cmp.Compare(a.en, b.en) })
	var pasos []float64
	grupo, fin := -1, -1
	for k, e := range efectos {
		a := &boxes[e.box].Anims[e.n]
		a.Order, a.Delay = k+1, 0
		if e.en == grupo {
			a.Trigger = "with"
			fin = max(fin, e.en+e.dura)
			continue
		}
		a.Trigger = "after"
		if e.en != fin {
			a.Trigger = ""
			pasos = append(pasos, float64(e.en))
		}
		grupo, fin = e.en, e.en+e.dura
	}
	return pasos
}

// guardarMedio apunta un medio leído del fichero que se importa.
func (p *presupuesto) guardarMedio(m Medio) {
	if p != nil && p.medios != nil && !slices.ContainsFunc(*p.medios, func(o Medio) bool { return o.ID == m.ID }) {
		*p.medios = append(*p.medios, m)
	}
}

// citados son los medios que cita el contenido: una presentación recortada no los lleva todos.
func citados(medios []Medio, contenido string) []Medio {
	return slices.DeleteFunc(medios, func(m Medio) bool { return !strings.Contains(contenido, m.ID) })
}

// leerNarracion marca la caja que PowerPoint llama narración (`p:audio isNarration`), con lo
// que dura según la orden que la pone en marcha.
func leerNarracion(t *xnode, spidBox map[string]int, boxes []slideBox) {
	t.each("audio", func(a *xnode) {
		tgt := a.first("spTgt")
		if tgt == nil || !verdadero(a.attr("isNarration")) {
			return
		}
		i, ok := spidBox[tgt.attr("spid")]
		if !ok || len(boxes[i].audio) == 0 {
			return
		}
		n := &slideNarracion{}
		t.each("cmd", func(c *xnode) {
			if o, tn := c.first("spTgt"), c.first("cTn"); o != nil && tn != nil && o.attr("spid") == tgt.attr("spid") {
				n.MS, _ = strconv.ParseFloat(tn.attr("dur"), 64)
			}
		})
		if n.MS <= 1 { // «1» es lo que se escribe cuando no se sabe
			n.MS = 0
		}
		boxes[i].narracion = n
	})
}

// altavozPNG es el póster de la narración: un altavoz sobre fondo liso, como data: URL. Solo se
// ve al editar el fichero en PowerPoint.
var altavozPNG = sync.OnceValue(func() string {
	const lado = 96
	img := image.NewRGBA(image.Rect(0, 0, lado, lado))
	fondo, tinta := color.RGBA{0x47, 0x55, 0x69, 0xff}, color.RGBA{0xff, 0xff, 0xff, 0xff}
	for y := range lado {
		for x := range lado {
			dy := max(y-lado/2, lado/2-y)
			caja := x >= 22 && x < 40 && dy < 10
			cono := x >= 38 && x < 56 && dy < 10+(x-38)
			r2 := (x-50)*(x-50) + dy*dy
			ondas := x > 60 && dy < x-50 && (r2 > 15*15 && r2 < 19*19 || r2 > 25*25 && r2 < 29*29)
			c := fondo
			if caja || cono || ondas {
				c = tinta
			}
			img.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
})
