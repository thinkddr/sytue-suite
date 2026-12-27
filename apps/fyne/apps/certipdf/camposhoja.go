// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

/*
Rellenar el formulario sobre la propia página (`CamposEnPagina.tsx` de la web): se pulsa la
casilla del NIF y se escribe en ella.

Lo que no se ha tocado se ve como lo dibuja el documento: su control es transparente. En
cuanto se cambia, tapa el dibujo de antes hasta que se guarda. Solo el campo en el que se
escribe lleva un editor; los demás son un rectángulo, que en un impreso hay miles.

Fyne no gira un control: un campo que no está derecho en la página se escribe derecho,
encima de él, y al dejarlo se ve girado como quedará.
*/

// campoHoja es un campo en uno de sus sitios.
type campoHoja struct {
	ui.Pulsable
	p *Pantalla
	h *Hoja
	r *relleno
	x Campo
	s SitioDeCampo
	// nuevo: el documento no lo dibuja, un botón lo acaba de enseñar.
	nuevo bool

	// editor es el del texto mientras se escribe, y de, su entrada (que en un campo de
	// varias líneas va dentro de un área, que es la que coge el foco). alEntrar es lo que
	// había: Escape vuelve a ello.
	editor   fyne.CanvasObject
	de       *ui.Entrada
	foco     fyne.Focusable
	abierto  bool
	alEntrar string
	// opciones es la lista de un desplegable.
	opciones *ui.Selector
	// boton es el que lleva al lado mientras se está en él (alLado).
	boton *botonDeCampo
}

var (
	_ fyne.Focusable     = (*campoHoja)(nil)
	_ fyne.Disableable   = (*campoHoja)(nil)
	_ desktop.Cursorable = (*campoHoja)(nil)
)

// puedeRellenar dice si el documento se deja rellenar sobre la página. El XFA dinámico no
// tiene sus campos en ella.
func puedeRellenar(c *Contenido) bool {
	return c != nil && (c.Permisos.RellenarCampos || !c.Permisos.SoloConClaveDeDueno) && c.XFA != "dinamico"
}

// camposDe son los campos de esa página, en el orden del tabulador, y las tapas de los que un
// botón ha ocultado y el documento sigue dibujando.
func (p *Pantalla) camposDe(h *Hoja) (out []*campoHoja, tapas []tapaDeCampo) {
	if p.panel == nil || !puedeRellenar(p.Contenido) {
		return nil, nil
	}
	r := p.panel.respuestas()
	out = []*campoHoja{} // puestos, aunque no haya ninguno
	todos := func(x Campo) []SitioDeCampo { return slices.Concat(x.Sitios, x.Ocultos) }
	for _, c := range p.Contenido.camposEn(todos)[h.pagina.Numero-1] {
		oculto := c.i >= len(c.x.Sitios)
		seVe := r.seVe(c.x, oculto)
		if !seVe && !oculto {
			tapas = append(tapas, tapaDeCampo{canvas.NewRectangle(h.papel.tenir(ColorPapel)), c.s.Rect})
		}
		if !seVe || !oculto && !seOfrece(c.x, c.s) {
			continue
		}
		z := &campoHoja{p: p, h: h, r: r, x: c.x, s: c.s, nuevo: oculto}
		z.Nombre = nombreDeCampo(c.x, c.s)
		z.AlPulsar = z.pulsar
		z.ExtendBaseWidget(z)
		r.enPagina[c.x.Nombre] = append(r.enPagina[c.x.Nombre], z.alDia)
		out = append(out, z)
	}
	return out, tapas
}

// tapaDeCampo tapa el dibujo de un campo que un botón ha ocultado, hasta que se guarda.
type tapaDeCampo struct {
	*canvas.Rectangle
	rect Rect
}

// rehacerCampos vuelve a poner los de las hojas dibujadas: un botón ha ocultado o enseñado.
func (p *Pantalla) rehacerCampos() {
	p.panel.respuestas().enPagina = map[string][]func(){}
	p.seguirEn = p.campoEnfocado()
	p.enCada(func() {
		for _, h := range p.hojas {
			if h.campos != nil {
				h.campos = nil
				p.ponerCampos(h)
			}
		}
	})
	p.seguirEn = nil // el botón también se puede haber ocultado
}

