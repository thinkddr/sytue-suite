// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Los destinos con nombre del documento, bajo el índice: ir a uno, ponerlo en lo que se ve,
// cambiarle el nombre y quitarlo. Es `DestinosConNombre.tsx`, con su `destinos.ts`.

const (
	// destinosQueSeVen de una vez: un libro trae miles, y para eso está buscar.
	destinosQueSeVen = 200
	// Con menos caben de un vistazo.
	muchosDestinos = 12
)

type panelDestinos struct {
	listaPlegada
	leidos    *motor.DestinosDelDocumento
	campo     *ui.Entrada
	porPagina bool
}

// destinos es la sección, si hay alguno o se está editando el índice. Una vez puesta se queda:
// al quitar el último se puede poner otro.
func (l *PanelLateral) destinos(ancho float32) []fyne.CanvasObject {
	if l.destinosP == nil {
		if l.c.Destinos == 0 && l.indiceP == nil {
			return nil
		}
		x := &panelDestinos{}
		x.listaPlegada = listaPlegada{
			l: l, titulo: "pdf.dest.title", ayuda: "pdf.dest.help",
			total: func() int { return l.c.Destinos },
			pedir: x.pedir, desplegado: x.desplegado, menus: x.menus,
		}
		l.destinosP = x
	}
	return []fyne.CanvasObject{l.destinosP.enElPanel(ancho)}
}

func (x *panelDestinos) pedir(listo func(error)) {
	x.l.pant.leerDestinos(func(d motor.DestinosDelDocumento, err error) {
		if err == nil {
			x.leidos = &d
		}
		listo(err)
	})
}

func (x *panelDestinos) desplegado(ancho float32, quieto bool) []fyne.CanvasObject {
	var partes []fyne.CanvasObject
	if x.leidos != nil {
		if len(x.leidos.Destinos) > 1 {
			partes = append(partes, x.buscarYOrdenar(ancho)...)
		}
		todos := x.enOrden()
		seVen := todos[:min(len(todos), destinosQueSeVen)]
		filas := make([]fyne.CanvasObject, len(seVen))
		for i, d := range seVen {
			filas[i] = x.fila(x.filaDe(d, i), ancho, quieto)
		}
		partes = append(partes, container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...))
		switch {
		case x.buscado() != "" && len(todos) == 0:
			partes = append(partes, notaDialogo(x.t("pdf.dest.none"), ancho))
		case len(todos) > len(seVen) || x.leidos.Total > len(x.leidos.Destinos):
			partes = append(partes, notaDialogo(x.l.t("pdf.dest.limit", i18n.Vars{
				"n": strconv.Itoa(len(seVen)), "total": strconv.Itoa(x.leidos.Total),
			}), ancho))
		}
	}
	return append(partes, x.botonDePoner(x.l.t("pdf.dest.add", i18n.Vars{"n": strconv.Itoa(max(x.l.PaginaActual, 1))}), quieto, x.poner))
}

func (x *panelDestinos) menus() []menuDeFila {
	if x.leidos == nil {
		return nil
	}
	todos := x.enOrden()
	out := make([]menuDeFila, len(todos))
	for i, d := range todos {
		out[i] = menuDeFila{string(d.ID), d.Nombre}
	}
	return out
}

func (x *panelDestinos) buscado() string {
	if x.campo == nil {
		return ""
	}
	return strings.TrimSpace(x.campo.Texto())
}

