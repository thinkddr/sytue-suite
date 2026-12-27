// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"maps"
	"math"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

/*
Lo que se les hace a las imágenes y a las formas elegidas de una página, igual con la
herramienta de imágenes que con la de objetos (`ElegidosEnPagina.tsx` y `objetosDePagina.ts` de
la web). Varias cambian como si fueran una: un escaneo puede venir en tiras. Cómo se eligen lo
dice cada herramienta.
*/

// ObjetoPuesto es una imagen o una forma de una página (`ObjetoDePagina` del motor).
type ObjetoPuesto struct {
	ID string `json:"id"`
	// Tipo es «forma» o «degradado»; una imagen no lo lleva.
	Tipo string `json:"tipo"`
	// Pagina va desde cero, y Rect es la caja de lo que se ve de ella.
	Pagina int  `json:"pagina"`
	Rect   Rect `json:"rect"`
	// Torcida: ni derecha ni a escuadra, y estirarla de un lado solo la deforma.
	Torcida bool `json:"torcida"`
	// Repetida: está también en otras páginas. De una forma no se dice.
	Repetida bool `json:"repetida"`
	// Fija: no se puede sacar de donde está, ni ponerla delante o detrás.
	Fija bool `json:"fija"`
	// RecortadaConTexto: fija por estar recortada con letras (Tr 4..7); admite estrechar
	// Recorte y cambiar Opacidad sin sacar el objeto de su sitio.
	RecortadaConTexto bool `json:"recortada_con_texto,omitempty"`
	// Relleno y Trazo son sus colores, «#rrggbb», o «motivo» si se pinta con un dibujo; vacíos,
	// no los lleva. Grosor es el de su línea, en puntos.
	Relleno string  `json:"relleno"`
	Trazo   string  `json:"trazo"`
	Grosor  float64 `json:"grosor"`
	// Opacidad, de 0 a 1; sin ella, no deja ver nada de lo de debajo.
	Opacidad *float64 `json:"opacidad"`
	// Entera es la caja que tendría sin los recortes que le tapan una parte; sin ella, se ve entero.
	Entera *Rect `json:"entera"`
	// Trazado son los pasos del trazado de una forma editable (hasta 200), en puntos de la página.
	Trazado []motor.SegmentoDeTrazado `json:"trazado,omitempty"`
}

func (o ObjetoPuesto) enPagina() int { return o.Pagina }
func (o ObjetoPuesto) suID() string  { return o.ID }

const (
	tipoForma     = "forma"
	tipoDegradado = "degradado"
)

// nombresDeObjeto son las claves de cómo se llama cada uno, seguido de su número.
var nombresDeObjeto = map[string]string{
	"": "slides.box.image", tipoForma: "slides.box.shape", tipoDegradado: "pdf.objects.shading",
}

// objetosDelVisor es lo que una de las dos herramientas sabe de los del documento que se mira.
type objetosDelVisor struct {
	puestosDelVisor[ObjetoPuesto]
	// enTodas: el cambio va a todas las páginas donde está igual. enTodasAlLeer, que seguía así
	// al guardarlo.
	enTodas, enTodasAlLeer bool
	// recortando: del elegido se mueve lo que se ve de él, y no él, hasta elegir otro.
	recortando, recortandoAlLeer bool
	// editandoPuntos: de la forma elegida se mueven sus vértices y tiradores Bézier.
	editandoPuntos, editandoPuntosAlLeer bool
	// foco es el último que tuvo el teclado, contado desde uno, en la página enFoco.
	foco, enFoco int
}

// losDeLaHerramienta son los de la que se tiene en la mano.
func (p *Pantalla) losDeLaHerramienta() *objetosDelVisor {
	if p.barra.Herramienta == EditarObjetos {
		return &p.objetos
	}
	return &p.puestas
}

// puedeEditarPuntos dice si la selección admite editar los puntos de su trazado.
func puedeEditarPuntos(suyos []ObjetoPuesto) bool {
	return len(suyos) == 1 && suyos[0].Tipo == tipoForma && !suyos[0].Fija && len(suyos[0].Trazado) > 0
}