// seOfrece dice si en un campo se puede hacer algo, o se le ve cambiar.
func seOfrece(x Campo, s SitioDeCampo) bool {
	switch x.Tipo {
	case "boton":
		a := s.Accion
		return !x.SoloLectura && a != nil && (a.Hace != "otra" || x.Restablece != nil || len(a.Muestra)+len(a.Oculta) > 0)
	case "firma":
		return x.Firma != nil && !x.Firma.Firmado && !x.SoloLectura
	}
	return !x.SoloLectura || x.Calculado || x.Codigo != nil
}

func nombreDeCampo(x Campo, s SitioDeCampo) string {
	rotulo := ""
	if s.Rotulo != nil {
		rotulo = *s.Rotulo
	}
	return cmp.Or(x.Etiqueta, rotulo, x.Nombre)
}

func (z *campoHoja) marcable() bool { return z.x.Tipo == "casilla" || z.x.Tipo == "opcion" }

// deTexto son los campos en los que se teclea.
func (z *campoHoja) deTexto() bool {
	return z.x.Tipo == "texto" || (z.x.Tipo == "desplegable" && z.x.Editable)
}

// AccessibilityLabel es el nombre del campo; en uno de firma o un botón que abre una web,
// con lo que hace.
func (z *campoHoja) AccessibilityLabel() string {
	switch {
	case z.x.Tipo == "firma":
		return z.Nombre + ": " + z.p.t("pdf.fields.signHere")
	case z.s.Accion != nil && z.s.Accion.Hace == "web":
		return z.Nombre + ": " + z.p.tv("pdf.link.external", i18n.Vars{"url": z.s.Accion.URL})
	case z.s.Imagen != nil:
		return z.Nombre + ": " + z.p.t("pdf.fields.pickImage")
	}
	return z.Nombre
}

// Cursor es el de escribir sobre lo que se escribe.
func (z *campoHoja) Cursor() desktop.Cursor {
	if z.deTexto() && !z.Disabled() {
		return desktop.TextCursor
	}
	return desktop.PointerCursor
}

// Disabled saca del tabulador lo que no se rellena. Mientras se guarda, lo demás se sigue rellenando.
func (z *campoHoja) Disabled() bool {
	return z.x.Calculado || z.x.SoloLectura || !seOfrece(z.x, z.s)
}

// Enable y Disable completan fyne.Disableable: aquí lo decide el campo.
func (z *campoHoja) Enable() {}

// Disable: ver Enable.
func (z *campoHoja) Disable() {}

// Tapped entra en el campo.
func (z *campoHoja) Tapped(e *fyne.PointEvent) {
	if z.Disabled() {
		return
	}
	if !z.deTexto() {
		// Desde aquí sigue el tabulador, como al pulsar un control en el navegador.
		if c := z.lienzo(); c != nil {
			c.Focus(z)
		}
	}
	z.Pulsable.Tapped(e)
}

func (z *campoHoja) lienzo() fyne.Canvas { return fyne.CurrentApp().Driver().CanvasForObject(z) }

// FocusGained es llegar con el tabulador: el campo se ve y, si es de texto, se escribe en él
// con lo que hubiera seleccionado, para cambiarlo de una vez.
func (z *campoHoja) FocusGained() {
	z.Pulsable.FocusGained()
	z.p.asomar(z)
	if z.deTexto() && !z.Disabled() {
		z.editar(true)
	}
	if z.s.Imagen != nil {
		z.h.ponerAvisos() // con su botón de quitarla
	}
}

// FocusLost cierra la lista que tuviera abierta y echa las cuentas.
func (z *campoHoja) FocusLost() {
	z.Pulsable.FocusLost()
	z.r.dejar()
	if z.s.Imagen != nil {
		z.h.ponerAvisos()
	}
}

// TypedKey mueve la elección con las flechas: en un desplegable, entre sus opciones, y en un
// grupo de botones de opción, entre los suyos.
func (z *campoHoja) TypedKey(e *fyne.KeyEvent) {
	paso := map[fyne.KeyName]int{fyne.KeyUp: -1, fyne.KeyLeft: -1, fyne.KeyDown: 1, fyne.KeyRight: 1}[e.Name]
	switch {
	case paso != 0 && z.x.Tipo == "opcion" && !z.Disabled():
		z.otraOpcion(paso)
	case paso != 0 && z.eligeUna() && !z.Disabled():
		z.lista().TypedKey(e)
	case (e.Name == fyne.KeyDelete || e.Name == fyne.KeyBackspace) && z.s.Imagen != nil && !z.Disabled():
		z.r.ponerImagen(z.x, nil)
	default:
		z.Pulsable.TypedKey(e)
	}
}

