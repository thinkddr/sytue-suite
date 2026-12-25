// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Comprimir «a medida». Con un documento delante solo salen los ajustes de lo que tiene, con lo
// que pesa; en una acción, que es para muchos, todos menos sacar una fuente por su nombre. Es
// `OptimizarAMedida.tsx` de la web.

var (
	resolucionesDeFoto   = []float64{72, 96, 150, 200, 300}
	resolucionesDeLineas = []float64{150, 200, 300, 400, 600, 1200}
	calidadesDeFoto      = []struct {
		calidad int
		clave   string
	}{
		{0, "pdf.optimize.keep"},
		{95, "pdf.optimize.quality.max"},
		{82, "pdf.optimize.quality.high"},
		{70, "pdf.optimize.quality.medium"},
		{50, "pdf.optimize.quality.low"},
	}
	// rotulosDeDescarte van por lo que dice motor.QueSeDescarta.
	rotulosDeDescarte = map[string]string{
		"miniaturas":     "pdf.optimize.thumbs",
		"destinos":       "pdf.optimize.dests",
		"comentarios":    "pdf.panel.comments",
		"formulario":     "pdf.optimize.fields",
		"acciones":       "pdf.actions.doc.title",
		"enlaces":        "pdf.optimize.links",
		"marcadores":     "pdf.panel.outline",
		"adjuntos":       "pdf.panel.attachments",
		"multimedia":     "pdf.media.title",
		"capas":          "pdf.optimize.layers",
		descarteDeMarcas: "pdf.optimize.tags",
	}
)

// descarteDeMarcas no lleva número: las hay o no las hay.
const descarteDeMarcas = "etiquetas"

// ajustesAMedida es lo elegido y lo que se sabe del documento.
type ajustesAMedida struct {
	motor.OpcionesDeOptimizar
	// hay es nil si no se sabe, y entonces salen todos los ajustes.
	hay             *motor.LoOptimizable
	mirando, mirado bool
	fuentesALaVista bool
}

// comoElNivel es de lo que se parte: lo que hacía el nivel que se deja.
func comoElNivel(nivel string) motor.OpcionesDeOptimizar {
	o := motor.NivelCompresion(nivel).Ajustes()
	o.SoloLetrasUsadas = true
	return o
}

// elegirNivel cambia de nivel; a medida, mira el documento la primera vez.
func (d *dialogoHerramientas) elegirNivel(nivel string) {
	if nivel == string(motor.CompresionAMedida) && nivel != d.nivel {
		d.medida.OpcionesDeOptimizar = comoElNivel(d.nivel)
		d.mirarQueSePuedeOptimizar()
	}
	d.nivel = nivel
	d.a.rehacer()
}

func (d *dialogoHerramientas) mirarQueSePuedeOptimizar() {
	p, m := d.a.p, &d.medida
	if m.mirando || m.mirado || d.a.paso != nil || p.doc == nil {
		return
	}
	m.mirando = true
	doc := p.doc
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var hay motor.LoOptimizable
		err := doc.Leer(ctx, "/pdf/tools", map[string]string{"op": "optimizable"}, &hay)
		fyne.Do(func() {
			defer p.avisarRed()
			if m.mirando, m.mirado = false, true; err == nil {
				m.hay = &hay
			}
			if d.a.abierto() {
				d.a.rehacer()
			}
		})
	}()
}

