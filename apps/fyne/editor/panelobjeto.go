// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// PanelObjeto hace los controles del panel «Formato del objeto» (`ObjetoPanel.tsx`), que
// comparten las cajas de Diapos y las figuras de una hoja de Calcus. Cada app dice qué enseña y
// qué hace cada control con lo suyo.
type PanelObjeto struct {
	T           func(clave string) string
	Idioma      i18n.Locale
	SoloLectura bool
	// Contexto es el del editor, para las paletas de color.
	Contexto *Contexto
	// Pendiente avisa de que un campo tiene algo escrito sin guardar (o ya no): quien quita el
	// panel de la vista lo guarda antes, que ahí no pierde el foco solo.
	Pendiente func(c *CampoCorto, si bool)
}

// Grosores son los que ofrece el menú, en px (los del escenario de una diapositiva, o los de la hoja).
var Grosores = []float64{1, 2, 3, 4, 6, 8, 12}

// Trazos son los tipos de trazo, en el orden del menú (el continuo va aparte: sin campo).
var Trazos = []string{"dash", "dot", "dashDot"}

// Medidas de los paneles.
var (
	AltoMaxPanel    = tema.Espacio(52) // `max-h-52`
	AltoSelectPanel = tema.Espacio(6)
	AltoBotonPanel  = float32(24)     // `h-6 min-h-[24px]` de los botones de pie
	LadoBotonFila   = tema.Espacio(6) // `h-6 w-6` de los botones de una fila (24)
	altoCeldaPanel  = float32(24)
)

// clavesTrazo son los rótulos de `TRAZOS`, tras el continuo.
var clavesTrazo = map[string]string{
	"dash": "border.style.dashed", "dot": "border.style.dotted", "dashDot": "slides.line.dashDot",
}

// OpcionesPx son las medidas de un menú; la que lleva la caja, si no es de la lista, va la
// primera.
func OpcionesPx(valores []float64, valor float64, lleva bool) []Opcion {
	if lleva && !slices.Contains(valores, valor) {
		valores = append([]float64{valor}, valores...)
	}
	ops := make([]Opcion, len(valores))
	for i, v := range valores {
		n := strconv.FormatFloat(v, 'f', -1, 64)
		ops[i] = Opcion{Valor: n, Rotulo: n + " px"}
	}
	return ops
}

// CampoRotulado es un `<label>` con su control detrás: `flex items-center gap-1 text-xs`.
func CampoRotulado(rotulo string, controles ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: 1 + len(controles)},
		append([]fyne.CanvasObject{ui.NuevoRotulo(rotulo, tema.TextoXS, ui.Normal, "text-muted")}, controles...)...)
}

// Selector es un menú del panel, tan ancho como su opción más larga.
func (p PanelObjeto) Selector(rotulo string, ops []Opcion, valor string, f func(string)) *SelectorCinta {
	s := NuevoSelectorCinta(rotulo, AnchoNativo(ops), ops, valor, f)
	s.Alto, s.Inerte = AltoSelectPanel, p.SoloLectura
	return s
}

// Trazo son el grosor, en px, y el tipo de trazo. `poner` recibe solo el que cambia.
func (p PanelObjeto) Trazo(grosor float64, raya string, poner func(grosor *float64, raya *string)) []fyne.CanvasObject {
	anchos := OpcionesPx(Grosores, grosor, true)
	selGrosor := p.Selector(p.T("border.width"), anchos, strconv.FormatFloat(grosor, 'f', -1, 64), func(v string) {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			poner(&n, nil)
		}
	})
	tipos := make([]Opcion, 0, 1+len(Trazos))
	tipos = append(tipos, Opcion{Valor: "", Rotulo: p.T("border.style.solid")})
	for _, k := range Trazos {
		tipos = append(tipos, Opcion{Valor: k, Rotulo: p.T(clavesTrazo[k])})
	}
	if clavesTrazo[raya] == "" {
		raya = ""
	}
	selRaya := p.Selector(p.T("slides.line.dash"), tipos, raya, func(v string) { poner(nil, &v) })
	return []fyne.CanvasObject{
		CampoRotulado(p.T("border.width"), selGrosor), CampoRotulado(p.T("slides.line.dash"), selRaya),
	}
}

