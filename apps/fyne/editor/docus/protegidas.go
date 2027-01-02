// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"cmp"
	"crypto/rand"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus/rico"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Las secciones protegidas (`canvas/seccionesProtegidas.ts` y `docus/ProtegerSeccion.tsx`): su
// propietario marca unos párrafos y elige quién más puede cambiarlos. Manda el servidor, que
// rechaza lo que toque una ajena; aquí se deshace en el acto, para no llegar a eso. Los grupos de
// quien escribe solo los conoce él, así que una sección que nombra grupos no se da por ajena.

// Permitido es alguien a quien se le puede abrir una sección: una persona, por su `sub`, o un
// grupo. Sin nombre es quien ya figura y no se sabe quién es.
type Permitido struct {
	ID, Nombre string
	Grupo      bool
}

// ajenaCargada es una sección ajena como llegó.
type ajenaCargada struct{ id, html string }

func (f *Folio) esAjena(p *rico.Protegida) bool {
	return p != nil && f.Ajeno && len(p.Grupos) == 0 && !slices.Contains(p.Personas, f.Autor.ID)
}

// retratarAjenas guarda las secciones que quien escribe no puede cambiar.
func (f *Folio) retratarAjenas() {
	f.ajenas = nil
	if !f.Ajeno {
		return
	}
	for _, p := range f.doc.Protegidas() {
		if f.esAjena(p) {
			f.ajenas = append(f.ajenas, ajenaCargada{p.ID, p.HTML()})
		}
	}
}

// respetaAjenas dice si las secciones ajenas siguen como llegaron, y sin repetir.
func (f *Folio) respetaAjenas() bool {
	if len(f.ajenas) == 0 {
		return true
	}
	ahora := map[string][]string{}
	for _, p := range f.doc.Protegidas() {
		ahora[p.ID] = append(ahora[p.ID], p.HTML())
	}
	return !slices.ContainsFunc(f.ajenas, func(a ajenaCargada) bool {
		return len(ahora[a.id]) != 1 || ahora[a.id][0] != a.html
	})
}

// soltarAjena deshace el cambio que acaba de tocar una sección ajena, y dice por qué no entra.
func (f *Folio) soltarAjena() {
	if n := len(f.hist.atras); n > 0 {
		p := f.hist.atras[n-1]
		f.hist.atras = f.hist.atras[:n-1]
		rastreo := f.doc.Rastreo()
		f.doc = rico.ParseCon(p.html, f.hoja())
		f.doc.PonerRastreo(rastreo)
		f.cur, f.anc = p.cur, p.anc
	}
	f.hist.escribiendo, f.ed = false, nil
	f.remaquetar()
	f.cur, f.anc = f.acotar(f.cur), f.acotar(f.anc)
	f.programarFormato()
	f.pag.Refresh()
	if f.AvisarAjena != nil {
		f.AvisarAjena()
	}
}

// ---- cómo se ven ----

const (
	filoProtegida    float32 = 3  // el `width: 3px` del `::before`
	sangriaProtegida float32 = 14 // y su `inset-inline-start: -14px`
)

// tinteAjena es el fondo de la que no se puede cambiar: el neutro al 9 % sobre el papel.
var tinteAjena = color.NRGBA{R: 0x6b, G: 0x6b, B: 0x6b, A: 23}

// pintarProtegidas añade el filete al margen de cada sección y el tinte de las ajenas. Va debajo
// del texto.
func (f *Folio) pintarProtegidas(objs []fyne.CanvasObject, ox, oy, z float32, v tema.Variante, yMin, yMax float32) []fyne.CanvasObject {
	for i := 0; i < len(f.bloques) && i < len(f.cajas); {
		p := f.bloques[i].Protegida
		if p == nil {
			i++
			continue
		}
		arriba, abajo, papel := f.cajas[i].y, float32(0), f.papelDe(i)
		for ; i < len(f.bloques) && f.bloques[i].Protegida == p; i++ {
			c := &f.cajas[i]
			arriba, abajo = min(arriba, c.y), max(abajo, c.y+c.alto)
			if c.tabla != nil {
				arriba, abajo = min(arriba, c.tabla.y), max(abajo, c.tabla.y+c.tabla.alto)
			}
		}
		if abajo < yMin || arriba > yMax {
			continue
		}
		pieza := func(col color.Color, x, ancho float32) {
			f.porTrozos(arriba, abajo-arriba, func(y, alto float32) {
				r := canvas.NewRectangle(col)
				r.Move(fyne.NewPos(ox+(papel.dx+x)*z, oy+y*z))
				r.Resize(fyne.NewSize(ancho*z, alto*z))
				objs = append(objs, r)
			})
		}
		if f.esAjena(p) {
			pieza(tinteAjena, 0, papel.texto)
		}
		filo := tema.Color("primary-500", v)
		filo.A = 153
		pieza(filo, -sangriaProtegida, filoProtegida)
	}
	return objs
}

