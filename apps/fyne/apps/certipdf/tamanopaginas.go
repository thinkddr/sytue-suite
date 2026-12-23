// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"math"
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

// Los papeles que se ofrecen, en puntos y de pie. El de la primera página y el que se escribe
// no miden nada hasta que se eligen.
const (
	papelDeLaPrimera = "pdf.tools.size.first"
	papelAMedida     = "pdf.tools.size.custom"
)

type papelDePagina struct {
	clave string
	mide  [2]float64
}

var papelesDePagina = []papelDePagina{
	{"layout.size.a4", [2]float64{595.28, 841.89}},
	{"A3", [2]float64{841.89, 1190.55}},
	{"A5", [2]float64{419.53, 595.28}},
	{"layout.size.letter", [2]float64{612, 792}},
	{"layout.size.legal", [2]float64{612, 1008}},
	{clave: papelDeLaPrimera},
	{clave: papelAMedida},
}

// opcionDeTamano es lo que se elige y cómo lo llama el motor (`tamanoDesdeCampos`).
type opcionDeTamano struct{ valor, clave string }

var (
	orientacionesDePagina = []opcionDeTamano{
		{"", "pdf.tools.size.each"},
		{"vertical", "layout.orientation.portrait"},
		{"horizontal", "layout.orientation.landscape"},
	}
	contenidosDePagina = []opcionDeTamano{
		{string(motor.ContenidoAjustado), "pdf.tools.size.fit"},
		{string(motor.ContenidoReducido), "pdf.tools.size.shrink"},
		{string(motor.ContenidoIgual), "pdf.tools.size.keep"},
	}
	posicionesEnLaHoja = func() []opcionDeTamano {
		bordes := []string{"superior-izquierda", "superior-centro", "superior-derecha", "inferior-izquierda", "inferior-centro", "inferior-derecha"}
		out := make([]opcionDeTamano, 1, 1+len(bordes))
		out[0] = opcionDeTamano{"", "image.align.center"}
		for _, v := range bordes {
			out = append(out, opcionDeTamano{v, rotulosDePosicion[v]})
		}
		return out
	}()
)

// tamanoDePaginas es «Tamaño de las páginas» (`TamanoDePaginas.tsx`): pasarlas a otro papel,
// con el contenido ampliado, reducido o como está. Va a una copia.
type tamanoDePaginas struct {
	papel, orientacion, contenido, posicion int
	ancho, alto, margen                     *ui.Entrada
	paginas                                 *campoDePaginas
	// papeles son los que se ofrecen.
	papeles []papelDePagina
}

func nuevoTamanoDePaginas(total int, rehacer func()) *tamanoDePaginas {
	o := &tamanoDePaginas{paginas: nuevoCampoDePaginas(total, rehacer), papeles: papelesDePagina}
	for _, x := range []struct {
		en   **ui.Entrada
		vale string
	}{{&o.ancho, "210"}, {&o.alto, "297"}, {&o.margen, "0"}} {
		e := entradaDialogo("", 0)
		e.PonerTexto(x.vale)
		e.AlCambiar(func(string) { rehacer() })
		*x.en = e
	}
	return o
}

// poner trae lo de un paso de una acción, que no ofrece el de la primera página: no se sabe la de
// qué documento.
func (o *tamanoDePaginas) poner(c map[string]string) {
	o.papeles = slices.DeleteFunc(slices.Clone(papelesDePagina), func(x papelDePagina) bool { return x.clave == papelDeLaPrimera })
	o.paginas.entrada.PonerTexto(c["paginas"])
	var h [2]float64
	if n, _ := fmt.Sscanf(c["papel"], "%g,%g", &h[0], &h[1]); n < len(h) {
		return
	}
	o.papel = slices.IndexFunc(o.papeles, func(x papelDePagina) bool { return x.mide == h })
	if o.papel < 0 {
		o.papel = len(o.papeles) - 1 // a medida
		o.ancho.PonerTexto(enMilimetros(h[0]))
		o.alto.PonerTexto(enMilimetros(h[1]))
	}
	margen, _ := strconv.ParseFloat(c["margen"], 64)
	o.margen.PonerTexto(enMilimetros(margen))
	for _, x := range []struct {
		en       *int
		campo    string
		opciones []opcionDeTamano
	}{{&o.orientacion, "orientacion", orientacionesDePagina}, {&o.contenido, "contenido", contenidosDePagina}, {&o.posicion, "posicion", posicionesEnLaHoja}} {
		*x.en = max(0, slices.IndexFunc(x.opciones, func(y opcionDeTamano) bool { return y.valor == c[x.campo] }))
	}
}