// Vertical es dónde va el texto dentro de su caja: `top`, `middle` o `bottom`.
func (p PanelObjeto) Vertical(actual string, poner func(string)) fyne.CanvasObject {
	return CampoRotulado(p.T("sheet.valign"), p.Selector(p.T("sheet.valign"), []Opcion{
		{Valor: "top", Rotulo: p.T("sheet.valign.top")},
		{Valor: "middle", Rotulo: p.T("sheet.valign.middle")},
		{Valor: "bottom", Rotulo: p.T("sheet.valign.bottom")},
	}, actual, poner))
}

// CampoCorto es un campo de una línea de un panel que se confirma con Intro o al salir de él.
type CampoCorto struct {
	Campo *ui.Entrada
	// pendiente avisa de que hay algo escrito sin guardar, y de que ya no.
	pendiente func(si bool)
	// hecho es lo que ya está guardado.
	hecho string
	// guardar recibe lo escrito y devuelve lo que hay que enseñar y si vale.
	guardar func(string) (string, bool)
}

// CampoCorto crea uno; `inerte` lo apaga aunque se pueda editar.
func (p PanelObjeto) CampoCorto(rotulo, marca, valor string, ancho float32, inerte bool, guardar func(string) (string, bool)) *CampoCorto {
	campo := ui.NuevaEntrada(marca).ConPropia(CampoCelda(ui.SueloTactil(altoCeldaPanel), tema.Espacio(1)))
	corto := &CampoCorto{Campo: campo, hecho: valor, guardar: guardar}
	corto.pendiente = func(si bool) {
		if p.Pendiente != nil {
			p.Pendiente(corto, si)
		}
	}
	campo.Rotulo, campo.Ancho, campo.Radio = rotulo, ancho, tema.RadioSM
	campo.PonerTexto(valor)
	if inerte || p.SoloLectura {
		campo.Inerte(true)
		return corto
	}
	campo.AlCambiar(func(string) { corto.pendiente(true) })
	campo.AlEnfocar = func(enfocado bool) {
		if !enfocado {
			corto.Confirmar()
		}
	}
	campo.AlTeclear = func(k *fyne.KeyEvent) bool {
		if k.Name != fyne.KeyReturn && k.Name != fyne.KeyEnter {
			return false
		}
		corto.Confirmar()
		return true
	}
	return corto
}

// Enlace es el campo del enlace web de un objeto: se mira al escribirlo, y lo que no es http,
// https o mailto no se guarda. `recolocar` avisa de que el campo mide otra cosa, que con el aviso
// ocupa más.
func (p PanelObjeto) Enlace(valor string, recolocar func(), guardar func(href string)) fyne.CanvasObject {
	aviso := ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "danger-text")
	avisar := func(texto string) {
		if aviso.Texto == texto {
			return
		}
		aviso.Texto = texto
		aviso.Refresh()
		recolocar()
	}
	campo := p.CampoCorto(p.T("slides.webLink"), p.T("insert.link.urlExample"), valor, tema.Espacio(52), false, func(s string) (string, bool) {
		href := ""
		if s != "" {
			if href = htmltext.EnlaceEscrito(s); href == "" {
				avisar(p.T("slides.webLink.invalid"))
				return "", false
			}
		}
		avisar("")
		guardar(href)
		return href, true
	})
	return CampoRotulado(p.T("slides.webLink"), campo.Campo, aviso)
}

// Hecho es lo que ya está guardado.
func (c *CampoCorto) Hecho() string { return c.hecho }

// Poner enseña un valor ya guardado.
func (c *CampoCorto) Poner(valor string) {
	c.hecho = valor
	if c.Campo.Texto() != valor {
		c.Campo.PonerTexto(valor)
	}
}

// Confirmar guarda lo escrito, si ha cambiado; lo que no vale se queda a la vista, marcado.
func (c *CampoCorto) Confirmar() {
	c.pendiente(false)
	escrito := strings.TrimSpace(c.Campo.Texto())
	if escrito == c.hecho {
		return
	}
	queda, ok := c.guardar(escrito)
	c.Campo.Invalida = !ok
	if ok {
		c.Poner(queda)
	}
	c.Campo.Refresh()
}

