// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"math"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	_ "golang.org/x/image/webp" // las que el navegador sabe abrir con `accept="image/*"`

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/editor/docus"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// # La pestaña «Insertar» de una presentación
//
// Es `InsertarTab` con `ctx.kind === 'presentation'`, grupo a grupo y en su orden:
// Tabla · Imagen · Formas · Conectores · Gráfico · SmartArt · Multimedia · Enlace ·
// Elementos · Bloques · Comentario. Gráfico es el mismo `NuevoGrafico` de la mini-barra (en
// Docus vive en Insertar y aquí se busca ahí). Multimedia abre su panel (`medios.go`) y
// Comentario pregunta el texto, como en «Revisar».
//
// La tabla, el enlace, la línea, el salto y el símbolo se escriben en el CURSOR de la
// caja de texto que se está escribiendo (el `exec` de la web): los hace su folio, con los
// paneles comunes de los editores. Sin caja abierta se ven encendidos y no hacen nada,
// como en la web.

// cuerpoInsertar es la banda de «Insertar».
func (e *Editor) cuerpoInsertar(c *editor.Contexto) fyne.CanvasObject {
	ro := c.SoloLectura
	boton := func(i iconos.Ed, rotulo string, inerte bool, f func()) *editor.BotonCinta {
		b := editor.NuevoBotonCinta(i, rotulo, f)
		b.Inerte = inerte || ro
		return b
	}
	mandar := func(cmd editor.Comando) func() { return func() { c.Mandar(cmd, "") } }
	emergente := func(i iconos.Ed, clave string, cuerpo func(cerrar func()) fyne.CanvasObject) *editor.BotonCinta {
		b := editor.NuevoBotonEmergente(i, c.Traducir(clave), cuerpo)
		b.Inerte = ro
		return b
	}
	formas := make([]fyne.CanvasObject, len(editor.FormasUI), len(editor.FormasUI)+1)
	for k, f := range editor.FormasUI {
		formas[k] = boton(f.Icono, c.Traducir(f.Clave), false, func() { e.NuevaForma(f.ID) })
	}
	formas = append(formas, editor.NuevoBotonGaleria(c, iconos.EdChevronAbajo, "slides.shape.more",
		editor.GaleriaFormas{Rotulo: "slides.insert.shape", Hueco: "name", Inerte: ro, AlElegir: e.NuevaForma}))
	conectores := make([]fyne.CanvasObject, len(conectoresUI))
	for k, cn := range conectoresUI {
		conectores[k] = boton(cn.Icono, c.Traducir(cn.Clave), false, func() { e.NuevoConector(cn.ID) })
	}
	smart := make([]fyne.CanvasObject, len(disposicionesSmartUI))
	for k, d := range disposicionesSmartUI {
		smart[k] = boton(d.Icono, c.Traducir(d.Clave), false, func() { e.NuevoDiagrama(d.ID) })
	}
	medio := editor.NuevoBotonCinta(iconos.EdVideo, c.Traducir("insert.media"), nil)
	medio.AlPulsar = func() { e.abrirMedio(medio) }
	medio.Inerte = c.SoloLectura
	grupos := []fyne.CanvasObject{
		editor.NuevoGrupo(c.Traducir("settings.table"), emergente(iconos.EdTabla, "insert.table", func(cerrar func()) fyne.CanvasObject {
			return editor.NuevoPanelTabla(c, func(filas, cols int, cabecera bool) {
				cerrar()
				valor := strconv.Itoa(filas) + "x" + strconv.Itoa(cols)
				if cabecera {
					valor += "h"
				}
				c.Mandar(editor.InsertarTabla, valor)
			})
		})),
		editor.SeparadorGrupos(),
	}
	if f := e.Folio(); f != nil && f.Formato().EnTabla {
		// Con el cursor dentro de una tabla, sus herramientas (`fmt.inTable`).
		grupos = append(grupos, docus.GrupoTabla(c, f, true), editor.SeparadorGrupos())
	}
	comentario := editor.NuevoBotonCinta(iconos.EdComentarioNuevo, c.Traducir("insert.comment"), c.NuevoComentario)
	comentario.Inerte = c.NuevoComentario == nil || c.SinRed // comentar no es escribir
	grupos = append(grupos,
		editor.NuevoGrupo(c.Traducir("slides.box.image"),
			boton(iconos.EdImagen, c.Traducir("insert.image"), e.ElegirImagen == nil, e.pedirImagen)),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("blocks.shapes"), formas...),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("group.connectors"), conectores...),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("blocks.chart"),
			boton(iconos.EdGrafico, c.Traducir("data.chart.insert"), false, e.NuevoGrafico)),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("smartart.title"), smart...),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("group.media"), medio),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("group.link"), emergente(iconos.EdEnlace, "insert.link", func(cerrar func()) fyne.CanvasObject {
			seleccion := ""
			if f := e.Folio(); f != nil {
				seleccion = f.TextoSeleccionado()
			}
			return editor.NuevoPanelEnlace(c, seleccion, func(href, texto string) {
				cerrar()
				c.Mandar(editor.InsertarEnlace, href+"\n"+texto)
			})
		})),
		editor.SeparadorGrupos(),
		editor.NuevoGrupo(c.Traducir("group.elements"),
			boton(iconos.EdSeparador, c.Traducir("insert.horizontalRule"), false, mandar(editor.InsertarRegla)),
			boton(iconos.EdSaltoPagina, c.Traducir("insert.pageBreak"), false, mandar(editor.SaltoPagina)),
			boton(iconos.EdEcuacion, c.Traducir("insert.equation"), false, e.Ecuacion),
			emergente(iconos.EdSimbolo, "insert.symbol", func(cerrar func()) fyne.CanvasObject {
				return editor.NuevoPanelSimbolos(c, func(s string) {
					cerrar()
					c.Mandar(editor.InsertarTexto, s)
				})
			})),
		editor.SeparadorGrupos(),
	)
	// Los bloques reutilizables de Sytue y de la organización.
	if c.Bloques != nil {
		grupos = append(grupos, c.Bloques.Grupo(c), editor.SeparadorGrupos())
	}
	return editor.Grupos(append(grupos, editor.NuevoGrupo(c.Traducir("group.comment"), comentario))...)
}

