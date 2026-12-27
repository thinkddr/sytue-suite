// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// La hoja con el dedo. Con el ratón, arrastrar sobre la rejilla marca el rango; en un
// teléfono eso dejaba la hoja sin desplazar, porque el dedo no tiene rueda. Como en la web
// (donde lo hace el navegador) y en las hojas de Android e iOS, con el dedo arrastrar
// desplaza, y el rango se marca con los dos tiradores circulares de sus esquinas
// (`tiradores.ts` en la web). El asa de autorrelleno no se pinta: con el dedo no se coge
// (llega por MouseDown, que solo da el escritorio) y se confundiría con el tirador de abajo.

// esMovil es [ui.EsTactil]; variable para que la prueba lo sea, como en Docus.
var esMovil = ui.EsTactil

// Medidas de un tirador: el círculo que se ve y la zona donde lo coge un dedo, que es
// mayor (2 × 22 son los 44 px de objetivo táctil). Las de la web y las de Docus.
const (
	RadioTirador  float32 = 7
	ZonaTirador   float32 = 22
	LadoAsaTactil float32 = 12
)

// Qué lleva el dedo: el tirador de arriba a la izquierda, el de abajo a la derecha, el asa
// de autorrelleno del borde inferior, o ninguno (el arrastre desplaza la hoja).
// tiradorSinDecidir es antes del primer movimiento.
const (
	tiradorSinDecidir = iota
	tiradorInicio
	tiradorFin
	tiradorRelleno
	tiradorNinguno
)

// esquinasRango es el rectángulo que se ve seleccionado: el rango o, con una celda
// combinada sola, la combinada entera.
func (r *Rejilla) esquinasRango() (c1, f1, c2, f2 int) {
	c1, f1, c2, f2 = r.Rango()
	if u, ok := r.L.FusionEn(r.sel.C, r.sel.F); ok && r.ext == nil {
		c1, f1, c2, f2 = u.C1, u.F1, u.C2, u.F2
	}
	return c1, f1, c2, f2
}

// tiradores son los centros de los dos tiradores, en px de la rejilla: las esquinas del
// rango. Solo con el dedo, fuera de la edición y si la esquina se ve (no ha pasado bajo
// las cabeceras al desplazar). Con una celda sola también están: es como se empieza un
// rango sin ratón.
func (r *Rejilla) tiradores() (ini, fin fyne.Position, verIni, verFin bool) {
	if !esMovil() || r.editando {
		return ini, fin, false, false
	}
	vw := r.vista()
	c1, f1, c2, f2 := r.esquinasRango()
	ini = fyne.NewPos(vw.x(c1), vw.y(f1))
	fin = fyne.NewPos(vw.x(c2+1), vw.y(f2)+vw.alto(f2))
	// Un píxel hacia dentro, la esquina es de SU celda y no de la vecina o la cabecera.
	enCelda := func(p fyne.Position) bool { z, _ := r.zonaEn(p); return z == zonaCelda }
	return ini, fin, enCelda(ini.AddXY(1, 1)), enCelda(fin.SubtractXY(1, 1))
}

// asaTactil es el centro del asa de autorrelleno con el dedo: el punto medio del borde
// inferior de la selección, donde no choca con ninguno de los dos tiradores de esquina.
func (r *Rejilla) asaTactil() (centro fyne.Position, ver bool) {
	if r.SoloLectura {
		return centro, false
	}
	ini, fin, _, verFin := r.tiradores()
	if !verFin {
		return centro, false
	}
	return fyne.NewPos((ini.X+fin.X)/2, fin.Y), true
}

// tiradorEn dice qué tirador (o asa de relleno) hay en p (px de la rejilla). Si varios
// objetivos de 44 px se solapan (columna muy estrecha), gana el centro más cercano; en caso
// de empate, el de abajo a la derecha.
func (r *Rejilla) tiradorEn(p fyne.Position) int {
	ini, fin, verIni, verFin := r.tiradores()
	rell, verRell := r.asaTactil()
	candidatos := []struct {
		tipo int
		c    fyne.Position
		ver  bool
	}{
		{tiradorFin, fin, verFin},
		{tiradorInicio, ini, verIni},
		{tiradorRelleno, rell, verRell},
	}
	mejor, mejorD2 := tiradorNinguno, ZonaTirador*ZonaTirador+1
	for _, x := range candidatos {
		if !x.ver {
			continue
		}
		dx, dy := p.X-x.c.X, p.Y-x.c.Y
		if d2 := dx*dx + dy*dy; d2 <= ZonaTirador*ZonaTirador && d2 < mejorD2 {
			mejor, mejorD2 = x.tipo, d2
		}
	}
	return mejor
}

