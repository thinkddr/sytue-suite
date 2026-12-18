// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/emersion/go-sasl"
	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/platform/pkg/hubnotify"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/blobs"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// Sender entrega un mensaje a un MTA remoto. Abstraído para test (el worker no
// abre sockets en pruebas). El MX se resuelve por DNS del dominio destino.
type Sender interface {
	// Send entrega el .eml a los destinatarios del dominio. Devuelve (permanente,
	// error): permanente=true es un 5xx (bounce), false un 4xx (defer). Si el
	// destino acepta a unos destinatarios y a otros no, el error es una
	// *EntregaParcial, que dice qué queda de cada uno.
	Send(ctx context.Context, mailFrom string, recipients []string, raw io.Reader) (permanent bool, err error)
}

// QueueWorker drena la cola de salida de PostgreSQL (sin Redis/Valkey) con
// reintentos y backoff exponencial. Reparte el trabajo entre N workers usando
// SELECT ... FOR UPDATE SKIP LOCKED. LISTEN/NOTIFY despierta antes; un poll de
// respaldo garantiza progreso si se pierde un NOTIFY.
type QueueWorker struct {
	store  *store.Store
	blobs  AlmacenDeLaCola
	sender Sender
	logger *slog.Logger
	// cola es la parte de store con la que se recogen y se cierran las filas; avisar,
	// notifySender. Las dos son campos para que las pruebas del cierre corran sin
	// PostgreSQL ni almacén de objetos.
	cola   colaDeSalida
	avisar func(context.Context, domain.OutboundMessage, aviso) error
	// plazoDeCierre es plazoCierre; las pruebas lo acortan.
	plazoDeCierre time.Duration

	workers         int
	maxAttempts     int
	plazoReintentos time.Duration
	baseBackoff     time.Duration
	pollInterval    time.Duration
	hubNotifier     *hubnotify.Client
	// hostname es el nombre del servidor en los avisos (Reporting-MTA).
	hostname string
	// avisoRetraso es a partir de cuánto, desde que se encoló, se avisa una vez a
	// quien escribió de que su mensaje sigue sin entregarse. Cero: nunca.
	avisoRetraso time.Duration
	// maxRecuperaciones es cuántas veces puede recoger el barrido una fila de
	// 'sending' antes de darla por envenenada y rebotarla. Cero: sin tope.
	maxRecuperaciones int
}

// PlazoDeReintentos es cuánto se reintenta una entrega aplazada (4xx) si nadie
// configura otra cosa: cinco días desde que se encoló. Es lo que hace un MTA de
// fuera y lo que pide el RFC 5321 §4.5.4.1 («at least 4-5 days»), y es lo que
// promete el aviso a quien tiene que pasar a la bóveda: «en unos días se
// devolverá a quien te escribió». Con un número fijo de intentos (8, con el
// backoff tope) eran ~1-1,5 h, y el correo interno a esa persona rebotaba mucho
// antes que el de fuera.
const PlazoDeReintentos = 5 * 24 * time.Hour

// QueueConfig configura el worker de cola.
type QueueConfig struct {
	Workers int
	// RetryWindow (QUEUE_RETRY_WINDOW) es hasta cuándo se reintenta una entrega
	// aplazada (4xx), contado desde que la fila se encoló. Cero: PlazoDeReintentos.
	RetryWindow time.Duration
	// MaxAttempts (QUEUE_MAX_ATTEMPTS) es un tope de intentos además del plazo:
	// rebota lo que llegue antes. Cero: sin tope, solo el plazo.
	MaxAttempts  int
	BaseBackoff  time.Duration
	PollInterval time.Duration
	// HubNotifier manda la señal de cambios del widget de Mail cuando el aviso de no
	// entrega entra en la Entrada de quien envió. Nil: sin señal.
	HubNotifier *hubnotify.Client
	// Hostname (MAIL_HOSTNAME) es el servidor que firma los avisos de entrega
	// (Reporting-MTA). Vacío: el dominio de quien envió.
	Hostname string
	// DelayNoticeAfter (QUEUE_DELAY_NOTICE_AFTER) es cuánto tiene que llevar un
	// mensaje sin entregarse, desde que se encoló, para avisar a quien lo escribió,
	// una sola vez, de que se sigue intentando. Cero: no se avisa. El defecto del
	// servicio (4 h) lo pone la configuración.
	DelayNoticeAfter time.Duration
	// MaxRecoveries (QUEUE_MAX_RECOVERIES) es cuántas veces puede quedarse a medias
	// la entrega de una fila (la recoge el barrido) antes de rebotarla con aviso.
	// Cero: sin tope. El defecto del servicio (3) lo pone la configuración.
	MaxRecoveries int
}

// colaDeSalida es lo que el worker apunta en la base de cada fila que recoge el
// barrido o que cierra tras un intento. *store.Store la cumple.
type colaDeSalida interface {
	RecuperarEnviosColgados(ctx context.Context, plazo time.Duration) ([]domain.OutboundMessage, error)
	MarkSent(ctx context.Context, id uuid.UUID) error
	MarkDeferred(ctx context.Context, id uuid.UUID, quedan []string, lastErr string, cuando time.Time, reiniciarRecogidas bool) error
	MarkBounced(ctx context.Context, id uuid.UUID, quedan []string, lastErr string) error
	RebotarReclamada(ctx context.Context, tenant string, id uuid.UUID, lastErr string) (bool, error)
	Rebotar(ctx context.Context, it domain.OutboundMessage, quedan []string, lastErr, causa string, espera time.Duration) (store.ReboteAgrupado, error)
	RebotarParte(ctx context.Context, it domain.OutboundMessage, rechazados []string, lastErr, causa string, espera time.Duration) (store.ReboteAgrupado, error)
	CerrarHermanasAvisadas(ctx context.Context, tenant string, ids []uuid.UUID, causa string) error
	ReservarAvisoDeRetraso(ctx context.Context, it domain.OutboundMessage) (store.ReservaDeRetraso, bool, error)
	SoltarAvisoDeRetraso(ctx context.Context, tenant string, filas []uuid.UUID, marca time.Time) error
}

// AlmacenDeLaCola es lo que la cola usa del almacén de objetos: leer el .eml que
// sale y guardar el aviso de no entrega. *objectstore.Client lo cumple; la prueba
// de la cola contra PostgreSQL pasa uno en memoria, porque en el CI no hay S3.
type AlmacenDeLaCola interface {
	blobs.Almacen
	Get(ctx context.Context, t tenancy.Tenant, key string) (io.ReadCloser, error)
}

