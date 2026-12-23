// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/paralelo"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// RetainedOutbound retains the exact historical delivery state. Only a held,
// never-attempted item may be prepared for delivery after fresh SMTP consent.
// Sending/uncertain/failed/sent items remain exportable; none is auto-retried.
type RetainedOutbound struct {
	Source     storage.StreamSourceRow `json:"source"`
	Operation  string                  `json:"operation"`
	From       string                  `json:"from"`
	Recipients []string                `json:"recipients"`
	// Subject es el asunto del MIME retenido. Sin él, «Del servidor, sin enviar» era
	// una lista de destinatarios y la persona no sabía cuál iba a enviar. Vacío si la
	// cabecera del MIME no se puede leer: la lista no falla por un asunto.
	Subject   string    `json:"subject"`
	State     string    `json:"state"`
	Hold      string    `json:"hold"`
	ReleaseAt time.Time `json:"release_at"`
	Eligible  bool      `json:"eligible"`
	// Situacion dice qué le pasó, para contarlo con verdad (situacionRetenido): lo que
	// se puede enviar, lo que no les llegó o lo que no se sabe.
	Situacion string `json:"situation"`
	// Preparado: ya se pidió enviarlo o se quitó, desde aquí o desde otro dispositivo,
	// y no hay nada que decidir: lo que se vea de él está en «Programados», en
	// «Enviados» o en «No saldrán», no en lo retenido. Lo dice la fila o el recibo de
	// este dispositivo, el mensaje o el trabajo de su operación en el catálogo (lo pidió
	// cualquier dispositivo de esta bóveda), o un recibo del relevo (lo pidió otro
	// catálogo, como una bóveda que se vació, o se quitó: DescartarRetenido).
	Preparado bool `json:"prepared"`
	// SinConfirmar: el relevo no contestó y no se sabe si otro dispositivo ya lo pidió o
	// lo quitó. «Enviar» lo vuelve a preguntar; el aviso al cargar no lo cuenta.
	SinConfirmar bool `json:"unconfirmed,omitempty"`
}
type retainedOutboundMetadata struct {
	ID         string    `json:"id"`
	From       string    `json:"mail_from"`
	Recipients []string  `json:"recipients"`
	State      string    `json:"state"`
	Hold       string    `json:"hold"`
	Attempts   *int      `json:"attempts"`
	ReleaseAt  time.Time `json:"next_retry_at"`
}

// Las situaciones de un envío retenido (RetainedOutbound.Situacion). Cada una lleva su
// texto en la web: antes todo lo que no se podía enviar decía «Puede que haya salido.
// Compruébalo en lo enviado», y en el correo del servidor eso es falso. Submit guarda la
// copia en Enviados ANTES de encolar (services/mail, delivery/outbound.go), así que «lo
// enviado» siempre lo tenía, la persona lo daba por enviado, y a los destinatarios de
// la fila no les llegó nunca.
const (
	// RetenidoEnviar: retenido sin intentar (programado o deshacer) y con un sobre que
	// vale. Se puede enviar con un consentimiento nuevo.
	RetenidoEnviar = "enviar"
	// RetenidoNoLlego: a los destinatarios de su fila no les llegó y nadie lo va a
	// volver a intentar (la cuenta está congelada y la bóveda no lo ofrece). Es
	// 'deferred' (MarkDeferred deja en la fila justo a quienes el destino no aceptó),
	// 'queued' sin retener (la cola no llegó a intentarlo: tras un intento fallido la
	// fila pasa a 'deferred') o una retenida que no se puede enviar desde aquí. Llegan
	// así de las cuentas que pasaron a la bóveda antes de que la API rebotara con aviso
	// lo pendiente al congelar (9f61eb2e8).
	RetenidoNoLlego = "no_llego"
	// RetenidoDudoso: cualquier otro estado. 'sending' no puede estar en la captura
	// (captureMetadata contesta ErrPrivateStorageBusy), pero un estado que esta versión
	// no conozca tampoco se puede dar por no llegado.
	RetenidoDudoso = "dudoso"
)

func situacionRetenido(v RetainedOutbound) string {
	switch {
	case v.Eligible:
		return RetenidoEnviar
	case v.State == "deferred" || v.State == "queued":
		return RetenidoNoLlego
	default:
		return RetenidoDudoso
	}
}

func (r *Repository) retainedOutboundOperation(id string) string {
	// UUIDv8 from SHA-256: a stable operation across devices, not key material.
	input, _ := json.Marshal([]string{"mail-retained-outbound-v1", r.cfg.Scope.Tenant, r.cfg.Scope.Subject, r.cfg.MigrationState.Epoch, id})
	sum := sha256.Sum256(input)
	clear(input)
	var operation uuid.UUID
	copy(operation[:], sum[:16])
	operation[6] = operation[6]&0x0f | 0x80
	operation[8] = operation[8]&0x3f | 0x80
	return operation.String()
}

// metadatosRetenidosLegibles: la fila es de metadatos de un envío y cabe en memoria.
func metadatosRetenidosLegibles(row storage.StreamSourceRow) bool {
	return row.Kind == "outbound" && row.Validate() == nil && row.Size <= 1<<20
}

// retainedOutboundOf lee los metadatos de un envío retenido dentro de r.run, con el
// catálogo s: verifyArchive comprueba tamaño y SHA-256 del documento.
func (r *Repository) retainedOutboundOf(ctx context.Context, s storage.AtomicCatalogSnapshot, item ImportedSource) (RetainedOutbound, error) {
	row := item.Source
	if !metadatosRetenidosLegibles(row) {
		return RetainedOutbound{Source: row, Operation: r.retainedOutboundOperation(row.ID)}, ErrRecord
	}
	version, err := r.archiveVersion(s, row, item.Archive)
	if err == nil && sinContenido(s, version.ObjectID)[version.Reference] {
		err = errEliminado
	}
	if err != nil {
		return RetainedOutbound{Source: row, Operation: r.retainedOutboundOperation(row.ID)}, err
	}
	raw, err := r.verifyArchiveVersion(ctx, version, row)
	defer clear(raw)
	if err != nil {
		return RetainedOutbound{Source: row, Operation: r.retainedOutboundOperation(row.ID)}, err
	}
	return r.retenidoDeMetadatos(row, raw)
}

// retenidoDeMetadatos es el envío retenido que describen los metadatos raw de la fila.
func (r *Repository) retenidoDeMetadatos(row storage.StreamSourceRow, raw []byte) (RetainedOutbound, error) {
	value := RetainedOutbound{Source: row, Operation: r.retainedOutboundOperation(row.ID)}
	var metadata retainedOutboundMetadata
	if json.Unmarshal(raw, &metadata) != nil || metadata.ID != row.ID {
		return value, ErrRecord
	}
	value.From, value.Recipients, value.State, value.Hold, value.ReleaseAt = metadata.From, metadata.Recipients, metadata.State, metadata.Hold, metadata.ReleaseAt
	// Reuse the pure immutable submission validator for envelope syntax. This does
	// not persist, submit, or grant consent to any operation.
	envelope := model.Submission{Operation: value.Operation, Epoch: r.cfg.MigrationState.Epoch, From: value.From, Recipients: value.Recipients, Consent: model.SMTPConsent}
	value.Eligible = value.State == "queued" && (value.Hold == "scheduled" || value.Hold == "undo") && metadata.Attempts != nil && *metadata.Attempts == 0 && !value.ReleaseAt.IsZero() && envelope.Validate() == nil
	value.Situacion = situacionRetenido(value)
	return value, nil
}

