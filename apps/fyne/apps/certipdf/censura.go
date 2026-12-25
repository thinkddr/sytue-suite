// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"math"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

/*
Censurar va en DOS pasos —marcar y aplicar—: lo que se borra no vuelve, así que primero se ve lo
marcado sobre el documento, como quedará, y solo después se destruye. Entre medias las marcas se
pueden guardar en el propio PDF, que las lleva a quien tenga que repasarlas o aplicarlas. Aquí
están las zonas, su franja y cómo se pulsan sobre la página. Es `Censura.tsx`.
*/

// ZonaCensura es una zona marcada para censurar, en coordenadas del PDF y con lo que se verá
// encima: la del motor, que es la que viaja en el fichero.
type ZonaCensura = motor.MarcaDeCensura

// enCensura es lo que se sabe de las zonas, además de cuáles son ([Pantalla.zonas]).
type enCensura struct {
	// leidas son las del documento, si leido; son de la versión `de`, y pedida es la última que
	// se ha ido a leer.
	leidas     []ZonaCensura
	leido      bool
	de, pedida *Contenido
	// mandos son los de la franja y pulsables, las zonas de la página.
	mandos, pulsables mandos
}

func (p *Pantalla) conCensura() bool {
	return p.barra.Herramienta == Censura && p.barra.PuedeAnotar
}

// censuraPorGuardar dice si lo marcado no es lo que lleva el documento.
func (p *Pantalla) censuraPorGuardar() bool { return !mismasMarcas(p.zonas, p.censura.leidas) }

func (p *Pantalla) conFranjaDeCensura() bool {
	return p.Contenido != nil && (p.conCensura() || len(p.zonas) > 0 || p.censuraPorGuardar())
}

// ponerZonasCensura cambia las marcadas y lo que depende de ellas.
func (p *Pantalla) ponerZonasCensura(zonas []ZonaCensura) {
	p.zonas = zonas
	p.refrescarMarcas()
	p.Recomponer()
}

// marcarCensura suma zonas, con el aspecto elegido.
func (p *Pantalla) marcarCensura(nuevas []ZonaCensura) {
	encima := p.ajustesDeCensura().Encima
	for i, z := range nuevas {
		nuevas[i] = conAspecto(z, encima)
	}
	p.ponerZonasCensura(anadirMarcas(p.zonas, nuevas))
}

// soltarCensura lo olvida todo, también lo que lleva el documento.
func (p *Pantalla) soltarCensura() {
	c := &p.censura
	p.zonas, c.leidas, c.leido, c.de, c.pedida = nil, nil, false, nil, nil
}

// ---- Las que lleva el documento ----

// pedirCensura lee las del documento cuando se va a censurar, y otra vez con cada versión.
func (p *Pantalla) pedirCensura() {
	c := &p.censura
	if p.doc != nil && c.pedida != p.Contenido && (p.conCensura() || len(p.zonas) > 0 || c.leido) {
		p.leerCensura(nil)
	}
}

// leerCensura las pone al día con las de la pantalla y sigue; si no se pueden leer, lo dice.
func (p *Pantalla) leerCensura(luego func()) {
	c, doc, de := &p.censura, p.doc, p.Contenido
	c.pedida = de
	fin := func(ahora []ZonaCensura) {
		zonas := marcasAlDia(p.zonas, c.leidas, ahora)
		c.leidas, c.leido, c.de = ahora, true, de
		p.ponerZonasCensura(zonas)
		if luego != nil {
			luego()
		}
	}
	if !slices.ContainsFunc(de.Anotaciones, func(a AnotacionLeida) bool { return a.Tipo == "Redact" }) {
		if len(c.leidas) == 0 && luego == nil {
			c.leido, c.de = true, de
			return
		}
		fin(nil)
		return
	}
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		var r struct {
			Marcas []ZonaCensura `json:"marcas"`
		}
		err := doc.Leer(ctx, "/pdf/edit", map[string]string{"op": "censura-pendiente"}, &r)
		//nolint:contextcheck // las páginas que se pidan al repintar viven lo que el visor, no lo que esta lectura.
		fyne.Do(func() {
			defer p.avisarRed()
			switch {
			case p.doc != doc || p.Contenido != de || c.pedida != de:
			case err != nil:
				p.Error = p.mensajeDeError(err, "pdf.error.apply")
				p.Recomponer()
			default:
				fin(r.Marcas)
			}
		})
	}()
}

