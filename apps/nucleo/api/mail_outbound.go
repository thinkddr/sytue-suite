// SPDX-License-Identifier: Apache-2.0
package api

import (
	"context"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

type MailOutgoing struct {
	Operation, DraftID, From string
	Recipients               []string
	MIME                     []byte
	Consent                  string
	ReleaseAt                time.Time
}

type MailOutgoingAttempt struct {
	Scope     storage.Scope `json:"scope"`
	Epoch     string        `json:"epoch"`
	Operation string        `json:"operation"`
}

// MailEnvioSaltado es un envío que no sale desde aquí porque no vale en este
// repositorio (de otra época o de otro ámbito, o algo que no se entiende), y que el
// trabajador salta sin enviarlo. Lleva lo que se pudo leer de él, con la forma de
// un programado para que la persona lo reconozca; puede no haber más que el id.
//
// Descartable: es una fila del diario de este dispositivo. Cuenta como trabajo
// pendiente al cerrar sesión, y la persona puede retirarla sola
// (mail.Repository.DescartarEnvioSaltado) en vez de «Descartar y cerrar», que tira
// también lo que sí vale. Si no, es un trabajo compartido del catálogo que no vale
// aquí: no hay nada suyo en este dispositivo que retirar.
//
// Motivo dice qué le pasó (ADR 0087, caso 5: lo que Matrix, o una bóveda vaciada,
// dejó programado se cancela al traspasar):
//   - "" (MotivoSaltadoNoVale): no vale aquí, y no sale desde aquí;
//   - MotivoSaltadoTraspaso: se canceló en el relevo al pasar el correo a la bóveda
//     o al vaciarla, o no se podrá enviar nunca. No salió;
//   - MotivoSaltadoDudoso: ya estaba saliendo, o el relevo no dio una respuesta que
//     lo descarte. Puede que haya salido;
//   - MotivoSaltadoCancelando: es de otro catálogo y aún no se ha podido cancelar
//     (el relevo no contesta). No sale desde aquí, y se cancela en cuanto se pueda;
//   - MotivoSaltadoSalio: era de otro catálogo y, antes de poder cancelarlo, salió
//     (el relevo lo aceptó para todos). La bóveda no lee lo enviado de ese catálogo,
//     así que en su «Enviados» no está: sin este registro desaparecía de la lista
//     que había dicho «se está cancelando», y quien lo diera por no enviado lo
//     escribiría otra vez.
type MailEnvioSaltado struct {
	MailScheduled
	Descartable bool   `json:"descartable"`
	Motivo      string `json:"motivo,omitempty"`
}

// Los motivos de MailEnvioSaltado.
const (
	MotivoSaltadoNoVale     = ""
	MotivoSaltadoTraspaso   = "traspaso"
	MotivoSaltadoDudoso     = "dudoso"
	MotivoSaltadoCancelando = "cancelando"
	MotivoSaltadoSalio      = "salio"
)

type MailOutgoingStatus struct {
	Attempt   MailOutgoingAttempt
	Receipt   model.SubmissionReceipt
	ReleaseAt time.Time
	Queued    bool
}

// MailOutboundMessageID es el id del mensaje de un envío de la bóveda: el que se ve en
// «Programados» mientras espera su hora y el que vuelve a Borradores, entero, si se
// cancela. Es parte del contrato, y no solo del núcleo (`mail.OutboundMessageID`), porque
// el redactor de Fyne reabre ESE borrador tras «Deshacer», como la web con el que le
// devuelve `scheduled.cancel`; con otro id, guardarlo dejaba dos borradores.
func MailOutboundMessageID(operation string) string { return "outgoing_" + operation }

type PrivateMailOutbound interface {
	PrepareOutbound(context.Context, MailOutgoing) (MailOutgoingAttempt, error)
	CommitOutbound(context.Context, MailOutgoingAttempt) (MailOutgoingStatus, error)
	CancelPrivateOutbound(context.Context, MailOutgoingAttempt) error
	PendingOutbound(context.Context) ([]MailOutgoingAttempt, error)
	Scheduled(context.Context) ([]MailScheduled, error)
	Reschedule(context.Context, string, time.Time) error
	CancelOutbound(context.Context, string) error
}

func (m *Mail) PrivateOutbound() (PrivateMailOutbound, bool) {
	if m == nil || m.data == nil {
		return nil, false
	}
	port, _ := m.data.(PrivateMailOutbound)
	return port, true
}
