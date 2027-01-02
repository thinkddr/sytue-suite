// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"image/color"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// Los controles de las herramientas de la hoja en la cinta y en las hojas del teléfono:
// portapapeles, estilos de celda, bordes por lado, giro y sangría, auditoría de fórmulas y
// lo que se ve de la hoja (`InicioSheets.tsx`, `Datos.tsx`, `Vista.tsx` y
// `HerramientasDeHoja.tsx`).

// botonMandar es un botón que manda su comando; en solo lectura se apaga.
func botonMandar(c *editor.Contexto, i iconos.Ed, clave string, cmd editor.Comando) *editor.BotonCinta {
	b := editor.NuevoBotonCinta(i, c.Traducir(clave), func() { c.Mandar(cmd, "") })
	b.Inerte = c.SoloLectura
	return b
}

// botonMirar es el de las que solo miran: sigue vivo en solo lectura, así que va derecho al
// lienzo y no por el cortafuegos del cromo.
func (lz *Lienzo) botonMirar(c *editor.Contexto, i iconos.Ed, clave string, cmd editor.Comando) *editor.BotonCinta {
	return editor.NuevoBotonCinta(i, c.Traducir(clave), func() { lz.mirar(c, cmd) })
}

func (lz *Lienzo) mirar(c *editor.Contexto, cmd editor.Comando) {
	lz.Mandar(cmd, "")
	if c.Refrescar != nil {
		c.Refrescar()
	}
}

func (lz *Lienzo) grupoPortapapeles(c *editor.Contexto) fyne.CanvasObject {
	copiar := lz.botonMirar(c, iconos.EdCopiar, "cmd.copy", CmdCopiar)
	brocha := botonMandar(c, iconos.EdBrocha, "format.painter", editor.CopiarFormato)
	brocha.Activo = lz.Rejilla.brocha != nil
	return editor.NuevoGrupo(c.Traducir("sheet.clipboard"),
		botonMandar(c, iconos.EdPegar, "cmd.paste", CmdPegar),
		botonMandar(c, iconos.EdPegadoEspecial, "sheet.pasteSpecial", CmdPegadoEspecial),
		copiar, brocha)
}

// ---- estilos de celda ----

// rotulosEstilo es ESTILO_ROTULO.
var rotulosEstilo = map[string]string{
	"normal": "style.normal", "good": "sheet.cellStyle.good", "bad": "sheet.cellStyle.bad",
	"neutral": "sheet.cellStyle.neutral", "title": "sheet.cellStyle.title", "total": "sheet.total", "input": "sheet.cellStyle.input",
}

func (lz *Lienzo) botonEstilosCelda(c *editor.Contexto) *editor.BotonCinta {
	var b *editor.BotonCinta
	b = editor.NuevoBotonCinta(iconos.EdEstilosCelda, c.Traducir("sheet.cellStyles"), func() {
		var em *ui.Emergente
		em = abrirEmergente(b, panel{
			ancho: anchoPanelCelda,
			filas: []fyne.CanvasObject{estilosDeCelda(c, func() { em.Cerrar() })},
		}.objeto())
	})
	b.Inerte = c.SoloLectura
	return b
}

// estilosDeCelda es `EstilosDeCelda`: las muestras, a dos columnas.
func estilosDeCelda(c *editor.Contexto, alElegir func()) fyne.CanvasObject {
	muestras := make([]fyne.CanvasObject, len(EstilosCelda))
	for i, e := range EstilosCelda {
		m := &muestraEstilo{estilo: definicionEstilo[e].e, negrita: definicionEstilo[e].negrita, texto: c.Traducir(rotulosEstilo[e])}
		m.Nombre, m.Inerte = m.texto, c.SoloLectura
		m.AlPulsar = func() { alElegir(); c.Mandar(CmdEstiloCelda, e) }
		m.ExtendBaseWidget(m)
		muestras[i] = m
	}
	return container.New(&ui.Rejilla{Hueco: tema.Espacio(1.5), Fijas: 2}, muestras...)
}

// muestraEstilo es la celda tal como queda, sobre papel en los dos temas.
type muestraEstilo struct {
	ui.Pulsable
	estilo  Estilo
	negrita bool
	texto   string
}

// altoMuestraEstilo es su `h-8`.
var altoMuestraEstilo = tema.Espacio(8)

