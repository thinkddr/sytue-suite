// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// rejillaRenderer pinta la rejilla con el lenguaje visual de aspecto.go: el glifo de tipo
// en cada cabecera, chips del color de su opción, números alineados a la derecha, filas
// alternas y la fila bajo el puntero resaltada.
type rejillaRenderer struct {
	g       *rejilla
	version int

	// marco es el borde de la tabla: con `StrokeWidth` salía un par de píxeles por dentro de
	// la cabecera y de las filas.
	marco                 *ui.Caja
	cabeza, anillo, ancla *canvas.Rectangle
	// resalte es el recuadro de «suelta aquí», encima de todo: las filas tapaban el borde.
	resalte *canvas.Rectangle
	// fondos[fila] es el fondo de la fila: alterno, bajo el puntero o con el foco.
	fondos           []*canvas.Rectangle
	lineas           []*canvas.Rectangle
	glifos           []fyne.CanvasObject
	titulos, numeros []*canvas.Text
	abrir, comentar  []*ui.Boton
	// menus[col] es el botón ▾ de la cabecera de cada campo, con el menú de lo que se
	// hace con él.
	menus []*ui.BotonIcono
	// tiradores[col] es el borde de cada cabecera que se arrastra para cambiar su ancho.
	tiradores []*tiradorAncho
	// marcar[fila] es la casilla de la fila, y marcarTodas la de la cabecera.
	marcar      []*ui.Eleccion
	marcarTodas *ui.Eleccion
	// grupos[i] es la cabecera de cada grupo; rango, el fondo de las celdas marcadas.
	grupos []*cabezaDeGrupo
	rango  *canvas.Rectangle
	// textos[fila][col] es el texto de la celda; nil donde va una casilla o chips.
	textos   [][]*canvas.Text
	casillas map[celda]fyne.CanvasObject
	chips    map[celda][]*ui.Insignia
	masChips map[celda]*ui.Insignia
	// otros[celda] es la marca de una celda en la que está otra persona: el recuadro y
	// la etiqueta con su nombre.
	otros map[celda]*marcaPresente
	// Las capas, de abajo arriba: lo que se desplaza, la cabecera y la primera columna. Las
	// junta ordenar(), en objetos.
	celdas, cabecera, primera, objetos []fyne.CanvasObject
	fijas                              partesFijas

	anchos       []float32
	ancho0, alto float32
	ladoBoton    float32
	estirado     float32
	conEditor    *ui.Entrada
	variante     tema.Variante
	// tactil es la densidad con la que se midió: con el dedo, la fila crece hasta los
	// 44 del botón de abrir.
	tactil bool
}

func (r *rejillaRenderer) Destroy()                     {}
func (r *rejillaRenderer) Objects() []fyne.CanvasObject { return r.objetos }

func (r *rejillaRenderer) poner() {
	if r.caducada() {
		r.armar()
	}
}

// caducada dice si lo armado ya no vale: otros datos, otra variante u otra densidad.
func (r *rejillaRenderer) caducada() bool {
	return r.version != r.g.version || r.tactil != ui.EsTactil() ||
		r.variante != tema.De(fyne.CurrentApp().Settings().ThemeVariant())
}