// Numero escribe un número corto con el separador decimal de la sesión y sin agrupar.
func (p PanelObjeto) Numero(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if strings.Contains(i18n.FormatNumber(p.Idioma, 1.5), ",") {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s
}

// NumeroEscrito lee un número escrito a mano, con coma o con punto.
func NumeroEscrito(s string) (float64, bool) {
	n, err := strconv.ParseFloat(strings.Replace(strings.TrimSpace(s), ",", ".", 1), 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}

// Alternable es un botón de solo icono que se queda pulsado si lo suyo está puesto.
func (p PanelObjeto) Alternable(ic iconos.Ed, clave string, puesto bool, alPulsar func()) *BotonCinta {
	b := NuevoBotonCinta(ic, p.T(clave), alPulsar)
	b.Activo, b.Inerte = puesto, p.SoloLectura
	return b
}

// Voltear son los dos botones de voltear, pulsados si lo está.
func (p PanelObjeto) Voltear(h, v bool, voltear func(eje string)) fyne.CanvasObject {
	boton := func(ic iconos.Ed, clave, eje string, puesto bool) fyne.CanvasObject {
		return p.Alternable(ic, clave, puesto, func() { voltear(eje) })
	}
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: 2},
		boton(iconos.EdVoltearH, "slides.flip.h", "h", h), boton(iconos.EdVoltearV, "slides.flip.v", "v", v))
}

// Opacidad es el deslizador de 0 a 100, de cinco en cinco. `poner` recibe la opacidad de 0 a 1,
// o nil si es entera.
func (p PanelObjeto) Opacidad(actual float64, poner func(*float64)) fyne.CanvasObject {
	pct := func(v float64) string { return strconv.Itoa(int(dibujo.Redondo(v))) + " %" }
	valor := dibujo.Redondo(actual * 100)
	cifra := ui.NuevoRotulo(pct(valor), tema.TextoXS, ui.Normal, "text-muted")
	var d *ui.Deslizador
	d = ui.NuevoDeslizador(0, 100, valor, func(v float64) {
		v = dibujo.Redondo(v/5) * 5
		cifra.Texto = pct(v)
		cifra.Refresh()
		d.TextoValor = pct(v)
		if p.SoloLectura {
			return
		}
		if v /= 100; v < 1 {
			poner(&v)
		} else {
			poner(nil)
		}
	}).Con(p.T("watermark.opacity"))
	d.Paso, d.TextoValor = 5, pct(valor)
	return CampoRotulado(p.T("watermark.opacity"),
		container.New(&anchoPanel{tema.Espacio(24)}, d), container.New(&anchoPanel{tema.Espacio(10)}, cifra))
}

// Sombra es la casilla de la sombra.
func (p PanelObjeto) Sombra(puesta bool, poner func(bool)) fyne.CanvasObject {
	c := ui.NuevaCasilla(p.T("slides.shadow"), poner)
	c.Marcada, c.Escalon = puesta, tema.TextoXS
	if p.SoloLectura {
		c.Disable()
	}
	return c
}

// Los radios que ofrecen los menús de los efectos, en px.
var (
	resplandores = []float64{5, 8, 11, 18}
	suaves       = []float64{3, 6, 12, 24}
)

