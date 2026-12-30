// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/ecuacion"
)

// Las ECUACIONES en el folio (`canvas/ecuaciones.ts`) y su cuadro (`EcuacionDialog.tsx`): escribirlas en
// LaTeX, o con las plantillas y los símbolos, viendo cómo quedan. Donde la web usa MathML, aquí las
// maqueta y las pinta `apps/nucleo/office/ecuacion`.

// ---- en el folio ----

// medidaEcuacion es lo que ocupa una con esa letra: su ancho y lo que sube y baja de la línea base. La
// que no cabe encoge, que no se puede partir.
func medidaEcuacion(eq *rico.Ecuacion, e rico.Estilo, cabe float32) (ancho, sube, baja float32) {
	t := cuerpoDe(e)
	ancho = float32(eq.Caja.Ancho) * t
	if cabe > 0 && ancho > cabe {
		t, ancho = t*cabe/ancho, cabe
	}
	return ancho, float32(eq.Caja.Sube) * t, float32(eq.Caja.Baja) * t
}

func (f *Folio) pintarEcuacion(objs []fyne.CanvasObject, p pieza, x, base, ox, oy, z float32, usadas map[string]*canvas.Image) []fyne.CanvasObject {
	e, _ := conPista(p.est)
	sitio := rect{x, base - p.sube, p.ancho, p.sube + p.baja}
	if e.Fondo.A > 0 {
		r := canvas.NewRectangle(e.Fondo)
		r.Move(fyne.NewPos(ox+sitio.x*z, oy+sitio.y*z))
		r.Resize(fyne.NewSize(sitio.w*z, sitio.h*z))
		objs = append(objs, r)
	}
	densidad := float32(1)
	if c := fyne.CurrentApp().Driver().CanvasForObject(f.pag); c != nil {
		densidad = c.Scale()
	}
	w, h := int(math.Ceil(float64(sitio.w*z*densidad))), int(math.Ceil(float64(sitio.h*z*densidad)))
	im := f.reutilizar(usadas, fmt.Sprintf("\x00ecuacion %t %d %d %v %s", p.eq.Aparte, w, h, e.Color, p.eq.Latex), func() image.Image {
		return aRGBA(p.eq.Caja.Pintar(w, h, e.Color))
	})
	im.Move(fyne.NewPos(ox+sitio.x*z, oy+sitio.y*z))
	im.Resize(fyne.NewSize(sitio.w*z, sitio.h*z))
	objs = append(objs, im)
	if e.Pista.Clase != "" {
		objs = marcoPista(objs, e.Pista, sitio, ox, oy, z)
	}
	return objs
}

// pulsarEcuacion elige entera la ecuación que haya en ese punto de la página.
func (f *Folio) pulsarEcuacion(pos fyne.Position) bool {
	z := f.escala()
	ox, oy := f.pag.origen()
	x, y := (pos.X-ox)/z, (pos.Y-oy)/z
	for i, c := range f.cajas {
		if c.b.Oculta || y < c.y || y > c.y+c.alto {
			continue
		}
		for _, l := range c.lineas {
			base := c.y + c.arribaTexto + l.y + l.base
			for _, p := range l.piezas {
				izq := c.izq + l.x0 + p.x
				if p.eq == nil || x < izq || x >= izq+p.ancho || y < base-p.sube || y >= base+p.baja {
					continue
				}
				f.elegir(punto{i, p.desde}, punto{i, p.hasta})
				return true
			}
		}
	}
	return false
}

// elegir deja elegido lo que hay entre los dos.
func (f *Folio) elegir(a, b punto) {
	f.mover(a, false)
	f.mover(b, true)
	f.hayObjetivo = false
}

// ecuacionEn es la que ocupa esa runa, o nil.
func (f *Folio) ecuacionEn(q punto) *rico.Ecuacion {
	if q.b < 0 || q.b >= len(f.bloques) || q.p < 0 {
		return nil
	}
	p := 0
	for _, t := range f.bloques[q.b].Tramos {
		if t.Ecuacion != nil && p == q.p {
			return t.Ecuacion
		}
		if t.Salto {
			p++
		}
		if t.Objeto != "" {
			p++
		}
		p += len([]rune(t.Texto))
	}
	return nil
}

// ecuacionElegida es dónde está la ecuación que es todo lo elegido.
func (f *Folio) ecuacionElegida() (punto, bool) {
	a, b := f.orden()
	return a, a.b == b.b && b.p == a.p+1 && f.ecuacionEn(a) != nil
}

