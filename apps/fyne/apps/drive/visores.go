// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/draw"
	"io"
	"path"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"golang.org/x/image/math/f64"

	xdraw "golang.org/x/image/draw"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Los visores de la vista previa (`PrivatePreview.tsx`)
//
// Lo de dentro de un fichero es de quien lo escribió, que puede ser cualquiera: aquí solo
// se pinta. Ni el Markdown ni el CSV cargan nada ni abren enlaces, y del ZIP no se
// descomprime nada hasta que se pide.

// conControles es la parte del alto que queda para el contenido cuando lleva encima una
// fila de controles: con el alto entero, el diálogo se desplazaría además de lo de dentro.
const conControles = 0.85

// ---- Imágenes ----

// escalasFoto son los pasos del zoom sobre la imagen ajustada, los de la web.
var escalasFoto = [...]float32{1, 1.5, 2, 3, 4, 6, 8}

// cadaDiapositiva es lo que se ve cada imagen en el pase.
const cadaDiapositiva = 5 * time.Second

// visorFoto es una imagen con zoom y giro. Ampliada, se mueve con el desplazamiento.
type visorFoto struct {
	loc                 i18n.Locale
	original            image.Image
	foto                *canvas.Image
	paso                int
	giro                int // cuartos de vuelta
	caja                *container.Scroll
	lienzo              *fyne.Container
	porciento           *canvas.Text
	menos, mas, ajustar *ui.BotonIcono
}

func (vp *vistaPrevia) nuevoVisorFoto(c *canvas.Image) *visorFoto {
	vf := &visorFoto{original: c.Image, foto: c, loc: vp.p.tr.Locale()}
	c.FillMode = canvas.ImageFillStretch
	vf.lienzo = container.New(vf, c)
	vf.caja = container.NewScroll(vf.lienzo)
	boton := func(i iconos.Icono, clave string, f func()) *ui.BotonIcono {
		return ui.NuevoBotonIcono(i, vp.p.tr.T(clave, nil), f)
	}
	vf.menos = boton(iconos.Menos, "preview.zoomOut", func() { vf.acercar(-1) })
	vf.mas = boton(iconos.Mas, "preview.zoomIn", func() { vf.acercar(1) })
	vf.ajustar = boton(iconos.AjustarPagina, "preview.fit", vf.restablecer)
	vf.porciento = ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text-muted", vp.v))
	return vf
}

// objeto son los controles y, debajo, la imagen; `extra`, lo que va a la derecha.
func (vf *visorFoto) objeto(vp *vistaPrevia, extra ...fyne.CanvasObject) fyne.CanvasObject {
	girar := ui.NuevoBotonIcono(iconos.Rotar, vp.p.tr.T("preview.rotate", nil), vf.girar)
	barra := append(make([]fyne.CanvasObject, 0, 5+len(extra)),
		vf.menos, container.New(&cajaPorciento{}, vf.porciento), vf.mas, girar, vf.ajustar)
	izquierda := len(barra)
	barra = append(barra, extra...)
	fondo := ui.NuevaCaja(tema.Color("surface-sunken", vp.v), tema.Color("border", vp.v), tema.RadioMD)
	vf.pintar()
	return container.New(ui.Columna{Hueco: tema.Espacio(2)},
		container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: izquierda, Partir: true, SaltoFila: tema.Espacio(1)}, barra...),
		container.New(ui.AltoFijo(vp.alto*conControles), ui.DentroDeCaja(fondo, ui.MargenXY(tema.Borde, tema.Borde), vf.caja)))
}

func (vf *visorFoto) acercar(n int) {
	vf.paso = min(max(vf.paso+n, 0), len(escalasFoto)-1)
	vf.pintar()
}

func (vf *visorFoto) girar() {
	vf.giro = (vf.giro + 1) % 4
	vf.foto.Image = girada(vf.original, vf.giro)
	vf.foto.Refresh()
	vf.pintar()
}

func (vf *visorFoto) restablecer() {
	vf.paso, vf.giro = 0, 0
	vf.foto.Image = vf.original
	vf.foto.Refresh()
	vf.pintar()
}