// armar crea los objetos de la cabecera y de cada fila, y mide las columnas.
func (r *rejillaRenderer) armar() {
	g := r.g
	r.version, r.tactil = g.version, ui.EsTactil()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.variante = v
	tinta, apagada := tema.Color("text", v), tema.Color("text-muted", v)

	r.marco = ui.NuevaCaja(tema.Color("surface", v), tema.Color("border", v), tema.RadioLG)
	r.cabeza = canvas.NewRectangle(tema.Color("bg-subtle", v))
	// Solo arriba, con la esquina de dentro del marco: entera dejaba una muesca abajo.
	r.cabeza.TopLeftCornerRadius, r.cabeza.TopRightCornerRadius = esquinaDentro, esquinaDentro
	r.anillo = canvas.NewRectangle(color.Transparent)
	r.anillo.StrokeWidth, r.anillo.StrokeColor = tema.AnilloFoco, tema.Color("focus-ring", v)
	r.ancla = canvas.NewRectangle(color.Transparent)
	r.resalte = canvas.NewRectangle(color.Transparent)
	r.resalte.CornerRadius, r.resalte.StrokeWidth, r.resalte.StrokeColor = tema.RadioLG, tema.AnilloFoco, tema.Color("focus-ring", v)
	r.celdas = r.marco.Objetos()
	r.cabecera, r.primera = []fyne.CanvasObject{r.cabeza}, nil

	muestra := ui.NuevoBoton("", nil).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Maximizar, 14)
	muestra.SoloIcono = true
	r.ladoBoton = ui.MedidaBotonDe(muestra).Height
	r.alto = 2*tema.Espacio(1.5) + r.ladoBoton

	r.anchos = make([]float32, len(g.Campos))
	r.titulos, r.glifos, r.menus = r.titulos[:0], r.glifos[:0], r.menus[:0]
	r.armarAsas()
	for i, c := range g.Campos {
		glifo := iconos.Trazo(iconoDeTipo(c.Kind), ladoIconoCabeza, "text-muted", v).Objeto()
		titulo := ui.Texto(c.Name, tema.TextoSM, ui.SemiNegrita, tinta)
		r.glifos, r.titulos = append(r.glifos, glifo), append(r.titulos, titulo)
		r.cabecera = append(r.cabecera, glifo, titulo)
		r.anchos[i] = ladoIconoCabeza + huecoCabeza + ui.Medir(c.Name, tema.TextoSM, ui.SemiNegrita).Width
		if g.conMenu() {
			// Un botón de verdad y no una zona pintada: Tab llega a él y el lector lo
			// anuncia como «Opciones del campo …», que es lo que no dice un glifo.
			menu := ui.NuevoBotonIcono(iconos.ChevronAbajo, g.t("field.actions", i18n.Vars{"name": c.Name}), func() { g.menuCampo(i) })
			menu.Lado, menu.TamIcono = ladoMenuCampo, iconoMenuCampo
			r.menus = append(r.menus, menu)
			r.cabecera = append(r.cabecera, menu)
			r.anchos[i] += huecoCabeza + ladoMenuCampo
		}
	}
	r.tiradores = r.tiradores[:0]
	if g.Ajustes != nil && !ui.EsTactil() { // con el dedo, lo mismo está en el menú
		for i := range g.Campos {
			x := nuevoTirador(func(dx float32) { r.tirar(i, dx) }, func() { g.Ajustes.alAncho(g.Campos[i].ID, g.Anchos[g.Campos[i].ID]) })
			x.alDoble = func() { g.Ajustes.alAncho(g.Campos[i].ID, 0) }
			r.tiradores = append(r.tiradores, x)
			r.cabecera = append(r.cabecera, x)
		}
	}
	r.armarNuevo()

	r.fondos, r.lineas, r.numeros, r.textos = r.fondos[:0], r.lineas[:0], r.numeros[:0], r.textos[:0]
	r.abrir, r.comentar = r.abrir[:0], r.comentar[:0]
	r.casillas = map[celda]fyne.CanvasObject{}
	r.chips = map[celda][]*ui.Insignia{}
	r.masChips = map[celda]*ui.Insignia{}
	r.otros = map[celda]*marcaPresente{}
	anchoNumero := r.armarFilas(tinta, apagada)
	r.armarFijas()
	for i := range r.anchos {
		r.anchos[i] = min(max(r.anchos[i]+2*margenCelda, minCelda), maxCelda)
		if px, hay := g.Anchos[g.Campos[i].ID]; hay {
			r.anchos[i] = float32(px)
		}
	}
	r.ancho0 = g.xNumero() + anchoNumero + margenFila0
	for _, hay := range []bool{g.AlAbrir != nil, g.AlComentar != nil} {
		if hay {
			r.ancho0 += tema.Espacio(1) + r.ladoBoton
		}
	}
	r.ancho0 = max(r.ancho0, tema.Espacio(12))
	r.celdas = append(r.celdas, r.ancla, r.anillo)
	r.conEditor = nil
	if g.editando && g.editor != nil {
		r.conEditor = g.editor
		r.celdas = append(r.celdas, g.editor)
	}
	r.ordenar()
	for fila := range g.Registros {
		r.pintarFila(fila)
	}
}

// armarFondos crea lo que va debajo de las filas: sus fondos, el del rango marcado, las
// cabeceras de los grupos y la casilla de marcarlas todas.
func (r *rejillaRenderer) armarFondos() {
	g, v := r.g, r.variante
	// Los fondos van debajo de todo, también del rango marcado, que pasa de una fila a otra.
	for fila := range g.Registros {
		fondo := canvas.NewRectangle(color.Transparent)
		if fila == len(g.Registros)-1 && (len(g.Grupos) == 0 || !g.Grupos[len(g.Grupos)-1].plegado) {
			// La última fila no sale por las esquinas de abajo del marco.
			fondo.BottomLeftCornerRadius, fondo.BottomRightCornerRadius = esquinaDentro, esquinaDentro
		}
		r.fondos = append(r.fondos, fondo)
		r.celdas = append(r.celdas, fondo)
	}
	r.rango = canvas.NewRectangle(tema.Color("selected", v))
	r.celdas = append(r.celdas, r.rango)
	r.grupos = r.grupos[:0]
	for _, x := range g.Grupos {
		cab := nuevaCabezaDeGrupo(g, x, v)
		r.grupos = append(r.grupos, cab)
		r.celdas = append(r.celdas, cab.fondo, cab.linea, cab.insignia, cab.cuenta)
		r.primera = append(r.primera, cab.boton)
	}
	r.marcar, r.marcarTodas = r.marcar[:0], nil
	if g.AlMarcar != nil && len(g.Registros) > 0 {
		r.marcarTodas = ui.NuevaCasilla(g.t("grid.selectAll"), func(si bool) { g.AlMarcarTodas(si) })
		r.marcarTodas.SinEtiqueta = true
	}
}