// retainedFinal: el servidor ya había terminado con él al traspasar. La fuente
// retenida trae la tabla outbound ENTERA de la cuenta (services/mail,
// privateMailCaptureSQL): lo enviado se queda con state='sent', lo rebotado con
// 'bounced' y lo cancelado con 'cancelled'. Eso es historia, no algo que se quedó en
// la cola; antes se enseñaba para siempre como «No salió.» o «Puede que haya salido»,
// también un rebote de hace años o algo que la persona canceló.
//
// La definición es model.EnvioTerminado, la misma con la que services/mail contesta
// qué no estaba terminado (soloSinTerminar): las dos tienen que decir lo mismo.
func retainedFinal(state string) bool {
	return model.EnvioTerminado(state)
}

// retainedReceiptV2 es el recibo comprobado; sin ok si es v1, que no tiene fuentes
// retenidas.
func (r *Repository) retainedReceiptV2(ctx context.Context, s storage.AtomicCatalogSnapshot) (ImportReceipt, bool, error) {
	receipt, err := r.loadImportReceipt(ctx, s)
	if err != nil || receipt.Kind != migrationKindV2 {
		return ImportReceipt{}, false, err
	}
	if err := r.checkRetainedReceipt(receipt); err != nil {
		return ImportReceipt{}, false, err
	}
	return receipt, true, nil
}

// retenidosIndiceNamespace es una caché del dispositivo: los envíos retenidos que
// el servidor no había terminado, con su asunto, y los que el relevo ya conoce. La
// fuente retenida no cambia en una época, así que se calcula una vez (por sesión en
// la web, que borra la base al salir) y no en cada carga de Mail, que es cuando se
// pide para el aviso. No es trabajo pendiente: si falta o no cuadra, se calcula otra
// vez.
const (
	retenidosIndiceNamespace = "mail-private-retained-index-v1"
	retenidosIndiceID        = "pendientes"
	// versionIndiceRetenidos 2: lleva Situacion y EnElRelevo, y ya no guarda un asunto
	// vacío por un fallo pasajero. Los de la 1 se calculan otra vez.
	versionIndiceRetenidos = 2
	// retenidosEnVuelo: lecturas a la vez de los metadatos de lo retenido. Cada una es
	// un viaje al almacén (en la web, del núcleo al anfitrión y al servidor).
	retenidosEnVuelo = 8
)

type indiceRetenidos struct {
	Version int                `json:"v"`
	Clave   string             `json:"clave"`
	Filas   []RetainedOutbound `json:"filas"`
	// EnElRelevo son los ids de las filas que el relevo ya conoce: se pidió enviarlas o
	// se quitaron, desde cualquier dispositivo. Eso no deja de ser verdad, así que no se
	// le vuelve a preguntar por ellas.
	EnElRelevo []string `json:"en_el_relevo,omitempty"`
}

// claveRetenidos ata el índice a la época, al ámbito y a las filas exactas de la
// fuente retenida: si cualquiera cambia, el índice no vale.
func (r *Repository) claveRetenidos(receipt ImportReceipt) string {
	parts := []string{"mail-retained-index-v1", r.cfg.Scope.Tenant, r.cfg.Scope.Subject, r.cfg.MigrationState.Epoch}
	for _, item := range receipt.Sources {
		if row := item.Source; row.Kind == "outbound" || row.Kind == "mime_outbound" {
			parts = append(parts, row.Kind, row.ID, row.SHA256, strconv.FormatInt(row.Size, 10))
		}
	}
	input, _ := json.Marshal(parts)
	return digest(input)
}

func (r *Repository) indiceRetenidos(clave string) (indiceRetenidos, bool) {
	var indice indiceRetenidos
	found, err := r.cfg.Journal.Read(r.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID, &indice)
	if err != nil || !found || indice.Version != versionIndiceRetenidos || indice.Clave != clave {
		return indiceRetenidos{}, false
	}
	return indice, true
}

// guardarIndiceRetenidos: si no se puede guardar, la próxima vez se calcula otra vez.
// No es un fallo de la lista.
func (r *Repository) guardarIndiceRetenidos(indice indiceRetenidos) {
	indice.Version = versionIndiceRetenidos
	_ = r.cfg.Journal.Write(r.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID, indice)
}

// anotarEnElRelevo apunta en el índice de clave las filas que el relevo ya conoce.
func (r *Repository) anotarEnElRelevo(clave string, ids []string) {
	indice, ok := r.indiceRetenidos(clave)
	if !ok {
		return
	}
	conocidas := conjunto(indice.EnElRelevo)
	for _, id := range ids {
		if !conocidas[id] {
			indice.EnElRelevo = append(indice.EnElRelevo, id)
		}
	}
	r.guardarIndiceRetenidos(indice)
}

func conjunto(valores []string) map[string]bool {
	out := make(map[string]bool, len(valores))
	for _, v := range valores {
		out[v] = true
	}
	return out
}

// listaRetenidos es lo que sale de retenidosPendientes.
type listaRetenidos struct {
	clave string
	// filas: lo que el servidor no había terminado, con su asunto.
	filas []RetainedOutbound
	// pedidas: operaciones con su mensaje o su trabajo en el catálogo.
	pedidas map[string]bool
	// enRelevo: ids de las filas que el relevo ya conoce (del índice).
	enRelevo map[string]bool
}

// archivoRetenido es lo que hace falta para leer, sin el repositorio cogido, los
// metadatos de un envío retenido: su fila y la versión de su archivo en el catálogo.
type archivoRetenido struct {
	row     storage.StreamSourceRow
	version storage.ObjectVersion
	// eliminado: se fue del todo con su mensaje. Cuenta para comprobar que services/mail
	// habla de esta misma captura (soloSinTerminar), y no se lee.
	eliminado bool
}

