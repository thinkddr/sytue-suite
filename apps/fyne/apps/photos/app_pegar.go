// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fyne.io/fyne/v2"
)

// # Lo que se pega arriba (`position: sticky`)
//
// En la galería, la barra de la selección (`sticky top-0 z-20`) y la cabecera de cada mes
// (`sticky top-0`, o justo debajo de la barra) se quedan arriba mientras se recorre:
// «es lo que permite saber dónde estás en una galería de miles». Fyne no tiene `sticky`,
// así que la app pone una COPIA en una capa encima del desplazamiento cuando el original
// ha salido por arriba, y la quita cuando vuelve. La copia de un mes la empuja hacia
// arriba el final de su sección, como hace el navegador con el borde de su contenedor.

// pegable es un mes de la galería tal y como quedó en la pantalla.
type pegable struct {
	cabecera, rejilla fyne.CanvasObject
	g                 GrupoMes
}

// estadoPegado es lo que la app recuerda de la última galería pintada, y las copias
// pegadas: se construyen al pegarse y luego solo se mueven, que es lo que pasa a cada
// paso de la rueda.
type estadoPegado struct {
	d          Galeria
	meses      []pegable
	barra      fyne.CanvasObject
	pila       fyne.CanvasObject // el contenedor de los bloques, dentro del marco
	capa       *fyne.Container
	cual       int // el mes pegado ahora, o -1
	copiaMes   fyne.CanvasObject
	copiaBarra fyne.CanvasObject
}

// recoger apunta en la galería que se va a pintar dónde dejarle a la app sus meses y su
// barra. Las copias de antes eran de otros datos: se tiran.
func (a *App) recoger(d *Galeria) {
	p := &a.peg
	p.meses, p.barra, p.cual, p.copiaMes, p.copiaBarra = p.meses[:0], nil, -1, nil, nil
	d.AlMes = func(c, r fyne.CanvasObject, g GrupoMes) {
		p.meses = append(p.meses, pegable{cabecera: c, rejilla: r, g: g})
	}
	d.AlBarra = func(b fyne.CanvasObject) { p.barra = b }
	p.d = *d
}

// conPegado apunta de quién son las posiciones de lo recogido: el marco pone la pila de
// bloques como su segundo hijo.
func (a *App) conPegado(pantalla *fyne.Container) *fyne.Container {
	if len(pantalla.Objects) > 1 {
		a.peg.pila = pantalla.Objects[1]
	}
	return pantalla
}

// posicionEn devuelve la posición de `buscado` dentro de `raiz`, sumando contenedores
// intermedios (la reserva del flotante o la sección de álbumes cifrados).
func posicionEn(raiz, buscado fyne.CanvasObject) (fyne.Position, bool) {
	if raiz == nil || buscado == nil {
		return fyne.Position{}, false
	}
	if raiz == buscado {
		return fyne.Position{}, true
	}
	c, es := raiz.(*fyne.Container)
	if !es {
		return fyne.Position{}, false
	}
	for _, h := range c.Objects {
		if pos, ok := posicionEn(h, buscado); ok {
			return h.Position().Add(pos), true
		}
	}
	return fyne.Position{}, false
}

// pegar pone en la capa la copia de lo que ha salido por arriba. Se llama al desplazarse
// y al repintar.
func (a *App) pegar() {
	p := &a.peg
	if p.capa == nil {
		return
	}
	if p.pila == nil {
		a.despegar()
		return
	}
	if b := p.barra; b != nil && b.Size().Width == 0 && a.scroll.Size().Width > 0 {
		a.scroll.Resize(a.scroll.Size())
	}
	s := a.scroll.Offset.Y
	origen := p.pila.Position()
	posDe := func(o fyne.CanvasObject) fyne.Position {
		if pos, ok := posicionEn(a.scroll.Content, o); ok {
			return pos
		}
		return origen.Add(o.Position())
	}
	var objs []fyne.CanvasObject
	tope := float32(0)
	if b := p.barra; b != nil {
		posB := posDe(b)
		// La barra se pega en cuanto su borde de arriba pasa del borde de la vista.
		if posB.Y < s {
			if p.copiaBarra == nil {
				p.copiaBarra = barraSeleccion(a.v, p.d)
			}
			p.copiaBarra.Move(fyne.NewPos(posB.X, 0))
			p.copiaBarra.Resize(b.Size())
			objs = append(objs, p.copiaBarra)
		} else {
			p.copiaBarra = nil
		}
		// Lo que mida la barra, que con el dedo es más alta (`pointer-coarse:top-*`).
		tope = b.Size().Height
	}
	cual, y := -1, float32(0)
	for i, m := range p.meses {
		arriba := posDe(m.cabecera).Y
		fin := posDe(m.rejilla).Y + m.rejilla.Size().Height
		if arriba < s+tope && fin > s+tope {
			// El final de la sección empuja la copia hacia arriba.
			cual, y = i, min(tope, fin-s-m.cabecera.Size().Height)
		}
	}
	if cual != p.cual {
		p.cual, p.copiaMes = cual, nil
		if cual >= 0 {
			p.copiaMes = cabeceraMes(a.v, p.meses[cual].g, p.d)
		}
	}
	if p.copiaMes != nil {
		m := p.meses[cual]
		p.copiaMes.Move(fyne.NewPos(posDe(m.cabecera).X, y))
		p.copiaMes.Resize(m.cabecera.Size())
		// El mes va DEBAJO de la barra: primero en la capa, y la barra encima.
		objs = append([]fyne.CanvasObject{p.copiaMes}, objs...)
	}
	p.capa.Objects = objs
	p.capa.Refresh()
}

// despegar vacía la capa.
func (a *App) despegar() {
	if a.peg.capa != nil && len(a.peg.capa.Objects) > 0 {
		a.peg.capa.Objects = nil
		a.peg.capa.Refresh()
	}
}
