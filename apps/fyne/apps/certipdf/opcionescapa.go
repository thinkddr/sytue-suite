// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Dónde va una marca, una numeración o un encabezado, de qué tamaño y en qué páginas. Lo
// que se deja vacío lo pone el motor como siempre. Es `OpcionesDeCapa.tsx`.

var rotulosDePosicion = map[string]string{
	"superior-izquierda": "pdf.dialog.capas.position.topLeft",
	"superior-centro":    "pdf.dialog.capas.position.topCenter",
	"superior-derecha":   "pdf.dialog.firmar.posicion.arribaDerecha",
	"inferior-izquierda": "pdf.dialog.firmar.posicion.abajoIzquierda",
	"inferior-centro":    "pdf.dialog.firmar.posicion.abajoCentro",
	"inferior-derecha":   "pdf.dialog.firmar.posicion.abajoDerecha",
}

// numerosDeCapa son los que se escriben, con sus topes. La hoja va junto a su fichero.
var numerosDeCapa = []struct {
	campo, clave   string
	minimo, maximo int
}{
	{"hoja", "pdf.dialog.capas.filePage", 1, 999999},
	{"desde", "pdf.dialog.capas.first", 1, 999999999},
	{"digitos", "pdf.dialog.capas.digits", 1, 12},
	{"tamano", "pdf.dialog.capas.size", 4, 240},
	{"escala", "pdf.dialog.capas.percent", 1, 100},
	{"giro", "pdf.dialog.capas.rotation", -360, 360},
	{"opacidad", "pdf.opacity", 1, 100},
}

// Lo que ocupa un fichero: ajustado a la página, como lo llama el motor (`EscalaDePagina`), o
// un porcentaje de ella.
const (
	escalaDePagina   = "pagina"
	escalaDeSiempre  = "50"
	escalaPorcentaje = "porcentaje"
)

// maxNombreDeCapa es lo más largo que admite el motor (`MaxLayerName`).
const maxNombreDeCapa = 100

type opcionesDeCapa struct {
	desplegadas bool
	posicion    string
	// escala es escalaDePagina o cualquier otra cosa, y entonces manda el número; vacía, la que
	// pone el motor en esa capa.
	escala  string
	numeros map[string]*ui.Entrada
	paginas *campoDePaginas
	// capa es el nombre de la capa del documento a la que va; vacío, a ninguna.
	capa *ui.Entrada
}

// preparar crea los campos, una vez.
func (o *opcionesDeCapa) preparar(a *dialogoAbierto) {
	if o.numeros != nil {
		return
	}
	o.numeros = map[string]*ui.Entrada{}
	for _, n := range numerosDeCapa {
		e := entradaDialogo("", 0)
		e.Rotulo = a.t(n.clave)
		e.AlCambiar(func(string) { e.Invalida = false; e.Refresh() })
		o.numeros[n.campo] = e
	}
	o.numeros["escala"].PonerTexto(escalaDeSiempre)
	o.paginas = nuevoCampoDePaginas(a.total(), a.rehacer)
	o.capa = entradaDialogo("", 0)
	o.capa.Rotulo = a.t("pdf.layer.name")
	o.capa.AlCambiar(func(nombre string) {
		if r := []rune(nombre); len(r) > maxNombreDeCapa {
			o.capa.PonerTexto(string(r[:maxNombreDeCapa]))
		}
	})
}

func (o *opcionesDeCapa) ajustadaA(op string) bool {
	return o.escala == escalaDePagina || o.escala == "" && op == "fondo"
}

// traer pone en los campos los de una capa ya puesta.
func (o *opcionesDeCapa) traer(a *dialogoAbierto, campos map[string]string) {
	o.preparar(a)
	o.posicion = campos["posicion"]
	for k, e := range o.numeros {
		e.PonerTexto(campos[k])
	}
	if o.escala = campos["escala"]; o.escala == "" || o.escala == escalaDePagina {
		o.numeros["escala"].PonerTexto(escalaDeSiempre)
	}
	o.paginas.entrada.PonerTexto(campos["paginas"])
	o.capa.PonerTexto(campos["capa"])
}

