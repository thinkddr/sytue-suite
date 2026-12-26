// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Señalar dentro de la columna: seleccionar y copiar su texto, el menú de cada pieza y lo
// buscado.

// posicion es un hueco entre dos letras del documento.
type posicion struct{ pagina, orden, runa int }

func (a posicion) comparar(b posicion) int {
	return cmp.Or(cmp.Compare(a.pagina, b.pagina), cmp.Compare(a.orden, b.orden), cmp.Compare(a.runa, b.runa))
}

// cajaDeTexto es lo que ocupan unas letras seguidas, desde la esquina de su pieza.
type cajaDeTexto struct {
	en  fyne.Position
	tam fyne.Size
}

// hueco es dónde cae el que hay delante de la runa k.
func (x trazo) hueco(z *pieza, k int) float32 {
	w := x.ancho
	if k < x.hasta {
		w = min(ui.MedirConCara(string(z.texto.runas[x.desde:max(k, x.desde)]), tema.Escalon{Tam: z.tam * x.letra.escala()}, x.letra.cara()).Width, x.ancho)
	}
	if x.alReves {
		return x.x + x.ancho - w
	}
	return x.x + w
}

// cajas son las de [desde, hasta): una por renglón, o más si se mezclan los dos sentidos.
func (z *pieza) cajas(desde, hasta int) (out []cajaDeTexto) {
	for _, r := range z.renglones {
		k := len(out)
		for _, x := range r.trazos {
			ini, fin := max(desde, x.desde), min(hasta, x.hasta)
			if ini >= fin {
				continue
			}
			a, b := x.hueco(z, ini), x.hueco(z, fin)
			a, b = min(a, b), max(a, b)
			if n := len(out); n > k && a-out[n-1].en.X-out[n-1].tam.Width < 1 {
				out[n-1].tam.Width = b - out[n-1].en.X
				continue
			}
			out = append(out, cajaDeTexto{fyne.NewPos(a, r.y), fyne.NewSize(b-a, z.linea)})
		}
	}
	return out
}

// piezaCerca es la que hay más cerca de un punto de la columna, y el punto dentro de ella.
func (c *columna) piezaCerca(en fyne.Position, vale func(*pieza) bool) (*pieza, fyne.Position) {
	n := c.paginaEn(en.Y)
	en = en.Subtract(fyne.NewPos(c.izquierda(), c.arribas[n-1]))
	var mejor *pieza
	var dentro fyne.Position
	lejosX, lejosY := float32(math.MaxFloat32), float32(math.MaxFloat32)
	for _, z := range c.hacer(n).leidas {
		if !vale(z) {
			continue
		}
		p := en.Subtract(z.enSuPagina())
		dx, dy := max(-p.X, p.X-z.ancho, 0), max(-p.Y, p.Y-z.alto, 0)
		if dy < lejosY || dy == lejosY && dx < lejosX {
			mejor, dentro, lejosX, lejosY = z, p, dx, dy
		}
	}
	return mejor, dentro
}

// posicionEn es el hueco entre letras más cercano a un punto.
func (c *columna) posicionEn(en fyne.Position) (posicion, *pieza) {
	z, p := c.piezaCerca(en, func(z *pieza) bool { return z.texto != nil })
	if z == nil {
		return posicion{}, nil
	}
	out := posicion{pagina: z.pagina, orden: z.orden}
	r := z.renglones[min(max(int(p.Y/z.linea), 0), len(z.renglones)-1)]
	out.runa = r.desde
	lejos := float32(math.MaxFloat32)
	for _, x := range r.trazos {
		d := max(x.x-p.X, p.X-x.x-x.ancho, 0)
		if d >= lejos {
			continue
		}
		lejos = d
		n := x.hasta - x.desde
		k := x.desde + sort.Search(n, func(i int) bool { return x.hueco(z, x.desde+i) >= p.X != x.alReves })
		if antes := max(k-1, x.desde); abs32(x.hueco(z, antes)-p.X) < abs32(x.hueco(z, k)-p.X) {
			k = antes
		}
		for k < x.hasta && unicode.Is(unicode.Mn, z.texto.runas[k]) {
			k++
		}
		out.runa = k
	}
	return out, z
}

func abs32(x float32) float32 { return max(x, -x) }