// trasElCambio dice qué puestos ocupan tras el cambio las que ocupaban `puestos` de `total`, y
// cuántas quedan. El orden es el de pintado: solo cambia al llevarlas al frente o al fondo.
func trasElCambio(puestos []int, total int, cambio map[string]any, sustituye bool) ([]int, int) {
	if cambio["quitar"] == true {
		return nil, total - len(puestos)
	}
	quedan := slices.Sorted(slices.Values(puestos))
	if sustituye {
		quedan = quedan[:1] // la nueva ocupa el sitio de todas las elegidas
	}
	hay := total - len(puestos) + len(quedan)
	for i := range quedan {
		switch cambio["orden"] {
		case "frente":
			quedan[i] = hay - len(quedan) + i
		case "fondo":
			quedan[i] = i
		}
	}
	return quedan, hay
}

// seguirConLosObjetos vuelve a elegir lo que se acaba de cambiar, y le devuelve el teclado; si
// se ha quitado, se lo da al que venía detrás.
func (p *Pantalla) seguirConLosObjetos(v *objetosDelVisor) {
	e, _, leida := v.reencontrar()
	if !leida {
		return
	}
	p.elegirObjetos(v, e)
	v.enTodas = v.enTodasAlLeer && len(e.ids) > 0
	if v.recortandoAlLeer && len(e.ids) == 1 {
		p.recortarObjeto(v, true)
	} else if v.editandoPuntosAlLeer && len(e.ids) == 1 {
		if suyos, _ := v.ahora(e); puedeEditarPuntos(suyos) {
			p.editarPuntosObjeto(v, true)
		}
	}
	if len(e.ids) == 0 {
		p.zonaEnfocada, p.marcoEnfocado = p.marcoEnfocado, false
	}
}

func (p *Pantalla) elegirObjetos(v *objetosDelVisor, e elegidos) {
	if v.elegidas.son(e) {
		return
	}
	antes := map[string]bool{}
	if v.elegidas.pagina == e.pagina {
		for _, id := range v.elegidas.ids {
			antes[id] = true
		}
	}
	v.enTodas = v.enTodas && slices.ContainsFunc(e.ids, func(id string) bool { return antes[id] })
	v.elegidas, v.recortando, v.editandoPuntos = e, false, false
	if _, puestos := v.ahora(e); len(puestos) > 0 {
		v.foco, v.enFoco = slices.Min(puestos)+1, e.pagina
	}
	p.ponerMarcos()
}

// recortarObjeto empieza a recortar el elegido, o lo deja.
func (p *Pantalla) recortarObjeto(v *objetosDelVisor, si bool) {
	v.recortando = si
	if si {
		v.editandoPuntos = false
	}
	p.ponerMarcos()
}

// editarPuntosObjeto empieza a mover los puntos del trazado de la forma elegida, o lo deja.
func (p *Pantalla) editarPuntosObjeto(v *objetosDelVisor, si bool) {
	v.editandoPuntos = si
	if si {
		v.recortando = false
	}
	p.ponerMarcos()
}

// pulsarObjeto lo elige; con `sumar`, junto a los que hubiera, o lo quita de ellos.
func (p *Pantalla) pulsarObjeto(v *objetosDelVisor, h *Hoja, id string, sumar bool) {
	if p.Trabajando {
		return
	}
	e := elegidos{pagina: h.pagina.Numero - 1, ids: []string{id}}
	if sumar {
		e = v.elegidas.con(e.pagina, id)
	}
	p.elegirObjetos(v, e)
	h.marco.tomarFoco()
}

// zonaDeObjeto es la que recorre el tabulador; con Intro se elige.
func (p *Pantalla) zonaDeObjeto(v *objetosDelVisor, h *Hoja, suyos []ObjetoPuesto, k int) *enlaceHoja {
	o := suyos[k]
	z := nuevoEnlaceHoja(Enlace{Pagina: o.Pagina, Rect: o.Rect}, p.nombreDeObjeto(suyos, k), func() {
		p.pulsarObjeto(v, h, o.ID, p.sumando())
	})
	z.papel = h.papel
	return z
}

