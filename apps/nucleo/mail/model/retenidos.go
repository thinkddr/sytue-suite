// SPDX-License-Identifier: Apache-2.0
package model

import (
	"errors"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// ErrEnviosSinTerminar es una respuesta de services/mail a «qué envíos de la captura no
// estaban terminados» que no cuadra (EnviosSinTerminar.Validate). Quien la recibe no
// la usa: lee los metadatos de todos los envíos, como sin ella.
var ErrEnviosSinTerminar = errors.New("mail: unfinished retained outbound list does not match")

// EnvioTerminado dice si una fila de la cola de salida de services/mail (tabla outbound)
// ya no va a cambiar: entregada ('sent'), rebotada ('bounced') o cancelada
// ('cancelled'). La captura que se lleva la bóveda trae la tabla entera, también esas,
// y son historia, no algo que se quedó en la cola.
//
// Va aquí porque la usan los dos lados: services/mail, para contestar qué no estaba
// terminado sin que el dispositivo lea los metadatos de miles de filas, y el núcleo,
// para no enseñarlo en «Del servidor, sin enviar». Si cada uno tuviera la suya y una
// cambiara, el servidor callaría un envío que el núcleo sí enseña, o al revés.
// Cualquier otro estado, también uno que no se conozca, cuenta como no terminado.
func EnvioTerminado(state string) bool {
	return state == "sent" || state == "bounced" || state == "cancelled"
}

// EnviosSinTerminar es la respuesta de services/mail a
// GET /api/v1/private-storage/migration/{epoch}/unfinished-outbound: de la captura
// retenida de esa época, cuántas filas 'outbound' tiene y cuáles no estaban terminadas
// (EnvioTerminado) al congelar. La captura solo cambia cuando Mail la retira (ADR 0097),
// y a la bóveda que la importó se le sigue contestando lo mismo.
//
// Es una pista, no la fuente: el dispositivo sigue leyendo de la bóveda, con su SHA-256,
// los metadatos de cada envío que se lista, y vuelve a mirar el estado. Solo se ahorra
// leer los que el servidor da por terminados.
type EnviosSinTerminar struct {
	Epoch string `json:"epoch"`
	// Total son las filas 'outbound' de la captura. Si no son las del recibo del
	// dispositivo, la respuesta no es de esa captura y no se usa.
	Total int64 `json:"total"`
	// IDs son las filas sin terminar, en el orden de la captura (bytes, COLLATE "C").
	IDs []string `json:"ids"`
}

// Validate comprueba que la respuesta es de la época epoch y que se sostiene sola: ids
// de fila válidos, en orden estricto (sin repetidos) y no más que el total.
func (e EnviosSinTerminar) Validate(epoch string) error {
	if !storage.MigrationEpoch(epoch) || e.Epoch != epoch || e.Total < 0 || e.Total >= 1<<53 || int64(len(e.IDs)) > e.Total {
		return ErrEnviosSinTerminar
	}
	for i, id := range e.IDs {
		if !storage.SourceCursorValid(storage.LegacySourceCursor{Kind: "outbound", ID: id}) || i > 0 && strings.Compare(e.IDs[i-1], id) >= 0 {
			return ErrEnviosSinTerminar
		}
	}
	return nil
}
