// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"slices"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// PLANTILLAS PROPIAS: una nota marcada con «Guardar como plantilla» (marcas.go) se ofrece en el
// «…» de la captura, debajo de las tres de siempre. La plantilla ES esa nota: cambiarla cambia
// lo que se copia, y no hay un segundo sitio donde mantenerla.

// alternarPlantilla marca o desmarca una nota como plantilla y, al marcarla, dice dónde está.
func (p *Pantalla) alternarPlantilla(n Nota) {
	p.lanzar(func() error {
		err := p.alternarMarca(n.ID, clavePlantilla)
		if err == nil && !marcada(n.Datos, clavePlantilla) {
			p.avisar(ui.AvisoExito, p.tr.T("template.saved", nil), "")
		}
		return err
	})
}

// plantillasPropias son las que se ofrecen: las sabidas y, en un cifrado abierto, las suyas,
// que no se guardan en ningún sitio.
func (p *Pantalla) plantillasPropias() []Reciente {
	if p.activo.Cifrado && !p.bloqueado {
		return append(slices.Clone(p.recuerdos.plantillas), p.plantillasDe(p.notas)...)
	}
	return p.recuerdos.plantillas
}

// entradasPlantillas son las del menú: separadas y con su rótulo.
func (p *Pantalla) entradasPlantillas() []fyne.CanvasObject {
	propias := p.plantillasPropias()
	if len(propias) == 0 {
		return nil
	}
	rotulo := ui.NuevoElementoMenu(p.tr.T("template.own", nil), iconos.Ninguno, nil)
	rotulo.Inerte = true
	out := []fyne.CanvasObject{ui.NuevoSeparadorMenu(), rotulo}
	for _, r := range propias {
		out = append(out, ui.NuevoElementoMenu(cmp.Or(r.Titulo, p.tr.T("note.untitled", nil)), iconos.Ninguno, func() {
			if p.puedeCapturar() && !p.bloqueado && !p.creando {
				p.usarPlantilla(r)
			}
		}))
	}
	return out
}

// usarPlantilla crea una nota con lo que la plantilla tiene AHORA. Si se borró o dejó de serlo
// en otro sitio, se olvida en vez de ofrecerla otra vez.
func (p *Pantalla) usarPlantilla(r Reciente) {
	aqui, notas := r.Cuaderno == p.activo.ID, p.notas
	destino := p.activo.ID
	p.lanzar(func() error {
		if !aqui {
			ctx, cancelar := p.ctx()
			defer cancelar()
			lista, err := p.svc.ListNotes(ctx, r.Cuaderno)
			if err != nil {
				p.enHilo(func() { p.fallo("error.loadFailed", err) })
				return err
			}
			notas = DeNotas(lista)
		}
		i := slices.IndexFunc(notas, func(n Nota) bool { return n.ID == r.Nota })
		if i < 0 || !marcada(notas[i].Datos, clavePlantilla) {
			p.enHilo(func() {
				p.recuerdos.plantillas = slices.DeleteFunc(slices.Clone(p.recuerdos.plantillas), func(x Reciente) bool { return x.Nota == r.Nota })
				p.guardarRecuerdo("plantillas", p.recuerdos.plantillas)
				p.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, p.tr.T("template.gone", nil), ""))
			})
			return nil
		}
		origen := baseEnClaro(notas[i])
		datos, err := sinMarcas(origen.Data)
		if err != nil {
			p.enHilo(func() { p.fallo("note.saveFailed", err) })
			return err
		}
		var campos map[string]string
		p.enHiloEsperar(func() { campos = p.datosDePlantilla(time.Now()) })
		return p.crearEn(api.NoteInput{
			Kind: "text", Title: rellenarPlantilla(origen.Title, campos, false),
			Content: rellenarPlantilla(origen.Content, campos, true), Data: datos,
		}, destino, func() {
			if p.activo.ID == destino {
				p.enfoque = "all"
			}
		})
	})
}

// LOS DATOS QUE SE RELLENAN al usar una plantilla: `{{date}}`, `{{time}}`, `{{weekday}}` y
// `{{notebook}}`, en el título y en el cuerpo. Los nombres no se traducen: la misma plantilla
// sirve en la web, que tiene los mismos casos (`testdata/plantilla_datos.json`). Mientras es
// plantilla, son texto.
var reDatoPlantilla = expresion.Perezosa(`\{\{\s*([a-z]+)\s*\}\}`)

// rellenarPlantilla cambia cada dato por su valor; uno que no se conoce se queda como está.
// Con `cuerpo`, el valor va escapado.
func rellenarPlantilla(texto string, datos map[string]string, cuerpo bool) string {
	return reDatoPlantilla.ReplaceAllStringFunc(texto, func(s string) string {
		v, ok := datos[reDatoPlantilla.FindStringSubmatch(s)[1]]
		switch {
		case !ok:
			return s
		case cuerpo:
			return htmltext.Escape(v)
		}
		return v
	})
}

// datosDePlantilla son los valores de ahora, en el cuaderno abierto.
func (p *Pantalla) datosDePlantilla(ahora time.Time) map[string]string {
	return map[string]string{
		"date":     i18n.FormatDateLong(p.loc, ahora),
		"time":     ahora.Format("15:04"),
		"weekday":  i18n.WeekdaysLong(p.loc)[(int(ahora.Weekday())+6)%7],
		"notebook": cmp.Or(p.activo.Titulo, p.tr.T("notebook.untitled", nil)),
	}
}
