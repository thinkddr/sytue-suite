// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// # Moverse por la foto en la mesa
//
// Con cualquier herramienta: la rueda amplía, y con Alt gira; el botón del medio, o la barra espaciadora
// y arrastrar, la recorren; dos dedos la amplían y la llevan. Con la lupa, además, tocar acerca —con Alt,
// aleja—, arrastrar de lado amplía desde donde se pulsó y con Mayúsculas marca a qué acercarse. Es lo de
// `useMirada.ts`.

const (
	gestoCorrer = "correr"
	gestoLupa   = "lupa"

	// deUnaVez es lo que se amplía con cada pulsación de un botón; porToque, con cada toque de la lupa.
	deUnaVez, porToque = 1.5, 2.0
	// Una muesca de la rueda son veinticinco: un cuarto más, o cinco grados.
	deLaRueda, gradosDeRueda = 100, 0.2
	deLaLupa                 = 150 // lo que hay que arrastrar para ampliar `e` veces
)

// paseo es lo que se está haciendo para mirar a otro lado.
type paseo struct {
	// medio es que se tiene pulsado ese botón del ratón, y barra, la espaciadora.
	medio, barra bool
	// erre es que se tiene pulsada esa letra: la forma que se está dibujando gira (figuras_editor.go).
	erre bool
	// de es desde dónde se miraba al empezar el gesto. Con la lupa, movida es que ya no es un toque, y
	// marca, que lo que se hace es marcar a qué acercarse: hasta es la otra esquina.
	de            mirada
	marca, movida bool
	hasta         fyne.Position
	dosDedos
}

var (
	_ fyne.Scrollable   = (*LienzoEditor)(nil)
	_ desktop.Mouseable = (*LienzoEditor)(nil)
	_ mobile.Touchable  = (*LienzoEditor)(nil)
	_ mobile.Movable    = (*LienzoEditor)(nil)
)

// Scrolled es la rueda.
func (l *LienzoEditor) Scrolled(e *fyne.ScrollEvent) {
	conLaRueda(l, float64(e.Scrolled.DY), l.desdeElCentro(e.Position))
}

func conLaRueda(l seMira, d float64, en punto) {
	if altPulsada() {
		girar(l, -d*gradosDeRueda, en)
	} else {
		ampliar(l, math.Exp(d/deLaRueda), en)
	}
}

// MouseDown y MouseUp solo miran el botón del medio: lo demás son toques y arrastres.
func (l *LienzoEditor) MouseDown(e *desktop.MouseEvent) {
	l.andando.medio = e.Button == desktop.MouseButtonTertiary
}

// MouseUp lo suelta.
func (l *LienzoEditor) MouseUp(*desktop.MouseEvent) { l.andando.medio = false }

// MouseDown y MouseUp son del lienzo también encima de lo que lleva el foco, que está delante.
func (m *mandoLienzo) MouseDown(e *desktop.MouseEvent) { m.l.MouseDown(e) }

// MouseUp lo suelta.
func (m *mandoLienzo) MouseUp(e *desktop.MouseEvent) { m.l.MouseUp(e) }

// MouseDown es de quien los reparte, si lo mira.
func (m *puntoConFoco) MouseDown(e *desktop.MouseEvent) {
	if l, vale := m.de.(desktop.Mouseable); vale {
		l.MouseDown(e)
	}
}

// MouseUp también.
func (m *puntoConFoco) MouseUp(e *desktop.MouseEvent) {
	if l, vale := m.de.(desktop.Mouseable); vale {
		l.MouseUp(e)
	}
}

// MouseDown y MouseUp son del lienzo.
func (d *guiasConFoco) MouseDown(e *desktop.MouseEvent) { d.l.MouseDown(e) }

// MouseUp lo suelta.
func (d *guiasConFoco) MouseUp(e *desktop.MouseEvent) { d.l.MouseUp(e) }

func (l *LienzoEditor) paseando() bool { return l.andando.medio || l.andando.barra }

// seSale dice si la foto no cabe en la mesa por algún lado.
func (l *LienzoEditor) seSale() bool {
	if l.hueco.ancho <= 0 {
		return false
	}
	va := l.mirada().corrida(l.hueco, 1e6, 1e6) // hasta donde deja
	return va.X > 0 || va.Y > 0
}

// dePaseo dice si el gesto es de mirar a otro lado.
func (l *LienzoEditor) dePaseo() bool { return l.gesto == gestoCorrer || l.gesto == gestoLupa }

// empezarPaseo coge la foto para llevarla, o la lupa.
func (l *LienzoEditor) empezarPaseo(gesto string) {
	l.gesto, l.andando.de = gesto, l.mirada()
	l.andando.marca, l.andando.movida = gesto == gestoLupa && mayusPulsada(), false
}

// seguirPaseo la lleva hasta ahí. Dice si lo que se hace es eso.
func (l *LienzoEditor) seguirPaseo(a fyne.Position) bool {
	p := &l.andando
	switch l.gesto {
	case gestoCorrer:
		l.mirar(func(v mirada, h huecoDeFoto) mirada {
			de := p.de
			de.Giro = v.Giro
			return de.corrida(h, float64(a.X-l.desde.X), float64(a.Y-l.desde.Y))
		})
	case gestoLupa:
		p.movida = p.movida || lejos(a, l.desde) >= sinQuerer
		switch {
		case !p.movida:
		case p.marca:
			p.hasta = a
			l.Refresh()
		default:
			en := l.desdeElCentro(l.desde)
			l.mirar(func(_ mirada, h huecoDeFoto) mirada {
				return p.de.ampliada(h, p.de.Z*math.Exp(float64(a.X-l.desde.X)/deLaLupa), en)
			})
		}
	default:
		return false
	}
	return true
}

