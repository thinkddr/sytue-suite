// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"image"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// LEER UNA NOTA: lo que sale al leerla y no va en su HTML. Debajo del título de una hoja, cuánto
// es (palabras, minutos, casillas hechas) y su índice; en cada bloque de código, el botón que
// lo copia; y en cada imagen, su pie y pulsarla para verla grande.
//
// Paridad web: `statsHoja`, `decorarBotonesCopiarCodigo` y `prepararLectura` de NoteCard.tsx, y
// VisorDeImagen.tsx.

// Medidas, de sus clases.
const (
	// margenPieImagen es el `mt-1` de `.notes-pie`.
	margenPieImagen = 1 * 0.25 * tema.Rem
	// margenCopiarCodigo es el `top-1.5 right-1.5` de `.notes-code-copy`.
	margenCopiarCodigo = 1.5 * 0.25 * tema.Rem
	// parteVisor es cuánto de la ventana puede ocupar de alto una imagen ampliada: lo demás es
	// la cabecera del diálogo.
	parteVisor = 0.75
)

// altoFranjaCodigo es el `padding-top` de un bloque de código que se lee: sitio para su
// etiqueta y su botón.
func altoFranjaCodigo() float32 {
	if ui.EsTactil() {
		return 3.35 * tema.Rem
	}
	return 2 * tema.Rem
}

// pieDe es el `pieDe` de la web: el pie de una imagen es su `alt`, salvo el que se le pone al
// insertarla, que es el nombre de su fichero. Eso no lo ha escrito nadie como pie.
func pieDe(adjuntos []Adjunto) func(alt string) string {
	return func(alt string) string {
		if slices.ContainsFunc(adjuntos, func(a Adjunto) bool { return a.Name == alt }) {
			return ""
		}
		return alt
	}
}

// ponerPie le pone el pie a una imagen ya medida: su caja pasa a llevar los dos.
func (im *imagenLinea) ponerPie(pie string, cabe float32, v tema.Variante) {
	if pie == "" {
		return
	}
	im.pie = Maquetar(&Documento{Bloques: []Bloque{{Tipo: Parrafo, Tramos: []Tramo{{Texto: pie}}}}},
		cabe, v, Letra{Escalon: tema.TextoSM, Tinta: "text-muted"})
	for _, l := range im.pie.Lineas {
		im.an = max(im.an, min(l.X1, cabe))
	}
	im.al += margenPieImagen + im.pie.Alto
}

// pintarPie son los objetos del pie de una imagen cuya caja empieza en (x, y).
func (im *imagenLinea) pintarPie(x, y float32, v tema.Variante) []fyne.CanvasObject {
	objs := PintarProsa(im.pie, v)
	for _, o := range objs {
		o.Move(o.Position().AddXY(x, y+im.foto.Height+margenPieImagen))
	}
	return objs
}

// botonesLectura son los botones de una prosa, los mismos de un repintado a otro para que no
// pierdan el foco.
type botonesLectura struct {
	imagenes []*Opcion
	copiar   []*ui.BotonIcono
}

// botonesDeLectura coloca un botón en cada imagen y en cada bloque de código de lo maquetado.
// Son widgets, y no zonas de la prosa, para que se llegue a ellos con el tabulador.
func (p *Prosa) botonesDeLectura() []fyne.CanvasObject {
	if p.tr == nil {
		return nil
	}
	var out []fyne.CanvasObject
	n := 0
	for _, l := range p.maq.Lineas {
		for _, t := range l.Trozos {
			// Una imagen que es un enlace lleva a su sitio.
			if p.AlImagen == nil || t.img == nil || t.img.img == nil || t.estilo.href != "" {
				continue
			}
			t.img.aparte = true
			out = append(out, p.botonImagen(n, l.Base+t.estilo.bajar-t.img.al, t))
			n++
		}
	}
	n = 0
	for _, a := range p.maq.Adornos {
		if p.AlCopiarCodigo == nil || a.Tipo != adornoFondo || a.Texto == "" {
			continue
		}
		if n == len(p.botones.copiar) {
			p.botones.copiar = append(p.botones.copiar, enVozBaja(ui.NuevoBotonIcono(iconos.Copias, p.tr.T("note.copyCode", nil), nil)))
		}
		b := p.botones.copiar[n]
		n++
		b.AlPulsar = func() { p.AlCopiarCodigo(a.Texto) }
		m := b.MinSize()
		b.Resize(m)
		b.Move(fyne.NewPos(a.X+a.An-m.Width-margenCopiarCodigo, a.Y+margenCopiarCodigo))
		out = append(out, b)
	}
	return out
}

