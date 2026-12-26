// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

const (
	// pasoDelTrabajador es cada cuánto mira el trabajador la cola de envíos.
	pasoDelTrabajador = 5 * time.Second
	// topeDeEspera es lo más que espera para volver a intentar un envío que no avanza.
	// No deja de intentarlo nunca: lo que puede salir sale, como mucho, con este retraso.
	topeDeEspera = 10 * time.Minute
	// topeAnteLaValla es lo más que espera lo que solo aguarda a otro: la fusión o la red.
	topeAnteLaValla = 30 * time.Second
)

// RunOutbound sends only previously consented, encrypted admitted operations.
// It never fabricates a new operation for an uncertain SMTP result.
func (r *Repository) RunOutbound(ctx context.Context, changed func(api.MailOutgoingStatus, error)) error {
	nextDiscovery := time.Time{}
	esperas := nuevasEsperas(time.Now)
	for {
		if !time.Now().Before(nextDiscovery) {
			err := r.DiscoverOutbound(ctx)
			if err != nil && isTerminalOutboundError(ctx, err) {
				return err
			}
			nextDiscovery = time.Now().Add(30 * time.Second)
		}
		if err := r.pasoDeEnvios(ctx, changed, esperas); err != nil {
			return err
		}
		timer := time.NewTimer(pasoDelTrabajador)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func isTerminalOutboundError(ctx context.Context, err error) bool {
	return errors.Is(err, offline.ErrWorkClosed) || errors.Is(err, offline.ErrWorkPaused) || ctx.Err() != nil
}

// esperasDeEnvio son las esperas del trabajador para los envíos que no avanzan. Antes
// los volvía a intentar todos en cada paso, cada 5 s y para siempre: uno que el
// relevo no aceptaba (un 5xx que no se va, un registro que no vale, un recibo que
// se queda sin decidir, un destino con un fallo temporal) preguntaba a la red doce
// veces por minuto mientras la app estuviera abierta, y en el caso del fallo temporal
// volvía a entregarlo por SMTP al MX de destino. Ahora cada uno espera el doble tras
// cada intento sin avance, de 10 s hasta topeDeEspera (topeAnteLaValla si solo espera a
// la fusión o a la red), y vuelve al paso normal en cuanto avanza. Nada se pierde ni se
// deja de intentar: el envío sigue en el diario y la espera vive solo en memoria, así
// que al volver a abrir la app empieza otra vez desde el principio.
type esperasDeEnvio struct {
	ahora    func() time.Time
	porEnvio map[string]esperaDeEnvio
}

type esperaDeEnvio struct {
	intentos  int
	siguiente time.Time
	// estados es el recibo que dejó el último intento sin error (visto si lo hubo): el
	// siguiente avanza si trae otro.
	estados []string
	visto   bool
}

func nuevasEsperas(ahora func() time.Time) *esperasDeEnvio {
	return &esperasDeEnvio{ahora: ahora, porEnvio: map[string]esperaDeEnvio{}}
}

// toca dice si ya se puede volver a intentar operation.
func (e *esperasDeEnvio) toca(operation string) bool {
	espera, ok := e.porEnvio[operation]
	return !ok || !e.ahora().Before(espera.siguiente)
}

// apuntar guarda cómo fue el intento de operation. Si acabó o espera su hora, se olvida
// su espera. Si el recibo cambió desde el intento anterior, algo se movió: vuelve al
// paso normal, recordando el recibo. Si no avanzó, la siguiente espera es el doble que
// la anterior, con tope.
//
// Un recibo que vuelve igual no avanza, aunque tenga destinos en «ready» o «sending»:
// tras un Submit sin error, «ready» es un fallo temporal del destino (el relevo lo deja
// así, deliverPrivateRecipient en services/mail) y «sending» lo está entregando otro, o
// se quedó colgado si el relevo cayó a medias. Antes los dos contaban como avance, y el
// fallo temporal, que es el reintento real más común, se volvía a entregar cada 5 s.
func (e *esperasDeEnvio) apuntar(operation string, status api.MailOutgoingStatus, err error) {
	espera := e.porEnvio[operation]
	if err == nil {
		receipt := status.Receipt
		if status.Queued || receipt.Accepted() || receipt.Canceled {
			delete(e.porEnvio, operation)
			return
		}
		cambio := espera.visto && !slices.Equal(espera.estados, receipt.States)
		espera.estados, espera.visto = slices.Clone(receipt.States), true
		if cambio {
			e.porEnvio[operation] = esperaDeEnvio{estados: espera.estados, visto: true}
			return
		}
	}
	espera.intentos++
	tope := topeDeEspera
	if err != nil && soloEsperaAOtros(err) {
		tope = topeAnteLaValla
	}
	espera.siguiente = e.ahora().Add(min(pasoDelTrabajador<<min(espera.intentos, 16), tope))
	e.porEnvio[operation] = espera
}

// soloEsperaAOtros: el intento falló por algo que no es del envío y se arregla solo,
// sin que nadie haga nada: la valla de una fusión (ErrFusionEnCurso, o el 503
// `private_storage_admission_closed` tal como lo contesta el relevo) o la red (el
// *url.Error de net/http, también en el navegador). Esperarlo hasta 10 min retrasaba
// otro tanto lo que la web ya había dicho que «saldrá cuando termine».
func soloEsperaAOtros(err error) bool {
	var respuesta *api.Error
	var red *url.Error
	return errors.Is(err, api.ErrFusionEnCurso) ||
		errors.As(err, &respuesta) && respuesta.Status == http.StatusServiceUnavailable && respuesta.Code() == "private_storage_admission_closed" ||
		errors.As(err, &red)
}

// olvidarSalvo quita las esperas de lo que ya no está pendiente, para que el mapa no
// crezca con envíos que acabaron o se cancelaron.
func (e *esperasDeEnvio) olvidarSalvo(pending []api.MailOutgoingAttempt) {
	vivos := make(map[string]bool, len(pending))
	for _, attempt := range pending {
		vivos[attempt.Operation] = true
	}
	for operation := range e.porEnvio {
		if !vivos[operation] {
			delete(e.porEnvio, operation)
		}
	}
}

// runOutboundStep es un paso del trabajador sin esperas: lo intenta todo.
func (r *Repository) runOutboundStep(ctx context.Context, changed func(api.MailOutgoingStatus, error)) error {
	return r.pasoDeEnvios(ctx, changed, nil)
}

func (r *Repository) pasoDeEnvios(ctx context.Context, changed func(api.MailOutgoingStatus, error), esperas *esperasDeEnvio) error {
	var pending []api.MailOutgoingAttempt
	count, err := r.cfg.Journal.CountOwner(r.outboundOwner(), outboundNamespace)
	if err == nil && count > 0 {
		pending, err = r.PendingOutbound(ctx)
	}
	if err != nil {
		if isTerminalOutboundError(ctx, err) {
			return err
		}
		return nil
	}
	if esperas != nil {
		esperas.olvidarSalvo(pending)
	}
	for _, attempt := range pending {
		if esperas != nil && !esperas.toca(attempt.Operation) {
			continue
		}
		status, err := r.CommitOutbound(ctx, attempt)
		if changed != nil {
			changed(status, err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if esperas != nil {
			esperas.apuntar(attempt.Operation, status, err)
		}
	}
	return nil
}
