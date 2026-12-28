// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # El panel «Formato del objeto»
//
// Es `ObjetoPanel.tsx`: lo que tiene cada clase de caja —trazo, volteo, opacidad, sombra,
// texto, recorte, enlace—. Enseña lo de la caja principal y lo que se cambia va a toda la
// selección. Las reglas de cada valor están en estilo.go.

// aplicarAspecto cambia el aspecto de lo elegido, con los grupos enteros. `grupo` junta en un
// solo paso de deshacer lo que se arrastra; vacío, cada cambio es un paso.
func (e *Editor) aplicarAspecto(grupo string, f func(c *Caja)) {
	e.aplicarAspectoEn(e.objetivo(), e.efectiva(), grupo, f)
}

// aplicarAspectoEn es lo mismo sobre las cajas `ids` de `obj`: un campo de texto se confirma al
// perder el foco, y para entonces lo elegido puede ser otra cosa.
func (e *Editor) aplicarAspectoEn(obj int, ids []string, grupo string, f func(c *Caja)) {
	if len(ids) == 0 {
		return
	}
	if grupo != "" {
		grupo = "aspecto:" + grupo + ":" + ids[0]
	}
	e.cambiarEn(grupo, func() {
		for _, id := range ids {
			if c := e.m.caja(obj, id); c != nil {
				f(c)
			}
		}
		e.panelAlDia()
	}, true)
}

// panelAlDia da por enseñado lo que el propio panel acaba de cambiar: no hay que rehacerlo, y
// el campo o el deslizador que se está usando sigue siendo el mismo objeto.
func (e *Editor) panelAlDia() {
	if clave, _ := e.panelDe(); clave != "" {
		e.clavePanel = clave
	}
}

// ponerTrazo cambia el grosor o el tipo de trazo del conector elegido o de las formas de la
// selección. El grosor igual al de serie se quita.
func (e *Editor) ponerTrazo(grosor *float64, raya *string) {
	poner := func(g **float64, r *string, serie float64) {
		if grosor != nil {
			*g = grosor
			if *grosor == serie {
				*g = nil
			}
		}
		if raya != nil {
			*r = *raya
		}
	}
	if id := e.selCon; id != "" {
		e.cambiar(func() {
			if c := e.m.conector(e.activa, id); c != nil {
				poner(&c.Grosor, &c.Raya, 2)
			}
			e.panelAlDia()
		}, true)
		return
	}
	e.aplicarAspecto("", func(c *Caja) {
		if c.Tipo == "shape" {
			poner(&c.Grosor, &c.Raya, grosorDeSerie(c.Forma))
		}
	})
}

// claveObjeto es la forma del panel: lo elegido y sus valores. Lo que el propio panel cambia
// no lo rehace —un deslizador que se arrastra no puede cambiar de objeto debajo del dedo—;
// lo que cambia por otro lado, deshacer incluido, sí.
func (e *Editor) claveObjeto() string {
	if c := e.m.conector(e.activa, e.selCon); c != nil && !e.patron {
		return "objeto:con:" + c.ID + ":" + strconv.FormatFloat(GrosorDe(c.Grosor, 2), 'f', -1, 64) + ":" + c.Raya +
			":" + strconv.FormatBool(e.ctx.SoloLectura)
	}
	p := e.Primaria()
	if p == nil {
		return "objeto:"
	}
	h, v := VolteoDe(*p)
	margen, propio := MargenDe(*p)
	partes := []string{
		"objeto", p.ID, p.Tipo, p.Raya, verticalDe(p.Vertical), p.Enlace, strconv.FormatBool(e.patron),
		strconv.FormatBool(h), strconv.FormatBool(v), strconv.FormatBool(cierto(p.Sombra)), strconv.FormatBool(propio),
		strconv.FormatBool(e.ctx.SoloLectura),
	}
	for _, n := range []float64{GrosorDe(p.Grosor, grosorDeSerie(p.Forma)), OpacidadDe(*p), margen} {
		partes = append(partes, strconv.FormatFloat(n, 'f', -1, 64))
	}
	if r := RecorteDe(*p); r != nil {
		for _, n := range []float64{r.T, r.R, r.B, r.L} {
			partes = append(partes, strconv.FormatFloat(n, 'f', -1, 64))
		}
	}
	return strings.Join(partes, ":")
}