func (m *muestraEstilo) MinSize() fyne.Size {
	m.ExtendBaseWidget(m)
	return fyne.NewSize(tema.Espacio(16), ui.SueloTactil(altoMuestraEstilo))
}

func (m *muestraEstilo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	esc, peso, tinta, fondo := tema.TextoXS, ui.Normal, Tinta, Papel
	if m.estilo.Tam > 0 {
		esc.Tam = float32(m.estilo.Tam) * 4 / 3
	}
	if m.negrita {
		peso = ui.SemiNegrita
	}
	if col, ok := tokens.ParseColor(m.estilo.Tinta); ok {
		tinta = col
	}
	if col, ok := tokens.ParseColor(m.estilo.Relleno); ok {
		fondo = col
	}
	r := &muestraEstiloRenderer{
		m: m, caja: ui.NuevaCaja(fondo, bordeSobrePapel(fondo), 0),
		texto: ui.NuevoParrafoConTinta(m.texto, esc, peso, tinta).Recortado(1), esc: esc, aro: ui.NuevoAro(0, ui.SinHueco, v),
	}
	return r
}

// bordeSobrePapel es la línea de la cuadrícula sobre ese relleno.
func bordeSobrePapel(relleno color.NRGBA) color.NRGBA {
	l := LineaRejillaAlfa
	return tokens.Aplanar(color.NRGBA{R: l.R, G: l.G, B: l.B, A: 255}, float64(l.A)/255, relleno)
}

type muestraEstiloRenderer struct {
	m     *muestraEstilo
	caja  *ui.Caja
	lados []fyne.CanvasObject
	texto *ui.Parrafo
	esc   tema.Escalon
	aro   *ui.Aro
}

func (r *muestraEstiloRenderer) MinSize() fyne.Size { return r.m.MinSize() }
func (r *muestraEstiloRenderer) Destroy()           {}
func (r *muestraEstiloRenderer) Objects() []fyne.CanvasObject {
	objs := append(r.caja.Objetos(), r.lados...)
	return r.aro.Antes(append(objs, r.texto)...)
}

func (r *muestraEstiloRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	r.aro.Colocar(t)
	r.lados = nil
	bo := r.m.estilo.Bordes
	for _, l := range []struct {
		si         bool
		trazo, hex string
		x, y, w, h float32
		horiz      bool
	}{
		{bo.T, bo.TS, bo.TC, 0, 0, t.Width, 0, true},
		{bo.B, bo.BS, bo.BC, 0, t.Height, t.Width, 0, true},
		{bo.L, bo.LS, bo.LC, 0, 0, 0, t.Height, false},
		{bo.R, bo.RS, bo.RC, t.Width, 0, 0, t.Height, false},
	} {
		if !l.si {
			continue
		}
		col, ok := tokens.ParseColor(l.hex)
		if !ok {
			col = Tinta
		}
		g := tema.Borde * map[string]float32{"medium": 2, "thick": 3, "double": 3}[l.trazo]
		g = max(g, tema.Borde)
		// El de abajo y el de la derecha van por dentro.
		if l.horiz {
			l.y, l.h = max(l.y-g, 0), g
		} else {
			l.x, l.w = max(l.x-g, 0), g
		}
		ts := tramosBorde(l.trazo, tema.Borde, l.x, l.y, l.w, l.h, l.horiz)
		if len(ts) == 0 {
			ts = []tramo{{l.x, l.y, l.w, l.h}}
		}
		for _, x := range ts {
			rc := canvas.NewRectangle(col)
			caja(rc, col, x.x, x.y, x.w, x.h)
			r.lados = append(r.lados, rc)
		}
	}
	px := tema.Espacio(1.5) + tema.Borde
	r.texto.Move(fyne.NewPos(px, (t.Height-max(r.esc.Linea, r.esc.Tam))/2))
	r.texto.Resize(fyne.NewSize(t.Width-2*px, r.esc.Linea))
}

