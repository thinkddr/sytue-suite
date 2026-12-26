// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
El panel «Accesibilidad»: si el PDF está etiquetado, lo que le falta a quien lo lee sin verlo y
en qué orden lo oye, y cómo se corrige (`PanelDeAccesibilidad.tsx`). Aquí está lo que se sabe y
cómo se guarda; lo que se ve, en accesiblevista.go, accesiblelista.go y accesiblehoja.go.

El ID de un elemento es su camino en el árbol, así que cambia al mover o quitar otro: los
cambios van de uno en uno y cada uno espera a que se lea lo que dejó el anterior.
*/

// reposoDeEtiquetas es lo que se espera a guardar lo escrito o lo elegido: recorrer un
// desplegable con las flechas no guarda cada paso, y salir de un campo pulsando un mando de la
// cinta no se come la pulsación.
var reposoDeEtiquetas = 500 * time.Millisecond

type panelAccesible struct {
	l *PanelLateral
	// de es el documento leído, e indice, en qué puesto está cada ID.
	de      *Contenido
	informe *motor.InformeDeAccesibilidad
	indice  map[string]int
	fallo   string
	leyendo bool

	// guardando es un cambio en vuelo, y esperando, que falta leer lo que dejó.
	guardando, esperando bool
	// moviendo: hasta que se lea, los ID no valen y no se toca nada.
	moviendo, etiquetando bool
	cola                  []func()
	reloj                 *time.Timer

	// elegido es el puesto del que se mira, o -1, y cerca, por dónde buscarlo al volver a
	// leer. propio: lo ha movido un cambio de aquí, y hay que llevarlo a la vista.
	elegido, cerca int
	propio         bool

	// Lo escrito y sin guardar: nil o ausente es lo del documento.
	titulo, idioma *string
	alt, tipo      map[string]string
	// idiomaNuevo es el elegido para etiquetar.
	idiomaNuevo string

	abiertos map[string]bool
	verTodas bool
	// bloques son los de cada página, si se enseñan, y conMano, si se pueden pulsar.
	bloques map[int][]bloque
	conMano bool
	papel   papel

	deArriba, deAbajo mandos
	idiomas           []idiomaDeDocumento
	// altDe es de quién es lo que hay en el campo de la descripción.
	altDe  string
	lista  *listaAccesible
	cuerpo *fyne.Container
	orden  *fyne.Container
	marco  *fyne.Container
}

func (l *PanelLateral) accesible() fyne.CanvasObject {
	if l.accesibleP == nil {
		a := &panelAccesible{l: l, elegido: -1, alt: map[string]string{}, tipo: map[string]string{}, abiertos: map[string]bool{}}
		a.lista = nuevaListaAccesible(a)
		l.accesibleP = a
	}
	a := l.accesibleP
	if a.de != l.c {
		a.leer()
	}
	return a.vista()
}

// alCambiarDocumento lo vuelve a leer aunque se mire otro panel, si hay algo que lo espera.
func (a *panelAccesible) alCambiarDocumento() {
	if a != nil && (a.esperando || len(a.cola) > 0) {
		a.leer()
	}
}

// leer pide `op: accesibilidad`. Lo de antes sigue en pantalla mientras tanto.
func (a *panelAccesible) leer() {
	p, c := a.l.pant, a.l.c
	if p == nil || p.doc == nil || a.leyendo {
		return
	}
	a.leyendo, a.fallo = true, ""
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var inf motor.InformeDeAccesibilidad
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "accesibilidad"}, &inf)
		fyne.Do(func() {
			defer p.avisarRed()
			if p.doc != doc {
				return
			}
			a.leyendo = false
			if a.l.c != c {
				a.leer() // ha cambiado mientras se leía
				return
			}
			a.de = c
			movido := a.moviendo
			if err != nil {
				a.fallo = p.mensajeDeError(err, "pdf.error.open")
			} else {
				a.poner(&inf)
			}
			a.rehacer()
			if movido {
				a.lista.ver(a.elegido)
			}
			a.seguir()
		})
	}()
}