func (r *rejillaRenderer) armarFilas(tinta, apagada color.NRGBA) float32 {
	g, v := r.g, r.variante
	var anchoNumero float32
	r.armarFondos()
	for fila, reg := range g.Registros {
		linea := canvas.NewRectangle(tema.Color("border", v))
		n := strconv.Itoa(g.numeroDe(fila))
		numero := ui.Texto(n, tema.TextoXS, ui.Normal, apagada)
		anchoNumero = max(anchoNumero, ui.Medir(n, tema.TextoXS, ui.Normal).Width)
		r.lineas, r.numeros = append(r.lineas, linea), append(r.numeros, numero)
		r.celdas, r.primera = append(r.celdas, linea), append(r.primera, numero)
		if g.AlMarcar != nil {
			x := ui.NuevaCasilla(g.t("grid.selectRow", i18n.Vars{"n": n}), func(bool) { g.AlMarcar(fila, g.mayus()) })
			x.SinEtiqueta = true
			r.marcar = append(r.marcar, x)
			r.primera = append(r.primera, x)
		}
		if g.AlAbrir != nil {
			r.abrir = append(r.abrir, r.botonDeFila(g.t("grid.openRecord", i18n.Vars{"n": n}), iconos.Maximizar, func() { g.AlAbrir(reg) }))
		}
		if g.AlComentar != nil {
			nombre := g.t("comments.open", i18n.Vars{"name": g.t("grid.row", i18n.Vars{"n": n})})
			r.comentar = append(r.comentar, r.botonDeFila(nombre, iconos.Comentario, func() { g.AlComentar(reg) }))
		}
		textos := make([]*canvas.Text, len(g.Campos))
		for col, c := range g.Campos {
			switch {
			case c.Kind == api.BasesKindCheckbox:
				o := casilla(reg.Data[c.ID] == true, v)
				r.casillas[celda{fila, col}] = o
				r.celdas = append(r.celdas, o)
			case conChips(c):
				var ancho float32
				piezas := g.piezas(reg, c)
				for i, p := range piezas {
					ch := ui.NuevaInsignia(p.texto, p.tono)
					r.chips[celda{fila, col}] = append(r.chips[celda{fila, col}], ch)
					r.celdas = append(r.celdas, ch)
					if i > 0 {
						ancho += huecoChips
					}
					ancho += ui.MedidaInsignia(p.texto).Width
				}
				if len(piezas) > 1 {
					mas := ui.NuevaInsignia("", ui.InsigniaNeutra)
					r.masChips[celda{fila, col}] = mas
					r.celdas = append(r.celdas, mas)
				}
				r.anchos[col] = max(r.anchos[col], ancho)
			default:
				completo := g.textoCelda(reg, c)
				textos[col] = ui.Texto(completo, tema.TextoSM, ui.Normal, tintaDe(c, tinta, v))
				r.celdas = append(r.celdas, textos[col])
				r.anchos[col] = max(r.anchos[col], ui.Medir(completo, tema.TextoSM, ui.Normal).Width)
			}
			if quienes := g.Presentes[reg.ID+":"+c.ID]; len(quienes) > 0 {
				m := nuevaMarcaPresente(strings.Join(quienes, ", "), v)
				r.otros[celda{fila, col}] = m
				r.celdas = append(r.celdas, m.recuadro, m.fondo, m.texto)
			}
		}
		r.textos = append(r.textos, textos)
	}
	return anchoNumero
}

// pintarFila da a una fila su fondo: el de la fila con el foco, el de la fila bajo el
// puntero, el alterno (`even:bg-subtle/40`) o ninguno. Solo cambia un color: no recoloca.
func (r *rejillaRenderer) pintarFila(fila int) {
	if fila < 0 || fila >= len(r.fondos) {
		return
	}
	g, v := r.g, r.variante
	var c color.NRGBA
	switch {
	case g.enfocada && g.foco.fila == fila:
		c = tema.Color("primary", v)
		c.A = 22
	case g.hayEncima && g.filaEncima == fila:
		c = tema.Color("bg-subtle", v)
	default:
		if g.Color != nil {
			opcion, _ := g.Registros[fila].Data[g.Color.ID].(string)
			c = fondoDeFila(tonoDeOpcion(*g.Color, opcion), v)
		}
		if c.A == 0 && fila%2 == 1 {
			c = tema.Color("bg-subtle", v)
			c.A /= 2
		}
	}
	r.fondos[fila].FillColor = c
	r.fondos[fila].Refresh()
	r.fijas.fondos[fila].FillColor = opacoSobreHoja(c, v)
	r.fijas.fondos[fila].Refresh()
}