// arrastrarTactil es Dragged con el dedo. Devuelve el evento que sigue el camino del
// rango o del autorrelleno (el del ratón, con su autodesplazamiento en el borde), o nil si
// el gesto era desplazar y ya está hecho.
//
// Al coger un tirador de selección, la esquina CONTRARIA pasa a ser la celda ancla y el
// arrastre es el de celdas: así cruzar el tirador al otro lado da la vuelta al rango, como
// en la web (`destinoTirador`). Al coger el asa del borde inferior, arranca el autorrelleno
// del rango actual.
func (r *Rejilla) arrastrarTactil(e *fyne.DragEvent) *fyne.DragEvent {
	if r.tirador == tiradorSinDecidir {
		inicio := e.Position.Subtract(e.Dragged)
		r.tirador = r.tiradorEn(inicio)
		switch r.tirador {
		case tiradorInicio, tiradorFin:
			ini, fin, _, _ := r.tiradores()
			c1, f1, c2, f2 := r.esquinasRango()
			esquina := fin
			r.rangoSel = nil
			r.sel, r.ext = Celda{C: c1, F: f1}, &Celda{C: c2, F: f2}
			if r.tirador == tiradorInicio {
				esquina = ini
				r.sel, r.ext = Celda{C: c2, F: f2}, &Celda{C: c1, F: f1}
			}
			r.agarre = esquina.Subtract(inicio)
			r.arrastre = zonaCelda
		case tiradorRelleno:
			c1, f1, c2, f2 := r.esquinasRango()
			r.rellenando, r.origenRell, r.destRell = true, [4]int{c1, f1, c2, f2}, nil
			return e
		}
	}
	if r.tirador == tiradorNinguno {
		r.Desplazar(-e.Dragged.DX, -e.Dragged.DY)
		return nil
	}
	ajuste := r.agarre.AddXY(1, 1)
	if r.tirador == tiradorFin {
		ajuste = r.agarre.SubtractXY(1, 1)
	}
	out := &fyne.DragEvent{Position: e.Position.Add(ajuste), Dragged: e.Dragged}
	if !e.AbsolutePosition.IsZero() {
		out.AbsolutePosition = e.AbsolutePosition.Add(ajuste)
	}
	return out
}

// recogerEnFusion: el tirador de arriba deja de ancla la esquina de abajo del rango, que en
// una combinada es una celda CUBIERTA. Si el rango vuelve a no salir de esa combinada, la
// selección es la combinada sola, por su ancla: con la cubierta de celda activa, lo que se
// escribiera iría a una celda que no se ve.
func (r *Rejilla) recogerEnFusion() {
	u, ok := r.L.FusionEn(r.sel.C, r.sel.F)
	if !ok || (r.sel.C == u.C1 && r.sel.F == u.F1) {
		return
	}
	if c1, f1, c2, f2 := r.Rango(); c1 >= u.C1 && f1 >= u.F1 && c2 <= u.C2 && f2 <= u.F2 {
		r.sel, r.ext, r.rangoSel = Celda{C: u.C1, F: u.F1}, nil, nil
	}
}

// pintarTiradores pone los dos círculos de selección y el cuadrado del asa de autorrelleno
// en `primary-500` con borde de papel, encima de las cabeceras (`z-40` en la web).
func (rr *rejillaRenderer) pintarTiradores(v tema.Variante) {
	primario := tema.Color("primary-500", v)
	ini, fin, verIni, verFin := rr.r.tiradores()
	for i, c := range []fyne.Position{ini, fin} {
		t := rr.tiradores[i]
		if ver := []bool{verIni, verFin}[i]; !ver {
			t.Hide()
			continue
		}
		t.FillColor, t.StrokeColor, t.StrokeWidth = primario, Papel, 1.5
		t.Move(fyne.NewPos(c.X-RadioTirador, c.Y-RadioTirador))
		t.Resize(fyne.NewSize(2*RadioTirador, 2*RadioTirador))
		t.Show()
		t.Refresh()
	}
	if centro, ver := rr.r.asaTactil(); ver {
		rr.asaTactil.FillColor, rr.asaTactil.StrokeColor, rr.asaTactil.StrokeWidth = primario, Papel, 1.5
		rr.asaTactil.CornerRadius = 2
		rr.asaTactil.Move(fyne.NewPos(centro.X-LadoAsaTactil/2, centro.Y-LadoAsaTactil/2))
		rr.asaTactil.Resize(fyne.NewSize(LadoAsaTactil, LadoAsaTactil))
		rr.asaTactil.Show()
		rr.asaTactil.Refresh()
	} else {
		rr.asaTactil.Hide()
	}
}

// nuevosTiradores son los dos círculos, escondidos hasta que haya dedo.
func nuevosTiradores() [2]*canvas.Circle {
	var t [2]*canvas.Circle
	for i := range t {
		t[i] = canvas.NewCircle(Papel)
		t[i].Hide()
	}
	return t
}

// nuevaAsaTactil es el cuadrado de autorrelleno con el dedo, escondido con ratón.
func nuevaAsaTactil() *canvas.Rectangle {
	a := canvas.NewRectangle(Papel)
	a.Hide()
	return a
}
