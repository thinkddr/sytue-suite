// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// ANCHO DE LECTURA (D-NOTA-04, el «Ancho de lectura» del «…» de NoteCard.tsx).
//
// La hoja de un cuaderno en árbol va a todo el ancho del panel; quien quiera líneas de
// libro la estrecha a 46 rem (unos 80 caracteres) y la centra, como el «Full width» de
// Notion al revés. Es de la NOTA y va en su `data`, como el icono: viaja con ella a otro
// aparato y a la web, y en un cuaderno cifrado se sella con el resto del contenido
// (`entradaEditada` cifra `data` con el título y el cuerpo).

const (
	// ClaveAnchoLectura es la clave de `data` (`CLAVE_ANCHO_LECTURA` de la web).
	ClaveAnchoLectura = "reading_width"
	// AnchoHojaLectura es `.notes-sheet--lectura { mx-auto max-w-[46rem] }`: la hoja
	// entera, con su margen de dentro, es la columna de lectura con su `px-6` a cada
	// lado.
	AnchoHojaLectura = AnchoLectura + 2*6*0.25*tema.Rem
)

// anchoLectura dice si la nota pidió la hoja estrecha: solo un `true` de verdad, como el
// `=== true` de la web; cualquier otra cosa (o un `data` que no es un objeto) es que no.
func anchoLectura(datos json.RawMessage) bool {
	if len(datos) == 0 {
		return false
	}
	var m map[string]any
	if json.Unmarshal(datos, &m) != nil {
		return false
	}
	si, _ := m[ClaveAnchoLectura].(bool)
	return si
}

// conAnchoLectura es `data` con la elección cambiada y lo demás intacto. Volver a todo el
// ancho QUITA la clave, como el `{ [CLAVE]: _previo, ...resto }` de la web: no deja un
// `false` que nadie lee.
func conAnchoLectura(datos json.RawMessage, si bool) (json.RawMessage, error) {
	var m map[string]json.RawMessage
	if len(datos) > 0 {
		if err := json.Unmarshal(datos, &m); err != nil {
			return nil, err
		}
	}
	if m == nil {
		m = map[string]json.RawMessage{}
	}
	delete(m, ClaveAnchoLectura)
	if si {
		m[ClaveAnchoLectura] = json.RawMessage("true")
	}
	return api.CodificarDatosNotas(m)
}

// alternarAnchoLectura cambia la elección sobre el `data` que la nota tiene AHORA, como
// `ponerIcono`, y es un paso de deshacer.
func (p *Pantalla) alternarAnchoLectura(id string) error {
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
	nuevo, err := conAnchoLectura(datos, !anchoLectura(datos))
	if err != nil {
		p.avisar(ui.AvisoPeligro, p.tr.T("note.saveFailed", nil), "")
		return err
	}
	return p.editar(id, Parche{Datos: nuevo}, true)
}