// otraOpcion pasa a la opción de al lado del grupo y la marca, como en el navegador.
func (z *campoHoja) otraOpcion(paso int) {
	var grupo []*campoHoja
	for _, q := range z.h.campos {
		if q.x.Nombre == z.x.Nombre {
			grupo = append(grupo, q)
		}
	}
	otra := grupo[(slices.Index(grupo, z)+paso+len(grupo))%len(grupo)]
	if c := z.lienzo(); c != nil && otra != z {
		c.Focus(otra)
		otra.pulsar()
	}
}

// eligeUna: un desplegable o una lista de los que se elige uno.
func (z *campoHoja) eligeUna() bool {
	return (z.x.Tipo == "desplegable" && !z.x.Editable) || (z.x.Tipo == "lista" && !z.x.Multiple)
}

// pulsar es lo que hace el campo al pulsarlo, con el ratón o con el teclado.
func (z *campoHoja) pulsar() {
	if z.Disabled() {
		return
	}
	switch {
	case z.x.Tipo == "boton":
		z.p.hacerAccion(z.x, *z.s.Accion)
	case z.x.Tipo == "firma":
		if !z.p.Trabajando {
			z.p.firmarEnCampo(z.x)
		}
	case z.marcable():
		z.marcar()
	case z.eligeUna():
		z.lista().Alternar()
	case z.x.Tipo == "lista":
		z.elegirVarias()
	default:
		z.editar(false)
	}
}

// hacerAccion es lo que hace un botón. De «otra», lo que se entiende.
func (p *Pantalla) hacerAccion(x Campo, a motor.AccionDeBoton) {
	switch a.Hace {
	case "pagina":
		p.IrA(a.Destino + 1)
	case "web":
		abrirFuera(a.URL)
	case "siguiente":
		p.IrA(p.PaginaActual + 1)
	case "anterior":
		p.IrA(p.PaginaActual - 1)
	case "primera":
		p.IrA(1)
	case "ultima":
		p.IrA(p.Contenido.Total)
	case "imprimir":
		p.imprimir()
	case "imagen":
		p.elegirImagenDe(x)
	default:
		r := p.panel.respuestas()
		if x.Restablece != nil {
			r.restablecer(*x.Restablece)
		}
		if len(a.Muestra)+len(a.Oculta) > 0 {
			r.ocultar(a.Muestra, a.Oculta)
		}
	}
}

// marcar marca o desmarca. Un botón de opción ya marcado se queda como está.
func (z *campoHoja) marcar() {
	valor := z.s.Valor
	if valor == "" {
		valor = "si"
	}
	if quedaMarcado(z.x, z.s, z.r.valor(z.x)) {
		if z.x.Tipo == "opcion" {
			return
		}
		valor = ""
	}
	z.r.poner(z.x, valor)
}

// lista son las opciones de un desplegable, que se abren debajo del campo.
func (z *campoHoja) lista() *ui.Selector {
	if z.opciones == nil {
		z.opciones = ui.NuevoSelector(append([]string{z.p.t("pdf.fields.choose")}, z.x.Opciones...), func(k int) {
			if k == 0 {
				z.r.poner(z.x, "")
			} else {
				z.r.poner(z.x, z.x.Opciones[k-1])
			}
		})
		z.opciones.Ancla, z.opciones.Ancho = z, anchoDeOpciones(z.x.Opciones)
	}
	z.opciones.Elegida = slices.Index(z.x.Opciones, z.r.valor(z.x)) + 1
	return z.opciones
}

// anchoDeOpciones es el que necesita la más larga: el campo puede ser más estrecho.
func anchoDeOpciones(opciones []string) float32 {
	var ancho float32
	for _, o := range opciones {
		ancho = max(ancho, ui.Medir(o, tema.TextoBase, ui.Normal).Width)
	}
	return ancho + tema.Espacio(12)
}

