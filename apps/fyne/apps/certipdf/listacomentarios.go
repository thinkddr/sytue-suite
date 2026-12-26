// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// En qué orden salen los comentarios en su panel y cuáles, sin la pantalla: el
// `listaDeComentarios.ts` de la web, y los dos recorren `vectores/certipdf-comentarios.json`.
// Se ordenan y se filtran HILOS: una respuesta va donde su comentario.

// ordenDeComentarios es lo que se elige en «Ordenar por», con su nombre.
type ordenDeComentarios struct{ id, clave string }

var ordenesDeComentarios = []ordenDeComentarios{
	{"pagina", "pdf.outline.pageLabel"},
	{"autor", "pdf.meta.field.author"},
	{"fecha", "pdf.report.date"},
	{"tipo", "pdf.field.type"},
	{"estado", "pdf.comments.state.label"},
	{"color", "palette.colorLabel"},
}

// conFiltro son los que tienen su lista en «Filtros».
var conFiltro = slices.DeleteFunc(slices.Clone(ordenesDeComentarios), func(o ordenDeComentarios) bool {
	return o.id == "pagina" || o.id == "fecha"
})

// filtroDeComentarios es lo que se pide ver. En `de`, de cada uno de conFiltro, la clave del
// grupo elegido; el que no está no filtra.
type filtroDeComentarios struct {
	texto        string
	soloAbiertos bool
	de           map[string]string
}

type grupoDeComentarios struct {
	clave string
	// titulo vacío, no lleva: por páginas, cada comentario ya dice la suya.
	titulo string
	de     []int
	orden  float64
}

// hexDeComentario es `rgbAColor`: ámbar si no trae ninguno.
func hexDeComentario(c *[3]float64) string {
	if c == nil {
		return ColoresAnotacion[0].Hex
	}
	v := tintaDeComentario(c)
	return fmt.Sprintf("#%02x%02x%02x", v.R, v.G, v.B)
}

func estadoDe(a AnotacionLeida) string { return cmp.Or(a.Estado, estadosRevision[0]) }

// grupoDelComentario es a cuál va: su clave, su título y lo que va delante del título al ordenarlos.
func grupoDelComentario(a AnotacionLeida, por string, l i18n.Locale, t Traductor) grupoDeComentarios {
	switch por {
	case "autor":
		if autor := strings.TrimSpace(a.Autor); autor != "" {
			return grupoDeComentarios{clave: autor, titulo: autor}
		}
		return grupoDeComentarios{titulo: t("pdf.comments.anonymous"), orden: 1}
	case "fecha":
		cuando, ok := enSuZona(a.Cuando)
		if !ok {
			return grupoDeComentarios{titulo: t("pdf.report.noDate"), orden: math.Inf(1)}
		}
		dia := time.Date(cuando.Year(), cuando.Month(), cuando.Day(), 0, 0, 0, 0, cuando.Location())
		return grupoDeComentarios{clave: strconv.FormatInt(dia.UnixMilli(), 10), titulo: i18n.FormatDate(idiomaDeFechas(l), dia), orden: -float64(dia.UnixMilli())}
	case "tipo":
		return grupoDeComentarios{clave: claveDeTipo(a.Tipo), titulo: t(claveDeTipo(a.Tipo))}
	case "estado":
		e := estadoDe(a)
		return grupoDeComentarios{clave: e, titulo: t("pdf.comments.state." + e), orden: float64(slices.Index(estadosRevision, e))}
	case "color":
		hex := hexDeComentario(a.Color)
		if i := slices.IndexFunc(ColoresAnotacion, func(c ColorAnotacion) bool { return c.Hex == hex }); i >= 0 {
			return grupoDeComentarios{clave: hex, titulo: t(ColoresAnotacion[i].Clave), orden: float64(i)}
		}
		return grupoDeComentarios{clave: hex, titulo: hex, orden: float64(len(ColoresAnotacion))}
	}
	return grupoDeComentarios{}
}

