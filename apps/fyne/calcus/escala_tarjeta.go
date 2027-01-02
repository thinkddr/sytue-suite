// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # La tarjeta de una escala de tiempo: `SheetTimeline` (`EscalaPanel.tsx`)
//
// La misma tarjeta que la segmentación, con una regla en vez de la lista: pulsar elige un
// periodo, arrastrar (o Mayús) los coge seguidos, y las flechas de los lados pasan de página.
//
//	cabecera h-7
//	<div class="p-2 pt-1.5">
//	  <div class="flex items-center gap-2 pb-1.5"> lo elegido (text-xs) · <select class="h-6">
//	  <div class="flex items-end gap-1">
//	    ‹ (h-7 w-6) · [años h-4 text-[10px] / regla border h-7] · › (h-7 w-6)

var (
	anchoEscala    = tema.Espacio(96)  // w-96
	margenEscala   = tema.Espacio(2)   // p-2
	arribaEscala   = tema.Espacio(1.5) // pt-1.5
	bajoUnidad     = tema.Espacio(1.5) // pb-1.5
	altoGrupos     = tema.Espacio(4)   // h-4
	altoPeriodo    = tema.Espacio(7)   // h-7
	anchoPasar     = tema.Espacio(6)   // w-6
	huecoRegla     = tema.Espacio(1)   // gap-1
	margenUnidad   = tema.Espacio(1.5) // el relleno del <select>
	textoDeLaRegla = tema.Escalon{Tam: 10, Linea: 16}
)

// ladoChevron es el chevrón del selector de la unidad.
const ladoChevron float32 = 10

// estadoRegla es lo que la tarjeta de una escala guarda entre pintados.
type estadoRegla struct {
	// pagina es el primer periodo de la página que se ha elegido a mano; nil, la de lo elegido.
	pagina *int
	// gesto es el arrastre en curso: de qué periodo a cuál.
	gesto *[2]int
	mayus bool
}

// dibujoRegla son las piezas de la regla que no tiene la lista.
type dibujoRegla struct {
	elegido *canvas.Text
	marco   [4]*canvas.Rectangle
	rayas   []*canvas.Rectangle
	grupos  []*canvas.Text
}

func (t *TarjetaSegmentacion) esEscala() bool {
	s, _ := t.segmentacion()
	return s.Dates != ""
}

// botonesDeEscala monta los que solo lleva una escala de tiempo.
func (t *TarjetaSegmentacion) botonesDeEscala() {
	t.antes = nuevoBotonTarjeta(iconos.EdChevronIzq, t.lz.t("timeline.prev", nil), func() { t.pasar(-1) })
	t.despues = nuevoBotonTarjeta(iconos.EdChevronDer, t.lz.t("timeline.next", nil), func() { t.pasar(1) })
	t.unidad = nuevoBotonTarjeta(iconos.EdChevronAbajo, t.lz.t("timeline.unit", nil), t.abrirUnidades)
	for _, b := range []*botonTarjeta{t.antes, t.despues, t.unidad} {
		b.tinta = colorPapel("text-muted")
	}
	t.unidad.selector = true
}

func (t *TarjetaSegmentacion) medidaEscala() fyne.Size {
	s, _ := t.segmentacion()
	f := t.lz.Libro.fechasDe(s, t.lz.t)
	alto := 2*tema.Borde + altoCabeceraTarjeta
	if !f.Activa || !f.Hay {
		return fyne.NewSize(anchoEscala, alto+2*rellenoAvisoSegY+tema.Texto2XS.Linea)
	}
	alto += arribaEscala + ladoBotonTarjeta + bajoUnidad + altoGrupos + altoPeriodo + 2*tema.Borde + margenEscala
	return fyne.NewSize(anchoEscala, alto)
}

// primero es el primer periodo de la página que se ve.
func (t *TarjetaSegmentacion) primero(s Segmentacion, f fechasEscala) int {
	if t.regla.pagina != nil {
		return *t.regla.pagina
	}
	return f.Primero(s.Dates)
}

// cajaRegla es la regla dentro de la tarjeta, sin su borde, al zoom de la hoja.
func (t *TarjetaSegmentacion) cajaRegla() (pos fyne.Position, tam fyne.Size) {
	z := t.lz.Rejilla.z()
	x := tema.Borde + margenEscala + anchoPasar + huecoRegla + tema.Borde
	y := tema.Borde + altoCabeceraTarjeta + arribaEscala + ladoBotonTarjeta + bajoUnidad + altoGrupos + tema.Borde
	return fyne.NewPos(x*z, y*z), fyne.NewSize(t.Size().Width-2*x*z, altoPeriodo*z)
}

