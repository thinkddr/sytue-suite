// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"cmp"
	"net/mail"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// # El campo de direcciones (`AddressField.tsx`, en su variante `desnudo`)
//
// Lo escrito es UNA cadena —«Ana <ana@x.eu>, luis@y.eu, ma»— y el campo la enseña en
// FICHAS: todo lo que va antes de la última coma es una ficha cerrada y lo último es lo
// que se está escribiendo. Una coma, un punto y coma o Intro cierran la ficha; borrar
// con el campo vacío abre la última para corregirla. Una ficha sin forma de correo se
// pinta en rojo antes de enviar, que es cuando todavía se puede arreglar.
//
// De la hoja: la envoltura es `flex min-h-9 flex-wrap items-center gap-1`; cada ficha,
// `rounded-pill h-7 max-w-[18rem] border pl-2.5 pr-1 gap-1 text-sm` con su aspa de
// `h-5 w-5` y el glifo de 12; el campo, `h-7 min-w-[10rem] flex-1` sin caja.
//
// El autocompletado de Sytue Contacts está en `sugerencias.go`.
const (
	altoFicha      float32 = 7 * 0.25 * tema.Rem
	margenIzqFicha float32 = 2.5 * 0.25 * tema.Rem
	margenDerFicha float32 = 1 * 0.25 * tema.Rem
	huecoFicha     float32 = 1 * 0.25 * tema.Rem
	aspaFicha      float32 = 5 * 0.25 * tema.Rem
	glifoAspaFicha float32 = 12
	maxFicha       float32 = 18 * tema.Rem
	minCampoFicha  float32 = 10 * tema.Rem
	minAltoCampos  float32 = 9 * 0.25 * tema.Rem
)

var formaDeCorreo = expresion.Perezosa(`^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$`)

// partirFuera parte por los separadores que no van entre comillas: «"Pérez, Ana"
// <ana@acme.eu>» es una dirección. Una comilla sin su pareja es una letra más.
func partirFuera(texto, separadores string) []string {
	var partes []string
	desde := 0
	for i := 0; i < len(texto); i++ {
		if texto[i] == '"' {
			if cierre := strings.IndexByte(texto[i+1:], '"'); cierre >= 0 {
				i += cierre + 1
			}
		} else if strings.IndexByte(separadores, texto[i]) >= 0 {
			partes = append(partes, texto[desde:i])
			desde = i + 1
		}
	}
	return append(partes, texto[desde:])
}

// PartirDirecciones es `partir`: las fichas cerradas y lo que se está escribiendo.
func PartirDirecciones(valor string) (fichas []string, actual string) {
	partes := partirFuera(valor, ",;")
	ultimo := partes[len(partes)-1]
	for _, p := range partes[:len(partes)-1] {
		if p = strings.TrimSpace(p); p != "" {
			fichas = append(fichas, p)
		}
	}
	return fichas, strings.TrimLeft(ultimo, " \t")
}

// UnirDireccionesCampo es `unir`.
func UnirDireccionesCampo(fichas []string, actual string) string {
	if len(fichas) == 0 {
		return actual
	}
	return strings.Join(fichas, ", ") + ", " + actual
}

// leerFicha es `leer`: el nombre y el correo de «Nombre <correo>».
func leerFicha(f string) (nombre, correo string) {
	if i, j := strings.LastIndexByte(f, '<'), strings.LastIndexByte(f, '>'); i >= 0 && j > i {
		return strings.Trim(strings.TrimSpace(f[:i]), `"`), strings.TrimSpace(f[i+1 : j])
	}
	return "", strings.TrimSpace(f)
}

// conNombre es la ficha de una dirección, al revés que leerFicha. Lo que partiría la lista
// —«Pérez, Ana»— va entre comillas, y las del nombre se quitan.
func conNombre(nombre, correo string) string {
	nombre = strings.TrimSpace(strings.ReplaceAll(nombre, `"`, ""))
	switch {
	case nombre == "":
		return correo
	case strings.ContainsAny(nombre, ",;"):
		nombre = `"` + nombre + `"`
	}
	return nombre + " <" + correo + ">"
}