// agruparComentarios son esos comentarios por grupos, y dentro de cada uno en el orden del
// documento; por fechas, de lo último a lo primero.
func agruparComentarios(anots []AnotacionLeida, cuales []int, por string, l i18n.Locale, t Traductor) []grupoDeComentarios {
	var grupos []grupoDeComentarios
	for _, i := range cuales {
		g := grupoDelComentario(anots[i], por, l, t)
		k := slices.IndexFunc(grupos, func(x grupoDeComentarios) bool { return x.clave == g.clave })
		if k < 0 {
			k, grupos = len(grupos), append(grupos, g)
		}
		grupos[k].de = append(grupos[k].de, i)
	}
	slices.SortStableFunc(grupos, func(a, b grupoDeComentarios) int {
		return cmp.Or(cmp.Compare(a.orden, b.orden), cmp.Compare(buscar.Plegar(a.titulo), buscar.Plegar(b.titulo)))
	})
	if por == "fecha" {
		for _, g := range grupos {
			slices.SortStableFunc(g.de, func(i, j int) int {
				a, _ := enSuZona(anots[i].Cuando)
				b, _ := enSuZona(anots[j].Cuando)
				return b.Compare(a)
			})
		}
	}
	return grupos
}

// abrenHilo son los que abren uno.
func abrenHilo(anots []AnotacionLeida) (out []int) {
	for i, a := range anots {
		if a.RespuestaA == nil {
			out = append(out, i)
		}
	}
	return out
}

// hilosVisibles son los hilos que se ven con ese filtro. El texto y la persona se buscan en todo
// el hilo —si no, buscar una palabra escondería dónde se dijo—; lo demás es del comentario que lo
// abre: resuelto lo está el hilo, no cada una de sus respuestas.
func hilosVisibles(anots []AnotacionLeida, f filtroDeComentarios, yo string) []int {
	dicho := dichoEnElHilo(anots)
	q := strings.TrimSpace(f.texto)
	return slices.DeleteFunc(abrenHilo(anots), func(i int) bool {
		a := anots[i]
		hilo := append([]int{i}, dicho[i]...)
		alguno := func(vale func(AnotacionLeida) bool) bool {
			return slices.ContainsFunc(hilo, func(j int) bool { return vale(anots[j]) })
		}
		if f.soloAbiertos && (a.Estado == "Accepted" || a.Estado == "Completed") ||
			!alguno(func(x AnotacionLeida) bool { return buscar.Contiene(x.Texto, q) || buscar.Contiene(x.Autor, q) }) {
			return true
		}
		for campo, pedido := range f.de {
			ok := false
			switch campo {
			case "autor":
				ok = alguno(func(x AnotacionLeida) bool { return strings.TrimSpace(x.Autor) == pedido })
			case "tipo":
				ok = claveDeTipo(a.Tipo) == pedido
			case "estado":
				ok = pedido == estadoDe(a) || pedido == vistoPor(a, yo)
			case "color":
				ok = hexDeComentario(a.Color) == pedido
			}
			if !ok {
				return true
			}
		}
		return false
	})
}

// Además del estado de todos, la marca de visto de quien mira.
const visto, sinVer = "visto", "sinver"

func vistoPor(a AnotacionLeida, quien string) string {
	if slices.Contains(a.VistoPor, quien) {
		return visto
	}
	return sinVer
}

// opcionDeFiltro es una de las que se eligen: su clave y su nombre.
type opcionDeFiltro struct{ clave, titulo string }

// opcionesDeFiltro es lo que hay para elegir en cada uno: solo lo que tiene el documento.
func opcionesDeFiltro(anots []AnotacionLeida, l i18n.Locale, t Traductor, yo string) map[string][]opcionDeFiltro {
	hilos := abrenHilo(anots)
	out := map[string][]opcionDeFiltro{}
	for _, c := range conFiltro {
		cuales := hilos
		if c.id == "autor" {
			dicho := dichoEnElHilo(anots)
			for _, i := range hilos {
				cuales = append(cuales[:len(cuales):len(cuales)], dicho[i]...)
			}
		}
		for _, g := range agruparComentarios(anots, cuales, c.id, l, t) {
			out[c.id] = append(out[c.id], opcionDeFiltro{g.clave, g.titulo})
		}
	}
	if yo != "" {
		out["estado"] = append(out["estado"], opcionDeFiltro{visto, t("pdf.comments.seen")}, opcionDeFiltro{sinVer, t("pdf.comments.unseen")})
	}
	return out
}

// queVale es el filtro sin lo elegido que ya no está: si se borró su último comentario, no filtra.
func (f filtroDeComentarios) queVale(opciones map[string][]opcionDeFiltro) filtroDeComentarios {
	vale := map[string]string{}
	for campo, clave := range f.de {
		if slices.ContainsFunc(opciones[campo], func(o opcionDeFiltro) bool { return o.clave == clave }) {
			vale[campo] = clave
		}
	}
	f.de = vale
	return f
}