// ecuacionDelCursor es la elegida o la que el cursor tiene al lado.
func (f *Folio) ecuacionDelCursor() (punto, bool) {
	if q, ok := f.ecuacionElegida(); ok || f.haySeleccion() {
		return q, ok
	}
	for _, q := range []punto{{f.cur.b, f.cur.p - 1}, f.cur} {
		if f.ecuacionEn(q) != nil {
			return q, true
		}
	}
	return punto{}, false
}

// ponerEcuacion pone una ecuación en lugar de la de `vieja` o, sin ella, en el cursor; sin LaTeX, la
// quita. Con el control de cambios queda marcada: la de otro sale y entra la nueva. Todo en un paso de
// deshacer.
func (f *Folio) ponerEcuacion(vieja *punto, latex string, aparte bool) {
	latex = ecuacion.Limpiar(latex)
	if !f.editable() || vieja == nil && latex == "" {
		return
	}
	defer f.enfocar()
	if vieja != nil && f.rastreando() {
		if eq := f.ecuacionEn(*vieja); eq.Latex == latex && eq.Aparte == aparte {
			return // no ha cambiado: no hay nada que marcar
		}
	}
	f.antesDeCambiar(false)
	era := false
	if vieja == nil {
		f.borrarSeleccion()
	} else {
		era = f.ecuacionEn(*vieja).Aparte
		f.cur, f.anc = *vieja, *vieja
	}
	q, e := f.cur, f.edicion(f.cur.b)
	switch {
	case f.rastreando() && (vieja == nil || !e.EsInsercionDe(q.p, f.autor())):
		q.p = f.ecuacionRastreada(e, q.p, vieja != nil, latex, aparte)
	case vieja == nil:
		e.InsertarEcuacion(q.p, latex, aparte)
	case latex == "":
		e.Sustituir(q.p, q.p+1, "")
		q.p--
	default:
		e.CambiarEcuacion(q.p, latex, aparte)
	}
	f.irA(e.Lugar, q.p+1)
	if aparte && !era && latex != "" {
		if suyo, ok := f.doc.AislarEcuacion(f.bloques, f.cur.b, q.p); ok {
			f.irA(suyo, 1)
			if f.deTexto(f.cur.b + 1) {
				f.cur = punto{f.cur.b + 1, 0} // a seguir escribiendo
				f.anc = f.cur
			}
		}
	}
	f.reestructurado()
}

// ecuacionRastreada pone, como un cambio, una ecuación en la runa p o, si `cambia`, en lugar de la que
// hay en ella, que queda borrada. Devuelve la runa de la nueva; sin LaTeX, la de la vieja.
func (f *Folio) ecuacionRastreada(e *rico.Edicion, p int, cambia bool, latex string, aparte bool) int {
	if cambia {
		p, _ = e.BorrarRastreado(p, p+1, f.autor(), sello(), false)
	}
	if latex == "" {
		return p - 1
	}
	e.InsertarEcuacionRastreada(p, latex, aparte, cambia, f.autor(), sello())
	return p
}

// ---- el cuadro ----

// nombresDePlantilla son las claves de cada una; las comparte la web (EcuacionDialog.tsx).
var nombresDePlantilla = map[string]string{
	"fraction": "eq.fraction", "superscript": "format.superscript", "subscript": "format.subscript",
	"scripts": "eq.scripts", "root": "eq.root", "nthRoot": "eq.nthRoot", "sum": "eq.sum", "product": "eq.product",
	"integral": "eq.integral", "limit": "eq.limit", "parentheses": "sheet.mask.parens", "binomial": "eq.binomial",
	"matrix": "drawing.diagram.matriz", "cases": "eq.cases", "vector": "eq.vector", "overline": "eq.overline",
	"text": "watermark.text",
}

type dialogoEcuacion struct {
	c     *editor.Contexto
	f     *Folio
	poner func(html string) // sin folio, a quién se le da la nueva
	vieja *punto
	era   string // su LaTeX al abrir

	d         *ui.Dialogo
	campo     *ui.Entrada
	aviso     *fyne.Container
	sitio     *ui.Segmentado
	vista     *vistaDeEcuacion
	paleta    *ui.Selector
	simbolos  *fyne.Container
	plantilla map[string]*ui.FilaPulsable
	guardar   *ui.Boton
}