// conectoresUI son CONNECTOR_KINDS_UI.
var conectoresUI = []struct {
	ID, Clave string
	Icono     iconos.Ed
}{
	{"straight", "slides.connector.straight", iconos.EdConRecto},
	{"elbow", "slides.connector.elbow", iconos.EdConCodo},
	{"curved", "slides.connector.curved", iconos.EdConCurvo},
}

// empujarCaja es `pushBox`: la caja al final de lo que se edita —la diapositiva activa
// o el patrón— y elegida.
func (e *Editor) empujarCaja(c Caja) {
	e.cambiar(func() {
		if e.m.disenoEn(e.objetivo()) != nil || e.m.listaCajas(e.objetivo(), true) != nil {
			e.m.cambiarCajas(e.objetivo(), true, func(cs []Caja) []Caja { return append(cs, c) })
			e.sel, e.extra = c.ID, nil
		}
	}, true)
}

// NuevaForma es `addShapeBox`: centrada, las lineales finas y el resto de 30 × 36.
func (e *Editor) NuevaForma(forma string) {
	lineal := forma == "line" || forma == "arrow"
	c := Caja{ID: uuid(), Tipo: "shape", Forma: forma, X: 35, Y: 32, W: 30, H: 36, Relleno: dibujo.RellenoForma, Trazo: dibujo.TrazoForma}
	if lineal {
		c.Y, c.H = 47, 6
	}
	if escena.DeCatalogo(forma) {
		ancho, alto := float64(AnchoEscenario)/100, float64(e.m.AltoEscenario())/100
		w, h := escena.CajaDeForma(forma, c.W*ancho, c.H*alto)
		c.W, c.H = w/ancho, h/alto
		c.X, c.Y = 50-c.W/2, 50-c.H/2
	}
	if escena.SoloLineas(forma) {
		c.Relleno = "transparent"
	}
	e.empujarCaja(c)
}

// NuevoDiagrama es `addSmartArtBox`, con los elementos de arranque de su disposición en
// el idioma de la sesión, y abre su panel.
func (e *Editor) NuevoDiagrama(disp string) {
	if e.soloTextoEnDiseno() {
		return
	}
	e.abajo = abajoSmart
	e.empujarCaja(Caja{ID: uuid(), Tipo: "smartart", X: 14, Y: 12, W: 72, H: 72, Diagrama: &Diagrama{
		Disposicion: disp, Elementos: e.elementosDeArranque(disp),
	}})
}

