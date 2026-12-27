// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

type cambioOrden struct {
	id             string
	antes, despues api.NotePosition
}

// planOrdenNotas conserva las agrupaciones y la sección de fijadas. En una lista
// se ordenan sus hermanas, incluidas las ocultas por el filtro; en columnas solo las
// de la columna de destino. Las posiciones son enteras y no empatan al recargar, y solo salen
// las notas que cambian (posicionesEnOrden): cada una es una escritura.
func planOrdenNotas(notas []Nota, id, destino string, despues bool, columna int) []cambioOrden {
	mi := slices.IndexFunc(notas, func(n Nota) bool { return n.ID == id })
	if mi < 0 || id == destino {
		return nil
	}
	movida := notas[mi]
	hermanas := hermanasDeArrastre(notas, movida, columna)
	en := len(hermanas)
	if destino != "" {
		en = slices.IndexFunc(hermanas, func(n Nota) bool { return n.ID == destino })
		if en < 0 {
			return nil
		}
		if despues {
			en++
		}
	}
	hermanas = slices.Insert(hermanas, en, movida)
	posiciones := posicionesEnOrden(hermanas, en)
	var cambios []cambioOrden
	for i, n := range hermanas {
		antes := posicionDe(n.Crudo)
		nueva := antes
		nueva.Position = posiciones[i]
		if n.ID == id && columna >= 0 {
			nueva.Col = columna
		}
		if antes.Col != nueva.Col || antes.Position != nueva.Position {
			cambios = append(cambios, cambioOrden{n.ID, antes, nueva})
		}
	}
	return cambios
}

// posicionesEnOrden son las posiciones que dejan las notas como están en la lista, con la movida
// en `en`: basta la suya si cabe entre las de al lado; si no, se reparten las que ya había, y
// las de fuera del tramo que cambia se quedan con la que tenían.
func posicionesEnOrden(notas []Nota, en int) []int {
	pos := make([]int, len(notas))
	for i, n := range notas {
		pos[i] = n.Posicion
	}
	suya, antes := pos[en], -1
	if en > 0 {
		antes = pos[en-1]
	}
	if suya <= antes || en+1 < len(pos) && suya >= pos[en+1] {
		pos[en] = antes + 1
	}
	sinEmpates := true
	for i := 1; i < len(pos); i++ {
		sinEmpates = sinEmpates && pos[i] > pos[i-1]
	}
	if sinEmpates {
		return pos
	}
	pos[en] = suya
	slices.Sort(pos)
	pos[0] = max(pos[0], 0)
	for i := 1; i < len(pos); i++ {
		pos[i] = max(pos[i], pos[i-1]+1)
	}
	return pos
}

func hermanasDeArrastre(notas []Nota, movida Nota, columna int) []Nota {
	var hermanas []Nota
	for _, n := range notas {
		if n.ID != movida.ID && n.Grupo == movida.Grupo && n.Fijada == movida.Fijada && (columna < 0 || columnaDe(n) == columna) {
			hermanas = append(hermanas, n)
		}
	}
	slices.SortStableFunc(hermanas, func(a, b Nota) int { return compararPosiciones(&a, &b) })
	return hermanas
}

// columnaDe es la columna en la que se pinta la nota.
func columnaDe(n Nota) int { return min(max(n.Col, 0), NumColumnas-1) }

func (p *Pantalla) reordenarNota(n Nota, destino string, despues bool, columna int) {
	if p.orden == OrdenManual {
		p.llevarJunto(n, destino, despues, columna)
	}
}

// llevarJunto lleva la nota junto a `destino`, o al final si no lo hay.
func (p *Pantalla) llevarJunto(n Nota, destino string, despues bool, columna int) {
	cambios := planOrdenNotas(p.notas, n.ID, destino, despues, columna)
	if !p.puedeEscribir() || len(cambios) == 0 {
		return
	}
	destinos := make([]posicionNota, len(cambios))
	for i, c := range cambios {
		destinos[i] = posicionNota{c.id, c.despues}
	}
	p.porVer = n.ID
	p.lanzar(func() error { return p.colocarVarias(destinos, true) })
}

func contienePunto(o fyne.CanvasObject, en fyne.Position) bool {
	if o == nil || !o.Visible() {
		return false
	}
	a, tam := fyne.CurrentApp().Driver().AbsolutePositionForObject(o), o.Size()
	return en.X >= a.X && en.Y >= a.Y && en.X <= a.X+tam.Width && en.Y <= a.Y+tam.Height
}

func (p *Pantalla) diaEnArrastre(en fyne.Position) int {
	if p.activo.Cifrado || p.dia.semana == nil {
		return -1
	}
	for i, o := range p.dia.semana.Objects {
		if i != 3 && contienePunto(o, en) {
			return i
		}
	}
	return -1
}

func (p *Pantalla) cuadernoEnArrastre(en fyne.Position) (Cuaderno, bool) {
	if p.activo.Cifrado || (p.anchoVentana() < ui.Estrecho && !p.cajon) {
		return Cuaderno{}, false
	}
	for _, c := range p.cuadernos {
		f := p.lateral.filasCuaderno[c.ID]
		if f != nil && c.ID != p.activo.ID && !c.Cifrado && !c.Crudo.ReadOnly && contienePunto(f, en) {
			return c, true
		}
	}
	return Cuaderno{}, false
}

