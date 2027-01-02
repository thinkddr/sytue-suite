// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// otrosFicheros son los que «Organizar» junta con el abierto (`OtrosFicheros.tsx`): una ruta de
// Drive por línea, en su orden, y lo que se pegue, que es una línea más con su nombre. Al
// combinar, cada uno entra con un marcador que lleva a su primera página.
type otrosFicheros struct {
	a     *dialogoAbierto
	texto *ui.AreaTexto
	// pegados son los PDF de lo que se ha pegado, por el nombre de su línea.
	pegados map[string][]byte
	// marcadores son los campos de cada línea; el del abierto, en la vacía.
	marcadores map[string]*ui.Entrada
	pegando    bool
	aviso      string
	tono       ui.TonoAyuda
}

func nuevosOtrosFicheros(a *dialogoAbierto) *otrosFicheros {
	o := &otrosFicheros{a: a, pegados: map[string][]byte{}, marcadores: map[string]*ui.Entrada{}}
	o.texto = ui.NuevaAreaTexto("/Documentos/anexo-1.pdf\n/Fotos/recibo.jpg")
	o.texto.Filas = 3
	o.texto.ConPropia(campoDialogo())
	o.texto.Radio = tema.RadioMD
	// Sin texto copiado, lo que hay es una imagen: no es para el campo.
	o.texto.AlPegar = func(s string) bool {
		if s == "" {
			o.pegar()
		}
		return s == ""
	}
	return o
}

// lineas son las no vacías: el orden es el escrito.
func (o *otrosFicheros) lineas() []string {
	var r []string
	for l := range strings.SplitSeq(o.texto.Texto(), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			r = append(r, l)
		}
	}
	return r
}

// marcador es el campo de esa línea; si no se escribe otro, pone el nombre del fichero.
func (o *otrosFicheros) marcador(linea string, ancho float32) *ui.Entrada {
	e := o.marcadores[linea]
	if e == nil {
		nombre := o.fichero(linea)
		e = entradaDialogo(o.a.t("pdf.combine.noBookmark"), ancho)
		e.Rotulo = nombre
		e.PonerTexto(strings.TrimSuffix(nombre, path.Ext(nombre)))
		o.marcadores[linea] = e
	}
	e.Ancho = ancho
	return e
}

func (o *otrosFicheros) fichero(linea string) string {
	if linea == "" {
		return o.a.p.doc.Nombre()
	}
	return path.Base(linea)
}

// textoDeLosMarcadores es el del abierto y el de cada línea.
func (o *otrosFicheros) textoDeLosMarcadores() []string {
	lineas := append([]string{""}, o.lineas()...)
	r := make([]string, len(lineas))
	for i, l := range lineas {
		r[i] = o.marcador(l, 0).Texto()
	}
	return r
}

func (o *otrosFicheros) vista(rotulo string, combinar bool, ancho float32) fyne.CanvasObject {
	a := o.a
	o.texto.Ancho = ancho
	o.texto.Rotulo = a.t(rotulo)
	o.texto.AlCambiar(func(string) { a.rehacer() })
	a.alPegar = o.pegar
	campo := []fyne.CanvasObject{o.texto}
	if combinar {
		campo = append(campo, notaDialogo(a.p.tv("pdf.dialog.organizar.othersHint", i18n.Vars{"n": len(o.lineas())}), ancho))
	}
	partes := []fyne.CanvasObject{
		conRotulo(a.t(rotulo), campo...),
		container.New(alPrincipio{}, ui.NuevoBoton(a.t("pdf.open.clipboard"), o.pegar).Con(ui.Secundario, ui.TallaSM)),
	}
	if o.aviso != "" {
		partes = append(partes, ui.NuevaAyudaEnLinea(o.aviso).ConTono(o.tono))
	}
	bloque := container.New(ui.Columna{Hueco: tema.Espacio(2)}, partes...)
	if !combinar || len(o.lineas()) == 0 {
		return bloque
	}
	deCada := []fyne.CanvasObject{
		conRotulo(a.t("pdf.combine.bookmarks"), notaDialogo(a.t("pdf.combine.bookmarksHint"), ancho)),
	}
	for i, l := range append([]string{""}, o.lineas()...) {
		if slices.Contains(o.lineas()[:max(i-1, 0)], l) {
			continue // la misma otra vez: es el mismo campo
		}
		deCada = append(deCada, conRotulo(o.fichero(l), o.marcador(l, ancho)))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, bloque, container.New(ui.Columna{Hueco: tema.Espacio(2)}, deCada...))
}

// pegar añade al final un PDF de lo que hay copiado.
func (o *otrosFicheros) pegar() {
	if o.pegando {
		return
	}
	a := o.a
	o.pegando, o.aviso = true, ""
	copiado, pdf := textoCopiado(), a.p.doc.pdf
	go func() {
		ctx, parar := context.WithTimeout(context.Background(), 2*time.Minute)
		defer parar()
		nombre, datos, completo, err := deLoCopiado(ctx, pdf, copiado)
		fyne.Do(func() {
			o.pegando = false
			switch {
			case err != nil:
				o.aviso, o.tono = a.p.mensajeDeError(err, "pdf.open.clipboardFailed"), ui.AyudaPeligro
			case len(datos) == 0:
				o.aviso, o.tono = a.t("pdf.open.clipboardEmpty"), ui.AyudaPeligro
			default:
				o.anadir(nombre, datos)
				if !completo {
					o.aviso, o.tono = a.t("pdf.open.clipboardLetters"), ui.AyudaNeutra
				}
			}
			if a.abierto() {
				a.rehacer()
			}
		})
	}()
}

// anadir lo pone en una línea nueva; el segundo con el mismo nombre lleva su número.
func (o *otrosFicheros) anadir(nombre string, datos []byte) {
	base := strings.TrimSpace(strings.TrimSuffix(nombre, path.Ext(nombre)))
	if base == "" {
		base = o.a.t("pdf.open.clipboardName")
	}
	hay := o.lineas()
	linea := base
	for n := 2; slices.Contains(hay, linea); n++ {
		linea = base + " " + strconv.Itoa(n)
	}
	o.pegados[linea] = datos
	o.texto.PonerTexto(strings.Join(append(hay, linea), "\n"))
}

// enElCambio pone en `c` los ficheros y, al combinar, sus marcadores; false si no hay ninguno.
func (o *otrosFicheros) enElCambio(c *api.PDFCambio, combinar bool) bool {
	c.Rutas, c.Pegados = o.lineas(), o.pegados
	if combinar {
		c.Marcadores = o.textoDeLosMarcadores()
	}
	return len(c.Rutas) > 0
}
