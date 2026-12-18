// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// cierreApuntado es una escritura que el worker le pidió a la cola: de qué fila,
// si ponía a cero sus recogidas y si le llegó con plazo por delante.
type cierreApuntado struct {
	id        uuid.UUID
	reiniciar bool
	vivo      bool
	// motivo es lo que quedaría en last_error (MarkDeferred, Rebotar).
	motivo string
	// causa es por qué rebota (Rebotar): la clave de bounce_pending.
	causa string
}

// colaQueRecuerda hace de la base: devuelve lo que se le diga como recogido por el
// barrido y apunta lo que el worker escribe.
type colaQueRecuerda struct {
	mu           sync.Mutex
	recogidas    []domain.OutboundMessage
	diferidas    []cierreApuntado
	rebotadas    []cierreApuntado
	fallarRebote bool
	reservas     int
	sueltas      []cierreApuntado
	// hermanas son las filas del mismo mensaje que la reserva del aviso de retraso
	// se lleva consigo.
	hermanas []domain.OutboundMessage
	// rebote es lo que contesta Rebotar: por defecto, que avise ella sola, que es
	// lo que contesta la base cuando la fila no tiene hermanas.
	rebote store.ReboteAgrupado
	// cerradasPorOtra son las filas que RebotarReclamada encuentra ya cerradas: una
	// hermana se las llevó en su aviso.
	cerradasPorOtra map[uuid.UUID]bool
	// partes son los rechazos parciales que se le piden a RebotarParte, y parte lo
	// que contesta: por defecto, que avise ella sola.
	partes      []parteApuntada
	parte       store.ReboteAgrupado
	fallarParte bool
	// enviadas son las filas que se han marcado como entregadas (MarkSent).
	enviadas []uuid.UUID
	// hermanasCerradas son los cierres que se le piden a CerrarHermanasAvisadas, el
	// de las hermanas de un rechazo parcial una vez escrito su aviso.
	hermanasCerradas []hermanasApuntadas
}

// hermanasApuntadas es un cierre de hermanas que se le pidió a CerrarHermanasAvisadas.
type hermanasApuntadas struct {
	tenant string
	ids    []uuid.UUID
	causa  string
}

// CerrarHermanasAvisadas apunta el cierre de las hermanas avisadas.
func (c *colaQueRecuerda) CerrarHermanasAvisadas(ctx context.Context, tenant string, ids []uuid.UUID, causa string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hermanasCerradas = append(c.hermanasCerradas, hermanasApuntadas{tenant: tenant, ids: ids, causa: causa})
	return ctx.Err()
}

// parteApuntada es un rechazo parcial que se le pidió a RebotarParte.
type parteApuntada struct {
	id         uuid.UUID
	rechazados []string
	motivo     string
	causa      string
}

// RebotarParte apunta el rechazo parcial y contesta c.parte.
func (c *colaQueRecuerda) RebotarParte(ctx context.Context, it domain.OutboundMessage, rechazados []string, motivo, causa string, _ time.Duration) (store.ReboteAgrupado, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.partes = append(c.partes, parteApuntada{id: it.ID, rechazados: rechazados, motivo: motivo, causa: causa})
	if c.fallarParte {
		return store.ReboteAgrupado{}, errors.New("base caída")
	}
	return c.parte, ctx.Err()
}

func (c *colaQueRecuerda) RecuperarEnviosColgados(context.Context, time.Duration) ([]domain.OutboundMessage, error) {
	return c.recogidas, nil
}

func (c *colaQueRecuerda) MarkSent(_ context.Context, id uuid.UUID) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enviadas = append(c.enviadas, id)
	return nil
}

func (c *colaQueRecuerda) MarkDeferred(ctx context.Context, id uuid.UUID, _ []string, motivo string, _ time.Time, reiniciar bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.diferidas = append(c.diferidas, cierreApuntado{id: id, reiniciar: reiniciar, vivo: ctx.Err() == nil, motivo: motivo})
	return ctx.Err()
}

