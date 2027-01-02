// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"cmp"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/buscar"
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
	// topeBusquedas es cuántas búsquedas se recuerdan.
	topeBusquedas = 8
	// ordenDelDiario es la clave de todos los días en `ordenes`: cada día es un cuaderno, y
	// nadie ordena un día distinto de otro.
	ordenDelDiario = "daily"
)

// recuerdos es lo guardado, ya en memoria.
type recuerdos struct {
	recientes  []Reciente
	plantillas []Reciente
	// tableros es la etiqueta que reparte en columnas cada cuaderno que se mira así.
	tableros map[string]string
	// busquedas son las últimas que han encontrado algo, la más nueva la primera.
	busquedas []string
	// favoritos son ids de cuaderno, en el orden en que se añadieron, y plegados los que se
	// han cerrado en el árbol. Un id que ya no está ni se pinta ni se borra: puede estar
	// archivado o no haber llegado.
	favoritos, plegados []string
	// texto es el tamaño del cuerpo (tamano_texto.go) y autobloqueo, los minutos sin tocar
	// nada tras los que se cierra un cuaderno cifrado (autobloqueo.go).
	texto       string
	autobloqueo int
	// ordenes es el orden de cada cuaderno; el de los días, todos juntos, en `ordenDelDiario`.
	ordenes map[string]string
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
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "busquedas", &p.recuerdos.busquedas)
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "favoritos", &p.recuerdos.favoritos)
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "plegados", &p.recuerdos.plegados)
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "texto", &p.recuerdos.texto)
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "autobloqueo", &p.recuerdos.autobloqueo)
	_, _ = p.Almacen.Read(de, espacioRecuerdos, "ordenes", &p.recuerdos.ordenes)
	// Lo guardado puede ser de otra versión, o estar a medias: lo que no vale es no tener nada.
	if !slices.Contains(minutosAutobloqueo, p.recuerdos.autobloqueo) {
		p.recuerdos.autobloqueo = 0
	}
	if len(p.recuerdos.busquedas) > topeBusquedas {
		p.recuerdos.busquedas = p.recuerdos.busquedas[:topeBusquedas]
	}
	p.busqueda.Recientes = p.recuerdos.busquedas
	p.lateral.Cerrados = map[string]bool{}
	for _, id := range p.recuerdos.plegados {
		p.lateral.Cerrados[id] = true
	}
}

// conBusqueda pone `q` la primera, sin repetirla: «Árbol» y «arbol» son la misma, y queda como
// se ha escrito ahora.
func conBusqueda(lista []string, q string) []string {
	igual := buscar.Plegar(q)
	otras := slices.DeleteFunc(slices.Clone(lista), func(x string) bool { return buscar.Plegar(x) == igual })
	out := append([]string{q}, otras...)
	return out[:min(len(out), topeBusquedas)]
}

// apuntarBusqueda recuerda una que ha encontrado algo.
func (p *Pantalla) apuntarBusqueda(q string) {
	q = strings.TrimSpace(q)
	if len([]rune(q)) < minimoRemotoIrA {
		return
	}
	lista := conBusqueda(p.recuerdos.busquedas, q)
	p.recuerdos.busquedas, p.busqueda.Recientes = lista, lista
	p.guardarRecuerdo("busquedas", lista)
}

// alternado es `lista` sin `id` si estaba, o con él al final. Una lista nueva: la de antes
// puede estar en la clave de un carril ya pintado (conservar.go).
func alternado(lista []string, id string) []string {
	if slices.Contains(lista, id) {
		return slices.DeleteFunc(slices.Clone(lista), func(x string) bool { return x == id })
	}
	return append(slices.Clone(lista), id)
}

// claveFavorito es cómo se llama la entrada de los «…» de un cuaderno.
func claveFavorito(yaLoEs bool) string {
	if yaLoEs {
		return "notebook.unfavourite"
	}
	return "notebook.favourite"
}

