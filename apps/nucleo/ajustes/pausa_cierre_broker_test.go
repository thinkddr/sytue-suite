// SPDX-License-Identifier: Apache-2.0
package ajustes

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// pedidoPausa es lo que el intermediario recibió en una llamada.
type pedidoPausa struct {
	accion string
	pedido pedidoTrabajoBroker
}

// intermediarioDePausa responde como el de Android a pausar, renovar y levantar: con el
// testigo de la sesión (en pausa si lo está) y, al levantar, si la levantó. falla, si no
// es nil, decide qué acciones rechaza, como uno anterior que no las conoce.
type intermediarioDePausa struct {
	mu        sync.Mutex
	pedidos   []pedidoPausa
	pausada   bool
	levantada *bool
	falla     func(string) bool
	llegada   chan string
}

func (b *intermediarioDePausa) cliente(t *testing.T) clienteTrabajoBroker {
	t.Helper()
	return readyWorkBroker(func(_ context.Context, accion, raw string) (string, error) {
		var p pedidoTrabajoBroker
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			return "", err
		}
		b.mu.Lock()
		b.pedidos = append(b.pedidos, pedidoPausa{accion, p})
		if accion == "pausar" && p.Pausada != nil {
			b.pausada = *p.Pausada
		}
		pausada, levantada, falla := b.pausada, b.levantada, b.falla
		b.mu.Unlock()
		if b.llegada != nil {
			select {
			case b.llegada <- accion:
			default:
			}
		}
		if falla != nil && falla(accion) {
			return "", errors.New("Unknown native work operation")
		}
		access := *p.Acceso
		access.Suspendido = pausada
		raw2, err := json.Marshal(access)
		if err != nil {
			return "", err
		}
		respuesta := map[string]any{"v": 1, "account": p.Cuenta, "action": accion, "access": json.RawMessage(raw2)}
		if accion == "levantar" && levantada != nil {
			respuesta["lifted"] = *levantada
		}
		body, err := json.Marshal(respuesta)
		return string(body), err
	})
}

func (b *intermediarioDePausa) acciones() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, 0, len(b.pedidos))
	for _, p := range b.pedidos {
		out = append(out, p.accion)
	}
	return out
}

// Quien pausa en el intermediario la sostiene con arriendo desde ese instante: sin la
// renovación inmediata, hasta la primera del cierre se le juzgaría como una app anterior
// (solo por su proceso), y un cierre congelado justo ahí volvería a dejar el equipo sin
// apps. Deshacer la pausa no renueva nada, y un intermediario anterior que no sabe
// renovar no hace fallar la pausa.
//
// VISTO EN ROJO (2026-12-06): pausar en el intermediario no renovó enseguida: [pausar].
func TestPausarEnElIntermediarioLaSostieneEnseguida(t *testing.T) {
	p, access := brokerFixture()
	broker := &intermediarioDePausa{}
	client := broker.cliente(t)
	if handled, err := client.suspender(t.Context(), p.Cuenta, access, true); err != nil || !handled {
		t.Fatal(handled, err)
	}
	if got := broker.acciones(); strings.Join(got, ",") != "pausar,renovar" {
		t.Fatal("pausar en el intermediario no renovó enseguida:", got)
	}
	for _, pedido := range broker.pedidos {
		if pedido.pedido.Acceso == nil || !mismaSesion(*pedido.pedido.Acceso, access) || pedido.pedido.Ambito != nil {
			t.Fatal("la pausa o su arriendo salieron sin el testigo de la sesión", pedido)
		}
	}
	broker.pedidos = nil
	if _, err := client.suspender(t.Context(), p.Cuenta, access, false); err != nil {
		t.Fatal(err)
	}
	if got := broker.acciones(); strings.Join(got, ",") != "pausar" {
		t.Fatal("deshacer la pausa renovó un arriendo:", got)
	}
	anterior := &intermediarioDePausa{falla: func(accion string) bool { return accion == "renovar" }}
	if _, err := anterior.cliente(t).suspender(t.Context(), p.Cuenta, access, true); err != nil {
		t.Fatal("un intermediario que no sabe renovar hizo fallar la pausa:", err)
	}
}

