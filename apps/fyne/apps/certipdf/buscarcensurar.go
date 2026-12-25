// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// patronesCensura son los datos personales que se saben buscar (`PATRONES_CENSURA` de
// censurarBusqueda.ts); es también el sufijo de su rótulo.
var patronesCensura = []string{"identidad", "iban", "tarjeta", "correo", "telefono"}

// maxListaCensura es cuántas apariciones se enseñan; las demás se marcan igual.
const maxListaCensura = 200

// ZonaEncontrada es una aparición de lo buscado: su página (desde 0), lo que dice y sus
// rectángulos, uno por renglón.
type ZonaEncontrada struct {
	Pagina int    `json:"pagina"`
	Texto  string `json:"texto"`
	Zonas  []Rect `json:"zonas"`
	// Antes y Despues es lo que la rodea, y Comentario y Marcador, cuál de ellos es si no
	// está escrita en la página: solo si se piden (hallazgos.go).
	Antes      string `json:"antes"`
	Despues    string `json:"despues"`
	Comentario *int   `json:"comentario"`
	Marcador   *int   `json:"marcador"`
}

// zonasEncontradas es lo que contesta `buscar-zonas`.
type zonasEncontradas struct {
	Coincidencias []ZonaEncontrada `json:"coincidencias"`
	SinTexto      []int            `json:"sin_texto"`
	HayMas        bool             `json:"hay_mas"`
}

// censurarBuscando es el estado de «Buscar para censurar», el `BuscarParaCensurar` de
// Paneles.tsx: lo encontrado se revisa en la lista y pasa a ser marcas de censura, las
// mismas que se dibujan a mano. Aquí no se destruye nada.
type censurarBuscando struct {
	abierto, entera, buscando, fallo bool
	patrones                         []string
	hallado                          *zonasEncontradas
	descartadas                      map[int]bool
	// alMarcar pone al día el botón que depende de las casillas sin rehacer el panel, que
	// le quitaría el foco a quien las recorre con el teclado.
	alMarcar func()
}

// marcasDeLoHallado son las marcas de lo encontrado, menos lo que se ha descartado.
func marcasDeLoHallado(encontradas []ZonaEncontrada, descartadas map[int]bool) []ZonaCensura {
	var out []ZonaCensura
	for i, c := range encontradas {
		if descartadas[i] {
			continue
		}
		for _, r := range c.Zonas {
			out = append(out, ZonaCensura{Pagina: c.Pagina, Rect: r})
		}
	}
	return out
}

// anadirMarcas suma las nuevas a las que ya hay sin repetir ninguna: buscar dos veces lo
// mismo no marca doble.
func anadirMarcas(ya, nuevas []ZonaCensura) []ZonaCensura {
	for _, z := range nuevas {
		if marcaEn(ya, z) == nil {
			ya = append(ya, z)
		}
	}
	return ya
}

func (b *panelBuscar) cajaCensurar() fyne.CanvasObject {
	l, c := b.l, &b.censurar
	resumen := nuevoDetalles(b.t("pdf.redactSearch.title"), c.abierto, func(a bool) {
		c.abierto = a
		b.rehacer()
	})
	dentro := []fyne.CanvasObject{resumen}
	if c.abierto {
		ancho := anchoUtil() - 2*tema.Borde - 2*tema.Espacio(2)
		cuerpo := []fyne.CanvasObject{notaDialogo(b.t("pdf.redactSearch.help"), ancho)}
		casilla := func(clave string, marcada bool, alCambiar func(bool)) {
			o := casillaDeFirma(b.t(clave), marcada, func(v bool) { alCambiar(v); c.alMarcar() })
			o.esc, o.ancho = tema.Texto2XS, ancho
			cuerpo = append(cuerpo, o)
		}
		for _, p := range patronesCensura {
			casilla("pdf.redactSearch."+p, slices.Contains(c.patrones, p), func(v bool) {
				c.patrones = slices.DeleteFunc(c.patrones, func(x string) bool { return x == p })
				if v {
					c.patrones = append(c.patrones, p)
				}
			})
		}
		casilla("pdf.redactSearch.word", c.entera, func(v bool) { c.entera = v })
		rotulo := "pdf.redactSearch.find"
		if c.buscando {
			rotulo = "pdf.replace.checking"
		}
		buscar := botonPanel(b.t(rotulo), tema.Texto2XS, tema.Espacio(1), b.buscarZonas)
		c.alMarcar = func() {
			buscar.Inerte = c.buscando || l.trabajando() || (strings.TrimSpace(b.consulta) == "" && len(c.patrones) == 0)
			buscar.Refresh()
		}
		c.alMarcar()
		cuerpo = append(cuerpo, container.New(alPrincipio{}, buscar))
		cuerpo = append(cuerpo, b.halladoVista(ancho)...)
		dentro = append(dentro, container.New(ui.Margen{Arr: tema.Espacio(2)},
			container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, cuerpo...)))
	}
	return nuevoRecuadroDe(container.New(ui.Columna{}, dentro...), anchoUtil())
}