// notaEnArrastre es junto a qué nota cae `n` soltada ahí, y si detrás: delante de la primera
// cuyo centro queda por debajo del puntero o, si no hay ninguna, detrás de la última
// (`insercion` de NoteCanvas.tsx). Así vale el hueco entre dos, y soltarla sobre su propio
// sitio la deja donde estaba. Solo entre las de su grupo, y las fijadas aparte.
func (p *Pantalla) notaEnArrastre(n Nota, en fyne.Position) (*Tarjeta, bool) {
	if p.orden != OrdenManual || p.desplazador == nil || !contienePunto(p.desplazador, en) {
		return nil, false
	}
	columna := -1
	if p.activo.Vista == Columnas {
		if columna = p.columnaEnArrastre(en); columna < 0 {
			return nil, false
		}
	} else if v := p.lienzo.virtuales; len(v) == 0 || en.Y < fyne.CurrentApp().Driver().AbsolutePositionForObject(v[0].c).Y {
		return nil, false // en la cabecera del cuaderno, encima de la lista
	}
	var antes, ultima *Tarjeta
	var yAntes, yUltima float32
	for _, t := range p.lienzo.vivas {
		if !t.recibe(n, columna) {
			continue
		}
		y := fyne.CurrentApp().Driver().AbsolutePositionForObject(t).Y
		if en.Y < y+t.Size().Height/2 {
			if antes == nil || y < yAntes {
				antes, yAntes = t, y
			}
		} else if ultima == nil || y > yUltima {
			ultima, yUltima = t, y
		}
	}
	if antes != nil {
		return antes, false
	}
	return ultima, ultima != nil
}

// recibe dice si `n` se puede soltar junto a esta: es otra de su grupo, fijada o no como ella, y
// de esa columna si la hay. La que su columna no cuelga no está en la ventana: su posición es de
// cuando lo estuvo.
func (t *Tarjeta) recibe(n Nota, columna int) bool {
	return !t.fuera && t.nota.ID != n.ID && t.nota.Grupo == n.Grupo && t.nota.Fijada == n.Fijada &&
		(columna < 0 || columnaDe(t.nota) == columna)
}

// columnaEnArrastre es la columna de debajo del puntero, o encima de él si acaba antes.
func (p *Pantalla) columnaEnArrastre(en fyne.Position) int {
	columna, fondo := -1, float32(0)
	if p.orden != OrdenManual || p.desplazador == nil || !contienePunto(p.desplazador, en) {
		return columna
	}
	for i, o := range p.lienzo.columnas {
		a, tam := fyne.CurrentApp().Driver().AbsolutePositionForObject(o), o.Size()
		if en.X < a.X || en.X > a.X+tam.Width || en.Y < a.Y {
			continue
		}
		if abajo := a.Y + tam.Height; columna < 0 || abajo > fondo {
			columna, fondo = i, abajo
		}
	}
	return columna
}

func (p *Pantalla) limpiarArrastreNota() {
	for _, t := range p.lienzo.vivas {
		if t.insercion != 0 {
			t.insercion = 0
			t.Refresh()
		}
	}
	for id, f := range p.lateral.filasCuaderno {
		if activa := id == p.lateral.Activo; f.Activa != activa {
			f.Activa = activa
			f.Refresh()
		}
	}
	for _, o := range p.dia.marcasDestino {
		o.Hide()
	}
	for _, o := range p.lienzo.marcasColumnas {
		o.Hide()
	}
}

func (p *Pantalla) marcarArrastreNota(n Nota, en fyne.Position) {
	p.marcarDestinoNota(n, en)
	s := p.desplazador
	if !p.puedeEscribir() || s == nil || !contienePunto(s, en) {
		p.autoArrastre.Parar()
		return
	}
	p.autoArrastre.Actualizar(s, en, func(_, dy float32) {
		s.ScrollToOffset(fyne.NewPos(s.Offset.X, s.Offset.Y+dy))
		// ScrollToOffset no avisa a OnScrolled: las tarjetas que entran, a mano.
		p.lienzo.alDesplazar()
		p.marcarDestinoNota(n, en)
	})
}

func (p *Pantalla) marcarDestinoNota(n Nota, en fyne.Position) {
	p.limpiarArrastreNota()
	if !p.puedeEscribir() {
		return
	}
	if i := p.diaEnArrastre(en); i >= 0 {
		if i < len(p.dia.marcasDestino) {
			p.dia.marcasDestino[i].Show()
		}
		return
	}
	if c, ok := p.cuadernoEnArrastre(en); ok {
		p.lateral.filasCuaderno[c.ID].Activa = true
		p.lateral.filasCuaderno[c.ID].Refresh()
		return
	}
	if t, despues := p.notaEnArrastre(n, en); t != nil {
		t.insercion = -1
		if despues {
			t.insercion = 1
		}
		t.Refresh()
	} else if col := p.columnaEnArrastre(en); col >= 0 {
		p.lienzo.marcasColumnas[col].Show()
	}
}

func (p *Pantalla) soltarNota(n Nota, en fyne.Position) {
	p.autoArrastre.Parar()
	defer p.limpiarArrastreNota()
	if !p.puedeEscribir() {
		return
	}
	if p.diaEnArrastre(en) >= 0 {
		p.soltarEnDia(n, en)
		return
	}
	if c, ok := p.cuadernoEnArrastre(en); ok {
		p.lanzar(func() error { return p.moverACuaderno(n.ID, c, true) })
		return
	}
	columna := -1
	if p.activo.Vista == Columnas {
		columna = p.columnaEnArrastre(en)
	}
	if t, despues := p.notaEnArrastre(n, en); t != nil {
		p.reordenarNota(n, t.nota.ID, despues, columna)
	} else if columna >= 0 {
		p.reordenarNota(n, "", false, columna)
	}
}

func (p *Pantalla) cancelarArrastreNota() {
	p.autoArrastre.Parar()
	for _, t := range p.lienzo.vivas {
		t.cancelarArrastre()
	}
	p.limpiarArrastreNota()
}
