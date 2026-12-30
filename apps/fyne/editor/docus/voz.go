// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"encoding/json"
	"errors"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/lectura"
	"git.sytue.eu/sytue/one/apps/fyne/ortografia"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// «Leer en voz alta» (Revisar): desde el cursor hasta el final, marcando la frase que se oye, con sus
// mandos en una franja. Es `LecturaDeDocus.tsx` de la web; la voz y los mandos son de `lectura`, como en
// CertiPDF. No se leen los encabezados, las notas ni lo tachado del control de cambios.

const claveVoz = "sytue-docus-voz"

// queLee es el folio que está leyendo: la voz del equipo es una, y al dejar el documento se calla.
var queLee *Folio

// CallarVoz para la lectura en voz alta, si la hay.
func CallarVoz() {
	if f := queLee; f != nil {
		f.vozAcabada(nil)
	}
}

// parrafoLeido es un bloque como se lee.
type parrafoLeido struct {
	bloque int
	texto  string
	sitios []int // de qué letra del bloque es cada una del texto
}

// comoSeLee es el texto de un bloque, con sus ecuaciones escritas y sin lo tachado.
func comoSeLee(b *rico.Bloque) (texto string, sitios []int) {
	var s strings.Builder
	p := 0
	pon := func(texto string) {
		for _, r := range texto {
			s.WriteRune(r)
			sitios = append(sitios, p)
		}
	}
	for i := range b.Tramos {
		t := &b.Tramos[i]
		sale := t.Borrado()
		if t.Salto || t.Objeto != "" {
			switch {
			case sale:
			case t.Salto:
				pon("\n")
			case t.Ecuacion != nil:
				pon(t.Ecuacion.Lineal)
			}
			p++
		}
		for _, r := range t.Texto {
			if !sale {
				pon(string(r))
			}
			p++
		}
	}
	return s.String(), sitios
}

// loQueSeLee son los párrafos, y el del cursor con su letra; sin nada detrás de él, el primero.
func (f *Folio) loQueSeLee() (ps []parrafoLeido, desde, letra int) {
	cursor, _ := f.orden()
	desde = -1
	for i := range f.bloques {
		b := &f.bloques[i]
		if !f.deTexto(i) || b.Region != "" || b.Notas {
			continue
		}
		texto, sitios := comoSeLee(b)
		if strings.TrimSpace(texto) == "" {
			continue
		}
		if desde < 0 && f.conCursor && (i > cursor.b || i == cursor.b && sitios[len(sitios)-1] >= cursor.p) {
			desde = len(ps)
			for i == cursor.b && sitios[letra] < cursor.p {
				letra++
			}
		}
		ps = append(ps, parrafoLeido{i, texto, sitios})
	}
	return ps, max(desde, 0), letra
}

// Leyendo dice si se está leyendo en voz alta.
func (f *Folio) Leyendo() bool { return queLee == f }

// AlternarVoz empieza a leer o lo deja.
func (f *Folio) AlternarVoz() {
	if f.Leyendo() {
		CallarVoz()
		return
	}
	CallarVoz()
	ps, desde, letra := f.loQueSeLee()
	textos := make([]string, len(ps))
	for i := range ps {
		textos[i] = ps[i].texto
	}
	idiomas := ortografia.Idiomas(f.pagina.Idioma, string(f.ctx.Loc))
	if len(idiomas) == 0 {
		idiomas = []string{"es"}
	}
	var a lectura.Ajustes
	if editor.Personal != nil {
		_ = json.Unmarshal([]byte(editor.Personal.Leer(claveVoz)), &a)
	}
	l := &f.voz
	l.AlDecir = func(x lectura.Trozo, _ bool) { f.marcarDicho(ps[x.Unidad], x) }
	l.AlCambiar, l.AlAcabar = f.ctx.Refrescar, f.vozAcabada
	l.NombreDe = func(codigo string) string {
		base, _, _ := strings.Cut(codigo, "-")
		if n := i18n.Names[i18n.Locale(base)]; n != "" {
			return n
		}
		return codigo
	}
	l.AlAjustar = func(a lectura.Ajustes) {
		if b, err := json.Marshal(a); err == nil && editor.Personal != nil {
			editor.Personal.Poner(claveVoz, string(b))
		}
	}
	queLee = f
	if err := l.Empezar(textos, desde, letra, idiomas, a); err != nil {
		f.vozAcabada(err)
		return
	}
	if f.ctx.Refrescar != nil {
		f.ctx.Refrescar()
	}
}