// elementosDeArranque es `defaultSmartArtItems`: la jerarquía nace con una raíz y dos
// hijos para que se vea el árbol de inmediato.
func (e *Editor) elementosDeArranque(disp string) []Elemento {
	n := func(clave string, cuantos int) []Elemento {
		out := make([]Elemento, cuantos)
		for i := range out {
			out[i].Texto = e.ctx.Traducir(clave, map[string]any{"n": i + 1})
		}
		return out
	}
	switch disp {
	case "process":
		return n("slides.smartart.sample.step", 3)
	case "cycle":
		return n("slides.smartart.sample.phase", 4)
	case "hierarchy":
		uno := 1.0
		return []Elemento{
			{Texto: e.t("slides.smartart.sample.root")},
			{Texto: e.ctx.Traducir("slides.smartart.sample.team", map[string]any{"n": 1}), Nivel: &uno},
			{Texto: e.ctx.Traducir("slides.smartart.sample.team", map[string]any{"n": 2}), Nivel: &uno},
		}
	}
	return n("slides.smartart.sample.item", 3)
}

// NuevoConector es `addConnector`: entre las dos primeras cajas elegidas o, si no las
// hay, suelto en el centro, siempre con punta al final. En el patrón no hace nada: los
// conectores son de las diapositivas.
func (e *Editor) NuevoConector(tipo string) {
	if e.soloTextoEnDiseno() || e.patron {
		return
	}
	elegidas := e.explicita()
	c := Conector{ID: uuid(), Trazado: tipo}
	verdad := true
	c.PuntaFin = &verdad
	if len(elegidas) >= 2 {
		c.Desde, c.Hasta = Extremo{Caja: elegidas[0]}, Extremo{Caja: elegidas[1]}
	} else {
		x0, y0, x1, y1 := 28.0, 42.0, 64.0, 62.0
		c.Desde, c.Hasta = Extremo{X: &x0, Y: &y0}, Extremo{X: &x1, Y: &y1}
	}
	e.cambiar(func() {
		d := &e.m.Diapos[e.activa]
		d.Conectores = append(d.Conectores, c)
		e.sel, e.extra, e.selCon = "", nil, c.ID
	}, true)
}

// pedirImagen abre el selector de imágenes de quien monta el editor (el del sistema) y pone la
// elegida en una caja nueva.
func (e *Editor) pedirImagen() { e.elegirImagen(e.NuevaImagen) }

// NuevaImagen es `addImageBox`: con el 40 % de ancho (y 70 % de alto como mucho),
// centrada y con su aspecto, si el modelo entero sigue cabiendo en un guardado.
func (e *Editor) NuevaImagen(src string) {
	img, ok := dibujo.Imagen(src)
	if !ok {
		return
	}
	b := img.Bounds()
	x, y, w, h := RectImagen(b.Dx(), b.Dy(), float64(e.m.AltoEscenario()))
	c := Caja{ID: uuid(), Tipo: "image", X: x, Y: y, W: w, H: h, Src: src}
	if !e.cabeCaja(c) {
		e.avisar("slides.msg.imageTooBig", "slides.msg.imageTooBig.detail")
		return
	}
	e.empujarCaja(c)
}

// RectImagen es `imageBoxRect`: el encuadre inicial en % del lienzo.
func RectImagen(nw, nh int, sh float64) (x, y, w, h float64) {
	w = 40
	h = w * (float64(nh) / math.Max(1, float64(nw))) * float64(AnchoEscenario) / sh
	if h > 70 {
		w, h = w*70/h, 70
	}
	w, h = math.Max(4, w), math.Max(4, h)
	return (100 - w) / 2, (100 - h) / 2, w, h
}

// cabeCaja dice si el modelo, con `c` añadida a lo que se edita, sigue cabiendo en un
// guardado (`modelWithBoxes` y MODEL_MAX_CHARS de la web).
func (e *Editor) cabeCaja(c Caja) bool {
	return e.cabeCon(func(m *Modelo) {
		m.cambiarCajas(e.objetivo(), true, func(cs []Caja) []Caja { return append(slices.Clone(cs), c) })
	})
}

// cabeCon dice si el modelo seguiría cabiendo en un guardado tras `cambio`, que se prueba
// en una copia superficial: las listas que cambia se clonan, el resto se comparte.
func (e *Editor) cabeCon(cambio func(*Modelo)) bool {
	prueba := *e.m
	prueba.Diapos = append([]Diapo(nil), e.m.Diapos...)
	if e.m.Patron != nil {
		copia := *e.m.Patron
		copia.Disenos = slices.Clone(e.m.Patron.Disenos)
		prueba.Patron = &copia
	}
	cambio(&prueba)
	return prueba.cabe()
}