// poner cambia el informe y sigue en el elemento que se miraba.
func (a *panelAccesible) poner(inf *motor.InformeDeAccesibilidad) {
	elegido := -1
	if a.elegido >= 0 {
		elegido = buscarSitio(inf.Elementos, sitioDe(a.informe.Elementos[a.elegido]), a.cerca)
		if elegido < 0 && a.propio {
			elegido = min(a.cerca, len(inf.Elementos)-1)
		}
	}
	a.alt, a.tipo = a.enSuSitio(a.alt, inf), a.enSuSitio(a.tipo, inf)
	a.informe, a.esperando, a.moviendo, a.propio = inf, false, false, false
	a.indice = make(map[string]int, len(inf.Elementos))
	for i, e := range inf.Elementos {
		a.indice[e.ID] = i
	}
	a.lista.cambiar(a.elegido, elegido)
	a.elegido, a.cerca = elegido, elegido
	a.contarBloques()
}

// enSuSitio pasa lo escrito a los ID que tienen ahora los mismos elementos.
func (a *panelAccesible) enSuSitio(escrito map[string]string, inf *motor.InformeDeAccesibilidad) map[string]string {
	out := map[string]string{}
	for id, t := range escrito {
		if i, hay := a.indice[id]; hay {
			if j := buscarSitio(inf.Elementos, sitioDe(a.informe.Elementos[i]), i); j >= 0 {
				out[inf.Elementos[j].ID] = t
			}
		}
	}
	return out
}

// ---- Lo escrito ----

// como es el elemento con lo que se le ha escrito.
func (a *panelAccesible) como(i int) elementoAccesible {
	e := a.informe.Elementos[i]
	if t, hay := a.tipo[e.ID]; hay {
		e.Tipo = t
	}
	if t, hay := a.alt[e.ID]; hay {
		e.Alt = t
	}
	return e
}

func valorDe(escrito *string, suyo string) string {
	if escrito != nil {
		return *escrito
	}
	return suyo
}

// porGuardar es, de lo escrito, lo que de verdad cambia algo.
func (a *panelAccesible) porGuardar() motor.CambiosDeEtiquetas {
	var c motor.CambiosDeEtiquetas
	if a.informe == nil {
		return c
	}
	if a.titulo != nil && strings.TrimSpace(*a.titulo) != a.informe.Titulo {
		t := strings.TrimSpace(*a.titulo)
		c.Titulo = &t
	}
	if a.idioma != nil && *a.idioma != a.informe.Idioma {
		c.Idioma = a.idioma
	}
	de := map[string]motor.CambioDeElemento{}
	for id, t := range a.tipo {
		if i, hay := a.indice[id]; hay && a.informe.Elementos[i].Tipo != t {
			de[id] = motor.CambioDeElemento{ID: id, Tipo: t}
		}
	}
	for id, t := range a.alt {
		t = strings.TrimSpace(t)
		if i, hay := a.indice[id]; hay && a.informe.Elementos[i].Alt != t {
			x := de[id]
			x.ID, x.Alt = id, &t
			de[id] = x
		}
	}
	for _, x := range de {
		c.Elementos = append(c.Elementos, x)
	}
	slices.SortFunc(c.Elementos, func(x, y motor.CambioDeElemento) int { return a.indice[x.ID] - a.indice[y.ID] })
	return c
}

func sinCambios(c motor.CambiosDeEtiquetas) bool {
	return c.Titulo == nil && c.Idioma == nil && len(c.Elementos) == 0
}

func (a *panelAccesible) haySinGuardar() bool { return !sinCambios(a.porGuardar()) }

// yaGuardado lo pasa al informe, sin esperar a leerlo, y olvida lo escrito.
func (a *panelAccesible) yaGuardado(c motor.CambiosDeEtiquetas) {
	if c.Titulo != nil {
		a.informe.Titulo = *c.Titulo
	}
	if c.Idioma != nil {
		a.informe.Idioma = *c.Idioma
	}
	for _, x := range c.Elementos {
		e := &a.informe.Elementos[a.indice[x.ID]]
		if x.Alt != nil {
			e.Alt = *x.Alt
		}
		if x.Tipo != "" {
			e.Tipo = x.Tipo
		}
	}
	a.olvidar(c)
}