// vozAcabada: se ha dejado o ha terminado sola, y si es porque no hay voz se dice.
func (f *Folio) vozAcabada(err error) {
	f.voz.Callar()
	f.dicho = nil
	if queLee == f {
		queLee = nil
	}
	f.pag.Refresh()
	if err != nil && !errors.Is(err, lectura.ErrSinTexto) && f.ctx.Avisar != nil {
		f.ctx.Avisar(f.ctx.Traducir("pdf.speak.unsupported"), "")
	}
	if f.ctx.Refrescar != nil {
		f.ctx.Refrescar()
	}
}

// marcarDicho marca la frase y la deja a la vista. El párrafo puede haberse movido desde que se empezó, o
// no ser ya el que se leyó: entonces no se marca nada.
func (f *Folio) marcarDicho(p parrafoLeido, x lectura.Trozo) {
	f.dicho = nil
	defer f.pag.Refresh()
	es := func(i int) bool {
		if i >= len(f.bloques) || !f.deTexto(i) {
			return false
		}
		texto, _ := comoSeLee(&f.bloques[i])
		return texto == p.texto
	}
	b := p.bloque
	for i := 0; !es(b); i++ {
		if b = i; i >= len(f.bloques) {
			return
		}
	}
	f.dicho = &coincidencia{b: b, desde: p.sitios[x.Desde], hasta: p.sitios[x.Hasta-1] + 1}
	rs := f.rectangulosDe(*f.dicho)
	vista := f.scroll.Size().Height
	if len(rs) == 0 || vista <= 0 {
		return
	}
	z := f.escala()
	_, oy := f.pag.origen()
	fin := rs[len(rs)-1]
	if arriba, abajo := oy+rs[0].y*z, oy+(fin.y+fin.h)*z; arriba < f.scroll.Offset.Y || abajo > f.scroll.Offset.Y+vista {
		f.llevarAVista(punto{b, f.dicho.desde})
	}
}

// ---- la franja ----

// Franja es [editor.LienzoDeDocumento]: la de los mandos de la voz, mientras se lee.
func (f *Folio) Franja() editor.FranjaDeLienzo {
	if !f.Leyendo() || !f.voz.EnMarcha() {
		return nil
	}
	texto, mandos := f.voz.Mandos(func(clave string, v i18n.Vars) string { return f.ctx.Traducir(clave, v) }, string(f.ctx.Loc), true,
		func(i iconos.Icono, clave string, alPulsar func()) fyne.CanvasObject {
			b := ui.NuevoBotonIcono(i, f.ctx.Traducir(clave), alPulsar)
			b.Lado, b.TamIcono, b.Radio = ui.SueloTactil(ui.LadoIconoLG), iconos.TallaSM, tema.Forma("radius-control")
			b.Trazo, b.TrazoEncima, b.FondoEncima = "text", "text", "selected"
			return b
		}, CallarVoz)
	o := &franjaVoz{texto: texto, mandos: mandos}
	o.ExtendBaseWidget(o)
	return o
}

// franjaVoz es `flex flex-wrap items-center justify-between gap-x-3 gap-y-1 border-b px-4 py-1.5`: el
// texto a la izquierda y los mandos a la derecha o, si no caben, debajo, en los renglones que hagan falta.
type franjaVoz struct {
	widget.BaseWidget
	texto  string
	mandos []fyne.CanvasObject
}

