// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// ATRÁS Y ADELANTE por los cuadernos y las notas que se han ido abriendo, como en un
// navegador. Vive en memoria: es el camino de esta sesión, no un historial guardado.
// Espejo de `client/recorrido.ts`, con los casos de `testdata/recorrido.json`.

// lugar es un cuaderno y, si se abrió, una nota suya.
type lugar struct{ cuaderno, nota string }

// camino son los lugares por los que se ha pasado y en cuál se está. Su cero es «no se ha abierto nada».
type camino struct {
	lugares []lugar
	i       int
}

const topeRecorrido = 50

// visitar apunta que se ha llegado a `l`. Lo que quedaba por delante se olvida, como al
// pulsar un enlace después de volver atrás. Con `dentro`, elegir una nota del MISMO cuaderno
// no es ir a otro sitio —en una lista se pasa de una a otra leyendo—: se apunta en el lugar
// en el que se está. Igual en un árbol recién abierto, sin nota aún.
func (r camino) visitar(l lugar, dentro bool) camino {
	if len(r.lugares) > 0 {
		aqui := r.lugares[r.i]
		if aqui.cuaderno == l.cuaderno {
			// Soltar la nota (Escape, volver a la lista) tampoco es ir a otro sitio.
			if l.nota == "" || aqui.nota == l.nota {
				return r
			}
			if dentro || aqui.nota == "" {
				r.lugares = slices.Clone(r.lugares)
				r.lugares[r.i] = l
				return r
			}
		}
		r.lugares = r.lugares[:r.i+1]
	}
	r.lugares = append(slices.Clone(r.lugares), l)
	r.lugares = r.lugares[max(0, len(r.lugares)-topeRecorrido):]
	r.i = len(r.lugares) - 1
	return r
}

// paso es el recorrido un lugar atrás (−1) o adelante (1), saltando lo que ya no `existe`;
// falso si no hay.
func (r camino) paso(d int, existe func(lugar) bool) (camino, bool) {
	for i := r.i + d; i >= 0 && i < len(r.lugares); i += d {
		if existe(r.lugares[i]) {
			r.i = i
			return r, true
		}
	}
	return r, false
}

// existeLugar dice si a un lugar aún se puede volver: el cuaderno sigue en la lista y, si es el
// abierto, la nota también. La de otro se sabrá al llegar.
func (p *Pantalla) existeLugar(l lugar) bool {
	if !slices.ContainsFunc(p.cuadernos, func(c Cuaderno) bool { return c.ID == l.cuaderno }) {
		return false
	}
	if l.cuaderno != p.activo.ID || l.nota == "" {
		return true
	}
	_, ok := p.nota(l.nota)
	return ok
}

// destinoDe es adónde llevan Atrás (−1) y Adelante (1). Desde otra vista —Tareas, Buscar…—,
// atrás es volver al cuaderno en el que se estaba.
func (p *Pantalla) destinoDe(d int) (camino, bool) {
	if d < 0 && p.vista != VistaCuaderno {
		r := p.camino
		return r, len(r.lugares) > 0 && p.existeLugar(r.lugares[r.i])
	}
	return p.camino.paso(d, p.existeLugar)
}

// recorrer va un lugar atrás o adelante, si lo hay.
func (p *Pantalla) recorrer(d int) {
	r, ok := p.destinoDe(d)
	if !ok {
		return
	}
	l := r.lugares[r.i]
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	p.camino = r
	otro := l.cuaderno != p.activo.ID
	p.abrirResultado(api.NoteHit{ID: l.nota, NotebookID: l.cuaderno})
	p.deVuelta = otro
}

// nombreDeLugar es cómo se llama un lugar en el menú: su nota o, si no, su cuaderno.
func (p *Pantalla) nombreDeLugar(l lugar) string {
	if n, ok := p.nota(l.nota); ok && !n.Cifrada {
		if s := p.resumenNota(n); s != "" {
			return s
		}
	}
	for _, r := range p.recuerdos.recientes {
		if r.Cuaderno == l.cuaderno && r.Nota == l.nota && r.Titulo != "" {
			return r.Titulo
		}
	}
	for _, c := range p.cuadernos {
		if c.ID == l.cuaderno && c.Titulo != "" {
			return c.Titulo
		}
	}
	return p.tr.T("notebook.untitled", nil)
}