// retenidosPendientes son los envíos retenidos que el servidor no había terminado,
// con su asunto, y lo que se sabe de quién los pidió. Del índice, si está.
//
// Sin él hay que leer los metadatos de TODAS las filas 'outbound' de la fuente, también
// las ya enviadas: el estado solo está ahí dentro, y services/mail nunca borra una fila
// de entrega (hay una por dominio de destino de cada correo enviado). Con miles, son
// miles de viajes al almacén. Antes se hacían uno tras otro y con el repositorio cogido
// (r.mu), así que la bandeja y todo lo demás esperaban. Ahora el catálogo se mira con
// él cogido (las versiones de cada archivo, sin red) y los metadatos se leen sin él,
// retenidosEnVuelo a la vez. Y solo los de lo que services/mail dice que no estaba
// terminado (soloSinTerminar), si lo dice. Las cifras, en
// BenchmarkRetenidosDeUnaCuentaGrande.
func (r *Repository) retenidosPendientes(parent context.Context) (listaRetenidos, error) {
	var lista listaRetenidos
	ctx, done, err := r.start(parent)
	if err != nil {
		return lista, err
	}
	defer done()
	var archivos []archivoRetenido
	var mime map[string]storage.StreamSourceRow
	cacheada := false
	err = r.runAdmitted(ctx, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		receipt, ok, err := r.retainedReceiptV2(ctx, s)
		if err != nil || !ok {
			return err
		}
		lista.clave = r.claveRetenidos(receipt)
		if indice, ok := r.indiceRetenidos(lista.clave); ok {
			cacheada = true
			lista.filas, lista.enRelevo = indice.Filas, conjunto(indice.EnElRelevo)
			lista.pedidas = pedidasEnElCatalogo(s, lista.filas)
			return nil
		}
		archivos, mime, err = r.archivosRetenidos(s, receipt)
		return err
	})
	if err != nil || cacheada || lista.clave == "" {
		return lista, err
	}
	archivos = slices.DeleteFunc(r.soloSinTerminar(ctx, archivos), func(archivo archivoRetenido) bool { return archivo.eliminado })
	if lista.filas, err = r.leerRetenidos(ctx, archivos); err != nil {
		return lista, err
	}
	// Los asuntos se leen después, solo de las filas que se van a enseñar. Sus MIME se
	// resuelven todos con un solo catálogo y el recibo una vez (fuentesDeAsuntos), y se
	// leen sin el repositorio cogido. Cada asunto era un OpenRetainedSource: otra carga
	// del catálogo y otra del recibo entero. Con 1.000 filas y 20 pendientes eran el 82 %
	// de la CPU de la carga (la mitad el catálogo; el 29 %, bajar, comprobar y
	// descodificar el recibo), y con r.mu cogido (BenchmarkRetenidosDeUnaCuentaGrande).
	var fuentes []fuenteDeAsunto
	err = r.runAdmitted(ctx, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		lista.pedidas = pedidasEnElCatalogo(s, lista.filas)
		fuentes = r.fuentesDeAsuntos(ctx, s, lista.filas, mime)
		return nil
	})
	if err != nil {
		return lista, err
	}
	// Se leen retenidosEnVuelo a la vez, como los metadatos: con el recibo y el
	// catálogo fuera, lo que quedaba de la carga eran estos viajes uno tras otro (cuatro
	// por asunto). Uno que no se pudo leer por un fallo pasajero (la red, el contexto)
	// se enseña vacío esta vez, pero el índice no se guarda: si no, se quedaba vacío
	// toda la sesión y la persona elegía «Enviar» o «Quitar» sin saber de qué correo.
	asuntos := make([]string, len(fuentes))
	ciertos := make([]bool, len(fuentes))
	paralelo.RepartirEnVuelo(len(fuentes), retenidosEnVuelo, func(i int) {
		asuntos[i], ciertos[i] = r.retainedSubject(ctx, fuentes[i])
	})
	completo := true
	for i, fuente := range fuentes {
		lista.filas[fuente.fila].Subject = asuntos[i]
		completo = completo && ciertos[i]
	}
	if completo {
		r.guardarIndiceRetenidos(indiceRetenidos{Clave: lista.clave, Filas: lista.filas})
	}
	return lista, nil
}

// archivosRetenidos son, con el catálogo s, las versiones de los metadatos de cada
// envío del recibo y las filas de los MIME por id. No pide nada a la red.
func (r *Repository) archivosRetenidos(s storage.AtomicCatalogSnapshot, receipt ImportReceipt) ([]archivoRetenido, map[string]storage.StreamSourceRow, error) {
	var archivos []archivoRetenido
	mime := map[string]storage.StreamSourceRow{}
	faltan := sinContenido(s, "")
	for _, item := range receipt.Sources {
		switch row := item.Source; row.Kind {
		case "outbound":
			if !metadatosRetenidosLegibles(row) {
				return nil, nil, ErrRecord
			}
			version, err := r.archiveVersion(s, row, item.Archive)
			if err != nil {
				return nil, nil, err
			}
			archivos = append(archivos, archivoRetenido{row: row, version: version, eliminado: faltan[item.Archive]})
		case "mime_outbound":
			mime[row.ID] = row
		}
	}
	return archivos, mime, nil
}

// soloSinTerminar deja, de los archivos de los envíos retenidos, los que services/mail
// dice que no estaban terminados al congelar (Config.EnviosSinTerminar). Sin eso hay
// que leer los metadatos de todos para saber su estado, y en la web en cada sesión: su
// índice (indiceRetenidos) se borra al salir. Una cuenta con 5.000 envíos y 20 sin
// terminar eran 5.000 peticiones; así son una y 20.
//
// Es una pista, no la fuente. De lo que se lista se siguen leyendo de la bóveda los
// metadatos, con su SHA-256, y se vuelve a mirar el estado (leerRetenidos), así que lo
// que se enseña sigue siendo lo que dice la bóveda. Lo que el servidor da por terminado
// no se lee: es la misma captura (sin UPDATE ni DELETE) y la misma definición de
// terminado (model.EnvioTerminado).
//
// Si no hay a quién preguntar, no contesta (un services/mail anterior da 404, uno caído
// no contesta en esperaRelevo) o la respuesta no es de esta captura (otra época, otro
// número de filas, un id que el recibo no tiene), se leen todos, como antes: no se
// rompe nada y nunca se calla un envío por una respuesta que no cuadra.
//
// Lo que no se puede comprobar aquí es que no falte uno con el total bien: en eso se
// fía de services/mail, que es quien capturó esos estados y quien hace los envíos. Un
// servidor que quisiera callar un envío lo tenía más fácil no enviándolo.
func (r *Repository) soloSinTerminar(ctx context.Context, archivos []archivoRetenido) []archivoRetenido {
	if r.cfg.EnviosSinTerminar == nil || len(archivos) == 0 {
		return archivos
	}
	pregunta, cancel := context.WithTimeout(ctx, esperaRelevo)
	defer cancel()
	lista, err := r.cfg.EnviosSinTerminar(pregunta)
	if err != nil || lista.Validate(r.cfg.MigrationState.Epoch) != nil || lista.Total != int64(len(archivos)) {
		return archivos
	}
	posicion := make(map[string]int, len(archivos))
	for i, archivo := range archivos {
		posicion[archivo.row.ID] = i
	}
	quedan := make([]archivoRetenido, 0, len(lista.IDs))
	for _, id := range lista.IDs {
		i, ok := posicion[id]
		if !ok {
			return archivos
		}
		quedan = append(quedan, archivos[i])
	}
	return quedan
}