// destinatariosDe lee un campo para enviarlo: una dirección que no lo es, es un error. El
// nombre vale como venga («GitLab [Equipo]»): quien lo escribe en la cabecera lo entrecomilla.
func destinatariosDe(campo string) ([]mail.Address, error) {
	var out []mail.Address
	for _, f := range fichasDe(campo) {
		nombre, correo := leerFicha(f)
		a, err := mail.ParseAddress(correo)
		if err != nil {
			return nil, errDireccion
		}
		out = append(out, mail.Address{Name: cmp.Or(nombre, a.Name), Address: a.Address})
	}
	return out, nil
}

// nombresDe son los de esos campos por su dirección en minúsculas (`eml.Salida.Nombres`).
func nombresDe(campos ...string) map[string]string {
	out := map[string]string{}
	for _, campo := range campos {
		for _, f := range fichasDe(campo) {
			if nombre, correo := leerFicha(f); nombre != "" {
				out[strings.ToLower(correo)] = nombre
			}
		}
	}
	return out
}

// CampoDirecciones es el campo de Para, CC y CCO.
type CampoDirecciones struct {
	widget.BaseWidget
	// Valor es lo escrito, fichas incluidas.
	Valor string
	// RotuloQuitar escribe el nombre accesible del aspa de una ficha, y AvisoNoValida
	// es lo que dice una ficha que no tiene forma de correo. Ya traducidos.
	RotuloQuitar  func(nombre string) string
	AvisoNoValida string
	// AvisoRepetida es lo que se añade a lo que dice una que está también en otro
	// campo; Otras son las de los demás campos, y AlRepetida avisa de que una no se ha
	// añadido porque ya estaba en este.
	AvisoRepetida string
	Otras         func() []string
	AlRepetida    func()
	// Atajo son las combinaciones que no son de este campo (⌘/Ctrl + Intro).
	Atajo     func(fyne.Shortcut) bool
	AlCambiar func(string)
	AlEnfocar func(bool)
	// Buscar pide sugerencias para lo que se está escribiendo, o "" para ninguna. Lo
	// pone el buzón (`sugeridor`), que espera y descarta las respuestas viejas.
	Buscar func(q string)

	// pistas es dónde salen los letreros de las fichas, si quien aloja el campo da un sitio.
	pistas *fyne.Container

	editor    *ui.EditorPlano
	marca     string
	fichas    []*fichaDireccion
	enfocado  bool
	bloqueado bool

	// AlSugerir recibe el panel de sugerencias para colocarlo, o nil para quitarlo.
	AlSugerir func(panel fyne.CanvasObject)

	sugerencias []Sugerencia
	activa      int
	panel       fyne.CanvasObject
	filasSug    []*filaSugerencia
	// tocandoLista es que el dedo acaba de bajar sobre una sugerencia (filaSugerencia.TouchDown).
	tocandoLista bool
}

var _ fyne.Widget = (*CampoDirecciones)(nil)

// NuevoCampoDirecciones crea el campo con su marca de agua, que solo se ve sin fichas.
func NuevoCampoDirecciones(marca string) *CampoDirecciones {
	c := &CampoDirecciones{marca: marca, activa: -1}
	// El campo ocupa solo lo que dejan el rótulo y CC/CCO: incluso su placeholder
	// debe quedar recortado dentro, como el input de una línea de la web.
	c.editor = ui.NuevoEditorPlanoDesplazable(tema.TextoBase, func(f bool) {
		if c.tocandoLista {
			// Se va por pulsar una sugerencia: vuelve enseguida y la lista sigue abierta.
			if !f {
				fyne.Do(c.recuperarFoco)
			}
			return
		}
		c.enfocado = f
		if !f {
			c.cerrarSugerencias()
			c.cerrarActual() // `onBlur`: lo escrito se cierra como ficha
		}
		c.pedirSugerencias()
		if c.AlEnfocar != nil {
			c.AlEnfocar(f)
		}
	})
	c.editor.PonerMarca(marca)
	c.editor.AlCambiar(c.teclear)
	c.editor.Tecla = c.tecla
	c.editor.Atajo = func(s fyne.Shortcut) bool {
		if p, ok := s.(*fyne.ShortcutPaste); ok && p.Clipboard != nil {
			return c.pegar(p.Clipboard.Content())
		}
		return c.Atajo != nil && c.Atajo(s)
	}
	c.ExtendBaseWidget(c)
	return c
}