// Si el intermediario se reinició a mitad del cierre, no sabe quién sostiene la pausa
// hasta que el cierre la renueva, y rechaza deshacerla (D19). El abort del cierre que
// llega antes renueva —la vuelve a hacer suya— y la deshace; antes se quedaba con el
// rechazo y las obras de su proceso seguían en pausa hasta reiniciar la app. Si la
// sostiene otro cierre vivo, renovar no se la da y el rechazo sigue.
//
// VISTO EN ROJO (2026-12-13) sin renovar ante el rechazo: «el abort tras reiniciarse el
// intermediario no deshizo su pausa: ajustes: native session work protocol is
// unavailable or inconsistent».
func TestDeshacerLaPausaTrasReiniciarseElIntermediarioLaReclama(t *testing.T) {
	p, access := brokerFixture()
	reiniciado := &intermediarioDePausa{}
	reiniciado.falla = func(accion string) bool {
		// Sin arriendo, solo se deshace la pausa después de que su cierre la renueve.
		return accion == "pausar" && !slices.Contains(reiniciado.acciones(), "renovar")
	}
	if _, err := reiniciado.cliente(t).suspender(t.Context(), p.Cuenta, access, false); err != nil {
		t.Fatal("el abort tras reiniciarse el intermediario no deshizo su pausa:", err, reiniciado.acciones())
	}
	if got := strings.Join(reiniciado.acciones(), ","); got != "pausar,renovar,pausar" {
		t.Fatal("el abort no reclamó la pausa antes de deshacerla:", got)
	}
	ajena := &intermediarioDePausa{falla: func(accion string) bool { return accion == "pausar" }}
	if _, err := ajena.cliente(t).suspender(t.Context(), p.Cuenta, access, false); err == nil {
		t.Fatal("se deshizo la pausa de otro cierre vivo")
	}
	if got := strings.Join(ajena.acciones(), ","); got != "pausar,renovar,pausar" {
		t.Fatal("ante la pausa de otro cierre, más de un reintento:", got)
	}
}