// Efectos son el resplandor —cuánto y de qué color— y los bordes suaves de una imagen o una forma
// (`Efectos` de ObjetoPanel.tsx).
func (p PanelObjeto) Efectos(resplandor string, suave float64, poner func(string), ponerSuave func(float64)) []fyne.CanvasObject {
	radios := func(valores []float64, v float64) []Opcion {
		return append([]Opcion{{Valor: "0", Rotulo: p.T("sheet.border.none")}}, OpcionesPx(valores, v, v > 0)...)
	}
	r, _ := escena.LeerResplandor(resplandor)
	tinta := NuevaMuestraCinta(p.Contexto, iconos.EdResaltado, p.T("format.effect.glow")+": "+p.T("image.tone.color"),
		cmp.Or(r.Color, PaletaContenido[8]), nil, nil)
	alDia := func() {
		tinta.Inerte = p.SoloLectura || r.Radio == 0
		tinta.Refresh()
		if r.Radio == 0 {
			poner("")
			return
		}
		poner(escena.Resplandor{Radio: r.Radio, Color: tinta.Color}.String())
	}
	tinta.AlElegir = func(string) { alDia() }
	tinta.Inerte = p.SoloLectura || r.Radio == 0
	cuanto := p.Selector(p.T("format.effect.glow"), radios(resplandores, float64(r.Radio)), strconv.Itoa(r.Radio), func(v string) {
		r.Radio, _ = strconv.Atoi(v) // es una de las opciones
		alDia()
	})
	suave = escena.BordesSuaves(suave)
	bordes := p.Selector(p.T("slides.softEdges"), radios(suaves, suave), strconv.FormatFloat(suave, 'f', -1, 64), func(v string) {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			ponerSuave(n)
		}
	})
	return []fyne.CanvasObject{
		CampoRotulado(p.T("format.effect.glow"), cuanto, tinta), CampoRotulado(p.T("slides.softEdges"), bordes),
	}
}

// reflejos son REFLEJOS: corto, medio y entero, pegado o separado.
var reflejos = []string{"35 0", "55 0", "90 0", "35 4", "55 4", "90 4", "35 8", "55 8", "90 8"}

// Reflejo es el de una imagen o una forma.
func (p PanelObjeto) Reflejo(actual string, poner func(string)) fyne.CanvasObject {
	actual = escena.SanearReflejo(actual)
	valores := reflejos
	if actual != "" && !slices.Contains(valores, actual) {
		valores = append([]string{actual}, valores...)
	}
	ops := append(make([]Opcion, 0, 1+len(valores)), Opcion{Valor: "", Rotulo: p.T("sheet.border.none")})
	for _, v := range valores {
		r, _ := escena.LeerReflejo(v)
		rotulo := strconv.Itoa(r.Parte) + "\u00a0%"
		if r.Distancia > 0 {
			rotulo += " · " + strconv.Itoa(r.Distancia) + " px"
		}
		ops = append(ops, Opcion{Valor: v, Rotulo: rotulo})
	}
	return CampoRotulado(p.T("slides.reflection"), p.Selector(p.T("slides.reflection"), ops, actual, poner))
}

// interiores son INTERIORES: la esquina o el lado que se oscurece, con su nombre.
var interiores = [][2]string{
	{"5 4 45", "pdf.dialog.capas.position.topLeft"},
	{"5 4 90", "pdf.dialog.capas.position.topCenter"},
	{"5 4 135", "pdf.dialog.firmar.posicion.arribaDerecha"},
	{"5 4 0", "image.align.left"},
	{"9 0 0", "image.align.center"},
	{"5 4 180", "image.align.right"},
	{"5 4 315", "pdf.dialog.firmar.posicion.abajoIzquierda"},
	{"5 4 270", "pdf.dialog.firmar.posicion.abajoCentro"},
	{"5 4 225", "pdf.dialog.firmar.posicion.abajoDerecha"},
}

// Interior es la sombra interior de una imagen o una forma.
func (p PanelObjeto) Interior(actual string, poner func(string)) fyne.CanvasObject {
	actual = escena.SanearInterior(actual)
	ops := []Opcion{{Valor: "", Rotulo: p.T("sheet.border.none")}}
	if i, ok := escena.LeerInterior(actual); ok && !slices.ContainsFunc(interiores, func(v [2]string) bool { return v[0] == actual }) {
		ops = append(ops, Opcion{Valor: actual, Rotulo: strconv.Itoa(i.Distancia) + " px · " + strconv.Itoa(i.Grados) + "°"})
	}
	for _, v := range interiores {
		ops = append(ops, Opcion{Valor: v[0], Rotulo: p.T(v[1])})
	}
	return CampoRotulado(p.T("slides.innerShadow"), p.Selector(p.T("slides.innerShadow"), ops, actual, poner))
}