// olvidar deja de lado lo escrito que iba en ese cambio. Lo que se haya escrito después, no.
func (a *panelAccesible) olvidar(c motor.CambiosDeEtiquetas) {
	if c.Titulo != nil && a.titulo != nil && strings.TrimSpace(*a.titulo) == *c.Titulo {
		a.titulo = nil
	}
	if c.Idioma != nil && a.idioma != nil && *a.idioma == *c.Idioma {
		a.idioma = nil
	}
	for _, x := range c.Elementos {
		if x.Alt != nil && strings.TrimSpace(a.alt[x.ID]) == *x.Alt {
			delete(a.alt, x.ID)
		}
		if a.tipo[x.ID] == x.Tipo {
			delete(a.tipo, x.ID)
		}
	}
}

// descartar es dejar el documento sin guardar lo escrito.
func (a *panelAccesible) descartar() {
	if a != nil {
		a.titulo, a.idioma = nil, nil
		clear(a.alt)
		clear(a.tipo)
	}
}

// ---- Guardar ----

func (a *panelAccesible) enCola(f func()) {
	a.cola = append(a.cola, f)
	a.seguir()
}

func (a *panelAccesible) seguir() {
	for len(a.cola) > 0 && a.informe != nil && !a.guardando && !a.esperando && !a.leyendo {
		if a.l.trabajando() {
			a.enUnMomento(a.seguir) // el cambio es de otro, y al acabar no avisa
			return
		}
		f := a.cola[0]
		a.cola = a.cola[1:]
		f()
	}
}

// aplicar manda un cambio. Entre que se pide y se vuelve a leer no se manda otro.
func (a *panelAccesible) aplicar(c api.PDFCambio, mensaje string, hecho func(ok bool)) {
	p := a.l.pant
	a.guardando = true
	p.Aplicar(c, a.t(mensaje), func(ok bool) {
		a.guardando, a.esperando, a.propio = false, ok, ok
		hecho(ok)
		if !ok {
			a.moviendo = false
			// Las que se leyeron ya no son las que hay.
			if p.Error == p.t(erroresPDF["pdf_tag_missing"]) {
				a.esperando = true
				a.leer()
			}
		}
		a.rehacer()
		a.seguir()
	})
}

// enviar guarda eso; con nada que guardar, va bien.
func (a *panelAccesible) enviar(c motor.CambiosDeEtiquetas, hecho func(ok bool)) {
	if sinCambios(c) {
		responder(hecho, true)
		return
	}
	a.aplicar(api.PDFCambio{Op: "etiquetas", Datos: c}, "pdf.access.saved", func(ok bool) {
		switch {
		case ok:
			a.yaGuardado(c)
		case a.l.pant.Error == "":
			a.olvidar(c) // ha dicho que no a perder las firmas: se queda lo del documento
		default:
			clear(a.tipo) // lo escrito se conserva; un tipo que no vale no se repite
		}
		responder(hecho, ok)
	})
}

// guardar guarda lo escrito ya.
func (a *panelAccesible) guardar(hecho func(bool)) {
	a.enCola(func() { a.enviar(a.porGuardar(), hecho) })
}

// guardarPronto lo guarda si en un momento no lo ha guardado otra cosa.
func (a *panelAccesible) guardarPronto() {
	a.enUnMomento(func() {
		if a.haySinGuardar() {
			a.guardar(nil)
			return
		}
		a.descartar() // dice lo que ya había, y si eso cambia no es para volver a ponerlo
		a.seguir()
	})
}

// enUnMomento hace eso si para entonces sigue el mismo documento. Lo último que se pide es lo
// que cuenta.
func (a *panelAccesible) enUnMomento(f func()) {
	if a.reloj != nil {
		a.reloj.Stop()
	}
	a.reloj = time.AfterFunc(reposoDeEtiquetas, func() {
		fyne.Do(func() {
			if a.l.pant.panel == a.l {
				f()
			}
		})
	})
}

// anunciarTitulo guarda el que ya tiene, para que se diga en vez del nombre del fichero.
func (a *panelAccesible) anunciarTitulo() {
	a.enCola(func() {
		c := a.porGuardar()
		if c.Titulo == nil {
			t := a.informe.Titulo
			c.Titulo = &t
		}
		a.enviar(c, nil)
	})
}

