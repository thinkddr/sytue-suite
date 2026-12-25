// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"fmt"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Cómo se recorre la línea de tiempo: la barra para saltar a una fecha y el menú «Vista».

// unaPagina es lo que cabe en la primera página: con menos, y de un solo año, no hay
// adónde saltar.
const unaPagina = 100

// BarraDeAnyos es `BarraDeAnyos.tsx`: «Recientes», un botón por año y el campo de fecha
// para ir a un día suelto; con un año elegido, debajo, sus doce meses. El elegido va en
// secundario y los demás de fantasma.
//
// Por debajo de `md`, cada fila es UNA que se desliza de lado como la nav; por encima,
// `flex-wrap`: una Fila sin partir sumaba el ancho de todos los años al mínimo de la
// ventana, y con quince años de galería no se podía estrechar.
func BarraDeAnyos(v Vista, anyos []api.TimelineYear, activo string, alElegir func(desde string)) fyne.CanvasObject {
	if len(anyos) == 0 || len(anyos) < 2 && anyos[0].Count <= unaPagina {
		return nil
	}
	elegir := func(desde string) {
		if alElegir != nil {
			alElegir(desde)
		}
	}
	boton := func(texto, desde string, puesto bool) *ui.Boton {
		variante := ui.Fantasma
		if puesto {
			variante = ui.Secundario
		}
		return ui.NuevoBoton(texto, func() { elegir(desde) }).Con(variante, ui.TallaSM)
	}
	anyo := activo[:min(len(activo), 4)]
	hijos := []fyne.CanvasObject{boton(v.Traduce("gallery.latest"), "", activo == "")}
	elegido := 0
	for i, a := range anyos {
		n := strconv.Itoa(a.Year)
		hijos = append(hijos, boton(n, n, n == anyo))
		if n == anyo {
			elegido = i + 1
		}
	}
	hijos = append(hijos, campoDeDia(v, activo, elegir))
	filas := filaDeSaltos(v, hijos, elegido)
	if anyo == "" {
		return filas
	}
	meses := make([]fyne.CanvasObject, 12)
	elegido = 0
	for i := range meses {
		m := time.Month(i + 1)
		desde := fmt.Sprintf("%s-%02d", anyo, i+1)
		nombre := conInicial(i18n.FormatMonthShort(v.T.Locale(), time.Date(2001, m, 1, 0, 0, 0, 0, time.UTC)))
		puesto := activo[:min(len(activo), 7)] == desde
		if puesto {
			elegido = i
		}
		meses[i] = boton(nombre, desde, puesto)
	}
	return ui.PilaBloques(ui.Bloque{Obj: filas, Margen: tema.Espacio(1)}, ui.Bloque{Obj: filaDeSaltos(v, meses, elegido)})
}

func filaDeSaltos(v Vista, hijos []fyne.CanvasObject, elegido int) fyne.CanvasObject {
	if v.Ventana >= ui.CorteMD {
		// El ancho de la caja de la galería, para que el mínimo sea el del flujo YA
		// partido: la pila de bloques suma mínimos y, sin él, contaría una sola línea.
		_, ancho := CajaGaleria(v.Ventana)
		return container.New(ui.Flujo{Hueco: tema.Espacio(1), Ancho: ancho}, hijos...)
	}
	alto := float32(0)
	for _, h := range hijos {
		alto = max(alto, h.MinSize().Height)
	}
	tira := ui.NuevaTiraDeslizable(alto, tema.Espacio(1), hijos...)
	tira.AnchoPropio = true
	tira.Difuminar = ui.FondoHojaEn(v.Variante)
	return container.New(&tiraConElegido{tira: tira, elegido: hijos[elegido]}, tira)
}

// tiraConElegido enseña el elegido al montarse: la pantalla se rehace al saltar y la tira
// volvía al principio, con el mes que se acababa de pulsar fuera de la vista.
type tiraConElegido struct {
	tira    *ui.TiraDeslizable
	elegido fyne.CanvasObject
	visto   bool
}

func (l *tiraConElegido) MinSize([]fyne.CanvasObject) fyne.Size { return l.tira.MinSize() }

func (l *tiraConElegido) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	l.tira.Move(fyne.NewPos(0, 0))
	l.tira.Resize(t)
	if !l.visto && t.Width > 0 {
		l.visto = true
		l.tira.Mostrar(l.elegido)
	}
}

// anchoCampoDia es lo que ocupa «dd/mm/aaaa» con el calendario al lado.
const anchoCampoDia = 9.5 * tema.Rem

// campoDeDia lleva a un día. Salta al completarlo, tecleado o elegido en el calendario: a
// medio teclear, «LeerFecha» no da ninguna, y un año de antes de la fotografía es una
// fecha a medias.
func campoDeDia(v Vista, activo string, elegir func(string)) fyne.CanvasObject {
	campo := ui.ConCalendario(ui.CampoFecha(ui.CampoSM), v.T.Locale(), time.UTC)
	campo.Rotulo = v.Traduce("gallery.jumpToDate")
	if t, err := time.Parse(time.DateOnly, activo); err == nil {
		campo.PonerTexto(ui.EscribirFecha(t))
	}
	campo.AlCambiar(func(s string) {
		t, vacia, ok := ui.LeerFecha(s, time.UTC)
		if desde := t.Format(time.DateOnly); ok && !vacia && t.Year() >= 1826 && t.Year() <= time.Now().Year() && desde != activo {
			elegir(desde)
		}
	})
	return container.New(fijo{ancho: anchoCampoDia}, campo)
}

// botonVista es el menú «Vista»: el tamaño de las fotos y por qué se agrupan.
func botonVista(v Vista, d Galeria) *ui.Boton {
	var b *ui.Boton
	b = ui.NuevoBoton(v.Traduce("gallery.viewOptions"), func() {
		mostrarMenu(v.Traduce("gallery.viewOptions"), b, menuVista(v, d))
	}).Con(ui.Fantasma, ui.TallaMD).ConIcono(iconos.Rejilla, 0)
	if v.Ventana < ui.CorteSM {
		b.Rotulo, b.Texto = b.Texto, ""
	}
	return b
}

// rotuloDeMenu es el `<p class="px-3 py-1 text-xs font-medium text-text-muted">` que
// encabeza un grupo de opciones.
func rotuloDeMenu(v Vista, clave string) fyne.CanvasObject {
	return container.New(ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
		ParrafoEn(v.Traduce(clave), tema.TextoXS, ui.Medio, "text-muted", v.Variante))
}

func menuVista(v Vista, d Galeria) []fyne.CanvasObject {
	var elems []fyne.CanvasObject
	grupo := func(rotulo string, opciones []opcionVista, puesta string, poner func(*ComoSeVe, string)) {
		elems = append(elems, rotuloDeMenu(v, rotulo))
		for _, o := range opciones {
			e := ui.NuevoElementoMenu(v.Traduce(o.clave), iconos.Ninguno, func() { d.AlVer(func(c *ComoSeVe) { poner(c, o.id) }) })
			e.Marcada = o.id == puesta
			elems = append(elems, e)
		}
	}
	grupo("gallery.tileSize", tamanyos, d.Ver.Tamanyo, func(c *ComoSeVe, id string) { c.Tamanyo = id })
	elems = append(elems, ui.NuevoSeparadorMenu())
	grupo("gallery.groupBy", agrupaciones, d.Ver.Agrupar, func(c *ComoSeVe, id string) { c.Agrupar = id })
	return elems
}
