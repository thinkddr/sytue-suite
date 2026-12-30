// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// # Los subtítulos de un vídeo o un audio
//
// Son `slides/subtitulos.ts` y `SubtitulosPanel.tsx`: pistas WebVTT guardadas en la caja, una
// por idioma y con una por defecto. Qué es un .vtt y qué un idioma lo dice el núcleo, que es
// quien los sanea al importar y al exportar.

const (
	// MaxPistas y maxVTT son MAX_TRACKS y MAX_VTT_CHARS.
	MaxPistas = 6
	maxVTT    = 120_000
)

// unaPorDefecto deja como única pista por defecto la de ese idioma, o la primera si no está.
func unaPorDefecto(ps []Pista, idioma string) []Pista {
	if len(ps) == 0 {
		return nil // sin subtítulos, sin campo
	}
	elegida := max(0, slices.IndexFunc(ps, func(p Pista) bool { return p.Idioma == idioma }))
	ps = slices.Clone(ps)
	for i := range ps {
		ps[i].Defecto = siCierto(i == elegida)
	}
	return ps
}

// idiomaPorDefecto es el de la pista por defecto, o "".
func idiomaPorDefecto(ps []Pista) string {
	if i := slices.IndexFunc(ps, func(p Pista) bool { return cierto(p.Defecto) }); i >= 0 {
		return ps[i].Idioma
	}
	return ""
}

// ConPista es `withTrack`: añade la pista o cambia la de su idioma. Es la de por defecto si no
// había otra.
func ConPista(ps []Pista, p Pista) []Pista {
	resto := slices.DeleteFunc(slices.Clone(ps), func(x Pista) bool { return x.Idioma == p.Idioma })
	return unaPorDefecto(append(resto, p), cmp.Or(idiomaPorDefecto(resto), p.Idioma))
}

// SinPista es `withoutTrack`: si se va la de por defecto, pasa a serlo la primera.
func SinPista(ps []Pista, idioma string) []Pista {
	resto := slices.DeleteFunc(slices.Clone(ps), func(x Pista) bool { return x.Idioma == idioma })
	return unaPorDefecto(resto, idiomaPorDefecto(resto))
}

// nombrePista es `trackLabel`: su nombre propio, el del idioma o su código.
//
// ponytail: los nombres son los de los idiomas de la suite; `Intl` conoce todos, y aquí uno de
// fuera se enseña con su código.
func nombrePista(p Pista) string {
	return cmp.Or(p.Etiqueta, i18n.Names[i18n.Locale(p.Idioma)], p.Idioma)
}

// ---- en el editor ----

// ponerPistas es `setMediaTracks`: las guarda si la presentación sigue cabiendo.
func (e *Editor) ponerPistas(id string, ps []Pista) {
	obj := e.objetivo()
	poner := func(m *Modelo) {
		m.cambiarCajas(obj, false, func(cs []Caja) []Caja {
			cs = slices.Clone(cs)
			for i := range cs {
				if cs[i].ID == id && cs[i].Tipo == "media" {
					cs[i].Pistas = ps
				}
			}
			return cs
		})
	}
	if !e.cabeCon(poner) {
		e.avisar("slides.msg.mediaTooBig", "slides.msg.mediaTooBig.detail")
		return
	}
	e.cambiar(func() { poner(e.m) }, true)
}

// añadirSubtitulos es `onFile`: el idioma es el escrito en el campo y, si no vale, el que dice
// el nombre del fichero.
func (e *Editor) añadirSubtitulos(id, nombre string, datos []byte) {
	c := e.m.caja(e.objetivo(), id)
	if c == nil || c.Tipo != "media" {
		return // se ha borrado mientras se elegía el fichero
	}
	avisar := func(clave string, v ...i18n.Vars) {
		e.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, e.ctx.Traducir(clave, v...), ""))
	}
	idioma := cmp.Or(model.NormalizarIdioma(e.idiomaPista), model.IdiomaDeFichero(nombre))
	if idioma == "" {
		avisar("slides.subs.badLang")
		return
	}
	vtt, ok := model.LimpiarVTT(string(datos))
	switch {
	case utf8.RuneCount(datos) > maxVTT:
		avisar("slides.subs.tooBig")
	case !ok || !utf8.ValidString(vtt):
		avisar("slides.subs.invalid")
	case len(c.Pistas) >= MaxPistas && !slices.ContainsFunc(c.Pistas, func(p Pista) bool { return p.Idioma == idioma }):
		avisar("slides.subs.tooMany", i18n.Vars{"max": MaxPistas})
	default:
		e.ponerPistas(id, ConPista(c.Pistas, Pista{Idioma: idioma, VTT: vtt}))
	}
}

// ElegirSubtitulos abre el selector del sistema y entrega el .vtt elegido. De uno que no puede
// caber no se lee más que lo justo para saberlo.
func ElegirSubtitulos(listo func(nombre string, datos []byte)) {
	editor.ElegirDelSistema(func(rutas []string) {
		f, err := os.Open(rutas[0]) //nolint:gosec // G304: la ruta la ha elegido la persona en el diálogo del sistema
		if err != nil {
			return
		}
		defer func() { _ = f.Close() }()
		datos := make([]byte, 4*maxVTT+1) // cuatro bytes por letra como mucho
		n := 0
		for n < len(datos) {
			k, err := f.Read(datos[n:])
			if n += k; err != nil {
				break
			}
		}
		listo(filepath.Base(rutas[0]), datos[:n])
	})
}