// clavesTrazo son los rótulos de `TRAZOS`, tras el continuo.
var clavesTrazo = map[string]string{
	"dash": "border.style.dashed", "dot": "border.style.dotted", "dashDot": "slides.line.dashDot",
}

// opcionesPx son las medidas de un menú; la que lleva la caja, si no es de la lista, va la
// primera.
func opcionesPx(valores []float64, valor float64, lleva bool) []editor.Opcion {
	if lleva && !slices.Contains(valores, valor) {
		valores = append([]float64{valor}, valores...)
	}
	ops := make([]editor.Opcion, len(valores))
	for i, v := range valores {
		n := strconv.FormatFloat(v, 'f', -1, 64)
		ops[i] = editor.Opcion{Valor: n, Rotulo: n + " px"}
	}
	return ops
}

// campoRotulado es un `<label>` con su control detrás: `flex items-center gap-1 text-xs`.
func campoRotulado(rotulo string, controles ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: 1 + len(controles)},
		append([]fyne.CanvasObject{ui.NuevoRotulo(rotulo, tema.TextoXS, ui.Normal, "text-muted")}, controles...)...)
}

// controlesTrazo son el grosor y el tipo de trazo, del conector o de la forma.
func (e *Editor) controlesTrazo(grosor float64, raya string) []fyne.CanvasObject {
	anchos := opcionesPx(Grosores, grosor, true)
	selGrosor := e.selectorPanel(e.t("border.width"), anchoNativo(anchos), anchos, strconv.FormatFloat(grosor, 'f', -1, 64), false,
		func(v string) {
			if n, err := strconv.ParseFloat(v, 64); err == nil {
				e.ponerTrazo(&n, nil)
			}
		})
	tipos := make([]editor.Opcion, 0, 1+len(Trazos))
	tipos = append(tipos, editor.Opcion{Valor: "", Rotulo: e.t("border.style.solid")})
	for _, k := range Trazos {
		tipos = append(tipos, editor.Opcion{Valor: k, Rotulo: e.t(clavesTrazo[k])})
	}
	if clavesTrazo[raya] == "" {
		raya = ""
	}
	selRaya := e.selectorPanel(e.t("slides.line.dash"), anchoNativo(tipos), tipos, raya, false,
		func(v string) { e.ponerTrazo(nil, &v) })
	return []fyne.CanvasObject{
		campoRotulado(e.t("border.width"), selGrosor), campoRotulado(e.t("slides.line.dash"), selRaya),
	}
}

// controlesTextoCaja son la alineación vertical y el margen interior de una caja de texto.
func (e *Editor) controlesTextoCaja(c Caja) []fyne.CanvasObject {
	vert := []editor.Opcion{
		{Valor: "top", Rotulo: e.t("sheet.valign.top")},
		{Valor: "middle", Rotulo: e.t("sheet.valign.middle")},
		{Valor: "bottom", Rotulo: e.t("sheet.valign.bottom")},
	}
	actual := verticalDe(c.Vertical)
	if actual == "" {
		actual = "top"
	}
	esTextoSinTipo := func(f func(*Caja)) func(*Caja) {
		return func(c *Caja) {
			if claseDe(*c) == "text" {
				f(c)
			}
		}
	}
	selVert := e.selectorPanel(e.t("sheet.valign"), anchoNativo(vert), vert, actual, false,
		func(v string) { e.aplicarAspecto("", esTextoSinTipo(func(c *Caja) { c.Vertical = verticalDe(v) })) })

	margen, propio := MargenDe(c)
	ops := append([]editor.Opcion{{Valor: "", Rotulo: e.t("layout.margins.normal")}}, opcionesPx(Margenes, margen, propio)...)
	valor := ""
	if propio {
		valor = strconv.FormatFloat(margen, 'f', -1, 64)
	}
	selMargen := e.selectorPanel(e.t("slides.text.margin"), anchoNativo(ops), ops, valor, false,
		func(v string) {
			e.aplicarAspecto("", esTextoSinTipo(func(c *Caja) {
				c.Margen = nil
				if n, err := strconv.ParseFloat(v, 64); err == nil {
					c.Margen = &n
				}
			}))
		})
	return []fyne.CanvasObject{
		campoRotulado(e.t("sheet.valign"), selVert), campoRotulado(e.t("slides.text.margin"), selMargen),
	}
}

