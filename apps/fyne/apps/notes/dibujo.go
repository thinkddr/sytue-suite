// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/dibujo"
)

// DIBUJAR EN UNA NOTA: «Dibujo…» del menú «+» y de «/» abre una hoja (dibujo_lienzo.go) y, al
// insertarla, deja su imagen en el texto. Es un adjunto PNG como otro cualquiera, así que la ve
// la web y va en lo que se exporta, y lleva los trazos dentro: «Editar el dibujo», en el menú de la
// imagen, la vuelve a abrir.

// tintasDibujo son las de la hoja, que es siempre blanca. El nombre del negro es propio; los demás,
// los de las etiquetas de estado.
var tintasDibujo = []struct {
	color color.NRGBA
	clave string
}{
	{color.NRGBA{R: 0x1f, G: 0x29, B: 0x37, A: 255}, ""},
	{color.NRGBA{R: 0xdc, G: 0x26, B: 0x26, A: 255}, "editor.statusRed"},
	{color.NRGBA{R: 0xea, G: 0xb3, B: 0x08, A: 255}, "editor.statusYellow"},
	{color.NRGBA{R: 0x16, G: 0xa3, B: 0x4a, A: 255}, "editor.statusGreen"},
	{color.NRGBA{R: 0x25, G: 0x63, B: 0xeb, A: 255}, "editor.statusBlue"},
	{color.NRGBA{R: 0x93, G: 0x33, B: 0xea, A: 255}, "editor.statusPurple"},
}

const (
	// La hoja nueva tiene la forma del hueco, entre estas dos.
	hojaMasBaja, hojaMasAlta = 0.25, 1.3
	// altoMinimoHoja es el que tiene aunque no quepa: entonces se desplaza el diálogo.
	altoMinimoHoja float32 = 100
)

// dialogoDibujo es el diálogo abierto.
type dialogoDibujo struct {
	p       *Pantalla
	lienzo  *lienzoDibujo
	dial    *ui.Dialogo
	guardar *ui.Boton
	// alDia pone al día la barra.
	alDia []func()
	// alGuardar guarda el dibujo fuera del hilo de la interfaz y dice si se ha podido.
	alGuardar func(dibujo.Dibujo) bool
}

func (p *Pantalla) textoDibujo(clave string) string { return textosDibujo.En(p.tr.Locale(), clave) }

// dibujarEnCuerpo es «Dibujo…»: una hoja nueva, y al insertarla, su imagen en el cursor.
func (p *Pantalla) dibujarEnCuerpo(id string, ed *EditorNota) {
	if p.win == nil {
		return
	}
	d := &dialogoDibujo{p: p, alGuardar: func(h dibujo.Dibujo) bool {
		a, ok := p.adjuntoDibujado(id, "", h)
		if ok && p.guardarDibujado(id, a) {
			p.enHilo(func() { ed.InsertarAdjunto(a); ed.reenfocar() })
			return true
		}
		return false
	}}
	d.abrir(dibujo.Dibujo{Ancho: dibujo.AnchoHoja}, p.tr.T("editor.insert", nil))
}

// dibujoDe es el que lleva dentro la imagen de ese `src`, si es un dibujo.
func (p *Pantalla) dibujoDe(src string) (Adjunto, dibujo.Dibujo, bool) {
	a, ok := p.adjuntoDeEnlace(src)
	if !ok || a.Type != "image/png" {
		return a, dibujo.Dibujo{}, false
	}
	b, err := a.contenido()
	if err != nil {
		return a, dibujo.Dibujo{}, false
	}
	h, ok := dibujo.Leer(b)
	return a, h, ok
}

// editarDibujo abre el de una imagen del texto. Se guarda con el mismo id: el texto no cambia, y no
// se queda en la nota el de antes.
func (p *Pantalla) editarDibujo(id string, ed *EditorNota, src string) {
	a, h, ok := p.dibujoDe(src)
	if !ok || p.win == nil {
		return
	}
	d := &dialogoDibujo{p: p, alGuardar: func(h dibujo.Dibujo) bool {
		nuevo, ok := p.adjuntoDibujado(id, a.ID, h)
		if nuevo.Name = a.Name; !ok || !p.guardarDibujado(id, nuevo) {
			return false
		}
		p.enHilo(func() { ed.repintar(); ed.reenfocar() })
		return true
	}}
	d.abrir(h, p.tr.T("common.save", nil))
}

// adjuntoDibujado es la imagen de la hoja, si cabe en la nota: en el sitio del adjunto `de`, o
// además de los que hay. Si no cabe se dice, y el dibujo sigue abierto.
func (p *Pantalla) adjuntoDibujado(id, de string, h dibujo.Dibujo) (Adjunto, bool) {
	b, err := h.PNG()
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), "")
		return Adjunto{}, false
	}
	a := nuevoAdjunto(p.textoDibujo(textoDibujo)+".png", "image/png", b, time.Now())
	queda := MaxDatosNota - p.ocupaNota(id)
	if de != "" {
		a.ID = de
		if antes, ok := p.adjuntoGuardado(id, de); ok {
			queda += int64(len(antes.DataURL))
		}
	}
	if ocupaAdjunto(a.Size) > queda {
		p.avisar(ui.AvisoPeligro, p.tr.T("editor.attachTooLarge", nil), "")
		return Adjunto{}, false
	}
	return a, true
}

