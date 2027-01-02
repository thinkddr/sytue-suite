// SPDX-License-Identifier: Apache-2.0
package mail

// Los envíos que la bóveda encuentra en el diario y que son de OTRO catálogo (ADR
// 0087, caso 5 de la prueba, y enmienda del 2026-12-07).
//
// La bóveda abre con la misma época que Matrix, y en la web los dos escriben en el
// mismo diario cifrado del navegador: la fila de un envío que Matrix dejó registrado
// en el relevo vale aquí (outgoingHere), pero su mensaje y su trabajo compartido están
// en el catálogo de Matrix, que la bóveda no lee. No podía salir ni cancelarse:
// ensureSharedOutbound daba ErrConflict, «Programados» no abría y el trabajador lo
// repetía cada 30 s. Lo mismo con lo programado de una bóveda que se vació.
//
// No se adopta: se CANCELA en el relevo (Control con cancel, o Register y cancel si
// nunca llegó a él). El relevo no guarda el MIME, pero un dispositivo viejo, o una
// pestaña abierta antes del traspaso, que tenga el trabajo podría entregarlo en la
// misma época; sin esa valla, «no saldrá» no sería verdad. Después se retira del
// diario y queda un registro local con su motivo (envioCancelado) que la persona ve
// en «No saldrán» y quita cuando quiera.
//
// Va en el descubrimiento de envíos (al abrir, cada 30 s y en «Programados») y no al
// preparar: una caída del relevo nunca impide abrir el correo. Sus errores no se
// propagan; la fila espera, no sale ni cuenta como programada, y se lista como
// «cancelando».
//
// Nunca se cancela un envío propio: hace falta el destino propio (solo con la
// autoridad de la bóveda), que la fila no lo lleve, que la bóveda no pueda publicar
// en el que lleva, y que ni su mensaje ni su trabajo tengan cabeza alguna, viva o
// borrada, ni escritura pendiente en el catálogo recién cargado, con el cerrojo de la
// fila cogido. Una fila SIN destino que no se publicó ni se compartió (se cayó entre
// preparar y confirmar) no se cancela: la bóveda la publica y la envía si el buzón
// destino existe (storeMessage). Es la excepción a «no saldrán», y está pendiente
// del dueño (candidataAjena dice por qué). Con el destino de una bóveda vaciada sí
// se cancela, se publicara o no.
//
// Todo esto corre dentro de r.run, con r.mu cogido (que no es reentrante): solo
// usa ayudantes internos, nunca un método público del repositorio.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// envioCanceladoNamespace guarda, en el diario cifrado del dispositivo, el registro
// de cada envío que se retiró sin salir desde aquí. NO está en
// storage.PrivateJournalNamespaces: no es trabajo pendiente y no cuenta al cerrar
// sesión. Está con lo que se conserva (storage.PrivateStagingNamespaces), como el
// MIME al que apunta: en el nativo, cerrar sesión borraba el registro y dejaba ese
// MIME sin nada que lo nombrara. Se borra cuando la persona lo quita de la lista, con
// el descarte explícito de lo guardado y, en la web, con la base entera al salir.
const envioCanceladoNamespace = storage.MailOutboundCanceledNamespace

// envioCancelado es ese registro. Source es el MIME que preparó este dispositivo:
// tras el traspaso es la única copia accesible de lo que escribió la persona (el
// catálogo de Matrix queda vallado), así que se conserva hasta que quita el registro.
type envioCancelado struct {
	Version    int                     `json:"v"`
	Attempt    api.MailOutgoingAttempt `json:"attempt"`
	Programado api.MailScheduled       `json:"programado"`
	Motivo     string                  `json:"motivo"`
	Source     *offline.StagedFile     `json:"source,omitempty"`
}

const (
	// esperaRelevo acota cada llamada al relevo desde aquí: el descubrimiento corre
	// con el repositorio cogido, y un relevo colgado no puede dejar el buzón parado.
	esperaRelevo = 15 * time.Second
	// reintentosControl: si otro dispositivo mueve el control entre el recibo y el
	// Control, se vuelve a pedir el recibo como mucho estas veces en una pasada; la
	// siguiente pasada empieza otra vez del recibo actual.
	reintentosControl = 2
)

