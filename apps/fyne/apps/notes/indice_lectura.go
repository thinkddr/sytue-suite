// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// anchoFilo es el filo del apartado en que se está, en el índice.
const anchoFilo = 2

// filaDeIndice es un título del índice de la hoja. Pulsarlo lleva a él; el botón que asoma al
// pasar o al enfocarlo, y la pulsación larga con el dedo, copian su enlace.
type filaDeIndice struct {
	Opcion
	bloque     int // el del título en la nota
	alMantener func()

	nombre         *fyne.Container // `normal` o, en el apartado en que se está, `fuerte`
	normal, fuerte fyne.CanvasObject
	filo           *canvas.Rectangle
	aqui           bool
}

// TappedSecondary es la pulsación larga del dedo; el botón derecho del ratón no copia nada.
func (f *filaDeIndice) TappedSecondary(*fyne.PointEvent) {
	if ui.EsTactil() {
		llamar0(f.alMantener)
	}
}

// marcar pone o quita el filo y la negrita: no solo color.
func (f *filaDeIndice) marcar(aqui bool) {
	if f.aqui == aqui {
		return
	}
	f.aqui = aqui
	if aqui {
		f.nombre.Objects = []fyne.CanvasObject{f.fuerte}
		f.filo.Show()
	} else {
		f.nombre.Objects = []fyne.CanvasObject{f.normal}
		f.filo.Hide()
	}
	f.nombre.Refresh()
}

// indice son los títulos de la hoja, sangrados por su nivel; pulsar uno lleva a él.
func (t *Tarjeta) indice(titulos []titulo, v tema.Variante) fyne.CanvasObject {
	filas := make([]fyne.CanvasObject, len(titulos))
	t.filasIndice = nil
	for i, x := range titulos {
		f := &filaDeIndice{
			bloque: -1,
			normal: lineaTok(x.texto, tema.TextoXS, ui.Normal, "text-muted", v),
			fuerte: lineaTok(x.texto, tema.TextoXS, ui.Negrita, "text", v),
			filo:   canvas.NewRectangle(tema.Color("primary", v)),
		}
		if b, ok := bloqueDeAncla(t.nota.Doc, x.slug); ok {
			f.bloque = b
		}
		f.filo.SetMinSize(fyne.NewSize(anchoFilo, 0))
		f.nombre = container.NewStack(f.normal)
		f.filo.Hide()
		f.Rotulo, f.Nombre, f.AlPulsar = x.texto, x.texto, func() { t.AlTitulo(x.slug) }
		f.Contenido = container.New(ui.Margen{Izq: float32(x.nivel-1) * tema.Espacio(3)},
			container.New(&filaElastica{}, f.nombre))
		f.PX, f.PY, f.Radio, f.Fila, f.Superficie, f.VeloEncima = tema.Espacio(1.5), tema.Espacio(1), tema.RadioSM, true, "bg-subtle", true
		f.ExtendBaseWidget(f)
		t.filasIndice = append(t.filasIndice, f)
		piezas := []fyne.CanvasObject{container.New(filoIzquierdo{}, f, f.filo)}
		if t.AlCopiarTitulo != nil {
			f.alMantener = func() { t.AlCopiarTitulo(x.slug) }
			if !ui.EsTactil() {
				piezas = append(piezas, f.botonCopiar(t.tr.T("note.copyHeadingLink", nil)+": "+x.texto, v))
			}
		}
		filas[i] = container.New(&filaElastica{hueco: tema.Espacio(1)}, piezas...)
	}
	caja := canvas.NewRectangle(tema.Color("bg-subtle", v))
	caja.StrokeColor, caja.StrokeWidth, caja.CornerRadius = tema.Color("border-subtle", v), tema.Borde, tema.RadioLG
	m := tema.Espacio(2.5)
	return container.NewStack(caja, container.New(ui.Margen{Arr: m, Abj: m, Izq: m, Der: m}, container.New(ui.Columna{Hueco: tema.Espacio(0.5)}, filas...)))
}

// botonCopiar solo se ve con el puntero o el foco en la fila o en él. Su sitio está siempre
// guardado: el título no se encoge al pasar.
func (f *filaDeIndice) botonCopiar(rotulo string, v tema.Variante) fyne.CanvasObject {
	b := NuevaOpcion(rotulo, Icono(iconos.Enlace, GlifoAccion, "text-muted", v), func() { llamar0(f.alMantener) })
	b.PX, b.PY, b.Radio, b.Superficie, b.VeloEncima = tema.Espacio(1.5), tema.Espacio(1.5), tema.RadioSM, "bg-subtle", true
	b.Hide()
	ver := func() {
		if f.Encima() || f.Enfocado() || b.Encima() || b.Enfocado() {
			b.Show()
		} else {
			b.Hide()
		}
	}
	f.AlCambiarEstado(ver)
	b.AlCambiarEstado(ver)
	return b
}

// filoIzquierdo pone el segundo objeto como una raya pegada a la izquierda del primero.
type filoIzquierdo struct{}

func (filoIzquierdo) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }
func (filoIzquierdo) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(fyne.NewSize(anchoFilo, t.Height))
}