// adjuntoGuardado es el que tiene ahora la nota con ese id.
func (p *Pantalla) adjuntoGuardado(id, adjunto string) (a Adjunto, hay bool) {
	p.enHiloEsperar(func() {
		n, _ := p.nota(id)
		if i := slices.IndexFunc(n.Adjuntos, func(x Adjunto) bool { return x.ID == adjunto }); i >= 0 {
			a, hay = n.Adjuntos[i], true
		}
	})
	return a, hay
}

// guardarDibujado pone el adjunto en la nota, en el sitio del que tenga su id. Mira que haya
// quedado: en un conflicto se pregunta, y mientras no se puede dar el dibujo por guardado.
func (p *Pantalla) guardarDibujado(id string, a Adjunto) bool {
	err := p.cambiarAdjuntos(id, func(as []Adjunto) []Adjunto {
		as = slices.Clone(as)
		if i := slices.IndexFunc(as, func(x Adjunto) bool { return x.ID == a.ID }); i >= 0 {
			as[i] = a
			return as
		}
		return append(as, a)
	})
	if err != nil {
		return false
	}
	guardado, hay := p.adjuntoGuardado(id, a.ID)
	return hay && guardado.DataURL == a.DataURL
}

// ---- El diálogo ----

func (d *dialogoDibujo) abrir(h dibujo.Dibujo, guardar string) {
	p := d.p
	hueco := func() fyne.Size { return fyne.NewSize(p.anchoVentana(), p.altoVentana()) }
	var barra *fyne.Container
	cabe := func(ancho float32) float32 {
		h := hueco()
		tope := ui.FraccionAltoDialogo * (h.Height - 2*ui.MargenDialogo)
		if h.Width < ui.Estrecho {
			tope = h.Height - ui.HuecoHoja
		}
		// Y los márgenes del cuerpo del diálogo.
		return max(altoMinimoHoja, tope-ui.AltoCabeceraDialogo()-ui.AltoPieDialogo(d.dial.Pie)-ui.AltoA(barra, ancho)-huecoHojaDibujo-tema.Espacio(6)-2*tema.Borde)
	}
	ancho := func() float32 { return ui.AnchoCuerpoTalla(ui.DialogoXL, hueco()) }
	d.lienzo = nuevoLienzoDibujo(h, p.textoDibujo(textoHoja), func() float32 { return cabe(ancho()) })
	d.lienzo.alCambiar = d.ponerAlDia
	barra = d.barra()
	d.guardar = ui.NuevoBoton(guardar, d.aceptar)
	d.dial = ui.NuevoDialogo(p.textoDibujo(textoDibujo), container.New(repartoHoja{}, barra, d.lienzo)).
		Con(ui.DialogoXL, container.New(ui.PieAcciones{},
			ui.NuevoBoton(p.tr.T("common.cancel", nil), d.cancelar).Con(ui.Secundario, ui.TallaMD), d.guardar))
	d.dial.AlCerrar, d.dial.NoDescartable, d.dial.Foco = d.cancelar, true, d.lienzo
	if h.Alto == 0 {
		w := ancho()
		forma := max(hojaMasBaja, min(hojaMasAlta, cabe(w)/max(w, 1)))
		d.lienzo.hoja.Alto = float32(int(h.Ancho * forma))
	}
	d.ponerAlDia()
	p.mostrar(d.dial)
}

func (d *dialogoDibujo) ponerAlDia() {
	for _, f := range d.alDia {
		f()
	}
	if d.guardar != nil {
		if inerte := len(d.lienzo.pasado) == 0 || len(d.lienzo.hoja.Trazos) == 0; inerte != d.guardar.Inerte {
			d.guardar.Inerte = inerte
			d.guardar.Refresh()
		}
	}
}

// cancelar pregunta si hay algo que perder.
func (d *dialogoDibujo) cancelar() {
	switch {
	case d.guardar.Cargando:
	case len(d.lienzo.pasado) == 0:
		d.dial.Cerrar()
	default:
		p := d.p
		p.confirmar(p.textoDibujo(textoDescartar), p.textoDibujo(textoSePierde), p.tr.T("capture.discard", nil), d.dial.Cerrar)
	}
}

// aceptar guarda. El diálogo no se cierra hasta que está guardado: si no cabe o falla, el dibujo
// sigue ahí.
func (d *dialogoDibujo) aceptar() {
	if d.guardar.Cargando || d.lienzo.enCurso() {
		return
	}
	d.ocupar(true)
	h := d.lienzo.hoja // los trazos hechos ya no cambian
	if !d.p.iniciar(func() {
		ok := d.alGuardar(h)
		d.p.enHilo(func() {
			d.ocupar(false)
			if ok {
				d.dial.Cerrar()
			}
		})
	}) {
		d.ocupar(false)
	}
}