// Bloquear impide tocar las direcciones (un envío preparado sin confirmar no cambia).
func (c *CampoDirecciones) Bloquear(si bool) {
	if c.bloqueado == si {
		return
	}
	c.bloqueado = si
	c.editor.SoloLectura(si)
	if si {
		c.cerrarSugerencias()
	}
	c.Refresh()
}

// pegar reparte en fichas una lista de un correo o de una hoja de cálculo. Una palabra
// suelta, o algo pegado en medio de lo escrito, es texto como siempre.
func (c *CampoDirecciones) pegar(texto string) bool {
	if c.bloqueado {
		return true
	}
	nuevas := PartirPegado(texto)
	if _, actual := PartirDirecciones(c.Valor); strings.TrimSpace(actual) != "" ||
		!slices.ContainsFunc(nuevas, func(f string) bool { return formaDeCorreo.MatchString(correoDe(f)) }) {
		return false
	}
	c.anadir(nuevas, "")
	return true
}

// soltar recibe texto arrastrado sobre el campo de direcciones: si cae en la caja del
// editor lo suelta ahí, y si cae sobre las fichas o el resto del campo lo suelta en el
// editor (cerrando direcciones en fichas como al pegar).
func (c *CampoDirecciones) soltar(texto string, pos fyne.Position) bool {
	if c.bloqueado || texto == "" || !c.Visible() {
		return false
	}
	d := fyne.CurrentApp().Driver()
	a, t := d.AbsolutePositionForObject(c), c.Size()
	if pos.X < a.X || pos.Y < a.Y || pos.X >= a.X+t.Width || pos.Y >= a.Y+t.Height {
		return false
	}
	if ui.SoltarEnCampo(c.editor, texto, pos) {
		return true
	}
	ea, et := d.AbsolutePositionForObject(c.editor), c.editor.Size()
	return ui.SoltarEnCampo(c.editor, texto, ea.AddXY(et.Width/2, et.Height/2))
}

// anadir cierra esas fichas, menos las que ya están en este campo, y deja `resto` a medio
// escribir.
func (c *CampoDirecciones) anadir(nuevas []string, resto string) {
	fichas, _ := PartirDirecciones(c.Valor)
	antes := len(fichas)
	fichas = append(fichas, nuevas...)
	sobran := slices.DeleteFunc(Repetidas(fichas), func(i int) bool { return i < antes })
	for _, i := range slices.Backward(sobran) {
		fichas = slices.Delete(fichas, i, i+1)
	}
	c.editor.OnChanged = nil
	c.editor.PonerTexto(resto)
	c.editor.AlCambiar(c.teclear)
	c.cambiar(UnirDireccionesCampo(fichas, resto))
	if len(sobran) > 0 && c.AlRepetida != nil {
		c.AlRepetida()
	}
}

// Foco es lo que hay que enfocar para escribir aquí.
func (c *CampoDirecciones) Foco() fyne.Focusable { return c.editor }

func (c *CampoDirecciones) recuperarFoco() {
	if l := fyne.CurrentApp().Driver().CanvasForObject(c); l != nil {
		l.Focus(c.editor)
	}
	c.tocandoLista = false
}

