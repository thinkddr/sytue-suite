// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// libroDeFunciones lleva todo lo que pintan las veinte: giro, sangría y letra reducida, bordes
// con trazo y color, casillas, una celda con mensaje de entrada, una lista que sale de otra
// hoja, reglas de media y de fechas, un gráfico con su tendencia y una hoja oculta.
const libroDeFunciones = `{"active":0,"sheets":[{"name":"Obras","cells":{` +
	`"A1":"<b>Partida</b>","B1":"<b>Importe previsto</b>","C1":"<b>Importe final</b>","D1":"<b>Hecha</b>","E1":"<b>Estado</b>","F1":"<b>Entrega</b>","G1":"<b>Diferencia</b>",` +
	`"A2":"Pintura","B2":"1200","C2":"1350","D2":"TRUE","E2":"Terminada","F2":"2026-12-22","G2":"=C2-B2",` +
	`"A3":"Mobiliario","B3":"4800","C3":"4650","D3":"FALSE","E3":"En curso","F3":"2027-01-15","G3":"=C3-B3",` +
	`"A4":"Electricidad","B4":"2300","C4":"2300","D4":"TRUE","E4":"Terminada","F4":"2026-11-30","G4":"=C4-B4",` +
	`"A5":"Un nombre de partida larguísimo","B5":"900","C5":"1100","D5":"FALSE","F5":"","G5":"=C5-B5",` +
	`"A6":"<b>Total</b>","B6":"=SUM(B2:B5)","C6":"=SUM(C2:C5)","G6":"=SUM(G2:G5)","A8":"Bueno","B8":"Malo","C8":"Neutral","D8":"Nota","E8":"=1/0"},` +
	`"styles":{"B1":{"rot":45},"C1":{"rot":45},"A3":{"indent":2},"A5":{"shrink":true},"D8":{"rot":90},` +
	`"A6":{"border":{"t":true,"b":true,"bs":"double"}},"B6":{"border":{"t":true,"b":true,"bs":"double"}},"C6":{"border":{"t":true,"b":true,"bs":"double"}},` +
	`"E2":{"border":{"t":true,"r":true,"b":true,"l":true,"ts":"dashed","rs":"dashed","bs":"dashed","ls":"dashed","tc":"#DC2626","rc":"#DC2626","bc":"#DC2626","lc":"#DC2626"}},` +
	`"A8":{"fill":"#C6EFCE","color":"#006100"},"B8":{"fill":"#FFC7CE","color":"#9C0006"},"C8":{"fill":"#FFEB9C","color":"#7F6000"}},` +
	`"rowHeights":{"0":84,"7":48},` +
	`"validations":[{"range":"D2:D5","type":"checkbox","strict":true},{"range":"E2:E5","values":["Terminada","En curso"],"formula":"=Listas!$A$1:$A$3","strict":true,"promptTitle":"Estado de la partida","prompt":"Elige uno de la lista. Si no está, pídelo a quien lleve la obra."}],` +
	`"condFormats":[{"range":"B2:B5","kind":"above","fill":"#FEF08A"},{"range":"F2:F5","kind":"date","value":"today","fill":"#BBF7D0"}],` +
	`"charts":[{"id":"g1","type":"line","range":"A1:B5","trend":"linear","x":620,"y":250,"w":420,"h":240}]},` +
	`{"name":"Listas","cells":{"A1":"Terminada","A2":"En curso","A3":"Sin empezar","B1":"Partida"}},` +
	`{"name":"Notas","hidden":true,"cells":{"A1":"Partida"}}]}`

// camara monta Calcus con los rótulos de verdad y sabe pulsar sus mandos por su nombre, como la
// de Docus.
type camara struct {
	t        *testing.T
	a        *App
	w        fyne.Window
	dir, fin string
}

