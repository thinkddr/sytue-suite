// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Lo que en la web es `position: sticky` en `.bases-grid`: al bajar por la tabla se queda la
// cabecera, y al ir de lado, la primera columna. Sin ellas, cien filas más abajo no se sabe
// qué columna se mira, ni de qué fila es lo de la derecha.
//
// Todo se coloca como si no se hubiera desplazado y fijar() lo corre: así mover la rueda solo
// toca lo fijo, y no las celdas.

// anchoNuevo es la columna del «+» que añade un campo (`w-12`).
const anchoNuevo = 12 * 0.25 * tema.Rem

// partesFijas son las piezas de la rejilla que solo hacen falta para lo que se queda fijo.
type partesFijas struct {
	// fondos[fila] tapa lo que pasa por debajo de la primera columna, y esquina, lo que pasa
	// por debajo de su cabecera.
	fondos  []*canvas.Rectangle
	esquina *canvas.Rectangle
	// filoCol y filoCab separan lo fijo de lo que se desplaza.
	filoCol, filoCab *canvas.Rectangle
	// puestas es cuánto se ha corrido ya lo fijo, y corrido, si las capas van en el orden de
	// algo desplazado.
	puestas fyne.Position
	corrido bool
	// asas[col] arrastra la columna por su cabecera; sobre marca dónde caería.
	asas  []*asaDeCabecera
	sobre *canvas.Rectangle
	// nuevo es el «+» del final de la cabecera.
	nuevo *ui.BotonIcono
}

// armarAsas pone detrás de los nombres de la cabecera el asa de cada columna.
func (r *rejillaRenderer) armarAsas() {
	g, f := r.g, &r.fijas
	f.asas = f.asas[:0]
	f.sobre = canvas.NewRectangle(tema.Color("selected", r.variante))
	f.sobre.Hide()
	r.cabecera = append(r.cabecera, f.sobre)
	// Con el dedo, arrastrar la cabecera es desplazar la tabla: allí se mueve desde el menú.
	if g.AlMoverCampo != nil && !ui.EsTactil() {
		for _, c := range g.Campos {
			a := nuevaAsaDeCabecera(g, c.ID)
			f.asas = append(f.asas, a)
			r.cabecera = append(r.cabecera, a)
		}
	}
}

// armarNuevo pone el «+» del final de la cabecera, y colocarNuevo lo deja tras la última
// columna.
func (r *rejillaRenderer) armarNuevo() {
	r.fijas.nuevo = nil
	if r.g.AlNuevoCampo == nil {
		return
	}
	b := ui.NuevoBotonIcono(iconos.Mas, r.g.t("field.add"), r.g.AlNuevoCampo)
	b.Lado, b.TamIcono = ladoMenuCampo, iconoMenuCampo
	r.fijas.nuevo, r.cabecera = b, append(r.cabecera, b)
}

func (r *rejillaRenderer) colocarNuevo(cab float32) {
	if r.fijas.nuevo == nil {
		return
	}
	x := r.ancho0
	for _, a := range r.anchos {
		x += a + r.estirado
	}
	ui.ColocarDiana(r.fijas.nuevo, fyne.NewPos(x+tema.Espacio(2), (cab-ladoMenuCampo)/2), fyne.NewSquareSize(ladoMenuCampo))
}

// armarFijas crea los fondos opacos y los filetes. Van ocultos hasta que algo se desplaza.
func (r *rejillaRenderer) armarFijas() {
	f, v := &r.fijas, r.variante
	f.fondos = f.fondos[:0]
	debajo := make([]fyne.CanvasObject, 0, len(r.g.Registros))
	for range r.g.Registros {
		fondo := canvas.NewRectangle(tema.Color("surface", v))
		f.fondos = append(f.fondos, fondo)
		debajo = append(debajo, fondo)
	}
	r.primera = slices.Concat(debajo, r.primera)
	f.esquina = canvas.NewRectangle(r.cabeza.FillColor)
	f.filoCol, f.filoCab = canvas.NewRectangle(tema.Color("border", v)), canvas.NewRectangle(tema.Color("border", v))
}