func (r *muestraEstiloRenderer) Refresh() {
	r.aro.Pintar(tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.aro.Ver(r.m.Enfocado())
	canvas.Refresh(r.m)
}

// ---- bordes por lado, giro y sangría ----

// ladosBorde son BORDERS y trazosBorde, TRAZOS: los lados que se eligen y con qué línea. Los
// dos últimos van a todo el ancho, que su rótulo no cabe en media fila.
var (
	ladosBorde = []struct{ valor, clave string }{
		{"all", "sheet.border.all"},
		{"outer", "sheet.border.outer"},
		{"inner", "sheet.border.inner"},
		{"none", "sheet.border.none"},
		{"t", "sheet.valign.top"},
		{"b", "sheet.border.bottom"},
		{"l", "image.align.left"},
		{"r", "image.align.right"},
		{"h", "sheet.border.innerH"},
		{"v", "sheet.border.innerV"},
	}
	trazosBorde = []struct{ valor, clave string }{
		{"thin", "border.width.thin"},
		{"medium", "border.width.medium"},
		{"thick", "border.width.thick"},
		{"dashed", "border.style.dashed"},
		{"dotted", "border.style.dotted"},
		{"double", "border.style.double"},
	}
	// girosCelda es GIROS: de 15 en 15, como los presets de Excel y Sheets.
	girosCelda = []int{90, 75, 60, 45, 30, 15, 0, -15, -30, -45, -60, -75, -90}
)

const (
	anchoSelectorTrazo float32 = 238
	anchoSelectorGiro  float32 = 112
)

// bordesDeCelda es `BordesDeCelda`: primero el trazo y el color, y luego qué lados.
func bordesDeCelda(c *editor.Contexto) fyne.CanvasObject {
	colores := append([]string{editor.PaletaContenido[0]}, coloresBarra...)
	o := ordenBorde{}
	trazo := editor.NuevoSelectorCinta(c.Traducir("border.style.label"), anchoSelectorTrazo, opciones(c, trazosBorde), "thin", func(v string) {
		o.Trazo = v
		if v == "thin" {
			o.Trazo = "" // la fina es la de serie: no se guarda
		}
	})
	trazo.Inerte = c.SoloLectura
	muestras := make([]*muestraRegla, len(colores))
	objs := make([]fyne.CanvasObject, len(colores))
	for i, hex := range colores {
		col, _ := editor.Hex(hex)
		muestras[i] = nuevaMuestraRegla(col, c.Traducir("border.color.label")+" "+hex, i == 0, func() {
			o.Color = hex
			if i == 0 {
				o.Color = "" // la tinta del documento es la de un borde sin color
			}
			for j, m := range muestras {
				m.elegida = j == i
				m.Refresh()
			}
		})
		objs[i] = muestras[i]
	}
	lados := make([]fyne.CanvasObject, len(ladosBorde))
	for i, l := range ladosBorde {
		b := botonPop(c.Traducir(l.clave), false, func() {
			o.Lado = l.valor
			texto, _ := json.Marshal(o)
			c.Mandar(CmdBordes, string(texto))
		})
		b.Alto, b.Inerte = ui.SueloTactil(b.Alto), c.SoloLectura
		lados[i] = b
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(1.5)},
		overline(c.Traducir("sheet.borders.heading")), container.New(ui.Fila{}, trazo),
		filaDeMuestras(objs),
		container.New(ui.Columna{Hueco: huecoPanel}, rejillaBotones(2, lados[:len(lados)-2]...), rejillaBotones(1, lados[len(lados)-2:]...)))
}