func (c *camara) foto(nombre string) {
	c.t.Helper()
	fyne.DoAndWait(func() {})
	f, err := os.Create(filepath.Join(c.dir, nombre+c.fin)) //nolint:gosec // la ruta la pone quien lanza el test
	if err != nil {
		c.t.Fatal(err)
	}
	if err := png.Encode(f, c.w.Canvas().Capture()); err != nil {
		c.t.Fatal(err)
	}
	_ = f.Close()
}

// visibles recorre la ventana y lo que tenga encima, sin lo escondido.
func (c *camara) visibles() []fyne.CanvasObject {
	var out []fyne.CanvasObject
	var andar func(fyne.CanvasObject)
	andar = func(o fyne.CanvasObject) {
		if o == nil || !o.Visible() {
			return
		}
		out = append(out, o)
		switch x := o.(type) {
		case *fyne.Container:
			for _, h := range x.Objects {
				andar(h)
			}
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				andar(h)
			}
		}
	}
	for _, o := range append(c.w.Canvas().Overlays().List(), c.w.Canvas().Content()) { // lo de encima, primero
		andar(o)
	}
	return out
}

func (c *camara) pulsar(clave string) {
	c.t.Helper()
	rotulo := c.a.abierto.ctx.Traducir(clave)
	for _, o := range c.visibles() {
		l, ok := o.(interface{ AccessibilityLabel() string })
		b, toca := o.(fyne.Tappable)
		if ok && toca && l.AccessibilityLabel() == rotulo {
			b.Tapped(&fyne.PointEvent{})
			fyne.DoAndWait(func() {})
			return
		}
	}
	c.t.Fatalf("no hay ningún mando «%s» a la vista", rotulo)
}

// rodar baja n veces el panel que se desplaza: el más hondo de los que tienen por dónde.
func (c *camara) rodar() {
	c.t.Helper()
	for _, o := range c.visibles() {
		if s, ok := o.(*container.Scroll); ok && s.Content.MinSize().Height > s.Size().Height+1 && s.Size().Height > 100 {
			s.ScrollToBottom()
			return
		}
	}
	c.t.Log("no hay nada que rodar")
}

// rodarHasta deja abajo del todo el mando de ese rótulo.
func (c *camara) rodarHasta(clave string) {
	c.t.Helper()
	rotulo := c.a.abierto.ctx.Traducir(clave)
	var panel *container.Scroll
	for _, o := range c.visibles() {
		if s, ok := o.(*container.Scroll); ok && s.Content.MinSize().Height > s.Size().Height+1 && s.Size().Height > 100 && panel == nil {
			panel = s
		}
		if l, ok := o.(interface{ AccessibilityLabel() string }); ok && panel != nil && l.AccessibilityLabel() == rotulo {
			d := fyne.CurrentApp().Driver()
			y := d.AbsolutePositionForObject(o).Y + o.Size().Height - d.AbsolutePositionForObject(panel).Y
			panel.ScrollToOffset(fyne.NewPos(0, y-panel.Size().Height))
			return
		}
	}
}

func (c *camara) cinta(i int) {
	c.t.Helper()
	for _, o := range c.visibles() {
		if x, ok := o.(*editor.Cinta); ok {
			x.Elegir(i)
			return
		}
	}
	c.t.Fatal("no hay cinta")
}

func (c *camara) segmento(i int) {
	c.t.Helper()
	for _, o := range c.visibles() {
		if x, ok := o.(*ui.Segmentado); ok {
			x.Elegir(i)
			x.AlElegir(i)
			return
		}
	}
	c.t.Fatal("no hay pestañas")
}

// elegirEn pone el valor en el selector de ese rótulo.
func (c *camara) elegirEn(clave, valor string) {
	c.t.Helper()
	rotulo := c.a.abierto.ctx.Traducir(clave)
	for _, o := range c.visibles() {
		if x, ok := o.(*editor.SelectorCinta); ok && x.Rotulo == rotulo {
			x.AlElegir(valor)
			fyne.DoAndWait(func() {})
			return
		}
	}
	c.t.Fatalf("no está el selector «%s»", rotulo)
}

