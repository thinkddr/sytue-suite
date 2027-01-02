// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"fmt"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// flotantes son las figuras, los gráficos y las segmentaciones de la hoja activa, colocados en las
// coordenadas del CONTENIDO de la rejilla (`left: x; top: y` dentro del contenedor que
// se desplaza) y escalados con su zoom. Las tarjetas se reutilizan por id: una tarjeta
// abierta en edición no se pierde porque la hoja se repinte.
func (c *Lienzo) flotantes(vw vista) []fyne.CanvasObject {
	out := c.flotantesCon(vw, &c.juegoTarjetas)
	chip := c.chipEnlace(vw)
	if chip != nil {
		out = append(out, chip)
	}
	if aviso := c.avisoEntrada(vw, chip != nil && c.figuraConEnlace() == nil); aviso != nil {
		out = append(out, aviso)
	}
	return out
}

// juegoTarjetas son las tarjetas de un panel, por id; espejo dice que son la imagen de las otras.
type juegoTarjetas struct {
	tarjetas  map[string]*TarjetaGrafico
	segmentos map[string]*TarjetaSegmentacion
	figuras   map[string]*TarjetaFigura
	espejo    bool
}

func nuevoJuegoTarjetas(espejo bool) juegoTarjetas {
	return juegoTarjetas{
		tarjetas: map[string]*TarjetaGrafico{}, segmentos: map[string]*TarjetaSegmentacion{},
		figuras: map[string]*TarjetaFigura{}, espejo: espejo,
	}
}

func (c *Lienzo) flotantesCon(vw vista, j *juegoTarjetas) []fyne.CanvasObject {
	l := c.Libro
	out := make([]fyne.CanvasObject, 0, len(l.Figuras())+len(l.Graficos())+len(l.Segmentaciones()))
	vivos := map[string]bool{}
	for _, f := range l.Figuras() {
		t := j.figuras[f.ID]
		if t == nil {
			t = nuevaTarjetaFigura(c, f.ID)
			t.espejo = j.espejo
			j.figuras[f.ID] = t
		}
		vivos[f.ID] = true
		out = append(out, t.colocar(vw)...)
	}
	for _, g := range l.Graficos() {
		t := j.tarjetas[g.ID]
		if t == nil {
			t = nuevaTarjetaGrafico(c, g.ID)
			j.tarjetas[g.ID] = t
		}
		vivos[g.ID] = true
		x, y := posicionDe(g)
		if t.modo == gestoMover {
			x, y = x+t.desp.DX, y+t.desp.DY
		}
		c.colocarFlotante(t, &t.clave, x, y, vw, fmt.Sprint(l.version, vw.z, t.editando, t.modo, t.medid))
		out = append(out, t)
	}
	for _, s := range l.Segmentaciones() {
		t := j.segmentos[s.ID]
		if t == nil {
			t = nuevaTarjetaSegmentacion(c, s.ID)
			j.segmentos[s.ID] = t
		}
		vivos[s.ID] = true
		x, y := s.Posicion()
		if t.moviendo {
			x, y = x+t.desp.DX, y+t.desp.DY
		}
		z := vw.z
		t.Move(vw.flota(x, y))
		m := t.medida()
		t.Resize(fyne.NewSize(m.Width*z, m.Height*z))
		t.Refresh()
		out = append(out, t)
	}
	for id := range j.tarjetas {
		if !vivos[id] {
			delete(j.tarjetas, id)
		}
	}
	for id := range j.segmentos {
		if !vivos[id] {
			delete(j.segmentos, id)
		}
	}
	for id := range j.figuras {
		if !vivos[id] {
			delete(j.figuras, id)
		}
	}
	return out
}

// colocarFlotante mueve la tarjeta y, si ha cambiado lo que la pinta (`clave`), la
// rehace: una tarjeta que solo se desplaza con la hoja no recalcula su gráfico.
func (c *Lienzo) colocarFlotante(t *TarjetaGrafico, ultima *string, x, y float32, vw vista, clave string) {
	z := vw.z
	t.Move(vw.flota(x, y))
	if *ultima != clave || t.tam.IsZero() {
		*ultima = clave
		t.Refresh()
	}
	t.Resize(fyne.NewSize(t.tam.Width*z, t.tam.Height*z))
}

// refrescarTarjetas obliga a rehacer las tarjetas en el próximo pintado (su medida ha
// cambiado sin que cambie el libro: el editor ha crecido o encogido).
func (c *Lienzo) refrescarTarjetas() {
	for _, t := range c.tarjetas {
		t.clave = ""
	}
	c.Rejilla.Refresh()
}

// SeparacionChipEnlace es el aire entre la celda y el chip de su enlace (`top + 4`).
const SeparacionChipEnlace = 4

// figuraConEnlace es la figura elegida, si lleva enlace.
func (c *Lienzo) figuraConEnlace() *Figura {
	if f, ok := c.Libro.Figura(c.figuraElegida); ok && f.Link != "" {
		return &f
	}
	return nil
}

// chipEnlace es el chip del enlace de la celda activa o de la figura elegida (`linkChip` de la
// web, un `Button` secundario `xs` con `href`): debajo, con la máquina o el correo, y abre el
// destino al pulsarlo. Va con los flotantes
// porque vive en las coordenadas de la rejilla y tiene que seguirla al desplazarse. nil si
// la celda no tiene enlace o se está escribiendo en ella.
func (c *Lienzo) chipEnlace(vw vista) *ui.Boton {
	rj, fig := c.Rejilla, c.figuraConEnlace()
	href := ""
	if fig != nil {
		href = fig.Link
	} else if !rj.editando {
		href = c.Libro.Enlace(rj.sel.C, rj.sel.F)
	}
	if href == "" {
		return nil
	}
	if c.chip == nil {
		c.chip = ui.NuevoBoton("", func() {
			rj.abrirDestino(c.chipHref)
			rj.recuperarFoco() // tras abrir, las flechas siguen moviendo la selección
		}).Con(ui.Secundario, ui.TallaXS)
		c.chip.Icono = iconos.Enlace
	}
	if texto := rotuloEnlace(href); c.chip.Texto != texto || c.chipHref != href {
		c.chip.Texto, c.chipHref = texto, href
		c.chip.Rotulo = c.t("sheet.link.open", i18n.Vars{"url": href})
		c.chip.Refresh()
	}
	pos := fyne.NewPos(vw.x(rj.sel.C), vw.y(rj.sel.F)+vw.alto(rj.sel.F))
	if fig != nil {
		env := dibujo.Envolvente(fyne.NewSize(float32(fig.W), float32(fig.H)), fig.Rot)
		pos = vw.flota(float32(fig.X), float32(fig.Y+fig.H/2)+env.Height/2)
	}
	c.chip.Move(pos.AddXY(0, SeparacionChipEnlace))
	c.chip.Resize(c.chip.MinSize())
	return c.chip
}
