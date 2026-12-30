// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/catalogos"
	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// docDeFunciones lleva todo lo que pintan las veinte: la caja y el sombreado de un párrafo,
// las versalitas, los estilos de lista, los títulos hasta el sexto, la portada, los índices de
// leyendas, los marcadores y los enlaces internos.
const docDeFunciones = `<p style="font-size:28pt;font-weight:700">Memoria de la reforma</p>` +
	`<p style="font-size:14pt;color:#475569">Segunda planta, otoño de 2026</p>` +
	`<h1 id="alcance">Alcance de las obras</h1>` +
	`<p style="border:1px solid #475569;padding:8px;background-color:#FEF3C7">Este párrafo va <span style="font-variant-caps:small-caps">en su caja</span>, con ` +
	`<span style="text-transform:uppercase">mayúsculas</span> y <span style="letter-spacing:2px">aire entre letras</span>.</p>` +
	`<p style="font-size:24px"><b><span style="text-shadow:2px 2px 3px #94A3B8">Sombra</span> <span style="color:#FFFFFF;-webkit-text-stroke:2px #2563EB">Contorno</span> <span style="text-shadow:0 0 6px #F97316">Resplandor</span></b></p>` +
	`<h2>Salas</h2><ol style="list-style-type:lower-alpha"><li>Sala de reuniones con videollamada</li><li>Doce puestos nuevos</li></ol>` +
	`<ol start="4" style="list-style-type:upper-roman"><li>Cocina</li><li>Terraza</li></ol>` +
	`<h4>Un título de cuarto nivel</h4><p>Ver <a href="#alcance">el alcance</a> o <a href="https://sytue.eu">la web</a>.</p>` +
	`<table><tbody><tr><td>Concepto</td><td>Importe</td></tr><tr><td>Pintura</td><td>1.200</td></tr><tr><td>Mobiliario</td><td>850</td></tr></tbody></table>` +
	`<section data-sytue-seccion="firmas" data-sytue-puede="ana"><h2>Firmas</h2><p>Solo Ana puede cambiar estos dos párrafos, que llevan un filete al margen.</p><p>El resto se edita como siempre.</p></section>` +
	`<h2>Calendario</h2><p>Las obras empiezan el 5 de octubre y terminan antes de Navidad. Cada fase se revisa con el equipo antes de seguir. ` +
	`El reparto de los puestos se decide con la gente que los va a usar, y no antes.</p>` +
	`<h5></h5><p style="color:#CBD5E1">Un texto que casi no se lee.</p><p><img src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7" width="80" height="40"></p>`

// camara monta Docus con los rótulos de verdad y sabe pulsar sus mandos por su nombre.
type camara struct {
	t   *testing.T
	a   *App
	w   fyne.Window
	dir string
	fin string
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

// todos recorre la ventana y lo que tenga encima.
func (c *camara) todos() []fyne.CanvasObject {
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
		case *container.Scroll:
			andar(x.Content)
		case fyne.Widget:
			for _, h := range test.WidgetRenderer(x).Objects() {
				andar(h)
			}
		}
	}
	for _, o := range append([]fyne.CanvasObject{c.w.Canvas().Content()}, c.w.Canvas().Overlays().List()...) {
		andar(o)
	}
	return out
}