// leerRetenidos lee los metadatos de cada archivo, sin el repositorio cogido y
// retenidosEnVuelo a la vez, y devuelve lo que el servidor no había terminado, en el
// orden del recibo. Con un fallo se dejan de pedir los que faltan, y se devuelve el
// primero por orden: el resultado no depende de qué lectura acabe antes.
func (r *Repository) leerRetenidos(parent context.Context, archivos []archivoRetenido) ([]RetainedOutbound, error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	leidos := make([]RetainedOutbound, len(archivos))
	fallos := make([]error, len(archivos))
	paralelo.RepartirEnVuelo(len(archivos), retenidosEnVuelo, func(i int) {
		if err := ctx.Err(); err != nil {
			fallos[i] = err
			return
		}
		raw, err := r.verifyArchiveVersion(ctx, archivos[i].version, archivos[i].row)
		if err == nil {
			leidos[i], err = r.retenidoDeMetadatos(archivos[i].row, raw)
		}
		clear(raw)
		if err != nil {
			fallos[i] = err
			cancel()
		}
	})
	if err := primerFallo(parent, fallos); err != nil {
		return nil, err
	}
	var filas []RetainedOutbound
	for _, leido := range leidos {
		if !retainedFinal(leido.State) {
			filas = append(filas, leido)
		}
	}
	return filas, nil
}

// primerFallo es el primer error por orden que no sea solo la cancelación que provocó
// otro fallo; si solo hay de esos, el del contexto de quien llamó.
func primerFallo(parent context.Context, fallos []error) error {
	var cancelado error
	for _, err := range fallos {
		switch {
		case err == nil:
		case errors.Is(err, context.Canceled) && parent.Err() == nil:
			cancelado = err
		default:
			return err
		}
	}
	return cancelado
}

// pedidasEnElCatalogo son las operaciones que ya tienen su mensaje o su trabajo en
// el catálogo: otro dispositivo de esta bóveda las pidió, y en este no queda nada.
func pedidasEnElCatalogo(s storage.AtomicCatalogSnapshot, filas []RetainedOutbound) map[string]bool {
	objetos := map[string]string{}
	for _, fila := range filas {
		objetos[objectID("message", OutboundMessageID(fila.Operation))] = fila.Operation
		objetos[objectID("outbound", fila.Operation)] = fila.Operation
	}
	pedidas := map[string]bool{}
	for _, version := range s.Heads {
		if op, ok := objetos[version.ObjectID]; ok {
			pedidas[op] = true
		}
	}
	return pedidas
}

// fuenteDeAsunto es el MIME retenido de lista.filas[fila], resuelto en el catálogo
// (o por qué no se pudo) para leer su asunto sin el repositorio cogido.
type fuenteDeAsunto struct {
	fila    int
	row     storage.StreamSourceRow
	version storage.ObjectVersion
	err     error
}

// fuentesDeAsuntos resuelve con el catálogo s los MIME de las filas que tienen uno, con
// las mismas comprobaciones que OpenRetainedSource (el recibo comprobado, la fila
// exacta del recibo y su versión aceptada), pero con el recibo una sola vez para todas.
// No pide nada a la red salvo el recibo, que ya suele estar recordado
// (reciboRecordado). Un fallo de una fila se queda en su err y lo trata retainedSubject
// como lo trataba al abrirla.
func (r *Repository) fuentesDeAsuntos(ctx context.Context, s storage.AtomicCatalogSnapshot, filas []RetainedOutbound, mime map[string]storage.StreamSourceRow) []fuenteDeAsunto {
	var fuentes []fuenteDeAsunto
	var receipt ImportReceipt
	var errRecibo error
	cargado := false
	for i, fila := range filas {
		row, found := mime[fila.Source.ID]
		if !found {
			continue
		}
		fuente := fuenteDeAsunto{fila: i, row: row}
		if !sourceKind(row.Kind) || row.Validate() != nil {
			fuente.err = ErrRecord
		} else {
			if !cargado {
				receipt, errRecibo = r.retainedReceipt(ctx, s)
				cargado = true
			}
			fuente.err = errRecibo
		}
		if fuente.err == nil {
			var selected *ImportedSource
			if selected, fuente.err = selectRetainedSource(receipt, row); fuente.err == nil {
				fuente.version, fuente.err = r.resolveRetainedSourceVersion(s, row, selected)
			}
		}
		fuentes = append(fuentes, fuente)
	}
	return fuentes
}

// retainedSubject es el asunto del MIME retenido. Solo se lee la cabecera
// (eml.LeerCabecera). cierto dice si lo que devuelve vale para guardarlo en el índice:
// un asunto vacío porque la cabecera de verdad no se lee, el MIME pasa del límite o
// está roto para siempre (fallaIgual) es cierto; uno vacío porque falló la red o el
// contexto, no.
//
// Se lee sin el repositorio cogido, dentro del permiso de trabajo de quien llama
// (retenidosPendientes), con la versión ya resuelta (fuentesDeAsuntos).
func (r *Repository) retainedSubject(ctx context.Context, fuente fuenteDeAsunto) (asunto string, cierto bool) {
	limit := r.messageLimit()
	if limit <= 0 || fuente.row.Size > limit {
		return "", true
	}
	if fuente.err != nil {
		return "", fallaIgual(fuente.err) && ctx.Err() == nil
	}
	reader, err := r.abrirFuenteResuelta(ctx, ctx, fuente.row, fuente.version)
	if err != nil {
		return "", fallaIgual(err) && ctx.Err() == nil
	}
	defer cerrarYEsperar(reader)
	vigilado := &lectorVigilado{r: reader}
	message, err := eml.LeerCabecera(ctx, vigilado)
	if err != nil {
		return "", (vigilado.err == nil || fallaIgual(vigilado.err)) && ctx.Err() == nil
	}
	return message.Asunto, true
}

// cerrarYEsperar cierra reader y espera a que acabe la bajada de un MIME grande
// (openMIMEReader). Fuera de OpenRetainedSource nadie la ata al permiso de trabajo
// (retainBodyReader), así que se espera aquí, dentro del de quien llama: el
// repositorio no se cierra con una bajada aún en marcha.
func cerrarYEsperar(reader *bodyReader) {
	_ = reader.Close()
	if reader.streamDone != nil {
		<-reader.streamDone
	}
}

// fallaIgual: el MIME retenido falla igual la próxima vez. ErrRecord es que sus bytes
// no son los del recibo (tamaño o SHA-256) y ErrNotFound que no está: ninguno se
// arregla repitiendo. Antes contaban como un fallo pasajero, el índice no se guardaba
// nunca, y una cuenta con un solo MIME dañado volvía a leer en cada carga los
// metadatos de todo su historial de envíos.
func fallaIgual(err error) bool {
	return errors.Is(err, ErrRecord) || errors.Is(err, ErrNotFound)
}

// lectorVigilado recuerda el primer fallo de lectura que no es el final del MIME: así
// se distingue una cabecera rota de una lectura que se cortó.
type lectorVigilado struct {
	r   io.Reader
	err error
}