// AccessibilityLabel es lo que dice.
func (o *franjaVoz) AccessibilityLabel() string { return o.texto }

// colocar da el alto que necesita a ese ancho y, con `mover`, pone los mandos y da los renglones del texto
// y dónde empiezan.
func (o *franjaVoz) colocar(ancho float32, mover bool) (alto float32, renglones []string, y float32) {
	px, py, hueco := tema.Espacio(4), tema.Espacio(1.5), tema.Espacio(1.5)
	cabe := max(ancho-2*px, 1)
	anchos := make([]float32, len(o.mandos))
	var suman, altoMandos float32
	for i, m := range o.mandos {
		t := m.MinSize()
		anchos[i], altoMandos = t.Width, max(altoMandos, t.Height)
		suman += t.Width + hueco
	}
	suman -= hueco
	fila := func(is []int, x, y float32) {
		for _, i := range is {
			t := o.mandos[i].MinSize()
			o.mandos[i].Move(fyne.NewPos(x, y+(altoMandos-t.Height)/2))
			o.mandos[i].Resize(t)
			x += t.Width + hueco
		}
	}
	filas := ui.RepartirEnLineas(anchos, cabe, func(int) float32 { return hueco })
	if ui.Medir(o.texto, tema.TextoSM, ui.Normal).Width+tema.Espacio(3)+suman <= cabe && len(filas) == 1 {
		alto = max(altoMandos, tema.TextoSM.Linea)
		if mover {
			fila(filas[0], ancho-px-suman, py+(alto-altoMandos)/2)
		}
		return alto + 2*py, []string{o.texto}, py + (alto-tema.TextoSM.Linea)/2
	}
	renglones = ui.Repartir(o.texto, tema.TextoSM, ui.Normal, cabe)
	alto = py + float32(len(renglones))*tema.TextoSM.Linea
	for _, is := range filas {
		alto += tema.Espacio(1)
		if mover {
			fila(is, px, alto)
		}
		alto += altoMandos
	}
	return alto + py, renglones, py
}

// AltoPara es lo que ocupa a ese ancho.
func (o *franjaVoz) AltoPara(ancho float32) float32 {
	alto, _, _ := o.colocar(ancho, false)
	return alto
}

func (o *franjaVoz) CreateRenderer() fyne.WidgetRenderer {
	return &franjaVozRenderer{o: o, fondo: canvas.NewRectangle(color.Transparent), pelo: canvas.NewRectangle(color.Transparent)}
}

type franjaVozRenderer struct {
	o           *franjaVoz
	fondo, pelo *canvas.Rectangle
	letras      []fyne.CanvasObject
}

func (r *franjaVozRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, r.o.AltoPara(r.o.Size().Width))
}
func (r *franjaVozRenderer) Destroy() {}

func (r *franjaVozRenderer) Objects() []fyne.CanvasObject {
	return append(append([]fyne.CanvasObject{r.fondo, r.pelo}, r.letras...), r.o.mandos...)
}

func (r *franjaVozRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor, r.pelo.FillColor = tema.Color("bg-subtle", v), tema.Color("border", v)
	r.fondo.Resize(t)
	r.pelo.Move(fyne.NewPos(0, t.Height-1))
	r.pelo.Resize(fyne.NewSize(t.Width, 1))
	_, renglones, y := r.o.colocar(t.Width, true)
	r.letras = r.letras[:0]
	for _, s := range renglones {
		l := ui.Texto(s, tema.TextoSM, ui.Normal, tema.Color("text", v))
		ui.ColocarTexto(l, tema.TextoSM, tema.Espacio(4), y)
		r.letras = append(r.letras, l)
		y += tema.TextoSM.Linea
	}
}

func (r *franjaVozRenderer) Refresh() {
	r.Layout(r.o.Size())
	canvas.Refresh(r.o)
}
