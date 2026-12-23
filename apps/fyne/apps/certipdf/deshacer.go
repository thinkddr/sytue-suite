// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Deshacer el último cambio es volver a la versión que había antes de él: Drive guarda cada
// escritura. Solo si la vigente sigue siendo la que dejó ese cambio: si alguien ha guardado
// después, deshacer se llevaría lo suyo. Es el `deshacer` de `MandosDeVista.tsx`.

// vuelta es a dónde se puede volver; previa 0 es que a ningún sitio.
type vuelta struct {
	dejada, previa int
	// aviso es lo que se dijo al hacer el cambio: junto a eso se ofrece deshacerlo.
	aviso string
	turno int
}

// apuntarCambio mira qué versión ha dejado un cambio y cuál había antes.
func (p *Pantalla) apuntarCambio() {
	doc := p.doc
	p.vuelta = vuelta{turno: p.vuelta.turno + 1, aviso: p.Aviso}
	if doc == nil || doc.pdf == nil {
		return
	}
	turno := p.vuelta.turno
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		vs, _, err := doc.Versiones(ctx, "")
		if err != nil || len(vs) < 2 {
			return // sin la lista no se ofrece deshacer; sigue estando «Versiones»
		}
		fyne.Do(func() {
			if p.doc == doc && p.vuelta.turno == turno {
				p.vuelta.dejada, p.vuelta.previa = vs[0].Version, vs[1].Version
				p.Recomponer()
			}
		})
	}()
}

// ofreceDeshacer dice si la franja que se ve es la del cambio que se puede deshacer.
func (p *Pantalla) ofreceDeshacer() bool {
	return p.Error == "" && p.vuelta.previa > 0 && p.Aviso != "" && p.Aviso == p.vuelta.aviso
}

// deshacer es Ctrl+Z y el «Deshacer» de la franja. Si el documento está firmado se
// pregunta: la versión de antes puede no llevar esas firmas.
func (p *Pantalla) deshacer() {
	if p.vuelta.previa == 0 || p.Trabajando || p.Contenido == nil || p.hayAlgoDelante() {
		return
	}
	if p.HayRespuestas() {
		// Volver a leer el documento se las llevaría, y guardarlas ya es otro cambio.
		p.Aviso, p.Copia, p.Error = p.loSinGuardar(), "", ""
		p.Recomponer()
		return
	}
	if p.escribe != nil {
		p.escribe.cerrar()
	}
	if len(p.Contenido.Firmas) > 0 {
		p.confirmar(p.t("pdf.versions.confirm.signed"), p.t("action.undo"), p.volverAtras)
		return
	}
	p.volverAtras()
}

// errCambiado es que alguien ha guardado después.
var errCambiado = errors.New("certipdf: el documento ha cambiado después")

func (p *Pantalla) volverAtras() {
	doc, v := p.doc, p.vuelta
	if doc == nil || v.previa == 0 {
		return
	}
	p.vuelta = vuelta{turno: v.turno + 1}
	p.Trabajando, p.Error = true, ""
	p.Recomponer()
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		err := func() error {
			vs, _, err := doc.Versiones(ctx, "")
			if err != nil {
				return err
			}
			vigente := 0
			for i, x := range vs {
				if x.IsCurrent || i == 0 {
					vigente = x.Version
				}
				if x.IsCurrent {
					break
				}
			}
			if vigente != v.dejada {
				return errCambiado
			}
			return doc.Restaurar(ctx, v.previa)
		}()
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc {
				return
			}
			p.Trabajando = false
			p.trasVolver(doc, v.previa, err)
		})
	}()
}

func (p *Pantalla) trasVolver(doc *Documento, previa int, err error) {
	var e *api.Error
	switch {
	case err == nil:
		p.versionRestaurada(doc, previa)
		p.Aviso = p.t("pdf.undo.done")
	case errors.Is(err, errCambiado):
		p.Aviso, p.Copia = p.t("pdf.undo.changed"), ""
	case errors.As(err, &e) && e.Status == http.StatusForbidden:
		p.Error = p.t("pdf.versions.denied")
	default:
		p.Error = p.mensajeDeError(err, "pdf.versions.failed")
	}
	p.Recomponer()
}

// imprimirCopia manda al papel lo que devuelve el motor con esos campos, sin guardarlo.
func (p *Pantalla) imprimirCopia(campos map[string]string) {
	doc := p.doc
	p.Trabajando, p.Error = true, ""
	p.Recomponer()
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		datos, err := doc.Binario(ctx, "/pdf/pages", campos)
		if err == nil {
			if falla := imprimirPDF(doc.Nombre(), datos); falla != nil {
				slog.Info("certipdf: no se ha podido imprimir", "error", falla)
			}
		}
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc {
				return
			}
			p.Trabajando = false
			if err != nil {
				p.Error = p.mensajeDeError(err, "pdf.error.apply")
			}
			p.Recomponer()
		})
	}()
}
