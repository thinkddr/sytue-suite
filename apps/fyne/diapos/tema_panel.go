// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// # Los temas propios de la presentación
//
// Son `slides/temas.ts` y `TemaPanel.tsx`: el fondo, la tinta y la fuente que fija quien hace
// la presentación, guardados en ella. «Personalizar tema…» parte del que tiene.

const (
	// MaxTemas es MAX_CUSTOM_THEMES, y maxNombre, MAX_THEME_NAME y MAX_LAYOUT_NAME.
	MaxTemas  = 12
	maxNombre = 60
	// contrasteBajo es LOW_CONTRAST: por debajo, el texto no se lee sobre el fondo.
	contrasteBajo = 3
	// valorPersonalizar es CUSTOM_THEME_VALUE: la opción del selector que no es un tema.
	valorPersonalizar = "__custom__"
)

// FuentesTema son THEME_FONTS: las que tiene casi cualquier equipo.
var FuentesTema = []string{
	"Georgia", "Calibri", "Arial", "Verdana", "Trebuchet MS", "Times New Roman", "Garamond", "Courier New",
}

var (
	reHexTema    = regexp.MustCompile(`^#?([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`)
	reFuenteTema = regexp.MustCompile(`^[\p{L}\p{N} .\-]{1,40}$`)
)

// NormalizarHex es `normalizeHex`: `#RGB` o `RRGGBB`, con «#» o sin ella, como `#RRGGBB` en
// mayúsculas; "" si no es un color.
func NormalizarHex(crudo string) string {
	m := reHexTema.FindStringSubmatch(strings.TrimSpace(crudo))
	if m == nil {
		return ""
	}
	h := m[1]
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	return "#" + strings.ToUpper(h)
}

// recortarNombre es un nombre sin espacios alrededor y con maxNombre letras como mucho.
func recortarNombre(s string) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(len(r), maxNombre)])
}

// temaElegido es el tema propio que lleva la presentación, o nil si es de serie.
func (m *Modelo) temaElegido() *TemaPropio {
	if _, ok := m.temaPropio(m.Tema); !ok {
		return nil
	}
	i := slices.IndexFunc(m.Temas, func(t TemaPropio) bool { return t.ID == m.Tema })
	return &m.Temas[i]
}

// PersonalizarTema es `addCustomTheme` sobre el tema actual (el de serie o Papel): crea uno
// propio igual a él y se lo pone a la presentación. Falso si ya hay MaxTemas.
func (m *Modelo) PersonalizarTema(nombre string) bool {
	if len(m.Temas) >= MaxTemas {
		return false
	}
	v := Visuales{Fondo: papel, Tinta: tinta}
	if t, ok := temas[m.Tema]; ok {
		v = t
	}
	id := ""
	for n := 1; id == ""; n++ {
		id = fmt.Sprintf("custom-%d", n)
		if slices.ContainsFunc(m.Temas, func(t TemaPropio) bool { return t.ID == id }) {
			id = ""
		}
	}
	m.Temas = append(slices.Clone(m.Temas), TemaPropio{
		ID: id, Nombre: recortarNombre(nombre), Fondo: hexDe(v.Fondo), Tinta: hexDe(v.Tinta), Fuente: v.Familia,
	})
	m.Tema = id
	return true
}

// CambiarTemaPropio es `patchCustomTheme`: lo que no es un color o una fuente no se guarda.
func (m *Modelo) CambiarTemaPropio(id string, f func(t *TemaPropio)) {
	i := slices.IndexFunc(m.Temas, func(t TemaPropio) bool { return t.ID == id })
	if i < 0 {
		return
	}
	t := m.Temas[i]
	f(&t)
	t.Nombre = recortarNombre(t.Nombre)
	t.Fondo = cmp.Or(NormalizarHex(t.Fondo), m.Temas[i].Fondo)
	t.Tinta = cmp.Or(NormalizarHex(t.Tinta), m.Temas[i].Tinta)
	if t.Fuente = strings.TrimSpace(t.Fuente); !reFuenteTema.MatchString(t.Fuente) {
		t.Fuente = ""
	}
	m.Temas[i] = t
}

// QuitarTemaPropio es `deleteTheme`: la presentación vuelve a Papel. Sin ninguno, sin campo.
func (m *Modelo) QuitarTemaPropio(id string) {
	m.Temas = slices.DeleteFunc(slices.Clone(m.Temas), func(t TemaPropio) bool { return t.ID == id })
	if len(m.Temas) == 0 {
		m.Temas = nil
	}
	if m.Tema == id {
		m.Tema = ""
	}
}

// ---- en el editor ----

// opcionesTema son las del selector de tema: los de serie, los propios y «Personalizar tema…».
func (e *Editor) opcionesTema() []editor.Opcion {
	ops := make([]editor.Opcion, 0, len(temasSelector)+len(e.m.Temas)+1)
	for _, o := range temasSelector {
		ops = append(ops, editor.Opcion{Valor: o.ID, Rotulo: e.t(o.Clave)})
	}
	for _, p := range e.m.Temas {
		if _, ok := e.m.temaPropio(p.ID); ok {
			ops = append(ops, editor.Opcion{Valor: p.ID, Rotulo: cmp.Or(p.Nombre, p.ID)})
		}
	}
	return append(ops, editor.Opcion{Valor: valorPersonalizar, Rotulo: e.t("slides.theme.custom")})
}

// ElegirTema es `setTheme`; con la opción «Personalizar tema…», `customizeTheme`.
func (e *Editor) ElegirTema(id string) {
	if id == valorPersonalizar {
		e.PersonalizarTema()
		return
	}
	e.cambiar(func() {
		e.m.PonerTema(id)
		if e.abajo == abajoTema && e.m.temaElegido() == nil {
			e.abajo = ""
		}
	}, true)
}