func (x *panelDestinos) buscarYOrdenar(ancho float32) []fyne.CanvasObject {
	var partes []fyne.CanvasObject
	if len(x.leidos.Destinos) > muchosDestinos || x.buscado() != "" {
		if x.campo == nil {
			x.campo = nuevoCampoPanel(x.t("pdf.dest.search"), tema.Espacio(1.5), 4, ancho)
			x.campo.Busqueda = true
			x.campo.AlCambiar(func(string) { x.rehacer() })
		}
		partes = append(partes, x.campo)
	}
	orden := mandoDe(&x.mandos, "orden", func() *ui.Selector {
		s := ui.NuevoSelector([]string{x.t("common.name"), x.t("pdf.outline.pageLabel")}, func(i int) {
			x.porPagina = i == 1
			x.rehacer()
		})
		s.Rotulo, s.Ancho = x.t("list.sort.label"), ancho
		s.Propio = &ui.SelectorPropio{Campo: campoPanel(tema.Espacio(1)), Alto: ui.SueloTactil(ui.AltoSelectNativoXS)}
		return s
	})
	return append(partes, conRotulo(x.t("list.sort.label"), orden))
}

// enOrden son los que se llaman como se busca. Los que no llevan a ninguna página, al final.
func (x *panelDestinos) enOrden() []motor.DestinoConNombre {
	return destinosEnOrden(x.leidos.Destinos, x.buscado(), x.porPagina, x.l.pant.Idioma)
}

func destinosEnOrden(todos []motor.DestinoConNombre, busca string, porPagina bool, idioma string) []motor.DestinoConNombre {
	// «sección 2» antes que «sección 10».
	nombres := collate.New(language.Make(idioma), collate.Numeric)
	out := slices.DeleteFunc(slices.Clone(todos), func(d motor.DestinoConNombre) bool { return !buscar.Contiene(d.Nombre, busca) })
	lugar := func(d motor.DestinoConNombre) int {
		if d.Pagina < 0 {
			return math.MaxInt
		}
		return d.Pagina
	}
	slices.SortStableFunc(out, func(a, b motor.DestinoConNombre) int {
		if porPagina {
			if n := cmp.Or(cmp.Compare(lugar(a), lugar(b)), cmp.Compare(alturaDe(a), alturaDe(b))); n != 0 {
				return n
			}
		}
		return nombres.CompareString(a.Nombre, b.Nombre)
	})
	return out
}

func alturaDe(d motor.DestinoConNombre) float64 {
	if d.Altura == nil {
		return 0
	}
	return *d.Altura
}

// detalle es cómo se ve al llegar y quién lo usa.
func (x *panelDestinos) detalle(d motor.DestinoConNombre) string {
	var partes []string
	switch {
	case d.Pagina < 0:
		partes = append(partes, x.t("pdf.dest.noTarget"))
	case d.Zoom == "pagina":
		partes = append(partes, x.t("pdf.zoom.page"))
	case d.Zoom == "ancho":
		partes = append(partes, x.t("pdf.zoom.width"))
	case d.Zoom != "":
		partes = append(partes, d.Zoom+" %")
	}
	if d.Enlaces > 0 || d.Marcadores > 0 {
		partes = append(partes, x.usos(d))
	}
	if d.Apertura {
		partes = append(partes, x.t("pdf.dest.opens"))
	}
	return strings.Join(partes, " · ")
}

func (x *panelDestinos) usos(d motor.DestinoConNombre) string {
	return x.l.t("pdf.dest.used", i18n.Vars{"e": strconv.Itoa(d.Enlaces), "m": strconv.Itoa(d.Marcadores)})
}

func (x *panelDestinos) filaDe(d motor.DestinoConNombre, i int) filaPlegada {
	m := Marcador{Titulo: d.Nombre, Pagina: d.Pagina, Altura: d.Altura}
	return filaPlegada{
		id: string(d.ID), detalle: x.detalle(d), m: m, ir: func() { x.l.irAlMarcador(m) },
		opciones: x.l.t("pdf.dest.options", i18n.Vars{"v": d.Nombre}),
		menu: []opcionDeFila{
			{"file.rename", func() {
				x.pedirNombre(&d, func(nombre string) {
					if nombre != d.Nombre {
						x.cambiar(motor.CambioDeDestino{ID: d.ID, Nombre: nombre}, trasUnCambio{nombre, i})
					}
				})
			}},
			{"pdf.dest.move", func() {
				x.cambiar(motor.CambioDeDestino{ID: d.ID, Sitio: x.l.pant.sitioQueSeVe()}, trasUnCambio{d.Nombre, i})
			}},
			{"pdf.dest.remove", func() { x.quitar(d, i) }},
		},
	}
}