// nombreDeObjeto es cómo se anuncia: cada clase lleva su cuenta.
func (p *Pantalla) nombreDeObjeto(todos []ObjetoPuesto, k int) string {
	n := 0
	for _, o := range todos[:k+1] {
		if o.Tipo == todos[k].Tipo {
			n++
		}
	}
	return p.t(nombresDeObjeto[todos[k].Tipo]) + " " + strconv.Itoa(n)
}

// marcoDeObjetos es el marco de los elegidos si son de esa hoja; nil si no.
func (p *Pantalla) marcoDeObjetos(v *objetosDelVisor, h *Hoja) *marcoMovil {
	e := v.elegidas
	if e.pagina != h.pagina.Numero-1 {
		return nil
	}
	suyos, puestos := v.ahora(e)
	if len(suyos) == 0 {
		return nil
	}
	c := cogible{
		rect: suyos[0].Rect, asas: porEsquinas, proporcion: true, lados: true,
		nombre: p.nombreDeObjeto(v.de[e.pagina], puestos[0]), teclas: p.t("pdf.image.keys"),
		cambiar: func(cambio map[string]any, hecho func(bool)) { p.cambiarObjetos(v, e, cambio, nil, hecho) },
		borrar:  func() { p.cambiarObjetos(v, e, map[string]any{"quitar": true}, nil, nil) },
		abrir:   func() {},
		soltar: func() {
			if v.editandoPuntos {
				p.editarPuntosObjeto(v, false)
				return
			}
			if v.recortando {
				p.recortarObjeto(v, false)
				return
			}
			p.elegirObjetos(v, elegidos{})
			p.enfocarZona() // para seguir desde ahí
		},
	}
	if v == &p.objetos {
		c.teclas = p.t("pdf.objects.keys")
		c.alCoger = func() { h.objetos.Refresh() }
	} else {
		// El marco de varias tapa las que tienen en medio.
		c.pulsar = func(g Gesto) {
			if p.sumando() && p.imagenEn(h, g.Desde) != "" {
				p.gestoSobreImagen(h, g, true, true)
			}
		}
	}
	const seNombran = 3
	for i, o := range suyos[1:] {
		switch {
		case i+1 < seNombran:
			c.nombre += ", " + p.nombreDeObjeto(v.de[e.pagina], puestos[i+1])
		case i+1 == seNombran:
			c.nombre += "…"
		}
		c.rect = juntas(c.rect, o.Rect)
	}
	conRecorteDeTexto := slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.RecortadaConTexto })
	c.quieto = slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Fija })
	if conRecorteDeTexto {
		c.bloqueado = true
		c.borrar = func() {}
	}
	c.lados = !slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Torcida })
	if m := p.marcoModoEspecial(v, h, e, suyos, c); m != nil {
		return m
	}
	return p.nuevoMarco(h, c, p.opcionesDeObjetos(v, e, suyos, c.quieto, func(como string) {
		rects := make([]Rect, len(suyos))
		for i, o := range suyos {
			rects[i] = o.Rect
		}
		p.cambiarObjetos(v, e, map[string]any{"cajas": acomodarRects(h.pagina, rects, como)}, nil, nil)
	}))
}

func (p *Pantalla) marcoModoEspecial(v *objetosDelVisor, h *Hoja, e elegidos, suyos []ObjetoPuesto, c cogible) *marcoMovil {
	if v.editandoPuntos && puedeEditarPuntos(suyos) {
		c.asas = porTrazado
		c.trazado = clonarTrazado(suyos[0].Trazado)
		c.teclas = p.t("pdf.objects.editPointsHint")
		return p.nuevoMarco(h, c, p.opcionesAlEditarPuntos(v))
	}
	if v.recortando && len(suyos) == 1 && (!c.quieto || suyos[0].RecortadaConTexto) {
		c.quieto, c.bloqueado = false, false
		c.entera, c.lados, c.teclas = &suyos[0].Rect, true, p.t("pdf.crop.notRedact")
		if suyos[0].RecortadaConTexto {
			c.teclas = p.t("pdf.objects.textClipNote")
		}
		if suyos[0].Entera != nil && !suyos[0].Fija {
			c.entera = suyos[0].Entera
		}
		return p.nuevoMarco(h, c, p.opcionesAlRecortar(v, e, suyos))
	}
	return nil
}