// guardarCensura las deja en el fichero sin tapar nada. Lo que se manda sustituye a lo que hay: sin
// haberlo leído, se borraría lo que marcó otra persona.
func (p *Pantalla) guardarCensura() {
	if p.Contenido == nil || p.doc == nil {
		return
	}
	if p.censura.de != p.Contenido {
		p.leerCensura(p.guardarCensura)
		return
	}
	datos := slices.Clone(p.zonas)
	for i := range datos {
		datos[i].Autor = "" // lo pone quien guarda
	}
	if datos == nil {
		datos = []ZonaCensura{}
	}
	p.Aplicar(api.PDFCambio{Op: "guardar-censura", Datos: datos}, p.t("pdf.saved.redactMarks"), nil)
}

// censurar es `censurar`: confirma (lo borrado no vuelve) y aplica. Las marcas solo se
// sueltan si el servidor las aplicó: borrarlas tras un fallo obligaría a marcarlo todo
// otra vez sin haber conseguido nada.
func (p *Pantalla) censurar() {
	if len(p.zonas) == 0 {
		return
	}
	p.confirmar(p.t("pdf.redact.confirm"), p.t("pdf.redact.apply"), func() {
		datos := make([]map[string]any, len(p.zonas))
		for i, z := range p.zonas {
			datos[i] = map[string]any{"pagina": z.Pagina, "x1": z.Rect[0], "y1": z.Rect[1], "x2": z.Rect[2], "y2": z.Rect[3]}
			if z.Encima != nil {
				datos[i]["encima"] = z.Encima
			}
		}
		p.Aplicar(api.PDFCambio{Op: "redactar", Datos: datos, Sufijo: p.t("pdf.suffix.redacted")}, "", func(hecho bool) {
			if !hecho {
				return
			}
			p.soltarCensura()
			if p.barra.Herramienta == Censura {
				p.barra.Herramienta = Mano // con ella volverían las del documento, que sigue como estaba
			}
			p.ponerZonasCensura(nil)
		})
	})
}

// ---- Poner al día ----

// mismaZona: el fichero redondea lo que se le escribe.
func mismaZona(a, b ZonaCensura) bool {
	for i, v := range a.Rect {
		if math.Abs(v-b.Rect[i]) >= 0.05 {
			return false
		}
	}
	return a.Pagina == b.Pagina
}

// marcaEn es la que está en el sitio de esa; nil, ninguna.
func marcaEn(en []ZonaCensura, m ZonaCensura) *ZonaCensura {
	if i := slices.IndexFunc(en, func(x ZonaCensura) bool { return mismaZona(x, m) }); i >= 0 {
		return &en[i]
	}
	return nil
}

func mismasMarcas(a, b []ZonaCensura) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(m ZonaCensura) bool {
		otra := marcaEn(b, m)
		return otra == nil || !mismoAspecto(m.Encima, otra.Encima)
	})
}

// marcasAlDia son las de la pantalla con el documento releído: `antes` son las que tenía y `ahora` las
// que tiene. Lo que aquí se ha cambiado y no se ha guardado sigue como estaba.
func marcasAlDia(zonas, antes, ahora []ZonaCensura) []ZonaCensura {
	var out []ZonaCensura
	for _, m := range ahora {
		mia, era := marcaEn(zonas, m), marcaEn(antes, m)
		switch {
		case mia == nil && era != nil: // se ha quitado
			continue
		case mia != nil && era != nil && !mismoAspecto(mia.Encima, era.Encima) && !mismoAspecto(mia.Encima, m.Encima):
			m.Encima = mia.Encima
		}
		out = append(out, m)
	}
	for _, z := range zonas {
		if marcaEn(ahora, z) == nil && marcaEn(antes, z) == nil {
			out = append(out, z)
		}
	}
	return out
}

// ---- La franja ----

// franjaCensura es la de las zonas marcadas, `bg-warning-bg text-warning-text`: cuántas son, su
// aspecto, guardarlas en el documento y censurar.
func (p *Pantalla) franjaCensura() fyne.CanvasObject {
	c := &p.censura
	c.mandos.empezar()
	if !p.conFranjaDeCensura() {
		return nil
	}
	var mandos []fyne.CanvasObject
	boton := func(clave string, inerte bool, f func()) *Accion {
		b := mandoDe(&c.mandos, clave, func() *Accion {
			b := accionDeFranja("", "warning-text", false, nil)
			b.PY = tema.Espacio(1)
			return b
		})
		b.Texto, b.Nombre, b.AlPulsar, b.Inerte = p.t(clave), p.t(clave), f, inerte
		mandos = append(mandos, paraElDedo(b))
		return b
	}
	n, porGuardar := len(p.zonas), p.censuraPorGuardar()
	texto, nota := p.t("pdf.redact.hint"), ""
	switch {
	case n > 0:
		texto = p.tv("pdf.redact.pending", i18n.Vars{"count": n})
		boton("pdf.redact.clear", false, func() { p.ponerZonasCensura(nil) })
	case porGuardar:
		texto = p.t("pdf.redact.removed")
	}
	boton("pdf.redact.aspect", false, func() { p.abrirAspecto(-1) })
	if porGuardar {
		boton("pdf.redact.save", p.Trabajando, p.guardarCensura)
		if n > 0 {
			nota = p.t("pdf.redact.saveHint")
		}
	}
	if n > 0 {
		b := boton("pdf.redact.apply", p.Trabajando, p.censurar)
		b.PX, b.Subrayado, b.Peso = tema.Espacio(3), false, ui.Medio
		b.Fondo, b.FondoEncima, b.Tinta = "danger-bg", "danger-bg", "danger-text"
		b.Borde, b.BordeAlfa = "danger-text", 0.3
	}
	for _, b := range mandos {
		b.Refresh()
	}
	return p.franjaQueEnvuelve("warning-bg", "warning-text", texto, nota, mandos...)
}