// Poner fija el valor desde fuera (abrir un borrador, elegir de la libreta).
//
// Sin el foco, el cursor va al PRINCIPIO, como un `<input>` al que se le pone el valor:
// al final, el campo corría el texto hasta él y la respuesta abría con «…nombre-largo.eu>»
// en «Para», sin el nombre de a quién se contesta. Con el foco se queda al final, que es
// donde se sigue escribiendo.
func (c *CampoDirecciones) Poner(v string) {
	c.Valor = v
	_, actual := PartirDirecciones(v)
	c.editor.OnChanged = nil
	c.editor.PonerTexto(actual)
	if !c.enfocado {
		c.editor.PonerCursor(0)
	}
	c.editor.AlCambiar(c.teclear)
	c.Refresh()
}

func (c *CampoDirecciones) cambiar(v string) {
	c.Valor = v
	if c.AlCambiar != nil {
		c.AlCambiar(v)
	}
	c.Refresh()
}

// teclear recibe el texto del campo: si lleva un separador, lo de antes se cierra en
// fichas (que es lo que la web hace al pulsar la coma).
func (c *CampoDirecciones) teclear(texto string) {
	if c.bloqueado {
		return
	}
	if nuevas, actual := PartirDirecciones(texto); len(partirFuera(texto, ",;")) > 1 {
		c.anadir(nuevas, actual)
	} else {
		fichas, _ := PartirDirecciones(c.Valor)
		c.cambiar(UnirDireccionesCampo(fichas, texto))
	}
	c.pedirSugerencias()
}

// tecla es Intro, que cierra la ficha, y el borrado con el campo vacío, que abre la
// última.
func (c *CampoDirecciones) tecla(k *fyne.KeyEvent) bool {
	if c.bloqueado {
		return false
	}
	if c.teclaSugerencias(k) {
		return true
	}
	fichas, actual := PartirDirecciones(c.Valor)
	switch k.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		if strings.TrimSpace(actual) == "" {
			return false
		}
		c.cerrarActual()
		return true
	case fyne.KeyBackspace:
		if actual != "" || len(fichas) == 0 {
			return false
		}
		ultima := fichas[len(fichas)-1]
		c.editor.OnChanged = nil
		c.editor.PonerTexto(ultima)
		c.editor.AlCambiar(c.teclear)
		c.cambiar(UnirDireccionesCampo(fichas[:len(fichas)-1], ultima))
		return true
	default:
		return false
	}
}

// cerrarActual es `fijar`: lo escrito pasa a ser una ficha.
func (c *CampoDirecciones) cerrarActual() {
	if c.bloqueado {
		return
	}
	if _, actual := PartirDirecciones(c.Valor); strings.TrimSpace(actual) != "" {
		c.anadir([]string{strings.TrimSpace(actual)}, "")
	}
}

func (c *CampoDirecciones) quitar(i int) {
	if c.bloqueado {
		return
	}
	fichas, actual := PartirDirecciones(c.Valor)
	if i < 0 || i >= len(fichas) {
		return
	}
	c.cambiar(UnirDireccionesCampo(append(fichas[:i:i], fichas[i+1:]...), actual))
}

// colocar reparte fichas y campo con `flex-wrap gap-1`: el campo pide al menos sus
// 10rem y se queda con el resto de su línea. Devuelve el alto, con el `min-h-9`.
func (c *CampoDirecciones) colocar(ancho float32, poner bool) float32 {
	x, y := float32(0), float32(0)
	for _, f := range c.fichas {
		w := min(f.MinSize().Width, maxFicha, ancho)
		if x > 0 && x+w > ancho {
			x, y = 0, y+altoFicha+huecoFicha
		}
		if poner {
			f.pista.Move(fyne.NewPos(x, y))
			f.pista.Resize(fyne.NewSize(w, altoFicha))
		}
		x += w + huecoFicha
	}
	if x > 0 && x+minCampoFicha > ancho {
		x, y = 0, y+altoFicha+huecoFicha
	}
	alto := y + altoFicha
	total := max(alto, minAltoCampos)
	if poner {
		// Centrado como bloque en el `min-h-9` (`items-center`).
		dy := (total - alto) / 2
		for _, f := range c.fichas {
			f.pista.Move(f.pista.Position().AddXY(0, dy))
		}
		fa := c.editor.AltoFuente()
		c.editor.Colocar(fyne.NewPos(x, dy+y+(altoFicha-fa)/2), fyne.NewSize(max(ancho-x, 0), fa))
	}
	return total
}