// enMilimetros es una medida en puntos como se escribe: vuelve a dar los mismos.
func enMilimetros(puntos float64) string {
	return strconv.FormatFloat(math.Round(puntos/puntosPorMM*1e4)/1e4, 'f', -1, 64)
}

// enPuntos es lo escrito en milímetros, hasta la milésima de punto.
func enPuntos(e *ui.Entrada) float64 {
	return math.Round(numeroEscrito(e.Texto())*puntosPorMM*1000) / 1000
}

// hoja es la elegida, en puntos.
func (o *tamanoDePaginas) hoja(paginas []Pagina) (h [2]float64) {
	switch elegido := o.papeles[o.papel]; elegido.clave {
	case papelDeLaPrimera:
		if len(paginas) > 0 {
			h = [2]float64{paginas[0].Ancho, paginas[0].Alto}
		}
		return h
	case papelAMedida:
		for i, e := range []*ui.Entrada{o.ancho, o.alto} {
			h[i] = enPuntos(e)
		}
		return h
	default:
		return elegido.mide
	}
}

// campos son los que entiende el motor; false si algo de lo escrito no vale.
func (o *tamanoDePaginas) campos(paginas []Pagina) (map[string]string, bool) {
	h := o.hoja(paginas)
	margen := enPuntos(o.margen)
	corto := math.Min(h[0], h[1])
	c := map[string]string{"papel": fmt.Sprintf("%g,%g", h[0], h[1]), "contenido": contenidosDePagina[o.contenido].valor}
	if v := orientacionesDePagina[o.orientacion].valor; v != "" {
		c["orientacion"] = v
	}
	if v := posicionesEnLaHoja[o.posicion].valor; v != "" {
		c["posicion"] = v
	}
	if margen > 0 {
		c["margen"] = fmt.Sprintf("%g", margen)
	}
	_, seEntiende := o.paginas.cuantas()
	// De una etiqueta a lo más que admite un PDF, y que quede algo entre los dos márgenes.
	return o.paginas.en(c), margen >= 0 && seEntiende && corto >= 10 && math.Max(h[0], h[1]) <= 14400 && margen < corto/2-1
}

func (d *dialogoHerramientas) tamanoDeLasPaginas(ancho float32) fyne.CanvasObject {
	a, o := d.a, d.tamano
	hueco := tema.Espacio(3)
	mitad := (ancho - hueco) / 2
	elegir := func(clave string, valor *int, opciones []opcionDeTamano, ancho float32) fyne.CanvasObject {
		rotulos := make([]string, len(opciones))
		for i, x := range opciones {
			if rotulos[i] = x.clave; strings.Contains(x.clave, ".") {
				rotulos[i] = a.t(x.clave)
			}
		}
		s := selectorDialogo(rotulos, *valor, ancho, func(i int) { *valor = i; a.rehacer() })
		s.Rotulo = a.t(clave)
		return etiquetado(s.Rotulo, ancho, s)
	}
	escribir := func(clave string, e *ui.Entrada) fyne.CanvasObject {
		e.Ancho, e.Rotulo = mitad, a.t(clave)
		return etiquetado(e.Rotulo, mitad, e)
	}
	dos := func(partes ...fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Rejilla{Fijas: 2, Hueco: hueco}, partes...)
	}
	papeles := make([]opcionDeTamano, len(o.papeles))
	for i, x := range o.papeles {
		papeles[i].clave = x.clave
	}
	partes := []fyne.CanvasObject{
		notaTenue(a.t("pdf.tools.size.help"), "text-muted", ancho),
		dos(elegir("pdf.poster.paper", &o.papel, papeles, mitad), elegir("layout.orientation", &o.orientacion, orientacionesDePagina, mitad)),
	}
	if o.papeles[o.papel].clave == papelAMedida {
		partes = append(partes, dos(escribir("pdf.tools.size.width", o.ancho), escribir("pdf.tools.size.height", o.alto)))
	}
	campos, vale := o.campos(a.p.Contenido.Paginas)
	cambiar := d.secundario("pdf.tools.size.run", func() {
		a.aplicar(api.PDFCambio{Op: "tamano", Campos: campos, Sufijo: a.t("pdf.suffix.size")})
	})
	cambiar.Inerte = cambiar.Inerte || !vale
	return seccion(a.t("pdf.tools.size"), true, append(partes,
		elegir("pdf.tools.size.content", &o.contenido, contenidosDePagina, ancho),
		dos(elegir("pdf.dialog.firmar.posicion", &o.posicion, posicionesEnLaHoja, mitad), escribir("pdf.tools.size.margin", o.margen)),
		o.paginas.vista(a.p.tv, "", ancho),
		container.New(alPrincipio{}, cambiar))...)
}