func (d *dialogoDibujo) ocupar(si bool) {
	d.guardar.Cargando = si
	d.guardar.Refresh()
}

// barra son los útiles, sus tres grosores, las tintas y la historia. Parte en las líneas que haga
// falta.
func (d *dialogoDibujo) barra() *fyne.Container {
	p, l := d.p, d.lienzo
	boton := func(i iconos.Icono, glifo, rotulo string, fn func(), estado func(*ui.BotonIcono)) *ui.BotonIcono {
		b := ui.NuevoBotonIcono(i, rotulo, fn)
		if glifo != "" {
			b.Glifo = iconos.TrazoDeRuta(glifo, iconos.TallaSM, color.NRGBA{A: 255})
		}
		b.Trazo, b.TrazoEncima = "text", "text"
		d.alDia = append(d.alDia, func() { estado(b); b.Refresh() })
		return b
	}
	util := func(i iconos.Icono, glifo, texto string, u utilDibujo) fyne.CanvasObject {
		return boton(i, glifo, p.textoDibujo(texto), func() { l.util = u; d.ponerAlDia() }, func(b *ui.BotonIcono) {
			b.Pulsado, b.Trazo = l.util == u, "text"
			if b.Pulsado {
				b.Trazo = "primary-text"
			}
		})
	}
	celda := float32(LadoBotonEd)
	if ui.EsTactil() {
		celda = ui.SueloTactilBarra
	}
	muestra := func(c color.NRGBA, lado float32, rotulo string, elegir func(), estado func(*Muestra)) fyne.CanvasObject {
		m := NuevaMuestra(c, lado, 2, rotulo, func() { elegir(); d.ponerAlDia() })
		m.Celda = celda
		d.alDia = append(d.alDia, func() { estado(m); m.Refresh() })
		return m
	}
	piezas := make([]fyne.CanvasObject, 0, 10+len(tintasDibujo))
	piezas = append(piezas,
		util(iconos.Lapiz, "", textoBoligrafo, utilBoligrafo),
		util(iconos.Rotulador, "", textoRotulador, utilRotulador),
		util(iconos.Ninguno, GomaD, textoGoma, utilGoma))
	v := p.variante()
	for i, texto := range []string{textoFino, textoMedio, textoGrueso} {
		piezas = append(piezas, muestra(tema.Color("text", v), float32(5+4*i), p.textoDibujo(texto),
			func() { l.grosor = i }, func(m *Muestra) { m.Activa = l.grosor == i }))
	}
	for i, t := range tintasDibujo {
		nombre := p.textoDibujo(textoNegro)
		if i > 0 {
			nombre = p.tr.T(t.clave, nil)
		}
		piezas = append(piezas, muestra(t.color, 18, nombre, func() {
			l.tinta = t.color
			if l.util == utilGoma { // quien elige un color quiere pintar
				l.util = utilBoligrafo
			}
		}, func(m *Muestra) { m.Activa = l.tinta == t.color && l.util != utilGoma }))
	}
	dedo := boton(iconos.Dedo, "", p.textoDibujo(textoDedo), func() { l.conDedo = !l.conDedo; d.ponerAlDia() }, func(b *ui.BotonIcono) {
		b.Pulsado = l.conDedo
		if l.visto != b.Visible() {
			b.Hidden = !l.visto
			if d.dial != nil {
				d.dial.Cuerpo.Refresh()
				d.dial.Recolocar()
			}
		}
	})
	piezas = append(piezas,
		boton(iconos.Deshacer, "", p.tr.T("editor.undo", nil), l.deshacer, func(b *ui.BotonIcono) { b.Inerte = len(l.pasado) == 0 }),
		boton(iconos.Rehacer, "", p.tr.T("editor.redo", nil), l.rehacer, func(b *ui.BotonIcono) { b.Inerte = len(l.futuro) == 0 }),
		boton(iconos.Papelera, "", p.textoDibujo(textoVaciar), l.vaciar, func(b *ui.BotonIcono) { b.Inerte = len(l.hoja.Trazos) == 0 }),
		dedo)
	return container.New(ui.Flujo{Hueco: tema.Espacio(0.5)}, piezas...)
}

// repartoHoja pone la barra y, debajo, la hoja.
type repartoHoja struct{}

var huecoHojaDibujo = tema.Espacio(2)

func (repartoHoja) AltoCon(objs []fyne.CanvasObject, ancho float32) float32 {
	return ui.AltoA(objs[0], ancho) + huecoHojaDibujo + ui.AltoA(objs[1], ancho)
}

func (repartoHoja) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(1, objs[0].MinSize().Height+huecoHojaDibujo+altoMinimoHoja)
}

func (repartoHoja) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	barra := ui.AltoA(objs[0], t.Width)
	objs[0].Move(fyne.Position{})
	objs[0].Resize(fyne.NewSize(t.Width, barra))
	objs[1].Move(fyne.NewPos(0, barra+huecoHojaDibujo))
	objs[1].Resize(fyne.NewSize(t.Width, max(0, t.Height-barra-huecoHojaDibujo)))
}