// poner añade uno donde se está al pedirlo.
func (x *panelDestinos) poner() {
	if x.l.pant == nil {
		return
	}
	aqui := x.l.pant.sitioQueSeVe()
	x.pedirNombre(nil, func(nombre string) {
		x.cambiar(motor.CambioDeDestino{Nombre: nombre, Sitio: aqui}, trasUnCambio{})
	})
}

func (x *panelDestinos) pedirNombre(de *motor.DestinoConNombre, si func(string)) {
	valor := ""
	if de != nil {
		valor = de.Nombre
	}
	x.l.pant.preguntarCon(x.t("pdf.dest.name"), valor, ui.OpcionesPregunta{Validar: func(nombre string) string {
		for _, d := range x.leidos.Destinos {
			if d.Nombre == nombre && (de == nil || d.ID != de.ID) {
				return x.t("pdf.error.destName")
			}
		}
		return ""
	}}, func(nombre string) { si(strings.TrimSpace(nombre)) })
}

// quitar avisa antes si lo usa alguien, que se queda sin ir a ningún sitio.
func (x *panelDestinos) quitar(d motor.DestinoConNombre, i int) {
	si := func() { x.cambiar(motor.CambioDeDestino{ID: d.ID, Quitar: true}, trasUnCambio{lugar: i}) }
	if d.Enlaces == 0 && d.Marcadores == 0 && !d.Apertura {
		si()
		return
	}
	aviso := x.l.t("pdf.dest.confirm", i18n.Vars{"v": d.Nombre}) + " " + x.usos(d) + "."
	if d.Apertura {
		aviso += " " + x.t("pdf.dest.opens") + "."
	}
	x.l.pant.confirmar(aviso, x.t("pdf.dest.remove"), si)
}

func (x *panelDestinos) cambiar(c motor.CambioDeDestino, tras trasUnCambio) {
	x.tras = tras
	x.l.pant.Aplicar(api.PDFCambio{Op: opCambiarDestino, Datos: c}, x.t("pdf.saved.annotated"), nil)
}

// ---- En la pantalla ----

const opCambiarDestino = "cambiar-destino"

// destinosLeidos son los del documento tal como está: tras un cambio es otro.
type destinosLeidos struct {
	de *Contenido
	motor.DestinosDelDocumento
}

// leerDestinos los trae, si no son los que ya se trajeron.
func (p *Pantalla) leerDestinos(listo func(motor.DestinosDelDocumento, error)) {
	de, doc := p.Contenido, p.doc
	if p.leidos.de == de {
		listo(p.leidos.DestinosDelDocumento, nil)
		return
	}
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var d motor.DestinosDelDocumento
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "destinos"}, &d)
		fyne.Do(func() {
			defer p.avisarRed()
			if err == nil {
				p.leidos = destinosLeidos{de, d}
			}
			listo(d, err)
		})
	}()
}

// sitioQueSeVe es la página que se mira y a qué altura empieza lo que se ve: bajarEnLaPagina
// lleva justo ahí.
func (p *Pantalla) sitioQueSeVe() *motor.SitioDeDestino {
	s := &motor.SitioDeDestino{Pagina: p.PaginaActual - 1}
	if y := p.arriba(p.PaginaActual); p.enColumna() == nil && p.giro == 0 && p.desplazar != nil && y >= 0 {
		baja := float64(p.desplazar.Offset.Y-y+margenIrA) / p.Zoom
		alto := p.Contenido.Paginas[s.Pagina].Alto
		baja = math.Round(min(max(baja, 0), alto)*10) / 10
		s.Altura = &baja
	}
	return s
}