// periodoEn es el periodo que hay en `p`; fuera de la regla, el del extremo más cercano y false.
func (t *TarjetaSegmentacion) periodoEn(p fyne.Position) (int, bool) {
	s, _ := t.segmentacion()
	f := t.lz.Libro.fechasDe(s, t.lz.t)
	pos, tam := t.cajaRegla()
	n := porPagina[s.Dates]
	if n == 0 || !f.Activa || !f.Hay || tam.Width <= 0 {
		return 0, false
	}
	dentro := p.X >= pos.X && p.X < pos.X+tam.Width && p.Y >= pos.Y && p.Y < pos.Y+tam.Height
	k := int((p.X - pos.X) / tam.Width * float32(n))
	return t.primero(s, f) + min(max(k, 0), n-1), dentro
}

// periodoEncima es el periodo que tiene el puntero debajo, o −1.
func (t *TarjetaSegmentacion) periodoEncima() int {
	if !t.conPuntero || !t.esEscala() {
		return -1
	}
	if i, dentro := t.periodoEn(t.puntero); dentro {
		return i
	}
	return -1
}

// elegir filtra por el tramo entre dos periodos.
func (t *TarjetaSegmentacion) elegir(a, b int) {
	if s, ok := t.segmentacion(); ok {
		x := tramoEntre(s.Dates, a, b)
		t.filtrarFechas(s, &x)
	}
}

// ancla es el extremo de lo elegido que se queda quieto al alargar con Mayús hasta `i`: el más
// lejano. Sin Mayús o sin nada elegido, el mismo `i`.
func (t *TarjetaSegmentacion) ancla(i int) int {
	s, _ := t.segmentacion()
	f := t.lz.Libro.fechasDe(s, t.lz.t)
	if !t.regla.mayus || f.Filtra == nil {
		return i
	}
	if a := periodoDe(s.Dates, f.Filtra.Desde); i > a {
		return a
	}
	return periodoDe(s.Dates, f.Filtra.Hasta)
}

func (t *TarjetaSegmentacion) pulsarRegla(p fyne.Position) {
	if i, dentro := t.periodoEn(p); dentro {
		t.fijarPagina()
		t.elegir(t.ancla(i), i)
	}
}

// fijarPagina deja quieta la página que se ve: que elegir no la cambie bajo el puntero.
func (t *TarjetaSegmentacion) fijarPagina() {
	s, _ := t.segmentacion()
	p := t.primero(s, t.lz.Libro.fechasDe(s, t.lz.t))
	t.regla.pagina = &p
}

// arrastrarRegla lleva el arrastre que empezó en la regla; false si no es suyo.
func (t *TarjetaSegmentacion) arrastrarRegla(e *fyne.DragEvent) bool {
	if !t.esEscala() {
		return false
	}
	if t.regla.gesto == nil {
		i, dentro := t.periodoEn(e.Position.Subtract(e.Dragged))
		if !dentro {
			return false
		}
		t.fijarPagina()
		t.regla.gesto = &[2]int{t.ancla(i), i}
	}
	if i, _ := t.periodoEn(e.Position); i != t.regla.gesto[1] {
		t.regla.gesto[1] = i
		t.Refresh()
	}
	return true
}

// soltarRegla filtra por lo arrastrado.
func (t *TarjetaSegmentacion) soltarRegla() {
	if g := t.regla.gesto; g != nil {
		t.regla.gesto = nil
		t.elegir(g[0], g[1])
	}
}

func (t *TarjetaSegmentacion) pasar(signo int) {
	s, _ := t.segmentacion()
	p := paginaDe(s.Dates, t.primero(s, t.lz.Libro.fechasDe(s, t.lz.t))+signo*porPagina[s.Dates])
	t.regla.pagina = &p
	t.Refresh()
}

// abrirUnidades es la lista del `<select>`.
func (t *TarjetaSegmentacion) abrirUnidades() {
	s, _ := t.segmentacion()
	elems := make([]fyne.CanvasObject, len(aspecto.UnidadesEscala))
	for i, u := range aspecto.UnidadesEscala {
		e := ui.NuevoElementoMenu(t.lz.t(u.Clave, nil), iconos.Ninguno, func() { t.lz.ponerUnidad(t, u.Valor) })
		e.Denso, e.Marcada = true, u.Valor == s.Dates
		elems[i] = e
	}
	m := ui.NuevoMenu(elems...)
	m.Rotulo = t.lz.t("timeline.unit", nil)
	m.Mostrar(t.unidad)
}

