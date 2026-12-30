// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"slices"
	"sync/atomic"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// Los ESTILOS PROPIOS del documento (`estilosPropios.ts`): la capa con sus definiciones, el estilo de
// cada párrafo y el de un tramo. Lo que hacen al HTML es de `nucleo/office/model`; aquí, de qué
// bloque o de qué trozo de texto es.

var atributosEstilos = []string{model.AtributoEstilos, "contenteditable", "aria-hidden"}

func esEstilos(n *html.Node) bool {
	return n != nil && n.DataAtom == atom.Div && n.Namespace == "" && tieneAtributo(n, model.AtributoEstilos)
}

type estilosLeidos struct {
	crudo   string
	estilos model.EstilosPropios
}

// ultimosEstilos son los últimos leídos, que son los mismos mientras no cambie la capa: cada bloque
// de una selección larga los pregunta. No se escribe en ellos.
var ultimosEstilos atomic.Pointer[estilosLeidos]

// LeerEstilos lee lo que lleva la capa (ver [Documento.EstilosCrudos]). El resultado no se toca.
func LeerEstilos(crudo string) model.EstilosPropios {
	if crudo == "" {
		return nil
	}
	if u := ultimosEstilos.Load(); u != nil && u.crudo == crudo {
		return u.estilos
	}
	u := &estilosLeidos{crudo, model.LeerEstilos(crudo)}
	ultimosEstilos.Store(u)
	return u.estilos
}

func estilosEn(raiz *html.Node) string {
	for h := raiz.FirstChild; h != nil; h = h.NextSibling {
		if esEstilos(h) {
			return atributo(h, model.AtributoEstilos)
		}
	}
	return ""
}

// EstilosCrudos es la capa como está escrita: cambia cuando cambia cualquier estilo.
func (d *Documento) EstilosCrudos() string { return estilosEn(d.raiz) }

// Estilos son los propios del documento. No se tocan: se cambian con [Documento.PonerEstilos].
func (d *Documento) Estilos() model.EstilosPropios { return LeerEstilos(d.EstilosCrudos()) }

// PonerEstilos cambia los estilos del documento y, con ellos, todo lo que los usa. Lo que está dentro
// de una sección que `ajena` dice que no se puede tocar se queda como está.
func (d *Documento) PonerEstilos(ahora model.EstilosPropios, ajena func(*Protegida) bool) {
	model.ReaplicarEstilos(d.raiz, d.Estilos(), ahora, enAjena(ajena))
	model.PonerEstilos(d.raiz, ahora)
}

// VestirDeSiempre da a los bloques nuevos lo que dicen los estilos de siempre que el documento cambia
// (`vestirLoNuevo`).
func (d *Documento) VestirDeSiempre(ajena func(*Protegida) bool) {
	model.VestirDeSiempre(d.raiz, d.Estilos(), enAjena(ajena))
}

func enAjena(ajena func(*Protegida) bool) func(*html.Node) bool {
	return func(n *html.Node) bool {
		for p := n.Parent; p != nil && ajena != nil; p = p.Parent {
			if esProtegida(p) {
				return ajena(protegidaDe(p))
			}
		}
		return false
	}
}

// estilos son los del documento en el que está el bloque.
func (e *Edicion) estilos() model.EstilosPropios {
	raiz := e.cont
	for raiz.Parent != nil {
		raiz = raiz.Parent
	}
	return LeerEstilos(estilosEn(raiz))
}

// estiloPropio es el estilo propio de párrafo del bloque, o nil.
func (e *Edicion) estiloPropio() *model.EstiloPropio {
	if e.cont == nil || !e.cubre() {
		return nil
	}
	id := atributo(e.cont, model.AtributoEstilo)
	if id == "" {
		return nil
	}
	if s := e.estilos().De(id); s != nil && s.Tipo == model.DeParrafo {
		return s
	}
	return nil
}

// ponerEstiloPropio le da al bloque un estilo propio, o uno de siempre a un bloque que lleva uno
// propio. Devuelve false si no es ninguno de los dos casos o el bloque no admite estilos.
func (e *Edicion) ponerEstiloPropio(id string) (hecho, era bool) {
	es := e.estilos()
	s := es.De(id)
	propio := s != nil && s.Tipo == model.DeParrafo
	if !propio && (e.estiloPropio() == nil || !model.EsDeSiempre(id)) {
		return false, false
	}
	if e.EnRegion() {
		return false, true
	}
	e.celdaAParrafo()
	if !e.cubre() || !partible[e.cont.DataAtom] || e.cont.DataAtom == atom.Li && id != "p" && model.EsDeSiempre(id) {
		return false, true
	}
	es.PonerEstilo(e.cont, id)
	if !slices.Contains(atomosTitulo, e.cont.DataAtom) && !esMarcador(atributo(e.cont, "id")) && e.cont.DataAtom != atom.Li {
		quitarAtributo(e.cont, "id")
	}
	return true, true
}