// seleccionar marca de un sitio a otro.
func (c *columna) seleccionar(desde, hasta posicion) {
	c.desde, c.hasta = desde, hasta
	for z, o := range c.montadas {
		t, ok := o.(*textoDeColumna)
		if !ok {
			continue
		}
		if ini, fin, _ := c.seleccionadoDe(z); [2]int{ini, fin} != t.marcado {
			t.repintar()
		}
	}
}

// seleccionadoDe es lo que hay marcado en una pieza.
func (c *columna) seleccionadoDe(z *pieza) (ini, fin int, hay bool) {
	a, b := c.desde, c.hasta
	if a.comparar(b) > 0 {
		a, b = b, a
	}
	suya := posicion{pagina: z.pagina, orden: z.orden}
	if z.orden < 0 || a == b || (posicion{a.pagina, a.orden, 0}).comparar(suya) > 0 || (posicion{b.pagina, b.orden, 0}).comparar(suya) < 0 {
		return 0, 0, false
	}
	fin = len(z.texto.runas)
	if a.pagina == z.pagina && a.orden == z.orden {
		ini = a.runa
	}
	if b.pagina == z.pagina && b.orden == z.orden {
		fin = min(b.runa, fin)
	}
	return ini, fin, fin > ini
}

// seleccionado es el texto marcado: cada pieza en su renglón, y las celdas de una fila, con un
// tabulador en medio, que es como se pegan en una hoja de cálculo.
func (c *columna) seleccionado() string {
	a, b := c.desde, c.hasta
	if a == b {
		return ""
	}
	if a.comparar(b) > 0 {
		a, b = b, a
	}
	var s strings.Builder
	for n := a.pagina; n <= b.pagina; n++ {
		for _, z := range c.hacer(n).leidas {
			if z.texto == nil {
				continue
			}
			ini, fin, hay := c.seleccionadoDe(z)
			if !hay {
				continue
			}
			if s.Len() > 0 {
				if z.alLado {
					s.WriteByte('\t')
				} else {
					s.WriteByte('\n')
				}
			}
			if ini == 0 && z.rotulo != "" {
				s.WriteString(z.rotulo + " ")
			}
			s.WriteString(string(z.texto.runas[ini:fin]))
		}
	}
	return s.String()
}

// palabraEn son los extremos de la palabra, o del signo, que hay en una posición.
func (z *pieza) palabraEn(k int) (ini, fin int) {
	rs := z.texto.runas
	if len(rs) == 0 {
		return 0, 0
	}
	k = min(k, len(rs)-1)
	if k > 0 && claseDeLetra(rs[k]) != 1 && claseDeLetra(rs[k-1]) == 1 {
		k-- // al final de una palabra es esa, y no el espacio
	}
	ini, fin = k, k+1
	for ini > 0 && claseDeLetra(rs[ini-1]) == claseDeLetra(rs[k]) {
		ini--
	}
	for fin < len(rs) && claseDeLetra(rs[fin]) == claseDeLetra(rs[k]) {
		fin++
	}
	return ini, fin
}

// menu es lo que se hace con la pieza que hay en ese punto.
func (c *columna) menu(en fyne.Position) {
	z, _ := c.piezaCerca(en, func(z *pieza) bool { return z.bloque != nil })
	if z == nil {
		return
	}
	var filas []fyne.CanvasObject
	if texto := c.queCopiar(z, en); texto != "" {
		filas = append(filas, ui.NuevoElementoMenu(c.p.t("cmd.copy"), iconos.Copias, func() { fyne.CurrentApp().Clipboard().SetContent(texto) }))
	}
	if z.sitio() != nil {
		filas = append(filas, ui.NuevoElementoMenu(c.p.t("pdf.view.reflow.onPage"), iconos.DriveFichero, func() { c.verEnLaPagina(z) }))
	}
	if len(filas) == 0 {
		return
	}
	c.lienzo.punto.Move(en)
	c.lienzo.punto.Resize(fyne.NewSize(1, 1))
	m := ui.NuevoMenu(filas...)
	m.AlInicio, m.Rotulo = true, c.p.t("pdf.view.reflow")
	m.Mostrar(c.lienzo.punto)
}