func (l *lectorVigilado) Read(p []byte) (int, error) {
	n, err := l.r.Read(p)
	if err != nil && !errors.Is(err, io.EOF) && l.err == nil {
		l.err = err
	}
	return n, err
}

// retainedPrepared dice si la operación ya tiene fila en el diario de envíos o recibo
// en este dispositivo.
func (r *Repository) retainedPrepared(operation string) (bool, error) {
	for _, namespace := range []string{outboundNamespace, outboundReceipts} {
		var raw json.RawMessage
		found, err := r.cfg.Journal.Read(r.outboundOwner(), namespace, operation, &raw)
		clear(raw)
		if err != nil || found {
			return found, err
		}
	}
	return false, nil
}

// retenidosQuitadosNamespace guarda lo que la persona quitó de la lista
// (DescartarRetenido) y cómo quedó en el relevo. Se conserva al cerrar sesión en el
// nativo (storage.PrivateStagingNamespaces) y, en la web, se va con la base entera:
// por eso lo que vale en todas partes es la cancelación en el relevo, no este registro.
const retenidosQuitadosNamespace = storage.MailRetainedDismissedNamespace

// registroQuitado es ese registro. La versión 1 ({"v":1}) la escribía la versión
// anterior, que solo lo quitaba de este dispositivo: se sigue respetando.
type registroQuitado struct {
	Version int `json:"v"`
	// Nonce y NonceCancelar son los de los dos compromisos opacos que se registran en
	// el relevo (outboundControl): la generación 1 y su cancelación. Se guardan ANTES de
	// llamar, para que un reintento tras perder la respuesta repita la misma petición.
	Nonce         []byte `json:"nonce,omitempty"`
	NonceCancelar []byte `json:"nonce_cancelar,omitempty"`
	// Registrado: el relevo tiene la operación con un control que solo conoce este
	// dispositivo. Ya nadie la puede enviar: Submit pide ese control, y
	// PrepareRetainedOutbound se niega en cuanto el relevo la conoce.
	Registrado bool `json:"registrado,omitempty"`
	// Cancelado: el relevo la tiene cancelada (por esto o porque ya lo estaba).
	Cancelado bool `json:"cancelado,omitempty"`
	// SoloAqui: el relevo no la deja registrar (403 o 404: el remitente o la cuenta ya
	// no están) o su sobre no vale. Tampoco se puede enviar desde ningún sitio, pero el
	// relevo no lo puede apuntar: se quita solo de este dispositivo.
	SoloAqui bool `json:"solo_aqui,omitempty"`
}

func (q registroQuitado) quitado() bool {
	return q.Version == 1 || q.Registrado || q.Cancelado || q.SoloAqui
}

// aMedias: registrado en el relevo con el control de este dispositivo, sin cancelar.
func (q registroQuitado) aMedias() bool {
	return q.Version == 2 && q.Registrado && !q.Cancelado && !q.SoloAqui
}

func (r *Repository) registroQuitado(id string) (registroQuitado, bool, error) {
	var raw json.RawMessage
	found, err := r.cfg.Journal.Read(r.outboundOwner(), retenidosQuitadosNamespace, id, &raw)
	defer clear(raw)
	if err != nil || !found {
		return registroQuitado{}, found, err
	}
	var registro registroQuitado
	if json.Unmarshal(raw, &registro) != nil {
		// Uno que no se entiende es que la persona lo quitó: se respeta.
		return registroQuitado{Version: 1}, true, nil
	}
	return registro, true, nil
}

func (r *Repository) apuntarQuitado(id string, registro registroQuitado) error {
	registro.Version = 2
	return r.cfg.Journal.Write(r.outboundOwner(), retenidosQuitadosNamespace, id, registro)
}

// RetainedOutbounds son los envíos que estaban en la cola del servidor al traspasar
// y que el servidor no había terminado (retainedFinal), menos los que la persona
// quitó en este dispositivo. «Del servidor, sin enviar» los enseña con lo que les
// pasó (Situacion), y el aviso al cargar Mail cuenta los que piden una decisión.
//
// Al relevo se le pregunta si alguien ya los pidió o los quitó: la operación es la
// misma en todos los dispositivos, y lo hecho desde otro no deja nada en este. Lo que
// el relevo ya conoce queda en el índice y no se le vuelve a preguntar; lo que no
// conoce, unos minutos (sinPedirEnElRelevo).
func (r *Repository) RetainedOutbounds(ctx context.Context) ([]RetainedOutbound, error) {
	lista, err := r.retenidosPendientes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RetainedOutbound, 0, len(lista.filas))
	var aMedias []string
	for _, fila := range lista.filas {
		registro, quitado, err := r.registroQuitado(fila.Source.ID)
		if err != nil {
			return nil, err
		}
		if quitado && registro.aMedias() {
			aMedias = append(aMedias, fila.Source.ID)
		}
		if quitado && registro.quitado() {
			continue
		}
		fila.Situacion = situacionRetenido(fila)
		fila.Preparado = lista.pedidas[fila.Operation] || lista.enRelevo[fila.Source.ID]
		if !fila.Preparado {
			if fila.Preparado, err = r.retainedPrepared(fila.Operation); err != nil {
				return nil, err
			}
		}
		out = append(out, fila)
	}
	r.retenidosEnElRelevo(ctx, out, lista.clave)
	r.terminarQuitados(ctx, aMedias)
	return out, nil
}

// retenidosEnElRelevo marca como Preparado lo que el relevo ya conoce (cualquier
// recibo: se pidió, salió, se canceló o se quitó, y no se puede pedir otra vez) y como
// SinConfirmar lo que no se le pudo preguntar. Se pregunta por todo lo que no se sabe,
// también lo que no se puede enviar: también eso se quita en el relevo. Las preguntas
// van retenidosEnVuelo a la vez (antes, una tras otra), y en cuanto el relevo no
// contesta a una no se le hacen las que faltan: la lista no espera a un relevo caído
// más de una vez.
func (r *Repository) retenidosEnElRelevo(ctx context.Context, filas []RetainedOutbound, clave string) {
	var preguntar []int
	for i := range filas {
		if !filas[i].Preparado && !r.sinPedir.reciente(filas[i].Operation) {
			preguntar = append(preguntar, i)
		}
	}
	if len(preguntar) == 0 {
		return
	}
	if r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil || r.cfg.AuthorizeSubmission(ctx) != nil {
		for _, i := range preguntar {
			filas[i].SinConfirmar = true
		}
		return
	}
	var caido atomic.Bool
	conocida := make([]bool, len(preguntar))
	paralelo.RepartirEnVuelo(len(preguntar), retenidosEnVuelo, func(n int) {
		fila := &filas[preguntar[n]]
		if caido.Load() {
			fila.SinConfirmar = true
			return
		}
		_, err := r.reciboDelRelevo(ctx, fila.Operation)
		switch {
		case err == nil:
			fila.Preparado, conocida[n] = true, true
		case clasificarRelevo(err) == relevoNoEncontrado:
			r.sinPedir.anotar(fila.Operation)
		default:
			fila.SinConfirmar = true
			caido.Store(true)
		}
	})
	var conocidas []string
	for n, i := range preguntar {
		if conocida[n] {
			conocidas = append(conocidas, filas[i].Source.ID)
		}
	}
	if len(conocidas) > 0 {
		r.anotarEnElRelevo(clave, conocidas)
	}
}

