// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lo que el documento ya lleva puesto, para quitarlo o cambiarlo. Es `CapasPuestas.tsx`.

// capaPuesta es una de ellas (`CapaPuesta` del motor).
type capaPuesta struct {
	ID    string `json:"id"`
	Clase string `json:"clase"`
	// Texto es el nombre del fichero si se hizo con uno; vacío, una imagen o un color de otro
	// programa.
	Texto string `json:"texto"`
	// Paginas, «1-3,7»; vacío, todas.
	Paginas string `json:"paginas"`
	// Campos es con qué se pidió, sin la operación, que es la clase. Las de otros programas no
	// lo llevan: se quitan, pero no se cambian.
	Campos map[string]string `json:"campos"`
}

type capasPuestas struct {
	puestas  []capaPuesta
	marcadas []string
	// cambiando es la que se cambia, por su id.
	cambiando string
	falloLeer bool
}

// leerPuestas pregunta al motor cuáles lleva el documento.
func (k *dialogoCapas) leerPuestas() {
	p := k.a.p
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r struct {
			Capas []capaPuesta `json:"capas"`
		}
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "capas-puestas"}, &r)
		fyne.Do(func() {
			defer p.avisarRed()
			k.puestas, k.falloLeer = r.Capas, err != nil
			if k.a.abierto() && (k.falloLeer || len(k.puestas) > 0) {
				k.a.rehacer()
			}
		})
	}()
}

// puestasVista es la lista, con una casilla por capa y «Cambiar» en las nuestras.
func (k *dialogoCapas) puestasVista(ancho float32) []fyne.CanvasObject {
	a := k.a
	if k.falloLeer {
		return []fyne.CanvasObject{ui.NuevoRotulo(a.t("pdf.error.apply"), tema.Texto2XS, ui.Normal, "danger-text")}
	}
	if len(k.puestas) == 0 {
		return nil
	}
	dentro := ancho - 2*(tema.Borde+tema.Espacio(2))
	quitar := botonPanel(a.t("pdf.dialog.capas.remove"), tema.Texto2XS, tema.Espacio(1), k.quitarMarcadas)
	alMarcar := func() {
		quitar.Inerte = a.p.Trabajando || len(k.marcadas) == 0
		quitar.Refresh()
	}
	alMarcar()
	filas := make([]fyne.CanvasObject, 0, len(k.puestas))
	for _, c := range k.puestas {
		filas = append(filas, k.filaPuesta(c, dentro, alMarcar))
	}
	lista := container.NewVScroll(container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, filas...))
	partes := []fyne.CanvasObject{nuevaLeyenda(a.t("pdf.dialog.capas.present"),
		container.New(ui.Columna{Hueco: tema.Espacio(2)},
			container.New(topeAlto{alto: tema.Espacio(40)}, lista), container.New(alPrincipio{}, quitar)), ancho)}
	if k.cambiando != "" {
		partes = append(partes, notaDialogo(a.t("pdf.dialog.capas.changeNote"), ancho))
	}
	return partes
}

func (k *dialogoCapas) filaPuesta(c capaPuesta, ancho float32, alMarcar func()) fyne.CanvasObject {
	a := k.a
	dice := c.Texto
	if dice == "" {
		dice = a.t("pdf.dialog.capas.noText")
	}
	nombre := a.t(claveDeCapaPuesta(c.Clase)) + " · " + dice
	paginas := a.t("pdf.dialog.capas.everyPage")
	if c.Paginas != "" {
		paginas = a.p.tv("pdf.dialog.capas.somePages", i18n.Vars{"pages": c.Paginas})
	}
	var cambiar *Accion
	util := ancho
	if c.Campos != nil {
		cambiar = botonPanel(a.t("pdf.dialog.capas.change"), tema.Texto2XS, tema.Espacio(1), func() { k.cambiar(c) })
		cambiar.Nombre = cambiar.Texto + ": " + nombre
		if k.cambiando == c.ID {
			cambiar.Fondo, cambiar.Tinta = "selected", "primary-text"
		}
		util -= cambiar.MinSize().Width + tema.Espacio(2)
	}
	marca := casillaDeFirma(nombre, slices.Contains(k.marcadas, c.ID), func(v bool) {
		k.marcadas = slices.DeleteFunc(k.marcadas, func(id string) bool { return id == c.ID })
		if v {
			k.marcadas = append(k.marcadas, c.ID)
		}
		alMarcar()
	})
	marca.hueco, marca.ancho = tema.Espacio(2), util
	izquierda := container.New(ui.Columna{}, marca, container.New(
		ui.Margen{Izq: ladoCasillaNativa + tema.Espacio(2)}, notaDialogo(paginas, util-ladoCasillaNativa-tema.Espacio(2))))
	if cambiar == nil {
		return izquierda
	}
	return container.New(aLosLados{}, container.New(anchoFijo{ancho: util}, izquierda), cambiar)
}

// claveDeCapaPuesta es cómo se llama: la operación que la pondría o, en otros programas, el
// encabezado y el pie de una vez.
func claveDeCapaPuesta(clase string) string {
	for _, o := range opsCapas {
		if o.op == clase {
			return o.clave
		}
	}
	return "pdf.dialog.capas.both"
}

// cambiar pasa al formulario lo que tenía la capa; pulsado otra vez, la suelta.
func (k *dialogoCapas) cambiar(c capaPuesta) {
	defer k.a.rehacer()
	if k.cambiando == c.ID {
		k.cambiando = ""
		if k.fichero.datos == nil {
			k.fichero = ficheroElegido{} // para añadir una nueva no vale el que llevaba la otra
		}
		return
	}
	k.cambiando = c.ID
	campos := maps.Clone(c.Campos)
	campos["paginas"] = c.Paginas
	k.poner(c.Clase, campos, nil)
}

// poner pasa al formulario lo que se pidió al hacer una capa.
func (k *dialogoCapas) poner(op string, campos map[string]string, fichero []byte) {
	nombre := campos["nombre"]
	k.op = op
	k.ficheroDeCapa = ficheroDeCapa{deFichero: nombre != "", fichero: ficheroElegido{nombre: nombre, datos: fichero}}
	k.texto.PonerTexto(campos["texto"])
	k.traer(k.a, campos)
}

func (k *dialogoCapas) quitarMarcadas() {
	if len(k.marcadas) > 0 {
		k.a.aplicar(k.sinMarcadas())
	}
}

// sinMarcadas es lo que manda: todas en una operación, que deja una sola copia.
func (k *dialogoCapas) sinMarcadas() api.PDFCambio {
	return api.PDFCambio{
		Op: "paginas", Campos: map[string]string{"op": "quitar-capas", "capas": strings.Join(k.marcadas, ",")},
		Sufijo: k.a.t("pdf.suffix.unstamped"),
	}
}