// claveSubtitulos es la forma del panel: de cada pista, lo que enseña.
func (e *Editor) claveSubtitulos() string {
	p := e.medioElegido()
	if p == nil {
		return "subs:"
	}
	partes := make([]string, 0, 2+3*len(p.Pistas))
	partes = append(partes, "subs:"+p.ID, strconv.FormatBool(e.ctx.SoloLectura))
	for _, x := range p.Pistas {
		partes = append(partes, x.Idioma, x.Etiqueta, strconv.FormatBool(cierto(x.Defecto)))
	}
	return strings.Join(partes, "\x1f")
}

// medioElegido es el vídeo o el audio elegido, o nil.
func (e *Editor) medioElegido() *Caja {
	if p := e.Primaria(); p != nil && p.Tipo == "media" && !e.patron {
		return p
	}
	return nil
}

// panelSubtitulos es `SubtitulosPanel`: las pistas, cuál es la de por defecto, y añadir otra.
func (e *Editor) panelSubtitulos() fyne.CanvasObject {
	p := e.medioElegido()
	if p == nil {
		return e.vacioPanel(e.t("slides.subs.pick"))
	}
	id, ro, pistas := p.ID, e.ctx.SoloLectura, p.Pistas
	filas := make([]fyne.CanvasObject, 0, len(pistas))
	for _, x := range pistas {
		idioma := x.Idioma
		rotulo := ui.NuevoRotulo(nombrePista(x)+" ("+idioma+")", tema.TextoXS, ui.Normal, "text")
		defecto := ui.NuevoRadio(e.t("slides.subs.default"), func(bool) {
			e.ponerPistas(id, unaPorDefecto(pistas, idioma))
		})
		defecto.Marcada, defecto.Escalon = cierto(x.Defecto), tema.TextoXS
		if ro {
			defecto.Disable()
		}
		quitar := editor.NuevoBotonPanel(iconos.EdPapelera, "", e.ctx.Traducir("slides.subs.remove", i18n.Vars{"lang": idioma}),
			func() { e.ponerPistas(id, SinPista(pistas, idioma)) })
		quitar.Inerte = ro
		filas = append(filas, container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1}, rotulo, defecto, quitar))
	}
	if len(filas) == 0 {
		filas = append(filas, ui.NuevoRotulo(e.t("slides.subs.none"), tema.TextoXS, ui.Normal, "text-subtle"))
	}
	lista := container.NewVScroll(container.New(&rellenoCuerpo{
		arriba: tema.Espacio(1), abajo: tema.Espacio(1), lados: tema.Espacio(3),
	}, container.New(&columnaFilas{}, filas...)))

	campo := ui.NuevaEntrada("").ConPropia(editor.CampoCelda(ui.SueloTactil(altoCelda), tema.Espacio(1)))
	campo.Rotulo, campo.Ancho, campo.Radio = e.t("slides.subs.lang"), tema.Espacio(20), tema.RadioSM
	if e.idiomaPista == "" {
		e.idiomaPista = strings.ToLower(string(e.Idioma))
	}
	campo.PonerTexto(e.idiomaPista)
	campo.AlCambiar(func(s string) { e.idiomaPista = s })
	campo.Inerte(ro)
	mas := editor.NuevoBotonPanel(iconos.EdMas, e.t("slides.subs.add"), e.t("slides.subs.add"), func() {
		e.ElegirSubtitulos(func(nombre string, datos []byte) { e.añadirSubtitulos(id, nombre, datos) })
	})
	mas.Inerte = ro || e.ElegirSubtitulos == nil
	return e.armazon(altoMaxGrafico, e.t("slides.subs"), e.t("slides.subs.hint"), lista,
		e.pie(editor.CampoRotulado(e.t("slides.subs.lang"), campo), mas))
}

// ---- al presentar ----

// dejarSubtitulos escribe los subtítulos junto al fichero del medio, con su mismo nombre, que
// es donde los buscan los reproductores (VLC, mpv, Celluloid…): el de por defecto como
// `medio.vtt` y los demás como `medio.en.vtt`. El nombre sale del idioma ya comprobado, no del
// documento.
//
// ponytail: el medio se ve en el reproductor del sistema, así que enseñarlos es cosa suya;
// QuickTime no lee un .vtt suelto. Se quita cuando la presentación reproduzca el medio dentro.
func dejarSubtitulos(medio string, ps []Pista) {
	base := strings.TrimSuffix(medio, filepath.Ext(medio))
	for _, p := range ps {
		idioma := model.NormalizarIdioma(p.Idioma)
		vtt, ok := model.LimpiarVTT(p.VTT)
		if idioma == "" || !ok {
			continue
		}
		nombre := base + "." + idioma + ".vtt"
		if cierto(p.Defecto) {
			nombre = base + ".vtt"
		}
		_ = os.WriteFile(nombre, []byte(vtt), 0o600) // sin ellos el medio se ve igual
	}
}