// halladoVista es lo encontrado, con una casilla por aparición para dejar fuera las que no.
func (b *panelBuscar) halladoVista(ancho float32) []fyne.CanvasObject {
	l, c := b.l, &b.censurar
	if c.fallo {
		return []fyne.CanvasObject{ui.NuevoRotulo(b.t("pdf.error.apply"), tema.Texto2XS, ui.Normal, "danger-text")}
	}
	if c.hallado == nil {
		return nil
	}
	todas := c.hallado.Coincidencias
	var out []fyne.CanvasObject
	if len(todas) == 0 {
		out = append(out, ui.NuevoRotulo(b.t("pdf.replace.none"), tema.Texto2XS, ui.Normal, "text-subtle"))
	}
	// Lo que no se ha podido mirar se dice: creer que se ha buscado en todo es la forma de
	// mandar un nombre sin tapar.
	if n := len(c.hallado.SinTexto); n > 0 {
		out = append(out, avisoAmbar(l.t("pdf.redactSearch.scanned", i18n.Vars{"n": n}), ancho))
	}
	if c.hallado.HayMas {
		out = append(out, avisoAmbar(b.t("pdf.redactSearch.more"), ancho))
	}
	if len(todas) == 0 {
		return out
	}
	marcar := botonPrimario("", tema.TextoXS, tema.Espacio(3), tema.Espacio(1.5), b.marcarHallado)
	pie := container.New(alPrincipio{}, marcar)
	alMarcar := func() {
		marcar.Texto = l.t("pdf.redactSearch.mark", i18n.Vars{"n": len(todas) - len(c.descartadas)})
		marcar.Inerte = l.trabajando() || len(c.descartadas) == len(todas)
		marcar.Refresh()
		pie.Refresh()
	}
	alMarcar()
	return append(out, b.elegirHallados(todas, c.descartadas, ancho, alMarcar), pie)
}

// elegirHallados es la lista de lo encontrado, con una casilla en cada uno para dejarlo fuera.
func (b *panelBuscar) elegirHallados(todas []ZonaEncontrada, descartadas map[int]bool, ancho float32, alMarcar func()) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, 0, min(len(todas), maxListaCensura)+1)
	for i, z := range todas[:min(len(todas), maxListaCensura)] {
		filas = append(filas, b.filaHallada(z, !descartadas[i], ancho, func(v bool) {
			if v {
				delete(descartadas, i)
			} else {
				descartadas[i] = true
			}
			alMarcar()
		}))
	}
	if resto := len(todas) - maxListaCensura; resto > 0 {
		filas = append(filas, ui.NuevoRotulo(fmt.Sprintf("+%d", resto), tema.Texto2XS, ui.Normal, "text-subtle"))
	}
	lista := container.NewVScroll(container.New(ui.Columna{Hueco: tema.Espacio(1)}, filas...))
	return container.New(topeAlto{alto: tema.Espacio(40)}, lista)
}

// filaHallada es la casilla con la página y, debajo, lo que se va a marcar. La web lo pone
// en una línea y lo recorta; aquí el texto, que es el rótulo de la casilla, va entero.
func (b *panelBuscar) filaHallada(z ZonaEncontrada, elegida bool, ancho float32, alElegir func(bool)) fyne.CanvasObject {
	l := b.l
	dentro := ancho - 2*tema.Espacio(2)
	n := z.Pagina + 1
	marca := casillaDeFirma(z.Texto, elegida, alElegir)
	marca.esc, marca.ancho = tema.Texto2XS, dentro
	ir := enlaceBoton(l.t("pdf.page.n", i18n.Vars{"n": l.c.NombreDePagina(n)}), "primary-text", func() {
		if l.AlIrA != nil {
			l.AlIrA(n)
		}
	})
	fondo := ui.NuevoLiso("bg-subtle")
	fondo.Radio = tema.RadioSM
	return container.NewStack(fondo, container.New(ui.Margen{Izq: tema.Espacio(2), Arr: tema.Espacio(1), Der: tema.Espacio(2), Abj: tema.Espacio(1)},
		container.New(ui.Columna{}, container.New(alPrincipio{}, ir), marca)))
}

// buscarZonas pregunta al motor dónde está, letra a letra, lo que se busca.
func (b *panelBuscar) buscarZonas() {
	p, c := b.l.pant, &b.censurar
	if p == nil || p.doc == nil {
		return
	}
	textos := []string{}
	if strings.TrimSpace(b.consulta) != "" {
		textos = append(textos, b.consulta)
	}
	busqueda, _ := json.Marshal(map[string]any{"textos": textos, "patrones": c.patrones, "palabra_entera": c.entera})
	c.buscando, c.fallo, c.hallado, c.descartadas = true, false, nil, map[int]bool{}
	b.rehacer()
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r zonasEncontradas
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "buscar-zonas", "busqueda": string(busqueda)}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			c.buscando, c.fallo = false, err != nil
			if err == nil {
				c.hallado = &r
			}
			b.rehacer()
		})
	}()
}

// marcarHallado pasa lo encontrado a marcas de censura sobre las hojas.
func (b *panelBuscar) marcarHallado() {
	p, c := b.l.pant, &b.censurar
	if p == nil || c.hallado == nil {
		return
	}
	nuevas := marcasDeLoHallado(c.hallado.Coincidencias, c.descartadas)
	c.hallado = nil
	p.marcarCensura(nuevas)
	b.rehacer()
}