// pintar pone la imagen a su escala sin perder de vista lo que había en el centro.
func (vf *visorFoto) pintar() {
	vf.porciento.Text = i18n.FormatPercent(vf.loc, float64(escalasFoto[vf.paso]))
	vf.porciento.Refresh()
	inerte := func(b *ui.BotonIcono, si bool) { b.Inerte = si; b.Refresh() }
	inerte(vf.menos, vf.paso == 0)
	inerte(vf.mas, vf.paso == len(escalasFoto)-1)
	inerte(vf.ajustar, vf.paso == 0 && vf.giro == 0)
	antes, ve := vf.lienzo.Size(), vf.caja.Size()
	centro := fyne.NewPos(0.5, 0.5)
	if antes.Width > 0 && antes.Height > 0 {
		centro = fyne.NewPos((vf.caja.Offset.X+ve.Width/2)/antes.Width, (vf.caja.Offset.Y+ve.Height/2)/antes.Height)
	}
	vf.lienzo.Refresh()
	vf.caja.Refresh()
	ahora := vf.lienzo.Size()
	vf.caja.ScrollToOffset(fyne.NewPos(max(centro.X*ahora.Width-ve.Width/2, 0), max(centro.Y*ahora.Height-ve.Height/2, 0)))
}

// medida es la de la imagen a la escala de ahora: ajustada a la caja, sin agrandar una
// pequeña, y por el zoom.
func (vf *visorFoto) medida() fyne.Size {
	b, caja := vf.foto.Image.Bounds(), vf.caja.Size()
	w, h := float32(max(b.Dx(), 1)), float32(max(b.Dy(), 1))
	k := min(caja.Width/w, caja.Height/h, 1) * escalasFoto[vf.paso]
	return fyne.NewSize(w*k, h*k)
}

// MinSize es lo que hace que ampliada se desplace.
func (vf *visorFoto) MinSize([]fyne.CanvasObject) fyne.Size {
	if vf.paso == 0 {
		return fyne.Size{}
	}
	return vf.medida()
}

// Layout centra la imagen.
func (vf *visorFoto) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := vf.medida()
	objs[0].Move(fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2))
	objs[0].Resize(m)
}

// cajaPorciento es el `w-12 text-center` del porcentaje: que «100 %» y «50 %» midan lo
// mismo evita que los botones bailen.
type cajaPorciento struct{}

func (cajaPorciento) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(tema.Espacio(13), tema.TextoSM.Linea)
}

func (cajaPorciento) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	c, ok := objs[0].(*canvas.Text)
	if !ok {
		return
	}
	w := ui.Medir(c.Text, tema.TextoSM, ui.Normal).Width
	ui.ColocarTexto(c, tema.TextoSM, (t.Width-w)/2, (t.Height-tema.TextoSM.Linea)/2)
}

// girada es la imagen con esos cuartos de vuelta a la derecha.
func girada(img image.Image, cuartos int) image.Image {
	b := img.Bounds()
	w, h := float64(b.Dx()), float64(b.Dy())
	var m f64.Aff3
	dst := image.Rect(0, 0, b.Dy(), b.Dx())
	switch cuartos % 4 {
	case 0:
		return img
	case 1:
		m = f64.Aff3{0, -1, h, 1, 0, 0}
	case 2:
		m, dst = f64.Aff3{-1, 0, w, 0, -1, h}, image.Rect(0, 0, b.Dx(), b.Dy())
	default:
		m = f64.Aff3{0, 1, 0, -1, 0, w}
	}
	// El origen de la imagen puede no ser (0,0).
	x0, y0 := float64(b.Min.X), float64(b.Min.Y)
	m[2] -= m[0]*x0 + m[1]*y0
	m[5] -= m[3]*x0 + m[4]*y0
	out := image.NewRGBA(dst)
	xdraw.NearestNeighbor.Transform(out, m, img, b, draw.Src, nil)
	return out
}

// ---- El pase de diapositivas ----

// siguienteFoto es la próxima imagen de la lista, dando la vuelta; -1 si no hay otra.
func (vp *vistaPrevia) siguienteFoto() int {
	for paso := 1; paso < len(vp.lista); paso++ {
		if j := (vp.i + paso) % len(vp.lista); vp.tipo(vp.lista[j]) == "imagen" {
			return j
		}
	}
	return -1
}