func (x *dialogoEcuacion) tr(k string) string { return x.c.Traducir(k) }

// abrirEcuacion abre el cuadro: con el cursor en una, para cambiarla.
func abrirEcuacion(c *editor.Contexto, f *Folio) *dialogoEcuacion {
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(f)
	if lienzo == nil || c == nil || !f.editable() || !f.deTexto(f.cur.b) {
		return nil
	}
	x := &dialogoEcuacion{c: c, f: f}
	aparte := false
	if q, ok := f.ecuacionDelCursor(); ok {
		eq := f.ecuacionEn(q)
		x.vieja, x.era, aparte = &q, eq.Latex, eq.Aparte
	}
	return x.abrir(lienzo, aparte)
}

// AbrirEcuacion abre el cuadro para el cursor de este folio: lo pide Diapos mientras se escribe en una caja.
func (f *Folio) AbrirEcuacion() { abrirEcuacion(f.ctx, f) }

// EcuacionSuelta abre el cuadro sin folio, de entrada para una en su renglón: la que se escriba se le da a
// `poner`, en HTML.
func EcuacionSuelta(c *editor.Contexto, lienzo fyne.Canvas, poner func(html string)) {
	(&dialogoEcuacion{c: c, poner: poner}).abrir(lienzo, true)
}

func (x *dialogoEcuacion) abrir(lienzo fyne.Canvas, aparte bool) *dialogoEcuacion {
	cuerpo := x.montar(aparte)
	pie := make([]fyne.CanvasObject, 0, 3)
	accion := "action.insert"
	if x.vieja != nil {
		accion = "action.save"
		pie = append(pie, ui.NuevoBoton(x.tr("tile.delete"), func() { x.cerrar("") }).Con(ui.Fantasma, ui.TallaMD))
	}
	x.guardar = ui.NuevoBoton(x.tr(accion), x.hacer)
	izquierda := len(pie)
	pie = append(pie, ui.NuevoBoton(x.tr("action.cancel"), func() { x.d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD), x.guardar)
	x.d = ui.NuevoDialogo(x.tr("insert.equation"), cuerpo).
		Con(ui.DialogoLG, container.New(ui.PieAcciones{Hueco: tema.Espacio(2), Izquierda: izquierda}, pie...))
	x.d.RotuloCerrar = x.tr("ui.close")
	x.campo.PonerTextoAlFinal(x.era)
	x.repasar()
	x.d.Mostrar(lienzo)
	lienzo.Focus(x.campo)
	return x
}

func (x *dialogoEcuacion) montar(aparte bool) fyne.CanvasObject {
	x.campo = ui.NuevaEntrada("")
	x.campo.Rotulo = x.tr("eq.latex")
	x.campo.AlCambiar(func(string) { x.repasar() })
	x.campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		if !x.siguienteHueco() {
			x.hacer()
		}
		return true
	}
	x.aviso = container.New(ui.Columna{})
	x.vista = nuevaVistaDeEcuacion()
	x.sitio = ui.NuevoSegmentado(x.tr("pdf.dialog.firmar.posicion"), []string{x.tr("eq.inline"), x.tr("eq.block")}, func(int) { x.repasar() })
	x.sitio.Rejilla = 2
	if aparte {
		x.sitio.Elegida = 1
	}
	x.plantilla = map[string]*ui.FilaPulsable{}
	plantillas := container.New(ui.Flujo{Hueco: tema.Espacio(0.5)})
	for _, p := range ecuacion.Datos.Plantillas {
		b := ui.NuevaFilaPulsable(x.tr(nombresDePlantilla[p[0]]), nuevaMuestraEcuacion(p[1]), func() { x.pieza(p[1]) })
		b.AltoMinimo, b.SinRelleno, b.Radio = tema.Espacio(9), true, tema.RadioSM
		x.plantilla[p[0]] = b
		plantillas.Add(ui.NuevaPista(b.Nombre, b))
	}
	paletas := []struct {
		clave string
		s     [][2]string
	}{
		{"chars.group.griego", ecuacion.Datos.Griego},
		{"eq.operators", ecuacion.Datos.Operadores},
		{"eq.relations", ecuacion.Datos.Relaciones},
		{"chars.group.flechas", ecuacion.Datos.Flechas},
		{"chars.group.simbolos", ecuacion.Datos.Simbolos},
	}
	nombres := make([]string, len(paletas))
	for i, p := range paletas {
		nombres[i] = x.tr(p.clave)
	}
	x.simbolos = container.New(ui.Flujo{Hueco: tema.Espacio(0.5)})
	x.paleta = ui.NuevoSelector(nombres, func(i int) { x.ponerSimbolos(paletas[i].s) })
	x.paleta.Rotulo = x.tr("insert.symbol")
	x.ponerSimbolos(paletas[0].s)
	return container.New(ui.Columna{Hueco: tema.Espacio(4)},
		container.New(ui.Columna{Hueco: tema.Espacio(1)}, ui.GrupoCampo(x.campo.Rotulo, false, x.campo, x.tr("eq.hint"), ""), x.aviso),
		ui.GrupoCampo(x.tr("sheet.preview"), false, x.vista.objeto, "", ""),
		x.sitio,
		ui.GrupoCampo(x.tr("list.templates.heading"), false, plantillas, "", ""),
		ui.GrupoCampo(x.paleta.Rotulo, false, container.New(ui.Columna{Hueco: tema.Espacio(1)}, x.paleta, x.simbolos), "", ""),
	)
}