func (c *camara) cerrar() {
	for {
		o := c.w.Canvas().Overlays().Top()
		if o == nil {
			return
		}
		if d, ok := o.(interface{ Descartar() }); ok {
			d.Descartar()
		}
		fyne.DoAndWait(func() {})
		if c.w.Canvas().Overlays().Top() == o {
			c.w.Canvas().Overlays().Remove(o)
		}
	}
}

func (c *camara) dock() *editor.DockMovil {
	c.t.Helper()
	for _, o := range c.visibles() {
		if x, ok := o.(*editor.DockMovil); ok {
			return x
		}
	}
	c.t.Fatal("no hay dock")
	return nil
}

func (c *camara) ir(ref string) {
	c.t.Helper()
	if !c.a.abierto.lz.IrA(ref) {
		c.t.Fatalf("no se puede ir a %s", ref)
	}
	c.a.abierto.ctx.Refrescar()
}

// TestCapturasDeLasVeinte deja en SYTUE_CAPTURAS lo nuevo de la rejilla, la cinta, los cuadros
// y las hojas del teléfono, en claro y en oscuro. Sin la variable no hace nada: es la cámara.
func TestCapturasDeLasVeinte(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // la ruta la pone quien lanza el test
		t.Fatal(err)
	}
	personal := editor.Personal
	defer func() { editor.Personal = personal; tema.Elegir("") }()
	tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
	if err != nil {
		t.Fatal(err)
	}
	for _, variante := range []string{"claro", "oscuro"} {
		for _, telefono := range []bool{false, true} {
			volver := ui.TactilDePrueba(telefono)
			tema.Elegir(variante)
			editor.Personal = almacenDePrueba{}
			previa := appDePrueba(t, &servicioHojas{rol: "editor", lamport: 1, hoja: libroDeFunciones})
			a := NuevaApp(tr.T, "es", previa.Svc)
			a.lanzar = previa.lanzar
			a.portada.Lanzar = a.lanzar
			c := &camara{t: t, a: a, w: test.NewTempWindow(t, a.Objeto()), dir: dir, fin: "-escritorio-" + variante + ".png"}
			c.w.SetPadded(false)
			c.w.Resize(fyne.NewSize(1280, 800))
			if telefono {
				c.fin = "-telefono-" + variante + ".png"
				c.w.Resize(fyne.NewSize(390, 788))
			}
			fyne.CurrentApp().Settings().SetTheme(fyne.CurrentApp().Settings().Theme())
			a.AbrirID("h1", "")
			if a.abierto.ctx.SoloLectura {
				t.Fatal("el libro de las veinte se abre en solo lectura")
			}
			if telefono {
				c.enElTelefono()
			} else {
				c.enElEscritorio()
			}
			volver()
		}
	}
}

// almacenDePrueba es el de la persona, en memoria.
type almacenDePrueba map[string]string

func (a almacenDePrueba) Leer(k string) string { return a[k] }
func (a almacenDePrueba) Poner(k, v string)    { a[k] = v }
func (a almacenDePrueba) Persona() string      { return "p1" }

