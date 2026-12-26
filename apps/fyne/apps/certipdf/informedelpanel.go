// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// informeDelDocumento es lo que un panel pregunta del documento entero. Mientras se vuelve a
// preguntar sigue a la vista lo de antes. Es `leidoDelDocumento.ts`.
type informeDelDocumento[T any] struct {
	// de es el documento por el que se ha preguntado.
	de      *Contenido
	informe *T
	fallo   string
	leyendo bool
	// parar deja la pregunta en vuelo, y turno dice cuál es la última.
	parar context.CancelFunc
	turno int
}

// preguntar lo pide y llama a luego con la respuesta puesta. Lo que se hubiera preguntado antes
// ya no vale.
func (x *informeDelDocumento[T]) preguntar(p *Pantalla, ruta string, campos map[string]string, luego func()) {
	if p == nil || p.doc == nil {
		return
	}
	if x.parar != nil {
		x.parar()
	}
	ctx, parar := context.WithTimeout(p.ctx, plazo)
	x.parar, x.leyendo, x.fallo = parar, true, ""
	x.turno++
	doc, turno := p.doc, x.turno
	go func() {
		defer parar()
		var inf T
		err := doc.Leer(ctx, ruta, campos, &inf)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc || x.turno != turno {
				return
			}
			x.leyendo = false
			if err != nil {
				x.fallo = p.mensajeDeError(err, "pdf.error.open")
			} else {
				x.informe = &inf
			}
			luego()
		})
	}()
}

// falloYReintentar es lo que se ve si no se ha podido.
func (l *PanelLateral) falloYReintentar(m *mandos, fallo string, otraVez func()) fyne.CanvasObject {
	otra := mandoDe(m, "reintentar", func() *Accion {
		return paraElDedo(botonPanel(l.t("pdf.retry", nil), tema.TextoXS, tema.Espacio(1.5), otraVez))
	})
	return apilar(tema.Espacio(2),
		ui.NuevoParrafo(fallo, tema.TextoXS, ui.Normal, "danger-text", varianteDeAhora()).A(anchoUtil()), container.New(alPrincipio{}, otra))
}

// noPerderElFoco lo lleva a ese mando si lo que lo tenía ya no está.
func (m *mandos) noPerderElFoco(marco *fyne.Container, nombre string) {
	c := fyne.CurrentApp().Driver().CanvasForObject(marco)
	if c == nil || c.Focused() == nil || !m.perdido(c.Focused()) {
		return
	}
	if f, es := m.puestos[nombre].(fyne.Focusable); es {
		ui.Enfocar(c, f)
	}
}

// ---- El sitio que se señala ----

// sitioDelPanel es el que un panel enseña en su página.
type sitioDelPanel struct {
	pagina int
	rect   *[4]float64
}

// verSitio lleva a él; el panel que lo pide lo guarda, y se enmarca mientras esté abierto.
func (p *Pantalla) verSitio(s sitioDelPanel) {
	var caja Rect
	if s.rect != nil {
		caja = *s.rect
	}
	p.verZona(s.pagina, caja, true)
	if p.PanelAbierto { // en el teléfono tapa la página
		p.PanelAbierto = false
		p.Recomponer()
	}
}

func (l *PanelLateral) sitioSenalado() *sitioDelPanel {
	switch {
	case l == nil:
		return nil
	case l.on == PanelImprenta && l.imprentaP.sitio != nil:
		return &sitioDelPanel{l.imprentaP.sitio.Pagina, l.imprentaP.sitio.Rect}
	case l.on == PanelAcciones && l.accionesP.senalada != nil:
		return &sitioDelPanel{l.accionesP.senalada.Pagina, l.accionesP.senalada.Rect}
	default:
		return nil
	}
}

// marcaDeSitio es su marco, si está en esa página.
func (p *Pantalla) marcaDeSitio(pag Pagina) []Marca {
	s := p.panel.sitioSenalado()
	if s == nil || s.rect == nil || s.pagina != pag.Numero-1 {
		return nil
	}
	const aire = 2 // una raya fina no tiene ni alto
	r, c := *s.rect, pag.Caja
	marco := Rect{max(r[0]-aire, c[0]), max(r[1]-aire, c[1]), min(r[2]+aire, c[2]), min(r[3]+aire, c[3])}
	if marco[0] >= marco[2] || marco[1] >= marco[3] {
		return nil
	}
	x := &cajaDeEtiqueta{dibujoDeCaja: dibujoDeCaja{papel: p.papel}}
	x.ExtendBaseWidget(x)
	return []Marca{{Rect: marco, objeto: x}}
}