// casilla es la casilla de una celda: se ve y no se pulsa (`pointer-events-none`); la
// marca Espacio, Intro o el doble clic sobre la celda.
func casilla(marcada bool, v tema.Variante) fyne.CanvasObject {
	caja := canvas.NewRectangle(tema.Color("surface", v))
	caja.CornerRadius, caja.StrokeWidth, caja.StrokeColor = tema.RadioSM, tema.Borde, tema.Color("border-strong", v)
	caja.Resize(fyne.NewSquareSize(ladoCasilla))
	if !marcada {
		return container.NewWithoutLayout(caja)
	}
	caja.FillColor, caja.StrokeColor = tema.Color("primary", v), tema.Color("primary", v)
	tic := iconos.Trazo(iconos.Tic, ladoCasilla-4, "on-primary", v).Objeto()
	tic.Move(fyne.NewPos(2, 2))
	tic.Resize(fyne.NewSquareSize(ladoCasilla - 4))
	return container.NewWithoutLayout(caja, tic)
}

func (r *rejillaRenderer) MinSize() fyne.Size {
	r.poner()
	ancho := r.ancho0
	for _, a := range r.anchos {
		ancho += a
	}
	if r.fijas.nuevo != nil {
		ancho += anchoNuevo
	}
	return fyne.NewSize(ancho, r.g.altoCab()+float32(len(r.g.Registros))*r.alto+float32(len(r.g.Grupos))*altoGrupo())
}

// columna es dónde empieza la columna `col` y cuánto mide, ya estirada.
func (r *rejillaRenderer) columna(col int) (x, ancho float32) {
	x = r.ancho0
	for i := range col {
		x += r.anchos[i] + r.estirado
	}
	return x, r.anchos[col] + r.estirado
}

// cajaDe es la caja de una celda dentro de la rejilla.
func (r *rejillaRenderer) cajaDe(c celda) (fyne.Position, fyne.Size) {
	if c.col < 0 || c.col >= len(r.anchos) {
		return fyne.Position{}, fyne.Size{}
	}
	x, ancho := r.columna(c.col)
	return fyne.NewPos(x, r.g.yDe(c.fila)), fyne.NewSize(ancho, r.alto)
}

func (r *rejillaRenderer) celdaEn(p fyne.Position) (celda, bool) {
	fila, _ := r.g.enY(p.Y)
	if fila < 0 {
		return celda{}, false
	}
	col, ok := r.columnaEn(p.X)
	return celda{fila, col}, ok
}

// columnaEn es la columna de campos que hay a esa distancia del borde izquierdo.
func (r *rejillaRenderer) columnaEn(px float32) (int, bool) {
	if px < r.g.fijas.X+r.ancho0 { // la primera columna tapa lo que pasa por debajo
		return 0, false
	}
	for col := range r.anchos {
		if x, ancho := r.columna(col); px >= x && px < x+ancho {
			return col, true
		}
	}
	return 0, false
}

// colocarFondos coloca lo que no es de una fila: los grupos, el rango y marcarlas todas.
func (r *rejillaRenderer) colocarFondos(interior, cab float32) {
	for i, x := range r.grupos {
		x.colocar(r.g.yDeGrupo(i), interior)
	}
	r.colocarRango()
	if r.marcarTodas != nil {
		r.marcarTodas.Move(fyne.NewPos(xMarcar(), 0))
		r.marcarTodas.Resize(fyne.NewSize(ladoMarcar(), cab))
	}
}

// colocarPrimera coloca la primera columna de una fila: su casilla, su número y, pegados a la
// derecha, sus botones.
func (r *rejillaRenderer) colocarPrimera(fila int, y float32) {
	if fila < len(r.marcar) {
		r.marcar[fila].Move(fyne.NewPos(xMarcar(), y))
		r.marcar[fila].Resize(fyne.NewSize(ladoMarcar(), r.alto))
	}
	ui.ColocarTexto(r.numeros[fila], tema.TextoXS, r.g.xNumero(), y+(r.alto-tema.TextoXS.Linea)/2)
	x := r.ancho0 - margenFila0
	for _, botones := range [][]*ui.Boton{r.comentar, r.abrir} { // de derecha a izquierda
		if fila < len(botones) {
			x -= r.ladoBoton
			botones[fila].Move(fyne.NewPos(x, y+(r.alto-r.ladoBoton)/2))
			botones[fila].Resize(fyne.NewSquareSize(r.ladoBoton))
			x -= tema.Espacio(1)
		}
	}
}

