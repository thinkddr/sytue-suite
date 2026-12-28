// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"math"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// El bloque «Dibujo» que se escribe (`editor/dibujo.ts`), byte a byte el de la web: un dibujo
// hecho aquí se abre y se edita allí, y al revés.

// anchoExportDibujo es DIBUJO_ANCHO_EXPORT: el ancho máximo (px) con el que sale la imagen de
// respaldo en los ficheros exportados.
const anchoExportDibujo = 600

// rePNG es lo único que vale de respaldo: los exportadores del servicio no aceptan otra cosa.
var rePNG = expresion.Perezosa(`^data:image/png;base64,[A-Za-z0-9+/=]+$`)

// Dibujo es lo que se hornea en una figura.
type Dibujo struct {
	// ID es el estable, por el que lo señalan sus comentarios.
	ID     string
	Escena *escena.Escena
	// Etiqueta es el nombre accesible cuando el dibujo no tiene título («Dibujo»).
	Etiqueta string
	// Respaldo es el PNG en `data:`; vacío, el bloque va sin él y los ficheros exportados lo
	// dejan fuera.
	Respaldo string
}

// HTML es `dibujoFigureHtml`: el bloque entero.
func (d Dibujo) HTML() string {
	id := ""
	if d.ID != "" {
		id = ` ` + marcaDibujoID + `="` + escaparWeb.Replace(d.ID) + `"`
	}
	return `<figure ` + marcaDibujo + id + ` data-escena="` + escaparWeb.Replace(escena.Serializar(d.Escena)) + `" ` +
		`contenteditable="false" tabindex="0" style="margin:1em auto;width:100%">` + d.dentro() + `</figure>`
}

// dentro es el SVG regenerado desde la escena y la imagen de respaldo.
func (d Dibujo) dentro() string {
	e := d.Escena
	svg := escena.SVG(e, escena.Opciones{Responsivo: true, Etiqueta: d.Etiqueta, Marcas: true})
	if !rePNG.MatchString(d.Respaldo) {
		return svg
	}
	alt := e.Descripcion
	if alt == "" {
		alt = e.Titulo
	}
	k := min(1, anchoExportDibujo/e.Ancho)
	w := strconv.Itoa(int(max(1, math.Floor(float64(e.Ancho*k)+0.5))))
	h := strconv.Itoa(int(max(1, math.Floor(float64(e.Alto*k)+0.5))))
	return svg + `<img data-dibujo-respaldo hidden alt="` + escaparWeb.Replace(alt) + `" width="` + w + `" height="` + h + `" ` +
		`data-w="` + w + `" data-h="` + h + `" src="` + d.Respaldo + `">`
}

// reNoNombre es lo que un nombre de fichero cambia por un guion.
var reNoNombre = expresion.Perezosa(`[^A-Za-z0-9]+`)

// NombreDibujo es `nombreFichero`: el del fichero que se descarga, sacado del título.
func NombreDibujo(titulo, ext string) string {
	sinTildes := strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36f {
			return -1
		}
		return r
	}, norm.NFKD.String(titulo))
	n := strings.Trim(reNoNombre.ReplaceAllString(sinTildes, "-"), "-")
	if n = n[:min(len(n), 60)]; n == "" {
		n = "dibujo"
	}
	return n + "." + ext
}

// DibujoPorID es el dibujo del documento con ese identificador, o nil.
func DibujoPorID(bs []Bloque, id string) *Ilustracion {
	if id == "" {
		return nil
	}
	for _, b := range bs {
		if il := b.Ilustracion; il != nil && il.Atomico != nil && il.Atomico.Clase == ClaseDibujo && il.Atomico.ID == id {
			return il
		}
	}
	return nil
}

// HornearDibujo es `hornearFigura`: escena, SVG y respaldo nuevos en la figura. Lo demás que
// llevara (su estilo, lo que otro haya puesto) se queda.
func (d *Documento) HornearDibujo(f *Ilustracion, nuevo Dibujo) bool {
	if f == nil || f.nodo == nil || f.nodo.Parent == nil || f.Atomico == nil || f.Atomico.Clase != ClaseDibujo {
		return false
	}
	nodos, err := html.ParseFragment(strings.NewReader(nuevo.HTML()), cuerpo())
	if err != nil || len(nodos) != 1 || !esAtomico(nodos[0]) {
		return false
	}
	ponerAtributo(f.nodo, "data-escena", escena.Serializar(nuevo.Escena))
	if nuevo.ID != "" {
		ponerAtributo(f.nodo, marcaDibujoID, nuevo.ID)
	}
	for h := f.nodo.FirstChild; h != nil; h = f.nodo.FirstChild {
		f.nodo.RemoveChild(h)
	}
	for h := nodos[0].FirstChild; h != nil; h = nodos[0].FirstChild {
		nodos[0].RemoveChild(h)
		f.nodo.AppendChild(h)
	}
	f.Atomico = atomicoDe(f.nodo)
	return true
}

// IdentificarDibujo le da identificador a un dibujo que no lo tiene (los de antes de los
// comentarios); el que ya tuviera se queda. Dice si lo ha puesto.
func (d *Documento) IdentificarDibujo(f *Ilustracion, id string) bool {
	if f == nil || f.nodo == nil || f.Atomico == nil || f.Atomico.Clase != ClaseDibujo || escena.EsID(f.Atomico.ID) {
		return false
	}
	ponerAtributo(f.nodo, marcaDibujoID, id)
	f.Atomico.ID = id
	return true
}