// elegirVarias abre las opciones de una lista en la que se pueden elegir varias.
func (z *campoHoja) elegirVarias() {
	filas, _ := (&panelCampos{l: z.p.panel}).listaMultiple(z.x)
	ui.MostrarPopover(z, container.New(topeAlto{alto: tema.Espacio(56)}, container.NewVScroll(filas)))
}

// alDia repinta el campo con lo que se haya escrito en él o en otro sitio.
func (z *campoHoja) alDia() {
	if z.de != nil {
		ponerTexto(z.de, z.r.valor(z.x))
		z.de.Invalida = z.p.panel.problemaDeCampo(z.x) != ""
		z.de.Refresh()
	}
	z.Refresh()
	z.h.ponerAvisos()
}

// editar pone el editor en el campo y le da el foco.
func (z *campoHoja) editar(seleccionado bool) {
	if z.de == nil {
		if z.x.VariasLineas {
			a := ui.NuevaAreaTexto("")
			z.editor, z.de, z.foco = a, &a.Entrada, a
		} else {
			z.de = ui.NuevaEntrada("")
			z.editor, z.foco = z.de, z.de
			z.de.Contrasena(z.x.Contrasena)
		}
		z.de.Rotulo = z.Nombre
		if f := z.x.Formato; f != nil {
			z.de.PonerMarcaDeAgua(f.Ejemplo)
		}
		alEscribirEn(z.de, z.x, z.r)
		z.p.revisarCampo(z.de, z.x)
		z.de.AlTeclear = z.teclaDelEditor
		z.de.AlEnfocar = z.focoDelEditor
		if z.x.Editable {
			z.editor = conOpciones(z.de, z.x.Opciones)
		}
		if eligeDia(z.x) {
			abrirConAlt(z.de, func() { z.p.panel.elegirDia(z, z.x) })
		}
	}
	z.alEntrar = z.r.valor(z.x)
	z.de.PonerTextoAlFinal(z.alEntrar)
	z.abierto = true
	z.Refresh()
	z.h.ponerAvisos() // con su calendario
	if c := z.lienzo(); c != nil {
		c.Focus(z.foco)
		if seleccionado && z.alEntrar != "" {
			z.de.TypedShortcut(&fyne.ShortcutSelectAll{})
		}
	}
}

// focoDelEditor abre y cierra el campo con el foco. Al volver a la ventana, Fyne se lo
// devuelve al editor: tiene que estar a la vista.
func (z *campoHoja) focoDelEditor(tiene bool) {
	if z.abierto == tiene {
		return
	}
	z.abierto = tiene
	if tiene {
		z.alEntrar = z.r.valor(z.x)
	} else {
		z.r.dejar()
	}
	z.Refresh()
	z.h.ponerAvisos()
}

func (z *campoHoja) teclaDelEditor(e *fyne.KeyEvent) bool {
	c := z.lienzo()
	switch {
	case e.Name == fyne.KeyEscape && z.r.valor(z.x) != z.alEntrar:
		// Escape deshace lo escrito en este campo, antes que cerrar nada.
		z.r.poner(z.x, z.alEntrar)
	case e.Name == fyne.KeyEscape && c != nil:
		c.Unfocus()
	default:
		return false
	}
	return true
}

// alEscribirEn lleva lo tecleado al relleno, sin pasar de las letras que caben, y echa las
// cuentas al dejar el campo.
func alEscribirEn(e *ui.Entrada, x Campo, r *relleno) {
	e.AlCambiar(func(v string) {
		if rs := []rune(v); x.MaxLongitud > 0 && len(rs) > x.MaxLongitud {
			e.PonerTextoAlFinal(string(rs[:x.MaxLongitud]))
			return
		}
		if r.valor(x) == v {
			return // lo ha puesto el propio relleno
		}
		r.poner(x, v)
		if r.alTeclear != nil {
			r.alTeclear(x)
		}
	})
	e.AlEnfocar = func(tiene bool) {
		if !tiene {
			r.dejar()
		}
	}
}

// ponerTexto lo cambia solo si es otro: volver a poner el mismo movería el cursor.
func ponerTexto(e *ui.Entrada, v string) {
	if e.Texto() != v {
		e.PonerTexto(v)
	}
}

