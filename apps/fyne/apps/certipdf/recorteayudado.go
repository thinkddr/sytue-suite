// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"cmp"
	"slices"
	"strings"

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
// la zona que se queda. Con las otras cajas de la página —las de la imprenta— se anota la
// medida y no se esconde nada. Es `RecorteAyudado.tsx`.

// recorteDePaginas es lo escrito en el diálogo, que se cierra para dibujar y se vuelve a él.
type recorteDePaginas struct {
	margenes string // «izquierda,abajo,derecha,arriba»; vacío, los de serie
	caja     string // vacía, lo que se ve de la página
	paginas  *campoDePaginas
}

func (r *recorteDePaginas) margenesPuestos() string {
	if r.margenes == "" {
		r.margenes = "20,20,20,20"
	}
	return r.margenes
}

// queCaja elige cuál se cambia.
func (d *dialogoHerramientas) queCaja(ancho float32) fyne.CanvasObject {
	a, r := d.a, d.recorte
	nombres, elegida := make([]string, len(cajasDePagina)), 0
	for i, x := range cajasDePagina {
		nombres[i] = a.t(rotuloDeCaja(x.caja))
		if x.caja == r.caja {
			elegida = i
		}
	}
	s := selectorDialogo(nombres, elegida, ancho, func(i int) {
		r.caja = cajasDePagina[i].caja
		if r.caja == cajaRecorte {
			r.caja = "" // la de siempre no se dice
		}
		a.rehacer()
	})
	s.Rotulo = a.t("pdf.crop.box")
	return etiquetado(s.Rotulo, ancho, s)
}

// hayQueQuitar es si alguna página tiene la elegida; en una acción no se sabe, y se deja.
func (d *dialogoHerramientas) hayQueQuitar() bool {
	if d.a.paso != nil {
		return true
	}
	return slices.ContainsFunc(d.a.p.Contenido.Paginas, func(x Pagina) bool {
		_, hay := x.Cajas[cmp.Or(d.recorte.caja, cajaRecorte)]
		return hay
	})
}

// recorteAyudado es lo que va bajo el campo de los márgenes.
func (d *dialogoHerramientas) recorteAyudado(ancho float32) []fyne.CanvasObject {
	a := d.a
	p, r := a.p, d.recorte
	if r.paginas == nil {
		r.paginas = a.campoConCuales()
	}
	// El documento puede ser otro que al cerrarlo: tras recortar, sin ir más lejos.
	r.paginas.rehacer, r.paginas.total, r.paginas.hojas = a.rehacer, a.total(), a.p.Contenido.Paginas
	cuantas, bien := r.paginas.cuantas()
	todasLasSuyas := a.paso != nil && strings.TrimSpace(r.paginas.entrada.Texto()) == ""
	demasiadas := cuantas > motor.MaxPaginasSinMargenes && !todasLasSuyas
	recortar := func(margenes string) {
		campos := map[string]string{"margenes": margenes}
		if r.caja != "" {
			campos["caja"] = r.caja
		}
		a.aplicar(api.PDFCambio{Op: "recortar", Campos: r.paginas.en(campos), Sufijo: a.t("pdf.suffix.cropped")})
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
	quitar := d.secundario("pdf.fields.reset", func() { recortar("quitar") })
	quitar.Inerte = quitar.Inerte || !bien || !d.hayQueQuitar()
	botones := []fyne.CanvasObject{cortar, sinBlanco}
	if a.paso == nil {
		botones = append(botones, dibujar)
	}
	botones = append(botones, quitar)
	for _, b := range []*Accion{cortar, sinBlanco, dibujar, quitar} {
		b.Alto = ui.SueloTactil(MedidaAccion(b).Height)
	}
	out := []fyne.CanvasObject{r.paginas.vista(p.tv, "", ancho)}
	if demasiadas {
		out = append(out, avisoAmbar(p.tv("pdf.crop.auto.limit", i18n.Vars{"max": motor.MaxPaginasSinMargenes}), ancho))
	}
	nota := "pdf.crop.notRedact"
	if r.caja != "" {
		nota = "pdf.crop.box.help"
	}
	return append(out,
		container.New(&filaQueEnvuelve{hueco: tema.Espacio(2), huecoY: tema.Espacio(2), ancho: ancho}, botones...),
		notaDialogo(a.t(nota), ancho))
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
	p.recorte.margenes = margenesDe(pag, zona)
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