// destinoPropio es una copia de Config.DestinoPropio, para la fila que se crea.
func (r *Repository) destinoPropio() *storage.PublicationTarget {
	if r.cfg.DestinoPropio == nil {
		return nil
	}
	propio := *r.cfg.DestinoPropio
	return &propio
}

// cancelaAjenos: este repositorio sabe distinguir lo suyo de lo de otro catálogo
// con el catálogo s. Sin destino propio, o si el catálogo no es el de ese destino,
// nada es de otro catálogo.
func (r *Repository) cancelaAjenos(s storage.AtomicCatalogSnapshot) bool {
	return r.cfg.DestinoPropio != nil && r.cfg.DestinoPropio.Valid() && *r.cfg.DestinoPropio == s.Binding.Target
}

// candidataAjena es lo que se ve de la fila sola: un destino que no es el propio ni
// uno en el que la bóveda pueda publicar (el mismo patrón que destinoAjeno en
// mail/application), o ningún destino en una fila ya publicada o compartida en algún
// catálogo. Sin destino lo escribió Matrix o una versión de la bóveda anterior a
// `destino`, y lo deciden las cabezas.
//
// Con un destino ajeno da igual que no se publicara: es lo programado de una bóveda
// que se vació y se cayó entre preparar y confirmar. Antes solo contaba lo publicado
// o compartido, y la bóveda nueva la publicaba en SU catálogo y la enviaba, contra lo
// que dice «Vaciar» («los envíos programados que no han salido no saldrán»).
//
// Sin destino y sin publicar ni compartir sigue sin ser candidata: no hay nada en la
// fila ni en el catálogo que distinga una de Matrix (que se cayó entre preparar y
// confirmar) de una de esta misma bóveda escrita por una versión sin `destino`, y
// cancelar la segunda sería decirle a la persona que no salió algo suyo que sí tenía
// que salir. La bóveda la confirma, y sale (ADR 0087, enmienda del 2026-12-07,
// pendiente del dueño).
func (r *Repository) candidataAjena(work outboundIntent, s storage.AtomicCatalogSnapshot) bool {
	if !r.cancelaAjenos(s) {
		return false
	}
	if work.Destino == nil {
		return work.Published || work.Shared
	}
	if !work.Destino.Valid() || *work.Destino == *r.cfg.DestinoPropio {
		return false
	}
	return r.cfg.Crypto.CheckStoragePublicationTarget(*work.Destino) != nil
}

// indiceAjenos es lo que dice si una fila tiene algo en ESTE catálogo: las cabezas
// por objeto (vivas y borradas) y lo que el diario aún tiene por publicar en él.
type indiceAjenos struct {
	cabezas    map[string][]storage.ObjectVersion
	escrituras map[string]bool // objectID con una intención de escritura pendiente
	ingestas   map[string]bool // operación de ingesta pendiente
}

func (r *Repository) indexarAjenos(s storage.AtomicCatalogSnapshot) (*indiceAjenos, error) {
	owner := r.outboundOwner()
	ix := &indiceAjenos{cabezas: indexarCabezas(s), escrituras: map[string]bool{}, ingestas: map[string]bool{}}
	escrituras, err := r.cfg.Journal.List(owner, writesNamespace)
	if err != nil {
		return nil, err
	}
	for _, row := range escrituras {
		// La creación de filtros lleva su propio formato en este diario
		// (recoverAcceptedDocumentIntent): no es un documento de envío ni de mensaje.
		if strings.HasPrefix(row.ID, "filter_create_") {
			continue
		}
		var intent struct {
			Header header `json:"header"`
		}
		if json.Unmarshal(row.Value, &intent) != nil {
			// No se sabe qué publica: no se decide que nada sea ajeno.
			return nil, ErrRecord
		}
		ix.escrituras[objectID(intent.Header.Type, intent.Header.ID)] = true
	}
	ingestas, err := r.cfg.Journal.RecordIDs(owner, ingestNamespace)
	if err != nil {
		return nil, err
	}
	for _, id := range ingestas {
		ix.ingestas[id] = true
	}
	return ix, nil
}

