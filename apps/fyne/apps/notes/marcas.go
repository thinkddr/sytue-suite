// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// LAS MARCAS DE UNA NOTA QUE VAN EN SU `data`, como el ancho de lectura: viajan con ella a
// otro aparato y a la web (`client/marcas.ts`, las mismas claves), y en un cuaderno cifrado
// se sellan con el resto del contenido.
const (
	// claveProtegida es «Proteger nota»: no se cambia ni se borra hasta quitársela.
	claveProtegida = "bloqueada"
	// clavePlantilla es «Guardar como plantilla»: se ofrece en el menú de plantillas.
	clavePlantilla = "plantilla"
)

// marcada dice si la marca está puesta: solo un `true` de verdad, como en la web.
func marcada(datos json.RawMessage, clave string) bool {
	var m map[string]any
	// Se pregunta por cada nota en cada repintado: sin la clave dentro no se lee el JSON.
	if !bytes.Contains(datos, []byte(`"`+clave+`"`)) || json.Unmarshal(datos, &m) != nil {
		return false
	}
	si, _ := m[clave].(bool)
	return si
}

// ponerMarca es `data` con la marca puesta o quitada y lo demás intacto, incluidas las claves
// que esta versión no conoce. Quitarla quita la clave: no deja un `false` que nadie lee.
func ponerMarca(datos json.RawMessage, clave string, puesta bool) (json.RawMessage, error) {
	m := map[string]json.RawMessage{}
	if len(datos) > 0 {
		if err := json.Unmarshal(datos, &m); err != nil {
			return nil, err
		}
	}
	if m == nil { // `data` era `null`
		m = map[string]json.RawMessage{}
	}
	delete(m, clave)
	if puesta {
		m[clave] = json.RawMessage("true")
	}
	return api.CodificarDatosNotas(m)
}

// sinMarcas es `data` sin ninguna de las dos: la copia de una nota protegida se edita, y la de
// una plantilla no es otra plantilla.
func sinMarcas(datos json.RawMessage) (json.RawMessage, error) {
	d, err := ponerMarca(datos, claveProtegida, false)
	if err != nil {
		return nil, err
	}
	return ponerMarca(d, clavePlantilla, false)
}

// alternarMarca cambia una marca sobre el `data` que la nota tiene AHORA, y es un paso de
// deshacer.
func (p *Pantalla) alternarMarca(id, clave string) error {
	var datos json.RawMessage
	hay := false
	p.enHiloEsperar(func() {
		if n, ok := p.nota(id); ok {
			datos, hay = n.Datos, true
		}
	})
	if !hay {
		return nil
	}
	nuevo, err := ponerMarca(datos, clave, !marcada(datos, clave))
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), "")
		return err
	}
	return p.editar(id, Parche{Datos: nuevo}, true)
}

// Protegida dice si la nota no se puede cambiar ni borrar hasta quitarle la protección.
func (n Nota) Protegida() bool { return marcada(n.Datos, claveProtegida) }

// frenaProtegida dice si ese cambio choca con la protección de la nota: su título, su texto
// y su tipo no cambian por ninguna vía —la tarjeta, el árbol, deshacer— hasta quitársela, que
// va en el propio `data`. Marcarla hecha, fijarla, etiquetarla o moverla no tocan lo escrito.
//
// Se compara con lo que hay: el parche que deshace un «Fijar» trae también el título y el
// texto, tal cual están (`previo`).
func frenaProtegida(n Nota, pa Parche) bool {
	cambia := pa.Titulo != nil && *pa.Titulo != n.Titulo ||
		pa.Contenido != nil && *pa.Contenido != n.Contenido ||
		pa.Tipo != nil && *pa.Tipo != n.Tipo
	return cambia && n.Protegida() && (pa.Datos == nil || marcada(pa.Datos, claveProtegida))
}

// avisarProtegida dice por qué no ha pasado nada. En el hilo de la interfaz.
func (p *Pantalla) avisarProtegida() {
	p.avisos.Notificar(ui.NuevoAviso(ui.AvisoAdvertencia, p.tr.T("note.protectedHint", nil), ""))
}