// conOpciones es un desplegable en el que también se escribe: la entrada con su flecha.
func conOpciones(e *ui.Entrada, opciones []string) fyne.CanvasObject {
	s := ui.NuevoSelector(opciones, func(k int) { e.PonerTexto(opciones[k]) })
	s.Ancla, s.Ancho = e, anchoDeOpciones(opciones)
	abrir := func() {
		s.Elegida = slices.Index(opciones, e.Texto())
		s.Alternar()
	}
	e.MargenDerecho = tema.Espacio(5)
	f := &flechaDeOpciones{}
	f.AlPulsar = abrir
	f.ExtendBaseWidget(f)
	antes := e.AlTeclear
	e.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name == fyne.KeyDown {
			abrir()
			return true
		}
		return antes != nil && antes(k)
	}
	return container.New(alFinal{tema.Espacio(5)}, e, f)
}

// alFinal pone el segundo hijo, de ese ancho o cuadrado, al final del primero.
type alFinal struct{ ancho float32 }

func (alFinal) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (a alFinal) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Resize(t)
	lado := min(a.ancho, t.Height)
	objs[1].Move(fyne.NewPos(t.Width-lado, 0))
	objs[1].Resize(fyne.NewSize(lado, t.Height))
}

// flechaDeOpciones es la flecha que las abre. El teclado las abre desde la entrada.
type flechaDeOpciones struct{ ui.Pulsable }

func (f *flechaDeOpciones) Disabled() bool { return true }
func (f *flechaDeOpciones) Enable()        {}
func (f *flechaDeOpciones) Disable()       {}

func (f *flechaDeOpciones) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return &flechaRenderer{d: iconos.TrazoEd(iconos.EdChevronAbajo, tema.Espacio(3), "text-muted", v)}
}

type flechaRenderer struct{ d *iconos.Dibujo }

func (r *flechaRenderer) MinSize() fyne.Size           { return fyne.NewSize(0, 0) }
func (r *flechaRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.d.Objeto()} }
func (r *flechaRenderer) Destroy()                     {}
func (r *flechaRenderer) Refresh()                     {}
func (r *flechaRenderer) Layout(t fyne.Size) {
	lado := min(tema.Espacio(3), t.Width, t.Height)
	r.d.Colocar((t.Width-lado)/2, (t.Height-lado)/2, lado)
}

// ---- lo que se ve ----

// colorDePapel es un color del documento, o el que toque si no lo dice.
func colorDePapel(hex string, si color.NRGBA) color.NRGBA {
	if c, ok := tokens.ParseColor(hex); ok {
		return c
	}
	return si
}

// tinta y fondo son los del documento, teñidos como el papel en el que se ven.
func (z *campoHoja) tinta() color.NRGBA {
	return z.h.papel.tenir(colorDePapel(z.s.Color, color.NRGBA{A: 255}))
}

func (z *campoHoja) fondo() color.NRGBA { return z.h.papel.tenir(colorDePapel(z.s.Fondo, ColorPapel)) }

// giro son los grados, con el reloj, que el campo está girado como se ve la página.
func (z *campoHoja) giro() int {
	return ((z.h.pagina.Rotacion-z.s.Giro+z.h.giro)%360 + 360) % 360
}

// medidaDerecho es el ancho y el alto del campo mirado derecho, en puntos.
func (z *campoHoja) medidaDerecho() (w, h float64) {
	c := z.h.cajaVista(z.s.Rect)
	if z.giro()%180 != 0 {
		return c.Alto, c.Ancho
	}
	return c.Ancho, c.Alto
}

// cambiado dice si este sitio ya no es como lo dibuja el documento.
func (z *campoHoja) cambiado() bool {
	if z.marcable() {
		return quedaMarcado(z.x, z.s, z.r.valor(z.x)) != z.s.Marcado
	}
	return z.r.cambiado(z.x)
}

// letraQueCabe es la de un campo de tamaño automático: la que elige el motor al guardar.
func letraQueCabe(ancho, alto float64, texto string, renglones bool) float64 {
	if renglones {
		return 12
	}
	cabe := (alto - 2) / 1.2
	if n := len([]rune(texto)); n > 0 {
		// Medio cuadratín por letra es lo que ocupa de media una letra de palo seco.
		cabe = min(cabe, (ancho-4)/(float64(n)*0.52))
	}
	return max(4, min(cabe, 40))
}