// esTramoConEstilo dice si n es el `<span data-sytue-style>` de un estilo de carácter.
func esTramoConEstilo(n *html.Node) bool {
	return n.DataAtom == atom.Span && tieneAtributo(n, model.AtributoEstilo)
}

// EstiloDeTexto es el estilo de carácter que lleva todo [desde, hasta) —con el tramo vacío, lo que se
// escribiría ahí—, o "".
func (e *Edicion) EstiloDeTexto(desde, hasta int) string {
	de := func(c []*html.Node) string {
		for _, n := range slices.Backward(c) {
			if esTramoConEstilo(n) {
				return atributo(n, model.AtributoEstilo)
			}
		}
		return ""
	}
	if desde >= hasta {
		return e.definido(de(e.hereda(desde)))
	}
	desde, hasta = max(desde, 0), min(hasta, len(e.runas))
	for i := desde; i < hasta; i++ {
		if de(e.cadenas[i]) != de(e.cadenas[desde]) {
			return ""
		}
	}
	return e.definido(de(e.cadenas[desde]))
}

func (e *Edicion) definido(id string) string {
	if id == "" || e.estilos().De(id) == nil {
		return ""
	}
	return id
}

// PonerEstiloDeTexto da a [desde, hasta) un estilo de carácter, en lugar del que llevara; con id "" se
// lo quita. El formato puesto a mano de lo mismo que dice el estilo se va; el resto se queda.
func (e *Edicion) PonerEstiloDeTexto(desde, hasta int, id string) {
	var nuevo *html.Node
	var dice []model.DeclaracionCSS
	if id != "" {
		es := e.estilos()
		if s := es.De(id); s == nil || s.Tipo != model.DeCaracter {
			return
		}
		nuevo, dice = elemento("span", html.Attribute{Key: model.AtributoEstilo, Val: id}), es.Declaraciones(id)
		if css := es.CSS(id); css != "" {
			ponerAtributo(nuevo, "style", css)
		}
	}
	e.aplicar(desde, hasta, func(c []*html.Node) []*html.Node {
		out := slices.DeleteFunc(slices.Clone(c), func(n *html.Node) bool { return esTramoConEstilo(n) || repite(n, dice) })
		if nuevo != nil {
			out = append(out, nuevo)
		}
		return out
	})
}

// repite dice si todo lo que hace el elemento es dar formato que ya dice un estilo.
func repite(n *html.Node, dice []model.DeclaracionCSS) bool {
	if !esDeFormato(n) {
		return false
	}
	suyas := declaraciones(model.LetraDeTramos([][]*html.Node{{n}}))
	if len(suyas) == 0 || len(declaraciones(atributo(n, "style"))) > len(suyas) {
		return false // dice algo más, que no es letra
	}
	return !slices.ContainsFunc(suyas, func(d [2]string) bool {
		return !slices.ContainsFunc(dice, func(s model.DeclaracionCSS) bool { return s[0] == d[0] })
	})
}

// FormatoParaEstilo es el CSS con el que crear un estilo de ese tipo a partir de [desde, hasta): de
// uno de párrafo, lo que se dice en el bloque y la letra que comparte su texto; de uno de carácter,
// la que comparte el trozo (sin nada elegido, la del cursor).
func (e *Edicion) FormatoParaEstilo(tipo string, desde, hasta int) string {
	if tipo == model.DeParrafo {
		if !e.cubre() {
			return ""
		}
		return model.FormatoDeBloque(e.cont)
	}
	cadenas := [][]*html.Node{e.hereda(desde)}
	if desde < hasta {
		cadenas = e.cadenas[max(desde, 0):min(hasta, len(e.cadenas))]
	}
	return model.LetraDeTramos(cadenas)
}

// Absorber deja el bloque sin la letra que comparte entero su texto: pasa a ser la de su estilo.
func (e *Edicion) Absorber() bool {
	if !e.cubre() {
		return false
	}
	model.AbsorberLetra(e.cont)
	return true
}