// deOtroCatalogo: la fila es candidata y ni su trabajo compartido ni su mensaje
// están, ni van a estar, en este catálogo.
func (r *Repository) deOtroCatalogo(work outboundIntent, ix *indiceAjenos, s storage.AtomicCatalogSnapshot) bool {
	if ix == nil || !r.candidataAjena(work, s) {
		return false
	}
	op := work.Attempt.Operation
	for _, objeto := range []string{objectID("outbound", op), objectID("message", work.Message.ID)} {
		if len(ix.cabezas[objeto]) != 0 || ix.escrituras[objeto] {
			return false
		}
	}
	return !ix.ingestas["outbound_queue_"+op]
}

// ajenas decide de una vez si cada fila de works es de otro catálogo, y solo
// indexa el catálogo si alguna es candidata: en el caso de siempre, todas llevan el
// destino propio y no cuesta nada. Si no se puede indexar, ninguna es ajena.
type ajenas struct {
	r  *Repository
	s  storage.AtomicCatalogSnapshot
	ix *indiceAjenos
	ok bool
}

func (a *ajenas) es(work outboundIntent) bool {
	if !a.r.candidataAjena(work, a.s) {
		return false
	}
	if !a.ok {
		ix, err := a.r.indexarAjenos(a.s)
		if err != nil {
			return false
		}
		a.ix, a.ok = ix, true
	}
	return a.r.deOtroCatalogo(work, a.ix, a.s)
}

// resolverEnviosDeOtroCatalogo cancela en el relevo los envíos de otro catálogo. Se
// llama dentro de r.run; sus errores son de este paso y el llamador los descarta.
func (r *Repository) resolverEnviosDeOtroCatalogo(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
	if !r.cancelaAjenos(s) {
		return nil
	}
	// Sin relevo no se cancela lo que pudo llegar a él (solo se lista como
	// «cancelando»); una fila sin fuente nunca salió de este diario y se quita igual.
	sinRelevo := r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil
	rows, err := r.cfg.Journal.List(r.outboundOwner(), outboundNamespace)
	if err != nil {
		return err
	}
	vistas := &ajenas{r: r, s: s}
	var fallos []error
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		work, ok := r.decodeOutbound(row.ID, row.Value)
		if !ok {
			continue
		}
		ajena := vistas.es(work)
		huerfana := work.sinFuente()
		clear(work.Envelope)
		if !ajena || sinRelevo && !huerfana {
			continue
		}
		if err := r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, row.ID, func() error {
			return r.resolverAjenoBloqueado(ctx, row.ID)
		}); err != nil {
			fallos = append(fallos, err)
		}
	}
	return errors.Join(fallos...)
}

// resolverAjenoBloqueado, con el cerrojo de la fila cogido: el mismo de quien la
// escribe. Se vuelve a leer la fila y a cargar el catálogo dentro, y solo se sigue
// si con los dos recién leídos sigue siendo de otro catálogo.
func (r *Repository) resolverAjenoBloqueado(ctx context.Context, id string) error {
	actual, err := r.cargar(ctx)
	if err != nil {
		return err
	}
	work, err := r.loadOutbound(id)
	defer clear(work.Envelope)
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrRecord) {
		return nil // ya no está, o ya no vale: no es asunto de esta pasada
	}
	if err != nil {
		return err
	}
	ix, err := r.indexarAjenos(actual)
	if err != nil {
		return err
	}
	if !r.deOtroCatalogo(work, ix, actual) {
		return nil
	}
	if work.sinFuente() {
		// Nunca tuvo mensaje ni salió de este diario: no llegó al relevo ni a ningún
		// catálogo, y no hay copia que conservar ni control que cancelar.
		return r.cfg.Journal.Delete(r.outboundOwner(), outboundNamespace, id)
	}
	if r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil {
		return nil
	}
	return r.cancelarAjeno(ctx, &work)
}