// escalon es la letra del campo a este zoom.
func (z *campoHoja) escalon(texto string) tema.Escalon {
	w, h := z.medidaDerecho()
	tam := z.s.Tamano
	if tam <= 0 {
		tam = letraQueCabe(w, h, texto, z.x.VariasLineas)
	}
	return tema.Escalon{Tam: float32(tam * z.h.zoom), Linea: float32(1.15 * tam * z.h.zoom)}
}

// CreateRenderer: el resalte, lo cambiado y el editor.
func (z *campoHoja) CreateRenderer() fyne.WidgetRenderer {
	r := &campoHojaRenderer{z: z, marco: canvas.NewRectangle(color.Transparent)}
	r.marco.CornerRadius = 1
	r.Refresh()
	return r
}

type campoHojaRenderer struct {
	z     *campoHoja
	marco *canvas.Rectangle
	// dibujo es lo cambiado, y de, con qué se hizo: solo se rehace si es otro.
	dibujo fyne.CanvasObject
	de     string
	zoom   float64
}

func (r *campoHojaRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *campoHojaRenderer) Destroy()           {}

func (r *campoHojaRenderer) Objects() []fyne.CanvasObject {
	objs := []fyne.CanvasObject{r.marco}
	if r.dibujo != nil && !r.z.abierto {
		objs = append(objs, r.dibujo)
	}
	if r.z.abierto && r.z.editor != nil {
		objs = append(objs, r.z.editor)
	}
	return objs
}

func (r *campoHojaRenderer) Layout(t fyne.Size) {
	r.marco.Resize(t)
	if r.dibujo != nil {
		r.dibujo.Resize(t)
	}
	z := r.z
	if z.editor == nil || !z.abierto {
		return
	}
	// Derecho, aunque el campo no lo esté, y sin salirse de la hoja.
	w, h := z.medidaDerecho()
	tam := fyne.NewSize(float32(w*z.h.zoom), float32(h*z.h.zoom))
	pos := fyne.NewPos((t.Width-tam.Width)/2, (t.Height-tam.Height)/2)
	ancho, alto := MedidaPapel(z.h.vista(), z.h.zoom)
	pos.X = max(min(pos.X, ancho-tam.Width-z.Position().X), -z.Position().X)
	pos.Y = max(min(pos.Y, alto-tam.Height-z.Position().Y), -z.Position().Y)
	z.editor.Move(pos)
	z.editor.Resize(tam)
}

// seDibuja dice si lo que se ve ya no es el dibujo del documento.
func (z *campoHoja) seDibuja() bool { return z.nuevo || z.cambiado() }

func (r *campoHojaRenderer) Refresh() {
	z := r.z
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cambiado := z.seDibuja()
	acento := tema.Color("accent", v)
	r.marco.FillColor, r.marco.StrokeColor, r.marco.StrokeWidth = color.Transparent, color.Transparent, 0
	switch {
	case cambiado && z.x.Codigo != nil:
		// El de ahora no es ya el de los datos escritos: se dibuja otra vez al guardar.
		velo := z.fondo()
		velo.A = 204
		r.marco.FillColor = velo
	case cambiado || z.x.Calculado || z.x.Codigo != nil:
	case !z.p.sinResaltar:
		r.marco.FillColor = color.NRGBA{R: acento.R, G: acento.G, B: acento.B, A: 38}
	case z.Encima():
		r.marco.FillColor = color.NRGBA{R: acento.R, G: acento.G, B: acento.B, A: 26}
	}
	if z.p.panel.problemaDeCampo(z.x) != "" {
		r.marco.StrokeColor, r.marco.StrokeWidth = tema.Color("danger-text", v), tema.Borde
	}
	if z.Enfocado() && !z.abierto {
		r.marco.StrokeColor, r.marco.StrokeWidth = tema.Color("focus-ring", v), 2*tema.Borde
	}
	if z.abierto && z.de != nil {
		r.vestirEditor()
	}
	if clave := fmt.Sprintf("%s\x00%s\x00%p %v %d", z.r.visible(z.x), z.r.valor(z.x), z.r.imagenes[z.x.Nombre], z.h.papel, z.h.giro); !cambiado || z.x.Codigo != nil {
		r.dibujo, r.de = nil, ""
	} else if r.dibujo == nil || r.de != clave || r.zoom != z.h.zoom {
		r.dibujo, r.de, r.zoom = z.dibujar(), clave, z.h.zoom
	}
	if pide := z.loQuePide(v); pide != nil {
		r.dibujo = pide
	}
	r.Layout(z.Size())
	canvas.Refresh(z)
}