func (c *colaQueRecuerda) MarkBounced(ctx context.Context, id uuid.UUID, _ []string, _ string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rebotadas = append(c.rebotadas, cierreApuntado{id: id, vivo: ctx.Err() == nil})
	if c.fallarRebote {
		return errors.New("base caída")
	}
	return ctx.Err()
}

// RebotarReclamada apunta el rebote como MarkBounced, con su motivo, y lo cierra
// salvo que esté en c.cerradasPorOtra.
func (c *colaQueRecuerda) RebotarReclamada(ctx context.Context, _ string, id uuid.UUID, motivo string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rebotadas = append(c.rebotadas, cierreApuntado{id: id, vivo: ctx.Err() == nil, motivo: motivo})
	if c.fallarRebote {
		return false, errors.New("base caída")
	}
	return !c.cerradasPorOtra[id], ctx.Err()
}

// Rebotar apunta el rebote como MarkBounced, con su motivo y su causa, y contesta
// c.rebote.
func (c *colaQueRecuerda) Rebotar(ctx context.Context, it domain.OutboundMessage, _ []string, motivo, causa string, _ time.Duration) (store.ReboteAgrupado, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.rebotadas = append(c.rebotadas, cierreApuntado{id: it.ID, vivo: ctx.Err() == nil, motivo: motivo, causa: causa})
	if c.fallarRebote {
		return store.ReboteAgrupado{}, errors.New("base caída")
	}
	return c.rebote, ctx.Err()
}

// ReservarAvisoDeRetraso reserva la fila y, como hermanas, las que se le hayan dado
// en c.hermanas.
func (c *colaQueRecuerda) ReservarAvisoDeRetraso(_ context.Context, it domain.OutboundMessage) (store.ReservaDeRetraso, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reservas++
	r := store.ReservaDeRetraso{Marca: time.Now(), Filas: []uuid.UUID{it.ID}, Hermanas: c.hermanas}
	for _, h := range c.hermanas {
		r.Filas = append(r.Filas, h.ID)
	}
	return r, true, nil
}

func (c *colaQueRecuerda) SoltarAvisoDeRetraso(ctx context.Context, _ string, filas []uuid.UUID, _ time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, id := range filas {
		c.sueltas = append(c.sueltas, cierreApuntado{id: id, vivo: ctx.Err() == nil})
	}
	return ctx.Err()
}

// emisorQueContesta contesta a todo lo mismo.
type emisorQueContesta struct {
	permanente bool
	err        error
}

func (e emisorQueContesta) Send(context.Context, string, []string, io.Reader) (bool, error) {
	return e.permanente, e.err
}

var aplazamiento451 = &gosmtp.SMTPError{Code: 451, EnhancedCode: gosmtp.EnhancedCode{4, 7, 0}, Message: "greylisted"}

// workerConCola es un worker sobre colaQueRecuerda que apunta los avisos en vez de
// dejarlos en ninguna Entrada.
func workerConCola(cola *colaQueRecuerda, emisor Sender, cfg QueueConfig) (*QueueWorker, *[]aviso) {
	q := NewQueueWorker(nil, almacenConElEml{}, emisor, slog.New(slog.DiscardHandler), cfg)
	q.cola = cola
	var mu sync.Mutex
	avisos := []aviso{}
	q.avisar = func(_ context.Context, _ domain.OutboundMessage, a aviso) error {
		mu.Lock()
		defer mu.Unlock()
		avisos = append(avisos, a)
		return nil
	}
	return q, &avisos
}

// filaDeAna es una fila de salida de Ana, encolada hace `hace`.
func filaDeAna(hace time.Duration, recogidas int) domain.OutboundMessage {
	return domain.OutboundMessage{
		ID: uuid.New(), Tenant: "acme", MessageID: uuid.New(), From: "ana@acme.sytue.eu",
		Recipients: []string{"bea@example.test"}, BlobKey: "messages/x.eml",
		CreatedAt: time.Now().Add(-hace), Recoveries: recogidas,
	}
}

