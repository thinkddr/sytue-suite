// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

// atras recoge la herramienta y el panel antes de usar la salida de la cinta. No
// cierra diálogos por su cuenta: ui los descarta antes, con su propia confirmación.
func (p *Pantalla) atras() bool {
	if p.Contenido == nil {
		if p.doc == nil || p.AlVolver == nil {
			return false
		}
		p.AlVolver() // también desde un PDF que pide clave o falló al abrirse
		return true
	}
	switch {
	case p.comparada != nil:
		p.comparada.atras()
	case p.escribe != nil:
		p.escribe.salir(nil)
	case p.escapeDeVista():
	case len(p.campos) > 0:
		p.elegirCampos(nil)
	case p.losDeLaHerramienta().editandoPuntos:
		p.editarPuntosObjeto(p.losDeLaHerramienta(), false)
	case p.losDeLaHerramienta().recortando:
		p.recortarObjeto(p.losDeLaHerramienta(), false)
	case len(p.losDeLaHerramienta().elegidas.ids) > 0:
		p.elegirObjetos(p.losDeLaHerramienta(), elegidos{})
	case len(p.bloques.elegidas.ids) > 0:
		p.elegirTextos(elegidos{})
	case p.medio != "":
		p.elegirElMedio("")
	case len(p.comentarios) > 0:
		p.elegirComentario(-1)
	case p.barra.Herramienta != Mano:
		p.barra.Herramienta = Mano
		p.Recomponer()
	case p.PanelAbierto:
		p.PanelAbierto = false
		p.Recomponer()
	case p.AlVolver != nil:
		if !p.PreguntarSiHayRespuestas(p.AlVolver) {
			p.AlVolver()
		}
	default:
		return false
	}
	return true
}