// botonImagen es la imagen `n` como botón que la amplía, con la caja de su trozo en `y`.
func (p *Prosa) botonImagen(n int, y float32, t Trozo) fyne.CanvasObject {
	if n == len(p.botones.imagenes) {
		im := canvas.NewImageFromImage(t.img.img)
		im.FillMode, im.ScaleMode = canvas.ImageFillStretch, canvas.ImageScaleSmooth
		o := NuevaOpcion("", im, nil)
		o.SinFondo, o.Radio = true, tema.RadioMD
		p.botones.imagenes = append(p.botones.imagenes, o)
	}
	o := p.botones.imagenes[n]
	if im, ok := o.Contenido.(*canvas.Image); ok && im.Image != t.img.img {
		im.Image = t.img.img
		im.Refresh()
	}
	img, alt := t.img.img, t.img.alt
	o.Rotulo = p.tr.T("note.openImage", nil)
	if alt != "" {
		o.Rotulo += ": " + alt
	}
	o.Nombre, o.AlPulsar = o.Rotulo, func() { p.AlImagen(img, alt) }
	o.Move(fyne.NewPos(t.X, y))
	o.Resize(t.img.foto)
	return o
}

// copiarCodigo es el botón de un bloque de código.
func (p *Pantalla) copiarCodigo(codigo string) { p.copiarNota(codigo, "note.codeCopied") }

// ampliarImagen enseña una imagen tan grande como quepa. Pulsarla la pone a su tamaño real,
// para leer un plano o una captura, y otra vez la ajusta.
func (p *Pantalla) ampliarImagen(img image.Image, alt string) {
	if img == nil || p.win == nil {
		return
	}
	t := img.Bounds().Size()
	natural := fyne.NewSize(float32(t.X), float32(t.Y))
	entera := false
	cuerpo := container.New(&cajaVisor{natural: natural, tope: p.win.Canvas().Size().Height * parteVisor})
	d := ui.NuevoDialogo(cmp.Or(alt, p.tr.T("note.imageView", nil)), cuerpo).Con(ui.DialogoXL, nil)
	var pintar func()
	pintar = func() {
		im := canvas.NewImageFromImage(img)
		im.FillMode, im.ScaleMode = canvas.ImageFillContain, canvas.ImageScaleSmooth
		boton := NuevaOpcion(p.tr.T("note.imageRealSize", nil), im, func() { entera = !entera; pintar() })
		boton.Radio = tema.RadioMD
		cuerpo.Objects = []fyne.CanvasObject{boton}
		if entera {
			im.SetMinSize(natural)
			cuerpo.Objects = []fyne.CanvasObject{container.NewScroll(boton)}
		}
		cuerpo.Refresh()
		d.Refresh()
	}
	pintar()
	p.mostrar(d)
}

// cajaVisor es el sitio de la imagen ampliada: lo que mida ajustada al ancho, sin agrandarla ni
// pasar del tope, y centrada. A tamaño real, dentro va un desplazador en ese mismo sitio.
type cajaVisor struct {
	natural fyne.Size
	tope    float32
}

func (c *cajaVisor) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	if c.natural.Width <= 0 || ancho <= 0 {
		return 0
	}
	return min(c.natural.Height*min(ancho/c.natural.Width, 1), c.tope)
}

func (c *cajaVisor) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, c.AltoCon(objs, c.natural.Width))
}

func (c *cajaVisor) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	for _, o := range objs {
		ancho := t.Width
		if _, entera := o.(*container.Scroll); !entera && c.natural.Height > 0 {
			ancho = min(t.Width, t.Height*c.natural.Width/c.natural.Height)
		}
		o.Resize(fyne.NewSize(ancho, t.Height))
		o.Move(fyne.NewPos((t.Width-ancho)/2, 0))
	}
}

// alternarIndice abre o cierra el índice de esa nota.
func (p *Pantalla) alternarIndice(id string) {
	if p.lienzo.Indice == id {
		id = ""
	}
	p.lienzo.Indice = id
	p.Repintar()
}