func (r *rejillaRenderer) Layout(t fyne.Size) {
	r.poner()
	g := r.g
	r.estirado = 0
	// Con alguna columna ajustada, las demás tampoco se estiran: la que se acaba de estrechar
	// volvería a crecer.
	if sobra := t.Width - r.MinSize().Width; sobra > 0 && len(r.anchos) > 0 && !r.ajustada() {
		r.estirado = sobra / float32(len(r.anchos))
	}
	interior := max(t.Width-2*tema.Borde, 0)
	cab := g.altoCab()
	r.marco.Redimensionar(t)
	r.resalte.Resize(t)
	r.resalte.Hidden = !g.resaltada
	r.colocarCabeza(cab)
	yTexto := (r.alto - tema.TextoSM.Linea) / 2
	r.colocarFondos(interior, cab)
	for fila := range g.Registros {
		y := g.yDe(fila)
		r.fondos[fila].Move(fyne.NewPos(tema.Borde, y))
		r.fondos[fila].Resize(fyne.NewSize(interior, r.alto))
		r.lineas[fila].Move(fyne.NewPos(tema.Borde, y))
		r.lineas[fila].Resize(fyne.NewSize(interior, tema.Borde))
		r.colocarPrimera(fila, y)
		for col, c := range g.Campos {
			x, ancho := r.columna(col)
			cd := celda{fila, col}
			// La etiqueta de quien está en la celda va al final y le quita sitio al valor.
			var ocupa float32
			if m, ok := r.otros[cd]; ok {
				ocupa = m.colocar(x, y, ancho, r.alto)
			}
			if o, ok := r.casillas[cd]; ok {
				o.Move(fyne.NewPos(x+margenCelda, y+(r.alto-ladoCasilla)/2))
				o.Resize(fyne.NewSquareSize(ladoCasilla))
				continue
			}
			if chips, ok := r.chips[cd]; ok {
				r.colocarChips(chips, r.masChips[cd], x+margenCelda, x+ancho-margenCelda-ocupa, y)
				continue
			}
			txt := r.textos[fila][col]
			if txt == nil {
				continue
			}
			disponible := max(ancho-2*margenCelda-ocupa, 0)
			medido := ui.Truncar(txt, g.textoCelda(g.Registros[fila], c), tema.TextoSM, ui.Normal, disponible)
			xt := x + margenCelda
			if alineaALaDerecha(c) {
				xt = x + ancho - margenCelda - ocupa - medido
			}
			ui.ColocarTexto(txt, tema.TextoSM, xt, y+yTexto)
		}
	}
	pos, tam := r.cajaDe(g.foco)
	r.ancla.Move(pos)
	r.ancla.Resize(tam)
	r.anillo.Move(pos)
	r.anillo.Resize(tam)
	if g.enfocada && !g.editando && len(g.Registros) > 0 && len(g.Campos) > 0 {
		r.anillo.Show()
	} else {
		r.anillo.Hide()
	}
	if g.editando && g.editor != nil {
		alto := g.editor.MinSize().Height
		g.editor.Move(fyne.NewPos(pos.X+tema.Espacio(1), pos.Y+(tam.Height-alto)/2))
		g.editor.Resize(fyne.NewSize(max(tam.Width-2*tema.Espacio(1), 0), alto))
	}
	r.fijas.puestas = fyne.Position{} // se acaba de colocar todo sin desplazar
	r.fijar()
}