// acabarPaseo lo suelta: lo marcado con la lupa es a lo que se acerca.
func (l *LienzoEditor) acabarPaseo() {
	p := &l.andando
	marcado := p.marca && p.movida
	p.marca = false
	if l.gesto == gestoLupa && !p.movida {
		l.tocarConLupa(l.desde)
	}
	if !marcado {
		return
	}
	a, b := l.desdeElCentro(l.desde), l.desdeElCentro(p.hasta)
	l.mirar(func(v mirada, h huecoDeFoto) mirada {
		k := min(h.sitio[0]/max(1, math.Abs(a[0]-b[0])), h.sitio[1]/max(1, math.Abs(a[1]-b[1])))
		return h.mirandoA(v.deMesa(h, punto{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}), v.Z*k, v.Giro)
	})
	l.Refresh() // la marca se quita aunque no haya cambiado nada
}

// tocarConLupa acerca desde ahí, o aleja.
func (l *LienzoEditor) tocarConLupa(p fyne.Position) {
	veces := porToque
	if altPulsada() || l.conBoton() {
		veces = 1 / porToque
	}
	ampliar(l, veces, l.desdeElCentro(p))
}

// colocarMarca pone la de la lupa.
func (r *lienzoEditorRenderer) colocarMarca() {
	l, p := r.l, &r.l.andando
	if r.marca.Hidden = !p.marca || !p.movida; r.marca.Hidden {
		return
	}
	a, b := l.desde, p.hasta
	pos, tam := l.aLaVista(fyne.NewPos(min(a.X, b.X), min(a.Y, b.Y)), fyne.NewSize(max(a.X-b.X, b.X-a.X), max(a.Y-b.Y, b.Y-a.Y)))
	tinta := tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.marca.StrokeColor, r.marca.FillColor = tinta, conVelo(tinta, 0.1)
	r.marca.Move(pos)
	r.marca.Resize(tam)
}

// ---- Con dos dedos ----

// dosDedos son los que hay apoyados, y pellizco, lo que se hace con dos. pellizcado es que hasta que no
// se levanten todos no son de nadie más.
type dosDedos struct {
	dedos      map[int]fyne.Position
	pellizco   *pellizco
	pellizcado bool
}

// pellizco es desde dónde se miraba al empezarlo, lo que había entre los dedos y el punto de en medio.
type pellizco struct {
	de mirada
	d  float64
	en punto
}

// bajar apunta un dedo, y dice si ya son dos.
func (p *dosDedos) bajar(e *mobile.TouchEvent, m *mirilla, v mirada) bool {
	if len(p.dedos) == 0 {
		p.dedos, p.pellizcado = map[int]fyne.Position{}, false
	}
	p.dedos[e.ID] = e.Position
	if len(p.dedos) != 2 {
		return false
	}
	d, en := p.entre(m)
	p.pellizcado, p.pellizco = true, &pellizco{v, d, en}
	return true
}

// llevar lo sigue: con dos, la foto va entre ellos.
func (p *dosDedos) llevar(e *mobile.TouchEvent, m *mirilla, l seMira) {
	if _, hay := p.dedos[e.ID]; !hay {
		return
	}
	p.dedos[e.ID] = e.Position
	if p.pellizco == nil || len(p.dedos) != 2 {
		return
	}
	antes := *p.pellizco
	d, en := p.entre(m)
	l.mirar(func(v mirada, h huecoDeFoto) mirada {
		de := antes.de
		de.Giro = v.Giro
		return de.ampliada(h, de.Z*d/antes.d, antes.en).corrida(h, en[0]-antes.en[0], en[1]-antes.en[1])
	})
}

func (p *dosDedos) levantar(e *mobile.TouchEvent) {
	delete(p.dedos, e.ID)
	p.pellizco = nil
}

// levantarTodos los olvida: el toolkit no dice cuál se levanta si se estaba arrastrando.
func (p *dosDedos) levantarTodos() {
	clear(p.dedos)
	p.pellizco = nil
}

func (p *dosDedos) entre(m *mirilla) (d float64, en punto) {
	var suma fyne.Position
	sitios := make([]fyne.Position, 0, len(p.dedos))
	for _, x := range p.dedos {
		suma, sitios = suma.Add(x), append(sitios, x)
	}
	return max(1, float64(lejos(sitios[0], sitios[1]))), m.desdeElCentro(fyne.NewPos(suma.X/2, suma.Y/2))
}

// TouchDown apunta un dedo. El segundo deshace lo que hubiera empezado el primero.
func (l *LienzoEditor) TouchDown(e *mobile.TouchEvent) {
	if l.lapiz == nil && l.andando.bajar(e, &l.mirilla, l.mirada()) {
		l.CancelarArrastre()
	}
}

// TouchMoved lo sigue.
func (l *LienzoEditor) TouchMoved(e *mobile.TouchEvent) { l.andando.llevar(e, &l.mirilla, l) }

// TouchUp y TouchCancel lo levantan.
func (l *LienzoEditor) TouchUp(e *mobile.TouchEvent) { l.andando.levantar(e) }

// TouchCancel es que se ha ido de la foto.
func (l *LienzoEditor) TouchCancel(e *mobile.TouchEvent) { l.andando.levantar(e) }