// AltoCampoDirecciones es lo que mide a ese ancho.
func (c *CampoDirecciones) AltoCampoDirecciones(ancho float32) float32 {
	return c.colocar(ancho, false)
}

func (c *CampoDirecciones) CreateRenderer() fyne.WidgetRenderer {
	r := &campoDireccionesRenderer{c: c}
	r.Refresh()
	return r
}

type campoDireccionesRenderer struct {
	c       *CampoDirecciones
	objetos []fyne.CanvasObject
	ancho   float32
}

func (r *campoDireccionesRenderer) MinSize() fyne.Size {
	return fyne.NewSize(minCampoFicha, r.c.colocar(max(r.ancho, minCampoFicha), false))
}
func (r *campoDireccionesRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *campoDireccionesRenderer) Destroy()                     {}
func (r *campoDireccionesRenderer) Layout(t fyne.Size) {
	r.ancho = t.Width
	r.c.colocar(t.Width, true)
}

func (r *campoDireccionesRenderer) Refresh() {
	c := r.c
	fichas, _ := PartirDirecciones(c.Valor)
	if len(fichas) != len(c.fichas) {
		for _, f := range c.fichas {
			f.pista.Cerrar()
		}
		c.fichas = c.fichas[:0]
		for i := range fichas {
			f := nuevaFichaDireccion(c, i)
			c.fichas = append(c.fichas, f)
		}
	}
	r.objetos = r.objetos[:0]
	for i, f := range c.fichas {
		f.Texto = fichas[i]
		f.Refresh()
		f.pista.Rotulo = f.titulo()
		r.objetos = append(r.objetos, f.pista)
	}
	r.objetos = append(r.objetos, c.editor.Objeto())
	// La marca de agua solo se ve sin fichas: con una ya puesta, «nombre@dominio.eu»
	// detrás de ella se lee como una segunda dirección.
	marca := c.marca
	if len(fichas) > 0 {
		marca = ""
	}
	c.editor.PonerMarca(marca) // con «…» si no cabe, como el `Input` de la web
	if t := c.Size(); t.Width > 0 {
		r.Layout(t)
	}
}

// fichaDireccion es una dirección cerrada.
type fichaDireccion struct {
	widget.BaseWidget
	Texto  string
	campo  *CampoDirecciones
	indice int
	aspa   *ui.BotonIcono
	// pista dice la dirección, que la ficha recorta o cambia por el nombre, o qué le pasa.
	// Sale por debajo: por arriba, el diálogo recortaría la de «Para».
	pista *ui.Pista
}

func nuevaFichaDireccion(c *CampoDirecciones, i int) *fichaDireccion {
	f := &fichaDireccion{campo: c, indice: i}
	f.aspa = ui.NuevoBotonIcono(iconos.Cerrar, "", func() { c.quitar(f.indice) })
	// `hover:bg-border`, redonda entera, y la tinta de la ficha.
	f.aspa.Lado, f.aspa.TamIcono, f.aspa.Radio = ladoAspaFicha(), glifoAspaFicha, tema.Forma("radius-control")
	f.aspa.SinSuelo = true // no es un IconButton: con el dedo, su `pointer-coarse:h-7`
	f.aspa.Trazo, f.aspa.TrazoEncima, f.aspa.FondoEncima = "text", "", "border"
	f.pista = ui.NuevaPista("", f)
	f.pista.Abajo, f.pista.Portal = true, c.pistas
	f.ExtendBaseWidget(f)
	return f
}

