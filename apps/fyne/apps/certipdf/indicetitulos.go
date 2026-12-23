// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que se hace con el índice sin escribirlo a mano: sacarlo de los títulos del documento
// —se propone, y se guarda desde el editor— y ponerlo en una página. Es
// `IndiceDesdeTitulos.tsx`.

// marcadoresPropuestos es lo que contesta el motor (`MarcadoresPropuestos`).
type marcadoresPropuestos struct {
	Marcadores []Marcador `json:"marcadores"`
	Leidas     int        `json:"leidas"`
	Recortado  bool       `json:"recortado"`
}

// indiceDeTitulos es lo que se lleva entre recomposiciones del panel.
type indiceDeTitulos struct {
	l                    *PanelLateral
	preguntando, leyendo bool
	// dicho es por qué no se ha propuesto nada.
	dicho string
	// La página de índice: si se ven sus opciones, y detrás de cuál va.
	abierta bool
	tras    *ui.Entrada
}

func (x *indiceDeTitulos) t(clave string) string { return x.l.t(clave, nil) }

func (x *indiceDeTitulos) boton(clave string, f func()) *Accion {
	b := botonPanel(x.t(clave), tema.TextoXS, tema.Espacio(1.5), f)
	b.Peso, b.FondoEncima = ui.Medio, "bg-subtle"
	b.Inerte = x.leyendo || x.l.trabajando()
	return b
}

// vista es lo que va debajo de «Crear índice» o «Editar índice».
func (x *indiceDeTitulos) vista(ancho float32) []fyne.CanvasObject {
	crear := x.boton("pdf.outline.fromTitles", x.crear)
	crear.Ancho = ancho
	out := []fyne.CanvasObject{crear}
	switch {
	case x.preguntando:
		out = append(out, x.nota("pdf.outline.already", ancho),
			container.New(ui.Flujo{Hueco: tema.Espacio(1), Ancho: ancho},
				x.boton("pdf.outline.replace", func() { x.leer(nil) }),
				x.boton("pdf.outline.append", func() { x.leer(marcadoresEditables(x.l.c.Indice)) }),
				x.boton("pdf.outline.cancel", func() { x.preguntando = false; x.recomponer() })))
	case x.leyendo:
		out = append(out, x.nota("pdf.outline.reading", ancho))
	case x.dicho != "":
		out = append(out, notaDialogo(x.dicho, ancho))
	}
	if len(x.l.c.Indice) > 0 {
		out = append(out, x.pagina(ancho))
	}
	return out
}

func (x *indiceDeTitulos) nota(clave string, ancho float32) fyne.CanvasObject {
	return notaDialogo(x.t(clave), ancho)
}

// recomponer deja a la vista lo que ha cambiado: arriba, lo que se dice de lo propuesto; y si
// no, estos mandos, que van detrás de todos los marcadores.
func (x *indiceDeTitulos) recomponer() {
	x.l.Recomponer()
	switch {
	case x.l.Abierto() != PanelIndice:
	case x.l.indiceP != nil:
		x.l.desplazador.ScrollToTop()
	default:
		x.l.desplazador.ScrollToBottom()
	}
}

func (x *indiceDeTitulos) crear() {
	if len(x.l.c.Indice) > 0 {
		x.preguntando, x.dicho = true, ""
		x.recomponer()
		return
	}
	x.leer(nil)
}

// leer pide los títulos y abre el editor con ellos detrás de `delante`.
func (x *indiceDeTitulos) leer(delante []Marcador) {
	l := x.l
	p := l.pant
	if p == nil || p.doc == nil {
		return
	}
	x.preguntando, x.leyendo, x.dicho = false, true, ""
	x.recomponer()
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r marcadoresPropuestos
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "proponer-indice"}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			x.leyendo = false
			if err != nil {
				x.dicho = p.mensajeDeError(err, "pdf.error.open")
			} else {
				x.proponer(delante, r)
			}
			x.recomponer()
		})
	}()
}

func (x *indiceDeTitulos) proponer(delante []Marcador, r marcadoresPropuestos) {
	var parcial []string
	if r.Leidas < x.l.c.Total {
		parcial = append(parcial, x.l.t("pdf.outline.partial", i18n.Vars{"n": strconv.Itoa(r.Leidas)}))
	}
	if len(r.Marcadores) == 0 {
		x.dicho = strings.Join(append([]string{x.t("pdf.outline.noTitles")}, parcial...), " ")
		return
	}
	notas := append([]string{x.t("pdf.outline.proposed")}, parcial...)
	if r.Recortado {
		notas = append(notas, x.t("pdf.outline.trimmed"))
	}
	x.l.indiceP = &panelIndice{l: x.l, borrador: append(delante, r.Marcadores...), notas: notas}
}

// pagina es «Página de índice»: una con los marcadores, que se pulsan. Si el documento ya
// tiene la nuestra, el motor la pone al día.
func (x *indiceDeTitulos) pagina(ancho float32) fyne.CanvasObject {
	cabeza := nuevoDetalles(x.t("pdf.outline.page"), x.abierta, func(a bool) {
		x.abierta = a
		x.recomponer()
	})
	if !x.abierta {
		return nuevoRecuadroDe(cabeza, ancho)
	}
	dentro := ancho - 2*(tema.Borde+tema.Espacio(2))
	if x.tras == nil {
		x.tras = nuevoCampoPanel("", tema.Espacio(1), tema.RadioMD, dentro)
		x.tras.PonerTexto("0")
		conIntro(x.tras, x.ponerPagina)
	}
	poner := x.boton("pdf.apply", x.ponerPagina)
	return nuevoRecuadroDe(container.New(ui.Columna{Hueco: tema.Espacio(2)}, cabeza,
		x.nota("pdf.outline.pageNote", dentro),
		conRotulo(x.t("pdf.insert.after"), x.tras, x.nota("pdf.insert.afterHint", dentro)),
		container.New(alPrincipio{}, poner)), ancho)
}

func (x *indiceDeTitulos) ponerPagina() {
	n, err := strconv.Atoi(strings.TrimSpace(x.tras.Texto()))
	if x.l.trabajando() || err != nil || n < 0 || n > x.l.c.Total {
		return
	}
	x.l.pant.Aplicar(api.PDFCambio{
		Op:     "paginas",
		Campos: map[string]string{"op": "indice", "tras": strconv.Itoa(n), "titulo": x.t("pdf.panel.outline")},
		Sufijo: x.t("pdf.suffix.outline"),
	}, "", nil)
}