// opciones es el desplegable, con lo que esa capa entiende.
func (o *opcionesDeCapa) opciones(a *dialogoAbierto, op string, conFichero bool, ancho float32) fyne.CanvasObject {
	o.preparar(a)
	dentro := ancho - 2*(tema.Borde+tema.Espacio(2))
	cabeza := nuevoDetalles(a.t("pdf.dialog.capas.options"), o.desplegadas, func(x bool) {
		o.desplegadas = x
		a.rehacer()
	})
	if !o.desplegadas {
		return nuevoRecuadroDe(container.New(ui.Columna{}, cabeza), ancho)
	}
	var filas []fyne.CanvasObject
	if posiciones := posicionesDeCapa(op, conFichero); len(posiciones) > 0 {
		rotulos := []string{a.t("pdf.dialog.capas.position.default")}
		if conFichero {
			rotulos[0] = a.t("image.align.center")
		}
		for _, x := range posiciones {
			rotulos = append(rotulos, a.t(rotulosDePosicion[x]))
		}
		s := selectorDialogo(rotulos, slices.Index(posiciones, o.posicion)+1, dentro, func(i int) {
			o.posicion = ""
			if i > 0 {
				o.posicion = posiciones[i-1]
			}
		})
		s.Rotulo = a.t("pdf.dialog.firmar.posicion")
		filas = append(filas, etiquetado(s.Rotulo, dentro, s))
	}
	if conFichero {
		elegida := 1
		if o.ajustadaA(op) {
			elegida = 0
		}
		s := selectorDialogo([]string{a.t("pdf.zoom.page"), a.t("pdf.dialog.capas.percent")}, elegida, dentro, func(i int) {
			o.escala = []string{escalaDePagina, escalaPorcentaje}[i]
			a.rehacer()
		})
		s.Rotulo = a.t("pdf.dialog.capas.fileSize")
		filas = append(filas, etiquetado(s.Rotulo, dentro, s))
	}
	hueco := tema.Espacio(2)
	medio := (dentro - hueco) / 2
	var numeros []fyne.CanvasObject
	for _, n := range numerosDeCapa {
		if n.campo == "hoja" || !o.seEscribe(op, n.campo, conFichero) {
			continue
		}
		e := o.numeros[n.campo]
		e.Ancho = medio
		numeros = append(numeros, etiquetado(e.Rotulo, medio, e))
	}
	filas = append(filas,
		container.New(ui.Rejilla{Fijas: 2, Hueco: hueco}, numeros...),
		o.paginas.vista(a.p.tv, "", dentro))
	if tieneLaCapa(op, "capa", conFichero) {
		o.capa.Ancho = dentro
		filas = append(filas, etiquetado(o.capa.Rotulo, dentro, o.capa), notaDialogo(a.t("pdf.dialog.capas.layerHint"), dentro))
	}
	filas = append(filas,
		notaDialogo(a.t("pdf.dialog.capas.optionsHint"), dentro))
	return nuevoRecuadroDe(container.New(ui.Columna{}, cabeza,
		container.New(ui.Margen{Arr: tema.Espacio(2)}, container.New(ui.Columna{Hueco: hueco}, filas...))), ancho)
}

// seEscribe dice si ese número está a la vista: el porcentaje no, ajustado a la página.
func (o *opcionesDeCapa) seEscribe(op, campo string, conFichero bool) bool {
	return tieneLaCapa(op, campo, conFichero) && (campo != "escala" || !o.ajustadaA(op))
}

// en suma a los campos lo elegido que esa capa entiende.
func (o *opcionesDeCapa) en(campos map[string]string, conFichero bool) {
	if o.numeros == nil {
		return
	}
	elegido := map[string]string{"posicion": o.posicion, "paginas": o.paginas.texto(), "capa": o.capa.Texto()}
	for k, e := range o.numeros {
		elegido[k] = e.Texto()
	}
	if o.ajustadaA(campos["op"]) {
		elegido["escala"] = escalaDePagina
	}
	maps.Copy(campos, camposDeCapa(campos["op"], elegido, conFichero))
}

// revisar dice si lo escrito vale; si no, lo despliega y marca lo que no. Un número fuera de
// sus topes se corrige al más cercano, a la vista, y no se manda sin que se vea.
func (o *opcionesDeCapa) revisar(a *dialogoAbierto, op string, conFichero bool) bool {
	if o.numeros == nil {
		return true
	}
	_, bien := o.paginas.cuantas()
	for _, n := range numerosDeCapa {
		e := o.numeros[n.campo]
		if strings.TrimSpace(e.Texto()) == "" && n.campo != "escala" || !o.seEscribe(op, n.campo, conFichero) {
			continue
		}
		bien = enSusTopes(e, n.minimo, n.maximo) && bien
	}
	if !bien {
		o.desplegadas = true
		a.rehacer()
	}
	return bien
}
