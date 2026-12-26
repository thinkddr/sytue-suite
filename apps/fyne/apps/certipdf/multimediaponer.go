// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/ficheros"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Poner un vídeo o un sonido en una página, moverlo, estirarlo, darle una portada y quitarlo
(`MultimediaAEditar.tsx` de la web): se eligen pulsándolos, y arrastrando fuera de los que hay
se pone otro. Lo que pone un enlace o un botón no se cambia por su cuenta.
*/

// extensionesDeMedio son las que el motor reconoce por dentro, que es quien manda.
var extensionesDeMedio = append(slices.Clone(ficheros.ExtensionesVideo),
	"wmv", "flv", "ts", "mp3", "m4a", "aac", "wav", "aif", "aiff", "ogg", "oga", "opus", "flac", "wma", "mid")

// elegirMedio pide uno con el selector del sistema; las pruebas lo cambian.
var elegirMedio = func(titulo string, listo func(nombre string, datos []byte, err error)) {
	leerElegido(func() ([]string, error) { return ficheros.ElegirConTipos(titulo, extensionesDeMedio...) }, listo)
}

// medioElegido es el elegido; nil si ninguno.
func (p *Pantalla) medioElegido() *motor.Multimedia {
	if p.medio == "" || p.Contenido == nil {
		return nil
	}
	i := slices.IndexFunc(p.Contenido.Multimedia, func(m motor.Multimedia) bool { return m.ID == p.medio })
	if i < 0 {
		return nil
	}
	return &p.Contenido.Multimedia[i]
}

func (p *Pantalla) elegirElMedio(id string) {
	if p.medio == id {
		return
	}
	p.medio = id
	p.ponerMarcos()
}

// mediosDeLaHoja son sus zonas. El ratón los coge la tapa, que está encima; con el tabulador
// se llega a ellos y con Intro se eligen.
func (p *Pantalla) mediosDeLaHoja(pag Pagina) (out []fyne.CanvasObject) {
	p.multimediaDe(pag, func(m motor.Multimedia, rect Rect) {
		if m.Fijo {
			return
		}
		z := nuevoEnlaceHoja(Enlace{Pagina: m.Pagina, Rect: rect}, comoSeLlama(m), func() { p.elegirElMedio(m.ID) })
		z.editable = true
		out = append(out, z)
	})
	return out
}

// gestoSobreMedio coge el que hay donde empieza el gesto. Dice si se encargó: si no, el gesto
// dibuja dónde va otro.
func (p *Pantalla) gestoSobreMedio(h *Hoja, g Gesto, fin bool) bool {
	id := ""
	p.multimediaDe(h.pagina, func(m motor.Multimedia, rect Rect) {
		c := RectEnSVG(h.pagina, rect)
		if q := g.Desde; !m.Fijo && q[0] >= c.X && q[0] <= c.X+c.Ancho && q[1] >= c.Y && q[1] <= c.Y+c.Alto {
			id = m.ID // el de encima es el último
		}
	})
	if p.Trabajando && id != "" {
		return true
	}
	p.elegirElMedio(id)
	if id == "" {
		return false
	}
	h.marco.seguir(g, fin)
	return true
}

// marcoDeMedio es el marco del elegido si es de esa hoja; nil si no.
func (p *Pantalla) marcoDeMedio(h *Hoja) *marcoMovil {
	m := p.medioElegido()
	if m == nil || m.Pagina != h.pagina.Numero-1 {
		return nil
	}
	quitar := func() { p.quitarMedio(*m, func() { p.elegirElMedio("") }) }
	accion := func(clave, tinta string, f func()) fyne.CanvasObject {
		return enlaceBoton(p.t(clave), tinta, func() {
			if !p.Trabajando {
				f()
			}
		})
	}
	return p.nuevoMarco(h, cogible{
		rect: m.Rect, asas: porEsquinas, nombre: comoSeLlama(*m), teclas: p.t("pdf.comment.keys"),
		cambiar: func(cambio map[string]any, hecho func(bool)) {
			p.cambiarMedio(m.ID, api.PDFCambio{Datos: cambio["rect"]}, hecho)
		},
		borrar: quitar,
		abrir:  func() {},
		soltar: func() { p.elegirElMedio("") },
	}, enCajaDeOpciones(
		accion("pdf.media.poster", "primary-text", func() {
			elegirImagen(p.t("pdf.media.poster"), func(datos []byte) {
				p.cambiarMedio(m.ID, api.PDFCambio{Partes: []api.PDFParte{{Campo: "imagen", Nombre: "imagen", Datos: datos}}}, nil)
			})
		}),
		accion("pdf.attachments.remove", "danger-text", quitar)))
}