// NewQueueWorker construye el worker de cola. Si sender es nil, usa SMTPSender.
func NewQueueWorker(st *store.Store, almacen AlmacenDeLaCola, sender Sender, logger *slog.Logger, cfg QueueConfig) *QueueWorker {
	if sender == nil {
		sender = NewSMTPSender(logger)
	}
	if cfg.Workers <= 0 {
		cfg.Workers = 2
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 15 * time.Second
	}
	if cfg.RetryWindow <= 0 {
		cfg.RetryWindow = PlazoDeReintentos
	}
	q := &QueueWorker{
		store: st, blobs: almacen, sender: sender, logger: logger,
		workers:         cfg.Workers,
		maxAttempts:     cfg.MaxAttempts,
		plazoReintentos: cfg.RetryWindow,
		baseBackoff:     cfg.BaseBackoff,
		pollInterval:    cfg.PollInterval,
		hubNotifier:     cfg.HubNotifier,

		hostname:          cfg.Hostname,
		avisoRetraso:      max(cfg.DelayNoticeAfter, 0),
		maxRecuperaciones: max(cfg.MaxRecoveries, 0),
		plazoDeCierre:     plazoCierre,
	}
	if st != nil {
		q.cola = st
	}
	q.avisar = q.notifySender
	// Un QUEUE_MAX_ATTEMPTS fijado a mano se respeta (es una decisión de quien
	// opera), pero si corta antes que el plazo tiene que verse: con el 8 de antes
	// vuelve el rebote a la hora y media.
	if cubren := q.cuantoCubren(q.maxAttempts); q.maxAttempts > 0 && cubren < q.plazoReintentos && logger != nil {
		logger.Warn("queue: QUEUE_MAX_ATTEMPTS corta los reintentos antes que QUEUE_RETRY_WINDOW",
			"intentos", q.maxAttempts, "cubren", cubren.Round(time.Minute).String(), "plazo", q.plazoReintentos.String())
	}
	// Lo mismo con el aviso de retraso: si tocara cuando el mensaje ya ha rebotado,
	// no saldría nunca, y nada lo diría.
	if q.avisoRetraso > 0 && q.avisoRetraso >= q.plazoReintentos && logger != nil {
		logger.Warn("queue: QUEUE_DELAY_NOTICE_AFTER no llega antes que QUEUE_RETRY_WINDOW: no saldrá ningún aviso de retraso",
			"aviso", q.avisoRetraso.String(), "plazo", q.plazoReintentos.String())
	}
	return q
}

// Run arranca el bucle de drenado hasta que el contexto se cancele.
func (q *QueueWorker) Run(ctx context.Context) {
	var wg sync.WaitGroup
	for i := 0; i < q.workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			q.loop(ctx, id)
		}(i)
	}
	// GC periódico de la tabla de rate-limit (anti-crecimiento ilimitado).
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				_ = q.store.GCInboundRate(ctx, 10*time.Minute)
				_ = q.store.GCAuthFailRate(ctx, 10*time.Minute)
				q.recuperarColgadas(ctx)
			}
		}
	}()
	// Despertar los hilos pospuestos vencidos: vuelven a Recibidos sin leer. Una sola
	// goroutine por réplica basta (SKIP LOCKED reparte entre réplicas) y el ritmo del
	// sondeo de la cola es de sobra: posponer se elige al minuto, no al segundo.
	wg.Add(1)
	go func() {
		defer wg.Done()
		t := time.NewTicker(q.pollInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				q.despertarPospuestos(ctx)
			}
		}
	}()
	wg.Wait()
}

// despertarPospuestos devuelve a Recibidos los hilos cuya posposición venció, por
// lotes hasta vaciar lo pendiente, y manda la señal de cambios del widget de Mail a
// cada cuenta: su contador de la Entrada acaba de cambiar sin que nadie escribiera.
func (q *QueueWorker) despertarPospuestos(ctx context.Context) {
	for {
		lote, err := q.store.DespertarPospuestos(ctx, time.Now(), 50)
		if err != nil {
			q.logger.Error("queue: despertar pospuestos", "error", err)
			return
		}
		for _, d := range lote {
			q.hubNotifier.AvisarCambio(ctx, d.Tenant, "mail", d.Subject)
		}
		if len(lote) < 50 {
			return
		}
	}
}

func (q *QueueWorker) loop(ctx context.Context, id int) {
	ticker := time.NewTicker(q.pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for {
				// Primero LIBERAR los diferidos vencidos (programado/deshacer): se
				// convierten en filas de entrega normales que el drenado de abajo recoge
				// en el mismo tick. Un fallo al liberar no debe frenar la entrega.
				nr, rerr := q.releaseBatch(ctx)
				if rerr != nil {
					// El lote se revirtió (nada se commiteó): no cuenta como progreso, o
					// un error persistente haría girar este bucle. Reintento al próximo tick.
					q.logger.Error("queue: liberar diferidos", "worker", id, "error", rerr)
					nr = 0
				}
				n, err := q.drainBatch(ctx)
				if err != nil {
					q.logger.Error("queue: drenar lote", "worker", id, "error", err)
					break
				}
				if nr == 0 && n == 0 {
					break // nada pendiente; esperar al siguiente tick/NOTIFY
				}
			}
		}
	}
}

// Plazos de una entrega. Una fila reclamada está en 'sending' desde el reclamo
// (updated_at) hasta que se apunta cómo acabó; si pasa más de plazoColgada, el
// barrido (recuperarColgadas) la da por perdida y la devuelve a la cola. Por eso
// lo que tarda una entrega está acotado muy por debajo: si el barrido devolviera
// una que sigue en curso, saldría dos veces.
const (
	// plazoEntrega acota bajar el .eml y la conversación SMTP con todos los MX
	// del destino (SMTPSender ya corta cada uno a los 60 s). Pasado, es un fallo
	// temporal y se reintenta.
	plazoEntrega = 10 * time.Minute
	// plazoCierre acota lo que viene después: apuntar el resultado en la cola y,
	// si rebota, el aviso a quien escribió.
	plazoCierre = 2 * time.Minute
	// plazoColgada es el arriendo de una fila en 'sending'. Más del doble de lo
	// que puede durar una entrega entera.
	plazoColgada = 30 * time.Minute
	// esperaDelRebote es cuánto espera una fila que rebota a una hermana del mismo
	// mensaje que se está entregando o se va a intentar antes, para avisar de las
	// dos en uno (store.Store.Rebotar). Lo normal es que la hermana acabe en
	// segundos; si al volver sigue en marcha, o hay otra a punto, la fila espera
	// otro tanto. No es lo que tarda el aviso como mucho: si la réplica que
	// entregaba a la hermana murió, la hermana sigue en 'sending' hasta que el
	// barrido la recoge (plazoColgada, 30 min), y hasta entonces la fila espera.
	esperaDelRebote = time.Minute
)

// drainBatch reclama UNA fila y la entrega. Una y no un lote: el arriendo de una
// fila empieza al reclamarla, y en un lote la última esperaría a que se
// entregaran todas las de delante —hasta nueve veces plazoEntrega en uno de
// diez— y el barrido la daría por colgada sin haber empezado. Reclamar es una
// consulta por índice y entregar es una conversación SMTP, así que el coste no
// cambia; y de paso el trabajo se reparte entre los workers en vez de quedarse
// diez filas en uno.
func (q *QueueWorker) drainBatch(ctx context.Context) (int, error) {
	items, err := q.store.ClaimDue(ctx, 1)
	if err != nil {
		return 0, err
	}
	for _, it := range items {
		q.deliver(ctx, it)
	}
	return len(items), nil
}