// aspecto es cómo se pintan las formas elegidas: lo que enseñan y dejan hacer sus controles.
type aspecto struct {
	// relleno y trazo son «#rrggbb»; «no», si ninguna lo lleva; vacíos, si no es un color o no el
	// mismo en todas.
	relleno, trazo string
	// conLinea: alguna la tiene. grosor, vacío si no es el mismo en todas.
	conLinea bool
	grosor   string
	// Quitarlo no deja a ninguna sin nada que ver, que el motor lo rechaza.
	sinRelleno, sinTrazo bool
}

// aspectoDe dice si hay alguna: un degradado no tiene un color que cambiar.
func aspectoDe(elegidos []ObjetoPuesto) (a aspecto, hay bool) {
	// El color nuevo es solo para las que ya lo llevan, así que el que se enseña es el de esas.
	var rellenos, trazos []string
	var grosores []float64
	a.sinRelleno, a.sinTrazo = true, true
	for _, f := range elegidos {
		if f.Tipo != tipoForma {
			continue
		}
		hay = true
		if f.Relleno != "" {
			rellenos = append(rellenos, f.Relleno)
			a.sinRelleno = a.sinRelleno && f.Trazo != ""
		}
		if f.Trazo != "" {
			trazos, grosores = append(trazos, f.Trazo), append(grosores, f.Grosor)
			a.sinTrazo = a.sinTrazo && f.Relleno != ""
		}
	}
	comun := func(vs []string) string {
		switch {
		case len(vs) == 0:
			return "no"
		case vs[0] == "motivo" || len(slices.Compact(vs)) > 1:
			return ""
		}
		return vs[0]
	}
	a.sinRelleno, a.sinTrazo = a.sinRelleno && len(rellenos) > 0, a.sinTrazo && len(trazos) > 0
	a.relleno, a.trazo, a.conLinea = comun(rellenos), comun(trazos), len(trazos) > 0
	if grosores = slices.Compact(grosores); len(grosores) == 1 {
		a.grosor = strconv.FormatFloat(math.Round(grosores[0]*100)/100, 'f', -1, 64)
	}
	return a, hay
}

// opacidadDeObjetos es la de los elegidos, en tanto por ciento; vacía si no es la misma en todos.
func opacidadDeObjetos(elegidos []ObjetoPuesto) string {
	hay := make([]float64, len(elegidos))
	for i, o := range elegidos {
		if hay[i] = 100; o.Opacidad != nil {
			hay[i] = math.Round(*o.Opacidad * 100)
		}
	}
	if hay = slices.Compact(hay); len(hay) != 1 {
		return ""
	}
	return strconv.FormatFloat(hay[0], 'f', -1, 64)
}

// recorteDeObjetos son los botones de recortar uno solo y de quitar los recortes que tengan.
func (p *Pantalla) recorteDeObjetos(v *objetosDelVisor, e elegidos, suyos []ObjetoPuesto) []fyne.CanvasObject {
	var fila []fyne.CanvasObject
	if len(suyos) == 1 {
		b := NuevaAccion(p.t("image.crop"), func() {
			if !p.Trabajando {
				p.recortarObjeto(v, !v.recortando)
			}
		})
		b.Escalon, b.Peso, b.Tinta = tema.Texto2XS, ui.Normal, "primary-text"
		p.decirPuesto(b, v.recortando)
		fila = append(fila, altoTactil(b))
	}
	if !slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Fija }) &&
		slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Entera != nil }) {
		fila = append(fila, enlaceBoton(p.t("image.removeCrop"), "primary-text", func() {
			if !p.Trabajando {
				p.cambiarObjetos(v, e, map[string]any{"sin_recorte": true}, nil, nil)
			}
		}))
	}
	return fila
}

// botonEditarPuntos es el conmutador «Editar puntos» de una forma editable con trazado.
func (p *Pantalla) botonEditarPuntos(v *objetosDelVisor) fyne.CanvasObject {
	b := NuevaAccion(p.t("pdf.objects.editPoints"), func() {
		if !p.Trabajando {
			p.editarPuntosObjeto(v, !v.editandoPuntos)
		}
	})
	b.Escalon, b.Peso, b.Tinta = tema.Texto2XS, ui.Normal, "primary-text"
	p.decirPuesto(b, v.editandoPuntos)
	return altoTactil(b)
}