func (c *camara) pulsar(clave string) {
	c.t.Helper()
	rotulo := c.a.abierto.ctx.Traducir(clave)
	for _, o := range c.todos() {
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

// rodar lleva abajo la hoja abierta.
func (c *camara) rodar() {
	c.t.Helper()
	for _, o := range c.todos() {
		if s, ok := o.(*container.Scroll); ok && s != c.a.abierto.folio.scroll && s.Content.MinSize().Height > s.Size().Height && s.Size().Width > 300 {
			s.ScrollToBottom()
			return
		}
	}
}

func (c *camara) segmento(i int) {
	c.t.Helper()
	for _, o := range c.todos() {
		if x, ok := o.(*ui.Segmentado); ok {
			x.Elegir(i)
			x.AlElegir(i)
			return
		}
	}
	c.t.Fatal("no hay pestañas")
}

func (c *camara) cerrar() {
	for {
		o := c.w.Canvas().Overlays().Top()
		if o == nil {
			return
		}
		if d, ok := o.(interface{ Descartar() }); ok {
			d.Descartar()
		} else {
			c.w.Canvas().Overlays().Remove(o)
		}
		fyne.DoAndWait(func() {})
		if c.w.Canvas().Overlays().Top() == o {
			c.w.Canvas().Overlays().Remove(o)
		}
	}
}

func (c *camara) cinta(i int) {
	c.t.Helper()
	for _, o := range c.todos() {
		if x, ok := o.(*editor.Cinta); ok {
			x.Elegir(i)
			return
		}
	}
	c.t.Fatal("no hay cinta")
}

func (c *camara) dock() *editor.DockMovil {
	c.t.Helper()
	for _, o := range c.todos() {
		if x, ok := o.(*editor.DockMovil); ok {
			return x
		}
	}
	c.t.Fatal("no hay dock")
	return nil
}

// cursorEn deja el cursor en el primer bloque que contiene ese texto, n runas dentro de él.
func (c *camara) cursorEn(texto string, n int) {
	c.t.Helper()
	f := c.a.abierto.folio
	for i, b := range f.bloques {
		if j := indiceDeRunas(b.Texto(), texto); j >= 0 {
			f.mover(punto{i, j + n}, false)
			if f.ctx.Refrescar != nil {
				f.ctx.Refrescar()
			}
			return
		}
	}
	c.t.Fatalf("no está «%s»", texto)
}

// TestCapturasDeLasVeinte deja en SYTUE_CAPTURAS lo nuevo de la cinta, los paneles y las hojas
// del teléfono, en claro y en oscuro. Sin la variable no hace nada: es la cámara.
func TestCapturasDeLasVeinte(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // la ruta la pone quien lanza el test
		t.Fatal(err)
	}
	personal := editor.Personal
	editor.Personal = almacenDePrueba{}
	defer func() { editor.Personal = personal; tema.Elegir("") }()
	for _, variante := range []string{"claro", "oscuro"} {
		for _, telefono := range []bool{false, true} {
			volver := ui.TactilDePrueba(telefono)
			tema.Elegir(variante)
			previa := appDePrueba(t, &servicioDocs{rol: "editor", html: docDeFunciones})
			tr, err := i18n.New("es", i18n.Common(), catalogos.Docs())
			if err != nil {
				t.Fatal(err)
			}
			a := NuevaApp(tr.T, "es", previa.Svc)
			a.lanzar, a.programar, a.EnVivo = previa.lanzar, previa.programar, previa.EnVivo
			a.portada.Lanzar = a.lanzar
			c := &camara{t: t, a: a, w: test.NewTempWindow(t, a.Objeto()), dir: dir, fin: "-escritorio-" + variante + ".png"}
			c.w.SetPadded(false)
			c.w.Resize(fyne.NewSize(1280, 800))
			if telefono {
				c.fin = "-telefono-" + variante + ".png"
				c.w.Resize(fyne.NewSize(390, 788))
			}
			fyne.CurrentApp().Settings().SetTheme(fyne.CurrentApp().Settings().Theme())
			a.Arrancar()
			a.AbrirID("d1", "")
			f := a.abierto.folio
			f.Programar = func(time.Duration, func()) {}
			c.cursorEn("Las obras", 4)
			if telefono {
				c.enElTelefono()
			} else {
				c.enElEscritorio()
			}
			volver()
		}
	}
}

func (c *camara) enElEscritorio() {
	f, ctx := c.a.abierto.folio, c.a.abierto.ctx
	c.foto("inicio")
	c.pulsar("format.changeCase")
	c.foto("inicio-aspecto")
	c.cerrar()
	c.pulsar("format.textEffects")
	c.foto("inicio-efectos")
	c.cerrar()
	c.cursorEn("Cocina", 2)
	c.pulsar("list.style")
	c.foto("inicio-lista")
	c.cerrar()
	c.cinta(1)
	c.cursorEn("Pintura", 2)
	c.foto("insertar-tabla")
	c.pulsar("table.sortBy")
	c.foto("insertar-ordenar")
	c.cerrar()
	c.pulsar("table.toText")
	c.foto("insertar-a-texto")
	c.cerrar()
	c.cursorEn("el alcance", 2)
	c.pulsar("link.edit")
	c.foto("insertar-enlace")
	c.cerrar()
	c.pulsar("bookmark.title")
	c.foto("insertar-marcadores")
	c.cerrar()
	c.pulsar("insert.symbol")
	c.foto("insertar-simbolos")
	c.cerrar()
	c.pulsar("pagenum.format")
	c.foto("insertar-pagina")
	c.cerrar()
	c.pulsar("table.fromText")
	c.foto("insertar-a-tabla")
	c.cerrar()
	c.cursorEn("Las obras", 0)
	c.pulsar("blocks.chart")
	c.foto("insertar-grafico")
	c.pulsar("chart.kind.doughnut")
	c.pulsar("chart.labels")
	c.foto("insertar-grafico-aspecto")
	c.cerrar()
	c.foto("grafico")
	f.Mandar(editor.Deshacer, "")
	f.Mandar(editor.Deshacer, "")
	c.cinta(2)
	c.pulsar("layout.custom")
	c.foto("disposicion-papel")
	c.cerrar()
	c.cinta(3)
	c.foto("referencias")
	c.cinta(4)
	c.pulsar("autocorrect.title")
	c.foto("revisar-autocorreccion")
	c.cerrar()
	c.cursorEn("Solo Ana", 2)
	c.foto("seccion-ajena")
	f.Ajeno = false // y como la ve su propietario
	f.Editores = func(listo func([]Permitido)) {
		listo([]Permitido{{ID: "ana", Nombre: "Ana Gil"}, {ID: "leo", Nombre: "Leo Ruiz"}, {ID: "legal", Nombre: "legal", Grupo: true}})
	}
	c.pulsar("section.protect")
	c.foto("revisar-seccion")
	c.cerrar()
	f.Ajeno = true
	c.cinta(5)
	c.foto("vista")
	f.AlternarConcentracion()
	c.foto("concentracion")
	f.AlternarConcentracion()
	c.cinta(0)
	c.cursorEn("Este párrafo", 4)
	ctx.Ajustes = true
	ctx.Refrescar()
	c.foto("ajustes")
	ctx.Ajustes = false
	ctx.AbrirPanel(editor.PanelEsquema)
	f.esquema.filas[1].texto.MouseIn(nil)
	c.foto("esquema")
	f.esquema.plegados = map[any]bool{f.doc.Secciones()[0].Clave(): true}
	ctx.Refrescar()
	c.foto("esquema-plegado")
	ctx.AbrirPanel(editor.PanelAccesibilidad)
	c.foto("accesibilidad")
	ctx.AbrirPanel(editor.PanelBuscar)
	c.buscar(`(o\w+)\s`)
	c.foto("buscar-expresion")
	c.buscar(`(o`)
	c.foto("buscar-expresion-mal")
	ctx.AbrirPanel(editor.PanelBuscar)
	editor.FijarObjetivo("d1", 150)
	ctx.AbrirRecuento()
	c.foto("recuento")
	c.cerrar()
	ctx.Refrescar()
	c.foto("objetivo-en-la-barra")
	f.scroll.Offset.Y = 420
	f.scroll.Refresh()
	c.foto("folio-abajo")
}

func (c *camara) enElTelefono() {
	f, ctx := c.a.abierto.folio, c.a.abierto.ctx
	f.scroll.Offset.Y = 0
	f.scroll.Refresh()
	c.foto("folio")
	c.dock().AbrirHojaFormato()
	c.foto("hoja-texto")
	c.segmento(1)
	c.foto("hoja-parrafo")
	c.rodar()
	c.foto("hoja-parrafo-abajo")
	c.segmento(2)
	c.foto("hoja-disposicion")
	c.cerrar()
	c.dock().AbrirHojaInsertar()
	c.foto("hoja-insertar")
	c.rodar()
	c.foto("hoja-insertar-abajo")
	c.cerrar()
	c.dock().AbrirHojaMas()
	c.foto("hoja-mas")
	c.rodar()
	c.foto("hoja-mas-abajo")
	c.cerrar()
	for _, x := range []struct {
		nombre, clave string
		cuerpo        fabricaCuerpo
	}{
		{"enlace", "link.edit", cuerpoEnlace},
		{"aspecto", "format.changeCase", cuerpoMayusculas},
		{"borde", "paragraph.borders", cuerpoBordeParrafo},
		{"simbolos", "insert.symbol", cuerpoSimbolos},
		{"lista", "list.style", cuerpoLista},
		{"papel", "layout.custom", cuerpoPapel},
		{"lineas", "lineNumbers.title", cuerpoLineas},
		{"guiones", "hyphenation.title", cuerpoGuiones},
		{"autocorreccion", "autocorrect.title", cuerpoAutocorreccion},
		{"marcadores", "bookmark.title", cuerpoMarcadores},
		{"pagina", "pagenum.format", cuerpoNumeroPagina},
		{"seccion", "section.protect", cuerpoProtegerSeccion},
	} {
		abrirCuerpo(ctx, f, x.clave, x.cuerpo)
		c.foto("dialogo-" + x.nombre)
		c.cerrar()
	}
	ctx.AbrirPanel(editor.PanelEsquema)
	c.foto("esquema")
	ctx.AbrirPanel(editor.PanelAccesibilidad)
	c.foto("accesibilidad")
	ctx.AbrirPanel(editor.PanelBuscar)
	c.buscar(`(o`)
	c.foto("buscar-expresion-mal")
	ctx.AbrirPanel(editor.PanelBuscar)
	editor.FijarObjetivo("d1", 150)
	ctx.AbrirRecuento()
	c.foto("recuento")
	c.cerrar()
}

// buscar enciende las expresiones y pone la búsqueda.
func (c *camara) buscar(q string) {
	c.t.Helper()
	for _, o := range c.todos() {
		e, ok := o.(*ui.Entrada)
		if !ok || e.AccessibilityLabel() != c.a.abierto.ctx.Traducir("find.placeholder") {
			continue
		}
		if f := c.a.abierto.folio; !f.buscado.expresion {
			c.pulsar("find.regex")
		}
		e.PonerTexto(q)
		c.a.abierto.folio.Buscar(q, false, false)
		c.pulsar("find.matchCase") // el contador y el aviso se rehacen al cambiar una opción
		return
	}
	c.t.Fatal("no está el buscador")
}

func indiceDeRunas(texto, que string) int {
	for i, r := 0, []rune(texto); i+len([]rune(que)) <= len(r); i++ {
		if string(r[i:i+len([]rune(que))]) == que {
			return i
		}
	}
	return -1
}

// almacenDePrueba es el de la persona, en memoria.
type almacenDePrueba map[string]string

func (a almacenDePrueba) Leer(k string) string { return a[k] }
func (a almacenDePrueba) Poner(k, v string)    { a[k] = v }
func (a almacenDePrueba) Persona() string      { return "p1" }