// con es lo escrito y, con ello, ese cambio.
func (a *panelAccesible) con(x motor.CambioDeElemento) motor.CambiosDeEtiquetas {
	c := a.porGuardar()
	if k := slices.IndexFunc(c.Elementos, func(y motor.CambioDeElemento) bool { return y.ID == x.ID }); k >= 0 {
		if !x.Adorno {
			x.Tipo, x.Alt = c.Elementos[k].Tipo, c.Elementos[k].Alt
		}
		c.Elementos = slices.Delete(c.Elementos, k, k+1)
	}
	c.Elementos = append(c.Elementos, x)
	return c
}

// deSitio cambia el elegido de una forma que mueve los ID: hasta leerlo no se toca nada más.
func (a *panelAccesible) deSitio(hacer func(i int)) {
	if a.elegido < 0 || a.moviendo || a.soloLectura() || a.l.trabajando() && !a.guardando {
		return
	}
	a.moviendo = true
	id := a.informe.Elementos[a.elegido].ID
	a.enCola(func() {
		if i, hay := a.indice[id]; hay {
			hacer(i)
		} else {
			a.moviendo = false
		}
	})
	a.rehacerPie()
}

func (a *panelAccesible) mover(sentido int) {
	if a.elegido < 0 {
		return
	}
	if _, cabe := haciaDonde(a.informe, a.elegido, sentido); !cabe {
		return
	}
	a.deSitio(func(i int) {
		d, cabe := haciaDonde(a.informe, i, sentido)
		if !cabe {
			a.moviendo = false
			return
		}
		els := a.informe.Elementos
		a.enviar(a.con(motor.CambioDeElemento{ID: els[i].ID, Junto: els[d.junto].ID, Donde: d.donde}), func(ok bool) {
			if ok && a.elegido == i {
				a.cerca = d.sitio
			}
		})
	})
}

// quitar deja de leer el elegido. En su puesto queda, y se elige, el que venía detrás.
func (a *panelAccesible) quitar() {
	a.deSitio(func(i int) {
		a.enviar(a.con(motor.CambioDeElemento{ID: a.informe.Elementos[i].ID, Adorno: true}), nil)
	})
}

func (a *panelAccesible) cambiarTipo(tipo string) {
	a.tipo[a.informe.Elementos[a.elegido].ID] = tipo
	a.rehacerPie()
	a.lista.refrescar(a.elegido)
	a.guardarPronto()
}

// etiquetar pone las etiquetas, preguntando antes si ya las tiene.
func (a *panelAccesible) etiquetar() {
	p := a.l.pant
	campos := map[string]string{"idioma": a.idiomaParaEtiquetar()}
	hacer := func() {
		a.enCola(func() {
			a.etiquetando = true
			a.aplicar(api.PDFCambio{Op: "etiquetar", Campos: campos}, "pdf.access.tagged", func(ok bool) {
				a.etiquetando = false
				if ok {
					a.elegido = -1
					a.descartar()
				}
			})
			a.rehacer()
		})
	}
	if !a.informe.Etiquetado {
		hacer()
		return
	}
	campos["rehacer"] = "1"
	p.confirmar(a.t("pdf.access.retagAsk"), a.t("pdf.access.retag"), hacer)
}

// idiomaParaEtiquetar es el elegido, el que ya declara o el de quien lo usa.
func (a *panelAccesible) idiomaParaEtiquetar() string {
	for _, x := range []string{a.idiomaNuevo, valorDe(a.idioma, a.informe.Idioma)} {
		if x != "" {
			return x
		}
	}
	return a.l.pant.Idioma
}

// ---- Elegir ----

// elegir mira otro elemento. `ver`: que la página vaya a él.
func (a *panelAccesible) elegir(i int, ver bool) {
	if a.informe == nil || i < 0 || i >= len(a.informe.Elementos) {
		return
	}
	antes := a.elegido
	a.elegido, a.cerca = i, i
	a.rehacerPie()
	a.lista.refrescar(antes, i)
	a.lista.ver(i)
	p := a.l.pant
	p.refrescarEtiquetas(a.paginaDelElemento(antes), a.paginaDelElemento(i))
	if e := a.informe.Elementos[i]; ver && e.Pagina >= 0 {
		p.verZona(e.Pagina, e.Caja, false)
	}
}

func (a *panelAccesible) paginaDelElemento(i int) int {
	if i < 0 {
		return -1
	}
	return a.informe.Elementos[i].Pagina
}