// opcionesAlEditarPuntos: mientras se editan puntos no se le hace nada más. Dice cómo salir.
func (p *Pantalla) opcionesAlEditarPuntos(v *objetosDelVisor) fyne.CanvasObject {
	variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	return enCajaDeOpciones(container.New(ui.Columna{Hueco: tema.Espacio(1)},
		p.enFlujo(tema.Espacio(2), []fyne.CanvasObject{p.botonEditarPuntos(v)}),
		ui.NuevoParrafo(p.t("pdf.objects.editPointsHint"), tema.Texto2XS, ui.Normal, "text-muted", variante).A(20*tema.Rem)))
}

// opcionesAlRecortar: mientras se recorta no se le hace nada más. Dicen en qué se está y cómo salir.
func (p *Pantalla) opcionesAlRecortar(v *objetosDelVisor, e elegidos, suyos []ObjetoPuesto) fyne.CanvasObject {
	variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	nota := "pdf.crop.notRedact"
	if len(suyos) > 0 && suyos[0].RecortadaConTexto {
		nota = "pdf.objects.textClipNote"
	}
	return enCajaDeOpciones(container.New(ui.Columna{Hueco: tema.Espacio(1)},
		p.enFlujo(tema.Espacio(2), p.recorteDeObjetos(v, e, suyos)),
		ui.NuevoParrafo(p.t(nota), tema.Texto2XS, ui.Normal, "text-muted", variante).A(20*tema.Rem)))
}

// rutaRotarIzquierda es el icono de girar en un espejo.
const rutaRotarIzquierda = "M4 12a8 8 0 1 0 2.3-5.7M4 4v4.5h4.5"

// opcionesDeObjetos es lo que se les puede hacer, junto a ellos.
func (p *Pantalla) opcionesDeObjetos(v *objetosDelVisor, e elegidos, suyos []ObjetoPuesto, fijos bool, acomodar func(como string)) fyne.CanvasObject {
	cambiar := func(cambio map[string]any) {
		if !p.Trabajando {
			p.cambiarObjetos(v, e, cambio, nil, nil)
		}
	}
	accion := func(clave, tinta string, f func()) fyne.CanvasObject {
		return enlaceBoton(p.t(clave), tinta, f)
	}
	conCambio := func(clave string, cambio map[string]any) fyne.CanvasObject {
		return accion(clave, "primary-text", func() { cambiar(cambio) })
	}
	controlOpacidad := func() fyne.CanvasObject {
		return container.New(ui.Fila{Hueco: tema.Espacio(1)}, ui.NuevoRotulo(p.t("pdf.opacity"), tema.Texto2XS, ui.Normal, "text"),
			p.numeroDeLoElegido("pdf.opacity", opacidadDeObjetos(suyos), 1, 100, func(n float64) { cambiar(map[string]any{"opacidad": n / 100}) }))
	}
	variante := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	conRecorteDeTexto := slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.RecortadaConTexto })
	if fijos && conRecorteDeTexto {
		fila := []fyne.CanvasObject{
			ui.NuevoParrafo(p.t("pdf.objects.textClipNote"), tema.Texto2XS, ui.Normal, "text-muted", variante).A(20 * tema.Rem),
		}
		if !slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Fija && !o.RecortadaConTexto }) {
			fila = append(fila, controlOpacidad())
		}
		if len(suyos) == 1 {
			fila = append(fila, p.recorteDeObjetos(v, e, suyos)...)
		}
		return enCajaDeOpciones(p.enFlujo(tema.Espacio(2), fila))
	}
	fila := p.pinturaDeObjetos(suyos, cambiar, conCambio)
	conTipo := slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Tipo != "" })
	if fijos {
		clave := "pdf.image.fixed"
		if conTipo {
			clave = "pdf.objects.fixed"
		}
		fila = append(fila, ui.NuevoParrafo(p.t(clave), tema.Texto2XS, ui.Normal, "text-muted", variante).A(20*tema.Rem))
	} else {
		fila = append(append(fila, p.girosDeObjetos(cambiar)...),
			conCambio("slides.order.front", map[string]any{"orden": "frente"}),
			conCambio("slides.order.back", map[string]any{"orden": "fondo"}),
			altoTactil(p.menuDeAcomodo(acomodosSinIgualar, len(suyos), acomodar)),
			controlOpacidad())
		fila = append(fila, p.recorteDeObjetos(v, e, suyos)...)
		if puedeEditarPuntos(suyos) {
			fila = append(fila, p.botonEditarPuntos(v))
		}
	}
	if v == &p.puestas || len(suyos) == 1 && !conTipo {
		fila = append(fila, accion("pdf.edit.imageReplace", "primary-text", func() {
			if !p.Trabajando {
				elegirImagen(p.t("pdf.edit.imageReplace"), func(datos []byte) { p.cambiarObjetos(v, e, nil, datos, nil) })
			}
		}))
	}
	fila = append(p.conElegirVarios(fila), accion("pdf.edit.imageRemove", "danger-text", func() { cambiar(map[string]any{"quitar": true}) }))
	opciones := p.enFlujo(tema.Espacio(2), fila)
	// De una forma no se sabe si está en otras.
	otras := p.Contenido.Total > 1
	if !slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Repetida || o.Tipo != "" && otras }) {
		return enCajaDeOpciones(opciones)
	}
	casilla := nuevaCasillaNativa(p.t("pdf.image.everywhere"), v.enTodas, func(si bool) { v.enTodas = si })
	return enCajaDeOpciones(container.New(ui.Columna{Hueco: tema.Espacio(1)}, opciones, casilla))
}