// alternarFavorito pone o quita un cuaderno de «Favoritos». Solo se guarda su id.
func (p *Pantalla) alternarFavorito(c Cuaderno) {
	p.recuerdos.favoritos = alternado(p.recuerdos.favoritos, c.ID)
	p.guardarRecuerdo("favoritos", p.recuerdos.favoritos)
	p.Repintar()
}

// alternarPlegado pliega o despliega una rama del árbol de cuadernos.
func (p *Pantalla) alternarPlegado(id string) {
	p.recuerdos.plegados = alternado(p.recuerdos.plegados, id)
	p.lateral.Cerrados[id] = !p.lateral.Cerrados[id]
	p.guardarRecuerdo("plegados", p.recuerdos.plegados)
	p.Repintar()
}

// desplegarHasta abre las ramas que esconden `c`: un cuaderno abierto se ve en el árbol.
func (p *Pantalla) desplegarHasta(c Cuaderno) {
	antes := len(p.recuerdos.plegados)
	// Con tope: un ciclo en los datos no debe colgar la pantalla.
	for padre, i := c.Padre, 0; padre != "" && i <= len(p.cuadernos); i++ {
		if p.lateral.Cerrados[padre] {
			delete(p.lateral.Cerrados, padre)
			p.recuerdos.plegados = alternado(p.recuerdos.plegados, padre)
		}
		j := slices.IndexFunc(p.cuadernos, func(x Cuaderno) bool { return x.ID == padre })
		if j < 0 {
			break
		}
		padre = p.cuadernos[j].Padre
	}
	if len(p.recuerdos.plegados) != antes {
		p.guardarRecuerdo("plegados", p.recuerdos.plegados)
	}
}

// claveOrden es dónde se guarda el orden de un cuaderno.
func claveOrden(c Cuaderno) string {
	if c.Crudo.DailyDate != "" {
		return ordenDelDiario
	}
	return c.ID
}

// ordenDe es el orden de un cuaderno: el suyo o, si nadie se lo ha puesto, el que se elegía
// para todos antes de que cada uno tuviera el suyo.
func (p *Pantalla) ordenDe(c Cuaderno) Orden {
	if o := p.recuerdos.ordenes[claveOrden(c)]; EsOrden(o) {
		return Orden(o)
	}
	if o := fyne.CurrentApp().Preferences().String(clavePrefOrden); EsOrden(o) {
		return Orden(o)
	}
	return OrdenManual
}

// elegirOrden cambia el del cuaderno abierto, y se recuerda para él.
func (p *Pantalla) elegirOrden(o Orden) {
	p.orden = o
	m := maps.Clone(p.recuerdos.ordenes)
	if m == nil {
		m = map[string]string{}
	}
	m[claveOrden(p.activo)] = string(o)
	p.recuerdos.ordenes = m
	p.guardarRecuerdo("ordenes", m)
	p.Repintar()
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

func (p *Pantalla) olvidarRama(ids map[string]bool) {
	r := &p.recuerdos
	fuera := func(s string) bool { return ids[s] }
	reciente := func(x Reciente) bool { return ids[x.Cuaderno] }
	r.favoritos = slices.DeleteFunc(slices.Clone(r.favoritos), fuera)
	r.plegados = slices.DeleteFunc(slices.Clone(r.plegados), fuera)
	r.recientes = slices.DeleteFunc(slices.Clone(r.recientes), reciente)
	r.plantillas = slices.DeleteFunc(slices.Clone(r.plantillas), reciente)
	r.ordenes = maps.Clone(r.ordenes)
	r.tableros = maps.Clone(r.tableros)
	for id := range ids {
		delete(r.ordenes, id)
		delete(r.tableros, id)
		delete(p.lateral.Cerrados, id)
	}
	p.guardarRecuerdo("favoritos", r.favoritos)
	p.guardarRecuerdo("plegados", r.plegados)
	p.guardarRecuerdo("recientes", r.recientes)
	p.guardarRecuerdo("plantillas", r.plantillas)
	p.guardarRecuerdo("ordenes", r.ordenes)
	p.guardarRecuerdo("tableros", r.tableros)
}