// campoCorto es un campo de una línea de un panel que se confirma con Intro o al salir de él.
type campoCorto struct {
	campo *ui.Entrada
	e     *Editor
	// hecho es lo que ya está guardado.
	hecho string
	// guardar recibe lo escrito y devuelve lo que hay que enseñar y si vale.
	guardar func(string) (string, bool)
}

func (e *Editor) nuevoCampoCorto(rotulo, marca, valor string, ancho float32, inerte bool, guardar func(string) (string, bool)) *campoCorto {
	campo := ui.NuevaEntrada(marca).ConPropia(campoCelda(ui.SueloTactil(altoCelda), tema.Espacio(1)))
	corto := &campoCorto{campo: campo, e: e, hecho: valor, guardar: guardar}
	campo.Rotulo, campo.Ancho, campo.Radio = rotulo, ancho, tema.RadioSM
	campo.PonerTexto(valor)
	if inerte || e.ctx.SoloLectura {
		campo.Inerte(true)
		return corto
	}
	campo.AlCambiar(func(string) { e.pendiente = corto })
	campo.AlEnfocar = func(enfocado bool) {
		if !enfocado {
			corto.confirmar()
		}
	}
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		corto.confirmar()
		return true
	}
	return corto
}

// poner enseña un valor ya guardado.
func (c *campoCorto) poner(valor string) {
	c.hecho = valor
	if c.campo.Texto() != valor {
		c.campo.PonerTexto(valor)
	}
}

// confirmar guarda lo escrito, si ha cambiado; lo que no vale se queda a la vista, marcado.
func (c *campoCorto) confirmar() {
	if c.e.pendiente == c {
		c.e.pendiente = nil
	}
	escrito := strings.TrimSpace(c.campo.Texto())
	if escrito == c.hecho {
		return
	}
	queda, ok := c.guardar(escrito)
	c.campo.Invalida = !ok
	if ok {
		c.poner(queda)
	}
	c.campo.Refresh()
}

// confirmarPendiente guarda lo que quedaba escrito en un campo de un panel que ya no es el que
// toca: se ha elegido otra caja, y al quitarlo de la vista no pierde el foco solo.
func (e *Editor) confirmarPendiente() {
	c := e.pendiente
	if c == nil {
		return
	}
	if clave, _ := e.panelDe(); clave == e.clavePanel {
		return
	}
	e.pendiente = nil
	c.confirmar()
}