// fijar lleva la cabecera y la primera columna adonde se han quedado a la vista.
func (r *rejillaRenderer) fijar() {
	g, f := r.g, &r.fijas
	d, en := g.fijas.Subtract(f.puestas), g.fijas
	f.puestas = en
	if f.corrido != !en.IsZero() {
		r.ordenar()
	}
	if d.Y != 0 {
		for _, o := range r.cabecera {
			o.Move(o.Position().AddXY(0, d.Y))
		}
	}
	if d.X != 0 {
		for _, o := range r.primera {
			o.Move(o.Position().AddXY(d.X, 0))
		}
		for _, x := range r.grupos {
			x.insignia.Move(x.insignia.Position().AddXY(d.X, 0))
			x.cuenta.Move(x.cuenta.Position().AddXY(d.X, 0))
		}
	}
	if r.marcarTodas != nil {
		r.marcarTodas.Move(r.marcarTodas.Position().Add(d))
	}
	cab, tam := g.altoCab(), g.Size()
	// Arriba del todo, la cabecera va por dentro del marco y con su esquina; ya desplazada
	// tapa hasta el canto, o asomaría la fila que pasa por debajo.
	borde, esquina := tema.Borde, esquinaDentro
	if en.Y > 0 {
		borde, esquina = 0, 0
	}
	r.cabeza.TopLeftCornerRadius, r.cabeza.TopRightCornerRadius = esquina, esquina
	r.cabeza.Move(fyne.NewPos(tema.Borde, en.Y+borde))
	r.cabeza.Resize(fyne.NewSize(max(tam.Width-2*tema.Borde, 0), cab-borde))
	f.esquina.Move(fyne.NewPos(en.X, en.Y+borde))
	f.esquina.Resize(fyne.NewSize(r.ancho0, cab-borde))
	f.filoCab.Move(fyne.NewPos(tema.Borde, en.Y+cab-tema.Borde))
	f.filoCab.Resize(fyne.NewSize(max(tam.Width-2*tema.Borde, 0), tema.Borde))
	f.filoCol.Move(fyne.NewPos(en.X+r.ancho0-tema.Borde, tema.Borde))
	f.filoCol.Resize(fyne.NewSize(tema.Borde, max(tam.Height-2*tema.Borde, 0)))
	for i, x := range f.fondos {
		ver(x, en.X > 0)
		if en.X > 0 {
			// Sin tapar el filete de la fila ni, en la última, el borde de abajo de la tabla.
			y := g.yDe(i) + tema.Borde
			x.Move(fyne.NewPos(en.X, y))
			x.Resize(fyne.NewSize(r.ancho0, min(r.alto-tema.Borde, max(tam.Height-tema.Borde-y, 0))))
		}
	}
	ver(f.esquina, !en.IsZero())
	ver(f.filoCol, en.X > 0)
	ver(f.filoCab, en.Y > 0)
	r.esconderTapados(cab)
}

// esconderTapados quita de la vista los controles que han quedado debajo de lo fijo: tapados
// no se ven, pero se seguirían pulsando.
func (r *rejillaRenderer) esconderTapados(cab float32) {
	g, en := r.g, r.g.fijas
	derecha := func(o fyne.CanvasObject) { ver(o, en.X <= 0 || o.Position().X >= en.X+r.ancho0) }
	for i := range r.menus {
		derecha(r.menus[i])
	}
	for i := range r.tiradores {
		derecha(r.tiradores[i])
	}
	if r.fijas.nuevo != nil {
		derecha(r.fijas.nuevo)
	}
	for i, a := range r.fijas.asas {
		// De una cabecera a medias, el asa es lo que se ve.
		x, ancho := r.columna(i)
		x0 := max(x, en.X+r.ancho0)
		a.Move(fyne.NewPos(x0, en.Y))
		a.Resize(fyne.NewSize(max(x+ancho-x0, 0), cab))
		ver(a, x+ancho > x0)
	}
	debajo := func(y, alto float32) bool { return en.Y <= 0 || y+alto/2 >= en.Y+cab }
	for i, x := range r.grupos {
		ver(x.boton, debajo(g.yDeGrupo(i), altoGrupo()))
	}
	for fila := range g.Registros {
		si := debajo(g.yDe(fila), r.alto)
		if fila < len(r.marcar) {
			ver(r.marcar[fila], si)
		}
		if fila < len(r.abrir) {
			ver(r.abrir[fila], si)
		}
		if fila < len(r.comentar) {
			ver(r.comentar[fila], si)
		}
	}
}

// ver enseña u oculta, sin repintar lo que ya está como toca.
func ver(o fyne.CanvasObject, si bool) {
	switch {
	case si && !o.Visible():
		o.Show()
	case !si && o.Visible():
		o.Hide()
	}
}