// sinPedirEnElRelevo recuerda unos minutos los envíos retenidos por los que el relevo
// acaba de contestar 404: nadie los ha pedido. Abrir «Programados» justo después de
// cargar Mail repetía la misma pregunta por cada uno, y cada una es una transacción con
// FOR UPDATE en el servidor. Un 404 sí puede cambiar (otro dispositivo lo envía o lo
// quita), así que dura poco y lo que hace este dispositivo lo olvida; lo que el relevo
// conoce no cambia, y va al índice. Si dentro de ese rato otro dispositivo lo envió,
// «Enviar» lo vuelve a preguntar antes de preparar (retainedNotStarted).
type sinPedirEnElRelevo struct {
	mu     sync.Mutex
	vistas map[string]time.Time
}

const vigenciaSinPedir = 5 * time.Minute

func (c *sinPedirEnElRelevo) reciente(op string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	visto, ok := c.vistas[op]
	return ok && time.Since(visto) < vigenciaSinPedir
}

func (c *sinPedirEnElRelevo) anotar(op string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.vistas == nil {
		c.vistas = map[string]time.Time{}
	}
	c.vistas[op] = time.Now()
}

func (c *sinPedirEnElRelevo) olvidar(op string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.vistas, op)
}

// DescartarRetenido quita un envío retenido de «Del servidor, sin enviar» porque la
// persona no lo quiere enviar, en todos sus dispositivos y sesiones.
//
// Lo que vale en todas partes es el relevo: se registra la operación con un control que
// solo conoce este dispositivo y se cancela, como hace la bóveda con lo de otro
// catálogo (outbound_otro_catalogo.go). Desde entonces el relevo tiene su recibo, y la
// lista de cualquier dispositivo, de esta versión o de una anterior, lo da por resuelto
// (Preparado) y no lo vuelve a ofrecer ni a contar en el aviso. Antes solo se apuntaba
// en el diario de este dispositivo, que la web borra al cerrar sesión: el aviso y el
// «Enviar» volvían en cada sesión, y quien ya había decidido no enviarlo podía acabar
// enviándolo. Si el relevo no deja registrarlo (el remitente o la cuenta ya no están)
// tampoco se puede enviar desde ningún sitio, y se quita solo de aquí.
//
// Lo que ya se pidió enviar NO se quita: con fila o recibo en este dispositivo, con su
// mensaje o su trabajo en el catálogo, o con un recibo en el relevo que no es el de
// quitarlo. Antes se quitaba igual: un «Enviar» que preparó y no llegó a confirmar
// dejaba la fila en el diario, el trabajador la enviaba a los pocos segundos y la
// persona, que había pulsado «Quitar», creía que no había salido. Ahora devuelve
// retenidoYaPedido, y la web vuelve a pedir las listas: el envío está en «Programados»,
// donde se puede cancelar. Lo que ya está cancelado sí se quita: no va a salir.
func (r *Repository) DescartarRetenido(parent context.Context, id string) error {
	return r.descartarRetenido(parent, id, false)
}

// descartarRetenido es DescartarRetenido. Con terminar, solo acaba un «Quitar» que ya
// registró la operación en el relevo con el control de este dispositivo y no llegó a
// cancelarla (terminarQuitados): no mira el catálogo, porque desde ese registro lo
// que otro dispositivo publique para enviarlo ya no puede salir (el relevo no le deja
// registrar su control), y lo que lo saca de ahí es justo esta cancelación.
func (r *Repository) descartarRetenido(parent context.Context, id string, terminar bool) error {
	ctx, done, err := r.start(parent)
	if err != nil {
		return err
	}
	defer done()
	var value RetainedOutbound
	var mime storage.StreamSourceRow
	enCatalogo := false
	err = r.runAdmitted(ctx, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		var err error
		if value, mime, err = r.retainedOutboundPairIn(ctx, s, id); err != nil {
			return err
		}
		enCatalogo = pedidasEnElCatalogo(s, []RetainedOutbound{value})[value.Operation]
		return nil
	})
	if err != nil {
		return err
	}
	if enCatalogo && !terminar {
		return retenidoYaPedido{}
	}
	defer r.sinPedir.olvidar(value.Operation)
	// Con el cerrojo de la fila de su operación: el mismo que coge PrepareOutbound.
	return r.cfg.Journal.Exclusive(ctx, r.outboundOwner(), outboundNamespace, value.Operation, func() error {
		if terminar {
			registro, _, err := r.registroQuitado(id)
			if err != nil || !registro.aMedias() {
				return err
			}
		}
		return r.quitarRetenido(ctx, value, mime)
	})
}

// terminarQuitados acaba los «Quitar» que se quedaron a medias: registrados en el
// relevo con el control de este dispositivo y sin cancelar, porque el Control no
// contestó. Así ya nadie lo podía enviar, pero otro dispositivo que lo tuviera
// preparado sin confirmar se quedaba con su envío atascado (el relevo no le deja
// registrar su control) hasta que este lo cancelase, y antes nadie lo volvía a
// intentar. Con la cancelación, ese otro lo da por cancelado y lo devuelve a
// Borradores (canceladoPorOtro). Se intenta en cada carga de la lista; un fallo se
// queda para la siguiente.
func (r *Repository) terminarQuitados(ctx context.Context, ids []string) {
	for _, id := range ids {
		if ctx.Err() != nil {
			return
		}
		_ = r.descartarRetenido(ctx, id, true)
	}
}

// Lo que este dispositivo sabe de una operación retenida (retenidoEnEsteDispositivo).
const (
	retenidoSinPedir = iota
	retenidoCancelado
	retenidoPedido
)

// retenidoEnEsteDispositivo mira la fila y el recibo de la operación en este
// dispositivo. Una que no se entiende cuenta como pedida: no se quita a ciegas.
func (r *Repository) retenidoEnEsteDispositivo(op string) (int, error) {
	var work outboundIntent
	found, err := r.cfg.Journal.Read(r.outboundOwner(), outboundNamespace, op, &work)
	clear(work.Envelope)
	switch {
	case found && err == nil && work.Receipt != nil && work.Receipt.Canceled:
		return retenidoCancelado, nil
	case found:
		return retenidoPedido, nil
	case err != nil:
		return 0, err
	}
	var status api.MailOutgoingStatus
	found, err = r.cfg.Journal.Read(r.outboundOwner(), outboundReceipts, op, &status)
	switch {
	case found && err == nil && status.Receipt.Canceled:
		return retenidoCancelado, nil
	case found:
		return retenidoPedido, nil
	}
	return retenidoSinPedir, err
}