// altoTactil le da el alto que pide el dedo.
func altoTactil(b *Accion) *Accion {
	b.Alto = ui.SueloTactil(MedidaAccion(b).Height)
	return b
}

// girosDeObjetos son los cuatro botones de girar y voltear.
func (p *Pantalla) girosDeObjetos(cambiar func(map[string]any)) []fyne.CanvasObject {
	icono := func(clave string, i iconos.Icono, cambio map[string]any) *ui.BotonIcono {
		return iconoParaElDedo(i, p.t(clave), func() { cambiar(cambio) })
	}
	izquierda := icono("slides.rotate.left", iconos.Rotar, map[string]any{"giro": -90})
	izquierda.Glifo = iconos.TrazoDeRuta(rutaRotarIzquierda, izquierda.TamIcono, color.NRGBA{A: 255})
	return []fyne.CanvasObject{
		izquierda, icono("slides.rotate.right", iconos.Rotar, map[string]any{"giro": 90}),
		icono("slides.flip.h", iconos.VoltearH, map[string]any{"voltear": "h"}),
		icono("slides.flip.v", iconos.VoltearV, map[string]any{"voltear": "v"}),
	}
}

// maximoGrosor es el mayor que admite el motor, en puntos.
const maximoGrosor = 1000

// pinturaDeObjetos son los colores y el grosor de las formas elegidas.
func (p *Pantalla) pinturaDeObjetos(suyos []ObjetoPuesto, cambiar func(map[string]any), boton func(string, map[string]any) fyne.CanvasObject) []fyne.CanvasObject {
	a, hay := aspectoDe(suyos)
	if !hay {
		if slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Tipo != tipoDegradado }) {
			return nil
		}
		// Así se ve por qué no hay color que cambiar.
		return []fyne.CanvasObject{ui.NuevoRotulo(p.t("pdf.objects.shading"), tema.TextoXS, ui.Normal, "text-muted")}
	}
	fila := []fyne.CanvasObject{p.colorDeObjetos(a.relleno, "format.fillColor", "pdf.fill.none", func(hex string) { cambiar(map[string]any{"relleno": hex}) })}
	if a.sinRelleno {
		fila = append(fila, boton("pdf.fill.none", map[string]any{"relleno": "no"}))
	}
	fila = append(fila, p.colorDeObjetos(a.trazo, "pdf.objects.line", "pdf.objects.noLine", func(hex string) { cambiar(map[string]any{"trazo": hex}) }))
	if a.sinTrazo {
		fila = append(fila, boton("pdf.objects.noLine", map[string]any{"trazo": "no"}))
	}
	if a.conLinea {
		fila = append(fila, p.numeroDeLoElegido("drawing.prop.lineWidth", a.grosor, 0.1, maximoGrosor, func(n float64) { cambiar(map[string]any{"grosor": n}) }))
	}
	return fila
}