// opacoSobreHoja es el color de una fila sin transparencia: la primera columna fija tiene que
// tapar, y el de la fila es un velo.
func opacoSobreHoja(c color.NRGBA, v tema.Variante) color.NRGBA {
	return tokens.SobreSRGB(c, tema.Color("surface", v))
}

// Fijar dice cuánto se ha ido por la izquierda y por arriba lo que se ve de la rejilla.
func (g *rejilla) Fijar(en fyne.Position) {
	if g.r == nil {
		return
	}
	// La cabecera no se sale de la tabla: se va con su última fila.
	en.Y = min(max(en.Y, 0), max(g.Size().Height-g.altoCab()-g.r.alto, 0))
	en.X = max(en.X, 0)
	if en != g.fijas {
		g.fijas = en
		g.r.fijar()
	}
}

// fijarRejilla vuelve a calcular qué parte de la rejilla se ve, después de desplazar la
// página o la propia rejilla, o de volver a armar lo que tiene encima.
func (p *Pantalla) fijarRejilla() {
	arriba, hay := p.sitioDeLaRejilla()
	if !hay {
		return
	}
	b := p.abierta
	y := p.scroll.Offset.Y - arriba
	if b.pegada != nil {
		y += b.pegada.barra.Size().Height // la cabecera se queda debajo de la barra
	}
	b.rejilla.Fijar(fyne.NewPos(b.lado.X(), y))
	if b.pegada != nil {
		b.pegada.fijar(min(y, b.rejilla.fijas.Y) + huecoPegada)
	}
}

// sitioDeLaRejilla es a qué altura de la página está la rejilla, si se ve.
func (p *Pantalla) sitioDeLaRejilla() (float32, bool) {
	if p.scroll == nil || p.abierta == nil || p.abierta.lado == nil {
		return 0, false
	}
	en, hay := posicionEn(p.scroll.Content, p.abierta.lado)
	return en.Y, hay
}

// posicionEn es dónde está `o` dentro de `raiz`. No se le pregunta al driver porque lo que se
// acaba de armar no tiene lienzo hasta que se pinta, y diría que está en el origen.
func posicionEn(raiz, o fyne.CanvasObject) (fyne.Position, bool) {
	if raiz == o {
		return fyne.Position{}, true
	}
	if c, ok := raiz.(*fyne.Container); ok {
		for _, h := range c.Objects {
			if en, hay := posicionEn(h, o); hay {
				return en.Add(h.Position()), true
			}
		}
	}
	return fyne.Position{}, false
}

// barraPegada es la barra de lo marcado (`sticky top-0 z-30`) con la rejilla debajo: con la
// fila cien marcada, sus acciones siguen a la vista.
type barraPegada struct {
	barra, lado fyne.CanvasObject
	caja        *fyne.Container
	// y es cuánto ha bajado la barra desde su sitio.
	y float32
}

// huecoPegada es lo que separa la barra de la rejilla: el de la columna en la que van.
var huecoPegada = tema.Espacio(2)

func nuevaBarraPegada(barra, lado fyne.CanvasObject) *barraPegada {
	b := &barraPegada{barra: barra, lado: lado}
	b.caja = container.New(b, barra, lado)
	return b
}

// AltoCon es lo que miden a ese ancho: la barra pasa de línea si no cabe.
func (b *barraPegada) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	return ui.AltoA(b.barra, ancho) + huecoPegada + ui.AltoA(b.lado, ancho)
}

func (b *barraPegada) MinSize([]fyne.CanvasObject) fyne.Size {
	arriba, abajo := b.barra.MinSize(), b.lado.MinSize()
	return fyne.NewSize(max(arriba.Width, abajo.Width), arriba.Height+huecoPegada+abajo.Height)
}

func (b *barraPegada) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	alto := ui.AltoA(b.barra, t.Width)
	b.barra.Move(fyne.NewPos(0, b.y))
	b.barra.Resize(fyne.NewSize(t.Width, alto))
	b.lado.Move(fyne.NewPos(0, alto+huecoPegada))
	b.lado.Resize(fyne.NewSize(t.Width, max(t.Height-alto-huecoPegada, 0)))
}

// fijar baja la barra. Solo va por encima de la rejilla cuando la tapa: en su sitio, Tab la
// encuentra antes que a la tabla.
func (b *barraPegada) fijar(y float32) {
	b.y = max(y, 0)
	b.barra.Move(fyne.NewPos(0, b.y))
	if b.y > 0 {
		b.caja.Objects = []fyne.CanvasObject{b.lado, b.barra}
	} else {
		b.caja.Objects = []fyne.CanvasObject{b.barra, b.lado}
	}
}