// quitarRetenido, con el cerrojo de la fila de su operación cogido.
func (r *Repository) quitarRetenido(ctx context.Context, value RetainedOutbound, mime storage.StreamSourceRow) error {
	id, op := value.Source.ID, value.Operation
	registro, hecho, err := r.quitadoEnEsteDispositivo(id, op)
	if hecho || err != nil {
		return err
	}
	// El sobre de la operación, como lo registraría quien la enviara. El consentimiento
	// es requisito del formato (model.Submission.Validate), no un permiso: el relevo no
	// entrega nada sin el MIME y un control que solo tiene este dispositivo, y se
	// cancela a continuación.
	input := model.Submission{Operation: op, Epoch: r.cfg.MigrationState.Epoch, From: value.From, Recipients: value.Recipients, Consent: model.SMTPConsent}
	fingerprint, err := input.FingerprintSHA256(mime.SHA256)
	if err != nil {
		// Con un sobre que no vale nadie lo puede enviar, ni el relevo apuntarlo.
		return r.apuntarQuitado(id, registroQuitado{SoloAqui: true})
	}
	if r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil {
		return ErrNotReady
	}
	if err := r.cfg.AuthorizeSubmission(ctx); err != nil {
		return err
	}
	if registro, err = r.noncesParaQuitar(id, registro); err != nil {
		return err
	}
	work := outboundIntent{Attempt: api.MailOutgoingAttempt{Scope: r.cfg.Scope, Epoch: r.cfg.MigrationState.Epoch, Operation: op}, Fingerprint: fingerprint}
	primero, err := outboundControl(&work, 1, registro.Nonce, value.ReleaseAt, false)
	if err != nil {
		return err
	}
	cancelar, err := outboundControl(&work, 2, registro.NonceCancelar, value.ReleaseAt, true)
	if err != nil {
		return err
	}
	input.Generation, input.Control = 1, primero
	switch paso, err := r.registrarParaQuitar(ctx, input, fingerprint, cancelar); {
	case err != nil:
		return err
	case paso == quitarCanceladoAqui:
		registro.Registrado, registro.Cancelado = true, true
		return r.apuntarQuitado(id, registro)
	case paso == quitarCanceladoPorOtro:
		return r.apuntarQuitado(id, registroQuitado{Cancelado: true})
	case paso == quitarYaPedido:
		return retenidoYaPedido{}
	case paso == quitarSoloAqui:
		return r.apuntarQuitado(id, registroQuitado{SoloAqui: true})
	}
	// Desde aquí ya nadie lo puede enviar: solo este dispositivo tiene el control, y
	// Submit lo pide.
	registro.Registrado = true
	if err := r.apuntarQuitado(id, registro); err != nil {
		return err
	}
	change := model.SubmissionControlChange{Epoch: r.cfg.MigrationState.Epoch, Operation: op, Fingerprint: fingerprint, Generation: 1, Control: primero, NextControl: cancelar, Cancel: true}
	cancelado, err := llamarRelevo(ctx, func(ctx context.Context) (model.SubmissionReceipt, error) {
		return r.cfg.Submission.Control(ctx, change)
	})
	if err == nil && cancelado.Canceled {
		registro.Cancelado = true
		return r.apuntarQuitado(id, registro)
	}
	// Sin la cancelación queda registrado y listo ('ready') en el relevo, que no se
	// entrega sin el MIME y el control, y no frena nada en services/mail. Ya está
	// quitado: otro dispositivo ve su recibo y no lo ofrece. La cancelación la termina
	// la próxima carga de la lista (terminarQuitados).
	return nil
}

// quitadoEnEsteDispositivo mira lo que este dispositivo ya sabe de la operación: hecho
// si no hay que preguntar al relevo (ya está quitado, cancelado o pedido, y lo que
// toque ya se ha devuelto o apuntado). Si no, el registro que haya, con sus nonces.
func (r *Repository) quitadoEnEsteDispositivo(id, op string) (registroQuitado, bool, error) {
	switch estado, err := r.retenidoEnEsteDispositivo(op); {
	case err != nil:
		return registroQuitado{}, true, err
	case estado == retenidoCancelado:
		return registroQuitado{}, true, r.apuntarQuitado(id, registroQuitado{Cancelado: true})
	case estado == retenidoPedido:
		return registroQuitado{}, true, retenidoYaPedido{}
	}
	registro, _, err := r.registroQuitado(id)
	if err != nil {
		return registro, true, err
	}
	return registro, registro.Version == 2 && (registro.Cancelado || registro.SoloAqui), nil
}

// noncesParaQuitar deja apuntados los nonces de los dos compromisos ANTES de llamar al
// relevo: un reintento tras perder la respuesta repite exactamente la misma petición.
func (r *Repository) noncesParaQuitar(id string, registro registroQuitado) (registroQuitado, error) {
	if len(registro.Nonce) == 32 && len(registro.NonceCancelar) == 32 {
		return registro, nil
	}
	registro = registroQuitado{Nonce: make([]byte, 32), NonceCancelar: make([]byte, 32)}
	if _, err := rand.Read(registro.Nonce); err != nil {
		return registro, err
	}
	if _, err := rand.Read(registro.NonceCancelar); err != nil {
		return registro, err
	}
	return registro, r.apuntarQuitado(id, registro)
}

// Lo que dice el relevo al ir a quitar un envío retenido (registrarParaQuitar).
const (
	// quitarRegistrado: lo tiene con el control de este dispositivo (generación 1),
	// recién registrado o de un intento anterior: falta cancelarlo.
	quitarRegistrado = iota
	// quitarCanceladoAqui: ya lo canceló este dispositivo (una respuesta perdida).
	quitarCanceladoAqui
	// quitarCanceladoPorOtro: lo canceló otro, o lo quitó otro dispositivo.
	quitarCanceladoPorOtro
	// quitarYaPedido: lo pidió otro (otro catálogo, otro dispositivo, a la vez).
	quitarYaPedido
	// quitarSoloAqui: el relevo no deja registrarlo; nadie lo puede enviar.
	quitarSoloAqui
)

// registrarParaQuitar pregunta al relevo por la operación y, si no la conoce, la
// registra con el control `input.Control` de este dispositivo.
func (r *Repository) registrarParaQuitar(ctx context.Context, input model.Submission, fingerprint, cancelar string) (int, error) {
	receipt, err := r.reciboDelRelevo(ctx, input.Operation)
	switch {
	case err == nil:
		nuestro := receipt.Fingerprint == fingerprint
		switch {
		case receipt.Canceled && nuestro && receipt.Generation == 2 && receipt.Control == cancelar:
			return quitarCanceladoAqui, nil
		case receipt.Canceled:
			return quitarCanceladoPorOtro, nil
		case !nuestro || receipt.Generation != 1 || receipt.Control != input.Control:
			return quitarYaPedido, nil
		}
		return quitarRegistrado, nil
	case clasificarRelevo(err) != relevoNoEncontrado:
		return 0, err
	}
	registrado, err := llamarRelevo(ctx, func(ctx context.Context) (model.SubmissionReceipt, error) {
		return r.cfg.Submission.Register(ctx, model.SubmissionRegistration{Input: input, Fingerprint: fingerprint})
	})
	switch {
	case registroImposible(err):
		return quitarSoloAqui, nil
	case err != nil && clasificarRelevo(err) == relevoControlMovido:
		return quitarYaPedido, nil // otro lo registró a la vez
	case err != nil:
		return 0, err
	case registrado.Fingerprint != fingerprint || registrado.Generation != 1 || registrado.Control != input.Control:
		return quitarYaPedido, nil
	}
	return quitarRegistrado, nil
}

