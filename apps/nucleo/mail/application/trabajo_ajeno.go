// SPDX-License-Identifier: Apache-2.0
package application

// El trabajo del diario que la bóveda no puede terminar (ADR 0087, caso 4 de la
// prueba: «mismo navegador que ya usó Mail de Matrix»).
//
// En la web, el correo de Matrix y el de la bóveda escriben en el MISMO diario
// cifrado del navegador: los dos anfitriones crean `PqcEncryptedJournal(scope)`
// (offline/src/matrix/client.ts y offline/src/vault/mail-private.ts), con el mismo
// dueño (tenant, subject, mail) y los mismos espacios de nombres. Lo que Matrix
// dejó a medias lleva su destino de publicación, y la bóveda lo lee y falla
// cerrada: un alta de entrada (ErrRevoked en ingress.Enrollment), la importación
// del correo retenido (CheckTarget en transfer.BeginSource) o una escritura
// (recoverAcceptedDocumentIntents en cada operación del buzón). El correo no abría
// en ese navegador, y la única salida era cerrar sesión sin que nada lo dijera.
//
// Ese trabajo ya no puede terminar en ningún sitio: la bóveda solo abre con su
// propia autoridad, y con ella los dispositivos de Matrix quedan vallados. Igual
// lo de una bóveda anterior que se vació, que tenía otra sala y otra clave. Por
// eso la bóveda, al preparar, retira del diario cada intención cuyo destino no es
// el suyo. Lo que lleva su destino no se toca: es trabajo pendiente de esta bóveda.
//
// Los envíos no llevan `target` (el suyo se llama `destino`, y no lo lleva lo que
// escribió Matrix), y se criban aparte (retirarEnviosAjenos): se retira el de otra
// época o de otro ámbito que el repositorio que se acaba de abrir, que no saldrá
// nunca de aquí, dejando un registro que la persona ve en «No saldrán». Uno así no
// cerraba la bóveda, pero dejaba sin salir a los demás (hasta que PendingOutbound
// aprendió a saltarlo) y contaba como trabajo pendiente al cerrar sesión: la
// persona tenía que «Descartar y cerrar», que tira también lo que sí vale.
//
// No es lo que Matrix deja más a menudo. La fuente de Mail en el servidor no
// vuelve a `legacy` (services/mail no la suelta, y un comienzo con otra época
// da ErrPrivateStorageEpoch), y la bóveda importa la época que retiene el
// servidor: la misma con la que abría Matrix. Un envío de Matrix a medias suele
// ser, pues, de esta época, y vale aquí. Esos no se retiran al preparar: el núcleo
// los cancela en el relevo al descubrir los envíos, porque su mensaje no está en
// el catálogo de la bóveda (caso 5 de la prueba; mail/outbound_otro_catalogo.go).
// Para eso le da la bóveda su destino (destinoPropio) solo con su autoridad.
//
// El nativo ya tiene el diario de la bóveda aparte (apps/fyne/sesion/diario_boveda.go),
// así que allí lo único ajeno que puede encontrar es lo de una bóveda vaciada. En
// la web no se separa: los navegadores que ya abrieron la bóveda tienen su trabajo
// pendiente en el diario compartido. Un diario nuevo lo dejaría huérfano, y
// llevárselo exigiría esta misma criba; con ella, el diario compartido deja de
// poder cerrar la bóveda.

import (
	"context"
	"encoding/json"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/vaultproof"
)

// conAutoridadDeBoveda: solo en modo de bóveda y con la autoridad de la bóveda se
// retira nada. Con la de Matrix, ese trabajo aún podría terminar.
func (r *Application) conAutoridadDeBoveda() bool {
	return r.cfg.Vault && vaultproof.IsAuthority(r.cfg.Authority)
}

// retirarTrabajoAjeno recorre el trabajo pendiente del correo (el registro común
// storage.PrivateJournalNamespaces, no una lista propia) y retira lo que va a un
// destino que no es el de esta bóveda.
func (r *Application) retirarTrabajoAjeno(ctx context.Context) error {
	if !r.conAutoridadDeBoveda() {
		return r.cfg.Invalid
	}
	// El destino propio, antes de mirar nada: sin él todo parecería ajeno. Si la
	// bóveda no lo da, no se retira nada.
	propio, err := r.cfg.Isolated.StoragePublicationTarget()
	if err != nil {
		return err
	}
	// La importación del correo retenido no escribe su intención con el cerrojo del
	// registro (BeginSource coge «snapshot-begin-admission»): si una pestaña retira
	// la que otra acaba de escribir, el reintento saca la misma época (la retenida
	// del servidor o InitialSourceEpoch).
	for _, namespace := range storage.PrivateJournalNamespaces(r.scope.Product) {
		err := r.retirarDe(ctx, namespace, func(_ string, raw json.RawMessage) bool {
			return r.destinoAjeno(raw, propio)
		}, nil)
		if err != nil {
			return err
		}
	}
	return ctx.Err()
}