// recuperarColgadas cierra las filas que se quedaron en 'sending'
// (store.RecuperarEnviosColgados) como un intento fallido más: vuelven a la cola
// con su backoff o, si ya agotaron el plazo (o el tope de intentos), rebotan y se
// avisa a quien escribió. Que haya alguna es una avería —un cierre que falló, un
// proceso que murió entregando— y puede que el destino ya tuviera el mensaje: se
// reintenta igual (al menos una vez) y queda como aviso.
//
// La que se ha quedado a medias QUEUE_MAX_RECOVERIES veces seguidas ya no vuelve:
// rebota con su aviso (D24). Un mensaje que tumba el proceso al entregarse —un
// adjunto que revienta algo, un fallo nuestro con ese .eml— lo tumbaría si no cada
// media hora durante los cinco días del plazo, y con él a las entregas que
// estuvieran en curso en la misma réplica.
//
// Cada fila se cierra con su propio plazo (contextoDeCierre), no todas con uno: el
// aviso de una que rebota sube un objeto a S3, y con S3 colgado se comía el plazo
// de las de detrás, que se quedaban en 'sending' y volvían a contar como recogidas
// en el barrido siguiente, sin que su mensaje tuviera nada que ver.
func (q *QueueWorker) recuperarColgadas(ctx context.Context) {
	filas, err := q.cola.RecuperarEnviosColgados(ctx, plazoColgada)
	if err != nil {
		q.logger.Error("queue: recuperar envíos colgados", "error", err)
		return
	}
	if len(filas) == 0 {
		return
	}
	q.logger.Warn("queue: envíos a medias devueltos a la cola; si el destino ya los tenía, los recibe dos veces", "filas", len(filas))
	for _, it := range filas {
		cierre, soltar := q.contextoDeCierre(ctx)
		q.cerrarRecogida(cierre, it)
		soltar()
	}
}

// cerrarRecogida cierra una fila que el barrido ha recogido de 'sending': si ya
// había rebotado y esperaba para avisar, rebota otra vez; si está envenenada,
// rebota; y si no, cuenta como un intento fallido más.
func (q *QueueWorker) cerrarRecogida(ctx context.Context, it domain.OutboundMessage) {
	if it.BouncePending != "" {
		q.bounce(ctx, it, nil, avisoPendiente(it))
		return
	}
	if q.envenenada(it) {
		q.logger.Warn("queue: mensaje envenenado, la entrega se quedó a medias demasiadas veces -> bounce",
			"id", it.ID, "tenant", it.Tenant, "recuperaciones", it.Recoveries)
		q.bounce(ctx, it, nil, aviso{causa: avisoEnvenenado, motivo: motivoEnvenenada(it), recuperaciones: it.Recoveries})
		return
	}
	q.diferir(ctx, it, intentoFallido{motivo: motivoColgada(it), recogida: true})
}

// envenenada: el barrido ya ha recogido esta fila de 'sending' las veces que
// admite QUEUE_MAX_RECOVERIES, contando la de ahora, sin que entre medias ningún
// intento acabara con normalidad (ese pone la cuenta a cero: MarkDeferred).
func (q *QueueWorker) envenenada(it domain.OutboundMessage) bool {
	return q.maxRecuperaciones > 0 && it.Recoveries >= q.maxRecuperaciones
}

// CerrarAntesDeLaBoveda rebota, con su aviso, lo que la cola aún no ha entregado
// por la cuenta de `owner`, justo antes de que su correo se congele para pasar a
// la bóveda (lo llama la API al empezar la copia). Devuelve
// store.ErrPrivateStorageBusy si hay una entrega en vuelo: la congelación lo diría
// igual, y así no se rebota nada para una copia que no va a empezar.
//
// Por qué rebotar. Congelada la cuenta, la cola ya no puede reintentar ni cerrar
// esas filas, y la bóveda solo vuelve a enviar las retenidas sin intentar: lo
// demás se quedaba quieto para siempre, sin entregarse y sin aviso. El caso no es
// raro: el MX aplaza cinco días el correo a quien también espera a pasar a la
// bóveda, y en una organización que se pasa entera, quien le escribió suele pasar
// antes de que eso acabe. El aviso llega a su Entrada antes de la copia, así que
// lo encuentra en la bóveda, y le dice que lo vuelva a enviar desde allí.
//
// Bloquear la copia hasta que se entreguen no sirve: un aplazamiento dura hasta
// cinco días y la cuenta se quedaría todo ese tiempo sin poder pasar.
func (q *QueueWorker) CerrarAntesDeLaBoveda(ctx context.Context, owner string) error {
	filas, err := q.store.ReclamarPendientesAntesDeLaBoveda(ctx, owner)
	if err != nil {
		return err
	}
	if len(filas) == 0 {
		return nil
	}
	q.logger.Info("queue: entregas pendientes rebotadas antes de pasar a la bóveda", "filas", len(filas))
	// Reclamadas ya están en 'sending': hay que cerrarlas aunque la petición se
	// corte, o la copia se quedaría esperando al barrido. Un plazo para todas, no uno
	// por fila como en el barrido: esto lo espera una petición, y si el cierre de
	// alguna no llega, la congelación lo ve (ErrPrivateStorageBusy) y el barrido la
	// devuelve a la cola.
	cierre, soltar := q.contextoDeCierre(ctx)
	defer soltar()
	for _, grupo := range gruposAntesDeLaBoveda(filas) {
		q.cerrarGrupoAntesDeLaBoveda(cierre, grupo)
	}
	return nil
}

// filaQueRebota es una fila que se cierra antes de la bóveda con lo que dirá su aviso.
type filaQueRebota struct {
	it domain.OutboundMessage
	a  aviso
}

// gruposAntesDeLaBoveda reparte las filas que se cierran antes de la bóveda en un
// aviso por mensaje y causa (D22), como Store.Rebotar, pero sin esperar a nadie:
// las tiene ya todas reclamadas, y después la cuenta se congela. La causa es pasar
// a la bóveda, salvo la de una fila que ya había rebotado y esperaba para avisar
// (bounce_pending): esa rebotó por otra cosa, y su aviso lo cuenta así. Sin copia
// en Enviados (MessageID nulo) no se sabe de qué mensaje es, y va sola. El orden es
// el de las filas.
func gruposAntesDeLaBoveda(filas []domain.OutboundMessage) [][]filaQueRebota {
	type clave struct {
		mensaje uuid.UUID
		causa   string
	}
	var grupos [][]filaQueRebota
	donde := map[clave]int{}
	for _, it := range filas {
		a := aviso{causa: avisoBovedaRemitente, motivo: motivoBoveda(it)}
		if it.BouncePending != "" {
			a = avisoPendiente(it)
		}
		f := filaQueRebota{it: it, a: a}
		if it.MessageID == uuid.Nil {
			grupos = append(grupos, []filaQueRebota{f})
			continue
		}
		k := clave{it.MessageID, claveDelRebote(a)}
		if i, ok := donde[k]; ok {
			grupos[i] = append(grupos[i], f)
			continue
		}
		donde[k] = len(grupos)
		grupos = append(grupos, []filaQueRebota{f})
	}
	return grupos
}

