// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import "slices"

// # Ocultar y mostrar hojas, la cuadrícula y los encabezados (`sheets/pestana.ts`)
//
// Las tres son del documento: van en la hoja (`hidden`, `hideGrid`, `hideHeadings`) y al
// .xlsx. Una hoja oculta sigue valiendo en las fórmulas; lo que no hay es un libro sin
// ninguna a la vista, que no se podría abrir en ningún sitio.

// Oculta dice si la hoja i no se ve en la barra.
func (l *Libro) Oculta(i int) bool { return i >= 0 && i < len(l.f.hojas) && l.f.hojas[i].oculta }

// HojasVisibles son las que se ven, por su índice.
func (l *Libro) HojasVisibles() []int { return l.f.visibles() }

func (f *foto) visibles() []int {
	out := make([]int, 0, len(f.hojas))
	for i := range f.hojas {
		if !f.hojas[i].oculta {
			out = append(out, i)
		}
	}
	return out
}

// vecinaVisible es la hoja a la vista más cercana a i hacia un lado (dir 1 o -1); -1 si no
// hay.
func (f *foto) vecinaVisible(i, dir int) int {
	for j := i + dir; j >= 0 && j < len(f.hojas); j += dir {
		if !f.hojas[j].oculta {
			return j
		}
	}
	return -1
}

// VecinaVisible es la de la foto en curso.
func (l *Libro) VecinaVisible(i, dir int) int { return l.f.vecinaVisible(i, dir) }

// cercana es la vecina visible de i: la de la derecha y, si no hay, la de la izquierda.
func (f *foto) cercana(i int) int {
	if j := f.vecinaVisible(i, 1); j >= 0 {
		return j
	}
	return f.vecinaVisible(i, -1)
}

// activaVisible deja delante una hoja a la vista: si la activa está oculta, la visible más
// cercana. Con todas ocultas (un fichero de otro programa, o a mano) se enseña la activa:
// sin ninguna no habría forma de llegar a los datos.
func (f *foto) activaVisible() {
	if !f.hojas[f.activa].oculta {
		return
	}
	if j := f.cercana(f.activa); j >= 0 {
		f.activa = j
	} else {
		f.hojas[f.activa].oculta = false
	}
}

// OcultarHoja oculta la hoja i. La última a la vista no se oculta; si era la activa, pasa a
// serlo su vecina. Devuelve si cambió algo.
func (l *Libro) OcultarHoja(i int) bool {
	if i < 0 || i >= len(l.f.hojas) || l.f.hojas[i].oculta || len(l.HojasVisibles()) < 2 {
		return false
	}
	l.anotar()
	l.version++
	if l.f.activa == i {
		l.f.activa = l.f.cercana(i)
	}
	l.f.hojas[i].oculta = true
	return true
}

// MostrarHoja vuelve a enseñar la hoja i, y la activa: es a la que se iba.
func (l *Libro) MostrarHoja(i int) bool {
	if !l.Oculta(i) {
		return false
	}
	l.anotar()
	l.version++
	l.f.hojas[i].oculta, l.f.activa = false, i
	return true
}

// HojasOcultas son las ocultas, por su índice.
func (l *Libro) HojasOcultas() []int {
	var out []int
	for i := range l.f.hojas {
		if l.f.hojas[i].oculta {
			out = append(out, i)
		}
	}
	return out
}

// quedaOtraVisible dice si, quitando la hoja i, sigue habiendo alguna a la vista.
func (l *Libro) quedaOtraVisible(i int) bool {
	return slices.ContainsFunc(l.HojasVisibles(), func(j int) bool { return j != i })
}

// ConCuadricula y ConEncabezados dicen si la hoja activa los enseña.
func (l *Libro) ConCuadricula() bool  { return !l.h().sinCuadricula }
func (l *Libro) ConEncabezados() bool { return !l.h().sinEncabezados }

// AlternarCuadricula y AlternarEncabezados los quitan o los vuelven a poner.
func (l *Libro) AlternarCuadricula() {
	l.anotar()
	l.version++
	l.h().sinCuadricula = !l.h().sinCuadricula
}

func (l *Libro) AlternarEncabezados() {
	l.anotar()
	l.version++
	l.h().sinEncabezados = !l.h().sinEncabezados
}