// colocarCabeza pone el glifo de tipo, el nombre y el menú ▾ de cada campo en la cabecera.
func (r *rejillaRenderer) colocarCabeza(cab float32) {
	g := r.g
	yGlifo := (cab - ladoIconoCabeza) / 2
	// El menú ▾ va detrás del nombre con el mismo `gap-2`, y lo que ocupa se le quita al
	// nombre, que se trunca antes.
	var conMenu float32
	if len(r.menus) == len(g.Campos) && len(r.menus) > 0 {
		conMenu = huecoCabeza + ladoMenuCampo
	}
	for i := range g.Campos {
		x, ancho := r.columna(i)
		xg := x + margenCelda
		// En una columna estrecha manda el nombre: el glifo solo repite el tipo.
		conGlifo := ladoIconoCabeza + huecoCabeza
		if _, ajustado := g.Anchos[g.Campos[i].ID]; ajustado && ancho < anchoConIcono {
			conGlifo = 0
		}
		if conGlifo > 0 {
			r.glifos[i].Show()
		} else {
			r.glifos[i].Hide()
		}
		medido := ui.Truncar(r.titulos[i], g.Campos[i].Name, tema.TextoSM, ui.SemiNegrita, max(ancho-2*margenCelda-conGlifo-conMenu, 0))
		if alineaALaDerecha(g.Campos[i]) {
			// `justify-end`: la cabecera de un número va sobre sus cifras.
			xg = x + ancho - margenCelda - conMenu - medido - conGlifo
		}
		r.glifos[i].Move(fyne.NewPos(xg, yGlifo))
		r.glifos[i].Resize(fyne.NewSquareSize(ladoIconoCabeza))
		xt := xg + conGlifo
		ui.ColocarTexto(r.titulos[i], tema.TextoSM, xt, (cab-tema.TextoSM.Linea)/2)
		if conMenu > 0 {
			// Los 44 del dedo crecen hacia fuera: por la izquierda, sobre el nombre, que abre el
			// mismo menú; por la derecha caben en el relleno de la celda. La cabecera no crece.
			ui.ColocarDiana(r.menus[i], fyne.NewPos(xt+medido+huecoCabeza, (cab-ladoMenuCampo)/2), fyne.NewSquareSize(ladoMenuCampo))
		}
		if i < len(r.tiradores) {
			r.tiradores[i].Move(fyne.NewPos(x+ancho-anchoTirador, 0))
			r.tiradores[i].Resize(fyne.NewSize(anchoTirador, cab))
		}
	}
	r.colocarNuevo(cab)
}

// colocarChips reserva un contador para las opciones que no caben.
func (r *rejillaRenderer) colocarChips(chips []*ui.Insignia, mas *ui.Insignia, x0, x1, y float32) {
	var completo float32
	for i, ch := range chips {
		if i > 0 {
			completo += huecoChips
		}
		completo += ch.MinSize().Width
	}
	if mas != nil {
		mas.Hide()
	}
	x := x0
	vistos := 0
	for i, ch := range chips {
		tam := ch.MinSize()
		cabe := x1 - x
		if completo > x1-x0 && i < len(chips)-1 {
			cabe -= huecoChips + ui.MedidaInsignia("+"+strconv.Itoa(len(chips)-i-1)).Width
		}
		// La primera etiqueta puede truncarse; las siguientes se cuentan si no caben.
		if cabe <= 0 || (tam.Width > cabe && (i > 0 || cabe < 2*ui.MargenInsignia+tema.TextoXS.Tam)) {
			for _, restante := range chips[i:] {
				restante.Hide()
			}
			break
		}
		ch.Show()
		ancho := min(tam.Width, cabe)
		ch.Move(fyne.NewPos(x, y+(r.alto-tam.Height)/2))
		ch.Resize(fyne.NewSize(ancho, tam.Height))
		x += ancho + huecoChips
		vistos++
	}
	if mas != nil && vistos < len(chips) {
		mas.Texto = "+" + strconv.Itoa(len(chips)-vistos)
		tam := mas.MinSize()
		mas.Move(fyne.NewPos(x, y+(r.alto-tam.Height)/2))
		mas.Resize(fyne.NewSize(min(tam.Width, max(x1-x, 0)), tam.Height))
		mas.Refresh()
		mas.Show()
	}
}

func (r *rejillaRenderer) Refresh() {
	var editor *ui.Entrada
	if r.g.editando {
		editor = r.g.editor
	}
	if r.conEditor != editor || r.caducada() {
		r.armar()
	} else {
		for fila := range r.g.Registros {
			r.pintarFila(fila)
		}
	}
	r.Layout(r.g.Size())
	canvas.Refresh(r.g)
}

// tintaDe es el color del texto de una celda: una URL, un correo o un teléfono con el
// del enlace (`text-primary`) y una valoración con el de aviso, como en la web.
func tintaDe(c api.BasesField, tinta color.NRGBA, v tema.Variante) color.NRGBA {
	switch c.Kind {
	case api.BasesKindURL, api.BasesKindEmail, api.BasesKindPhone:
		return tema.Color("primary", v)
	case api.BasesKindRating:
		return tema.Color("warning-text", v)
	}
	return tinta
}

// marcaPresente es lo que lleva una celda en la que está otra persona (Rejilla.tsx): el
// recuadro `ring-2 ring-primary ring-inset` y, al final, la etiqueta con su nombre
// (`bg-selected text-primary-text text-xs rounded px-1 max-w-32 truncate`).
type marcaPresente struct {
	recuadro, fondo *canvas.Rectangle
	texto           *canvas.Text
	completo        string
}