// giroYSangria es `GiroYSangria`: el giro, la sangría y «Reducir hasta ajustar». alCambiar
// avisa a quien pinta «Ajustar texto», que se excluye con reducir.
func (lz *Lienzo) giroYSangria(c *editor.Contexto, alCambiar func()) fyne.CanvasObject {
	estilo := func(campo string, valor any) {
		b, _ := json.Marshal(map[string]any{campo: valor})
		c.Mandar(CmdEstilo, string(b))
	}
	e := lz.Estado().Estilo
	giros := girosCelda
	if !slices.Contains(giros, e.Giro) {
		giros = append([]int{e.Giro}, giros...) // el que venga de un .xlsx
	}
	ops := make([]editor.Opcion, len(giros))
	for i, g := range giros {
		ops[i] = editor.Opcion{Valor: strconv.Itoa(g), Rotulo: strconv.Itoa(g) + "°"}
	}
	giro := editor.NuevoSelectorCinta(c.Traducir("sheet.rotation"), anchoSelectorGiro, ops, strconv.Itoa(e.Giro), func(s string) {
		if g, _ := strconv.Atoi(s); g != 0 {
			estilo("rot", g)
		} else {
			estilo("rot", nil)
		}
	})
	giro.Inerte = c.SoloLectura
	var menos, mas *editor.BotonCinta
	poner := func(paso int) func() {
		return func() {
			if n := lz.Estado().Estilo.Sangria + paso; n > 0 {
				estilo("indent", n)
			} else {
				estilo("indent", nil)
			}
			n := lz.Estado().Estilo.Sangria
			menos.Inerte, mas.Inerte = c.SoloLectura || n == 0, c.SoloLectura || n >= maxSangria
			menos.Refresh()
			mas.Refresh()
		}
	}
	menos = editor.NuevoBotonCinta(iconos.EdMenosSangria, c.Traducir("indent.decrease"), poner(-1))
	mas = editor.NuevoBotonCinta(iconos.EdMasSangria, c.Traducir("indent.increase"), poner(1))
	menos.Inerte, mas.Inerte = c.SoloLectura || e.Sangria == 0, c.SoloLectura || e.Sangria >= maxSangria
	if ui.EsTactil() {
		menos.LadoMin, mas.LadoMin = editor.LadoBotonMovil, editor.LadoBotonMovil
	}
	reducir := nuevaCasillaXS(c.Traducir("sheet.shrink"), e.Reducir, tema.Espacio(1.5), func(si bool) {
		if si {
			c.Mandar(CmdEstilo, `{"shrink":true,"wrap":null}`)
		} else {
			c.Mandar(CmdEstilo, `{"shrink":null}`)
		}
		alCambiar()
	})
	reducir.Alto = ui.SueloTactil(0)
	if c.SoloLectura {
		reducir.Inerte()
	}
	bloque := func(clave string, o fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.Columna{Hueco: huecoPanel}, overline(c.Traducir(clave)), o)
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(2)},
		container.New(fila{hueco: tema.Espacio(2), elastico: 0},
			bloque("sheet.rotation", container.New(ui.Fila{}, giro)),
			bloque("settings.indent", container.New(ui.Fila{Hueco: tema.Espacio(1)}, menos, mas))),
		reducir)
}

// ajustarTexto es la casilla «Ajustar texto», que se excluye con reducir: con el texto en
// varias líneas no hay ancho que ganar encogiéndolo.
func ajustarTexto(si bool) string {
	if si {
		return `{"wrap":true,"shrink":null}`
	}
	return `{"wrap":null}`
}

// ---- auditoría y lo que se ve ----

func (lz *Lienzo) grupoAuditoria(c *editor.Contexto) fyne.CanvasObject {
	quitar := lz.botonMirar(c, iconos.EdQuitarRastreo, "sheet.trace.clear", CmdQuitarRastreo)
	quitar.Inerte = lz.Rejilla.Rastreo() == nil
	inspeccion := lz.botonMirar(c, iconos.EdEye, "sheet.watch", CmdInspeccion)
	inspeccion.Activo = lz.inspeccion != nil
	return editor.NuevoGrupo(c.Traducir("sheet.audit"),
		lz.botonMirar(c, iconos.EdPrecedentes, "sheet.trace.precedents", CmdPrecedentes),
		lz.botonMirar(c, iconos.EdDependientes, "sheet.trace.dependents", CmdDependientes),
		quitar,
		lz.botonMirar(c, iconos.EdEvaluar, "sheet.evaluate", CmdEvaluarFormula),
		lz.botonMirar(c, iconos.EdPointer, "sheet.goToSpecial", CmdIrAEspecial),
		inspeccion)
}

// vistaDeHoja es algo de la hoja que se enciende y se apaga.
type vistaDeHoja struct {
	icono iconos.Ed
	clave string
	cmd   editor.Comando
	si    bool
}

// vistasDeHoja son las cuatro cosas que se ven o no de la hoja. Las fórmulas y la cruz son de quien
// mira; la cuadrícula y los encabezados, del libro.
func (lz *Lienzo) vistasDeHoja() []vistaDeHoja {
	return []vistaDeHoja{
		{iconos.EdMostrarFormulas, "sheet.showFormulas", CmdMostrarFormulas, lz.Rejilla.personal.Formulas},
		{iconos.EdCruz, "sheet.crosshair", CmdCruz, lz.Rejilla.personal.Cruz},
		{iconos.EdCuadricula, "sheet.gridlines", CmdCuadricula, lz.Libro.ConCuadricula()},
		{iconos.EdEncabezados, "sheet.headings", CmdEncabezadosDeVer, lz.Libro.ConEncabezados()},
	}
}