// vestirEditor le pone la letra, la alineación y los colores del documento.
func (r *campoHojaRenderer) vestirEditor() {
	z := r.z
	peso := ui.Normal
	if z.s.Negrita {
		peso = ui.Negrita
	}
	propia := ui.CampoPropio{
		MargenX: float32(z.h.zoom), Texto: z.escalon(z.r.valor(z.x)),
		Peso: peso, Mono: z.s.AnchoFijo,
		Centrado: z.x.Alineacion == 1, ADerecha: z.x.Alineacion == 2,
		Papel: &ui.ColoresPapel{Fondo: z.fondo(), Tinta: z.tinta()},
	}
	if p := z.de.Propia; p != nil && p.Texto == propia.Texto && p.Peso == propia.Peso && p.Mono == propia.Mono && p.Papel != nil && *p.Papel == *propia.Papel {
		return
	}
	z.de.ConPropia(propia)
	z.de.Radio = 1
	z.de.Refresh()
}

// ponerAvisos enseña, encima de cada campo que no vale, por qué, y junto al que se rellena su
// botón.
func (h *Hoja) ponerAvisos() {
	h.avisos = h.avisos[:0]
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for _, z := range h.campos {
		if b := z.alLado(); b != nil {
			h.avisos = append(h.avisos, b)
		}
		problema := z.p.panel.problemaDeCampo(z.x)
		if c := z.x.Codigo; c != nil && c.Aviso == "no-cabe" && !z.cambiado() {
			problema = z.p.t("pdf.code.tooBig")
		}
		if problema == "" || (len(z.x.Sitios) > 1 && !z.abierto && z.s.Orden != z.x.Sitios[0].Orden) {
			continue
		}
		ancho := min(ui.Medir(problema, tema.TextoXS, ui.Normal).Width+1, tema.Espacio(60))
		m := tema.Espacio(2)
		caja := ui.NuevaCaja(tema.Color("surface", v), tema.Color("danger-text", v), tema.RadioSM)
		aviso := container.New(sobreCaja{caja}, append(caja.Objetos(),
			container.New(ui.Margen{Izq: m, Arr: m / 2, Der: m, Abj: m / 2},
				ui.NuevoParrafo(problema, tema.TextoXS, ui.Normal, "danger-text", v).A(ancho)))...)
		c := h.cajaVista(z.s.Rect)
		tam := aviso.MinSize()
		aviso.Resize(tam)
		aviso.Move(fyne.NewPos(float32(c.X*h.zoom), max(float32(c.Y*h.zoom)-tam.Height-tema.Espacio(1), 0)))
		h.avisos = append(h.avisos, aviso)
	}
	canvas.Refresh(h)
}

// asomar desplaza el documento lo justo para que el campo se vea.
func (p *Pantalla) asomar(z fyne.CanvasObject) {
	p.asomarCaja(fyne.CurrentApp().Driver().AbsolutePositionForObject(z), z.Size())
}

// asomarCaja es asomar con una caja de la ventana.
func (p *Pantalla) asomarCaja(en fyne.Position, tam fyne.Size) {
	d := p.desplazar
	if d == nil {
		return
	}
	en = en.Subtract(fyne.CurrentApp().Driver().AbsolutePositionForObject(d))
	margen := tema.Espacio(4)
	mover := func(offset, pos, lado, ventana float32) float32 {
		switch {
		case pos < margen || lado+2*margen > ventana:
			return max(offset+pos-margen, 0)
		case pos+lado+margen > ventana:
			return offset + pos + lado + margen - ventana
		}
		return offset
	}
	a := fyne.NewPos(mover(d.Offset.X, en.X, tam.Width, d.Size().Width), mover(d.Offset.Y, en.Y, tam.Height, d.Size().Height))
	if a != d.Offset {
		d.ScrollToOffset(a)
		p.alDesplazar()
	}
}