// ---- el formulario ----

// protegidaDelCursor es la sección en la que está la selección entera.
func (f *Folio) protegidaDelCursor() *rico.Protegida {
	a, b := f.orden()
	if b.b >= len(f.bloques) || f.bloques[a.b].Protegida != f.bloques[b.b].Protegida {
		return nil
	}
	return f.bloques[a.b].Protegida
}

// proteger pone o cambia la protección de lo elegido. false si no puede ser: ya incluye otra
// sección, unas notas, un índice, o el encabezado o el pie.
func (f *Folio) proteger(personas, grupos []string) bool {
	if !f.editable() {
		return false
	}
	f.antesDeCambiar(false)
	if p := f.protegidaDelCursor(); p != nil {
		f.doc.Permitir(p, personas, grupos)
		f.reestructurado()
		return true
	}
	a, b := f.orden()
	l, ok := f.doc.Proteger(f.bloques, a.b, b.b, rico.Protegida{ID: strings.ToLower(rand.Text()[:8]), Personas: personas, Grupos: grupos})
	if !ok {
		f.hist.atras = f.hist.atras[:len(f.hist.atras)-1]
		return false
	}
	f.irA(l, 0)
	f.reestructurado()
	return true
}

func (f *Folio) desproteger() {
	p := f.protegidaDelCursor()
	if p == nil || !f.editable() {
		return
	}
	f.antesDeCambiar(false)
	if l, ok := f.doc.Desproteger(p); ok {
		f.irA(l, 0)
	}
	f.reestructurado()
}

// CuerpoProtegerSeccion es [editor.LienzoDeDocumento].
func (f *Folio) CuerpoProtegerSeccion(cerrar func()) fyne.CanvasObject {
	return cuerpoProtegerSeccion(f.ctx, f, cerrar)
}

// formularioSeccion es «Proteger sección» mientras está abierto.
type formularioSeccion struct {
	c      *editor.Contexto
	f      *Folio
	cerrar func()
	gente  []Permitido
	// elegidos va sin el nombre, que puede llegar después.
	elegidos         map[Permitido]bool
	lista, nota, mal *fyne.Container
}

func (g Permitido) sinNombre() Permitido { return Permitido{ID: g.ID, Grupo: g.Grupo} }

// cuerpoProtegerSeccion elige quién más puede cambiar los párrafos elegidos: las personas y los
// grupos que ya editan el documento, y cualquiera de la organización por su correo.
func cuerpoProtegerSeccion(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	if f.Ajeno {
		o, _ := formulario(notaDeCuerpo(c.Traducir("section.protect.ownerOnly")))
		return o
	}
	s := &formularioSeccion{
		c: c, f: f, cerrar: cerrar, elegidos: map[Permitido]bool{},
		lista: container.New(ui.Columna{}), nota: container.New(ui.Columna{}), mal: container.New(ui.Columna{}),
	}
	puesta := f.protegidaDelCursor()
	if puesta != nil {
		s.elegir(puesta)
	}
	s.pintar()
	if f.Editores != nil {
		f.Editores(func(p []Permitido) { s.juntar(p...) })
	}
	filas := []fyne.CanvasObject{
		notaDeCuerpo(c.Traducir("section.protect.hint")),
		ui.NuevoRotulo(c.Traducir("section.protect.who"), tema.TextoXS, ui.Medio, "text-muted"), s.lista, s.nota,
	}
	if f.PorCorreo != nil {
		filas = append(filas, s.porCorreo()...)
	}
	rotulo := "section.protect"
	if puesta != nil {
		rotulo = "action.save"
	}
	filas = append(filas, s.mal, ui.NuevoBoton(c.Traducir(rotulo), s.guardar).Con(ui.Primario, ui.TallaSM))
	if puesta != nil {
		filas = append(filas, ui.NuevoBoton(c.Traducir("slides.protect.off"), func() { f.desproteger(); cerrar() }).Con(ui.Fantasma, ui.TallaSM))
	}
	o, _ := formulario(filas...)
	return o
}

