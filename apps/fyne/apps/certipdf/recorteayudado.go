// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// Recortar con ayuda: en qué páginas, quitando los márgenes blancos o dibujando en la hoja
// la zona que se queda. Es `RecorteAyudado.tsx`.

// recorteDePaginas es lo escrito en el diálogo, que se cierra para dibujar y se vuelve a él.
type recorteDePaginas struct {
	margenes string // «izquierda,abajo,derecha,arriba»; vacío, los de serie
	paginas  *campoDePaginas
}

func (r *recorteDePaginas) margenesPuestos() string {
	if r.margenes == "" {
		r.margenes = "20,20,20,20"
	}
	return r.margenes
}

// recorteAyudado es lo que va bajo el campo de los márgenes.
func (d *dialogoHerramientas) recorteAyudado(ancho float32) []fyne.CanvasObject {
	a := d.a
	p, r := a.p, d.recorte
	if r.paginas == nil {
		r.paginas = nuevoCampoDePaginas(a.total(), nil)
	}
	r.paginas.rehacer = a.rehacer
	cuantas, bien := r.paginas.cuantas()
	demasiadas := cuantas > motor.MaxPaginasSinMargenes && (a.paso == nil || r.paginas.texto() != "")
	recortar := func(margenes string) {
		a.aplicar(api.PDFCambio{
			Op: "recortar", Campos: r.paginas.en(map[string]string{"margenes": margenes}), Sufijo: a.t("pdf.suffix.cropped"),
		})
	}
	cortar := d.secundario("pdf.tools.crop.run", func() { recortar(d.margenes.Texto()) })
	cortar.Inerte = cortar.Inerte || !bien
	// Mirar qué es blanco cuesta dibujar cada página: el motor pone tope y aquí se dice
	// antes, no después de esperar.
	sinBlanco := d.secundario("pdf.crop.auto", func() { recortar("auto") })
	sinBlanco.Inerte = sinBlanco.Inerte || !bien || demasiadas
	dibujar := d.secundario("pdf.crop.draw", func() {
		a.cerrar()
		p.dibujarElRecorte()
	})
	botones := []fyne.CanvasObject{cortar, sinBlanco}
	if a.paso == nil {
		botones = append(botones, dibujar)
	}
	for _, b := range []*Accion{cortar, sinBlanco, dibujar} {
		b.Alto = ui.SueloTactil(MedidaAccion(b).Height)
	}
	out := []fyne.CanvasObject{r.paginas.vista(p.tv, "", ancho)}
	if demasiadas {
		out = append(out, avisoAmbar(p.tv("pdf.crop.auto.limit", i18n.Vars{"max": motor.MaxPaginasSinMargenes}), ancho))
	}
	return append(out,
		container.New(&filaQueEnvuelve{hueco: tema.Espacio(2), huecoY: tema.Espacio(2), ancho: ancho}, botones...),
		notaDialogo(a.t("pdf.crop.notRedact"), ancho))
}

// dibujarElRecorte coge la herramienta de recortar, que esta vez no se lleva la zona: dice
// cuál se queda.
func (p *Pantalla) dibujarElRecorte() {
	p.cortando = true
	p.barra.Herramienta = Recorte
	p.barra.cambio()
	p.Recomponer()
}

// dejarDeCortar vuelve a la mano sin tocar los márgenes.
func (p *Pantalla) dejarDeCortar() {
	p.cortando = false
	p.barra.Herramienta = Mano
	p.barra.cambio()
	p.Recomponer()
}

// zonaQueSeQueda vuelve al diálogo con los márgenes que dejan justo lo dibujado.
func (p *Pantalla) zonaQueSeQueda(pag Pagina, zona Rect) {
	p.recorte.margenes = margenesDe(pag.Caja, zona)
	p.dejarDeCortar()
	p.abrirDialogo(DialogoHerramientas)
}

// franjaCorte dice qué se está haciendo mientras se dibuja.
func (p *Pantalla) franjaCorte() fyne.CanvasObject {
	if !p.cortando {
		return nil
	}
	return p.franjaDeMandos(p.t("pdf.crop.drawing"),
		p.barra.conPista(p.mandoDeFranja(iconos.Cerrar, "pdf.cancel", p.dejarDeCortar)))
}