// numero escribe un número corto con el separador decimal de la sesión y sin agrupar.
func (e *Editor) numero(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if strings.Contains(i18n.FormatNumber(e.Idioma, 1.5), ",") {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// numeroEscrito lee un número escrito a mano, con coma o con punto.
func numeroEscrito(s string) (float64, bool) {
	n, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

// controlesImagen son «Reemplazar imagen…» y el recorte, en % de cada lado.
func (e *Editor) controlesImagen(c Caja) []fyne.CanvasObject {
	id := c.ID
	cambiar := nuevoBotonPanel(iconos.EdCambiarImagen, e.t("slides.image.replace"), e.t("slides.image.replace"), func() {
		e.elegirImagen(func(src string) { e.reemplazarImagen(id, src) })
	})
	cambiar.Inerte = e.ctx.SoloLectura || e.ElegirImagen == nil
	obj := e.objetivo()
	var campos [4]*campoCorto
	lados := []struct {
		clave, flecha string
		de            func(*RecorteImagen) *float64
	}{
		{"image.crop.top", "↑", func(r *RecorteImagen) *float64 { return &r.T }},
		{"image.crop.right", "→", func(r *RecorteImagen) *float64 { return &r.R }},
		{"image.crop.bottom", "↓", func(r *RecorteImagen) *float64 { return &r.B }},
		{"image.crop.left", "←", func(r *RecorteImagen) *float64 { return &r.L }},
	}
	actual := func() RecorteImagen {
		if c := e.m.caja(obj, id); c != nil {
			if r := RecorteDe(*c); r != nil {
				return *r
			}
		}
		return RecorteImagen{}
	}
	var quitar *botonPanel
	valor := func(k int) string {
		r := actual()
		return e.numero(redondoJS(*lados[k].de(&r)*1000) / 10)
	}
	recortar := func(r RecorteImagen) {
		e.recortarImagen(obj, id, r)
		for k := range campos { // recortar mucho por un lado estrecha también el de enfrente
			campos[k].poner(valor(k))
		}
		quitar.Inerte = e.ctx.SoloLectura || actual() == RecorteImagen{}
		quitar.Refresh()
	}
	controles := make([]fyne.CanvasObject, len(lados))
	for k, l := range lados {
		campos[k] = e.nuevoCampoCorto(e.t(l.clave), "0", valor(k), tema.Espacio(12), false, func(s string) (string, bool) {
			n, ok := numeroEscrito(s)
			if !ok {
				return "", false
			}
			r := actual()
			*l.de(&r) = acotar(n, 0, 90) / 100
			recortar(r)
			return valor(k), true
		})
		controles[k] = campoRotulado(l.flecha, campos[k].campo)
	}
	quitar = nuevoBotonPanel(iconos.EdRecorte, e.t("image.crop.reset"), e.t("image.crop.reset"),
		func() { recortar(RecorteImagen{}) })
	quitar.Inerte = e.ctx.SoloLectura || actual() == RecorteImagen{}
	return []fyne.CanvasObject{cambiar, campoRotulado(e.t("image.crop.percent"), controles...), quitar}
}

// controlesVoltear son los dos botones de voltear, pulsados si lo está.
func (e *Editor) controlesVoltear(c Caja) fyne.CanvasObject {
	h, v := VolteoDe(c)
	boton := func(ic iconos.Ed, clave, op string, puesto bool) fyne.CanvasObject {
		b := editor.NuevoBotonCinta(ic, e.t(clave), func() { e.Organizar(op) })
		b.Activo, b.Inerte = puesto, e.ctx.SoloLectura
		return b
	}
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: 2},
		boton(iconos.EdVoltearH, "slides.flip.h", "flip-h", h), boton(iconos.EdVoltearV, "slides.flip.v", "flip-v", v))
}

// controlOpacidad es el deslizador de 0 a 100, de cinco en cinco.
func (e *Editor) controlOpacidad(c Caja) fyne.CanvasObject {
	pct := func(v float64) string { return strconv.Itoa(int(redondoJS(v))) + " %" }
	valor := redondoJS(OpacidadDe(c) * 100)
	cifra := ui.NuevoRotulo(pct(valor), tema.TextoXS, ui.Normal, "text-muted")
	var d *ui.Deslizador
	d = ui.NuevoDeslizador(0, 100, valor, func(v float64) {
		v = redondoJS(v/5) * 5
		cifra.Texto = pct(v)
		cifra.Refresh()
		d.TextoValor = pct(v)
		if e.ctx.SoloLectura {
			return
		}
		e.aplicarAspecto("opacidad", func(c *Caja) {
			c.Opacidad = nil
			if v < 100 {
				c.Opacidad = puntero(v / 100)
			}
		})
	}).Con(e.t("watermark.opacity"))
	d.Paso, d.TextoValor = 5, pct(valor)
	return campoRotulado(e.t("watermark.opacity"),
		container.New(&anchoFijo{tema.Espacio(24)}, d), container.New(&anchoFijo{tema.Espacio(10)}, cifra))
}

// anchoFijo da a un control el ancho que en la web es un `w-*`.
type anchoFijo struct{ ancho float32 }

func (a *anchoFijo) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(a.ancho, objs[0].MinSize().Height)
}

func (a *anchoFijo) Layout(objs []fyne.CanvasObject, t fyne.Size) { objs[0].Resize(t) }

// campoEnlace es el enlace web del objeto: se valida al escribirlo, y lo que no es http,
// https o mailto no se guarda.
func (e *Editor) campoEnlace(c Caja) fyne.CanvasObject {
	obj, ids := e.objetivo(), e.efectiva()
	aviso := ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "danger-text")
	avisar := func(texto string) {
		if aviso.Texto == texto {
			return
		}
		aviso.Texto = texto
		aviso.Refresh()
		e.zona.Refresh() // con el aviso, la fila mide otra cosa
	}
	campo := e.nuevoCampoCorto(e.t("slides.webLink"), e.t("insert.link.urlExample"), c.Enlace, tema.Espacio(52), false,
		func(s string) (string, bool) {
			href := ""
			if s != "" {
				if href = htmltext.EnlaceEscrito(s); href == "" {
					avisar(e.t("slides.webLink.invalid"))
					return "", false
				}
			}
			avisar("")
			e.aplicarAspectoEn(obj, ids, "", func(c *Caja) { c.Enlace = href })
			return href, true
		})
	return campoRotulado(e.t("slides.webLink"), campo.campo, aviso)
}