// queCopiar es lo marcado, si se pide el menú encima; si no, la pieza entera.
func (c *columna) queCopiar(z *pieza, en fyne.Position) string {
	if z.texto == nil {
		return ""
	}
	if ini, fin, hay := c.seleccionadoDe(z); hay {
		if p, _ := c.posicionEn(en); p.runa >= ini && p.runa <= fin {
			return c.seleccionado()
		}
	}
	return z.dicho()
}

// capaDeColumna recoge lo que se hace con el puntero fuera de los enlaces y las figuras.
type capaDeColumna struct {
	widget.BaseWidget
	c *columna
	// doble es cuándo fue el último doble clic: uno justo después, en el mismo sitio, marca el
	// párrafo.
	doble      time.Time
	dondeDoble fyne.Position
}

// capaConRaton, además, selecciona al arrastrar. Con el dedo, arrastrar desplaza.
type capaConRaton struct {
	capaDeColumna
	arrastra bool
}

var (
	_ fyne.DoubleTappable    = (*capaDeColumna)(nil)
	_ fyne.SecondaryTappable = (*capaDeColumna)(nil)
	_ fyne.Draggable         = (*capaConRaton)(nil)
	_ desktop.Cursorable     = (*capaConRaton)(nil)
)

func nuevaCapaDeColumna(c *columna) *capaDeColumna {
	k := &capaDeColumna{c: c}
	k.ExtendBaseWidget(k)
	return k
}

func nuevaCapaConRaton(c *columna) *capaConRaton {
	k := &capaConRaton{capaDeColumna: capaDeColumna{c: c}}
	k.ExtendBaseWidget(k)
	return k
}

func (k *capaDeColumna) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(nil))
}

// Tapped quita lo marcado.
func (k *capaDeColumna) Tapped(e *fyne.PointEvent) {
	triple := esTriple(k.doble, k.dondeDoble, e.Position)
	k.doble = time.Time{}
	if triple {
		if p, z := k.c.posicionEn(e.Position); z != nil {
			ini, fin := p, p
			ini.runa, fin.runa = 0, len(z.texto.runas)
			k.c.seleccionar(ini, fin)
		}
		return
	}
	k.c.seleccionar(posicion{}, posicion{})
}

func (k *capaDeColumna) TappedSecondary(e *fyne.PointEvent) { k.c.menu(e.Position) }

func (k *capaDeColumna) DoubleTapped(e *fyne.PointEvent) {
	k.doble, k.dondeDoble = time.Now(), e.Position
	if p, z := k.c.posicionEn(e.Position); z != nil {
		ini, fin := p, p
		ini.runa, fin.runa = z.palabraEn(p.runa)
		k.c.seleccionar(ini, fin)
	}
}

func (k *capaConRaton) Cursor() desktop.Cursor { return desktop.TextCursor }

// Dragged marca desde donde se pulsó. Fuera de la ventana, además, la corre.
func (k *capaConRaton) Dragged(e *fyne.DragEvent) {
	c := k.c
	hasta, z := c.posicionEn(e.Position)
	if z == nil {
		return
	}
	desde := c.desde
	if !k.arrastra {
		k.arrastra = true
		if p, z := c.posicionEn(e.Position.Subtract(e.Dragged)); z != nil {
			desde = p
		}
	}
	c.seleccionar(desde, hasta)
	arriba := c.desplazar.Offset.Y
	if y := e.Position.Y; y < arriba {
		c.p.mover(y - arriba)
	} else if abajo := arriba + c.vista.Height; y > abajo {
		c.p.mover(y - abajo)
	}
}

func (k *capaConRaton) DragEnd() { k.arrastra = false }

// ---- Lo buscado ----

// hallado es dónde está, en una pieza, lo que se ha encontrado, y su turno en la búsqueda.
type hallado struct{ desde, hasta, cual int }

// halladosDe reparte entre las piezas de una página lo encontrado en ella. El buscador da su sitio
// en la hoja; en la pieza, es la vez que toque de las que lo dice.
func (c *columna) halladosDe(n int) map[*pieza][]hallado {
	if hs, ya := c.hallados[n]; ya {
		return hs
	}
	out := map[*pieza][]hallado{}
	for i, x := range c.p.halla.lista {
		if x.Pagina != n-1 || x.Comentario != nil { // lo que dice un comentario no está en el texto
			continue
		}
		z := c.piezaDeLaZona(n, x)
		if z == nil || z.texto == nil {
			continue
		}
		if ini, fin := aparicion(z.texto.runas, []rune(x.Texto), len(out[z])); fin > ini {
			out[z] = append(out[z], hallado{ini, fin, i})
		}
	}
	if c.hallados == nil {
		c.hallados = map[int]map[*pieza][]hallado{}
	}
	c.hallados[n] = out
	return out
}