// cerrarGrupoAntesDeLaBoveda rebota las filas de un mismo mensaje y causa y avisa de
// todas en uno: la primera que se apunta es la del aviso, y las demás apuntadas van
// en él como hermanas. De la que no se apunta no se avisa, como en bounce: sigue en
// 'sending' y la congelación espera (ErrPrivateStorageBusy).
//
// Tampoco de la que ya no está en 'sending' (store.Store.RebotarReclamada): una
// hermana que ClaimDue reclamó a la vez rebotó y se la llevó en su aviso. Avisar
// también aquí daba dos avisos de la misma dirección.
func (q *QueueWorker) cerrarGrupoAntesDeLaBoveda(ctx context.Context, grupo []filaQueRebota) {
	var avisa *filaQueRebota
	var otras []domain.OutboundMessage
	for i := range grupo {
		f := grupo[i]
		cerrada, err := q.cola.RebotarReclamada(ctx, f.it.Tenant, f.it.ID, f.a.motivo)
		if err != nil {
			q.logger.Error("queue: marcar rebotado", "id", f.it.ID, "motivo", f.a.motivo, "error", err)
			continue
		}
		if !cerrada {
			q.logger.Info("queue: la fila ya la cerró una hermana con su aviso", "id", f.it.ID, "tenant", f.it.Tenant)
			continue
		}
		if avisa == nil {
			avisa = &grupo[i]
			continue
		}
		h := f.it
		h.Attempts++ // el que acaba de cerrarla, como cuenta Store.Rebotar
		otras = append(otras, h)
	}
	if avisa == nil {
		return
	}
	a := avisa.a
	a.otras = otras
	if err := q.avisar(ctx, avisa.it, a); err != nil {
		q.logger.Error("queue: avisar del rebote", "id", avisa.it.ID, "filas", len(otras)+1, "motivo", a.motivo, "error", err)
	}
}

// motivoBoveda es lo que queda en last_error de una entrega que se cerró al pasar
// su correo a la bóveda, y la línea «Motivo» de su aviso: con lo que contestó el
// destino la vez anterior, si contestó. El porqué lo explica el aviso
// (avisoBovedaRemitente), que dice que no lo rechazó nadie.
func motivoBoveda(it domain.OutboundMessage) string {
	if antes := strings.TrimSpace(it.LastError); antes != "" {
		return motivoBovedaBase + motivoBovedaAntes + antes
	}
	return motivoBovedaBase
}

// Cómo empiezan los motivos de motivoBoveda y motivoEnvenenada, para que el aviso
// (sinMotivoPropio) los quite sin separarse de quien los escribe.
const (
	motivoBovedaBase  = "se cerró al pasar tu correo a la bóveda"
	motivoBovedaAntes = "; antes, el destino había contestado: "
	// motivoEnvenenadaInicio y motivoEnvenenadaFin rodean el número de veces.
	motivoEnvenenadaInicio = "la entrega se quedó a medias "
	motivoEnvenenadaFin    = " veces y se ha dejado de intentar"
	motivoEnvenenadaAntes  = "; antes: "
)

// sinMotivoPropio es lo que contestó el destino según el last_error de una fila
// cerrada al pasar a la bóveda o por envenenada, sin lo que este servidor escribió
// delante en castellano para quien opera; cualquier otro last_error, tal cual. Lo
// usa el aviso, que ya cuenta qué pasó en el idioma de quien lo lee: de la fila del
// aviso, cuando su rebote esperó (bounce_pending) y su last_error es ya ese motivo,
// y de las hermanas que se lleva.
func sinMotivoPropio(lastError string) string {
	m := strings.TrimSpace(lastError)
	if resto, ok := strings.CutPrefix(m, motivoBovedaBase); ok {
		_, antes, _ := strings.Cut(resto, motivoBovedaAntes)
		return strings.TrimSpace(antes)
	}
	if resto, ok := strings.CutPrefix(m, motivoEnvenenadaInicio); ok {
		if veces, tras, ok := strings.Cut(resto, motivoEnvenenadaFin); ok && soloCifras(veces) {
			_, antes, _ := strings.Cut(tras, motivoEnvenenadaAntes)
			return strings.TrimSpace(antes)
		}
	}
	return m
}