// siguiente va a la imagen que viene sin describir, y guarda lo escrito en esta.
func (a *panelAccesible) siguiente() {
	i := a.sinDescribir()
	a.guardar(nil)
	if i >= 0 {
		a.elegir(i, true)
		a.aDescribir()
	}
}

// sinDescribir es la siguiente imagen a la que le falta la descripción, dando la vuelta al
// llegar al final, o -1.
func (a *panelAccesible) sinDescribir() int {
	mejor, vuelta := -1, -1
	for _, x := range a.informe.Problemas {
		i, hay := a.indice[x.Elemento]
		if x.Codigo != "imagenSinAlternativo" || !hay || i == a.elegido || strings.TrimSpace(a.como(i).Alt) != "" {
			continue
		}
		if i > a.elegido && (mejor < 0 || i < mejor) {
			mejor = i
		}
		if vuelta < 0 || i < vuelta {
			vuelta = i
		}
	}
	if mejor >= 0 {
		return mejor
	}
	return vuelta
}

// soloLectura: el documento no se deja cambiar. Se ve todo y no se toca nada.
func (a *panelAccesible) soloLectura() bool {
	pm := a.l.c.Permisos
	return !pm.Modificar && pm.SoloConClaveDeDueno
}

func (a *panelAccesible) t(clave string) string { return a.l.t(clave, nil) }

// ---- Los mandos que se enfocan ----

// mandos son los de una parte del panel, por su nombre: al rehacerla siguen siendo los mismos,
// y nadie pierde el foco ni lo que escribe.
type mandos struct{ puestos, antes map[string]fyne.CanvasObject }

func (m *mandos) empezar() { m.antes, m.puestos = m.puestos, map[string]fyne.CanvasObject{} }

func mandoDe[T fyne.CanvasObject](m *mandos, nombre string, hacer func() T) T {
	x, hay := m.antes[nombre].(T)
	if !hay {
		x = hacer()
	}
	m.puestos[nombre] = x
	return x
}

// tiene dice si lo enfocado es uno de los que están.
func (m *mandos) tiene(f fyne.Focusable) bool {
	for _, x := range m.puestos {
		if o, es := x.(fyne.Focusable); es && o == f {
			return true
		}
	}
	return false
}

// perdido dice si lo enfocado era uno de los que ya no están.
func (m *mandos) perdido(f fyne.Focusable) bool {
	for nombre, x := range m.antes {
		if o, es := x.(fyne.Focusable); es && o == f && m.puestos[nombre] == nil {
			return true
		}
	}
	return false
}

// rehacer vuelve a pintar el panel, si es el que se ve, y las cajas de la página.
func (a *panelAccesible) rehacer() {
	l := a.l
	if l.on == PanelAccesibilidad {
		l.Recomponer()
	}
	l.pant.etiquetasAlDia()
	l.pant.refrescarEtiquetas()
}

// trasComponer coloca la lista donde haya quedado el panel.
func (a *panelAccesible) trasComponer() {
	if a != nil && a.l.on == PanelAccesibilidad {
		a.lista.montar()
		a.recogerFoco()
	}
}

// recogerFoco: lo que se pulsó puede haber dejado de estar, y el teclado no se pierde.
func (a *panelAccesible) recogerFoco() {
	c := a.lienzo()
	if c == nil || c.Focused() == nil {
		return
	}
	f := c.Focused()
	fila, es := f.(*filaDeLista)
	if es && a.lista.filas[fila.i] != fila || a.deArriba.perdido(f) || a.deAbajo.perdido(f) {
		a.lista.enfocar(a.lista.parada())
	}
}

// aDescribir lleva el teclado a la descripción.
func (a *panelAccesible) aDescribir() {
	a.enfocar(a.deAbajo.puestos["alt"])
}

func (a *panelAccesible) lienzo() fyne.Canvas {
	return fyne.CurrentApp().Driver().CanvasForObject(a.marco)
}

func (a *panelAccesible) enfocar(x fyne.CanvasObject) {
	if f, es := x.(fyne.Focusable); es {
		ui.Enfocar(a.lienzo(), f)
	}
}

func apilar(hueco float32, partes ...fyne.CanvasObject) *fyne.Container {
	return container.New(ui.Columna{Hueco: hueco}, partes...)
}