// Las medidas de la etiqueta: `px-1`, `max-w-32` y el `ml-2` que la separa del valor.
var (
	margenPresente = tema.Espacio(1)
	maxPresente    = tema.Espacio(32)
	huecoPresente  = tema.Espacio(2)
)

func nuevaMarcaPresente(nombres string, v tema.Variante) *marcaPresente {
	m := &marcaPresente{completo: nombres}
	m.recuadro = canvas.NewRectangle(color.Transparent)
	m.recuadro.StrokeWidth, m.recuadro.StrokeColor = tema.AnilloFoco, tema.Color("primary", v)
	m.fondo = canvas.NewRectangle(tema.Color("selected", v))
	m.fondo.CornerRadius = tema.RadioSM
	m.texto = ui.Texto(nombres, tema.TextoXS, ui.Normal, tema.Color("primary-text", v))
	return m
}

// colocar pone la marca en la celda que empieza en `x`, `y` y devuelve lo que ocupa la
// etiqueta con su hueco: lo que el valor tiene que dejar libre.
func (m *marcaPresente) colocar(x, y, ancho, alto float32) float32 {
	m.recuadro.Move(fyne.NewPos(x, y))
	m.recuadro.Resize(fyne.NewSize(ancho, alto))
	cabe := min(maxPresente, max(ancho-2*margenCelda-huecoPresente, 0)) - 2*margenPresente
	medido := ui.Truncar(m.texto, m.completo, tema.TextoXS, ui.Normal, max(cabe, 0))
	w, h := medido+2*margenPresente, tema.TextoXS.Linea
	x0 := x + ancho - margenCelda - w
	m.fondo.Move(fyne.NewPos(x0, y+(alto-h)/2))
	m.fondo.Resize(fyne.NewSize(w, h))
	ui.ColocarTexto(m.texto, tema.TextoXS, x0+margenPresente, y+(alto-h)/2)
	return w + huecoPresente
}

// ladoMarcar es lo que ocupa la casilla de una fila: 44 donde se pulsa con el dedo.
func ladoMarcar() float32 { return ui.SueloTactil(ui.LadoEleccion) }

// xMarcar es dónde empieza esa diana: en el relleno de la fila o, con el dedo, en el canto,
// para que el cuadradito no se vaya hacia dentro.
func xMarcar() float32 { return max(margenFila0-(ladoMarcar()-ui.LadoEleccion)/2, 0) }

// xNumero es dónde empieza el número de una fila: a `gap-1` del CUADRADITO y no de su diana.
// En la web los dos son una etiqueta de 44 en total; sumar la diana, el hueco y el número se
// llevaba un tercio del ancho de un teléfono en la primera columna.
func (g *rejilla) xNumero() float32 {
	if g.AlMarcar == nil {
		return margenFila0
	}
	return xMarcar() + (ladoMarcar()+ui.LadoEleccion)/2 + tema.Espacio(1)
}

// ajustada dice si alguna columna de las que se ven tiene el ancho puesto a mano.
func (r *rejillaRenderer) ajustada() bool {
	for _, c := range r.g.Campos {
		if _, hay := r.g.Anchos[c.ID]; hay {
			return true
		}
	}
	return false
}

// colocarRango pone el fondo de las celdas marcadas y las casillas de las filas marcadas:
// los dos cambian sin que cambien los datos, así que no hace falta volver a armar.
func (r *rejillaRenderer) colocarRango() {
	g := r.g
	marcado := g.rango()
	if len(g.Registros) == 0 || len(g.Campos) == 0 || marcado.celdas() < 2 {
		r.rango.Hide()
	} else {
		a, _ := r.cajaDe(marcado.desde)
		b, tam := r.cajaDe(marcado.hasta)
		r.rango.Move(a)
		r.rango.Resize(fyne.NewSize(b.X+tam.Width-a.X, b.Y+tam.Height-a.Y))
		r.rango.Show()
	}
	if r.marcarTodas == nil {
		return
	}
	n := 0
	for fila, reg := range g.Registros {
		if x := r.marcar[fila]; x.Marcada != g.Marcadas[reg.ID] {
			x.Marcada = g.Marcadas[reg.ID]
			x.Refresh()
		}
		if g.Marcadas[reg.ID] {
			n++
		}
	}
	r.marcarTodas.Marcada, r.marcarTodas.Parcial = n == len(g.Registros), n > 0 && n < len(g.Registros)
	r.marcarTodas.Refresh()
}

// tirar cambia el ancho de una columna mientras se arrastra su borde: se recoloca con lo que
// ya hay armado, y se guarda al soltar.
func (r *rejillaRenderer) tirar(col int, dx float32) {
	g := r.g
	id := g.Campos[col].ID
	_, ancho := r.columna(col)
	px := acotarAncho(float64(ancho + dx))
	g.Anchos = conEntrada(g.Anchos, id, px, true)
	r.anchos[col] = float32(px)
	r.Layout(g.Size())
	canvas.Refresh(g)
}