// soloCifras: s es un número sin signo.
func soloCifras(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// motivoColgadaBase es como empieza el motivo de una fila que se quedó a medias.
const motivoColgadaBase = "la entrega se quedó a medias y no se sabe si llegó"

// Lo que este servidor escribe en castellano en last_error, para quien opera, y que
// el aviso a quien escribió no enseña tal cual (aviso.legible): lo dice en el
// idioma del aviso, o lo quita si no dice nada que no diga ya lo que contestó el
// destino. Son constantes para que quien lo escribe y quien lo lee no se separen.
const (
	// prefijoTodosLosMX va delante de lo último que pasó cuando ningún MX del
	// dominio entregó (SMTPSender.Send): lo que contestó el último o el fallo de
	// red. Es el last_error de casi todo aplazamiento.
	prefijoTodosLosMX = "todos los MX fallaron: "
	// motivoSinCopiaBase: el .eml de la fila ya no está en el almacén (enviar).
	motivoSinCopiaBase = "blob no encontrado"
	// motivoReleBase: el relé no aceptó las credenciales de este servidor
	// (deliverTo); detrás va el host entre paréntesis y lo que contestó.
	motivoReleBase = "el relé rechazó la autenticación"
	// motivoSinTLSBase: el relé, o el destino del correo privado, no ofrece
	// STARTTLS, y sin él no se habla (openSMTPClient).
	motivoSinTLSBase = "SMTP: STARTTLS obligatorio y no disponible"
)

// respuestaDelDestino es lo último que contestó el destino según un last_error, sin
// lo que este servidor pone delante: el motivo de una colgada (loQueDijoAntes) y
// el prefijoTodosLosMX.
func respuestaDelDestino(lastError string) string {
	return strings.TrimSpace(strings.TrimPrefix(loQueDijoAntes(lastError), prefijoTodosLosMX))
}

// motivoColgada es lo que queda en last_error de una fila que se quedó a medias
// y, si con eso se agota su plazo, lo que lee quien escribió en el aviso: con lo
// que dijo el destino la vez anterior, que suele explicar por qué seguía en la cola.
func motivoColgada(it domain.OutboundMessage) string {
	if antes := loQueDijoAntes(it.LastError); antes != "" {
		return motivoColgadaBase + "; antes: " + antes
	}
	return motivoColgadaBase
}

// motivoEnvenenada es lo que queda en last_error, y en el aviso, de una fila que
// se rebota por quedarse a medias demasiadas veces.
func motivoEnvenenada(it domain.OutboundMessage) string {
	motivo := fmt.Sprintf("%s%d%s", motivoEnvenenadaInicio, it.Recoveries, motivoEnvenenadaFin)
	if antes := loQueDijoAntes(it.LastError); antes != "" {
		motivo += motivoEnvenenadaAntes + antes
	}
	return motivo
}

// loQueDijoAntes es lo último que contestó el destino, sin el motivo de una colgada
// anterior delante: colgada otra vez, el motivo no se encadena en cada vuelta hasta
// llenar last_error.
func loQueDijoAntes(lastError string) string {
	antes := strings.TrimSpace(lastError)
	if resto, ok := strings.CutPrefix(antes, motivoColgadaBase); ok {
		_, antes, _ = strings.Cut(resto, "; antes: ")
	}
	return strings.TrimSpace(antes)
}

// releaseBatch libera los diferidos vencidos: crea su copia en Sent y encola su
// entrega por dominio (PromoteDueHeld lo hace atómicamente, cross-réplica seguro
// vía SKIP LOCKED). getBlob baja el .eml firmado de S3 bajo el tenant de la fila.
func (q *QueueWorker) releaseBatch(ctx context.Context) (int, error) {
	return q.store.PromoteDueHeld(ctx, time.Now(), 10, func(ctx context.Context, tenant, key string) ([]byte, error) {
		t, err := tenancy.New(tenant)
		if err != nil {
			return nil, err
		}
		rc, err := q.blobs.Get(ctx, t, key)
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		return io.ReadAll(rc)
	})
}

// errTenantInvalido: la fila no tiene un tenant válido, así que no hay bandeja a
// la que avisar.
var errTenantInvalido = errors.New("tenant inválido")

// deliver entrega una fila reclamada y apunta cómo acabó.
//
// Una fila que ya rebotó y esperaba para avisar (bounce_pending) no se entrega: el
// destino ya la rechazó o su plazo ya venció. Vuelve a rebotar, y esta vez avisa
// ella o se la lleva una hermana (store.Store.Rebotar).
func (q *QueueWorker) deliver(ctx context.Context, it domain.OutboundMessage) {
	if it.BouncePending != "" {
		cierre, soltar := q.contextoDeCierre(ctx)
		defer soltar()
		q.bounce(cierre, it, nil, avisoPendiente(it))
		return
	}
	permanent, sendErr := q.intentar(ctx, it)

	ctx, soltar := q.contextoDeCierre(ctx)
	defer soltar()

	var parcial *EntregaParcial
	switch {
	case sendErr == nil:
		q.marcarEnviada(ctx, it)
	case errors.Is(sendErr, errTenantInvalido):
		// Sin tenant válido no hay bandeja a la que avisar: se cierra y se registra.
		_ = q.cola.MarkBounced(ctx, it.ID, nil, "tenant inválido")
		q.logger.Error("queue: tenant inválido en la cola", "id", it.ID, "tenant", it.Tenant)
	case errors.As(sendErr, &parcial):
		q.cerrarParcial(ctx, it, parcial)
	case permanent:
		q.bounce(ctx, it, nil, aviso{causa: avisoRechazo, motivo: sendErr.Error(), respuestas: respuestasDe(it.Recipients, sendErr)})
		q.logger.Warn("queue: rebote permanente", "id", it.ID, "error", sendErr)
	default:
		q.diferir(ctx, it, intentoFallido{motivo: sendErr.Error(), respuestas: respuestasDe(it.Recipients, sendErr)})
	}
}

// intentar es un intento de entrega, acotado a plazoEntrega: lo que el arriendo
// de la fila (plazoColgada) da por hecho. Sin ese tope, una conversación SMTP que
// se alarga más que el arriendo seguiría en curso cuando el barrido devuelve la
// fila a la cola, y el mensaje saldría dos veces.
func (q *QueueWorker) intentar(ctx context.Context, it domain.OutboundMessage) (permanent bool, err error) {
	envio, cancelar := context.WithTimeout(ctx, plazoEntrega)
	defer cancelar()
	return q.enviar(envio, it)
}

// contextoDeCierre es el contexto con el que se apunta cómo acabó una entrega, y
// se avisa a quien escribió: ni el plazo de la entrega ni la parada del servicio
// lo cortan, y tiene su propio tope (plazoCierre). Una entrega hecha y sin
// apuntar se queda en 'sending', el barrido la devuelve a la cola y quien la
// recibió la recibe dos veces; y en cada despliegue los workers se paran con
// entregas en curso. Para que el cierre llegue a la base, main espera a la cola
// antes de cerrarla, dentro de su SHUTDOWN_TIMEOUT (15 s por defecto, más corto
// que plazoCierre: apuntar es una escritura, no tarda); si aun así no da tiempo,
// la fila se queda en 'sending' y la recoge el barrido.
func (q *QueueWorker) contextoDeCierre(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), q.plazoDeCierre)
}

// enviar baja el .eml de la fila y se lo da al destino; devuelve lo mismo que
// Sender.Send.
func (q *QueueWorker) enviar(ctx context.Context, it domain.OutboundMessage) (permanent bool, err error) {
	t, err := tenancy.New(it.Tenant)
	if err != nil {
		return true, errTenantInvalido
	}
	rc, err := q.blobs.Get(tenancy.Into(ctx, t), t, it.BlobKey)
	if err != nil {
		if ctx.Err() != nil {
			// Cortado por el plazo o por la parada del servicio, no ausente: se
			// reintenta. Ahora que el rebote se apunta aunque el servicio se pare,
			// tomarlo por ausente rebotaría un correo en cada despliegue.
			return false, err
		}
		// Blob ausente: error permanente (no se puede reenviar). Avisa igual: para
		// quien escribió, un mensaje que no sale por un fallo nuestro se ve idéntico
		// a uno rechazado por el destino, y en los dos casos hay que enterarse.
		return true, fmt.Errorf("%s: %w", motivoSinCopiaBase, err)
	}
	defer rc.Close()
	return q.sender.Send(ctx, it.From, it.Recipients, rc)
}

func (q *QueueWorker) marcarEnviada(ctx context.Context, it domain.OutboundMessage) {
	if err := q.cola.MarkSent(ctx, it.ID); err != nil {
		q.logger.Error("queue: marcar enviado", "id", it.ID, "error", err)
	}
}

// cerrarParcial cierra una fila que el destino aceptó para unos destinatarios y no
// para otros. Los aceptados ya tienen el mensaje; de los rechazados (5xx) se avisa a
// quien escribió, nombrando solo a esos; y la fila se queda solo con los aplazados
// (4xx) para reintentarlos a ellos, sin volver a mandárselo a nadie más.
//
// El aviso de los rechazados se junta con el de las hermanas del mismo mensaje, como
// el de una fila entera (D22, store.Store.RebotarParte): nombra a las que rebotaron
// por lo mismo y esperaban, o, si una hermana se está entregando, espera él en una
// fila de la cola solo para los rechazados, que se la lleva la hermana si rebota o
// rebota sola pasada la espera.
//
// Qué pasa si el proceso muere a medias, antes de cerrar la fila (que se queda en
// 'sending' hasta que el barrido la recoge y la vuelve a intentar):
//   - si el aviso esperaba en la cola, no se pierde: ya está apuntado;
//   - si avisaba ya, las hermanas que nombra solo se cierran después de escribirlo
//     (avisarDeLosRechazados), así que, si muere antes, siguen esperando y avisan
//     ellas; si muere después, salen dos avisos de las mismas direcciones, nunca
//     ninguno;
//   - el aviso de los propios rechazados, si muere antes de escribirlo, sale en el
//     siguiente intento si el destino los vuelve a rechazar, y los aceptados lo
//     reciben dos veces. Es lo mismo que pasaba antes de agrupar.
//
// Si apuntarlo falla, se avisa ya, solo, como antes de agrupar: quien escribió tiene
// que enterarse, y la fila sigue su camino con los aplazados.
func (q *QueueWorker) cerrarParcial(ctx context.Context, it domain.OutboundMessage, parcial *EntregaParcial) {
	if len(parcial.Rechazados) > 0 {
		q.logger.Warn("queue: rebote permanente de parte de los destinatarios", "id", it.ID,
			"rechazados", len(parcial.Rechazados), "aplazados", len(parcial.Aplazados))
		q.avisarDeLosRechazados(ctx, it, parcial.Rechazados)
	}
	if len(parcial.Aplazados) == 0 {
		q.marcarEnviada(ctx, it)
		return
	}
	q.diferir(ctx, it, intentoFallido{
		quedan:     destinatariosDe(parcial.Aplazados),
		motivo:     motivoDe(parcial.Aplazados),
		respuestas: parcial.Aplazados,
	})
}