// marcarApartado marca en el índice abierto el último título que ha pasado por arriba con el
// lienzo desplazado hasta `por` o, al final de la nota, el último. Ni desplaza ni mueve el foco.
func (p *Pantalla) marcarApartado(por float32) {
	s := p.desplazador
	t := p.lienzo.vivas[p.lienzo.Indice]
	if p.lienzo.Indice == "" || t == nil || s == nil || s.Content == nil || len(t.filasIndice) == 0 {
		return
	}
	aqui := -1
	for i, f := range t.filasIndice {
		if y, ok := p.sitioDeBloque(t, f.bloque); ok && y <= por+tema.Espacio(2) {
			aqui = i
		}
	}
	if tope := s.Content.Size().Height - s.Size().Height; tope > 0 && por >= tope-1 {
		aqui = len(t.filasIndice) - 1
	}
	for i, f := range t.filasIndice {
		f.marcar(i == aqui)
	}
}

// sitioDeBloque es a qué altura del lienzo empieza ese bloque del texto de la tarjeta.
func (p *Pantalla) sitioDeBloque(t *Tarjeta, i int) (float32, bool) {
	s := p.desplazador
	if s == nil || s.Content == nil || t == nil || t.prosa == nil || t.prosa.maq == nil || i < 0 || i >= len(t.prosa.maq.Bloques) {
		return 0, false
	}
	d := fyne.CurrentApp().Driver()
	return d.AbsolutePositionForObject(t.prosa).Y - d.AbsolutePositionForObject(s.Content).Y + t.prosa.maq.Bloques[i].Y, true
}

// copiarEnlaceATitulo copia la dirección de ese título de la nota abierta.
func (p *Pantalla) copiarEnlaceATitulo(n Nota, slug string) {
	p.copiarNota(p.urlDeNota(n.Cuaderno, n.ID, slug), "note.linkCopied")
}

// insigniaPulsable es la insignia de un estado hecha botón: pulsarla filtra el cuaderno por él
// y, si ya lo está, lo quita.
func (t *Tarjeta) insigniaPulsable(estado, nombre, rotulo string, insignia fyne.CanvasObject, v tema.Variante) fyne.CanvasObject {
	o := NuevaOpcion(rotulo+": "+nombre, container.New(filaCentro{}, insignia), func() { t.AlEstado(estado) })
	o.Radio, o.Fila, o.SinFondo = tema.RadioSM, true, true
	if t.FiltroEstado == estado {
		// Con filo: que se vea cuál filtra sin depender del tono.
		marco := canvas.NewRectangle(color.Transparent)
		marco.StrokeColor, marco.StrokeWidth, marco.CornerRadius = tema.Color("primary", v), tema.Borde, tema.RadioSM
		o.Contenido = container.New(filaCentro{}, container.NewStack(insignia, marco))
	}
	return o
}

// topePosiciones es de cuántos cuadernos se recuerda, en esta sesión, por dónde iban.
const topePosiciones = 20

// apuntarPosicion guarda por dónde va el cuaderno abierto, al irse a otro. En árbol lo que se
// desplaza es una nota, y con una sola nota a la vista también.
func (p *Pantalla) apuntarPosicion() {
	id := p.activo.ID
	if id == "" || p.desplazador == nil || p.lienzo.Llenar || p.cuadernoLeido != id {
		return
	}
	if p.posiciones == nil {
		p.posiciones = map[string]float32{}
	}
	if _, ya := p.posiciones[id]; !ya && len(p.posiciones) >= topePosiciones {
		for otro := range p.posiciones { // cualquiera: es una comodidad de la sesión
			delete(p.posiciones, otro)
			break
		}
	}
	p.posiciones[id] = p.desplazador.Offset.Y
}

// volverAPosicion lleva el cuaderno recién pintado a donde se dejó. Ganan llegar a una nota
// concreta y un filtro puesto.
func (p *Pantalla) volverAPosicion() {
	if p.volverA <= 0 || p.vista != VistaCuaderno || p.bloqueado || p.cuadernoLeido != p.activo.ID || p.lienzo.Fase != Exito {
		return
	}
	y, s := p.volverA, p.desplazador
	p.volverA = 0
	if s == nil || s.Content == nil || p.llegada != "" && !p.deVuelta || p.ancla != "" || p.lienzo.Llenar || p.filtro != "" || p.filtroEstado != "" {
		return
	}
	s.Offset.Y = min(y, max(s.Content.Size().Height-s.Size().Height, 0))
	s.Refresh()
	p.lienzo.alDesplazar()
}

// llegarA apunta la nota a la que se va a propósito, para enseñarla cuando esté pintada
// (enseñarNota).
func (p *Pantalla) llegarA(id string) { p.llegada, p.porVer = id, id }

// enseñarNota lleva a la vista, una sola vez, la nota a la que se ha llegado, la recién creada o
// la que se mueve con el teclado. Si la esconde un filtro, lo quita: pulsar un resultado de la
// búsqueda no puede no hacer nada.
func (p *Pantalla) enseñarNota() {
	id := p.porVer
	if id == "" || p.vista != VistaCuaderno || p.cuadernoLeido != p.activo.ID || p.bloqueado || p.lienzo.Fase != Exito {
		return
	}
	p.porVer = ""
	if _, ok := p.nota(id); !ok || p.ancla != "" || p.lienzo.Llenar {
		return
	}
	if !slices.ContainsFunc(p.lienzo.Notas, func(n Nota) bool { return n.ID == id }) && p.llegada == id {
		if p.ocultarTerminadas {
			p.ocultarTerminadas = false
			fyne.CurrentApp().Preferences().SetBool(clavePrefOcultarTerminadas, false)
		}
		p.sinFiltros()
	}
	p.lienzo.traerNota(id)
}
