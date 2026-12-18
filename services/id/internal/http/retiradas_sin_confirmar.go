// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package http

import (
	"cmp"
	"context"
	"log/slog"
	"sync"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// LAS RETIRADAS DE ROOMS QUE NINGUNA PURGA ESPERA, SI NO SE CONFIRMAN, SE DICEN (D1).
//
// Dos retiradas van al outbox sin que ninguna purga las espere, y el repartidor
// las reintenta sin límite:
//
//   - eliminar desde la plataforma una organización cuya retirada Rooms ya confirmó
//     al suspenderla deja la de cada persona (store.encolarRetiradaDeOrganizacion);
//   - la purga de una cuenta y `id matrix-delete-purged` dejan su «deleted», que es
//     lo que hace que Rooms borre lo que custodia de ella: su clave de
//     recuperación de Matrix y sus envoltorios (store.encolarBorradoMatrix).
//
// La regla de las revocaciones de la cuenta entera (avisarSiEsperaARooms: ERROR a
// la semana) no las veía, porque sale de la purga que espera, y si Rooms las
// rechazaba siempre —un 409 si el usuario de Synapse tiene rol de administrador—
// solo se sabía consultando el outbox.
//
// Ahora el barrido de las bajas (cmd/id, cada BarridoCuentasBorradas) pregunta
// también por ellas, con el mismo plazo (esperaLargaARooms), y deja un ERROR por
// organización y otro para todo el borrado de las cuentas purgadas. Una vez al día
// y no en cada pasada: son tantas filas como personas, y eran 144 pasadas al día.
// El ERROR entra en el registro de la consola de plataforma, que es donde se ven
// ya los de la purga.

// periodoAvisoRetiradas es cada cuánto se vuelve a decir lo mismo.
const periodoAvisoRetiradas = 24 * time.Hour

// avisosDeRetiradas frena el aviso de una misma organización (o el del borrado de
// las cuentas purgadas, con la clave vacía, que ningún slug es) a uno por
// periodoAvisoRetiradas. Con hubnotify.UnaVez, en memoria: con N réplicas salen
// como mucho N al día, y uno más tras cada reinicio, que también sirve para
// volver a verlo tras desplegar. Su valor cero sirve: el freno se crea con la
// primera. Las pruebas lo fijan antes, con una ventana corta.
type avisosDeRetiradas struct {
	crear sync.Once
	vez   *hubnotify.UnaVez
}

// primera dice si `clave` no se ha dicho en el periodo, y la anota.
func (a *avisosDeRetiradas) primera(clave string) bool {
	a.crear.Do(func() {
		if a.vez == nil {
			a.vez = hubnotify.NuevaUnaVez(periodoAvisoRetiradas)
		}
	})
	return a.vez.Primera(clave)
}

// AvisarRetiradasSinConfirmar deja en el registro cada retirada de Rooms que
// ninguna purga espera (store.RetiradasSinConfirmar) y que lleva más de
// esperaLargaARooms en el outbox sin confirmarse: cuántas personas, desde cuándo,
// cuántos intentos y lo último que contestó Rooms. Qué hacer está en
// docs/operations.md («Rooms o Synapse caídos»). No toca el outbox ni deja de
// reintentar: solo lo dice.
func (s *Server) AvisarRetiradasSinConfirmar(ctx context.Context) error {
	retiradas, err := s.store.RetiradasSinConfirmar(ctx, time.Now().Add(-esperaLargaARooms))
	if err != nil {
		return err
	}
	for _, r := range retiradas {
		if !s.retiradasAvisadas.primera(r.Organizacion) {
			continue
		}
		comun := []any{"esperando_desde", r.Desde, "intentos", r.Intentos, "last_error", r.UltimoError}
		switch {
		case r.Organizacion == "":
			// El «deleted» de las cuentas purgadas: mientras no se confirme, Rooms
			// conserva su clave de recuperación de Matrix y sus envoltorios.
			s.log.ErrorContext(ctx, "matrix: Rooms lleva más de una semana sin borrar lo que custodia de cuentas purgadas",
				append([]any{"cuentas", r.Personas, "user_id", r.LaMasAntigua}, comun...)...)
		case r.EstadoOrganizacion == string(domain.StatusDeleted):
			s.log.ErrorContext(ctx, "matrix: Rooms lleva más de una semana sin confirmar la retirada de una organización eliminada",
				append([]any{"organizacion", r.Organizacion, "personas", r.Personas}, comun...)...)
		default:
			// Eliminar se deshace reactivándola: la retirada sigue atascada, pero
			// ya no es de una organización eliminada, y lo que decide el acceso es
			// la orden posterior (la activación al reactivarla, o la retirada que
			// Rooms confirmó en el momento si después se suspendió). Se resuelve
			// sola cuando Rooms vuelva a aceptar las órdenes de esa persona. Por eso
			// WARN. Sin organización con ese slug es que se renombró después (`id
			// rename-org`) y no se sabe en qué estado quedó: en la duda, ERROR,
			// pero sin decir «eliminada».
			nivel := slog.LevelWarn
			if r.EstadoOrganizacion == "" {
				nivel = slog.LevelError
			}
			estado := cmp.Or(r.EstadoOrganizacion, "ninguna se llama así ahora")
			s.log.Log(ctx, nivel, "matrix: Rooms lleva más de una semana sin confirmar la retirada de una organización que no consta como eliminada",
				append([]any{"organizacion", r.Organizacion, "estado", estado, "personas", r.Personas}, comun...)...)
		}
	}
	return nil
}
