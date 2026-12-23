// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"log/slog"
	"maps"
	"slices"
)

// Lo que este equipo recuerda de Notepads, por persona: lo último abierto (los «Recientes»
// de «Ir a»), dónde están sus plantillas y qué cuadernos mira como tablero. Son de quien
// mira y de este aparato; la web guarda lo mismo, con la misma forma
// (`client/recuerdos.ts`). Aquí va en el almacén cifrado de la persona, el de la cola y los
// borradores, y al cerrar sesión se borra con él.
//
// Solo lugares y títulos, y NUNCA de una nota cifrada: su título es parte de lo que la
// clave protege. De un cuaderno cifrado se recuerda el cuaderno.

// Reciente es lo último abierto: una nota, o un cuaderno (sin `nota`).
type Reciente struct {
	Cuaderno string `json:"cuaderno"`
	Nota     string `json:"nota,omitempty"`
	Titulo   string `json:"titulo"`
}

const (
	espacioRecuerdos = "notes-recuerdos"
	// topeRecientes es cuántos se guardan y recientesEnIrA cuántos se enseñan sin escribir.
	topeRecientes  = 20
	recientesEnIrA = 8
)

// recuerdos es lo guardado, ya en memoria.
type recuerdos struct {
	recientes  []Reciente
	plantillas []Reciente
	// tableros es la etiqueta que reparte en columnas cada cuaderno que se mira así.
	tableros map[string]string
}

// conReciente es `lista` con `r` el primero, sin repetirlo y sin pasar del tope.
func conReciente(lista []Reciente, r Reciente) []Reciente {
	out := []Reciente{r}
	for _, x := range lista {
		if (x.Cuaderno != r.Cuaderno || x.Nota != r.Nota) && len(out) < topeRecientes {
			out = append(out, x)
		}
	}
	return out
}

// plantillasAlDia son las plantillas propias que se conocen, puestas al día con las del
// cuaderno que se acaba de leer: las suyas son las que tenga marcadas AHORA, y las de los
// demás se quedan.
func plantillasAlDia(sabidas []Reciente, cuaderno string, suyas []Reciente) []Reciente {
	return append(slices.DeleteFunc(slices.Clone(sabidas), func(p Reciente) bool { return p.Cuaderno == cuaderno }), suyas...)
}

// leerRecuerdos trae los de quien ha entrado; lo que no se pueda leer empieza de cero.
func (p *Pantalla) leerRecuerdos() {
	p.recuerdos = recuerdos{}
	if p.Almacen == nil {
		return
	}
	de := p.claveAlmacen()
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "recientes", &p.recuerdos.recientes)
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "plantillas", &p.recuerdos.plantillas)
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "tableros", &p.recuerdos.tableros)
}

// guardarRecuerdo lo deja en el almacén. Sin él, o si no se puede, vale para esta sesión: no
// es trabajo de nadie, y no se avisa.
func (p *Pantalla) guardarRecuerdo(clave string, v any) {
	if p.Almacen == nil || !p.vigente() {
		return
	}
	if err := p.Almacen.Write(p.claveAlmacen(), espacioRecuerdos, clave, v); err != nil {
		slog.Debug("notes: no se ha podido guardar un recuerdo", "clave", clave, "error", err)
	}
}

// verTablero mira el cuaderno abierto como tablero de esa etiqueta; vacía, deja de mirarlo.
func (p *Pantalla) verTablero(etiqueta string) {
	p.cerrarEditor()
	if p.edicion != nil {
		return
	}
	m := maps.Clone(p.recuerdos.tableros)
	if m == nil {
		m = map[string]string{}
	}
	delete(m, p.activo.ID)
	if etiqueta != "" {
		m[p.activo.ID] = etiqueta
	}
	p.recuerdos.tableros, p.fueraDelTablero, p.propia = m, false, sitioPropio{}
	p.guardarRecuerdo("tableros", m)
	p.Repintar()
}

// apuntarLugar pone al día el camino, los recientes y las plantillas propias con lo que
// hay abierto. La llama cada repintado, y solo cambia algo si algo ha cambiado. Con las
// notas de ESTE cuaderno ya leídas: antes no se sabe si la elegida existe.
func (p *Pantalla) apuntarLugar() {
	if p.vista != VistaCuaderno || p.activo.ID == "" || p.cuadernoLeido != p.activo.ID {
		return
	}
	n, hay := p.notaAbierta()
	arbol := p.activo.Vista == VistaArbol
	p.camino = p.camino.visitar(lugar{p.activo.ID, n.ID}, !arbol)
	r := Reciente{Cuaderno: p.activo.ID, Titulo: p.activo.Titulo}
	if hay && !p.activo.Cifrado && (arbol || p.llegada == n.ID) {
		r.Nota, r.Titulo = n.ID, p.resumenNota(n)
	}
	if rs := p.recuerdos.recientes; len(rs) == 0 || rs[0] != r {
		p.recuerdos.recientes = conReciente(rs, r)
		p.guardarRecuerdo("recientes", p.recuerdos.recientes)
	}
	if p.activo.Cifrado {
		return
	}
	if lista := plantillasAlDia(p.recuerdos.plantillas, p.activo.ID, p.plantillasDe(p.notas)); !slices.Equal(lista, p.recuerdos.plantillas) {
		p.recuerdos.plantillas = lista
		p.guardarRecuerdo("plantillas", lista)
	}
}

// resumenNota es cómo se nombra una nota en una lista: su título o cómo empieza (el
// `resumenNota` de client/diario.ts).
func (p *Pantalla) resumenNota(n Nota) string {
	if n.Cifrada {
		return p.tr.T("crypto.locked", nil)
	}
	return cmp.Or(n.Titulo, principioDoc(n.Doc, 80))
}

// plantillasDe son las de `notas` marcadas como plantilla.
func (p *Pantalla) plantillasDe(notas []Nota) []Reciente {
	var out []Reciente
	for _, n := range notas {
		if marcada(n.Datos, clavePlantilla) {
			out = append(out, Reciente{Cuaderno: n.Cuaderno, Nota: n.ID, Titulo: p.resumenNota(n)})
		}
	}
	return out
}