// botonPase es «Pase de diapositivas» o «Parar el pase»; nil con una sola imagen.
func (vp *vistaPrevia) botonPase() fyne.CanvasObject {
	if vp.siguienteFoto() < 0 {
		return nil
	}
	b := ui.NuevoBoton(vp.p.tr.T("preview.slideshow", nil), nil).Con(ui.Fantasma, ui.TallaSM)
	poner := func() {
		b.Texto, b.Icono = vp.p.tr.T("preview.slideshow", nil), iconos.Reproducir
		if vp.pase {
			b.Texto, b.Icono = vp.p.tr.T("preview.slideshowStop", nil), iconos.Pausa
		}
	}
	poner()
	b.AlPulsar = func() {
		vp.alternarPase()
		poner()
		b.Refresh()
		vp.d.Recolocar()
	}
	return b
}

func (vp *vistaPrevia) alternarPase() {
	vp.pase = !vp.pase
	vp.pararReloj()
	vp.programarPase()
}

func (vp *vistaPrevia) pararReloj() {
	if vp.reloj != nil {
		vp.reloj.Stop()
		vp.reloj = nil
	}
}

// programarPase cuenta desde que la imagen se ve, no desde que se pidió: una que tarda en
// llegar no se queda sin su rato.
func (vp *vistaPrevia) programarPase() {
	if !vp.pase {
		return
	}
	turno := vp.turno
	vp.reloj = time.AfterFunc(cadaDiapositiva, func() {
		enHilo(func() {
			j := vp.siguienteFoto()
			if !vp.pase || turno != vp.turno || !vp.d.Abierto() || j < 0 {
				return
			}
			vp.i = j
			vp.mostrar()
		})
	})
}

// imagenesDe son las que se pueden pasar en un pase, en el orden en que se ven.
func imagenesDe(els []Elemento) []Elemento {
	var out []Elemento
	for _, el := range els {
		if TipoVista(el, true) == "imagen" {
			out = append(out, el)
		}
	}
	return out
}

// pasarFotos abre las imágenes de la carpeta en un pase. Aquí se ven todas, también las que
// por separado abre SyPhotos. Se llama en la rutina de la interfaz.
func (p *Pantalla) pasarFotos() *vistaPrevia {
	fotos := imagenesDe(p.explor.Visibles())
	if len(fotos) < 2 || p.svc == nil {
		return nil
	}
	vp := p.abrirVistaEn(fotos, 0, true, p.leerPropio, func(x Elemento) { go p.descargar(x) })
	if vp != nil {
		vp.pase = true
		vp.mostrar()
	}
	return vp
}

// ---- Texto, Markdown y CSV ----

// topeFormato es lo que se pinta con formato; lo que pasa se ve como texto, que se parte en
// líneas y no en palabras.
const topeFormato = 200_000

// vistaTexto es un texto; si es Markdown o CSV, con formato y con un selector para ver el
// original.
func (vp *vistaPrevia) vistaTexto(el Elemento, texto string) fyne.CanvasObject {
	alto := vp.alto
	plano := func() fyne.CanvasObject { return nuevoTextoVista(texto, alto, vp.v) }
	var formato func() fyne.CanvasObject
	switch colaNombre(el.Nombre) {
	case "md", "markdown":
		formato = func() fyne.CanvasObject { return vp.vistaMarkdown(texto, alto) }
	case "csv", "tsv":
		formato = func() fyne.CanvasObject { return vp.vistaTabla(texto, alto) }
	}
	if formato == nil || len(texto) > topeFormato || strings.TrimSpace(texto) == "" {
		return plano()
	}
	alto *= conControles
	hueco := container.New(ui.Columna{}, formato())
	s := ui.NuevoSegmentado(vp.p.tr.T("preview.formatted", nil),
		[]string{vp.p.tr.T("preview.formatted", nil), vp.p.tr.T("preview.plain", nil)}, func(i int) {
			hueco.Objects = []fyne.CanvasObject{formato()}
			if i == 1 {
				hueco.Objects = []fyne.CanvasObject{plano()}
			}
			hueco.Refresh()
			vp.d.Recolocar()
		})
	return container.New(ui.Columna{Hueco: tema.Espacio(3)},
		container.New(ui.Fila{}, s), hueco)
}