// panelObjeto es el panel entero.
func (e *Editor) panelObjeto() fyne.CanvasObject {
	titulo := ui.NuevoRotulo(e.t("slides.object.format"), tema.TextoXS, ui.SemiNegrita, "text")
	objs := []fyne.CanvasObject{titulo}
	con, p := e.m.conector(e.activa, e.selCon), e.Primaria()
	switch {
	case con != nil && !e.patron:
		objs = append(objs, e.controlesTrazo(GrosorDe(con.Grosor, 2), con.Raya)...)
	case p == nil:
		objs = append(objs, ui.NuevoRotulo(e.t("slides.object.pick"), tema.TextoXS, ui.Normal, "text-subtle"))
	default:
		objs = append(objs, e.controlesDeCaja(*p)...)
	}
	return panelEnFila(objs...)
}

// panelEnFila es un panel de una sola fila que se parte: `flex flex-wrap items-center gap-x-4
// gap-y-1 border-t px-3 py-1.5`.
func panelEnFila(objs ...fyne.CanvasObject) fyne.CanvasObject {
	cuerpo := container.New(&envuelto{lados: tema.Espacio(3), arriba: tema.Espacio(1.5)}, container.New(ui.FilaAuto{
		Hueco: tema.Espacio(4), SaltoFila: tema.Espacio(1.5), Partir: true, Derecha: len(objs),
	}, objs...))
	return container.New(&panelEnvuelto{tope: altoMaxPanel}, ui.NuevoLiso("surface"), ui.NuevoLiso("border"), container.NewVScroll(cuerpo))
}

// controlesDeCaja son los de la clase de la caja principal y los que tienen todas.
func (e *Editor) controlesDeCaja(p Caja) []fyne.CanvasObject {
	var objs []fyne.CanvasObject
	switch claseDe(p) {
	case "shape":
		objs = e.controlesTrazo(GrosorDe(p.Grosor, grosorDeSerie(p.Forma)), p.Raya)
	case "text":
		objs = e.controlesTextoCaja(p)
	case "image":
		objs = e.controlesImagen(p)
	}
	if seVoltea(p) {
		objs = append(objs, e.controlesVoltear(p))
	}
	sombra := ui.NuevaCasilla(e.t("slides.shadow"), func(v bool) {
		e.aplicarAspecto("", func(c *Caja) { c.Sombra = siCierto(v) })
	})
	sombra.Marcada, sombra.Escalon = cierto(p.Sombra), tema.TextoXS
	if e.ctx.SoloLectura {
		sombra.Disable()
	}
	objs = append(objs, e.controlOpacidad(p), sombra)
	if !e.patron { // las cajas del patrón no se pulsan al presentar
		objs = append(objs, e.campoEnlace(p))
	}
	return objs
}

// panelEnvuelto es `flex flex-wrap max-h-52 overflow-auto border-t px-3 py-1.5`: tan alto como
// salgan las filas al ancho que haya, hasta el tope.
type panelEnvuelto struct{ tope float32 }

func (l *panelEnvuelto) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return min(altoEnPanel(objs[2], ancho)+tema.Borde, l.tope)
}

func (l *panelEnvuelto) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, l.AltoCon(objs, objs[0].Size().Width))
}

func (l *panelEnvuelto) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.AltoCon(objs, t.Width)
	objs[0].Resize(t)
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	objs[2].Move(fyne.NewPos(0, tema.Borde))
	objs[2].Resize(fyne.NewSize(t.Width, max(t.Height-tema.Borde, 0)))
}

// envuelto es el contenido desplazable de un panel que se parte en filas: su mínimo es el alto
// a `ancho`, el que le dice el panel antes de medirlo (ver altoEnPanel).
type envuelto struct{ ancho, lados, arriba float32 }

func (l *envuelto) util() float32 { return max(l.ancho-2*l.lados, 1) }

func (l *envuelto) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, ui.AltoA(objs[0], l.util())+2*l.arriba)
}

