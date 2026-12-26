// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// fuentesDelDocumento son las fuentes que usa, entre sus propiedades: la que no va dentro del
// fichero se ve en cada equipo con la que haya. Se piden al desplegarlas. Es
// `FuentesDelDocumento.tsx`.
type fuentesDelDocumento struct {
	a       *dialogoAbierto
	abierto bool
	leidas  bool
	fuentes []motor.FuenteDelDocumento
	aviso   string
}

func (x *fuentesDelDocumento) vista(ancho float32) fyne.CanvasObject {
	cabeza := nuevoDetalles(x.a.t("pdf.space.fonts"), x.abierto, func(si bool) {
		x.abierto = si
		if si && !x.leidas {
			x.pedir()
		}
		x.a.rehacer()
	})
	partes := []fyne.CanvasObject{cabeza}
	if !x.abierto {
		return nuevoRecuadroDe(container.New(ui.Columna{}, partes...), ancho)
	}
	dentro := ancho - 2*(tema.Borde+tema.Espacio(2))
	if x.aviso != "" {
		partes = append(partes, notaDialogo(x.aviso, dentro))
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for _, f := range x.fuentes {
		tipo := ui.NuevoRotulo(f.Tipo, tema.TextoXS, ui.Normal, "text-muted")
		nombre := f.Nombre
		if nombre == "" {
			nombre = x.a.t("pdf.fonts.unnamed")
		}
		como, tinta := x.comoVa(f)
		partes = append(partes, container.New(conLineaArriba{sep: tema.Espacio(1)}, filetePanel(), container.New(ui.Columna{},
			container.New(anchoFijo{ancho: dentro}, container.New(aLosLados{},
				ui.NuevoParrafo(nombre, tema.TextoXS, ui.Normal, "text", v).A(dentro-tipo.MinSize().Width-tema.Espacio(2)), tipo)),
			ui.NuevoParrafo(como, tema.Texto2XS, ui.Normal, tinta, v).A(dentro))))
	}
	return nuevoRecuadroDe(container.New(ui.Columna{Hueco: tema.Espacio(1)}, partes...), ancho)
}

// comoVa dice si va dentro y, si no, con cuál se ve.
func (x *fuentesDelDocumento) comoVa(f motor.FuenteDelDocumento) (texto, tinta string) {
	switch {
	case f.Parte:
		return x.a.t("pdf.fonts.subset"), "text-subtle"
	case f.Dentro:
		return x.a.t("pdf.fonts.whole"), "text-subtle"
	case f.Parecida == "":
		return x.a.t("pdf.fonts.missing"), "warning-text"
	}
	return x.a.p.tv("pdf.fonts.similar", i18n.Vars{"v": f.Parecida}), "text-subtle"
}

func (x *fuentesDelDocumento) pedir() {
	p := x.a.p
	if p.doc == nil || p.doc.pdf == nil {
		return
	}
	x.leidas, x.aviso = true, p.t("pdf.working")
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r struct {
			Fuentes []motor.FuenteDelDocumento `json:"fuentes"`
		}
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "fuentes"}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			switch {
			case err != nil:
				x.leidas, x.aviso = false, p.mensajeDeError(err, "pdf.error.unreadable")
			case len(r.Fuentes) == 0:
				x.aviso = p.t("pdf.fonts.none")
			default:
				x.fuentes, x.aviso = r.Fuentes, ""
			}
			if x.a.abierto() {
				x.a.rehacer()
			}
		})
	}()
}