// cancelarAjeno lleva un envío de otro catálogo hasta que no pueda salir y lo
// retira, o lo deja como está si el relevo no contesta (y entonces devuelve el
// error). Lo que el relevo contesta y no se puede arreglar desde aquí se retira
// como «dudoso»: nunca queda una fila atascada para siempre.
//
// Lo que ya salió se retira con su registro («salió») y su MIME, no en silencio.
// Mientras el relevo no contestaba, la fila estaba en «No saldrán» como «se está
// cancelando», y otro dispositivo con el trabajo pudo enviarlo entretanto. La bóveda
// no lee lo enviado de ese catálogo: retirarla sin más la hacía desaparecer de la
// lista que prometía cancelarla, y quien lo diera por no enviado lo escribiría otra
// vez.
func (r *Repository) cancelarAjeno(ctx context.Context, work *outboundIntent) error {
	// Un recibo final ya guardado no cambia: lo que salió, salió.
	if work.Receipt != nil && work.Receipt.Accepted() {
		return r.retirarAjeno(work, api.MotivoSaltadoSalio)
	}
	if err := r.cfg.AuthorizeSubmission(ctx); err != nil {
		return err
	}
	receipt, err := r.reciboAjeno(ctx, work)
	if errors.Is(err, errNadieLoRegistra) {
		// Nunca llegó al relevo y el relevo no deja registrarlo: no salió, y no puede
		// salir desde ningún dispositivo.
		return r.retirarAjeno(work, api.MotivoSaltadoTraspaso)
	}
	for intento := 0; ; intento++ {
		if err != nil {
			return r.falloDelRelevo(work, err)
		}
		if validateImmutableSubmissionReceipt(work, receipt) != nil {
			// El relevo tiene otra cosa con esta operación: no se sabe qué salió.
			return r.retirarAjeno(work, api.MotivoSaltadoDudoso)
		}
		switch {
		case receipt.Canceled:
			return r.retirarAjeno(work, r.motivoCancelado(work))
		case receipt.Accepted():
			return r.retirarAjeno(work, api.MotivoSaltadoSalio)
		case receipt.Generation <= 0 || !soloListoOFallido(receipt.States):
			// Alguien ya lo está enviando, o lo envió a una parte: puede que haya salido.
			return r.retirarAjeno(work, api.MotivoSaltadoDudoso)
		}
		if err := r.proponerCancelacion(work, receipt); err != nil {
			return err
		}
		var cancelado model.SubmissionReceipt
		cancelado, err = r.controlAjeno(ctx, work)
		if err == nil {
			p := work.Proposal
			if validateImmutableSubmissionReceipt(work, cancelado) != nil || !cancelado.Canceled || cancelado.Generation != p.Generation || cancelado.Control != p.Control {
				return r.retirarAjeno(work, api.MotivoSaltadoDudoso)
			}
			return r.retirarAjeno(work, api.MotivoSaltadoTraspaso)
		}
		if clasificarRelevo(err) != relevoControlMovido || intento >= reintentosControl {
			return r.falloDelRelevo(work, err)
		}
		// Otro dispositivo movió el control: se cancela lo que el relevo tiene AHORA.
		receipt, err = r.reciboDelRelevo(ctx, work.Attempt.Operation)
	}
}

// reciboAjeno es el recibo del relevo. Si nunca llegó a él (Matrix se cayó entre
// preparar y registrar), se registra ahora, solo con el compromiso del mensaje y la
// generación 1, para poder cancelarlo: sin trabajo compartido ni mensaje, que no
// están en este catálogo.
func (r *Repository) reciboAjeno(ctx context.Context, work *outboundIntent) (model.SubmissionReceipt, error) {
	op := work.Attempt.Operation
	receipt, err := r.reciboDelRelevo(ctx, op)
	if err == nil || clasificarRelevo(err) != relevoNoEncontrado {
		return receipt, err
	}
	if work.Input.Generation > 1 {
		// Avanzó de generación en el relevo y el relevo no lo conoce: no se sabe qué
		// pasó, y registrar solo vale para la 1.
		return receipt, err
	}
	if err := r.primeraGeneracion(work); err != nil {
		return receipt, err
	}
	registrado, err := llamarRelevo(ctx, func(ctx context.Context) (model.SubmissionReceipt, error) {
		return r.cfg.Submission.Register(ctx, model.SubmissionRegistration{Input: work.Input, Fingerprint: work.Fingerprint})
	})
	switch {
	case err != nil && clasificarRelevo(err) == relevoControlMovido:
		// Otro lo registró con otro control a la vez: vale el que tenga el relevo.
		return r.reciboDelRelevo(ctx, op)
	case registroImposible(err):
		return registrado, errNadieLoRegistra
	}
	return registrado, err
}

