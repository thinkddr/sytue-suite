// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Cómo pide abrirse un documento: lo que se hace con ello (`comoSeAbre.ts`) y el formulario
// de las propiedades que lo cambia (`VistaInicial.tsx`). Lo que el visor no sabe hacer —una
// sola página cada vez, esconder el panel— se queda como estaba.

// panelQuePide es el panel con que se abre; el de páginas, si no dice ninguno de los de aquí.
func panelQuePide(c *Contenido) PanelActivo {
	if c == nil || c.Apertura == nil {
		return PanelPaginas
	}
	return map[string]PanelActivo{
		"marcadores": PanelIndice, "adjuntos": PanelAdjuntos, "capas": PanelEditar,
	}[c.Apertura.Panel]
}

// sitioQuePide es la página y el zoom con que se abre.
func (p *Pantalla) sitioQuePide() sitio {
	v := p.Contenido.Apertura
	s := p.sitioDeAhora()
	s.Pagina = v.Pagina + 1
	switch n, err := strconv.ParseFloat(v.Zoom, 64); {
	case v.Zoom == "pagina":
		s.Ajuste = nombresDeAjuste[AjustePagina]
	case err == nil:
		s.Ajuste, s.Zoom = nombresDeAjuste[AjusteLibre], min(max(n/100, zoomMinimo), zoomMaximo)
	}
	return s
}

// avisarTitulo: el nombre del fichero, o el título del documento si él lo pide.
func (p *Pantalla) avisarTitulo() {
	if p.AlTitulo == nil || p.doc == nil {
		return
	}
	nombre := p.doc.Nombre()
	if v, titulo := p.Contenido.Apertura, p.Contenido.Huella.Titulo; v != nil && v.Titulo && titulo != "" {
		nombre = titulo
	}
	p.AlTitulo(nombre)
}

// opcionDeApertura es una de un desplegable: lo que se guarda y su rótulo.
type opcionDeApertura struct{ id, rotulo string }

var (
	zoomsDeApertura         = []string{"50", "75", "100", "125", "150", "200", "400"}
	disposicionesDeApertura = []opcionDeApertura{
		{"una", "pdf.initial.layout.single"},
		{"continua", "pdf.initial.layout.continuous"},
		{"dos", "pdf.initial.layout.two"},
		{"dos-continua", "pdf.initial.layout.twoContinuous"},
		{"dos-portada", "pdf.initial.layout.cover"},
		{"dos-portada-continua", "pdf.initial.layout.coverContinuous"},
	}
	panelesDeApertura = []opcionDeApertura{
		{"ninguno", "pdf.initial.panel.none"},
		{"marcadores", "pdf.panel.outline"},
		{"miniaturas", "pdf.panel.pages"},
		{"adjuntos", "pdf.panel.attachments"},
		{"capas", "pdf.edit.layers"},
		{"completa", "pdf.initial.panel.full"},
	}
)

// formularioDeApertura es «Cómo se abre el documento», en el diálogo de las propiedades.
type formularioDeApertura struct {
	a      *dialogoAbierto
	v      motor.VistaInicial
	pagina *ui.Entrada
}

func nuevoFormularioDeApertura(a *dialogoAbierto) *formularioDeApertura {
	f := &formularioDeApertura{a: a}
	if v := a.p.Contenido.Apertura; v != nil {
		f.v = *v
	}
	return f
}

func (f *formularioDeApertura) vista(ancho float32) fyne.CanvasObject {
	a := f.a
	if f.pagina == nil {
		f.pagina = entradaDialogo("", ancho)
		f.pagina.PonerTexto(strconv.Itoa(f.v.Pagina + 1))
		conIntro(f.pagina, f.guardar)
	}
	suyos := zoomsDeApertura
	if _, err := strconv.Atoi(f.v.Zoom); err == nil && !slices.Contains(suyos, f.v.Zoom) {
		suyos = append(slices.Clone(suyos), f.v.Zoom)
	}
	zooms := append(make([]opcionDeApertura, 0, 2+len(suyos)),
		opcionDeApertura{"pagina", a.t("pdf.zoom.page")}, opcionDeApertura{"ancho", a.t("pdf.zoom.width")})
	for _, z := range suyos {
		rotulo := z + " %"
		if z == "100" {
			rotulo = a.t("pdf.initial.actual")
		}
		zooms = append(zooms, opcionDeApertura{z, rotulo})
	}
	guardar := botonPanel(a.t("pdf.initial.save"), tema.TextoXS, tema.Espacio(1.5), f.guardar)
	guardar.Inerte = a.p.Trabajando
	partes := []fyne.CanvasObject{textoDeDialogo(a.t("pdf.initial.title"), ancho)}
	if f.v.OtraAccion {
		partes = append(partes, avisoAmbar(a.t("pdf.initial.other"), ancho))
	}
	partes = append(partes,
		etiquetado(a.t("pdf.outline.pageLabel"), ancho, f.pagina),
		f.elegir("pdf.ribbon.group.zoom", &f.v.Zoom, zooms, ancho),
		f.elegir("pdf.initial.layout", &f.v.Disposicion, f.traducidas(disposicionesDeApertura), ancho),
		f.elegir("pdf.initial.panel", &f.v.Panel, f.traducidas(panelesDeApertura), ancho),
		casillaDeDialogo(a.t("pdf.initial.showTitle"), f.v.Titulo, ancho, func(si bool) { f.v.Titulo = si }),
		container.New(alPrincipio{}, guardar))
	return container.New(conLineaArriba{sep: tema.Espacio(3)}, filetePanel(),
		container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...))
}

func (f *formularioDeApertura) traducidas(de []opcionDeApertura) []opcionDeApertura {
	out := make([]opcionDeApertura, len(de))
	for i, o := range de {
		out[i] = opcionDeApertura{o.id, f.a.t(o.rotulo)}
	}
	return out
}

// elegir es un desplegable con «Lo decide el lector» delante, que es no decir nada.
func (f *formularioDeApertura) elegir(clave string, donde *string, opciones []opcionDeApertura, ancho float32) fyne.CanvasObject {
	rotulos := append(make([]string, 0, 1+len(opciones)), f.a.t("pdf.initial.auto"))
	elegida := 0
	for i, o := range opciones {
		rotulos = append(rotulos, o.rotulo)
		if o.id == *donde {
			elegida = i + 1
		}
	}
	s := selectorDialogo(rotulos, elegida, ancho, func(i int) {
		*donde = ""
		if i > 0 {
			*donde = opciones[i-1].id
		}
	})
	s.Rotulo = f.a.t(clave)
	return etiquetado(s.Rotulo, ancho, s)
}

func (f *formularioDeApertura) guardar() {
	n, err := strconv.Atoi(strings.TrimSpace(f.pagina.Texto()))
	if f.a.p.Trabajando || err != nil || n < 1 || n > f.a.p.Contenido.Total {
		return
	}
	f.v.Pagina = n - 1
	f.a.aplicarCon(api.PDFCambio{Op: "apertura", Datos: f.v}, f.a.t("pdf.initial.saved"))
}