// elegir empieza con quienes ya figuran: salen aunque no se sepa su nombre, porque si no
// guardar los borraría sin decirlo.
func (s *formularioSeccion) elegir(p *rico.Protegida) {
	for _, id := range p.Personas {
		s.gente = append(s.gente, Permitido{ID: id})
	}
	for _, id := range p.Grupos {
		s.gente = append(s.gente, Permitido{ID: id, Nombre: id, Grupo: true})
	}
	for _, g := range s.gente {
		s.elegidos[g.sinNombre()] = true
	}
}

// juntar suma gente a la lista; a quien ya estaba le pone el nombre.
func (s *formularioSeccion) juntar(nueva ...Permitido) {
	for _, g := range nueva {
		i := slices.IndexFunc(s.gente, func(x Permitido) bool { return x.sinNombre() == g.sinNombre() })
		if i < 0 {
			s.gente = append(s.gente, g)
		} else if g.Nombre != "" {
			s.gente[i].Nombre = g.Nombre
		}
	}
	s.pintar()
}

func (s *formularioSeccion) pintar() {
	filas := make([]fyne.CanvasObject, len(s.gente))
	for i, g := range s.gente {
		filas[i] = casillaDe(cmp.Or(g.Nombre, s.c.Traducir("section.protect.someone")), s.elegidos[g.sinNombre()], func(v bool) {
			if v {
				s.elegidos[g.sinNombre()] = true
			} else {
				delete(s.elegidos, g.sinNombre())
			}
			s.contar()
		})
	}
	s.lista.Objects = nil
	if len(filas) > 0 {
		s.lista.Objects = []fyne.CanvasObject{listaDeCuerpo(filas, tema.Espacio(48))}
	}
	s.lista.Refresh()
	s.contar()
}

// contar dice, sin nadie elegido, quién podrá editarla.
func (s *formularioSeccion) contar() {
	clave := ""
	if len(s.elegidos) == 0 {
		clave = "section.protect.nobody"
	}
	s.decir(s.nota, clave)
}

func (s *formularioSeccion) decir(donde *fyne.Container, clave string) {
	donde.Objects = nil
	if clave != "" {
		donde.Objects = []fyne.CanvasObject{notaDeCuerpo(s.c.Traducir(clave))}
	}
	donde.Refresh()
}

// porCorreo es el campo con el que se añade a alguien que no sale en la lista.
func (s *formularioSeccion) porCorreo() []fyne.CanvasObject {
	escrito := ""
	var correo *ui.Entrada
	var anadir *ui.Boton
	enviar := func() {
		s.f.PorCorreo(strings.TrimSpace(escrito), func(p Permitido, ok bool) {
			if !ok {
				s.decir(s.mal, "data.protect.rangeUnknown")
				return
			}
			s.decir(s.mal, "")
			s.elegidos[p.sinNombre()] = true
			correo.PonerTexto("")
			s.juntar(p)
		})
	}
	correo = campoCuerpo("", "", func(v string) {
		escrito = v
		anadir.Inerte = strings.TrimSpace(v) == ""
		anadir.Refresh()
	}, enviar)
	anadir = ui.NuevoBoton(s.c.Traducir("data.protect.rangeAdd"), enviar).Con(ui.Secundario, ui.TallaSM)
	anadir.Inerte = true
	return []fyne.CanvasObject{rotulado(s.c.Traducir("data.protect.rangePerson"), correo), anadir}
}

func (s *formularioSeccion) guardar() {
	var personas, grupos []string
	for _, g := range s.gente { // en el orden en que se ven
		switch {
		case !s.elegidos[g.sinNombre()]:
		case g.Grupo:
			grupos = append(grupos, g.ID)
		default:
			personas = append(personas, g.ID)
		}
	}
	if !s.f.proteger(personas, grupos) {
		s.decir(s.mal, "section.protect.overlap")
		return
	}
	if s.c.Notificar != nil {
		s.c.Notificar(ui.AvisoExito, s.c.Traducir("doc.msg.sectionProtected"))
	}
	s.cerrar()
}