// piezaDeLaZona es la más pequeña que contiene lo encontrado.
func (c *columna) piezaDeLaZona(n int, x ZonaEncontrada) (mejor *pieza) {
	h := c.hechas[n]
	if h == nil || len(x.Zonas) == 0 {
		return nil
	}
	r := x.Zonas[0]
	mx, my, menor := (r[0]+r[2])/2, (r[1]+r[3])/2, math.Inf(1)
	for _, z := range h.leidas {
		c := z.bloque.Caja
		area := (c[2] - c[0]) * (c[3] - c[1])
		if mx >= c[0] && mx <= c[2] && my >= c[1] && my <= c[3] && area < menor {
			mejor, menor = z, area
		}
	}
	return mejor
}

// aparicion es la vez número `cual`, desde 0, que un texto dice otro. No cuentan las mayúsculas,
// los blancos ni los guiones: al leer se junta lo que la página parte en dos renglones.
func aparicion(en, que []rune, cual int) (ini, fin int) {
	limpio := func(rs []rune) (out []rune, donde []int) {
		for i, r := range rs {
			if !unicode.IsSpace(r) && r != '-' && r != '\u00ad' && r != '\u2010' {
				out, donde = append(out, unicode.ToLower(r)), append(donde, i)
			}
		}
		return out, donde
	}
	a, donde := limpio(en)
	b, _ := limpio(que)
	if len(b) == 0 {
		return 0, 0
	}
	for i := 0; i+len(b) <= len(a); i++ {
		if string(a[i:i+len(b)]) != string(b) {
			continue
		}
		ini, fin = donde[i], donde[i+len(b)-1]+1
		if cual == 0 {
			break
		}
		cual--
		i += len(b) - 1
	}
	return ini, fin
}

// sitioDe es la pieza y la runa donde está uno de los encontrados.
func (c *columna) sitioDe(n, cual int) (*pieza, int) {
	if cual >= len(c.p.halla.lista) {
		return nil, 0
	}
	z := c.piezaDeLaZona(n, c.p.halla.lista[cual])
	for _, x := range c.halladosDe(n)[z] {
		if x.cual == cual {
			return z, x.desde
		}
	}
	return z, 0
}

// remarcar pinta lo buscado de ahora.
func (c *columna) remarcar() {
	c.hallados = nil
	for _, o := range c.montadas {
		if t, ok := o.(*textoDeColumna); ok {
			t.repintar()
		}
	}
}

// verHallazgo lleva a la vista el que se mira. Si ya se ve, no se mueve nada.
func (c *columna) verHallazgo() {
	cual := c.p.halla.cual
	n := c.p.halla.lista[cual].Pagina + 1
	if h := c.hechas[n]; h != nil && !h.provisional {
		if z, runa := c.sitioDe(n, cual); z != nil && len(z.renglones) > 0 {
			y := c.arribas[n-1] + z.enSuPagina().Y + z.renglones[z.renglonDe(runa)].y - c.desplazar.Offset.Y
			if y >= aireAlSaltar && y+z.linea <= c.vista.Height-aireAlSaltar {
				c.asomarDeLado(z, runa)
				return
			}
		}
	}
	c.irA(ancla{pagina: n, orden: -1, hallazgo: cual + 1})
	if z, runa := c.sitioDe(n, cual); z != nil {
		c.asomarDeLado(z, runa)
	}
}

// asomarDeLado corre la tabla en la que está hasta que se vea esa letra.
func (c *columna) asomarDeLado(z *pieza, runa int) {
	d, ok := c.montadas[z.en].(*ui.DesplazaLado)
	if cajas := z.cajas(runa, runa+1); ok && len(cajas) > 0 {
		d.Mostrar(z.x+cajas[0].en.X, cajas[0].tam.Width)
	}
}