// avisarDeLosRechazados avisa a quien escribió de las direcciones de la fila `it`
// que el destino rechazó (5xx) cuando aceptó o aplazó a otras: con el aviso de las
// hermanas, o más tarde, si una se está entregando (cerrarParcial).
//
// Las hermanas que nombra el aviso se cierran después de escribirlo, no antes: si no
// se puede escribir, siguen esperando en la cola y avisan ellas.
func (q *QueueWorker) avisarDeLosRechazados(ctx context.Context, it domain.OutboundMessage, respuestas []RechazoRCPT) {
	rechazados := it
	rechazados.Recipients = destinatariosDe(respuestas)
	a := aviso{causa: avisoRechazo, motivo: motivoDe(respuestas), respuestas: respuestas}
	causa := claveDelRebote(a)
	r, err := q.cola.RebotarParte(ctx, it, rechazados.Recipients, a.motivo, causa, esperaDelRebote)
	switch {
	case err != nil:
		q.logger.Error("queue: apuntar el rechazo parcial; se avisa de él solo", "id", it.ID, "error", err)
	case r.Resultado == store.ReboteEspera:
		q.logger.Info("queue: el aviso del rechazo parcial espera a una hermana que se está entregando o se va a intentar ya", "id", it.ID, "tenant", it.Tenant)
		return
	default:
		a.otras = r.Hermanas
	}
	if err := q.avisar(ctx, rechazados, a); err != nil {
		q.logger.Error("queue: avisar del rebote", "id", it.ID, "filas", len(a.otras)+1, "error", err)
		return
	}
	if len(a.otras) == 0 {
		return
	}
	ids := make([]uuid.UUID, 0, len(a.otras))
	for _, h := range a.otras {
		ids = append(ids, h.ID)
	}
	if err := q.cola.CerrarHermanasAvisadas(ctx, it.Tenant, ids, causa); err != nil {
		// El aviso ya está escrito: las hermanas seguirán esperando y avisarán otra
		// vez de sus direcciones. Un aviso de más, no uno de menos.
		q.logger.Error("queue: cerrar las hermanas del rechazo parcial; volverán a avisar", "id", it.ID, "hermanas", len(ids), "error", err)
	}
}

// intentoFallido es cómo acabó un intento que no entregó a todos: a quién le
// sigue faltando el mensaje (nil: a todos los de la fila), el motivo que queda en
// last_error y, si el destino contestó, lo que le contestó a cada uno.
//
// recogida: no lo cerró quien lo intentó sino el barrido, porque se quedó a medias
// (recuperarColgadas).
type intentoFallido struct {
	quedan     []string
	motivo     string
	respuestas []RechazoRCPT
	recogida   bool
}

// diferir reprograma la fila con backoff. f.quedan, si no es nil, son los únicos
// destinatarios que siguen pendientes: la fila se queda solo con ellos.
//
// Un intento que acaba con normalidad, aunque sea aplazado, pone a cero las
// recogidas de la fila: el mensaje no tumba el proceso, y lo que la dejó a medias
// antes fue otra cosa (una réplica que murió, una base caída). Así D24 cuenta las
// veces que se queda a medias SEGUIDAS, que es lo que hace un mensaje envenenado,
// que nunca llega a cerrar con normalidad; y una fila inocente no se acerca al
// tope por averías ajenas repartidas en cinco días. El barrido no la pone a cero:
// si no, ninguna llegaría nunca al tope.
//
// El barrido tampoco avisa del retraso: lo hará el siguiente intento, dentro de lo
// que tarde su backoff. Así el barrido no depende de S3 más que para los rebotes y
// cierra pronto todo lo que recoge, que sigue en 'sending' hasta que lo cierra: si
// tardara más que plazoColgada, el de otra réplica volvería a recogerlo.
func (q *QueueWorker) diferir(ctx context.Context, it domain.OutboundMessage, f intentoFallido) {
	ahora := time.Now()
	cuando, rendirse := q.siguienteIntento(it, ahora)
	if !rendirse {
		if err := q.cola.MarkDeferred(ctx, it.ID, f.quedan, f.motivo, cuando, !f.recogida); err != nil {
			q.logger.Error("queue: diferir", "id", it.ID, "error", err)
			return
		}
		if !f.recogida {
			q.avisarRetraso(ctx, it, f, ahora)
		}
		return
	}
	// Se acabó el plazo (o el tope de intentos): se cierra la fila y se avisa, que
	// es justo lo que no existía. Agotar reintentos es el camino MÁS probable —un
	// destino que no contesta, un puerto 25 cerrado— y era el más callado. La causa
	// se mira antes de cerrarla, porque decide con qué hermanas se junta el aviso.
	if f.quedan != nil {
		it.Recipients = f.quedan
	}
	q.logger.Warn("queue: agotados reintentos -> bounce", "id", it.ID, "intentos", it.Attempts+1)
	q.bounce(ctx, it, f.quedan, aviso{causa: q.causaAlVencer(ctx, it.Recipients, f.respuestas), motivo: f.motivo, respuestas: f.respuestas})
}

// siguienteIntento decide qué se hace con una fila cuyo intento acaba de fallar
// en temporal (4xx, red): cuándo se vuelve a probar o, con rendirse, que ya no
// toca y rebota.
//
// Se reintenta hasta el plazo (plazoReintentos desde que se encoló), con el
// backoff de siempre, y el último intento cae justo al vencer: un aplazamiento
// de nuestro propio MX (450 4.2.1 a quien tiene que pasar a la bóveda) espera
// los mismos días que esperaría el correo que le llega de fuera. Si hay tope de
// intentos (QUEUE_MAX_ATTEMPTS), rebota también al alcanzarlo, lo que llegue
// antes.
func (q *QueueWorker) siguienteIntento(it domain.OutboundMessage, ahora time.Time) (cuando time.Time, rendirse bool) {
	if q.maxAttempts > 0 && it.Attempts+1 >= q.maxAttempts {
		return time.Time{}, true
	}
	limite := it.CreatedAt.Add(q.plazoReintentos)
	if !ahora.Before(limite) {
		return time.Time{}, true
	}
	cuando = ahora.Add(q.backoffFor(it.Attempts))
	if cuando.After(limite) {
		cuando = limite
	}
	return cuando, false
}

// backoffFor calcula el backoff exponencial con jitter para el intento n.
func (q *QueueWorker) backoffFor(attempts int) time.Duration {
	base := q.base()
	jitter := time.Duration(rand.Int63n(int64(base))) //nolint:gosec // G404: jitter de reintento, sin valor criptográfico.
	return q.esperaTras(attempts) + jitter
}

// esperaTras es el backoff tras el intento n, sin jitter: exponencial con tope
// base*64 (~32 min con la base de 30 s).
func (q *QueueWorker) esperaTras(attempts int) time.Duration {
	return q.base() << min(attempts, 6)
}