func (c *camara) enElEscritorio() {
	lz, ctx := c.a.abierto.lz, c.a.abierto.ctx
	c.ir("B2")
	c.foto("inicio")
	c.pulsar("sheet.cellStyles")
	c.foto("estilos-celda")
	c.cerrar()
	c.pulsar("sheet.bordersAndFit")
	c.foto("celda-bordes")
	c.rodar()
	c.foto("celda-bordes-abajo")
	c.cerrar()
	c.pulsar("cf.title")
	c.elegirEn("sheet.ruleType", "date")
	c.foto("condicional-fecha")
	c.cerrar()
	c.pulsar("format.painter")
	lz.Rejilla.Seleccionar(3, 4, false)
	c.foto("brocha")
	lz.Rejilla.soltarAMedias()
	fyne.CurrentApp().Clipboard().SetContent("1\t2\n3\t4")
	c.pulsar("sheet.pasteSpecial")
	c.foto("pegado-especial")
	c.cerrar()
	c.ir("E3")
	c.foto("mensaje-entrada")
	c.cinta(1)
	c.foto("datos")
	c.ir("B2:C5")
	c.pulsar("sheet.quick")
	c.foto("analisis-rapido")
	c.cerrar()
	c.ir("A1:G5")
	c.pulsar("sheet.sortMulti")
	c.foto("ordenar-varias")
	c.cerrar()
	c.ir("B2:B5")
	c.pulsar("sheet.series")
	c.foto("serie")
	c.cerrar()
	c.ir("C3")
	c.pulsar("sheet.colStats")
	c.foto("estadisticas")
	c.cerrar()
	c.pulsar("sheet.consolidate")
	c.foto("consolidar")
	c.cerrar()
	c.ir("E3")
	c.pulsar("data.validation")
	c.foto("validacion-lista")
	c.rodar()
	c.foto("validacion-lista-abajo")
	c.cerrar()
	c.pulsar("data.hideShow")
	c.foto("ocultar")
	c.cerrar()
	c.cinta(2)
	c.ir("G6")
	c.pulsar("sheet.trace.precedents")
	c.foto("rastreo-precedentes")
	c.ir("B2")
	c.pulsar("sheet.trace.dependents")
	c.foto("rastreo-dependientes")
	c.pulsar("sheet.trace.clear")
	c.ir("G6")
	c.pulsar("sheet.evaluate")
	c.foto("evaluar-formula")
	c.cerrar()
	c.pulsar("sheet.goToSpecial")
	c.foto("ir-a-especial")
	c.cerrar()
	ctx.Mandar(CmdIrAEspecial, "formula")
	c.foto("recorrido")
	lz.recorrer(nil)
	c.cinta(4)
	c.ir("C3")
	c.pulsar("sheet.crosshair")
	c.foto("vista-cruz")
	c.pulsar("sheet.crosshair")
	c.pulsar("sheet.showFormulas")
	c.foto("vista-formulas")
	c.pulsar("sheet.showFormulas")
	c.pulsar("sheet.gridlines")
	c.pulsar("sheet.headings")
	c.foto("vista-sin-cuadricula")
	c.pulsar("sheet.gridlines")
	c.pulsar("sheet.headings")
	c.pulsar("sheet.print.setup")
	c.foto("configurar-impresion")
	c.cerrar()
	lz.Mandar(CmdImpresion, `{"area":"A1:G6","rows":"1:1","landscape":true,"fitH":2,"margins":[12,8,12,8]}`)
	c.pulsar("sheet.print.setup")
	c.foto("configurar-impresion-a-medida")
	c.cerrar()
	lz.Mandar(CmdEncabezadoYPie, `{"header":["&BPérez && Hijos","","&D"],"footer":["","Página &P de &N",""],"first":{"header":["","&B&14Presupuesto",""]}}`)
	c.pulsar("sheet.hf.title")
	c.foto("encabezado-y-pie")
	c.cerrar()
	lz.Libro.Deshacer()
	lz.Libro.Deshacer()
	lz.Pestanas.AbrirMenuHoja(0)
	c.foto("menu-pestana")
	c.cerrar()
	c.pulsarPestana("sheet.show")
	c.foto("mostrar-hoja")
	c.cerrar()
	lz.Rejilla.abrirMenu(menuCeldas)
	c.foto("menu-celda")
	c.cerrar()
	ctx.AbrirPanel(editor.PanelBuscar)
	c.pulsar("find.wholeBook")
	lz.busqueda.Buscar("partida", false, false)
	lz.busqueda.IrACoincidencia(2)
	c.buscar("partida")
	c.foto("buscar-libro")
	c.cinta(2)
	c.pulsar("blocks.shapes")
	c.foto("formas")
	c.cerrar()
	lz.ponerFigura(nuevaForma("cloud", 300, 90))
	ctx.Refrescar()
	c.foto("forma-elegida")
}