// anchoCuerpo es el del cuerpo del diálogo.
func (vp *vistaPrevia) anchoCuerpo() float32 {
	return AnchoCuerpoDialogo(ui.DialogoLG, ui.AreaUtil(vp.p.win.Canvas()).Width)
}

// vistaMarkdown pinta los bloques de LeerMarkdown. Un enlace es su texto y una imagen, su
// descripción: del fichero no sale ninguna petición.
func (vp *vistaPrevia) vistaMarkdown(texto string, alto float32) fyne.CanvasObject {
	ancho := vp.anchoCuerpo() - 2*tema.Espacio(4)
	bloques := LeerMarkdown(texto)
	filas := make([]fyne.CanvasObject, 0, len(bloques))
	for _, b := range bloques {
		switch b.Tipo {
		case "h1":
			filas = append(filas, ui.ParrafoRico(b.Trozos, tema.SemiNegra, tema.TextoXL, ancho))
		case "h2":
			filas = append(filas, ui.ParrafoRico(b.Trozos, tema.SemiNegra, tema.TextoLG, ancho))
		case "h3":
			filas = append(filas, ui.ParrafoRico(b.Trozos, tema.SemiNegra, tema.TextoBase, ancho))
		case "li":
			sangria := float32(b.Nivel) * tema.Espacio(5)
			marca := ui.NuevoRotulo(b.Marca, tema.TextoBase, ui.Normal, "text-muted")
			hueco := tema.Espacio(2)
			filas = append(filas, container.New(ui.Margen{Izq: sangria},
				container.New(arribaIzquierda{hueco: hueco}, marca,
					ui.ParrafoRico(b.Trozos, tema.Regular, tema.TextoBase, ancho-sangria-marca.MinSize().Width-hueco))))
		case "cita":
			raya := canvas.NewRectangle(tema.Color("border-strong", vp.v))
			raya.SetMinSize(fyne.NewSize(4, 0))
			hueco := tema.Espacio(3)
			filas = append(filas, container.New(cita{hueco: hueco}, raya,
				ui.ParrafoRico(b.Trozos, tema.Regular, tema.TextoBase, ancho-4-hueco)))
		case "codigo":
			filas = append(filas, nuevoTextoVista(b.Texto, alto, vp.v))
		case "raya":
			r := canvas.NewRectangle(tema.Color("border", vp.v))
			r.SetMinSize(fyne.NewSize(0, tema.Borde))
			filas = append(filas, r)
		default:
			filas = append(filas, ui.ParrafoRico(b.Trozos, tema.Regular, tema.TextoBase, ancho))
		}
	}
	dentro := container.New(ui.Columna{Hueco: tema.Espacio(3)}, filas...)
	caja := ui.NuevaCaja(tema.Color("surface", vp.v), tema.Color("border", vp.v), tema.RadioMD)
	return container.New(&conTope{tope: alto, alto: func(a float32) float32 { return ui.AltoA(dentro, a) }},
		append(caja.Objetos(), container.NewVScroll(dentro))...)
}

// arribaIzquierda pone la marca de una lista y el texto detrás, los dos desde arriba.
type arribaIzquierda struct{ hueco float32 }

func (a arribaIzquierda) MinSize(o []fyne.CanvasObject) fyne.Size {
	m, t := o[0].MinSize(), o[1].MinSize()
	return fyne.NewSize(m.Width+a.hueco+t.Width, max(m.Height, t.Height))
}

func (a arribaIzquierda) Layout(o []fyne.CanvasObject, t fyne.Size) {
	m := o[0].MinSize()
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(m)
	o[1].Move(fyne.NewPos(m.Width+a.hueco, 0))
	o[1].Resize(fyne.NewSize(max(t.Width-m.Width-a.hueco, 0), t.Height))
}

// cita es la raya de la izquierda, de arriba abajo, y el texto detrás.
type cita struct{ hueco float32 }

func (c cita) MinSize(o []fyne.CanvasObject) fyne.Size {
	m := o[1].MinSize()
	return fyne.NewSize(4+c.hueco+m.Width, m.Height)
}