func (q *QueueWorker) base() time.Duration {
	if q.baseBackoff <= 0 {
		return 30 * time.Second
	}
	return q.baseBackoff
}

// cuantoCubren es cuánto tiempo pasa, como poco (sin jitter), entre el primer
// intento y el último de n: lo que da de sí un tope de intentos.
func (q *QueueWorker) cuantoCubren(intentos int) time.Duration {
	var total time.Duration
	for i := 0; i < intentos-1; i++ {
		total += q.esperaTras(i)
	}
	return total
}

// ---------------------------------------------------------------------------
// SMTPSender: entrega real vía SMTP a los MX de cada dominio (RFC 5321 §5).
// ---------------------------------------------------------------------------

// SMTPSender relaya mensajes a los MTA remotos con STARTTLS oportunista.
type SMTPSender struct {
	logger           *slog.Logger
	resolver         *net.Resolver
	hostname         string
	timeout          time.Duration
	relay            *Relay
	privateTransit   bool
	privateTLSConfig *tls.Config
}

// Relay es un servidor SMTP de salida (smarthost) por el que se entrega TODO en
// vez de hablar con el MX de cada destino.
//
// POR QUÉ EXISTE. Entregar directo exige lo que una conexión doméstica no da:
// IP fija con PTR propio, puerto 25 saliente sin bloquear por el ISP y una
// reputación que un rango residencial no tiene. Sin eso el correo no rebota —
// eso sería fácil de ver—: acaba en spam, silenciosamente y solo en algunos
// destinatarios.
//
// LO QUE NO ARREGLA. Solo la salida. El correo ENTRANTE sigue necesitando que
// el MX apunte aquí con el 25 abierto, y eso no puede pasar por un túnel HTTP.
type Relay struct {
	Host     string
	Port     string
	Username string
	Password string
}

// NewSMTPSender construye el emisor SMTP saliente con entrega directa por MX.
func NewSMTPSender(logger *slog.Logger) *SMTPSender {
	return &SMTPSender{logger: logger, resolver: net.DefaultResolver, hostname: "mx.sytue.eu", timeout: 60 * time.Second}
}

// NewSMTPSenderConRelay construye el emisor que entrega por un smarthost.
// Con relay nil se comporta EXACTAMENTE igual que NewSMTPSender: quien no lo
// configure sigue entregando por MX, que es el camino por defecto.
func NewSMTPSenderConRelay(logger *slog.Logger, relay *Relay) *SMTPSender {
	s := NewSMTPSender(logger)
	if relay != nil && relay.Host != "" {
		if relay.Port == "" {
			relay.Port = "587"
		}
		s.relay = relay
	}
	return s
}

// Send entrega el mensaje a los destinatarios (todos del mismo dominio).
func (s *SMTPSender) Send(ctx context.Context, mailFrom string, recipients []string, raw io.Reader) (bool, error) {
	if len(recipients) == 0 {
		return true, fmt.Errorf("sin destinatarios")
	}
	dom := domainOf(recipients[0])
	// Con relé no se consulta el MX del destino: TODO sale por el smarthost, que
	// es quien decide cómo llegar. Un solo host, así que si falla no hay
	// alternativa que probar —y eso es correcto: caer al MX directo desde una IP
	// doméstica es justo lo que el relé existe para evitar, y encima entregaría
	// unos mensajes por un camino y otros por otro sin que nadie lo notara.
	var hosts []string
	if s.relay != nil {
		hosts = []string{s.relay.Host}
	} else {
		hosts = s.mxHosts(ctx, dom)
	}

	body, err := io.ReadAll(raw)
	if err != nil {
		return false, err
	}
	defer clear(body)

	var lastErr error
	for _, host := range hosts {
		permanent, err := s.deliverTo(ctx, host, mailFrom, recipients, body)
		if err == nil {
			return false, nil
		}
		lastErr = err
		// Una entrega parcial ya dice qué queda de cada destinatario, y si alguno
		// lo aceptó, otro MX se lo daría dos veces.
		var parcial *EntregaParcial
		if errors.Is(err, ErrSMTPAmbiguous) || errors.As(err, &parcial) {
			return false, err
		}
		if permanent {
			return true, err // 5xx: no probar más MX
		}
	}
	return false, fmt.Errorf("%s%w", prefijoTodosLosMX, lastErr)
}

func (s *SMTPSender) deliverTo(ctx context.Context, host, mailFrom string, rcpts []string, body []byte) (permanent bool, err error) {
	c, stopCancel, err := s.openSMTPClient(ctx, host)
	if err != nil {
		return false, err
	}
	defer stopCancel()
	defer c.Close()

	// (Re)envía EHLO con nuestro hostname; tras STARTTLS el saludo previo se
	// descarta y hay que repetirlo sobre el canal cifrado (RFC 3207 §4.2).
	if err := c.Hello(s.hostname); err != nil {
		return false, err
	}

	// AUTH solo con relé, y DESPUÉS del EHLO cifrado. Un MX ajeno no espera que
	// nos autentiquemos —ni debemos ofrecerle credenciales—; el smarthost sí las
	// exige, y sin ellas rechaza con 5xx cada mensaje.
	if s.relay != nil && s.relay.Username != "" {
		if err := c.Auth(sasl.NewPlainClient("", s.relay.Username, s.relay.Password)); err != nil {
			// Permanente: una credencial mala no mejora reintentando, y dejar el
			// mensaje dando vueltas en la cola oculta el problema real.
			return true, fmt.Errorf("%s (%s): %w", motivoReleBase, host, err)
		}
	}

	if err := c.Mail(mailFrom, nil); err != nil {
		return isPermanent(err), err
	}
	// Un rechazo en RCPT es de ESE destinatario, no del mensaje: se sigue con los
	// demás y el mensaje se entrega a los que el destino acepta. Cortar en el
	// primero dejaba sin el mensaje a todos los de su dominio, y en el correo
	// interno es lo normal: nuestro MX aplaza en RCPT a quien tiene que pasar a la
	// bóveda (450 4.2.1), y por eso la compañera en legacy del mismo mensaje no lo
	// recibía nunca.
	var parcial EntregaParcial
	aceptados := 0
	for _, rcpt := range rcpts {
		err := c.Rcpt(rcpt, nil)
		if err == nil {
			aceptados++
			continue
		}
		var respuesta *gosmtp.SMTPError
		if !errors.As(err, &respuesta) {
			// No contestó el servidor (red, protocolo): la sesión ya no sirve y no
			// se ha entregado nada a nadie.
			return false, err
		}
		rechazo := RechazoRCPT{Destinatario: rcpt, Err: err}
		if isPermanent(err) {
			parcial.Rechazados = append(parcial.Rechazados, rechazo)
		} else {
			parcial.Aplazados = append(parcial.Aplazados, rechazo)
		}
	}
	if aceptados == 0 {
		// Sin nadie a quien mandarlo no hay DATA. Si todos fallan igual, el
		// resultado es el de siempre: temporal (se prueba el siguiente MX y luego
		// se reintenta la fila entera) o permanente (rebota entera). Pero con lo
		// que se le contestó a cada uno, que es lo que dice el aviso.
		switch {
		case len(parcial.Rechazados) == 0:
			return false, &NingunoAceptado{Respuestas: parcial.Aplazados}
		case len(parcial.Aplazados) == 0:
			return true, &NingunoAceptado{Respuestas: parcial.Rechazados}
		}
		return false, &parcial
	}
	permanent, err = sendSMTPData(c, body)
	if err != nil || (len(parcial.Aplazados) == 0 && len(parcial.Rechazados) == 0) {
		return permanent, err
	}
	return false, &parcial
}