// biseles son BISELES.
var biseles = []string{"circle 3", "circle 6", "circle 12", "angle 3", "angle 6", "angle 12"}

// Bisel es el de una imagen o una forma.
func (p PanelObjeto) Bisel(actual string, poner func(string)) fyne.CanvasObject {
	actual = escena.SanearBisel(actual)
	valores := biseles
	if actual != "" && !slices.Contains(valores, actual) {
		valores = append([]string{actual}, valores...)
	}
	ops := append(make([]Opcion, 0, 1+len(valores)), Opcion{Valor: "", Rotulo: p.T("sheet.border.none")})
	for _, v := range valores {
		b, _ := escena.LeerBisel(v)
		clase := p.T("slides.bevel.round")
		if b.Recto {
			clase = p.T("slides.bevel.flat")
		}
		ops = append(ops, Opcion{Valor: v, Rotulo: clase + " · " + strconv.Itoa(b.Ancho) + " px"})
	}
	return CampoRotulado(p.T("slides.bevel"), p.Selector(p.T("slides.bevel"), ops, actual, poner))
}

// Recorte es lo que se quita a la imagen por cada lado, en %, y el botón que lo deshace.
func (p PanelObjeto) Recorte(actual func() dibujo.Recorte, recortar func(dibujo.Recorte)) []fyne.CanvasObject {
	var campos [4]*CampoCorto
	lados := []struct {
		clave, flecha string
		de            func(*dibujo.Recorte) *float64
	}{
		{"image.crop.top", "↑", func(r *dibujo.Recorte) *float64 { return &r.T }},
		{"image.crop.right", "→", func(r *dibujo.Recorte) *float64 { return &r.R }},
		{"image.crop.bottom", "↓", func(r *dibujo.Recorte) *float64 { return &r.B }},
		{"image.crop.left", "←", func(r *dibujo.Recorte) *float64 { return &r.L }},
	}
	var quitar *BotonPanel
	valor := func(k int) string {
		r := actual()
		return p.Numero(dibujo.Redondo(*lados[k].de(&r)*1000) / 10)
	}
	poner := func(r dibujo.Recorte) {
		recortar(r)
		for k := range campos { // recortar mucho por un lado estrecha también el de enfrente
			campos[k].Poner(valor(k))
		}
		quitar.Inerte = p.SoloLectura || actual() == dibujo.Recorte{}
		quitar.Refresh()
	}
	controles := make([]fyne.CanvasObject, len(lados))
	for k, l := range lados {
		campos[k] = p.CampoCorto(p.T(l.clave), "0", valor(k), tema.Espacio(12), false, func(s string) (string, bool) {
			n, ok := NumeroEscrito(s)
			if !ok {
				return "", false
			}
			r := actual()
			*l.de(&r) = min(max(n, 0), 90) / 100
			poner(r)
			return valor(k), true
		})
		controles[k] = CampoRotulado(l.flecha, campos[k].Campo)
	}
	quitar = NuevoBotonPanel(iconos.EdRecorte, p.T("image.crop.reset"), p.T("image.crop.reset"),
		func() { poner(dibujo.Recorte{}) })
	quitar.Inerte = p.SoloLectura || actual() == dibujo.Recorte{}
	return []fyne.CanvasObject{CampoRotulado(p.T("image.crop.percent"), controles...), quitar}
}