// errNadieLoRegistra: el relevo no conoce la operación y no deja registrarla.
var errNadieLoRegistra = errors.New("mail: el relevo no deja registrar el envío")

// registroImposible: el Register del relevo dice que esta operación no se puede
// registrar, para nadie. services/mail da 403 cuando el From ya no es de la cuenta
// (ErrFromNoAutorizado, delivery/private_submission.go) y 404 cuando la dirección o
// la cuenta ya no existen. Que sea el Register importa: el Receipt de justo antes
// pasó la misma sesión y la misma autoridad (privateSubmissionAuthority), así que un
// 403 aquí no es la sesión. Antes se reintentaba cada 30 s para siempre: la fila se
// quedaba en «cancelando», contaba como pendiente al cerrar sesión, y quitarla de la
// lista devolvía el mismo 403.
func registroImposible(err error) bool {
	var respuesta *api.Error
	return errors.As(err, &respuesta) && (respuesta.Status == 403 || respuesta.Status == 404)
}

func (r *Repository) reciboDelRelevo(ctx context.Context, op string) (model.SubmissionReceipt, error) {
	return llamarRelevo(ctx, func(ctx context.Context) (model.SubmissionReceipt, error) {
		return r.cfg.Submission.Receipt(ctx, op)
	})
}

func (r *Repository) controlAjeno(ctx context.Context, work *outboundIntent) (model.SubmissionReceipt, error) {
	p := work.Proposal
	change := model.SubmissionControlChange{Epoch: work.Attempt.Epoch, Operation: work.Attempt.Operation, Fingerprint: work.Fingerprint, Generation: p.ExpectedGeneration, Control: p.ExpectedControl, NextControl: p.Control, Cancel: true}
	return llamarRelevo(ctx, func(ctx context.Context) (model.SubmissionReceipt, error) {
		return r.cfg.Submission.Control(ctx, change)
	})
}

func llamarRelevo(ctx context.Context, llamada func(context.Context) (model.SubmissionReceipt, error)) (model.SubmissionReceipt, error) {
	ctx, cancel := context.WithTimeout(ctx, esperaRelevo)
	defer cancel()
	return llamada(ctx)
}