// RechazoRCPT es un destinatario que el servidor de destino no aceptó en RCPT, con
// su respuesta.
type RechazoRCPT struct {
	Destinatario string
	Err          error
}

// EntregaParcial: el destino no aceptó a todos los destinatarios en RCPT. Si
// aceptó a alguno, el mensaje ya les ha llegado (DATA aceptado), y por eso no se
// prueba otro MX ni se reintenta la fila entera: los aceptados lo recibirían dos
// veces. Lo que queda es de cada destinatario:
//   - Aplazados (4xx): se reintentan, ellos solos.
//   - Rechazados (5xx): se le avisa a quien escribió, de ellos solos.
//
// También sale sin ningún aceptado cuando hay de las dos clases, para no
// reintentar a quien ya se sabe que no existe ni rebotar a quien solo tiene que
// esperar.
type EntregaParcial struct {
	Aplazados  []RechazoRCPT
	Rechazados []RechazoRCPT
}

func (e *EntregaParcial) Error() string {
	return fmt.Sprintf("entrega parcial: %d aplazados (%s), %d rechazados (%s)",
		len(e.Aplazados), motivoDe(e.Aplazados), len(e.Rechazados), motivoDe(e.Rechazados))
}

// NingunoAceptado: el destino no aceptó a nadie en RCPT y a todos les contestó de la
// misma clase (todos 4xx o todos 5xx). Para la cola es el error de siempre —Unwrap
// da la respuesta al primero, que es la que decide si se prueba otro MX—, pero
// lleva lo que se le contestó a cada uno: el aviso a quien escribió dice el Status
// de cada destinatario y si es nuestro MX esperando a la bóveda, y con la respuesta
// del primero para todos, un 451 a uno salía como el 450 4.2.1 de la bóveda de otro.
type NingunoAceptado struct {
	Respuestas []RechazoRCPT
}

// Error con un solo destinatario es su respuesta, como antes; con varios, la de
// cada uno (motivoDe), que es lo que queda en last_error y en el aviso.
func (e *NingunoAceptado) Error() string {
	if len(e.Respuestas) == 1 {
		return e.Respuestas[0].Err.Error()
	}
	return motivoDe(e.Respuestas)
}

func (e *NingunoAceptado) Unwrap() error { return e.Respuestas[0].Err }

// destinatariosDe son las direcciones de unos rechazos, en su orden.
func destinatariosDe(rechazos []RechazoRCPT) []string {
	out := make([]string, 0, len(rechazos))
	for _, r := range rechazos {
		out = append(out, r.Destinatario)
	}
	return out
}

// motivoDe junta la respuesta del destino a cada uno: es lo que queda en
// last_error y lo que lee quien escribió en el aviso de no entrega.
func motivoDe(rechazos []RechazoRCPT) string {
	partes := make([]string, 0, len(rechazos))
	for _, r := range rechazos {
		partes = append(partes, r.Destinatario+": "+r.Err.Error())
	}
	return strings.Join(partes, "; ")
}

func (s *SMTPSender) openSMTPClient(ctx context.Context, host string) (*gosmtp.Client, func() bool, error) {
	puerto := "25"
	if s.relay != nil {
		puerto = s.relay.Port
	}
	dialer := &net.Dialer{Timeout: s.timeout}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, puerto))
	if err != nil {
		return nil, nil, err
	}

	stopCancel := context.AfterFunc(ctx, func() { _ = conn.Close() })
	deadline := time.Now().Add(s.timeout)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	_ = conn.SetDeadline(deadline)

	// STARTTLS oportunista (RFC 3207): si el MX lo soporta, ciframos el canal.
	// NewClientStartTLS hace EHLO + STARTTLS + handshake y cierra la conexión si
	// falla; en ese caso reconectamos y seguimos en claro (best effort de entrega).
	tlsCfg := &tls.Config{ServerName: strings.TrimSuffix(host, "."), MinVersion: tls.VersionTLS12}
	if s.privateTLSConfig != nil {
		tlsCfg = s.privateTLSConfig.Clone()
		tlsCfg.ServerName = strings.TrimSuffix(host, ".")
	}
	c, err := gosmtp.NewClientStartTLS(conn, tlsCfg)
	if err != nil {
		stopCancel()
		// CON RELÉ NO HAY VUELTA ATRÁS EN CLARO, y esta es la diferencia que de
		// verdad importa: hacia el smarthost viajan usuario y contraseña. El
		// «best effort» que tiene sentido hacia un MX ajeno —mejor entregar sin
		// cifrar que no entregar— aquí significaría publicar la credencial en la
		// red. Se falla, y como temporal: el mensaje se reintenta.
		if s.relay != nil || s.privateTransit {
			return nil, nil, fmt.Errorf("%s: %w", motivoSinTLSBase, err)
		}
		s.logger.Warn("smtpsender: STARTTLS no disponible, continuando en claro", "host", host, "error", err)
		conn, err = dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, puerto))
		if err != nil {
			return nil, nil, err
		}
		stopCancel = context.AfterFunc(ctx, func() { _ = conn.Close() })
		_ = conn.SetDeadline(deadline)
		// NewClient no dial­a ni valida: el saludo/errores del servidor SMTP surgen
		// en el primer comando (HELO/EHLO), que comprobamos justo debajo.
		c = gosmtp.NewClient(conn)
	}
	return c, stopCancel, nil
}

func sendSMTPData(c *gosmtp.Client, body []byte) (bool, error) {
	w, err := c.Data()
	if err != nil {
		return isPermanent(err), err
	}
	if _, err := w.Write(body); err != nil {
		return false, errors.Join(ErrSMTPAmbiguous, err)
	}
	if err := w.Close(); err != nil {
		var failure *gosmtp.SMTPError
		if errors.As(err, &failure) {
			return isPermanent(err), err
		}
		return false, errors.Join(ErrSMTPAmbiguous, err)
	}
	// DATA acceptance is final. A lost QUIT response must never trigger a
	// second delivery to this host or the next MX.
	_ = c.Quit()
	return false, nil
}

func (s *SMTPSender) mxHosts(ctx context.Context, dom string) []string {
	mxs, err := s.resolver.LookupMX(ctx, dom)
	if err != nil || len(mxs) == 0 {
		// Sin MX: fallback al registro A del dominio (RFC 5321 §5.1).
		return []string{dom}
	}
	sort.Slice(mxs, func(i, j int) bool { return mxs[i].Pref < mxs[j].Pref })
	hosts := make([]string, 0, len(mxs))
	for _, mx := range mxs {
		hosts = append(hosts, mx.Host)
	}
	return hosts
}

// isPermanent clasifica un error SMTP como permanente (5xx) vs temporal (4xx).
func isPermanent(err error) bool {
	var smtpErr *gosmtp.SMTPError
	if errors.As(err, &smtpErr) {
		return smtpErr.Code >= 500 && smtpErr.Code < 600
	}
	return false
}