func (c cita) Layout(o []fyne.CanvasObject, t fyne.Size) {
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(fyne.NewSize(4, t.Height))
	o[1].Move(fyne.NewPos(4+c.hueco, 0))
	o[1].Resize(fyne.NewSize(max(t.Width-4-c.hueco, 0), t.Height))
}

// Anchos de una columna de CSV: lo que pide su contenido, entre estos dos.
const (
	minColumnaCSV float32 = 4 * tema.Rem
	maxColumnaCSV float32 = 18 * tema.Rem
)

// vistaTabla pinta un CSV: la primera fila es la cabecera. Si no cabe a lo ancho, se
// desplaza.
func (vp *vistaPrevia) vistaTabla(texto string, tope float32) fyne.CanvasObject {
	filas, recortada := LeerTabla(texto)
	columnas := 0
	for _, f := range filas {
		columnas = max(columnas, len(f))
	}
	celda := func(f, c int) string {
		if f >= len(filas) || c >= len(filas[f]) {
			return ""
		}
		return strings.Join(strings.Fields(filas[f][c]), " ")
	}
	cols := make([]ui.ColumnaTabla, columnas)
	var total float32
	for c := range cols {
		ancho := ui.Medir(strings.ToUpper(celda(0, c)), tema.TextoXS, ui.SemiNegrita).Width * 1.15
		for f := 1; f < min(len(filas), 50); f++ {
			ancho = max(ancho, ui.Medir(celda(f, c), tema.TextoBase, ui.Normal).Width)
		}
		ancho = min(max(ancho+2*ui.MargenCelda+1, minColumnaCSV), maxColumnaCSV)
		cols[c] = ui.ColumnaTabla{Rotulo: celda(0, c), Ancho: ancho}
		total += ancho
	}
	ancho := vp.anchoCuerpo() - 2*tema.Borde
	if total < ancho && columnas > 0 {
		cols[columnas-1].Ancho += ancho - total // que la última llegue al borde
		total = ancho
	}
	n := max(len(filas)-1, 0)
	tabla := ui.NuevaTabla(cols, func() int { return n }, func(f, c int) string { return celda(f+1, c) })
	tabla.Vacia = ""
	alto := min(ui.AltoCabeceraTabla+float32(max(n, 1))*ui.AltoFilaTabla, tope)
	marco := ui.DentroDeCaja(marcoLista(vp.v, tema.RadioMD), ui.MargenXY(tema.Borde, tema.Borde),
		container.New(ui.AltoFijo(alto), container.NewHScroll(container.New(&medidaFija{fyne.NewSize(total, 0)}, tabla))))
	if !recortada {
		return marco
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, marco,
		ui.NuevoParrafo(vp.p.tr.T("preview.tableCut", nil), tema.TextoSM, ui.Normal, "text-muted", vp.v))
}

// medidaFija da un mínimo a lo que no lo tiene.
type medidaFija struct{ tam fyne.Size }

func (m *medidaFija) MinSize([]fyne.CanvasObject) fyne.Size { return m.tam }

func (m *medidaFija) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(t)
	}
}

// ---- Comparar versiones ----

// nuevaComparacion pinta las líneas con su signo, no solo su color: «−» lo que se quitó y
// «+» lo que se añadió.
func nuevaComparacion(lineas []LineaComparada, tope float32, v tema.Variante) fyne.CanvasObject {
	texto, tonos := make([]string, 0, len(lineas)), make([]string, 0, len(lineas))
	for _, l := range lineas {
		signo, tono := "  ", ""
		switch l.Tipo {
		case "quitada":
			signo, tono = "− ", "danger"
		case "anadida":
			signo, tono = "+ ", "success"
		}
		texto, tonos = append(texto, signo+l.Texto), append(tonos, tono)
	}
	return cajaDeTexto(&textoVista{lineas: texto, tonos: tonos, tinta: tema.Color("text", v), v: v}, tope, v)
}

// ---- Un ZIP por dentro ----

// tandaZip son las entradas que se pintan de una vez; el resto, con «Cargar más».
const tandaZip = 200