// cambiarMedio le cambia el sitio o la portada, lo que lleve el cambio.
func (p *Pantalla) cambiarMedio(id string, c api.PDFCambio, hecho func(bool)) {
	c.Op, c.Campos = "cambiar-multimedia", map[string]string{"multimedia": id}
	p.Aplicar(c, p.t("pdf.saved.objectChanged"), hecho)
}

// quitarMedio lo quita del documento con sus bytes.
func (p *Pantalla) quitarMedio(m motor.Multimedia, luego func()) {
	p.Aplicar(api.PDFCambio{Op: "quitar-multimedia", Campos: map[string]string{"multimedia": m.ID}},
		p.t("pdf.saved.objectRemoved"), func(hecho bool) {
			if hecho && luego != nil {
				luego()
			}
		})
}

// ponerMedio pide el fichero, lo pone en esa caja y lo deja elegido.
func (p *Pantalla) ponerMedio(pagina int, rect Rect) {
	elegirMedio(p.t("insert.media"), func(nombre string, datos []byte, err error) {
		if err != nil {
			p.Error = mensajeDeAdjunto(func(c string, v i18n.Vars) string { return p.tv(c, v) }, nombre, err)
			p.Recomponer()
			return
		}
		p.Aplicar(api.PDFCambio{
			Op: "poner-multimedia", Datos: rect,
			Campos: map[string]string{"pagina": strconv.Itoa(pagina + 1), "nombre": nombre},
			Partes: []api.PDFParte{{Campo: "adjunto", Nombre: nombre, Datos: datos}},
		}, p.t("pdf.saved.mediaAdded"), func(hecho bool) {
			if hecho {
				p.medioNuevo = pagina + 1
			}
		})
	})
}

// elegirElMedioNuevo elige el recién puesto, que es el último de su página en el documento que
// se acaba de leer.
func (p *Pantalla) elegirElMedioNuevo(c *Contenido) {
	pagina := p.medioNuevo - 1
	p.medioNuevo = 0
	for _, m := range c.Multimedia {
		if m.Pagina == pagina {
			p.medio = m.ID
		}
	}
}

// ponerMedioEnElCentro lo pone, sin decir dónde, en el centro de la página que se mira.
func (p *Pantalla) ponerMedioEnElCentro() {
	if pag, ok := p.paginaDe(p.PaginaActual); ok {
		p.ponerMedio(pag.Numero-1, rectPDF(pag, Gesto{
			Desde: [2]float64{pag.Ancho / 4, pag.Alto / 3}, Hasta: [2]float64{pag.Ancho * 3 / 4, pag.Alto * 2 / 3},
		}))
	}
}

func (p *Pantalla) conFranjaDeMedios() bool {
	return p.barra.Herramienta == PonerMultimedia && p.barra.PuedeAnotar
}

// franjaMedios dice qué se puede hacer con la herramienta puesta, y deja añadir uno.
func (p *Pantalla) franjaMedios() fyne.CanvasObject {
	if !p.conFranjaDeMedios() {
		return nil
	}
	return p.franjaParaAnadir("pdf.media.hint", "insert.media", p.ponerMedioEnElCentro)
}

// franjaParaAnadir es la de una herramienta que pone cosas: qué se hace con ella y un botón
// para poner una sin dibujar.
func (p *Pantalla) franjaParaAnadir(ayuda, rotulo string, f func()) fyne.CanvasObject {
	anadir := NuevaAccion(p.t(rotulo)+"…", f)
	anadir.PX, anadir.PY = tema.Espacio(3), tema.Espacio(1)
	anadir.Fondo, anadir.FondoEncima, anadir.Tinta = "primary", "primary-hover", "on-primary"
	anadir.Inerte = p.Trabajando
	return nuevaFranja("bg-subtle", "text", p.t(ayuda), p.anchoVentana, anadir)
}