// resumen es lo que va debajo del título de una hoja que se lee: palabras, minutos, casillas
// hechas, el índice si tiene dos títulos o más, y el ancho. Nil si no es una hoja o no hay texto.
func (t *Tarjeta) resumen(v tema.Variante) fyne.CanvasObject {
	n := t.nota
	if !t.hoja() || t.Editor != nil || t.Bloqueada || n.Cifrada || n.Contenido == "" || (n.Tipo != "text" && n.Tipo != "todo") {
		return nil
	}
	e := htmltext.Stats(htmltext.Flat(n.Contenido))
	if e.Palabras == 0 {
		return nil
	}
	dato := func(s string) fyne.CanvasObject { return lineaTok(s, tema.TextoXS, ui.Normal, "text-subtle", v) }
	piezas := []fyne.CanvasObject{
		dato(t.tr.T("editor.words", i18n.Vars{"count": e.Palabras})), dato("·"),
		dato(t.tr.T("note.readingTime", i18n.Vars{"count": e.Minutos})),
	}
	if hechas, total := casillas(n.Doc); total > 0 {
		tinta := "text-subtle"
		if hechas == total {
			tinta = "success-text"
		}
		piezas = append(piezas, dato("·"), container.New(ui.Fila{Hueco: tema.Espacio(1.5)}, Icono(iconos.Tic, 12, tinta, v),
			lineaTok(strconv.Itoa(hechas)+"/"+strconv.Itoa(total), tema.TextoXS, ui.Medio, tinta, v)))
	}
	boton := func(icono iconos.Icono, rotulo string, f func()) *ui.Boton {
		b := ui.NuevoBoton(rotulo, f).Con(ui.Fantasma, ui.TallaXS).ConIcono(icono, 12)
		b.Atenuado = true
		return b
	}
	titulos := slices.DeleteFunc(titulosDe(n.Contenido), func(x titulo) bool { return x.nivel > 3 })
	conIndice := len(titulos) >= 2 && t.AlTitulo != nil
	if conIndice {
		piezas = append(piezas, boton(iconos.Lista, t.tr.T("note.outline", nil)+" ("+strconv.Itoa(len(titulos))+")", t.AlIndice))
	}
	if t.AlAncho != nil {
		icono, clave := iconos.Minimizar, "note.readingWidth"
		if anchoLectura(n.Datos) {
			icono, clave = iconos.Maximizar, "note.fullWidth"
		}
		piezas = append(piezas, boton(icono, t.tr.T(clave, nil), t.AlAncho))
	}
	raya := canvas.NewRectangle(tema.Color("border-subtle", v))
	raya.SetMinSize(fyne.NewSize(0, tema.Borde))
	bloques := []fyne.CanvasObject{
		container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(piezas), Partir: true, SaltoFila: tema.Espacio(1)}, piezas...), raya,
	}
	if conIndice && t.Indice {
		bloques = append(bloques, t.indice(titulos, v))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)}, bloques...)
}

// indice son los títulos de la hoja, sangrados por su nivel; pulsar uno lleva a él.
func (t *Tarjeta) indice(titulos []titulo, v tema.Variante) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, len(titulos))
	for i, x := range titulos {
		o := NuevaOpcion(x.texto, container.New(ui.Margen{Izq: float32(x.nivel-1) * tema.Espacio(3)},
			container.New(&filaElastica{}, lineaTok(x.texto, tema.TextoXS, ui.Normal, "text-muted", v))),
			func() { t.AlTitulo(x.slug) })
		o.PX, o.PY, o.Radio, o.Fila, o.Superficie, o.VeloEncima = tema.Espacio(1.5), tema.Espacio(1), tema.RadioSM, true, "bg-subtle", true
		filas[i] = o
	}
	caja := canvas.NewRectangle(tema.Color("bg-subtle", v))
	caja.StrokeColor, caja.StrokeWidth, caja.CornerRadius = tema.Color("border-subtle", v), tema.Borde, tema.RadioLG
	m := tema.Espacio(2.5)
	return container.NewStack(caja, container.New(ui.Margen{Arr: m, Abj: m, Izq: m, Der: m}, container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...)))
}

// casillas son las tareas del texto: hechas y en total.
func casillas(d *Documento) (hechas, total int) {
	if d == nil {
		return 0, 0
	}
	for _, b := range d.Bloques {
		if b.Tipo == Tarea {
			total++
			if b.Marcada {
				hechas++
			}
		}
	}
	return hechas, total
}