func (l *envuelto) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.ancho = t.Width
	objs[0].Move(fyne.NewPos(l.lados, l.arriba))
	objs[0].Resize(fyne.NewSize(l.util(), max(t.Height-2*l.arriba, 0)))
}

// ---- imágenes ----

// elegirImagen abre el selector del sistema y pasa a `usar` la imagen ya reducida como al
// insertarla; lo que no se puede leer o no cabe, se dice y no se toca nada.
func (e *Editor) elegirImagen(usar func(src string)) {
	if e.ElegirImagen == nil || e.ctx.SoloLectura {
		return
	}
	e.ElegirImagen(func(datos []byte, _ bool) {
		// Reescalar una foto de doce megapíxeles cuesta; fuera del hilo de la interfaz.
		go func() {
			url, err := CodificarImagen(datos)
			fyne.Do(func() {
				switch {
				case errors.Is(err, ErrImagenGrande):
					e.avisar("slides.msg.imageTooBig", "insert.msg.imageTooBig.detail")
				case err != nil:
					e.avisos.Notificar(ui.NuevoAviso(ui.AvisoPeligro, e.t("insert.msg.imageReadFailed"), ""))
				default:
					usar(url)
				}
			})
		}()
	})
}

// cambiarSiCabe aplica `f` si con él la presentación sigue cabiendo en un guardado.
func (e *Editor) cambiarSiCabe(f func(m *Modelo)) {
	if !e.cabeCon(f) {
		e.avisar("slides.msg.imageTooBig", "slides.msg.imageTooBig.detail")
		return
	}
	e.cambiar(func() { f(e.m) }, true)
}

// reemplazarImagen cambia la imagen de una caja sin tocar su sitio, su tamaño, su enlace ni
// sus animaciones. El recorte era de la otra imagen, y el texto alternativo también.
func (e *Editor) reemplazarImagen(id, src string) {
	obj := e.objetivo()
	e.cambiarSiCabe(func(m *Modelo) {
		m.cambiarCajas(obj, false, func(cs []Caja) []Caja {
			cs = slices.Clone(cs)
			for i := range cs {
				if cs[i].ID == id && cs[i].Tipo == "image" {
					cs[i].Src, cs[i].Recorte, cs[i].Alt = src, nil, ""
				}
			}
			return cs
		})
	})
}

// recortarImagen recorta la imagen de una caja: solo cambia lo que se enseña, el original se
// queda entero en el documento.
func (e *Editor) recortarImagen(obj int, id string, r RecorteImagen) {
	c := e.m.caja(obj, id)
	if c == nil {
		return
	}
	img, ok := imagenDe(c.Src)
	if !ok {
		return
	}
	b := img.Bounds()
	e.cambiar(func() {
		*c = recortarCaja(*c, float64(b.Dx()), float64(b.Dy()), r, float64(AnchoEscenario), float64(e.m.AltoEscenario()))
		e.panelAlDia()
	}, true)
}

// ponerImagenFondo pone (o, con "", quita) la imagen de fondo de la diapositiva activa.
func (e *Editor) ponerImagenFondo(src string) {
	i := e.activa
	e.cambiarSiCabe(func(m *Modelo) {
		if m.valida(i) {
			m.Diapos[i].ImagenFondo = src
		}
	})
}

// segundosDe es un tiempo en ms como lo enseña el campo: en segundos, con dos decimales; sin
// tiempo propio (0), vacío.
func (e *Editor) segundosDe(ms int) string {
	if ms <= 0 {
		return ""
	}
	return e.numero(redondoJS(float64(ms)/10) / 100)
}

// campoSegundos es `CampoSegundos`: un tiempo que se escribe en segundos y se guarda en ms.
// Vacío es lo de serie (0).
func (e *Editor) campoSegundos(rotulo, accesible string, ms, maximo int, inerte bool, poner func(ms int)) fyne.CanvasObject {
	campo := e.nuevoCampoCorto(accesible, "", e.segundosDe(ms), tema.Espacio(12), inerte, func(s string) (string, bool) {
		if s == "" {
			poner(0)
			return "", true
		}
		n, ok := numeroEscrito(s)
		if !ok {
			return "", false
		}
		nuevo := int(redondoJS(acotar(n*1000, 0, float64(maximo))))
		poner(nuevo)
		return e.segundosDe(nuevo), true
	})
	return campoRotulado(rotulo, campo.campo)
}
