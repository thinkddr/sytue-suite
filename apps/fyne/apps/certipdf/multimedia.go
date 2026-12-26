// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"errors"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
El vídeo y el sonido que un documento lleva en sus páginas (`MultimediaEnPagina.tsx`). La web
los pone en su sitio; aquí no hay reproductor, así que se guardan o se abren con el programa
del sistema. Eso, solo si por sus bytes son un vídeo o un sonido, y tras decir qué va a pasar:
lo demás (Flash, 3D, cualquier otra cosa) se guarda y ya está. De lo que no va dentro del
documento se dice eso, y no se busca.
*/

// ladoInsignia es el círculo que dice que ahí hay algo, y minMultimedia, lo mínimo que mide
// un recuadro en puntos del PDF: el icono de un sonido puede no medir nada.
var ladoInsignia = tema.Espacio(7)

const minMultimedia = 24

// seAbreFuera: es un vídeo o un sonido, por sus bytes.
func seAbreFuera(m motor.Multimedia) bool {
	return !m.Fuera && (m.Clase == motor.MedioVideo || m.Clase == motor.MedioAudio)
}

// comoSeLlama es lo que el documento dice de él, o su nombre.
func comoSeLlama(m motor.Multimedia) string {
	if m.Texto != "" {
		return m.Texto
	}
	return m.Nombre
}

func (p *Pantalla) tituloDeMultimedia(m motor.Multimedia) string {
	clave := "pdf.media.about"
	if seAbreFuera(m) {
		clave = "pdf.media.open.title"
	}
	return p.tv(clave, i18n.Vars{"name": comoSeLlama(m)})
}

func (p *Pantalla) multimediaDe(pag Pagina, f func(m motor.Multimedia, rect Rect)) {
	for _, m := range p.Contenido.Multimedia {
		if m.Pagina != pag.Numero-1 {
			continue
		}
		r := m.Rect
		for eje := range 2 {
			if falta := minMultimedia - (r[eje+2] - r[eje]); falta > 0 {
				r[eje], r[eje+2] = r[eje]-falta/2, r[eje+2]+falta/2
			}
		}
		f(m, r)
	}
}

// zonasDeMultimedia es dónde se pulsa, y marcasDeMultimedia, lo que se ve.
func (p *Pantalla) zonasDeMultimedia(pag Pagina) (out []fyne.CanvasObject) {
	p.multimediaDe(pag, func(m motor.Multimedia, rect Rect) {
		out = append(out, nuevoEnlaceHoja(Enlace{Pagina: m.Pagina, Rect: rect}, p.tituloDeMultimedia(m), func() { p.preguntarMultimedia(m) }))
	})
	return out
}

func (p *Pantalla) marcasDeMultimedia(pag Pagina) (out []Marca) {
	p.multimediaDe(pag, func(m motor.Multimedia, rect Rect) {
		clase := MarcaFichero
		if seAbreFuera(m) {
			clase = MarcaReproducir
		}
		out = append(out, Marca{Rect: rect, Clase: clase, Titulo: comoSeLlama(m)})
	})
	return out
}

// insignia es el `rounded-full border bg-surface shadow` con su icono, en medio del recuadro.
func insignia(i iconos.Icono, v tema.Variante) fyne.CanvasObject {
	c := canvas.NewCircle(tema.Color("surface", v))
	c.StrokeColor, c.StrokeWidth = tema.Color("border", v), tema.Borde
	c.Resize(fyne.NewSize(ladoInsignia, ladoInsignia))
	lado := tema.Espacio(3.5)
	glifo := iconos.Trazo(i, lado, "text", v)
	glifo.Colocar((ladoInsignia-lado)/2, (ladoInsignia-lado)/2, lado)
	return container.NewCenter(container.New(fijo{c.Size()}, container.NewWithoutLayout(c, glifo.Objeto())))
}