// retainedOutboundPair es un envío retenido y la fila de su MIME, en una pasada.
func (r *Repository) retainedOutboundPair(parent context.Context, id string) (RetainedOutbound, storage.StreamSourceRow, error) {
	var value RetainedOutbound
	var pair storage.StreamSourceRow
	err := r.run(parent, true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		var err error
		value, pair, err = r.retainedOutboundPairIn(ctx, s, id)
		return err
	})
	return value, pair, err
}

// retainedOutboundPairIn es retainedOutboundPair dentro de r.run, con el catálogo s.
func (r *Repository) retainedOutboundPairIn(ctx context.Context, s storage.AtomicCatalogSnapshot, id string) (RetainedOutbound, storage.StreamSourceRow, error) {
	var pair storage.StreamSourceRow
	var item *ImportedSource
	receipt, ok, err := r.retainedReceiptV2(ctx, s)
	if err != nil {
		return RetainedOutbound{}, pair, err
	}
	if ok {
		for i := range receipt.Sources {
			source := receipt.Sources[i].Source
			if source.ID != id {
				continue
			}
			switch source.Kind {
			case "outbound":
				item = &receipt.Sources[i]
			case "mime_outbound":
				pair = source
			}
		}
	}
	if item == nil || pair.Kind == "" {
		return RetainedOutbound{}, pair, ErrNotFound
	}
	value, err := r.retainedOutboundOf(ctx, s, *item)
	return value, pair, err
}

// retenidoYaPedido es ErrSubmissionStarted con un motivo fijo (paquete fallo): la web
// no recibe el error, solo `crypto_rejected` y el motivo, y sin él no distinguía «ya
// está programado o ya salió» de «no se pudo enviar». Registrarlo con fallo.Conocido
// tocaría a quien sirve el módulo, y lo diría también de los envíos normales, que no
// tienen nada que ver. El centinela sigue en la cadena: errors.Is lo encuentra. Lo
// devuelven «Enviar» y «Quitar» de lo retenido.
type retenidoYaPedido struct{}

func (retenidoYaPedido) Error() string         { return model.ErrSubmissionStarted.Error() }
func (retenidoYaPedido) Unwrap() error         { return model.ErrSubmissionStarted }
func (retenidoYaPedido) MotivoFallo() []string { return []string{"envio_empezado"} }

// retenidoQuitado es lo mismo con otro motivo: el relevo lo tiene CANCELADO, porque
// otro dispositivo lo quitó (DescartarRetenido) o lo canceló. Con «envio_empezado» la
// web decía «Ya se pidió enviarlo», y quien lo quería enviar desde aquí lo daba por
// enviado: no salió, ni saldrá. Lo devuelve «Enviar».
type retenidoQuitado struct{}

func (retenidoQuitado) Error() string         { return model.ErrSubmissionStarted.Error() }
func (retenidoQuitado) Unwrap() error         { return model.ErrSubmissionStarted }
func (retenidoQuitado) MotivoFallo() []string { return []string{"envio_quitado"} }

// retainedNotStarted: sin fila propia de su operación, antes de preparar se pregunta
// al relevo. La operación es la misma en todos los dispositivos
// (retainedOutboundOperation), y otro pudo enviarlo ya: su fila está en SU diario, no
// en este. Un 404 es que nadie lo ha pedido, y se prepara. Un recibo cancelado, que
// otro dispositivo lo quitó o lo canceló (retenidoQuitado: «no saldrá»); cualquier
// otro, que ya se pidió (retenidoYaPedido, «ya está programado o ya salió»): en los dos
// casos no se prepara otra vez. Sin red o sin sesión, el error tal cual: no se sabe, y
// no se envía a ciegas.
//
// Con fila propia sigue como antes: PrepareOutbound repite la misma preparación, y la
// web puede confirmar lo que se cortó entre preparar y confirmar.
func (r *Repository) retainedNotStarted(ctx context.Context, operation string) error {
	var raw json.RawMessage
	found, err := r.cfg.Journal.Read(r.outboundOwner(), outboundNamespace, operation, &raw)
	clear(raw)
	if err != nil || found {
		return err
	}
	found, err = r.cfg.Journal.Read(r.outboundOwner(), outboundReceipts, operation, &raw)
	clear(raw)
	if err != nil {
		return err
	}
	if found {
		return retenidoYaPedido{}
	}
	if r.cfg.Submission == nil || r.cfg.AuthorizeSubmission == nil {
		return ErrNotReady
	}
	if err := r.cfg.AuthorizeSubmission(ctx); err != nil {
		return err
	}
	receipt, err := r.reciboDelRelevo(ctx, operation)
	switch {
	case err == nil && receipt.Canceled:
		return retenidoQuitado{}
	case err == nil:
		return retenidoYaPedido{}
	case clasificarRelevo(err) == relevoNoEncontrado:
		return nil
	default:
		return err
	}
}

// PrepareRetainedOutbound is an explicit new consent action. It preserves the
// original RFC822 bytes and release instant; its stable operation prevents a
// second logical delivery after reload or adoption by a different device.
func (r *Repository) PrepareRetainedOutbound(ctx context.Context, id, consent string) (api.MailOutgoingAttempt, error) {
	var attempt api.MailOutgoingAttempt
	if consent != model.SMTPConsent {
		return attempt, model.ErrSubmission
	}
	value, mime, err := r.retainedOutboundPair(ctx, id)
	if err != nil {
		return attempt, err
	}
	if !value.Eligible {
		return attempt, model.ErrSubmissionStarted
	}
	if mime.Size > r.messageLimit() {
		return attempt, api.ErrMailTooLarge
	}
	// Lo que se haga desde aquí cambia lo que sabe el relevo: el 404 que se recordaba
	// ya no vale.
	defer r.sinPedir.olvidar(value.Operation)
	if err := r.retainedNotStarted(ctx, value.Operation); err != nil {
		return attempt, err
	}
	reader, err := r.OpenRetainedSource(ctx, mime)
	if err != nil {
		return attempt, err
	}
	raw, err := io.ReadAll(reader)
	closeErr := reader.Close()
	defer clear(raw)
	if err != nil {
		return attempt, err
	}
	if closeErr != nil {
		return attempt, closeErr
	}
	return r.PrepareOutbound(ctx, api.MailOutgoing{Operation: value.Operation, From: value.From, Recipients: value.Recipients, MIME: raw, Consent: consent, ReleaseAt: value.ReleaseAt})
}