// retirarEnviosAjenos retira las intenciones de envío de otra época o de otro
// ámbito que el repositorio ya abierto (privateMail.Repository.EnvioAjeno). Va
// después de abrirlo, porque hasta entonces no se sabe su época.
//
// Antes de borrar hay que saber que nadie más puede necesitarlas, y el Mail de
// Matrix de esta cuenta sigue vivo hasta la fase D del ADR 0091. Con la autoridad
// de la bóveda, no:
//   - la web no abre Matrix en un ámbito cuya autoridad es la de la bóveda
//     (storeMatchesAuthority en mail/web/session.go) y Fyne abre la bóveda
//     (cifrado.ElegirAlmacenCorreo);
//   - Rooms deja el ámbito en la bóveda para siempre tras el traspaso, rechaza
//     desde entonces toda prueba de Matrix y no da de alta otra raíz de Matrix en
//     un ámbito de bóveda (services/rooms/internal/store/traspaso_boveda.go y
//     autoridad_boveda.go);
//   - y aunque Matrix abriera, su repositorio tendría la época que retiene el
//     servidor, la misma que este, y su CommitOutbound rechazaría igual una de otra.
//
// Antes de borrar cada una deja su registro (privateMail.RegistrarEnvioRetirado):
// «traspaso» si no se llegó a compartir ni a intentar, «dudoso» si pudo salir antes
// del cambio de época, y ninguno si su recibo ya decía qué pasó. Al relevo no se le
// puede preguntar: va atado a la época actual.
//
// Si el registro no se puede dejar (el almacén no escribe, o la fila tiene algún
// campo que esta versión no entiende), la fila se queda donde estaba y la bóveda
// abre igual: se lista en «No saldrán» como «No sale desde aquí», que es lo que
// pasaba antes de retirarlas, y la persona la quita. Antes ese fallo cerraba el
// correo con «envios_ajenos», y la puerta ofrecía «Vaciar» por una fila que de todos
// modos se iba a tirar.
func (r *Application) retirarEnviosAjenos(ctx context.Context) error {
	if !r.conAutoridadDeBoveda() || r.core == nil {
		return r.cfg.Invalid
	}
	return r.retirarDe(ctx, storage.MailOutboundNamespace, func(id string, raw json.RawMessage) bool {
		return r.core.EnvioAjeno(id, raw)
	}, r.core.RegistrarEnvioRetirado)
}

// retirarDe borra del espacio de nombres cada intención que `ajena` dice ajena,
// después de `antes` si la hay. Si `antes` falla, esa intención no se borra y se
// sigue con las demás: retirar es limpieza, y lo que no se pudo dejar en orden no
// impide abrir. Cada una con el cerrojo de su registro: quien escribe una intención
// la guarda con el mismo, así que otra pestaña no la cambia entre leerla y
// retirarla.
func (r *Application) retirarDe(ctx context.Context, namespace string, ajena func(id string, raw json.RawMessage) bool, antes func(id string, raw []byte) error) error {
	owner := r.scope.Tenant + "\x00" + r.scope.Subject + "\x00" + r.scope.Product
	ids, err := r.cfg.Journal.RecordIDs(owner, namespace)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := r.cfg.Journal.Exclusive(ctx, owner, namespace, id, func() error {
			var raw json.RawMessage
			found, err := r.cfg.Journal.Read(owner, namespace, id, &raw)
			defer clear(raw)
			if err != nil || !found || !ajena(id, raw) {
				return err
			}
			if antes != nil && antes(id, raw) != nil {
				return nil // se queda: ver retirarEnviosAjenos
			}
			return r.cfg.Journal.Delete(owner, namespace, id)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// destinoAjeno: la intención lleva un destino válido distinto del propio y la
// bóveda confirma que no puede publicar en él. Una forma que no se entiende no es
// ajena: no se borra nada que no se sepa ajeno.
func (r *Application) destinoAjeno(raw json.RawMessage, propio storage.PublicationTarget) bool {
	var intencion struct {
		Target *storage.PublicationTarget `json:"target"`
	}
	if json.Unmarshal(raw, &intencion) != nil || intencion.Target == nil || !intencion.Target.Valid() || *intencion.Target == propio {
		return false
	}
	return r.cfg.Isolated.CheckStoragePublicationTarget(*intencion.Target) != nil
}