// preguntarMultimedia dice qué es y qué se puede hacer con él.
func (p *Pantalla) preguntarMultimedia(m motor.Multimedia) {
	c := fyne.CurrentApp().Driver().CanvasForObject(p.raiz)
	if c == nil {
		return
	}
	texto := p.t("pdf.media.onlySave")
	switch {
	case m.Fuera:
		texto = p.tv("pdf.media.outside", i18n.Vars{"name": m.Nombre})
	case seAbreFuera(m):
		texto = p.t("pdf.media.open.confirm")
	}
	var d *ui.Dialogo
	hacer := func(abrir bool) func() {
		return func() { d.Cerrar(); p.sacarMultimedia(m, abrir) }
	}
	botones := []fyne.CanvasObject{ui.NuevoBoton(p.t("pdf.attachments.save"), hacer(false)).Con(ui.Secundario, ui.TallaMD)}
	if m.Fuera {
		botones = []fyne.CanvasObject{ui.NuevoBoton(p.t("pdf.close"), func() { d.Cerrar() }).Con(ui.Fantasma, ui.TallaMD)}
	}
	if seAbreFuera(m) {
		botones = append(botones, ui.NuevoBoton(p.t("pdf.media.open"), hacer(true)).Con(ui.Primario, ui.TallaMD))
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := []fyne.CanvasObject{ui.NuevoParrafo(texto, tema.Escalon{Tam: tema.TextoSM.Tam, Linea: tema.TextoSM.Tam * 1.625}, ui.Normal, "text", v)}
	if !m.Fuera {
		cuerpo = append(cuerpo, ui.NuevoParrafo(m.Nombre+" · "+p.panel.metaMultimedia(m), tema.TextoXS, ui.Normal, "text-muted", v))
	}
	d = ui.NuevoDialogo(p.tituloDeMultimedia(m), container.New(ui.Columna{Hueco: tema.Espacio(2)}, cuerpo...)).
		Con(ui.DialogoSM, container.New(ui.PieAcciones{}, botones...))
	d.Mostrar(c)
}

// sacarMultimedia lo deja en descargas y, si se pide, lo abre con el programa del sistema.
func (p *Pantalla) sacarMultimedia(m motor.Multimedia, abrir bool) {
	doc := p.doc
	if doc == nil {
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var ruta string
		datos, err := doc.Binario(ctx, "/pdf/attachment", map[string]string{"multimedia": m.ID})
		if err == nil {
			ruta, err = guardarEnDescargas(m.Nombre, datos)
		}
		if err == nil && abrir {
			// Donde el sistema no abre ficheros —un móvil— queda guardado.
			if err = abrirConElSistema(ruta); errors.Is(err, ficheros.ErrNoDisponible) {
				err = nil
			}
		}
		fyne.Do(func() {
			defer p.avisarRed()
			if err != nil {
				p.Aviso, p.Error = "", p.tv("pdf.attachments.failed", i18n.Vars{"name": m.Nombre})
			} else {
				p.Error, p.Aviso = "", p.tv("pdf.download.done", i18n.Vars{"name": filepath.Base(ruta)})
			}
			p.Recomponer()
		})
	}()
}

// metaMultimedia es la línea de su ficha: cuánto ocupa y qué es.
func (p *PanelLateral) metaMultimedia(m motor.Multimedia) string {
	s := i18n.FormatBytes(p.idioma(), float64(m.TamanoBytes))
	if m.Tipo != "" {
		s += " · " + m.Tipo
	}
	return s
}

// conMultimedia pone, debajo de los adjuntos, los de las páginas: para dar con ellos y
// guardarlos.
func (p *PanelLateral) conMultimedia(adjuntos fyne.CanvasObject) fyne.CanvasObject {
	if len(p.c.Multimedia) == 0 {
		return adjuntos
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	margen := tema.Espacio(1)
	partes := []fyne.CanvasObject{container.New(ui.Margen{Izq: margen, Der: margen},
		rotuloRecortado(p.t("pdf.media.title", nil), tema.Texto2XS, ui.Medio, "text-subtle", anchoUtil()-2*margen))}
	dentro := anchoUtil() - 2*tema.Borde - 2*tema.Espacio(2)
	for _, m := range p.c.Multimedia {
		lineas := []fyne.CanvasObject{rotuloRecortado(m.Nombre, tema.TextoXS, ui.Medio, "text", dentro)}
		if m.Texto != "" {
			lineas = append(lineas, rotuloRecortado(m.Texto, tema.Texto2XS, ui.Normal, "text-subtle", dentro))
		}
		ir := botonPanel(p.t("pdf.link.internal", i18n.Vars{"n": p.c.NombreDePagina(m.Pagina + 1)}), tema.Texto2XS, tema.Espacio(1), func() {
			if p.AlIrA != nil {
				p.AlIrA(m.Pagina + 1)
			}
		})
		botones := []fyne.CanvasObject{ir}
		if m.Fuera {
			lineas = append(lineas, ui.NuevoParrafo(p.t("pdf.media.outside", i18n.Vars{"name": m.Nombre}), tema.Texto2XS, ui.Normal, "text-subtle", v).A(dentro))
		} else {
			lineas = append(lineas, rotuloRecortado(p.metaMultimedia(m), tema.Texto2XS, ui.Normal, "text-subtle", dentro))
			guardar := botonPanel(p.t("pdf.attachments.save", nil), tema.Texto2XS, tema.Espacio(1), func() {
				if p.pant != nil {
					p.pant.sacarMultimedia(m, false)
				}
			})
			guardar.Inerte = p.trabajando()
			botones = append(botones, guardar)
		}
		if !m.Fijo && p.pant != nil {
			quitar := botonPanel(p.t("pdf.attachments.remove", nil), tema.Texto2XS, tema.Espacio(1), func() {
				p.pant.confirmarCon(p.t("pdf.attachments.remove.title", nil),
					p.t("pdf.attachments.remove.confirm", i18n.Vars{"name": m.Nombre}), p.t("pdf.attachments.remove", nil),
					func() { p.pant.quitarMedio(m, nil) })
			})
			quitar.Inerte = p.trabajando()
			botones = append(botones, quitar)
		}
		lineas = append(lineas, container.New(ui.Margen{Arr: tema.Espacio(1.5)},
			container.New(alPrincipio{}, container.New(ui.Fila{Hueco: tema.Espacio(1.5)}, botones...))))
		partes = append(partes, nuevoRecuadro(container.New(ui.Columna{}, lineas...)))
	}
	return container.New(ui.Columna{Hueco: tema.Espacio(3)}, adjuntos,
		container.New(ui.Columna{Hueco: tema.Espacio(1.5)}, partes...))
}