// pulsarPestana manda por el menú de la pestaña activa.
func (c *camara) pulsarPestana(clave string) {
	c.t.Helper()
	lz := c.a.abierto.lz
	lz.Pestanas.AbrirMenuHoja(lz.Libro.Activa())
	elementoMenu(c.t, lz.Pestanas.MenuHoja(), c.a.abierto.ctx.Traducir(clave)).Tapped(nil)
	fyne.DoAndWait(func() {})
}

func (c *camara) buscar(q string) {
	c.t.Helper()
	for _, o := range c.visibles() {
		if e, ok := o.(*ui.Entrada); ok && e.AccessibilityLabel() == c.a.abierto.ctx.Traducir("find.placeholder") {
			e.PonerTexto(q)
			c.pulsar("find.matchCase") // el contador se rehace al cambiar una opción
			c.pulsar("find.matchCase")
			return
		}
	}
	c.t.Fatal("no está el buscador")
}

func (c *camara) enElTelefono() {
	lz, ctx := c.a.abierto.lz, c.a.abierto.ctx
	c.ir("B2")
	c.foto("rejilla")
	c.ir("E3")
	c.foto("mensaje-entrada")
	c.dock().AbrirHojaFormato()
	c.foto("hoja-texto")
	c.segmento(1)
	c.foto("hoja-alineacion")
	c.rodar()
	c.foto("hoja-alineacion-abajo")
	c.segmento(2)
	c.foto("hoja-celda")
	c.rodarHasta("sheet.pasteSpecial")
	c.foto("hoja-celda-estilos")
	c.rodar()
	c.foto("hoja-celda-abajo")
	c.cerrar()
	c.dock().AbrirHojaMas()
	c.foto("hoja-mas")
	c.rodar()
	c.foto("hoja-mas-abajo")
	c.cerrar()
	for _, x := range []struct {
		cmd    editor.Comando
		nombre string
	}{
		{CmdPegadoEspecial, "pegado-especial"},
		{CmdOrdenVarias, "ordenar-varias"},
		{CmdSerie, "serie"},
		{CmdEstadisticas, "estadisticas"},
		{CmdIrAEspecial, "ir-a-especial"},
		{CmdMostrarHoja, "mostrar-hoja"},
		{CmdImpresion, "configurar-impresion"},
		{CmdEncabezadoYPie, "encabezado-y-pie"},
		{CmdConsolidar, "consolidar"},
		{CmdPrevision, "prevision"},
		{CmdFiltroAvanzado, "filtro-avanzado"},
		{CmdNombresDeSeleccion, "nombres-desde-seleccion"},
	} {
		c.ir("B2")
		if x.cmd == CmdOrdenVarias {
			c.ir("A1:G5")
		}
		lz.Mandar(x.cmd, "")
		c.foto(x.nombre)
		c.cerrar()
	}
	c.ir("Obras!G6")
	lz.Mandar(CmdEvaluarFormula, "")
	c.foto("evaluar-formula")
	c.cerrar()
	c.ir("Obras!A1")
	ctx.Mandar(CmdIrAEspecial, "formula")
	c.foto("recorrido")
	lz.recorrer(nil)
	c.ir("G6")
	lz.Mandar(CmdInspeccion, "")
	lz.vigilarSeleccion()
	c.foto("inspeccion")
	lz.Mandar(CmdInspeccion, "")
	lz.Mandar(CmdPrecedentes, "")
	c.foto("rastreo")
	ctx.AbrirPanel(editor.PanelBuscar)
	c.pulsar("find.wholeBook")
	c.buscar("partida")
	c.foto("buscar-libro")
}