// asaDeCabecera es la cabecera de una columna para quien puede cambiar el orden: se arrastra
// hasta la de otra y ocupa su sitio. No se pulsa, así que el clic sigue siendo de la rejilla.
type asaDeCabecera struct {
	widget.BaseWidget
	g     *rejilla
	campo string
}

var _ fyne.Draggable = (*asaDeCabecera)(nil)

func nuevaAsaDeCabecera(g *rejilla, campo string) *asaDeCabecera {
	a := &asaDeCabecera{g: g, campo: campo}
	a.ExtendBaseWidget(a)
	return a
}

func (a *asaDeCabecera) Dragged(e *fyne.DragEvent) {
	a.g.arrastrarCabecera(a.campo, a.Position().X+e.Position.X)
}
func (a *asaDeCabecera) DragEnd() { a.g.soltarCabecera(a.campo) }

func (a *asaDeCabecera) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

// arrastrarCabecera marca la columna que hay en `x`, que es donde caería la que se arrastra.
func (g *rejilla) arrastrarCabecera(campo string, x float32) {
	col := indiceDe(g.Campos, campo)
	if g.r == nil || col < 0 {
		return
	}
	destino, hay := g.r.columnaEn(x)
	g.destino = ""
	if hay && destino != col {
		g.destino = g.Campos[destino].ID
		xd, ancho := g.r.columna(destino)
		g.r.fijas.sobre.Move(fyne.NewPos(xd, g.r.cabeza.Position().Y))
		g.r.fijas.sobre.Resize(fyne.NewSize(ancho, g.r.cabeza.Size().Height))
	}
	ver(g.r.fijas.sobre, g.destino != "")
	t := g.r.titulos[col]
	tenue := tema.Color("text", g.r.variante)
	tenue.A /= 2 // `opacity-50`: la que se lleva
	t.Color = tenue
	t.Refresh()
}

// soltarCabecera pone la columna arrastrada en el sitio de la marcada.
func (g *rejilla) soltarCabecera(campo string) {
	col, destino := indiceDe(g.Campos, campo), indiceDe(g.Campos, g.destino)
	g.destino = ""
	if g.r == nil || col < 0 {
		return
	}
	ver(g.r.fijas.sobre, false)
	g.r.titulos[col].Color = tema.Color("text", g.r.variante)
	g.r.titulos[col].Refresh()
	if destino >= 0 {
		g.llevarCampo(col, destino)
	}
}

// llevarCampo pone la columna `col` en el sitio de `destino`. El foco va con ella, y se dice
// adónde ha ido (el `role="status"` de la web).
func (g *rejilla) llevarCampo(col, destino int) {
	if g.AlMoverCampo == nil || col == destino || min(col, destino) < 0 || max(col, destino) >= len(g.Campos) {
		return
	}
	c, foco := g.Campos[col], ""
	if g.foco.col < len(g.Campos) {
		foco = g.Campos[g.foco.col].ID
	}
	g.AlMoverCampo(c, g.Campos[destino])
	if i := indiceDe(g.Campos, foco); i >= 0 {
		g.foco.col = i
	}
	g.Aviso = g.t("field.moved", i18n.Vars{"name": c.Name, "n": destino + 1})
	g.Refresh()
}

// botonDeFila es uno de los iconos de la primera columna: abrir el registro o comentarlo.
func (r *rejillaRenderer) botonDeFila(nombre string, icono iconos.Icono, al func()) *ui.Boton {
	b := ui.NuevoBoton(nombre, al).Con(ui.Fantasma, ui.TallaSM).ConIcono(icono, 14)
	b.SoloIcono = true
	r.primera = append(r.primera, b)
	return b
}

// ordenar junta las capas en orden de pintado, que es también el de Tab: la cabecera va antes
// que los botones de las filas. Donde se cruzan las dos manda la esquina.
func (r *rejillaRenderer) ordenar() {
	f := &r.fijas
	f.corrido = !r.g.fijas.IsZero()
	var todas []fyne.CanvasObject
	if r.marcarTodas != nil {
		todas = append(todas, r.marcarTodas)
	}
	esquina := []fyne.CanvasObject{f.esquina}
	if f.corrido {
		r.objetos = slices.Concat(r.celdas, r.cabecera, r.primera, esquina, todas)
	} else {
		r.objetos = slices.Concat(r.celdas, r.cabecera, todas, r.primera, esquina)
	}
	r.objetos = append(r.objetos, f.filoCab, f.filoCol, r.resalte)
}
