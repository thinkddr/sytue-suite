// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// El barrido devuelve a la cola una fila que lleva en 'sending' más que su
// arriendo. Si el arriendo no fuera holgadamente mayor que lo que puede durar una
// entrega entera (la conversación SMTP y luego apuntarla), el barrido devolvería
// una que sigue en curso y saldría dos veces.
//
// VISTO EN ROJO (2026-12-06), con plazoColgada a 10 min a mano: el arriendo
// (10m0s) no cubre dos veces una entrega entera (12m0s de entrega y cierre).
func TestElArriendoCubreUnaEntregaEntera(t *testing.T) {
	if entera := plazoEntrega + plazoCierre; plazoColgada < 2*entera {
		t.Fatalf("el arriendo (%v) no cubre dos veces una entrega entera (%v de entrega y cierre)", plazoColgada, entera)
	}
}

// almacenConElEml contesta a Get con un .eml cualquiera.
type almacenConElEml struct{}

func (almacenConElEml) Put(context.Context, tenancy.Tenant, string, io.Reader, int64, objectstore.PutOptions) error {
	return nil
}

func (almacenConElEml) Get(context.Context, tenancy.Tenant, string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("Subject: x\r\n\r\nhola\r\n")), nil
}

// emisorQueEspera hace como un MX que no contesta: no vuelve hasta que se le acaba
// el contexto. Antes de quedarse esperando, dice qué plazo traía la conversación
// (el cero si no traía ninguno).
type emisorQueEspera struct{ plazo chan time.Time }

func (e *emisorQueEspera) Send(ctx context.Context, _ string, _ []string, _ io.Reader) (bool, error) {
	limite, _ := ctx.Deadline()
	e.plazo <- limite
	<-ctx.Done()
	return false, ctx.Err()
}

// Lo que de verdad evita el doble envío no son las constantes de arriba, sino que
// la entrega las cumpla: un intento contra un MX que no contesta acaba, como
// mucho, a plazoEntrega, y lo cuenta como temporal.
//
// VISTO EN ROJO (2026-12-07), quitando a mano el WithTimeout de intentar: el
// intento contra un MX que no contesta acaba a 1h10m0s (el reloj de la prueba);
// quiero como mucho a plazoEntrega (10m0s).
func TestUnIntentoDeEntregaAcabaASuPlazo(t *testing.T) {
	emisor := &emisorQueEspera{plazo: make(chan time.Time, 1)}
	q := NewQueueWorker(nil, almacenConElEml{}, emisor, slog.New(slog.DiscardHandler), QueueConfig{})
	// El reloj de la prueba: si intentar no pone el suyo, el emisor recibe este.
	ctx, cancelar := context.WithTimeout(context.Background(), plazoEntrega+time.Hour)
	defer cancelar()
	antes := time.Now()
	type resultado struct {
		permanente bool
		err        error
	}
	hecho := make(chan resultado, 1)
	go func() {
		permanente, err := q.intentar(ctx, domain.OutboundMessage{Tenant: "acme", BlobKey: "messages/x.eml", Recipients: []string{"a@example.test"}})
		hecho <- resultado{permanente, err}
	}()
	// No se espera a que venza: basta ver con qué plazo llegó la conversación SMTP.
	var limite time.Time
	select {
	case limite = <-emisor.plazo:
	case r := <-hecho:
		t.Fatalf("el intento acabó sin hablar con el MX: %v", r.err)
	}
	if limite.IsZero() || limite.After(antes.Add(plazoEntrega+time.Second)) {
		t.Fatalf("el intento contra un MX que no contesta acaba a %v; quiero como mucho a plazoEntrega (%v)", limite.Sub(antes).Round(time.Second), plazoEntrega)
	}
	cancelar()
	if r := <-hecho; r.permanente || r.err == nil {
		t.Fatalf("un intento cortado da permanente=%v (%v); quiero temporal", r.permanente, r.err)
	}
}

// Apuntar cómo acabó una entrega sigue aunque la parada del servicio cancele el
// contexto de los workers, pero no para siempre: tiene su propio plazo.
//
// VISTO EN ROJO (2026-12-07), quitando a mano el WithoutCancel de contextoDeCierre:
// con el servicio parándose, el cierre nace cortado: context canceled. Y quitando
// el WithTimeout: el cierre no tiene plazo (ok=false).
func TestElCierreNoLoCortaLaParadaYTienePlazo(t *testing.T) {
	servicio, parar := context.WithCancel(context.Background())
	parar()
	antes := time.Now()
	cierre, soltar := NewQueueWorker(nil, nil, nil, slog.New(slog.DiscardHandler), QueueConfig{}).contextoDeCierre(servicio)
	defer soltar()
	if err := cierre.Err(); err != nil {
		t.Fatalf("con el servicio parándose, el cierre nace cortado: %v", err)
	}
	limite, ok := cierre.Deadline()
	if !ok || limite.After(antes.Add(plazoCierre+time.Second)) {
		t.Fatalf("el cierre no tiene plazo (ok=%v, %v); quiero como mucho plazoCierre (%v)", ok, limite.Sub(antes), plazoCierre)
	}
}

// El motivo de una fila colgada dice lo que contestó el destino la vez anterior,
// que es lo que explica por qué seguía en la cola; y si se cuelga otra vez, no
// encadena el mismo motivo en cada vuelta hasta llenar last_error.
//
// VISTO EN ROJO (2026-12-07), sin el caso de «colgada otra vez»: la segunda vuelta
// encadena el motivo («…; antes: …; antes: 450 4.2.1 espera»).
func TestElMotivoDeUnaColgadaNoSeEncadena(t *testing.T) {
	primera := motivoColgada(domain.OutboundMessage{LastError: "450 4.2.1 espera"})
	if !strings.Contains(primera, "450 4.2.1 espera") {
		t.Fatalf("el motivo no dice lo que contestó el destino antes: %q", primera)
	}
	if segunda := motivoColgada(domain.OutboundMessage{LastError: primera}); segunda != primera {
		t.Fatalf("colgada otra vez, el motivo se encadena: %q", segunda)
	}
}

// almacenCortado contesta a Get como un almacén al que se le acabó el contexto.
type almacenCortado struct{}

func (almacenCortado) Put(context.Context, tenancy.Tenant, string, io.Reader, int64, objectstore.PutOptions) error {
	return nil
}

func (almacenCortado) Get(ctx context.Context, _ tenancy.Tenant, _ string) (io.ReadCloser, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

// Leer el .eml cortado por la parada del servicio (o por el plazo de la entrega)
// no es que no exista: se reintenta. Ahora que el rebote se apunta aunque el
// servicio se esté parando, tomarlo por ausente rebotaría un correo, con su aviso
// de no entrega, en cada despliegue.
//
// VISTO EN ROJO (2026-12-06), sin la comprobación del contexto en enviar: leer el
// .eml cortado por la parada da permanente (blob no encontrado: context
// canceled); quiero temporal.
func TestUnBlobCortadoPorLaParadaNoRebota(t *testing.T) {
	q := NewQueueWorker(nil, almacenCortado{}, nil, slog.New(slog.DiscardHandler), QueueConfig{})
	ctx, parar := context.WithCancel(context.Background())
	parar()
	permanente, err := q.enviar(ctx, domain.OutboundMessage{Tenant: "acme", BlobKey: "messages/x.eml"})
	if err == nil || permanente {
		t.Fatalf("leer el .eml cortado por la parada da permanente=%v (%v); quiero temporal", permanente, err)
	}
}