func deDocumento(cmd editor.Comando) bool {
	return cmd == CmdCuadricula || cmd == CmdEncabezadosDeVer || cmd == CmdSaltoFila || cmd == CmdSaltoColumna
}

// BotonesDeVista es [editor.LienzoDeHoja]: los del grupo «Mostrar» de la pestaña Vista.
func (lz *Lienzo) BotonesDeVista(c *editor.Contexto) []fyne.CanvasObject {
	vistas := lz.vistasDeHoja()
	out := make([]fyne.CanvasObject, 0, len(vistas))
	for _, x := range vistas {
		b := lz.botonMirar(c, x.icono, x.clave, x.cmd)
		if deDocumento(x.cmd) {
			b = botonMandar(c, x.icono, x.clave, x.cmd)
		}
		b.Activo = x.si
		out = append(out, b)
	}
	return out
}

// BotonesDeImpresion es [editor.LienzoDeHoja]: los del grupo «Imprimir» de la pestaña Vista.
func (lz *Lienzo) BotonesDeImpresion(c *editor.Contexto) []fyne.CanvasObject {
	imprimir := editor.NuevoBotonCinta(iconos.EdImprimir, c.Traducir("pdf.menu.print"), c.Imprimir)
	imprimir.Inerte = c.Imprimir == nil
	out := []fyne.CanvasObject{
		botonMandar(c, iconos.EdPagina, "sheet.print.setup", CmdImpresion),
		botonMandar(c, iconos.EdEncabezado, "sheet.hf.title", CmdEncabezadoYPie),
	}
	for _, x := range lz.saltosDeHoja() {
		b := botonMandar(c, x.icono, x.clave, x.cmd)
		b.Activo = x.si
		out = append(out, b)
	}
	quitar := botonMandar(c, iconos.EdQuitarSaltos, "sheet.break.clear", CmdQuitarSaltos)
	quitar.Inerte = quitar.Inerte || !lz.Libro.hayaSaltos()
	ver := lz.botonMirar(c, iconos.EdVerSaltos, "sheet.break.view", CmdVerSaltos)
	ver.Activo = lz.Rejilla.personal.Saltos
	seleccion := lz.botonMirar(c, iconos.EdImprimirRango, "sheet.print.selection", CmdImprimirRango)
	seleccion.Inerte = lz.AlImprimirSeleccion == nil
	return append(out, quitar, ver, imprimir, seleccion)
}

// ---- el teléfono ----