// Cada fila que recoge el barrido se cierra con su propio plazo. El aviso de una
// que rebota sube un objeto a S3, y con S3 colgado se comía el plazo de las de
// detrás: su cierre fallaba, se quedaban en 'sending' y, desde D24, volvían a
// contar como recogidas en el barrido siguiente aunque su mensaje no tuviera nada
// que ver. A la tercera, un mensaje inocente rebotaba como envenenado.
//
// VISTO EN ROJO (2026-12-07), con un solo plazo de cierre para todo el barrido a
// mano: la fila de detrás de la que se comió el plazo se cierra sin plazo por
// delante: [{… reiniciar:false vivo:false}].
func TestElBarridoCierraCadaFilaConSuPlazo(t *testing.T) {
	envenenada, detras := filaDeAna(time.Hour, 3), filaDeAna(time.Hour, 1)
	cola := &colaQueRecuerda{recogidas: []domain.OutboundMessage{envenenada, detras}}
	q, _ := workerConCola(cola, nil, QueueConfig{MaxRecoveries: 3})
	q.plazoDeCierre = 50 * time.Millisecond
	// S3 colgado: el aviso no vuelve hasta que se le acaba el plazo.
	q.avisar = func(ctx context.Context, _ domain.OutboundMessage, _ aviso) error {
		<-ctx.Done()
		return ctx.Err()
	}

	q.recuperarColgadas(context.Background())

	if len(cola.rebotadas) != 1 || cola.rebotadas[0].id != envenenada.ID {
		t.Fatalf("rebotadas: %+v; quiero solo la envenenada", cola.rebotadas)
	}
	if len(cola.diferidas) != 1 || cola.diferidas[0].id != detras.ID || !cola.diferidas[0].vivo {
		t.Fatalf("la fila de detrás de la que se comió el plazo se cierra sin plazo por delante: %+v", cola.diferidas)
	}
}

// Las recogidas de una fila vuelven a cero cuando un intento acaba con normalidad,
// aunque sea aplazado: el mensaje no tumba el proceso, y lo que la dejó a medias
// fue otra cosa (una réplica que murió, una base caída). El barrido, en cambio, no
// las toca: si las pusiera a cero, ninguna llegaría nunca al tope de D24.
//
// VISTO EN ROJO (2026-12-07), pasando a mano f.recogida en vez de !f.recogida a
// MarkDeferred: un intento aplazado con normalidad deja las recogidas como
// estaban ({reiniciar:false}). Y pasando siempre true: el barrido pone a cero las
// recogidas ({reiniciar:true}).
func TestUnIntentoNormalPoneACeroLasRecogidasYElBarridoNo(t *testing.T) {
	cola := &colaQueRecuerda{}
	q, _ := workerConCola(cola, emisorQueContesta{err: aplazamiento451}, QueueConfig{MaxRecoveries: 3})
	q.deliver(context.Background(), filaDeAna(time.Hour, 2))
	if len(cola.diferidas) != 1 || !cola.diferidas[0].reiniciar {
		t.Fatalf("un intento aplazado con normalidad deja las recogidas como estaban: %+v", cola.diferidas)
	}

	cola = &colaQueRecuerda{recogidas: []domain.OutboundMessage{filaDeAna(time.Hour, 2)}}
	q, _ = workerConCola(cola, nil, QueueConfig{MaxRecoveries: 3})
	q.recuperarColgadas(context.Background())
	if len(cola.diferidas) != 1 || cola.diferidas[0].reiniciar {
		t.Fatalf("el barrido pone a cero las recogidas: %+v", cola.diferidas)
	}
}