// cabezaDeGrupo es la fila que abre un grupo: su botón de plegar, la opción con su color y
// cuántas filas tiene.
type cabezaDeGrupo struct {
	fondo, linea *canvas.Rectangle
	boton        *ui.BotonIcono
	insignia     *ui.Insignia
	cuenta       *canvas.Text
}

func nuevaCabezaDeGrupo(g *rejilla, x grupoDeFilas, v tema.Variante) *cabezaDeGrupo {
	icono, clave := iconos.ChevronAbajo, "board.fold"
	if x.plegado {
		icono, clave = iconos.ChevronDerecha, "board.unfold"
	}
	c := &cabezaDeGrupo{
		fondo: canvas.NewRectangle(tema.Color("surface", v)), linea: canvas.NewRectangle(tema.Color("border", v)),
		boton:    ui.NuevoBotonIcono(icono, g.t(clave, i18n.Vars{"name": x.rotulo}), func() { g.AlPlegar(x.valor) }),
		insignia: ui.NuevaInsignia(x.rotulo, x.tono),
		cuenta:   ui.Texto(strconv.Itoa(x.n), tema.TextoXS, ui.Medio, tema.Color("text-muted", v)),
	}
	c.boton.Lado, c.boton.TamIcono = ui.SueloTactil(ui.LadoIconoSM), 14
	return c
}

func (c *cabezaDeGrupo) colocar(y, ancho float32) {
	alto := altoGrupo()
	c.fondo.Move(fyne.NewPos(tema.Borde, y))
	c.fondo.Resize(fyne.NewSize(ancho, alto))
	c.linea.Move(fyne.NewPos(tema.Borde, y))
	c.linea.Resize(fyne.NewSize(ancho, tema.Borde))
	x := margenFila0
	c.boton.Move(fyne.NewPos(x, y+(alto-c.boton.Lado)/2))
	c.boton.Resize(fyne.NewSquareSize(c.boton.Lado))
	x += c.boton.Lado + huecoCabeza
	tam := c.insignia.MinSize()
	c.insignia.Move(fyne.NewPos(x, y+(alto-tam.Height)/2))
	c.insignia.Resize(tam)
	ui.ColocarTexto(c.cuenta, tema.TextoXS, x+tam.Width+huecoCabeza, y+(alto-tema.TextoXS.Linea)/2)
}

const (
	// anchoTirador es el `w-1.5` del borde que se arrastra.
	anchoTirador float32 = 6
	// anchoConIcono: por debajo, una columna ajustada no lleva el glifo de su tipo.
	anchoConIcono float32 = 128
)

// tiradorAncho es el borde de una cabecera: con el ratón se arrastra para ensanchar o
// estrechar la columna. Es un widget aparte para que la rejilla no sea arrastrable entera.
type tiradorAncho struct {
	widget.BaseWidget
	alMover  func(dx float32)
	alSoltar func()
	// alDoble es el doble clic: la columna vuelve a su ancho de siempre.
	alDoble func()
	fondo   *canvas.Rectangle
}

var (
	_ fyne.Draggable      = (*tiradorAncho)(nil)
	_ fyne.DoubleTappable = (*tiradorAncho)(nil)
	_ desktop.Cursorable  = (*tiradorAncho)(nil)
	_ desktop.Hoverable   = (*tiradorAncho)(nil)
)

func nuevoTirador(alMover func(float32), alSoltar func()) *tiradorAncho {
	t := &tiradorAncho{alMover: alMover, alSoltar: alSoltar, fondo: canvas.NewRectangle(color.Transparent)}
	t.ExtendBaseWidget(t)
	return t
}

func (t *tiradorAncho) Dragged(e *fyne.DragEvent) { t.alMover(e.Dragged.DX) }
func (t *tiradorAncho) DragEnd()                  { t.alSoltar() }

func (t *tiradorAncho) DoubleTapped(*fyne.PointEvent) { t.alDoble() }

// Cursor dice que ese borde se arrastra de lado.
func (t *tiradorAncho) Cursor() desktop.Cursor { return desktop.HResizeCursor }

// MouseIn y MouseOut son el `hover:bg-primary` del borde.
func (t *tiradorAncho) MouseIn(*desktop.MouseEvent) {
	t.fondo.FillColor = tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	t.fondo.Refresh()
}
func (t *tiradorAncho) MouseMoved(*desktop.MouseEvent) {}
func (t *tiradorAncho) MouseOut() {
	t.fondo.FillColor = color.Transparent
	t.fondo.Refresh()
}

func (t *tiradorAncho) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(t.fondo) }