// BloquesMovil es [editor.LienzoDeHoja]: lo de la hoja en «Alineación» (los bordes y el
// giro) y en «Más opciones» (lo que se ve, las hojas ocultas y el rastreo).
func (lz *Lienzo) BloquesMovil(c *editor.Contexto, pestana string, cerrar, refrescar func()) []fyne.CanvasObject {
	if pestana == "alineacion" {
		return []fyne.CanvasObject{bordesDeCelda(c), lz.giroYSangria(c, refrescar)}
	}
	verSaltos := vistaDeHoja{iconos.EdVerSaltos, "sheet.break.view", CmdVerSaltos, lz.Rejilla.personal.Saltos}
	inspeccion := vistaDeHoja{iconos.EdEye, "sheet.watch", CmdInspeccion, lz.inspeccion != nil}
	enciende := append(append(slices.Insert(lz.vistasDeHoja(), 2, inspeccion), verSaltos), lz.saltosDeHoja()...)
	vistas := make([]fyne.CanvasObject, 0, len(enciende))
	for _, x := range enciende {
		b := editor.NuevoBotonFichaMovil(x.icono, c.Traducir(x.clave), x.si, func() {
			if deDocumento(x.cmd) {
				c.Mandar(x.cmd, "")
			} else {
				lz.mirar(c, x.cmd)
			}
			refrescar()
		})
		b.Inerte = c.SoloLectura && deDocumento(x.cmd)
		vistas = append(vistas, b)
	}
	ficha := func(i iconos.Ed, clave string, inerte bool, fn func()) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(i, c.Traducir(clave), false, func() { cerrar(); fn() })
		b.Inerte = inerte
		return b
	}
	l := lz.Libro
	return []fyne.CanvasObject{
		editor.SeccionHojaMovil(c.Traducir("group.show")),
		editor.RejillaMovil(1, vistas...),
		editor.RejillaMovil(1,
			ficha(iconos.EdEyeOff, "sheet.hide", c.SoloLectura || !l.quedaOtraVisible(l.Activa()), func() { c.Mandar(CmdOcultarHoja, "") }),
			ficha(iconos.EdEye, "sheet.show", c.SoloLectura || len(l.HojasOcultas()) == 0, func() { c.Mandar(CmdMostrarHoja, "") }),
			ficha(iconos.EdPagina, "sheet.print.setup", c.SoloLectura, func() { c.Mandar(CmdImpresion, "") }),
			ficha(iconos.EdEncabezado, "sheet.hf.title", c.SoloLectura, func() { c.Mandar(CmdEncabezadoYPie, "") }),
			ficha(iconos.EdQuitarSaltos, "sheet.break.clear", c.SoloLectura || !l.hayaSaltos(), func() { c.Mandar(CmdQuitarSaltos, "") }),
			ficha(iconos.EdImprimir, "pdf.menu.print", c.Imprimir == nil, func() { c.Imprimir() }),
			ficha(iconos.EdImprimirRango, "sheet.print.selection", lz.AlImprimirSeleccion == nil, func() { lz.mirar(c, CmdImprimirRango) })),
		editor.SeccionHojaMovil(c.Traducir("sheet.audit")),
		editor.RejillaMovil(1,
			ficha(iconos.EdPrecedentes, "sheet.trace.precedents", false, func() { lz.mirar(c, CmdPrecedentes) }),
			ficha(iconos.EdDependientes, "sheet.trace.dependents", false, func() { lz.mirar(c, CmdDependientes) }),
			ficha(iconos.EdQuitarRastreo, "sheet.trace.clear", lz.Rejilla.Rastreo() == nil, func() { lz.mirar(c, CmdQuitarRastreo) }),
			ficha(iconos.EdEvaluar, "sheet.evaluate", false, func() { lz.mirar(c, CmdEvaluarFormula) })),
	}
}

// herramientasMovil son las de la pestaña «Celda» del teléfono: los estilos y las que abren
// su cuadro o actúan sobre la selección.
func (lz *Lienzo) herramientasMovil(c *editor.Contexto, cerrar func()) []fyne.CanvasObject {
	ficha := func(i iconos.Ed, clave string, cmd editor.Comando, mira bool) fyne.CanvasObject {
		b := editor.NuevoBotonFichaMovil(i, c.Traducir(clave), false, func() {
			cerrar()
			if mira {
				lz.mirar(c, cmd)
			} else {
				c.Mandar(cmd, "")
			}
		})
		b.Inerte = c.SoloLectura && !mira
		return b
	}
	return []fyne.CanvasObject{
		editor.SeccionHojaMovil(c.Traducir("sheet.cellStyles")), estilosDeCelda(c, cerrar),
		editor.SeccionHojaMovil(c.Traducir("mobile.tools")),
		editor.RejillaMovil(1,
			ficha(iconos.EdPegadoEspecial, "sheet.pasteSpecial", CmdPegadoEspecial, false),
			ficha(iconos.EdBrocha, "format.painter", editor.CopiarFormato, false),
			ficha(iconos.EdAnalisisRapido, "sheet.quick", CmdAnalisisRapido, false),
			ficha(iconos.EdOrdenVarias, "sheet.sortMulti", CmdOrdenVarias, false),
			ficha(iconos.EdSerie, "sheet.series", CmdSerie, false),
			ficha(iconos.EdRellenoRapido, "sheet.flashFill", CmdRellenoRapido, false),
			ficha(iconos.EdConsolidar, "sheet.consolidate", CmdConsolidar, false),
			ficha(iconos.EdFiltroAvanzado, "sheet.advFilter", CmdFiltroAvanzado, false),
			ficha(iconos.EdPrevision, "sheet.forecast", CmdPrevision, false),
			ficha(iconos.EdCasilla, "sheet.checkbox", CmdCasilla, false),
			ficha(iconos.EdEstadisticas, "sheet.colStats", CmdEstadisticas, true),
			ficha(iconos.EdPointer, "sheet.goToSpecial", CmdIrAEspecial, true)),
	}
}