// colorDeObjetos es la muestra que abre los colores.
func (p *Pantalla) colorDeObjetos(hex, clave, ninguno string, poner func(string)) fyne.CanvasObject {
	m := p.muestraDeLoElegido(clave, poner)
	m.ensenar(hex, p.t(clave), p.t(ninguno), p.t("pdf.objects.mixed"))
	return p.barra.pista(m, m.muestra.Nombre)
}

// muestraDeLoElegido abre los colores desde el que enseña.
func (p *Pantalla) muestraDeLoElegido(clave string, poner func(string)) *dianaMuestra {
	var d *dianaMuestra
	d = nuevaDianaMuestra(ui.NuevaMuestraColor(color.NRGBA{}, "", func() {
		if p.Trabajando {
			return
		}
		hex := ""
		if d.sin == conColor {
			hex = hexDe(d.muestra.Color)
		}
		p.elegirColor(p.t(clave), hex, poner)
	}))
	d.muestra.Lado = ladoMuestraBarra
	return d
}

// ensenar pone ese color. Si no hay uno, «no» o vacío si no es uno solo, no se enseña ninguno y su
// nombre dice por qué.
func (d *dianaMuestra) ensenar(hex, nombre, ninguno, varios string) {
	tinta, uno := tokens.ParseColor(hex)
	d.sin = conColor
	switch {
	case hex == "no":
		d.sin, nombre = sinColor, nombre+": "+ninguno
	case !uno:
		d.sin, nombre = variosColores, nombre+": "+varios
	}
	if !uno {
		tinta = tema.Color("surface", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	}
	d.muestra.Color, d.muestra.Nombre = tinta, nombre
	d.Refresh()
}

// cambiarObjetos cambia esos, con el fichero si se sustituyen por él, y los deja elegidos como
// queden.
func (p *Pantalla) cambiarObjetos(v *objetosDelVisor, e elegidos, cambio map[string]any, fichero []byte, hecho func(bool)) {
	suyos, puestos := v.ahora(e)
	if len(puestos) == 0 {
		if hecho != nil {
			hecho(false)
		}
		return
	}
	datos := map[string]any{"pagina": e.pagina, "ids": e.ids}
	maps.Copy(datos, cambio)
	if v.enTodas {
		datos["en_todas"] = true
	}
	c := api.PDFCambio{Op: "editar-imagen", Datos: datos}
	mensaje, quitado := "pdf.saved.imageChanged", "pdf.saved.imageRemoved"
	if slices.ContainsFunc(suyos, func(o ObjetoPuesto) bool { return o.Tipo != "" }) {
		mensaje, quitado = "pdf.saved.objectChanged", "pdf.saved.objectRemoved"
	}
	switch {
	case fichero != nil:
		mensaje = "pdf.saved.imageReplaced"
		c.Partes = []api.PDFParte{{Campo: "imagen", Nombre: "imagen", Datos: fichero}}
	case cambio["quitar"] == true:
		mensaje = quitado
	}
	quedan, total := trasElCambio(puestos, len(v.de[e.pagina]), cambio, fichero != nil)
	p.aplicarObjetos(v, c, mensaje, porElegir{pagina: e.pagina, total: total, puestos: quedan}, hecho)
}

func (p *Pantalla) aplicarObjetos(v *objetosDelVisor, c api.PDFCambio, mensaje string, despues porElegir, hecho func(bool)) {
	enTodas := c.Op == "editar-imagen" && v.enTodas
	recortando := c.Op == "editar-imagen" && v.recortando
	editandoPuntos := c.Op == "editar-imagen" && v.editandoPuntos
	p.Aplicar(c, p.t(mensaje), func(bien bool) {
		if bien {
			v.alLeer, v.enTodasAlLeer, v.recortandoAlLeer, v.editandoPuntosAlLeer = &despues, enTodas, recortando, editandoPuntos // el documento nuevo aún se está leyendo
		}
		if hecho != nil {
			hecho(bien)
		}
	})
}