// filtrarFechas lleva el tramo (nil, todas las fechas) a la condición del autofiltro o, si es de
// una tabla dinámica, a la tabla.
func (t *TarjetaSegmentacion) filtrarFechas(s Segmentacion, x *tramoFechas) {
	c := t.lz
	switch {
	case s.Pivot != "":
		c.cambiarDinamica(func() bool { return c.Libro.FiltrarFechasDinamica(s, x, c.t) })
	case x == nil:
		c.ponerCondFiltro(s.Col, nil)
	default:
		cond := condicionDe(*x, c.Libro.fechasDe(s, c.t).Horas)
		c.ponerCondFiltro(s.Col, &cond)
	}
	t.Refresh()
}

// ponerUnidad cambia la unidad de una escala, con el permiso de los objetos.
func (c *Lienzo) ponerUnidad(t *TarjetaSegmentacion, unidad string) {
	if c.objetosCerrados() {
		return
	}
	t.regla.pagina = nil
	if c.Libro.PonerUnidad(t.id, unidad) {
		c.trasCambio()
	}
}

// escala pinta la tarjeta de una escala de tiempo.
func (r *tarjetaSegRenderer) escala(tam fyne.Size) []fyne.CanvasObject {
	t := r.t
	z := t.lz.Rejilla.z()
	s, _ := t.segmentacion()
	f := t.lz.Libro.fechasDe(s, t.lz.t)
	o := r.cabecera(tam, f.Campo, f.Filtra != nil)
	if !f.Activa || !f.Hay {
		return append(o, r.sinCuerpo(f.Activa, "timeline.noDates", tam))
	}
	b := tema.Borde * z
	x0, ancho := b+margenEscala*z, tam.Width-2*(b+margenEscala*z)
	y := b + (altoCabeceraTarjeta+arribaEscala)*z
	rot := rotulosDinamica(t.lz.t)

	// Lo elegido y la unidad.
	esc := aZoom(tema.TextoXS, z)
	anchoUnidad := float32(0)
	for _, u := range aspecto.UnidadesEscala {
		rotulo := t.lz.t(u.Clave, nil)
		anchoUnidad = max(anchoUnidad, ui.Medir(rotulo, esc, ui.Normal).Width)
		if u.Valor == s.Dates {
			t.unidad.texto = rotulo
		}
	}
	anchoUnidad += (3*margenUnidad + ladoChevron) * z
	alto := ladoBotonTarjeta * z
	t.unidad.Move(fyne.NewPos(x0+ancho-anchoUnidad, y))
	t.unidad.Resize(fyne.NewSize(anchoUnidad, alto))
	t.unidad.Refresh()
	if r.regla.elegido == nil {
		r.regla.elegido = ui.Texto("", tema.TextoXS, ui.Normal, colorPapel("text"))
	}
	elegido := t.lz.t("timeline.all", nil)
	if f.Filtra != nil {
		elegido = rotuloTramo(s.Dates, *f.Filtra, rot, region.Region)
	}
	r.regla.elegido.TextSize = esc.Tam
	ui.Truncar(r.regla.elegido, elegido, esc, ui.Normal, max(ancho-anchoUnidad-margenEscala*z, 0))
	ui.ColocarTexto(r.regla.elegido, esc, x0, y+(alto-esc.Linea)/2)
	o = append(o, r.regla.elegido, t.unidad)

	// Hasta dónde se puede pasar de página: las fechas que hay y, si va más allá, lo elegido.
	primero, n := t.primero(s, f), porPagina[s.Dates]
	desde, hasta := f.Limites.Desde, f.Limites.Hasta
	if f.Filtra != nil {
		desde, hasta = min(desde, f.Filtra.Desde), max(hasta, f.Filtra.Hasta)
	}
	t.antes.Inerte = primero <= paginaDe(s.Dates, periodoDe(s.Dates, desde))
	t.despues.Inerte = primero >= paginaDe(s.Dates, periodoDe(s.Dates, hasta))
	pos, regla := t.cajaRegla()
	for bt, x := range map[*botonTarjeta]float32{t.antes: x0, t.despues: x0 + ancho - anchoPasar*z} {
		bt.Move(fyne.NewPos(x, pos.Y+b))
		bt.Resize(fyne.NewSize(anchoPasar*z, altoPeriodo*z))
		bt.Refresh()
	}
	o = append(o, t.antes, t.despues)
	return append(o, r.periodos(s, f, rot, primero, n, pos, regla)...)
}

