// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"

	mailUI "git.sytue.eu/sytue/one/apps/fyne/apps/mail"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/calendar/invitacion"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// invitaciones es `mailUI.Invitaciones` en la suite, como la web (`lib/invitacion.ts` y
// `/api/invitacion`): la lee el dispositivo, del mensaje descifrado, y al contestar se la pasa
// a Calendar, que la guarda con la respuesta y avisa a quien organiza. Antes de contestar no
// sale nada.
type invitaciones struct {
	correo     mailUI.Servicio
	calendario *api.Calendars
}

func (x invitaciones) leer(ctx context.Context, id string) (invitacion.Invitacion, error) {
	r, err := x.correo.Raw(ctx, id)
	if err != nil {
		return invitacion.Invitacion{}, err
	}
	defer r.Close()
	limite := int64(eml.DefaultMessageByteLimit)
	if conLimite, ok := x.correo.(interface{ MessageByteLimit() int64 }); ok {
		limite = conLimite.MessageByteLimit()
	}
	m, err := eml.LeerConLimite(ctx, r, limite)
	if err != nil && len(m.Adjuntos) == 0 {
		return invitacion.Invitacion{}, err
	}
	// Como la web: solo un REQUEST con su UID y quien organiza. Una cancelación, una respuesta
	// o un .ics suelto son un adjunto más.
	inv, ok := invitacion.Leer(m)
	if !ok || inv.Metodo == "" || !inv.Contestable() || inv.UID == "" {
		return invitacion.Invitacion{}, invitacion.ErrSin
	}
	return inv, nil
}

// LeerInvitacion cumple mailUI.Invitaciones.
func (x invitaciones) LeerInvitacion(ctx context.Context, id string) (mailUI.ResumenInvitacion, bool, error) {
	inv, err := x.leer(ctx, id)
	if errors.Is(err, invitacion.ErrSin) {
		return mailUI.ResumenInvitacion{}, false, nil
	}
	if err != nil {
		return mailUI.ResumenInvitacion{}, false, err
	}
	return mailUI.ResumenInvitacion{
		Resumen: inv.Resumen, Lugar: inv.Lugar, Organizador: inv.Organizador, NombreOrganizador: inv.NombreOrganizador,
		Inicio: inv.Inicio, Fin: inv.Fin, TodoElDia: inv.TodoElDia, Contestable: true,
	}, true, nil
}

// ContestarInvitacion cumple mailUI.Invitaciones.
func (x invitaciones) ContestarInvitacion(ctx context.Context, id, respuesta string) (bool, error) {
	inv, err := x.leer(ctx, id)
	if err != nil {
		return false, err
	}
	r, err := x.calendario.ContestarICS(ctx, inv.ICS, respuesta)
	return r.ReplySent, err
}