// medidaVista son los ajustes, uno debajo de otro.
func (d *dialogoHerramientas) medidaVista(ancho float32) []fyne.CanvasObject {
	a, m := d.a, &d.medida
	if m.mirando {
		return []fyne.CanvasObject{container.New(ui.Fila{Hueco: tema.Espacio(2)},
			ui.NuevaRueda(14, "text-muted", varianteDeAhora()), textoDeDialogo(a.t("pdf.working"), ancho-14-tema.Espacio(2)))}
	}
	var clases [3]motor.ImagenesDeUnaClase
	if m.hay != nil {
		clases = [3]motor.ImagenesDeUnaClase{m.hay.Color, m.hay.Gris, m.hay.Lineas}
	}
	partes := make([]fyne.CanvasObject, 0, len(clases)+2)
	for i, x := range []struct {
		clave        string
		ajuste       *motor.AjusteDeImagenes
		resoluciones []float64
		conCalidad   bool
	}{
		{"pdf.optimize.color", &m.Color, resolucionesDeFoto, true},
		{"pdf.optimize.gray", &m.Gris, resolucionesDeFoto, true},
		{"pdf.optimize.line", &m.Lineas, resolucionesDeLineas, false},
	} {
		if m.hay != nil && clases[i].Cuantas == 0 {
			continue
		}
		titulo := a.t(x.clave)
		if m.hay != nil {
			titulo += d.cuantasImagenes(clases[i])
		}
		partes = append(partes, grupoDeAjustes(titulo, ancho, d.ajusteDeImagenes(x.ajuste, a.t(x.clave), x.resoluciones, x.conCalidad, ancho)))
	}
	if letras := d.letrasQueSobran(ancho); len(letras) > 0 {
		partes = append(partes, grupoDeAjustes(a.t("pdf.space.fonts"), ancho, letras...))
	}
	if descartes := d.descartesVista(ancho); len(descartes) > 0 {
		partes = append(partes, grupoDeAjustes(a.t("pdf.optimize.discard"), ancho, descartes...))
	}
	return partes
}

func grupoDeAjustes(titulo string, ancho float32, partes ...fyne.CanvasObject) fyne.CanvasObject {
	return container.New(ui.Columna{Hueco: tema.Espacio(1)}, append([]fyne.CanvasObject{
		ui.NuevoParrafo(titulo, tema.TextoXS, ui.Medio, "text", varianteDeAhora()).A(ancho),
	}, partes...)...)
}

func (d *dialogoHerramientas) bytes(n int) string {
	return i18n.FormatBytes(i18n.Locale(d.a.p.Idioma), float64(n))
}

func (d *dialogoHerramientas) numero(n int) string {
	return i18n.FormatNumber(i18n.Locale(d.a.p.Idioma), float64(n))
}

func (d *dialogoHerramientas) ppp(n float64) string {
	return d.a.p.tv("pdf.press.dpi", i18n.Vars{"n": n})
}

func (d *dialogoHerramientas) cuantasImagenes(x motor.ImagenesDeUnaClase) string {
	dice := " · " + d.numero(x.Cuantas) + " · " + d.bytes(x.Bytes)
	if x.PPP > 0 {
		dice += " · " + d.a.p.tv("pdf.optimize.upTo", i18n.Vars{"dpi": d.ppp(float64(x.PPP))})
	}
	return dice
}

// ajusteDeImagenes son los dos desplegables de una clase. Las de un bit no llevan calidad: no se
// guardan con pérdida.
func (d *dialogoHerramientas) ajusteDeImagenes(x *motor.AjusteDeImagenes, clase string, resoluciones []float64, conCalidad bool, ancho float32) fyne.CanvasObject {
	a, hueco := d.a, tema.Espacio(2)
	mitad := (ancho - hueco) / 2
	desplegable := func(clave string, opciones []string, elegida int, f func(int)) *ui.Selector {
		s := selectorDialogo(opciones, max(elegida, 0), mitad, func(i int) { f(i); a.rehacer() })
		s.Rotulo = a.t(clave) + " · " + clase
		return s
	}
	rotulos := make([]string, 0, 1+len(resoluciones))
	rotulos = append(rotulos, a.t("pdf.optimize.keep"))
	for _, n := range resoluciones {
		rotulos = append(rotulos, d.ppp(n))
	}
	controles := []fyne.CanvasObject{desplegable("pdf.optimize.resolution", rotulos, 1+slices.Index(resoluciones, x.PPP), func(i int) {
		// Al cambiarla ya no vale el umbral de la de antes.
		if x.PPP, x.Desde = 0, 0; i > 0 {
			x.PPP = resoluciones[i-1]
		}
	})}
	if x.PPP > 0 {
		desde := cmp.Or(x.Desde, math.Round(x.PPP*1.5))
		controles = append(controles, notaDialogo(a.p.tv("pdf.optimize.above", i18n.Vars{"dpi": d.ppp(desde)}), mitad))
	}
	dos := []fyne.CanvasObject{etiquetado(a.t("pdf.optimize.resolution"), mitad, controles...)}
	if conCalidad {
		rotulos, elegida := make([]string, len(calidadesDeFoto)), 0
		for i, c := range calidadesDeFoto {
			if rotulos[i] = a.t(c.clave); c.calidad == x.Calidad {
				elegida = i
			}
		}
		dos = append(dos, etiquetado(a.t("pdf.optimize.quality"), mitad,
			desplegable("pdf.optimize.quality", rotulos, elegida, func(i int) { x.Calidad = calidadesDeFoto[i].calidad })))
	}
	return container.New(ui.Rejilla{Fijas: 2, Hueco: hueco}, dos...)
}