// proponerCancelacion deja en la fila, ANTES de llamar, una cancelación que espera
// exactamente la generación y el control del recibo recién pedido. La bóveda no lee
// el catálogo de Matrix, así que esa es la única forma de saber el control actual;
// el CAS del relevo solo compara. Repetir la misma propuesta tras perder la
// respuesta es idempotente en el relevo. Sustituye cualquier propuesta vieja (un
// cambio de hora a medias de Matrix, o una cancelación que esperaba otro control).
func (r *Repository) proponerCancelacion(work *outboundIntent, receipt model.SubmissionReceipt) error {
	if p := work.Proposal; p != nil && p.Cancel && p.Traspaso && p.ExpectedGeneration == receipt.Generation && p.ExpectedControl == receipt.Control && p.Generation == receipt.Generation+1 {
		return nil
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	generation := receipt.Generation + 1
	commitment, err := outboundControl(work, generation, nonce, work.ReleaseAt, true)
	if err != nil {
		clear(nonce)
		return err
	}
	work.Proposal = &outboundProposal{ExpectedGeneration: receipt.Generation, ExpectedControl: receipt.Control, Generation: generation, Nonce: nonce, ReleaseAt: work.ReleaseAt, Cancel: true, Control: commitment, Traspaso: true}
	return r.saveOutbound(work)
}

// motivoCancelado: un recibo ya cancelado es del traspaso si ya hay registro (se
// cayó entre registrar y retirar) o si la fila lleva la cancelación que propuso la
// bóveda (se cayó entre el Control aceptado y el registro). Si no, lo canceló otro
// —la persona desde Matrix— y se retira sin más.
func (r *Repository) motivoCancelado(work *outboundIntent) string {
	if r.hayRegistroCancelado(work.Attempt.Operation) || work.Proposal != nil && work.Proposal.Cancel && work.Proposal.Traspaso {
		return api.MotivoSaltadoTraspaso
	}
	return ""
}

func soloListoOFallido(states []string) bool {
	for _, state := range states {
		if state != "ready" && state != "failed" {
			return false
		}
	}
	return len(states) > 0
}

// falloDelRelevo: lo que se puede reintentar deja la fila como está y devuelve el
// error; lo demás la retira como «dudoso». Nunca un bucle sin fin.
func (r *Repository) falloDelRelevo(work *outboundIntent, err error) error {
	switch clasificarRelevo(err) {
	case relevoReintentable, relevoControlMovido:
		return err
	default:
		return r.retirarAjeno(work, api.MotivoSaltadoDudoso)
	}
}

type claseRelevo int

const (
	relevoReintentable claseRelevo = iota
	relevoPermanente
	relevoNoEncontrado
	relevoControlMovido
)

// conflictosPasajeros son los 409 del relevo que dicen cómo está la cuenta en el
// servidor AHORA, no qué le pasó a este envío, y que se arreglan solos o al volver
// a abrir (services/mail, privateSubmissionAuthority y privateMailError):
//   - private_mail_ingress_required: la entrada privada aún no está lista, o
//     comprobarlo falló (un tropiezo de la base de datos da el mismo código);
//   - private_mail_delivery_in_flight: hay una entrega en curso en la cuenta;
//   - private_storage_migration_required: el almacén está a medio traspasar;
//   - storage_identity_changed: la sesión cambió de identidad de almacén.
//
// Antes todo 409 que no fuera un control movido era permanente: un tropiezo al
// comprobar la entrada retiraba la fila como «dudoso» sin tocar el control del
// relevo, y la valla que pide la decisión (se CANCELA) se perdía para siempre.
var conflictosPasajeros = []string{"private_mail_ingress_required", "private_mail_delivery_in_flight", "private_storage_migration_required", "storage_identity_changed"}

// clasificarRelevo lee lo que contestó el relevo. El transporte devuelve *api.Error
// con el estado HTTP y el código del servicio (services/mail convierte sus
// centinelas en 409 con código, private_submission.go), así que eso es lo que se
// mira, y el código antes que el estado. La red, la sesión, el límite de peticiones,
// los fallos del servidor y los conflictosPasajeros se reintentan. Lo demás no se
// arregla repitiendo: otro envío con la misma operación, una entrega ya empezada,
// una época que ya no es la del servidor o una petición que no vale; también un 409
// con un código que esta versión no conoce, para que nada se quede reintentándose
// para siempre.
func clasificarRelevo(err error) claseRelevo {
	var respuesta *api.Error
	if errors.As(err, &respuesta) && respuesta.Status > 0 {
		switch status, code := respuesta.Status, respuesta.Code(); {
		case status == 404:
			return relevoNoEncontrado
		case status == 409 && code == "private_mail_control_changed":
			return relevoControlMovido
		case status == 409 && slices.Contains(conflictosPasajeros, code):
			return relevoReintentable
		case status == 401 || status == 403 || status == 408 || status == 429 || status >= 500:
			return relevoReintentable
		case status >= 400:
			return relevoPermanente
		}
		return relevoReintentable
	}
	// Lo que el propio transporte rechaza antes de pedir (una petición que no vale)
	// tampoco se arregla repitiendo.
	if errors.Is(err, model.ErrSubmission) || errors.Is(err, ErrRecord) {
		return relevoPermanente
	}
	return relevoReintentable
}

// retirarAjeno retira la fila: primero el registro (si hay motivo), después la
// fila. Con registro, el MIME preparado se queda (es la única copia accesible);
// sin él no lo va a ver nadie y se borra. Sin motivo solo se retira lo que otro
// canceló (motivoCancelado): no salió, que es lo que se había dicho de él. Un
// registro que ya existe no se reescribe: su motivo se decidió cuando se canceló.
func (r *Repository) retirarAjeno(work *outboundIntent, motivo string) error {
	owner := r.outboundOwner()
	op := work.Attempt.Operation
	switch {
	case motivo != "" && !r.hayRegistroCancelado(op):
		if err := r.registrarCancelado(work, motivo); err != nil {
			return err
		}
	case motivo == "" && work.Source != nil && !r.hayRegistroCancelado(op):
		if err := r.cfg.Journal.DeleteStagedFile(owner, outboundStage, *work.Source); err != nil {
			return err
		}
	}
	return r.cfg.Journal.Delete(owner, outboundNamespace, op)
}

func (r *Repository) registrarCancelado(work *outboundIntent, motivo string) error {
	registro := envioCancelado{Version: 1, Attempt: work.Attempt, Programado: programado(work.Attempt.Operation, work.Input, work.Message, work.ReleaseAt), Motivo: motivo, Source: work.Source}
	return r.cfg.Journal.Write(r.outboundOwner(), envioCanceladoNamespace, work.Attempt.Operation, registro)
}

func (r *Repository) hayRegistroCancelado(op string) bool {
	var registro json.RawMessage
	found, err := r.cfg.Journal.Read(r.outboundOwner(), envioCanceladoNamespace, op, &registro)
	clear(registro)
	return err == nil && found
}

// RegistrarEnvioRetirado deja constancia de una fila del diario de envíos que se va
// a retirar sin pasar por el relevo, porque es de otra época o de otro ámbito y no
// puede salir de aquí (mail/application.retirarEnviosAjenos, con el cerrojo de la
// fila). El relevo va atado a la época actual, así que no se le puede preguntar. El
// motivo sale de la propia fila:
//   - con un recibo aceptado o cancelado ya se sabe qué pasó: sin registro, y su
//     MIME preparado se borra, porque no lo va a ver nadie;
//   - si se compartió o se intentó, pudo salir antes del cambio de época: «dudoso»;
//   - si no, no salió ni saldrá: «traspaso».
//
// Con un error, quien retira deja la fila donde está y la bóveda abre igual.
func (r *Repository) RegistrarEnvioRetirado(id string, raw []byte) error {
	var work outboundIntent
	err := json.Unmarshal(raw, &work)
	defer clear(work.Envelope)
	if err != nil || work.Attempt.Operation != id {
		return ErrRecord
	}
	if work.Receipt != nil && (work.Receipt.Accepted() || work.Receipt.Canceled) {
		if work.Source == nil {
			return nil
		}
		return r.cfg.Journal.DeleteStagedFile(r.outboundOwner(), outboundStage, *work.Source)
	}
	motivo := api.MotivoSaltadoTraspaso
	if work.Shared || work.Attempted {
		motivo = api.MotivoSaltadoDudoso
	}
	return r.registrarCancelado(&work, motivo)
}

// enviosCancelados son los registros, para EnviosSaltados.
func (r *Repository) enviosCancelados() ([]envioCancelado, error) {
	rows, err := r.cfg.Journal.List(r.outboundOwner(), envioCanceladoNamespace)
	if err != nil {
		return nil, err
	}
	out := make([]envioCancelado, 0, len(rows))
	for _, row := range rows {
		var registro envioCancelado
		if json.Unmarshal(row.Value, &registro) != nil || registro.Version != 1 {
			// Se enseña con lo que tenga: la persona lo puede quitar igual.
			registro = envioCancelado{Version: 1, Programado: api.MailScheduled{ID: row.ID}, Motivo: api.MotivoSaltadoDudoso}
		}
		registro.Programado.ID = row.ID
		out = append(out, registro)
	}
	return out, nil
}

// quitarRegistroCancelado borra el registro y su MIME preparado, con el cerrojo de
// la fila del envío cogido. Si la fila sigue en el diario (se cayó entre registrar y
// retirarla), el MIME es aún suyo y no se toca: la próxima pasada la retira.
func (r *Repository) quitarRegistroCancelado(id string) (bool, error) {
	owner := r.outboundOwner()
	var raw json.RawMessage
	found, err := r.cfg.Journal.Read(owner, envioCanceladoNamespace, id, &raw)
	defer clear(raw)
	if err != nil || !found {
		return false, err
	}
	// Un registro que no se entiende se quita igual: es lo que la persona pidió.
	var registro envioCancelado
	_ = json.Unmarshal(raw, &registro)
	var fila json.RawMessage
	sigue, err := r.cfg.Journal.Read(owner, outboundNamespace, id, &fila)
	clear(fila)
	if err != nil {
		return true, err
	}
	if registro.Source != nil && !sigue {
		if err := r.cfg.Journal.DeleteStagedFile(owner, outboundStage, *registro.Source); err != nil {
			return true, err
		}
	}
	return true, r.cfg.Journal.Delete(owner, envioCanceladoNamespace, id)
}