func (x *dialogoEcuacion) ponerSimbolos(s [][2]string) {
	x.simbolos.Objects = nil
	for _, p := range s {
		orden := `\` + p[0]
		b := ui.NuevoBoton(p[1], func() { x.pieza(orden + " ") }).Con(ui.Fantasma, ui.TallaSM)
		b.Ancho, b.Rotulo = ui.SueloTactil(tema.Espacio(9)), p[1]+" "+orden
		x.simbolos.Add(b)
	}
	x.simbolos.Refresh()
	if x.d != nil {
		x.d.Recolocar()
	}
}

// pieza escribe una plantilla o un símbolo donde está el cursor, y deja elegido su siguiente hueco.
func (x *dialogoEcuacion) pieza(pieza string) {
	antes, elegido := "", x.campo.SelectedText()
	if elegido == "" {
		antes = string([]rune(x.campo.Texto())[:x.campo.PosicionDelCursor()])
	}
	texto, hueco := ecuacion.Pieza(antes, elegido, pieza)
	largo := len([]rune(texto))
	if len([]rune(x.campo.Texto()))+largo > ecuacion.MaxLatex {
		return
	}
	x.campo.Pegar(texto)
	if hueco >= 0 {
		x.campo.ElegirAntes(largo-hueco-1, 1)
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(x.campo); c != nil && !esMovil() {
		c.Focus(x.campo)
	}
}

// siguienteHueco elige el primero que quede detrás del cursor.
func (x *dialogoEcuacion) siguienteHueco() bool {
	rs, desde := []rune(x.campo.Texto()), x.campo.PosicionDelCursor()
	i := slices.IndexFunc(rs[min(desde, len(rs)):], func(r rune) bool { return string(r) == ecuacion.Hueco })
	if i < 0 {
		return false
	}
	x.campo.PonerCursor(desde + i + 1)
	x.campo.ElegirAntes(0, 1)
	return true
}

func (x *dialogoEcuacion) aparte() bool { return x.sitio.Elegida == 1 }

// repasar pone al día la vista previa, lo que no se entiende y si se puede guardar.
func (x *dialogoEcuacion) repasar() {
	latex := x.campo.Texto()
	x.vista.poner(rico.Componer(latex, x.aparte()))
	_, raro := ecuacion.Leer(latex)
	x.aviso.Objects = nil
	if raro != "" {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		x.aviso.Add(ui.NuevoParrafo(x.c.Traducir("eq.unknown", i18n.Vars{"what": raro}), tema.TextoXS, ui.Normal, "danger-text", v))
	}
	if x.campo.Invalida != (raro != "") {
		x.campo.Invalida = raro != ""
		x.campo.Refresh()
	}
	x.aviso.Refresh()
	if x.guardar != nil {
		x.guardar.Inerte = strings.TrimSpace(latex) == ""
		x.guardar.Refresh()
	}
	if x.d != nil {
		x.d.Recolocar()
	}
}

func (x *dialogoEcuacion) hacer() {
	if latex := x.campo.Texto(); strings.TrimSpace(latex) != "" {
		x.cerrar(latex)
	}
}

// cerrar recoge el cuadro y pone lo escrito; sin nada, quita la ecuación. Con el cuadro abierto el
// documento se puede rehacer debajo: si la que se cambiaba ya no está en su sitio, se busca, y si no
// queda ninguna igual, lo escrito entra en el cursor.
func (x *dialogoEcuacion) cerrar(latex string) {
	x.d.Cerrar()
	if x.f == nil {
		x.poner(ecuacion.HTML(ecuacion.Limpiar(latex), x.aparte(), ""))
		return
	}
	if x.vieja == nil {
		x.f.ponerEcuacion(nil, latex, x.aparte())
		return
	}
	if eq := x.f.ecuacionEn(*x.vieja); eq == nil || eq.Latex != x.era {
		x.vieja = x.f.buscarEcuacion(x.era)
	}
	x.f.ponerEcuacion(x.vieja, latex, x.aparte())
}

// buscarEcuacion es dónde está la primera con ese LaTeX, o nil.
func (f *Folio) buscarEcuacion(latex string) *punto {
	for i, b := range f.bloques {
		for p, r := range []rune(b.Texto()) {
			if r != rico.ObjetoRuna {
				continue
			}
			if eq := f.ecuacionEn(punto{i, p}); eq != nil && eq.Latex == latex {
				return &punto{i, p}
			}
		}
	}
	return nil
}

// ---- cómo se enseña una ----

// vistaDeEcuacion es la vista previa: la ecuación en su papel, que es blanco también en el tema oscuro.
type vistaDeEcuacion struct {
	papel  *canvas.Rectangle
	dibujo *canvas.Raster
	objeto *fyne.Container
	eq     *rico.Ecuacion
}

func nuevaVistaDeEcuacion() *vistaDeEcuacion {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	x := &vistaDeEcuacion{papel: canvas.NewRectangle(rico.Papel), eq: rico.Componer("", false)}
	x.papel.CornerRadius, x.papel.StrokeWidth, x.papel.StrokeColor = tema.RadioSM, tema.Borde, tema.Color("border", v)
	x.dibujo = canvas.NewRaster(func(w, h int) image.Image { return x.eq.Caja.Pintar(w, h, rico.Tinta) })
	x.objeto = container.New(x, x.papel, x.dibujo)
	return x
}

func (x *vistaDeEcuacion) poner(eq *rico.Ecuacion) {
	x.eq = eq
	x.Layout(nil, x.objeto.Size())
	x.dibujo.Refresh()
}

func (x *vistaDeEcuacion) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, tema.Espacio(24))
}

func (x *vistaDeEcuacion) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	x.papel.Resize(t)
	centrar(x.dibujo, x.eq.Caja, 22, t, tema.Espacio(3))
}

// centrar pone el dibujo de una ecuación en medio de un sitio, con ese cuerpo o con el que quepa.
func centrar(o fyne.CanvasObject, c *ecuacion.Caja, cuerpo float32, t fyne.Size, margen float32) {
	w, h := float32(c.Ancho), float32(c.Sube+c.Baja)
	if w <= 0 || h <= 0 {
		return
	}
	k := max(min(cuerpo, (t.Width-2*margen)/w, (t.Height-2*margen)/h), 0)
	o.Resize(fyne.NewSize(w*k, h*k))
	o.Move(fyne.NewPos((t.Width-w*k)/2, (t.Height-h*k)/2))
}

// muestraEcuacion es la plantilla dibujada en su botón.
type muestraEcuacion struct{ caja *ecuacion.Caja }

func nuevaMuestraEcuacion(latex string) *fyne.Container {
	x := &muestraEcuacion{rico.Componer(latex, false).Caja}
	return container.New(x, canvas.NewRaster(func(w, h int) image.Image {
		return x.caja.Pintar(w, h, tema.Color("text", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	}))
}

func (x *muestraEcuacion) MinSize([]fyne.CanvasObject) fyne.Size {
	lado := ui.SueloTactil(tema.Espacio(9))
	return fyne.NewSize(max(lado, float32(x.caja.Ancho)*15+tema.Espacio(3)), lado)
}

func (x *muestraEcuacion) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	centrar(objs[0], x.caja, 15, t, tema.Espacio(1))
}

// botonEcuacion es el de «Insertar».
func botonEcuacion(c *editor.Contexto, f *Folio) *editor.BotonCinta {
	b := editor.NuevoBotonCinta(iconos.EdEcuacion, c.Traducir("insert.equation"), func() { abrirEcuacion(c, f) })
	b.Inerte = f == nil || c.SoloLectura
	return b
}