// Correcciones son el brillo y el contraste de una imagen, de −100 a 100, su recolorear y el botón que
// las quita (`CorreccionesImagen.tsx`). `poner` recibe el texto que se guarda (escena.Correccion).
func (p PanelObjeto) Correcciones(tono string, poner func(string)) []fyne.CanvasObject {
	c, _ := escena.LeerCorreccion(tono)
	var campos [2]*CampoCorto
	var quitar *BotonPanel
	lados := []struct {
		clave string
		v     *int
	}{{"image.tone.brightness", &c.Brillo}, {"image.tone.contrast", &c.Contraste}}
	alDia := func() {
		c, _ = escena.LeerCorreccion(c.String())
		poner(c.String())
		quitar.Inerte = p.SoloLectura || c == escena.Correccion{}
		quitar.Refresh()
	}
	objs := make([]fyne.CanvasObject, 0, 4)
	for i, l := range lados {
		campos[i] = p.CampoCorto(p.T(l.clave), "0", strconv.Itoa(*l.v), tema.Espacio(14), false, func(s string) (string, bool) {
			n, ok := NumeroEscrito(s)
			if !ok {
				return "", false
			}
			*l.v = int(min(max(dibujo.Redondo(n), -100), 100))
			alDia()
			return strconv.Itoa(*l.v), true
		})
		objs = append(objs, CampoRotulado(p.T(l.clave), campos[i].Campo))
	}
	recolorear := p.Selector(p.T("image.tone.color"), []Opcion{
		{Valor: "", Rotulo: p.T("image.tone.none")},
		{Valor: "gray", Rotulo: p.T("image.tone.gray")},
		{Valor: "sepia", Rotulo: p.T("image.tone.sepia")},
		{Valor: "mono", Rotulo: p.T("image.tone.mono")},
	}, c.Color, func(v string) {
		c.Color = v
		alDia()
	})
	nombre := p.T("image.tone") + ": " + p.T("image.crop.reset")
	quitar = NuevoBotonPanel(iconos.EdTonoImagen, p.T("image.crop.reset"), nombre, func() {
		c = escena.Correccion{}
		alDia()
		campos[0].Poner("0")
		campos[1].Poner("0")
		recolorear.Valor = ""
		recolorear.Refresh()
	})
	quitar.Inerte = p.SoloLectura || c == escena.Correccion{}
	return append(objs, CampoRotulado(p.T("image.tone.color"), recolorear), quitar)
}

// anchoPanel da a un control el ancho que en la web es un `w-*`.
type anchoPanel struct{ ancho float32 }

func (a *anchoPanel) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(a.ancho, objs[0].MinSize().Height)
}

func (a *anchoPanel) Layout(objs []fyne.CanvasObject, t fyne.Size) { objs[0].Resize(t) }

// PanelEnFila es un panel de una sola fila que se parte: `flex flex-wrap items-center gap-x-4
// gap-y-1 border-t px-3 py-1.5`.
func PanelEnFila(objs ...fyne.CanvasObject) fyne.CanvasObject {
	cuerpo := container.New(&Envuelto{Lados: tema.Espacio(3), Arriba: tema.Espacio(1.5)}, container.New(ui.FilaAuto{
		Hueco: tema.Espacio(4), SaltoFila: tema.Espacio(1.5), Partir: true, Derecha: len(objs),
	}, objs...))
	return container.New(&panelEnvuelto{tope: AltoMaxPanel}, ui.NuevoLiso("surface"), ui.NuevoLiso("border"), container.NewVScroll(cuerpo))
}

// panelEnvuelto es `flex flex-wrap max-h-52 overflow-auto border-t px-3 py-1.5`: tan alto como
// salgan las filas al ancho que haya, hasta el tope.
type panelEnvuelto struct{ tope float32 }

func (l *panelEnvuelto) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return min(AltoEnPanel(objs[2], ancho)+tema.Borde, l.tope)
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

// Envuelto es el contenido desplazable de un panel que se parte en filas: su mínimo es el alto
// a `ancho`, el que le dice el panel antes de medirlo (ver AltoEnPanel).
type Envuelto struct{ ancho, Lados, Arriba float32 }

func (l *Envuelto) util() float32 { return max(l.ancho-2*l.Lados, 1) }

func (l *Envuelto) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(0, ui.AltoA(objs[0], l.util())+2*l.Arriba)
}

func (l *Envuelto) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.ancho = t.Width
	objs[0].Move(fyne.NewPos(l.Lados, l.Arriba))
	objs[0].Resize(fyne.NewSize(l.util(), max(t.Height-2*l.Arriba, 0)))
}

// AnchoNativo es el ancho de un `<select>` sin `w-*`: el de su opción más larga más la
// flecha, los `px-1` y el borde. Medido en el arnés con el español: 82 el de categoría
// («Movimiento») y 100 el de añadir («Añadir efecto…»); los dos son su rótulo + 32.
func AnchoNativo(ops []Opcion) float32 {
	var m float32
	for _, o := range ops {
		m = max(m, ui.Medir(o.Rotulo, tema.TextoXS, ui.Normal).Width)
	}
	return float32(math.Round(float64(m))) + 32
}