// PersonalizarTema es `customizeTheme`: si el tema ya es propio, solo abre su panel.
func (e *Editor) PersonalizarTema() {
	if e.ctx.SoloLectura {
		return
	}
	if e.m.temaElegido() == nil {
		if len(e.m.Temas) >= MaxTemas {
			e.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia,
				e.ctx.Traducir("slides.theme.tooMany", i18n.Vars{"max": MaxTemas}), ""))
			e.recomponer() // el selector vuelve al tema que hay
			return
		}
		nombre := e.ctx.Traducir("slides.theme.newName", i18n.Vars{"n": len(e.m.Temas) + 1})
		e.cambiar(func() { e.m.PersonalizarTema(nombre) }, true)
		if e.m.temaElegido() == nil {
			return // el tema está bloqueado, y ya se ha avisado
		}
	}
	e.abajo = abajoTema
	e.recomponer()
	e.refrescarCinta()
}

// claveTema es la forma del panel del tema.
func (e *Editor) claveTema() string {
	return "theme:" + comoJSON(e.m.temaElegido()) + ":" + strconv.FormatBool(e.ctx.SoloLectura)
}

// panelTema es `TemaPanel`: el nombre, los dos colores, la fuente y eliminarlo.
//
// ponytail: el color se elige en la paleta de la suite o se escribe; el selector de color del
// navegador no tiene gemelo en Fyne sin abrir un diálogo.
func (e *Editor) panelTema() fyne.CanvasObject {
	t := *e.m.temaElegido()
	id, ro := t.ID, e.ctx.SoloLectura
	cambiar := func(alDia bool, f func(t *TemaPropio)) {
		e.cambiarEn("tema:"+id, func() {
			e.m.CambiarTemaPropio(id, f)
			if alDia {
				e.panelAlDia()
			}
		}, true)
	}
	nombre := e.piezas().CampoCorto(e.t("slides.theme.name"), "", t.Nombre, tema.Espacio(36), false, func(s string) (string, bool) {
		s = recortarNombre(s)
		cambiar(true, func(t *TemaPropio) { t.Nombre = s })
		return s, true
	})
	bajo := func() bool {
		a := e.m.temaElegido()
		c, ok := model.Contraste(a.Fondo, a.Tinta)
		return ok && c < contrasteBajo
	}
	eraBajo := bajo()
	color := func(clave string, de func(t *TemaPropio) *string) fyne.CanvasObject {
		var campo *editor.CampoCorto
		var muestra *editor.MuestraCinta
		aplicar := func(hex string) {
			cambiar(false, func(t *TemaPropio) { *de(t) = hex })
			hex = *de(e.m.temaElegido()) // lo que ha quedado, que con el tema bloqueado es lo de antes
			muestra.Color = hex
			muestra.Refresh()
			campo.Poner(hex)
			// El panel se rehace solo si aparece o se va el aviso: rehacerlo siempre le quitaría
			// el foco al campo al que se acaba de pasar.
			if bajo() == eraBajo {
				e.panelAlDia()
			}
		}
		muestra = editor.NuevaMuestraCinta(e.ctx, iconos.EdNinguno, e.t(clave), *de(&t), nil, aplicar)
		muestra.Inerte = ro
		campo = e.piezas().CampoCorto(e.t(clave), "", *de(&t), tema.Espacio(20), false, func(s string) (string, bool) {
			hex := NormalizarHex(s)
			if hex == "" {
				return campo.Hecho(), true // lo que no es un color se descarta
			}
			aplicar(hex)
			return campo.Hecho(), true
		})
		return editor.CampoRotulado(e.t(clave), muestra, campo.Campo)
	}
	fuentes := []editor.Opcion{{Valor: "", Rotulo: e.t("slides.theme.fontApp")}}
	if t.Fuente != "" && !slices.Contains(FuentesTema, t.Fuente) {
		fuentes = append(fuentes, editor.Opcion{Valor: t.Fuente, Rotulo: t.Fuente})
	}
	for _, f := range FuentesTema {
		fuentes = append(fuentes, editor.Opcion{Valor: f, Rotulo: f})
	}
	fuente := e.selectorPanel(e.t("slides.theme.font"), tema.Espacio(36), fuentes, t.Fuente, false, func(v string) {
		cambiar(false, func(t *TemaPropio) { t.Fuente = v })
	})
	quitar := editor.NuevoBotonPanel(iconos.EdPapelera, e.t("slides.theme.delete"), e.t("slides.theme.delete"), func() {
		e.cambiar(func() {
			e.m.QuitarTemaPropio(id)
			e.abajo = ""
		}, true)
	})
	quitar.Inerte = ro
	objs := []fyne.CanvasObject{
		ui.NuevoRotulo(e.t("slides.theme.panel"), tema.TextoXS, ui.SemiNegrita, "text"),
		editor.CampoRotulado(e.t("slides.theme.name"), nombre.Campo),
		color("slides.theme.bg", func(t *TemaPropio) *string { return &t.Fondo }),
		color("slides.theme.ink", func(t *TemaPropio) *string { return &t.Tinta }),
		editor.CampoRotulado(e.t("slides.theme.font"), fuente),
	}
	if eraBajo {
		objs = append(objs, ui.NuevoRotulo(e.t("slides.theme.lowContrast"), tema.TextoXS, ui.Normal, "danger-text"))
	}
	return editor.PanelEnFila(append(objs, quitar)...)
}