// vistaZip es la lista de lo que lleva dentro: cada fichero suelto o, si es de «Mi unidad»,
// todo a una carpeta nueva.
func (vp *vistaPrevia) vistaZip(el Elemento, entradas []EntradaZip) fyne.CanvasObject {
	t := vp.p.tr
	var dentro []EntradaZip
	libres := false
	for _, e := range entradas {
		if !e.Carpeta {
			dentro = append(dentro, e)
			libres = libres || !e.Cifrada
		}
	}
	if len(dentro) == 0 {
		x := ui.NuevoVacio(t.T("zip.empty", nil), "")
		x.Ilustracion = ilustracion(iconos.VacioDrive, vp.v)
		return x
	}
	cabecera := []fyne.CanvasObject{lineaTexto(ui.Texto(t.T("zip.count", i18n.Vars{"count": len(dentro)}),
		tema.TextoBase, ui.Normal, tema.Color("text-muted", vp.v)), tema.TextoBase)}
	if vp.propio && libres {
		cabecera = append(cabecera, ui.NuevoBoton(t.T("zip.extractAll", nil), func() { vp.extraerTodo(el, dentro) }).Con(ui.Secundario, ui.TallaSM))
	}
	hueco := container.New(ui.Columna{})
	var pintar func(cuantas int)
	pintar = func(cuantas int) {
		filas := make([]fyne.CanvasObject, 0, min(cuantas, len(dentro)))
		for i, e := range dentro[:min(cuantas, len(dentro))] {
			filas = append(filas, vp.filaZip(e, i > 0))
		}
		hueco.Objects = []fyne.CanvasObject{listaDialogo(filas, vp.alto*conControles, vp.v)}
		if len(dentro) > cuantas {
			hueco.Objects = append(hueco.Objects, container.New(ui.Margen{Arr: tema.Espacio(3)}, container.NewCenter(
				ui.NuevoBoton(t.T("files.loadMore", nil), func() { pintar(cuantas + tandaZip) }).Con(ui.Fantasma, ui.TallaSM))))
		}
		hueco.Refresh()
		vp.d.Recolocar()
	}
	pintar(tandaZip)
	return container.New(ui.Columna{Hueco: tema.Espacio(2)},
		container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 1, Partir: true, SaltoFila: tema.Espacio(2)}, cabecera...), hueco)
}

func (vp *vistaPrevia) filaZip(e EntradaZip, filete bool) fyne.CanvasObject {
	t := vp.p.tr
	nombre, meta := path.Base(e.Ruta), []string{}
	if dir := path.Dir(e.Ruta); dir != "." {
		meta = append(meta, dir)
	}
	meta = append(meta, Tamano(t.Locale(), e.Tamano))
	if !e.Fecha.IsZero() {
		meta = append(meta, Fecha(t.Locale(), e.Fecha))
	}
	if e.Cifrada {
		meta = append(meta, t.T("zip.encrypted", nil))
	}
	b := ui.NuevoBotonIcono(iconos.Descargar, t.T("action.downloadName", i18n.Vars{"name": nombre}), nil)
	b.Inerte = e.Cifrada
	b.AlPulsar = func() {
		b.Inerte = true
		b.Refresh()
		vp.p.enSegundoPlano(func() {
			vp.p.sacarDeZip(e, nombre)
			enHilo(func() { b.Inerte = false; b.Refresh() })
		})
	}
	return (&filaDialogo{
		tesela: ui.NuevaTeselaTipo(Extension(nombre), false, ladoTeselaDialogo),
		lineas: []lineaFila{
			nuevaLinea(nombre, tema.TextoBase, ui.Medio, "text", vp.v),
			nuevaLinea(strings.Join(meta, " · "), tema.TextoXS, ui.Normal, "text-muted", vp.v),
		},
		boton: b,
	}).objeto(filete, vp.v)
}

// falloZip dice por qué no salió: que es demasiado grande tiene otra salida.
func (p *Pantalla) falloZip(err error) {
	clave := "zip.failed"
	if errors.Is(err, errZipGrande) {
		clave = "zip.tooLarge"
	}
	p.avisar(ui.AvisoPeligro, p.tr.T(clave, nil), "")
}