// CampoCelda son las medidas del `<input>` de una celda o de un elemento, escrito a
// mano en la web con `border-border rounded-sm border text-xs`.
func CampoCelda(alto, margenX float32) ui.CampoPropio {
	return ui.CampoPropio{
		MargenX: margenX, MargenY: (alto - 2*tema.Borde - tema.TextoXS.Linea) / 2,
		Texto: tema.TextoXS, Borde: "border",
	}
}

// AltoEnPanel es lo que pide una pieza a ese ancho (0, sin saberlo); lo que se desplaza, lo
// que pide su contenido.
func AltoEnPanel(o fyne.CanvasObject, ancho float32) float32 {
	if d, ok := o.(*container.Scroll); ok {
		if c, ok := d.Content.(*fyne.Container); ok && ancho > 0 {
			if en, ok := c.Layout.(*Envuelto); ok {
				en.ancho = ancho
			}
		}
		return d.Content.MinSize().Height
	}
	if ancho > 0 {
		return ui.AltoA(o, ancho)
	}
	return o.MinSize().Height
}

// BotonPanel es el botón de un panel: `text-text-muted hover:bg-bg-subtle rounded-sm`,
// con texto (`h-6 min-h-[24px] gap-1 px-2 text-xs`, icono `sm`) o solo icono (`h-6 w-6`,
// icono `md`), y `disabled:opacity-30`.
//
// Contorno es la variante de «Cerrar patrón»: `h-6 border border-border bg-surface
// text-text hover:bg-bg-subtle`, sin el `min-h-[24px]` (21 de alto).
type BotonPanel struct {
	widget.BaseWidget
	Icono    iconos.Ed
	Texto    string
	Rotulo   string
	AlPulsar func()
	Inerte   bool
	Contorno bool
	encima   bool
	enfocado bool
}

var (
	_ fyne.Tappable     = (*BotonPanel)(nil)
	_ fyne.Focusable    = (*BotonPanel)(nil)
	_ desktop.Hoverable = (*BotonPanel)(nil)
)

func NuevoBotonPanel(i iconos.Ed, texto, rotulo string, alPulsar func()) *BotonPanel {
	b := &BotonPanel{Icono: i, Texto: texto, Rotulo: rotulo, AlPulsar: alPulsar}
	b.ExtendBaseWidget(b)
	return b
}

func (b *BotonPanel) lado() float32 {
	if b.Icono == iconos.EdNinguno {
		return 0
	}
	if b.Texto == "" {
		return 16 // `size="md"`
	}
	return 14 // `size="sm"`
}

// hueco es el `gap-1` entre el icono y el rótulo: sin icono no hay.
func (b *BotonPanel) hueco() float32 {
	if b.Icono == iconos.EdNinguno {
		return 0
	}
	return tema.Espacio(1)
}

// MinSize: con texto, `px-2`, el icono, `gap-1` y el rótulo a 24 de alto; solo icono,
// el `h-6 w-6`. Con el dedo, 44: lo pone `data-suelo-tactil` en la web.
func (b *BotonPanel) MinSize() fyne.Size {
	b.ExtendBaseWidget(b)
	if b.Texto == "" {
		return fyne.NewSquareSize(ui.SueloTactil(LadoBotonFila))
	}
	ancho := 2*tema.Espacio(2) + b.lado() + b.hueco() + ui.Medir(b.Texto, tema.TextoXS, ui.Normal).Width
	if b.Contorno {
		return fyne.NewSize(ui.SueloTactil(ancho+2*tema.Borde), ui.SueloTactil(tema.Espacio(6)))
	}
	return fyne.NewSize(ui.SueloTactil(ancho), ui.SueloTactil(AltoBotonPanel))
}

func (b *BotonPanel) Tapped(*fyne.PointEvent) {
	if !b.Inerte && b.AlPulsar != nil {
		b.AlPulsar()
	}
}