// letrasQueSobran es lo de las fuentes.
func (d *dialogoHerramientas) letrasQueSobran(ancho float32) []fyne.CanvasObject {
	a, m := d.a, &d.medida
	var sobran int
	var sacables []motor.FuenteOptimizable
	if m.hay != nil {
		for _, f := range m.hay.Fuentes {
			sobran += f.Sobran
			if f.Sacable {
				sacables = append(sacables, f)
			}
		}
	}
	var partes []fyne.CanvasObject
	if m.hay == nil || sobran > 0 {
		rotulo := a.t("pdf.optimize.subset")
		if sobran > 0 {
			rotulo += " · " + d.bytes(sobran)
		}
		partes = append(partes, casillaDeDialogo(rotulo, m.SoloLetrasUsadas, ancho, func(v bool) { m.SoloLetrasUsadas = v }))
	}
	if len(sacables) == 0 {
		return partes
	}
	f := nuevaFilaDeProblema(a.t("pdf.optimize.unembed"), func() { m.fuentesALaVista = !m.fuentesALaVista; a.rehacer() })
	f.icono, f.ancho = iconos.Ninguno, ancho
	f.poner(len(sacables), m.fuentesALaVista)
	if partes = append(partes, f); !m.fuentesALaVista {
		return partes
	}
	partes = append(partes, notaDialogo(a.t("pdf.optimize.unembed.help"), ancho))
	for _, f := range sacables {
		partes = append(partes, casillaDeDialogo(f.Nombre+" · "+d.bytes(f.Bytes), slices.Contains(m.SinFuente, f.Nombre), ancho,
			func(v bool) { m.SinFuente = conOSin(m.SinFuente, f.Nombre, v) }))
	}
	return partes
}

func (d *dialogoHerramientas) descartesVista(ancho float32) []fyne.CanvasObject {
	a, m := d.a, &d.medida
	var partes []fyne.CanvasObject
	for _, que := range motor.QueSeDescarta {
		rotulo := []string{a.t(rotulosDeDescarte[que])}
		if m.hay != nil {
			i := slices.IndexFunc(m.hay.Descartes, func(x motor.Descartable) bool { return x.Que == que })
			if i < 0 {
				continue
			}
			if que != descarteDeMarcas {
				rotulo = append(rotulo, d.numero(m.hay.Descartes[i].Cuantos))
			}
		}
		partes = append(partes, casillaDeDialogo(strings.Join(rotulo, " · "), slices.Contains(m.Quitar, que), ancho,
			func(v bool) { m.Quitar = conOSin(m.Quitar, que, v) }))
	}
	return partes
}

// conOSin es otra lista, con ese o sin él.
func conOSin(lista []string, x string, con bool) []string {
	otra := slices.DeleteFunc(slices.Clone(lista), func(y string) bool { return y == x })
	if con {
		otra = append(otra, x)
	}
	return otra
}