// sacarDeZip deja un fichero del ZIP en la carpeta de descargas, sin pisar nada. Corre
// fuera de la interfaz.
func (p *Pantalla) sacarDeZip(e EntradaZip, nombre string) {
	ctx, cancelar := context.WithTimeout(p.vida(), 5*time.Minute)
	defer cancelar()
	datos, err := e.Extraer(ctx, MaxDescomprimido)
	if err != nil {
		p.falloZip(err)
		return
	}
	var ruta string
	carpeta, err := ficheros.Carpeta()
	if err == nil {
		ruta, err = ficheros.Guardar(carpeta, nombre, bytes.NewReader(datos))
	}
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("files.error.network", nil), "")
		return
	}
	p.avisar(ui.AvisoExito, nombre, ruta)
}

// extraerTodo sube lo que lleva dentro a una carpeta nueva junto al ZIP, con su nombre y
// sin preguntar por homónimos: la carpeta es suya y nace vacía.
func (vp *vistaPrevia) extraerTodo(el Elemento, dentro []EntradaZip) {
	p := vp.p
	entradas, fuera, err := EntradasDeZip(p.vida(), dentro)
	if err != nil {
		p.falloZip(err)
		return
	}
	padre := p.padreDe(el)
	if padre == "" {
		padre = p.carpetaActual()
	}
	vp.parar()
	vp.d.Cerrar()
	p.enSegundoPlano(func() {
		ctx, cancelar := p.ctx()
		defer cancelar()
		hay, err := p.idCarpeta(ctx, padre)
		var hermanos []Elemento
		if err == nil {
			padre = hay
			hermanos, err = p.hijosDe(ctx, padre)
		}
		if err != nil {
			p.avisar(ui.AvisoPeligro, p.tr.T("files.newFolder.failed", nil), "")
			return
		}
		nombre, _ := partirNombre(el.Nombre, false)
		carpeta, ok := p.crearCarpetaEn(padre, nombreLibre(nombre, nombresDe(hermanos)))
		if !ok {
			return
		}
		if fuera > 0 {
			p.avisar(ui.AvisoAdvertencia, p.tr.T("zip.skipped", i18n.Vars{"count": fuera}), "")
		}
		p.subirYa(carpeta, entradas)
	})
}

// EntradasDeZip prepara lo de un ZIP para subirlo y dice cuántos ficheros quedan fuera por
// llevar contraseña. El tope es de todo junto y se mira antes de descomprimir nada.
func EntradasDeZip(ctx context.Context, dentro []EntradaZip) (entradas []Entrada, fuera int, err error) {
	var total int64
	cogidos := map[string]map[string]bool{}
	for _, e := range dentro {
		if e.Carpeta {
			continue
		}
		if e.Cifrada {
			fuera++
			continue
		}
		if total += e.Tamano; e.Tamano < 0 || total > MaxDescomprimido {
			return nil, 0, errZipGrande
		}
		dir := path.Dir(e.Ruta)
		if dir == "." {
			dir = ""
		}
		if cogidos[dir] == nil {
			cogidos[dir] = map[string]bool{}
		}
		// Un ZIP puede llevar dos con la misma ruta: el segundo no pisa al primero.
		nombre := nombreLibre(path.Base(e.Ruta), cogidos[dir])
		cogidos[dir][nombre] = true
		entradas = append(entradas, Entrada{
			Dir: dir, Nombre: nombre, Tamano: e.Tamano, Flujo: &flujoZip{ctx: ctx, entrada: e},
		})
	}
	return entradas, fuera, nil
}

// flujoZip descomprime al empezar a leerse: así en memoria solo está el que se sube.
type flujoZip struct {
	ctx     context.Context //nolint:containedctx // un io.Reader no recibe contexto
	entrada EntradaZip
	r       *bytes.Reader
}

func (f *flujoZip) Read(b []byte) (int, error) {
	if f.r == nil {
		datos, err := f.entrada.Extraer(f.ctx, MaxDescomprimido)
		if err != nil {
			return 0, err
		}
		f.r = bytes.NewReader(datos)
	}
	return f.r.Read(b)
}

func (f *flujoZip) Close() error {
	f.r = nil
	f.entrada = EntradaZip{}
	return nil
}

var _ io.ReadCloser = (*flujoZip)(nil)