// recogerFocoDeCensura: con la última zona se va el botón que la ha quitado, y el teclado no se
// pierde.
func (p *Pantalla) recogerFocoDeCensura() {
	c, m := fyne.CurrentApp().Driver().CanvasForObject(p.raiz), &p.censura
	if c == nil || c.Focused() == nil || !m.mandos.perdido(c.Focused()) && !m.pulsables.perdido(c.Focused()) {
		return
	}
	if f, es := m.mandos.puestos["pdf.redact.aspect"].(fyne.Focusable); es {
		c.Focus(f)
	} else {
		c.Unfocus()
	}
}

// ---- Sobre la página ----

// alcanceDelDedo es lo que alcanza alrededor de donde toca, y arrastreCorto, hasta dónde un
// arrastre es un clic, en píxeles.
const alcanceDelDedo, arrastreCorto = 22, 6

// marcasDeCensura son las de esa página, como quedarán y con el contorno de que aún no lo están.
func (p *Pantalla) marcasDeCensura(pag Pagina) []Marca {
	var out []Marca
	for _, z := range p.zonas {
		if z.Pagina == pag.Numero-1 {
			c := RectEnSVG(pag, z.Rect)
			x := nuevaZonaCensurada(z.Encima, c.Ancho, c.Alto, p.giro)
			x.pendiente = true
			out = append(out, Marca{Rect: z.Rect, Clase: MarcaCensura, objeto: x})
		}
	}
	return out
}

// censurasPulsables son esas mismas zonas para el teclado y, con la mano, también para el puntero.
func (p *Pantalla) censurasPulsables(pag Pagina) []fyne.CanvasObject {
	if !p.enLaActiva() {
		return nil
	}
	var out []fyne.CanvasObject
	for i, z := range p.zonas {
		if z.Pagina != pag.Numero-1 {
			continue
		}
		x := mandoDe(&p.censura.pulsables, strconv.Itoa(i), func() *enlaceHoja {
			x := nuevoEnlaceHoja(Enlace{}, "", func() { p.abrirAspecto(i) })
			x.callado = true
			return x
		})
		x.e = Enlace{Pagina: z.Pagina, Rect: z.Rect}
		x.Nombre = p.tv("pdf.redact.zone", i18n.Vars{"n": strconv.Itoa(i + 1)})
		if z.Encima != nil && z.Encima.Texto != "" {
			x.Nombre += ": " + z.Encima.Texto
		}
		out = append(out, x)
	}
	return out
}

// tocarCensura abre la zona en la que se toca; con el dedo, la más cercana.
func (p *Pantalla) tocarCensura(h *Hoja, g Gesto, fin bool) bool {
	if !fin || math.Hypot(g.Hasta[0]-g.Desde[0], g.Hasta[1]-g.Desde[1])*h.zoom >= arrastreCorto {
		return false
	}
	margen := 0.0
	if ui.EsTactil() {
		margen = alcanceDelDedo / h.zoom
	}
	cual := p.zonaEn(h.pagina, g.Desde, margen)
	if cual < 0 {
		return false
	}
	p.abrirAspecto(cual)
	return true
}

// zonaEn es la que hay en un punto de esa página, o a ese margen de él; -1, ninguna.
func (p *Pantalla) zonaEn(pag Pagina, en [2]float64, margen float64) int {
	cual := -1
	for i, z := range p.zonas {
		if z.Pagina != pag.Numero-1 {
			continue
		}
		c := RectEnSVG(pag, z.Rect)
		lejos := math.Hypot(max(c.X-en[0], 0, en[0]-c.X-c.Ancho), max(c.Y-en[1], 0, en[1]-c.Y-c.Alto))
		if lejos <= margen { // entre las que se pisan, la de encima
			cual, margen = i, lejos
		}
	}
	return cual
}
