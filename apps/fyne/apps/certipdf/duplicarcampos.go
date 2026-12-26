// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Hacer otro campo igual, o repetir el mismo en otras páginas (`RepetirCampos.tsx` de la web).

// porCampo junta los sitios elegidos de cada campo.
func porCampo(cuales []campoElegido) []motor.CampoDuplicado {
	var out []motor.CampoDuplicado
	for _, c := range cuales {
		i := slices.IndexFunc(out, func(x motor.CampoDuplicado) bool { return x.Nombre == c.nombre })
		if i < 0 {
			i, out = len(out), append(out, motor.CampoDuplicado{Nombre: c.nombre})
		}
		out[i].Sitios = append(out[i].Sitios, c.sitio)
	}
	return out
}

func (p *Pantalla) duplicarCampos(cuales []campoElegido) {
	p.Aplicar(api.PDFCambio{Op: "duplicar-campos", Datos: porCampo(cuales)}, p.t("pdf.saved.fieldsCreated"), func(bien bool) {
		p.duplicando = bien // el documento nuevo aún se está leyendo
	})
}

// elegirLosDuplicados deja elegidos los que hay de más en el documento nuevo.
func (p *Pantalla) elegirLosDuplicados(c *Contenido) {
	if !p.duplicando || p.Contenido == nil {
		return
	}
	p.duplicando = false
	p.campos = losQueNoEstaban(p.Contenido.Campos, c.Campos)
	p.marcoEnfocado = true
}

// losQueNoEstaban son los sitios que antes no había.
func losQueNoEstaban(antes, ahora []Campo) []campoElegido {
	habia := map[string][]SitioDeCampo{}
	for _, x := range antes {
		habia[x.Nombre] = slices.Clone(x.Sitios)
	}
	var out []campoElegido
	for _, x := range ahora {
		for i, s := range x.Sitios {
			suyos := habia[x.Nombre]
			j := slices.IndexFunc(suyos, func(o SitioDeCampo) bool { return o.Pagina == s.Pagina && o.Rect == s.Rect })
			if j < 0 {
				out = append(out, campoElegido{x.Nombre, i})
			} else {
				habia[x.Nombre] = slices.Delete(suyos, j, j+1)
			}
		}
	}
	return out
}

type dialogoRepetir struct {
	dialogoDePaginas
	cuales  []campoElegido
	paginas *campoDePaginas
}

func nuevoDialogoRepetir(a *dialogoAbierto, cuales []campoElegido) *dialogoRepetir {
	return &dialogoRepetir{dialogoDePaginas: dialogoDePaginas{a: a}, cuales: cuales, paginas: nuevoCampoDePaginas(a.p.Contenido.Total, a.rehacer)}
}

func (d *dialogoRepetir) vista(ancho float32) fyne.CanvasObject {
	a := d.a
	_, bien := d.paginas.cuantas()
	d.pie(a.t("pdf.apply"), !bien, func() {
		a.aplicarCon(api.PDFCambio{Op: "duplicar-campos", Datos: d.datos()}, a.t("pdf.saved.fieldsCreated"))
	})
	return d.montar(d.paginas.vista(a.p.tv, "", ancho))
}

func (d *dialogoRepetir) datos() []motor.CampoDuplicado {
	var paginas []int
	escrito := d.paginas.texto()
	for n := 1; n <= d.paginas.total; n++ {
		if escrito == "" || slices.Contains(paginasEscritas(escrito, d.paginas.total), n) {
			paginas = append(paginas, n-1)
		}
	}
	out := porCampo(d.cuales)
	for i := range out {
		out[i].Paginas = paginas
	}
	return out
}

func (p *Pantalla) abrirRepetirCampos(cuales []campoElegido) {
	p.montarDialogo(p.t("pdf.field.repeat"), ui.DialogoSM, func(a *dialogoAbierto) pintaDialogo {
		return nuevoDialogoRepetir(a, cuales).vista
	})
}