func (b *BotonPanel) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *BotonPanel) MouseMoved(*desktop.MouseEvent) {}
func (b *BotonPanel) MouseOut()                      { b.encima = false; b.Refresh() }
func (b *BotonPanel) FocusGained()                   { b.enfocado = true; b.Refresh() }
func (b *BotonPanel) FocusLost()                     { b.enfocado = false; b.Refresh() }
func (b *BotonPanel) Enfocado() bool                 { return b.enfocado }
func (b *BotonPanel) TypedRune(r rune) {
	if r == ' ' {
		b.Tapped(nil)
	}
}

func (b *BotonPanel) TypedKey(ev *fyne.KeyEvent) {
	if ui.SubirEscape(b, ev) { // Escape y «atrás» son del diálogo de encima
		return
	}
	if ev.Name == fyne.KeyReturn || ev.Name == fyne.KeyEnter {
		b.Tapped(nil)
	}
}

func (b *BotonPanel) AccessibilityLabel() string             { return b.Rotulo }
func (b *BotonPanel) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

func (b *BotonPanel) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &botonPanelRenderer{
		b:     b,
		aro:   ui.NuevoAro(tema.RadioSM, ui.SinHueco, v),
		caja:  ui.NuevaCaja(color.NRGBA{}, bordeContorno(b.Contorno, v), tema.RadioSM),
		texto: ui.Texto(b.Texto, tema.TextoXS, ui.Normal, tema.Color("text-muted", v)),
	}
	if b.Icono != iconos.EdNinguno { // el catálogo no tiene ruta para «ninguno»
		r.glifo = iconos.TrazoEd(b.Icono, b.lado(), "text-muted", v)
	}
	r.Refresh()
	return r
}

type botonPanelRenderer struct {
	b     *BotonPanel
	aro   *ui.Aro
	caja  *ui.Caja
	glifo *iconos.Dibujo // nil sin icono
	texto *canvas.Text
}

func (r *botonPanelRenderer) MinSize() fyne.Size { return r.b.MinSize() }
func (r *botonPanelRenderer) Objects() []fyne.CanvasObject {
	objs := append(r.aro.Objetos(), r.caja.Objetos()...)
	if r.glifo != nil {
		objs = append(objs, r.glifo.Objeto())
	}
	return append(objs, r.texto)
}
func (r *botonPanelRenderer) Destroy() {}

func (r *botonPanelRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	l := r.b.lado()
	x := tema.Espacio(2)
	if r.b.Contorno {
		x += tema.Borde
	}
	if r.b.Texto == "" {
		x = (t.Width - l) / 2
	}
	if r.glifo != nil {
		r.glifo.Colocar(x, (t.Height-l)/2, l)
	}
	ui.ColocarTexto(r.texto, tema.TextoXS, x+l+r.b.hueco(), (t.Height-tema.TextoXS.Linea)/2)
}

func (r *botonPanelRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := color.NRGBA{}
	if r.b.encima && !r.b.Inerte {
		fondo = tema.Color("bg-subtle", v)
		if r.b.Texto == "" {
			fondo = tema.Color("selected", v) // `hover:bg-selected` en los de fila
		}
	}
	tinta, borde := tema.Color("text-muted", v), color.NRGBA{}
	if r.b.Contorno {
		tinta, borde = tema.Color("text", v), tema.Color("border", v)
		if !r.b.encima {
			fondo = tema.Color("surface", v)
		}
	}
	if r.b.Inerte {
		tinta.A = uint8(float32(tinta.A) * 0.3)
	}
	r.caja.Pintar(fondo, borde)
	if r.glifo != nil {
		r.glifo.TenirCon(tinta)
	}
	r.texto.Color = tinta
	r.texto.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.b.enfocado)
	r.Layout(r.b.Size())
}

// bordeContorno es el borde con el que nace la caja del botón: `ui.Caja` decide al nacer
// si lo pinta, así que el de «Contorno» tiene que llevarlo desde el principio.
func bordeContorno(contorno bool, v tema.Variante) color.NRGBA {
	if contorno {
		return tema.Color("border", v)
	}
	return color.NRGBA{}
}
