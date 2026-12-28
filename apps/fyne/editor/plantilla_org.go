// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"context"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// PlantillaOrg son las entradas del menú «Archivo» para la biblioteca de plantillas de la
// organización (`PlantillaOrgItems.tsx`): guardar este documento como plantilla o como
// bloque, publicar una versión nueva y quitarlo. Quién puede cada cosa lo decide el
// servicio —marcar y quitar, quien administra la organización; publicar, quien edita el
// documento—: aquí solo se ofrece lo que esta persona puede hacer.
type PlantillaOrg struct {
	Servicio
	ID     string
	Idioma string
	// Antes da lo que hay que guardar antes de publicar: la versión sale de lo que el
	// servicio tiene, y sin eso le faltaría lo último escrito. Se pide en el hilo de la
	// interfaz; nil, o nil de vuelta, no hay nada.
	Antes func() func() error
}

// consultar pide el estado y llama a `listo` en el hilo de la interfaz. Un fallo no llama a
// nadie: sin saber qué se puede hacer no se ofrece nada, como en la web.
func (p *PlantillaOrg) consultar(listo func(api.DocOrgTemplate)) {
	p.lanzar(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		if ficha, err := p.Svc.OrgTemplate(ctx, p.ID, p.Idioma); err == nil {
			fyne.Do(func() { listo(ficha) })
		}
	})
}

// hacer guarda lo pendiente, manda la orden y dice cómo ha ido.
func (p *PlantillaOrg) hacer(claveBien string, orden func(context.Context) error) {
	var antes func() error
	if p.Antes != nil {
		antes = p.Antes()
	}
	p.lanzar(func() {
		var err error
		if antes != nil {
			err = antes()
		}
		if err == nil {
			ctx, cancelar := p.ctx()
			defer cancelar()
			err = orden(ctx)
		}
		fyne.Do(func() {
			if err != nil {
				p.avisar(ui.AvisoPeligro, "orgTemplate.msg.failed")
				return
			}
			p.avisar(ui.AvisoExito, claveBien)
		})
	})
}

// entradas son las que tocan con esa ficha, con su separador delante; ninguna si esta
// persona no puede hacer nada.
func (p *PlantillaOrg) entradas(c *Contexto, ficha api.DocOrgTemplate) []fyne.CanvasObject {
	out := []fyne.CanvasObject{ui.NuevoSeparadorMenu()}
	poner := func(clave, claveBien string, orden func(context.Context) error) {
		e := ui.NuevoElementoMenu(c.Traducir(clave), iconos.Ninguno, func() { p.hacer(claveBien, orden) })
		e.Denso, e.Inerte = true, c.SinRed
		out = append(out, e)
	}
	marcar := func(bloque bool) func(context.Context) error {
		return func(ctx context.Context) error { return p.Svc.MarkOrgTemplate(ctx, p.ID, bloque) }
	}
	if ficha.Template == nil && ficha.CanManage && !c.SoloLectura {
		poner("orgTemplate.mark", "orgTemplate.msg.marked", marcar(false))
		poner("orgBlock.mark", "orgBlock.msg.marked", marcar(true))
	}
	if ficha.Template != nil && !c.SoloLectura {
		poner("orgTemplate.publish", "orgTemplate.msg.published",
			func(ctx context.Context) error { return p.Svc.PublishOrgTemplate(ctx, p.ID) })
	}
	if ficha.Template != nil && ficha.CanManage {
		poner("orgTemplate.unmark", "orgTemplate.msg.removed",
			func(ctx context.Context) error { return p.Svc.UnmarkOrgTemplate(ctx, p.ID) })
	}
	if len(out) == 1 {
		return nil
	}
	return out
}

// ponerPlantillaOrg añade esas entradas al menú recién abierto, cuando llega el estado: van
// tras «Hacer una copia» y antes del separador y «volver», que son siempre las dos últimas.
// Se pregunta en cada apertura, como la web.
func (b *BotonArchivo) ponerPlantillaOrg(m *ui.Menu) {
	p := b.ctx.PlantillaOrg
	if p == nil || b.ctx.SinRed {
		return
	}
	p.consultar(func(ficha api.DocOrgTemplate) {
		nuevas := p.entradas(b.ctx, ficha)
		if len(nuevas) == 0 || !m.Abierto() {
			return
		}
		m.Elementos = slices.Insert(slices.Clone(m.Elementos), len(m.Elementos)-2, nuevas...)
		b.ajustarAncho(m)
		m.Reemplazar(m.Elementos...)
	})
}