// El barrido no avisa del retraso: lo hace el siguiente intento. Así el barrido
// no depende de S3 más que para los rebotes, y cierra pronto todo lo que recoge,
// que sigue en 'sending' hasta que lo cierra.
//
// VISTO EN ROJO (2026-12-07), quitando a mano la guarda de f.recogida en diferir:
// el barrido avisa del retraso (1 reservas, 1 avisos).
func TestElBarridoNoAvisaDelRetraso(t *testing.T) {
	cola := &colaQueRecuerda{recogidas: []domain.OutboundMessage{filaDeAna(5*time.Hour, 1)}}
	q, avisos := workerConCola(cola, nil, QueueConfig{DelayNoticeAfter: 4 * time.Hour})
	q.recuperarColgadas(context.Background())
	if cola.reservas != 0 || len(*avisos) != 0 {
		t.Fatalf("el barrido avisa del retraso (%d reservas, %d avisos)", cola.reservas, len(*avisos))
	}
	// El intento siguiente, sí.
	q.sender = emisorQueContesta{err: aplazamiento451}
	q.deliver(context.Background(), filaDeAna(5*time.Hour, 0))
	if cola.reservas != 1 || len(*avisos) != 1 || (*avisos)[0].causa != avisoRetraso {
		t.Fatalf("un intento aplazado a las 5 h no avisa del retraso (%d reservas, %+v)", cola.reservas, *avisos)
	}
}

// Si no se ha podido apuntar el rebote, no se avisa: la fila sigue en 'sending',
// el barrido la recoge y la cierra entonces con su aviso. Avisando igual, un
// rebote salía dos veces; y una fila envenenada cuyo cierre fallara siempre daba
// un aviso cada media hora, sin fin.
//
// VISTO EN ROJO (2026-12-07), quitando a mano el return tras el fallo de
// MarkBounced en bounce: la envenenada cuyo rebote no se apunta avisa igual (1
// rebotadas, 1 avisos).
func TestUnReboteQueNoSeApuntaNoSeAvisa(t *testing.T) {
	cola := &colaQueRecuerda{recogidas: []domain.OutboundMessage{filaDeAna(time.Hour, 3)}, fallarRebote: true}
	q, avisos := workerConCola(cola, nil, QueueConfig{MaxRecoveries: 3})
	q.recuperarColgadas(context.Background())
	if len(cola.rebotadas) != 1 || len(*avisos) != 0 {
		t.Fatalf("la envenenada cuyo rebote no se apunta avisa igual (%d rebotadas, %d avisos)", len(cola.rebotadas), len(*avisos))
	}

	q.sender = emisorQueContesta{permanente: true, err: rechazo550}
	q.deliver(context.Background(), filaDeAna(time.Minute, 0))
	if len(*avisos) != 0 {
		t.Fatalf("el rechazo permanente cuyo rebote no se apunta avisa igual (%d avisos)", len(*avisos))
	}

	// Apuntado, sí.
	cola.fallarRebote = false
	q.deliver(context.Background(), filaDeAna(time.Minute, 0))
	if len(*avisos) != 1 || (*avisos)[0].causa != avisoRechazo {
		t.Fatalf("un rechazo apuntado no avisa: %+v", *avisos)
	}
}

// Un aviso de retraso que no sale suelta su reserva para que lo intente el
// siguiente aplazamiento. Si fue el aviso lo que se comió el plazo del cierre (S3
// colgado), soltarla con ese mismo plazo fallaba, la reserva se quedaba puesta y
// el aviso de retraso no salía nunca.
//
// VISTO EN ROJO (2026-12-07), soltando a mano con el contexto del cierre: la
// reserva del aviso que no salió se suelta sin plazo por delante: [{… vivo:false}].
func TestUnAvisoDeRetrasoQueNoSaleSueltaSuReserva(t *testing.T) {
	cola := &colaQueRecuerda{}
	q, _ := workerConCola(cola, emisorQueContesta{err: aplazamiento451}, QueueConfig{DelayNoticeAfter: 4 * time.Hour})
	q.plazoDeCierre = 50 * time.Millisecond
	q.avisar = func(ctx context.Context, _ domain.OutboundMessage, _ aviso) error {
		<-ctx.Done()
		return ctx.Err()
	}
	q.deliver(context.Background(), filaDeAna(5*time.Hour, 0))
	if cola.reservas != 1 || len(cola.sueltas) != 1 || !cola.sueltas[0].vivo {
		t.Fatalf("la reserva del aviso que no salió se suelta sin plazo por delante (%d reservas): %+v", cola.reservas, cola.sueltas)
	}
}