// periodos pinta la regla: sus grupos encima, sus periodos y su borde.
func (r *tarjetaSegRenderer) periodos(s Segmentacion, f fechasEscala, rot analisis.RotulosDinamica, primero, n int, pos fyne.Position, tam fyne.Size) []fyne.CanvasObject {
	t := r.t
	z := t.lz.Rejilla.z()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b := tema.Borde * z
	esc := aZoom(textoDeLaRegla, z)
	for len(r.fondos) < n {
		r.fondos = append(r.fondos, canvas.NewRectangle(color.NRGBA{}))
		r.textos = append(r.textos, ui.Texto("", textoDeLaRegla, ui.Normal, color.NRGBA{}))
	}
	for len(r.regla.rayas) < n-1 {
		r.regla.rayas = append(r.regla.rayas, canvas.NewRectangle(color.NRGBA{}))
	}
	a, c := 1, 0 // ninguno elegido
	if g := t.regla.gesto; g != nil {
		a, c = min(g[0], g[1]), max(g[0], g[1])
	} else if f.Filtra != nil {
		a, c = periodoDe(s.Dates, f.Filtra.Desde), periodoDe(s.Dates, f.Filtra.Hasta)
	}
	encima := t.periodoEncima()
	paso := tam.Width / float32(n)
	// El fondo de un periodo acaba donde empieza la raya del siguiente.
	fondo := func(rc *canvas.Rectangle, c color.NRGBA, k int, x float32) {
		w := paso
		if k < n-1 {
			w -= b
		}
		caja(rc, c, x, pos.Y, w, tam.Height)
	}
	fondos, rayas, textos := make([]fyne.CanvasObject, 0, n), make([]fyne.CanvasObject, 0, n), make([]fyne.CanvasObject, 0, 2*n)
	grupos := 0
	for k := range n {
		i, x := primero+k, pos.X+float32(k)*paso
		rc, tx := r.fondos[k], r.textos[k]
		tx.Color = colorPapel("text")
		peso := ui.Normal
		switch {
		case i >= a && i <= c:
			fondo(rc, tema.Color("primary", v), k, x)
			tx.Color, peso = tema.Color("on-primary", v), ui.Medio
		case i == encima:
			fondo(rc, colorPapel("bg-subtle"), k, x)
		default:
			rc.Hide()
		}
		tx.TextSize = esc.Tam
		w := ui.Truncar(tx, rotuloCorto(s.Dates, i, rot, region.Region), esc, peso, max(paso-b, 0))
		ui.ColocarTexto(tx, esc, x+(paso-w)/2, pos.Y+(tam.Height-esc.Linea)/2)
		fondos, textos = append(fondos, rc), append(textos, tx)
		if k > 0 {
			caja(r.regla.rayas[k-1], colorPapel("border"), x-b, pos.Y, b, tam.Height)
			rayas = append(rayas, r.regla.rayas[k-1])
		}
		g := grupoPeriodo(s.Dates, i, region.Region)
		if g == "" || k > 0 && g == grupoPeriodo(s.Dates, i-1, region.Region) {
			continue
		}
		largo := 1
		for k+largo < n && grupoPeriodo(s.Dates, i+largo, region.Region) == g {
			largo++
		}
		if grupos == len(r.regla.grupos) {
			r.regla.grupos = append(r.regla.grupos, ui.Texto("", textoDeLaRegla, ui.Normal, colorPapel("text-muted")))
		}
		gt := r.regla.grupos[grupos]
		grupos++
		gt.TextSize = esc.Tam
		ui.Truncar(gt, g, esc, ui.Normal, float32(largo)*paso)
		ui.ColocarTexto(gt, esc, x, pos.Y-b-altoGrupos*z)
		textos = append(textos, gt)
	}
	out := append(append(fondos, rayas...), textos...)
	borde := colorPapel("border")
	for k, m := range [4][4]float32{
		{pos.X - b, pos.Y - b, tam.Width + 2*b, b},
		{pos.X - b, pos.Y + tam.Height, tam.Width + 2*b, b},
		{pos.X - b, pos.Y, b, tam.Height},
		{pos.X + tam.Width, pos.Y, b, tam.Height},
	} {
		if r.regla.marco[k] == nil {
			r.regla.marco[k] = canvas.NewRectangle(borde)
		}
		caja(r.regla.marco[k], borde, m[0], m[1], m[2], m[3])
		out = append(out, r.regla.marco[k])
	}
	return out
}