// ponerCampos pone los campos de una hoja en cuanto se ve su dibujo, y da el foco al que lo
// esperara.
func (p *Pantalla) ponerCampos(h *Hoja) {
	if h.marco != nil && p.marcoEnfocado {
		p.marcoEnfocado = false
		h.marco.tomarFoco()
	}
	if h.campos == nil {
		h.campos, h.tapas = p.camposDe(h)
		h.Refresh()
		h.ponerAvisos()
	}
	if !p.enLaActiva() {
		return
	}
	antes := p.seguirEn
	for _, z := range h.campos {
		c := z.lienzo()
		switch {
		case c == nil:
		case z.s.Orden == p.porEnfocar-1:
			p.porEnfocar = 0
			c.Focus(z)
			return
		// Mientras llegaba el dibujo se ha podido ir a otro sitio.
		case antes != nil && antes.seUsa() && z.s.Orden == antes.s.Orden && z.x.Nombre == antes.x.Nombre:
			p.seguirEn = nil
			z.seguir(antes)
			return
		}
	}
}

func (z *campoHoja) seUsa() bool { return z.abierto || z.Enfocado() }

// seguir vuelve al campo en el que se estaba. Si se escribía, con el cursor donde se dejó y sin
// seleccionarlo todo, que la letra siguiente lo borraría: solo si ya lo estaba.
func (z *campoHoja) seguir(antes *campoHoja) {
	if !antes.abierto {
		z.lienzo().Focus(z)
		return
	}
	z.editar(antes.de.SelectedText() == antes.de.Texto())
	z.de.PonerCursor(antes.de.PosicionDelCursor())
}

// enfocarCampo lleva el foco a un sitio de un campo: ahora, si su hoja está dibujada, o en
// cuanto lo esté.
func (p *Pantalla) enfocarCampo(s SitioDeCampo) {
	p.porEnfocar = s.Orden + 1
	if p.trabajarEnLaPagina() {
		p.Recomponer()
	}
	for _, h := range p.hojas {
		if h.campos != nil {
			p.ponerCampos(h)
		}
	}
}

// campoEnfocado es el campo de la página que tiene el foco, si lo tiene alguno.
func (p *Pantalla) campoEnfocado() *campoHoja {
	for _, h := range p.hojas {
		for _, z := range h.campos {
			if z.seUsa() {
				return z
			}
		}
	}
	return nil
}

// repintarCampos los repinta todos: ha cambiado si se resaltan.
func (p *Pantalla) repintarCampos() {
	for h := range p.todasLasHojas() {
		h.repintarCampos()
	}
}

func (h *Hoja) repintarCampos() {
	for _, z := range h.campos {
		z.Refresh()
	}
	for _, t := range h.tapas {
		t.FillColor = h.papel.tenir(ColorPapel)
		t.Refresh()
	}
}

// conCampos añade a lo que se ve de la hoja sus campos y lo que se avisa de ellos.
func (h *Hoja) conCampos(objs []fyne.CanvasObject) []fyne.CanvasObject {
	for _, t := range h.tapas {
		objs = append(objs, t.Rectangle)
	}
	for _, z := range h.campos {
		objs = append(objs, z)
	}
	return append(objs, h.avisos...)
}

// renglonesDeConCara reparte un texto en lo que cabe, respetando los saltos que lleva.
func renglonesDeConCara(texto string, e tema.Escalon, cabe float32, cara fyne.Resource) []string {
	var out []string
	for parrafo := range strings.SplitSeq(texto, "\n") {
		var lineas []string
		if cara == nil {
			lineas = ui.Repartir(parrafo, e, ui.Normal, cabe)
		} else {
			lineas = repartirConCara(parrafo, e.Tam, cabe, cara)
		}
		if len(lineas) == 0 {
			lineas = []string{""}
		}
		out = append(out, lineas...)
	}
	return out
}

func repartirConCara(parrafo string, tam, cabe float32, cara fyne.Resource) []string {
	if parrafo == "" || cabe <= 0 {
		return []string{parrafo}
	}
	medir := func(s string) float32 {
		m, _ := fyne.CurrentApp().Driver().RenderedTextSize(s, tam, fyne.TextStyle{}, cara)
		return m.Width
	}
	var out []string
	linea := ""
	for palabra := range strings.FieldsSeq(parrafo) {
		junta := palabra
		if linea != "" {
			junta = linea + " " + palabra
		}
		if medir(junta) <= cabe {
			linea = junta
			continue
		}
		if linea != "" {
			out = append(out, linea)
		}
		linea = palabra
	}
	if linea != "" {
		out = append(out, linea)
	}
	return out
}