// ladoAspaFicha es el `h-5 w-5` del aspa, y `pointer-coarse:h-7` con el dedo: el alto de la
// ficha. No llega a 44 a propósito: las filas de fichas van a 32 una de otra y las dianas
// se pisarían; retroceso también las quita.
func ladoAspaFicha() float32 {
	if ui.EsTactil() {
		return altoFicha
	}
	return aspaFicha
}

func (f *fichaDireccion) valida() bool {
	_, correo := leerFicha(f.Texto)
	return formaDeCorreo.MatchString(correo)
}

// repetida dice si está también en otro de los tres campos: vale, pero se ve.
func (f *fichaDireccion) repetida() bool {
	yo := correoDe(f.Texto)
	return f.campo.Otras != nil && f.valida() &&
		slices.ContainsFunc(f.campo.Otras(), func(o string) bool { return correoDe(o) == yo })
}

// titulo es el `title` de la ficha.
func (f *fichaDireccion) titulo() string {
	_, correo := leerFicha(f.Texto)
	switch {
	case !f.valida():
		return f.campo.AvisoNoValida
	case f.repetida():
		return correo + ". " + f.campo.AvisoRepetida
	}
	return correo
}

func (f *fichaDireccion) rotulo() string {
	nombre, correo := leerFicha(f.Texto)
	if nombre != "" {
		return nombre
	}
	return correo
}

// MinSize es el texto con sus márgenes y el aspa, sin el tope (lo pone quien reparte).
func (f *fichaDireccion) MinSize() fyne.Size {
	return fyne.NewSize(2*tema.Borde+margenIzqFicha+ui.Medir(f.rotulo(), tema.TextoSM, ui.Normal).Width+
		huecoFicha+ladoAspaFicha()+margenDerFicha, altoFicha)
}

func (f *fichaDireccion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &fichaRenderer{
		f:     f,
		caja:  ui.NuevaCaja(tema.Color("bg-subtle", v), tema.Color("border", v), tema.RadioSM),
		texto: ui.Texto("", tema.TextoSM, ui.Normal, tema.Color("text", v)),
	}
	r.objetos = append(r.caja.Objetos(), r.texto, f.aspa)
	r.Refresh()
	return r
}

type fichaRenderer struct {
	f       *fichaDireccion
	caja    *ui.Caja
	texto   *canvas.Text
	objetos []fyne.CanvasObject
}

func (r *fichaRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *fichaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *fichaRenderer) Destroy()                     {}
func (r *fichaRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	x := tema.Borde + margenIzqFicha
	lado := ladoAspaFicha()
	fin := t.Width - tema.Borde - margenDerFicha - lado
	ui.Truncar(r.texto, r.f.rotulo(), tema.TextoSM, ui.Normal, max(fin-huecoFicha-x, 0))
	ui.ColocarTexto(r.texto, tema.TextoSM, x, (t.Height-tema.TextoSM.Linea)/2)
	r.f.aspa.Move(fyne.NewPos(fin, (t.Height-lado)/2))
	r.f.aspa.Resize(fyne.NewSquareSize(lado))
}

func (r *fichaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	relleno, borde, tinta := tema.Color("bg-subtle", v), tema.Color("border", v), "text"
	if !r.f.valida() {
		relleno, borde, tinta = tema.Color("danger-bg", v), tema.Color("danger", v), "danger-text"
	}
	repetida := r.f.repetida()
	if repetida {
		relleno, borde, tinta = tema.Color("warning-bg", v), tema.Color("warning", v), "warning-text"
	}
	r.caja.Pintar(relleno, borde)
	r.texto.Color = tema.Color(tinta, v)
	r.f.aspa.Trazo = tinta
	r.f.aspa.Inerte = r.f.campo.bloqueado
	if c := r.f.campo; c.RotuloQuitar != nil {
		r.f.aspa.Rotulo = c.RotuloQuitar(r.f.rotulo())
		if repetida {
			r.f.aspa.Rotulo += ". " + c.AvisoRepetida
		}
	}
	for _, o := range r.objetos {
		o.Refresh()
	}
	if t := r.f.Size(); t.Width > 0 {
		r.Layout(t)
	}
}