// El cierre vivo renueva el arriendo de su pausa mientras dura, aunque alguna
// renovación falle, y deja de hacerlo al soltarlo: después no queda ninguna en vuelo
// que alargue una pausa que ya no es de nadie.
//
// VISTO EN ROJO (2026-12-06): el cierre no renovó el arriendo de su pausa: [].
func TestElCierreRenuevaSuArriendoMientrasDura(t *testing.T) {
	p, access := brokerFixture()
	primera := true
	broker := &intermediarioDePausa{pausada: true, llegada: make(chan string, 16)}
	broker.falla = func(string) bool {
		fallo := primera
		primera = false
		return fallo
	}
	release, err := broker.cliente(t).sostenerCierre(t.Context(), p.Cuenta, access, 5*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	limite := time.After(2 * time.Second)
	for vistas := 0; vistas < 3; {
		select {
		case <-broker.llegada:
			vistas++
		case <-limite:
			release()
			t.Fatal("el cierre no renovó el arriendo de su pausa:", broker.acciones())
		}
	}
	release()
	release() // soltar dos veces no hace nada
	antes := len(broker.acciones())
	time.Sleep(30 * time.Millisecond)
	if despues := len(broker.acciones()); despues != antes {
		t.Fatal("el cierre siguió renovando después de soltarlo", antes, despues)
	}
	for _, pedido := range broker.pedidos {
		if pedido.accion != "renovar" || pedido.pedido.Acceso == nil || !mismaSesion(*pedido.pedido.Acceso, access) || pedido.pedido.Ambito != nil {
			t.Fatal("el arriendo se renovó sin el testigo de la sesión", pedido)
		}
	}
	if _, err := broker.cliente(t).sostenerCierre(t.Context(), "../otra", access, time.Millisecond); !errors.Is(err, ErrProtocoloTrabajoSesion) {
		t.Fatal("sostuvo el cierre de un almacén que no es de sesión:", err)
	}
}

// En Android, LevantarPausaHuerfana pregunta al intermediario, que es quien sabe si el
// cierre que pausó sigue vivo (SesionTrabajo.Arriendos). Hasta ahora devolvía false sin
// preguntar, y la pausa de un cierre que murió a medias no la quitaba nadie. La respuesta
// se comprueba como las demás: si dice que la levantó, la sesión ya no puede estar en
// pausa, y un «lifted» fuera de levantar es un intermediario que no cumple el protocolo.
//
// VISTO EN ROJO (2026-12-06): no levantó una pausa que el intermediario da por huérfana: false <nil> [].
// VISTO EN ROJO (2026-12-06), admitiendo «lifted» en cualquier acción: aceptó «lifted» en otra acción: <nil>.
// VISTO EN ROJO (2026-12-06), sin mirar la pausa al levantar: aceptó una respuesta imposible: levantada y aún en pausa true <nil>.
func TestLevantarPausaHuerfanaPreguntaAlIntermediario(t *testing.T) {
	p, access := brokerFixture()
	si, no := true, false
	broker := &intermediarioDePausa{levantada: &si}
	client := broker.cliente(t)
	if lifted, err := client.levantarPausa(t.Context(), p.Cuenta, access); err != nil || !lifted {
		t.Fatal("no levantó una pausa que el intermediario da por huérfana:", lifted, err, broker.acciones())
	}
	if pedido := broker.pedidos[0]; pedido.accion != "levantar" || pedido.pedido.Acceso == nil || !mismaSesion(*pedido.pedido.Acceso, access) || pedido.pedido.Ambito != nil {
		t.Fatal("pidió levantar sin el testigo de la sesión", pedido)
	}
	vivo := &intermediarioDePausa{pausada: true, levantada: &no}
	if lifted, err := vivo.cliente(t).levantarPausa(t.Context(), p.Cuenta, access); err != nil || lifted {
		t.Fatal("dio por levantada la pausa de un cierre vivo:", lifted, err)
	}
	for nombre, broker := range map[string]*intermediarioDePausa{
		"levantada y aún en pausa": {pausada: true, levantada: &si},
		"sin decir si la levantó":  {},
	} {
		if lifted, err := broker.cliente(t).levantarPausa(t.Context(), p.Cuenta, access); !errors.Is(err, ErrProtocoloTrabajoSesion) || lifted {
			t.Fatal("aceptó una respuesta imposible:", nombre, lifted, err)
		}
	}
	intruso := readyWorkBroker(func(_ context.Context, accion, raw string) (string, error) {
		body := brokerResponse(t, accion, kernelRequest(false), access, nil)
		return strings.TrimSuffix(body, "}") + `,"lifted":true}`, nil
	})
	if _, _, err := intruso.aplicar(t.Context(), "confirmar", kernelRequest(false)); !errors.Is(err, ErrProtocoloTrabajoSesion) {
		t.Fatal("aceptó «lifted» en otra acción:", err)
	}
	inactivo := AccesoSesion{Version: 1, Revision: access.Revision}
	sinIO := readyWorkBroker(func(context.Context, string, string) (string, error) {
		t.Fatal("preguntó por la pausa de una sesión cerrada")
		return "", nil
	})
	if lifted, err := sinIO.levantarPausa(t.Context(), p.Cuenta, inactivo); err != nil || lifted {
		t.Fatal("una sesión cerrada tenía pausa que levantar:", lifted, err)
	}
	anterior := clienteTrabajoBroker{disponible: func() (bool, error) { return false, nil }, pedir: func(context.Context, string, string) (string, error) {
		t.Fatal("preguntó a un intermediario sin protocolo de trabajo")
		return "", nil
	}}
	if lifted, err := anterior.levantarPausa(t.Context(), p.Cuenta, access); err != nil || lifted {
		t.Fatal("un intermediario sin protocolo de trabajo dio error o levantó algo:", lifted, err)
	}
}

// El cierre renueva varias veces dentro de cada plazo del arriendo, que fija el Java del
// intermediario. Si alguien sube la renovación o baja el plazo hasta que no quepan,
// un retraso de una sola renovación bastaría para que otra app levantara la pausa de un
// cierre vivo, que es lo único que el arriendo no puede hacer.
//
// VISTO EN ROJO (2026-12-06), con renovacionCierre a 5 s: el plazo del arriendo (15s) no cubre cuatro renovaciones del cierre (5s).
func TestElCierreRenuevaAntesDeQueCaduqueSuArriendo(t *testing.T) {
	java, err := os.ReadFile("../../fyne/android/java/eu/sytue/nativo/SesionTrabajo.java")
	if err != nil {
		t.Fatal(err)
	}
	encontrado := regexp.MustCompile(`static final long PLAZO_MS = ([0-9_]+);`).FindSubmatch(java)
	if encontrado == nil {
		t.Fatal("SesionTrabajo.java ya no declara Arriendos.PLAZO_MS")
	}
	ms, err := strconv.Atoi(strings.ReplaceAll(string(encontrado[1]), "_", ""))
	if err != nil {
		t.Fatal(err)
	}
	plazo := time.Duration(ms) * time.Millisecond
	if 4*renovacionCierre > plazo {
		t.Fatalf("el plazo del arriendo (%s) no cubre cuatro renovaciones del cierre (%s)", plazo, renovacionCierre)
	}
}
