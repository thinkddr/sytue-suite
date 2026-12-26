// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"context"
	"image/color"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// Los puntos del mini-mes: qué días tienen algo, con el color de sus calendarios. Si la
// vista ya trae el mes entero son sus eventos; si no (la semana, el día, la agenda), se
// pide el mes aparte y una vez. Es un adorno del menú: si falla, se queda sin puntos y no
// se avisa de nada.

// miniCargado es lo pedido para el mes del mini-mes. Uno nuevo por carga: una respuesta
// para otro mes, o de antes de guardar algo, ya no es la suya y se tira.
type miniCargado struct {
	clave  string
	porCal map[string][]api.Instance
}

// rangoMini son los 42 días del mini-mes.
func (p *Pantalla) rangoMini() (desde, hasta time.Time) { return Rango(VistaMes, p.Cursor, p.zona()) }

// miniEnLaVista dice si lo cargado para la vista cubre el mini-mes.
func (p *Pantalla) miniEnLaVista() bool {
	desde, hasta := p.rango()
	ini, fin := p.rangoMini()
	return !ini.Before(desde) && !fin.After(hasta)
}

// cargarMini pide lo que falte del mes del mini-mes, si la vista no lo trae.
func (a *App) cargarMini() {
	p := a.P
	if a.Cal == nil || p.miniEnLaVista() {
		return
	}
	desde, hasta := p.rangoMini()
	clave := desde.Format(time.RFC3339)
	ya := map[string][]api.Instance{}
	if a.mini != nil && a.mini.clave == clave {
		ya = a.mini.porCal
	}
	var faltan []string
	for _, c := range a.todos() {
		if _, ok := ya[c.ID]; !ok && p.visible(c.ID) {
			faltan = append(faltan, c.ID)
		}
	}
	if len(faltan) == 0 {
		return
	}
	mini := &miniCargado{clave: clave, porCal: ya}
	a.mini = mini
	a.lanzar(func(vida context.Context) {
		ctx, parar := context.WithTimeout(vida, plazo)
		defer parar()
		type par struct {
			id   string
			inst []api.Instance
			err  error
		}
		pares := make(chan par, len(faltan))
		for _, id := range faltan {
			go func() {
				inst, err := a.Cal.Instances(ctx, id, desde, hasta)
				pares <- par{id, inst, err}
			}()
		}
		llegados := map[string][]api.Instance{}
		for range faltan {
			if r := <-pares; r.err == nil {
				llegados[r.id] = r.inst
			}
		}
		a.enUI(func() {
			if a.mini != mini || len(llegados) == 0 {
				return
			}
			for id, inst := range llegados {
				mini.porCal[id] = inst
			}
			a.pintar()
		})
	})
}

// ponerPuntosMini deja en la pantalla los puntos del mes del cursor. Un calendario oculto
// o un evento rechazado que no se enseña tampoco los pone.
func (a *App) ponerPuntosMini() {
	p := a.P
	eventos := p.Eventos
	if !p.miniEnLaVista() {
		eventos = nil
		desde, _ := p.rangoMini()
		if a.mini != nil && a.mini.clave == desde.Format(time.RFC3339) {
			for _, o := range Fundir(a.todos(), p.Visibles, a.mini.porCal, p.SinConexion) {
				if !OcultoPorRechazo(p.ajustes(), o, a.Correo) {
					eventos = append(eventos, o)
				}
			}
		}
	}
	p.puntosMini = map[int][]color.NRGBA{}
	dias := Dias(p.Cursor, p.zona())
	for i, filas := range porDia(dias, p.zona(), eventos) {
		for _, f := range filas[:min(len(filas), maxPuntosMini)] {
			k := claveDia(dias[i])
			p.puntosMini[k] = append(p.puntosMini[k], colorPunto(f.O))
		}
	}
}

// claveDia es el día como número: 20261222.
func claveDia(d time.Time) int { return d.Year()*10000 + int(d.Month())*100 + d.Day() }
