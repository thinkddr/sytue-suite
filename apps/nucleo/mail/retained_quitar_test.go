// SPDX-License-Identifier: Apache-2.0
package mail

import (
	"context"
	"errors"
	"net/http"
	"os"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/fallo"
	"git.sytue.eu/sytue/one/apps/nucleo/mail/model"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// «Quitar» no esconde lo que ya se pidió enviar. Un «Enviar» que preparó y no llegó a
// confirmar deja la fila en el diario, y el trabajador la envía a los pocos segundos:
// quitarlo de la lista solo le quitaba a la persona la forma de cancelarlo. Tampoco lo
// que pidió otro catálogo (su recibo en el relevo) ni otro dispositivo de la bóveda (su
// mensaje en el catálogo). Lo que ya está cancelado sí se quita: no va a salir.
//
// VISTO EN ROJO (2026-12-13), quitándolo sin mirar nada, como antes: «se quitó lo que
// ya estaba preparado: <nil>», «se quitó lo que pidió otro catálogo: <nil>» y «se quitó
// lo que pidió otro dispositivo de la bóveda: <nil>».
func TestQuitarNoEscondeLoQueYaSePidioEnviar(t *testing.T) {
	t.Parallel()
	zero := 0
	yaPedido := func(t *testing.T, err error, que string) {
		t.Helper()
		if !errors.Is(err, model.ErrSubmissionStarted) || fallo.Motivo(err) != "envio_empezado" {
			t.Fatalf("se quitó lo que %s: %v", que, err)
		}
	}
	t.Run("preparado sin confirmar", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		transport := &outboundTransportFixture{raw: raw}
		conRelevo(f, relevoDeRetenidos{transport, nil})
		attempt, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
		if err != nil {
			t.Fatal(err)
		}
		// La confirmación no llegó: la web la pide después de preparar, y falló.
		yaPedido(t, f.repo.DescartarRetenido(t.Context(), "held"), "ya estaba preparado")
		// Sigue donde se puede cancelar, y la lista lo da por pedido.
		scheduled, err := f.repo.Scheduled(t.Context())
		if err != nil || !slices.ContainsFunc(scheduled, func(s api.MailScheduled) bool { return s.ID == attempt.Operation }) {
			t.Fatal("no está en «Programados» para cancelarlo", scheduled, err)
		}
		values, err := f.repo.RetainedOutbounds(t.Context())
		if err != nil || len(values) != 1 || !values[0].Preparado {
			t.Fatal("la lista no lo da por pedido", values, err)
		}
		if transport.receipt.Canceled || transport.sent != 0 {
			t.Fatal("quitarlo tocó el relevo", transport.receipt, transport.sent)
		}
	})
	t.Run("pedido desde otro catálogo", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, func(op string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{Operation: op, Fingerprint: digest([]byte("otro")), States: []string{"ready"}, Generation: 1, Control: digest([]byte("suyo"))}, nil
		}})
		yaPedido(t, f.repo.DescartarRetenido(t.Context(), "held"), "pidió otro catálogo")
	})
	// Lo para el recibo del relevo, con el control del otro: ya lo registró. Lo que otro
	// dispositivo publicó y aún no registró solo lo dice el catálogo, y lo cubre
	// TestQuitarNoQuitaLoPublicadoPorOtroDispositivo.
	t.Run("pedido desde otro dispositivo de la bóveda", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, nil})
		attempt, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.repo.CommitOutbound(t.Context(), attempt); err != nil {
			t.Fatal(err)
		}
		for _, namespace := range []string{outboundNamespace, outboundReceipts} {
			if err := f.repo.cfg.Journal.Delete(f.repo.outboundOwner(), namespace, attempt.Operation); err != nil {
				t.Fatal(err)
			}
		}
		yaPedido(t, f.repo.DescartarRetenido(t.Context(), "held"), "pidió otro dispositivo de la bóveda")
	})
	t.Run("ya cancelado en el relevo", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, func(op string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{Operation: op, States: []string{"canceled"}, Canceled: true, Generation: 2, Control: digest([]byte("suyo"))}, nil
		}})
		if err := f.repo.DescartarRetenido(t.Context(), "held"); err != nil {
			t.Fatal("lo cancelado no se quita:", err)
		}
		if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 0 {
			t.Fatal("quitado, sigue en la lista", values, err)
		}
	})
}

// Lo quitado se queda quitado en todos los dispositivos y en todas las sesiones: la web
// borra su diario al cerrar sesión, así que lo que vale es el relevo. «Quitar» registra
// la operación con un control que solo tiene este dispositivo y la cancela; otro
// diario (otro dispositivo, o la misma web tras volver a entrar) lo da por resuelto y
// no lo deja enviar.
//
// VISTO EN ROJO (2026-12-13), apuntándolo solo en el diario, como antes: «el relevo no
// lo tiene cancelado: {…}» y, con eso quitado, «en otro diario vuelve a ofrecerse: […
// Preparado:false …]» y «en otro diario se preparó otra vez: <nil>».
func TestQuitarValeEnTodosLosDispositivos(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	transport := &outboundTransportFixture{raw: raw}
	relevo := relevoDeRetenidos{transport, nil}
	conRelevo(f, relevo)
	if err := f.repo.DescartarRetenido(t.Context(), "held"); err != nil {
		t.Fatal(err)
	}
	if !transport.receipt.Canceled || transport.sent != 0 {
		t.Fatalf("el relevo no lo tiene cancelado: %+v", transport.receipt)
	}
	// Repetirlo no hace nada nuevo.
	cancelado := transport.receipt
	if err := f.repo.DescartarRetenido(t.Context(), "held"); err != nil || !slices.Equal(transport.receipt.States, cancelado.States) || transport.receipt.Control != cancelado.Control {
		t.Fatal("quitarlo otra vez cambió el relevo", transport.receipt, err)
	}
	otro, _ := freshOutboundRepository(t, f, relevo)
	values, err := otro.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 || !values[0].Preparado {
		t.Fatalf("en otro diario vuelve a ofrecerse: %+v %v", values, err)
	}
	if _, err := otro.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent); !errors.Is(err, model.ErrSubmissionStarted) {
		t.Fatal("en otro diario se preparó otra vez:", err)
	}
	if err := otro.DescartarRetenido(t.Context(), "held"); err != nil {
		t.Fatal("en otro diario no se puede quitar lo que ya está quitado:", err)
	}
	if transport.sent != 0 {
		t.Fatal("salió")
	}
}

// relevoQueNoRegistra contesta al Register como services/mail cuando el remitente ya no
// es de la cuenta.
type relevoQueNoRegistra struct{ relevoDeRetenidos }

func (relevoQueNoRegistra) Register(context.Context, model.SubmissionRegistration) (model.SubmissionReceipt, error) {
	return model.SubmissionReceipt{}, &api.Error{Status: http.StatusForbidden}
}

// Si el relevo no deja registrarlo (403: el remitente ya no es de la cuenta), tampoco
// lo puede enviar nadie: se quita de este dispositivo en vez de dejar a la persona con
// un «Quitar» que falla siempre.
//
// VISTO EN ROJO (2026-12-13), con el 403 del Register como un fallo más: «no se pudo
// quitar: HTTP 403 Forbidden en »; y apuntándolo solo en el diario, como antes, «sin
// relevo se quitó».
func TestQuitarLoQueElRelevoNoDejaRegistrar(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	conRelevo(f, relevoQueNoRegistra{relevoDeRetenidos{&outboundTransportFixture{raw: raw}, nil}})
	if err := f.repo.DescartarRetenido(t.Context(), "held"); err != nil {
		t.Fatal("no se pudo quitar:", err)
	}
	if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 0 {
		t.Fatal("quitado, sigue en la lista", values, err)
	}
	// Sin relevo no se sabe nada: no se quita a ciegas.
	f, raw, _ = setupRetainedOutbound(t, "queued", "scheduled", &zero)
	conRelevo(f, relevoDeRetenidos{&outboundTransportFixture{raw: raw}, func(string) (model.SubmissionReceipt, error) {
		return model.SubmissionReceipt{}, &api.Error{Status: http.StatusServiceUnavailable}
	}})
	if err := f.repo.DescartarRetenido(t.Context(), "held"); err == nil {
		t.Fatal("sin relevo se quitó")
	}
	if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 {
		t.Fatal("sin relevo se quitó de la lista", values, err)
	}
}

// Cada retenido dice qué le pasó, con los estados que la captura trae de verdad: lo
// diferido y lo que estaba en la cola sin retener no llegó a sus destinatarios, y no
// «puede que haya salido».
//
// VISTO EN ROJO (2026-12-13), con todo lo que no se puede enviar como dudoso: «queued
// sin retener: "dudoso", se esperaba "no_llego"» y lo mismo con deferred.
func TestRetenidoDiceQueLePaso(t *testing.T) {
	t.Parallel()
	zero, one := 0, 1
	for _, caso := range []struct {
		nombre, state, hold string
		attempts            *int
		quiere              string
	}{
		{"programado", "queued", "scheduled", &zero, RetenidoEnviar},
		{"queued sin retener", "queued", "", &zero, RetenidoNoLlego},
		{"deferred", "deferred", "", &one, RetenidoNoLlego},
		{"programado ya intentado", "queued", "scheduled", &one, RetenidoNoLlego},
		{"un estado que no se conoce", "paused", "", &zero, RetenidoDudoso},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			f, _, _ := setupRetainedOutbound(t, caso.state, caso.hold, caso.attempts)
			values, err := f.repo.RetainedOutbounds(t.Context())
			if err != nil || len(values) != 1 {
				t.Fatal(values, err)
			}
			if values[0].Situacion != caso.quiere {
				t.Fatalf("%s: %q, se esperaba %q", caso.nombre, values[0].Situacion, caso.quiere)
			}
		})
	}
}

// Un asunto que no se pudo leer por un fallo pasajero se enseña vacío esa vez, pero no
// se guarda en el índice: la vez siguiente se lee.
//
// VISTO EN ROJO (2026-12-13), guardando el índice igual: «el asunto vacío se quedó en
// el índice: ""».
func TestUnAsuntoQueNoSeLeyoNoSeQuedaVacio(t *testing.T) {
	t.Parallel()
	zero := 0
	f, _, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	typ, id := sourceArchive(storage.StreamSourceRow{Kind: "mime_outbound", ID: "held"})
	mime := objectID(typ, id)
	var fallos atomic.Int32
	f.crypto.alLeer = func(l lecturaFixture) error {
		if l.Fichero && l.Objeto == mime && fallos.Add(1) == 1 {
			return errors.New("se cortó la red")
		}
		return nil
	}
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 || values[0].Subject != "" || fallos.Load() == 0 {
		t.Fatal("el fallo no se probó", values, fallos.Load(), err)
	}
	values, err = f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 || values[0].Subject != "Retained original with exact Message-ID" {
		t.Fatalf("el asunto vacío se quedó en el índice: %q %v", values[0].Subject, err)
	}
}

// Al relevo no se le pregunta otra vez lo que acaba de contestar: lo que conoce va al
// índice (no deja de ser verdad), y lo que no conoce se recuerda unos minutos. Cada
// pregunta es una transacción con FOR UPDATE en el servidor, y la lista se pide al
// cargar Mail y otra vez al abrir «Programados».
//
// VISTO EN ROJO (2026-12-13), sin recordar el 404: «se preguntó al relevo 2 veces por
// lo que nadie pidió»; sin anotar lo que conoce: «se preguntó al relevo 2 veces por lo
// que ya conoce»; y sin olvidarlo al preparar: «tras prepararlo se sigue recordando que
// nadie lo pidió».
func TestAlRelevoNoSeLePreguntaDosVeces(t *testing.T) {
	t.Parallel()
	zero := 0
	t.Run("lo que nadie pidió", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		transport := &outboundTransportFixture{raw: raw}
		conRelevo(f, relevoDeRetenidos{transport, nil})
		for range 2 {
			if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 || values[0].Preparado || values[0].SinConfirmar {
				t.Fatal(values, err)
			}
		}
		if transport.queries != 1 {
			t.Fatalf("se preguntó al relevo %d veces por lo que nadie pidió", transport.queries)
		}
		// Lo que hace este dispositivo lo olvida: después de «Enviar» se pregunta otra vez.
		if _, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent); err != nil {
			t.Fatal(err)
		}
		if f.repo.sinPedir.reciente(f.repo.retainedOutboundOperation("held")) {
			t.Fatal("tras prepararlo se sigue recordando que nadie lo pidió")
		}
	})
	t.Run("lo que ya conoce", func(t *testing.T) {
		f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
		transport := &outboundTransportFixture{raw: raw}
		conRelevo(f, relevoDeRetenidos{transport, func(op string) (model.SubmissionReceipt, error) {
			return model.SubmissionReceipt{Operation: op, States: []string{"accepted"}}, nil
		}})
		for range 2 {
			if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 || !values[0].Preparado {
				t.Fatal(values, err)
			}
		}
		if transport.queries != 1 {
			t.Fatalf("se preguntó al relevo %d veces por lo que ya conoce", transport.queries)
		}
	})
}

// Los metadatos de lo retenido se leen sin el repositorio cogido: una cuenta con años
// de envíos tiene miles de filas, y con r.mu cogido la bandeja y todo lo demás
// esperaban a que se leyeran todas.
//
// VISTO EN ROJO (2026-12-13), leyéndolos con r.mu cogido: «se leyeron los metadatos con
// el repositorio cogido».
func TestRetenidosSeLeenSinCogerElRepositorio(t *testing.T) {
	t.Parallel()
	zero := 0
	f, _, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	repo := f.repo
	typ, id := sourceArchive(storage.StreamSourceRow{Kind: "outbound", ID: "held"})
	metadatos := objectID(typ, id)
	var leidos, cogido atomic.Int32
	f.crypto.alLeer = func(l lecturaFixture) error {
		if l.Objeto == metadatos && (l.Fichero || l.Rol == "content") {
			leidos.Add(1)
			if !repo.mu.TryLock() {
				cogido.Add(1)
				return nil
			}
			repo.mu.Unlock()
		}
		return nil
	}
	if values, err := repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 {
		t.Fatal(values, err)
	}
	if leidos.Load() == 0 {
		t.Fatal("no se leyeron los metadatos")
	}
	if cogido.Load() != 0 {
		t.Fatal("se leyeron los metadatos con el repositorio cogido")
	}
}

// relevoLento contesta 404 a Receipt tras `latencia`, y cuenta las preguntas.
type relevoLento struct {
	*outboundTransportFixture
	latencia  time.Duration
	preguntas *atomic.Int64
}

func (f relevoLento) Receipt(context.Context, string) (model.SubmissionReceipt, error) {
	f.preguntas.Add(1)
	time.Sleep(f.latencia)
	return model.SubmissionReceipt{}, &api.Error{Status: http.StatusNotFound}
}

// BenchmarkRetenidosDeUnaCuentaGrande mide la primera carga de «Del servidor, sin
// enviar» (RetainedOutbounds sin índice: la de cada sesión de la web, que borra su base
// al cerrarla) en una cuenta con `filas` envíos en su historial, `pendientes` de ellos
// sin terminar. services/mail nunca borra una fila de entrega y el estado solo está
// dentro de sus metadatos. Cada viaje al almacén (Info, bajada o registro), cada
// pregunta al relevo y la pregunta a services/mail tardan `latencia`.
//
// "antes" es contra un services/mail que no sabe decir qué no estaba terminado (404, o
// esta versión sin EnviosSinTerminar): se leen los metadatos de todas las filas, un
// viaje por fila y retenidosEnVuelo a la vez. "ahora" le pregunta primero
// (soloSinTerminar) y lee solo las que lista.
//
// En el entorno de desarrollo (2026-12-13, 4 núcleos), 5.000 filas (20 pendientes) con
// 2 ms por viaje, con cada asunto leído aparte con OpenRetainedSource y con todos
// resueltos con un solo catálogo, el recibo recordado (reciboRecordado) y leídos 8 a la
// vez (fuentesDeAsuntos), una medida tras otra en la misma máquina:
//
//	        un catálogo por asunto     uno para todos
//	antes   4,39 s   5.122 viajes      2,30 s   5.080 viajes
//	ahora   3,38 s     142 viajes      0,69 s     100 viajes
//
// En las dos, 20 preguntas al relevo y una a services/mail (404 en "antes"). Otra medida
// del mismo día con cada asunto aparte, con otras compilaciones a la vez, dio 5,69 y
// 4,59 s.
//
// Los viajes de "ahora" no dependen de las filas (los mismos con 1.000): son los de los
// 20 pendientes, uno por sus metadatos y cuatro por su MIME (compromiso, Info, Info y
// bajada). El recibo ya se bajó al abrir. Con 50 ms por viaje, más cerca de la web (cada
// viaje es una llamada al anfitrión y una petición al servidor), los 5.000 metadatos de
// "antes" son unos 31 s (8 a la vez) que "ahora" ya no hace, y los de los asuntos, que
// eran unos 6 s uno tras otro (120 viajes), son unos 0,6 s.
//
// Lo que quedaba era CPU que crecía con el cuadrado de las filas: 0,64 s por carga de
// "ahora" con 5.000 (eran 2,39 s, el 72 % en OpenRetainedSource: el catálogo y el recibo
// de cada asunto), casi todo en archivosRetenidos, que resuelve la versión de cada fila
// 'outbound' con storage.AcceptedAtomicObject, y ese recorría el historial entero en
// cada llamada. Ahora busca con el índice del catálogo (storage/accepted_index.go).
// Con 5.000 filas, el 2026-12-14, en el mismo entorno y con otras compilaciones a la vez
// (dos ejecuciones que se solaparon en parte), la CPU por carga del perfil (-cpuprofile:
// lo que cuelga de RetainedOutbounds, repartido entre las seis cargas, tres de cada) y
// el tiempo por carga:
//
//	                 CPU      AcceptedAtomicObject   "ahora"   "antes"
//	recorriéndolo    0,64 s   0,47 s (74 %)          0,70 s    2,28 s
//	con el índice    0,21 s   0,06 s (27 %)          0,39 s    1,79 s
//
// Lo que queda crece con las filas, no con su cuadrado: cargar el catálogo
// (LoadAtomicCatalogFrom, 0,12 s) y comprobar la entrada de cada fila encontrada, que
// es descodificarla. Con 1.000, AcceptedAtomicObject pasó de 28 a 17 ms por carga.
//
// Importar en el fixture cuesta mucho más que leer: la importación reescribe su plan en
// el diario por cada archivo, y son dos por fila (metadatos y MIME). Con 5.000 filas,
// de 22 a 30 min según lo que se compile a la vez.
//
//	go test -tags goolm -run '^$' -bench RetenidosDeUnaCuentaGrande -benchtime 3x -timeout 90m ./mail/
//
// SYTUE_RETENIDOS_FILAS cambia las filas (múltiplo de 20; 5.000 si no está): con 1.000
// se importa en un minuto y sirve para iterar; la medida que vale es la de 5.000.
func BenchmarkRetenidosDeUnaCuentaGrande(b *testing.B) {
	const pendientes = 20
	filas := filasDeRetenidos(b, pendientes)
	const latencia = 2 * time.Millisecond
	zero, one := 0, 1
	f := setupImport(b)
	release := time.Now().UTC().Add(-time.Hour)
	f.cuentaDeEnvios()
	raw := revisionMIME(b, "Retained original with exact Message-ID")
	// setupImport ya trae uno pendiente ("held").
	for i := range filas - 1 {
		id := "envio" + strconv.Itoa(100000+i)
		if i%(filas/pendientes) == filas/pendientes-1 {
			f.ponerEnvio(id, "queued", "scheduled", &zero, release, raw)
		} else {
			f.ponerEnvio(id, "sent", "", &one, release, raw)
		}
	}
	importado := time.Now()
	f.importarFuente(b)
	b.Logf("importar %d filas: %s", filas, time.Since(importado).Round(time.Second))
	preguntas := &atomic.Int64{}
	conRelevo(f, relevoLento{&outboundTransportFixture{raw: raw}, latencia, preguntas})
	var viajes, servidor atomic.Int64
	f.crypto.alLeer = func(lecturaFixture) error {
		viajes.Add(1)
		time.Sleep(latencia)
		return nil
	}
	lista := f.sinTerminarDelServidor()
	if len(lista.IDs) != pendientes || lista.Total != int64(filas) {
		b.Fatal("el servidor del fixture no lista los pendientes", len(lista.IDs), lista.Total)
	}
	repo := f.repo
	medir := func(b *testing.B, sinTerminar func(context.Context) (model.EnviosSinTerminar, error)) {
		repo.cfg.EnviosSinTerminar = sinTerminar
		viajes.Store(0)
		preguntas.Store(0)
		servidor.Store(0)
		for b.Loop() {
			// Sin índice ni nada recordado del relevo: una sesión nueva.
			if err := repo.cfg.Journal.Delete(repo.outboundOwner(), retenidosIndiceNamespace, retenidosIndiceID); err != nil {
				b.Fatal(err)
			}
			repo.sinPedir.mu.Lock()
			repo.sinPedir.vistas = nil
			repo.sinPedir.mu.Unlock()
			values, err := repo.RetainedOutbounds(b.Context())
			if err == nil && len(values) != pendientes {
				err = errors.New("se esperaban los pendientes: " + strconv.Itoa(len(values)))
			}
			if err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(viajes.Load())/float64(b.N), "viajes/op")
		b.ReportMetric(float64(preguntas.Load())/float64(b.N), "relevo/op")
		b.ReportMetric(float64(servidor.Load())/float64(b.N), "servidor/op")
	}
	b.Run("antes", func(b *testing.B) {
		medir(b, func(context.Context) (model.EnviosSinTerminar, error) {
			servidor.Add(1)
			time.Sleep(latencia)
			return model.EnviosSinTerminar{}, &api.Error{Status: http.StatusNotFound}
		})
	})
	b.Run("ahora", func(b *testing.B) {
		medir(b, func(context.Context) (model.EnviosSinTerminar, error) {
			servidor.Add(1)
			time.Sleep(latencia)
			return lista, nil
		})
	})
}

// filasDeRetenidos es SYTUE_RETENIDOS_FILAS, o 5.000.
func filasDeRetenidos(b *testing.B, pendientes int) int {
	b.Helper()
	v := os.Getenv("SYTUE_RETENIDOS_FILAS")
	if v == "" {
		return 5000
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 || n%pendientes != 0 {
		b.Fatalf("SYTUE_RETENIDOS_FILAS=%q: un múltiplo de %d", v, pendientes)
	}
	return n
}

// «Quitar» en otro dispositivo cancela en el relevo lo que este preparó y no llegó a
// confirmar: la operación de un retenido es la misma en todos (la huella también), y
// el relevo, a la generación 2, contesta al Register de este con su recibo cancelado.
// Este lo da por cancelado y lo devuelve a Borradores, en vez de quedarse atascado en
// «Programados» como si fuera a salir.
//
// VISTO EN ROJO (2026-12-13), sin mirar si el recibo del Register está cancelado: «al
// confirmar: mail: submission control generation changed».
func TestUnEnvioQuitadoEnOtroDispositivoVuelveABorradores(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	transport := &outboundTransportFixture{raw: raw}
	relevo := relevoDeRetenidos{transport, nil}
	conRelevo(f, relevo)
	// En este dispositivo se pulsó «Enviar» y la confirmación no llegó.
	attempt, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
	if err != nil {
		t.Fatal(err)
	}
	// En otro, que no tiene nada de él, se pulsó «Quitar».
	otro, _ := freshOutboundRepository(t, f, relevo)
	if err := otro.DescartarRetenido(t.Context(), "held"); err != nil {
		t.Fatal("en el otro no se pudo quitar:", err)
	}
	if !transport.receipt.Canceled {
		t.Fatal("el relevo no lo tiene cancelado", transport.receipt)
	}
	status, err := f.repo.CommitOutbound(t.Context(), attempt)
	if err != nil {
		t.Fatal("al confirmar:", err)
	}
	if !status.Receipt.Canceled || transport.sent != 0 {
		t.Fatal("no se dio por cancelado", status, transport.sent)
	}
	if pending, err := f.repo.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Fatal("sigue pendiente", pending, err)
	}
	scheduled, err := f.repo.Scheduled(t.Context())
	if err != nil || slices.ContainsFunc(scheduled, func(s api.MailScheduled) bool { return s.ID == attempt.Operation }) {
		t.Fatal("sigue en «Programados» como si fuera a salir", scheduled, err)
	}
	drafts, _, err := f.repo.Messages(t.Context(), "drafts", "", 20)
	if err != nil || len(drafts) != 1 || drafts[0].ID != OutboundMessageID(attempt.Operation) {
		t.Fatal("no volvió a Borradores", drafts, err)
	}
}

// «Enviar» de lo que otro dispositivo quitó dice que se quitó, no que ya se pidió. La
// lista recuerda unos minutos que el relevo no lo conocía (sinPedirEnElRelevo), así
// que en ese rato aquí sigue con «Enviar»; con «Ya se pidió enviarlo» la persona lo
// daba por enviado, y no salió nunca.
//
// VISTO EN ROJO (2026-12-13), con cualquier recibo como «ya pedido»: «motivo
// "envio_empezado", se esperaba envio_quitado».
func TestEnviarLoQueOtroQuitoDiceQueSeQuito(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	transport := &outboundTransportFixture{raw: raw}
	relevo := relevoDeRetenidos{transport, nil}
	conRelevo(f, relevo)
	if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 || values[0].Preparado {
		t.Fatal(values, err)
	}
	otro, _ := freshOutboundRepository(t, f, relevo)
	if err := otro.DescartarRetenido(t.Context(), "held"); err != nil {
		t.Fatal(err)
	}
	// Aquí aún se recuerda el 404: se sigue ofreciendo.
	if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 || values[0].Preparado {
		t.Fatal("la prueba no cubre el rato en que se recuerda el 404", values, err)
	}
	_, err := f.repo.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
	if !errors.Is(err, model.ErrSubmissionStarted) || fallo.Motivo(err) != "envio_quitado" {
		t.Fatalf("motivo %q, se esperaba envio_quitado: %v", fallo.Motivo(err), err)
	}
	if pending, _ := f.repo.PendingOutbound(t.Context()); len(pending) != 0 || transport.sent != 0 {
		t.Fatal("se preparó lo quitado", pending, transport.sent)
	}
}

// Un MIME retenido roto para siempre (sus bytes no son los del recibo) no es un fallo
// pasajero: su asunto se queda vacío y el índice se guarda. Si no, en cada carga se
// volvían a leer los metadatos de todo el historial de envíos.
//
// VISTO EN ROJO (2026-12-13), con cualquier fallo al abrirlo como pasajero: «con un
// MIME roto se volvieron a leer los metadatos: 1 veces».
func TestUnMIMERotoNoDejaLaListaSinIndice(t *testing.T) {
	t.Parallel()
	zero := 0
	f, _, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	typ, id := sourceArchive(storage.StreamSourceRow{Kind: "mime_outbound", ID: "held"})
	roto := false
	for ref, file := range f.crypto.files {
		if file.request.ObjectID == objectID(typ, id) {
			file.data = slices.Clone(file.data)
			file.data[len(file.data)-1] ^= 1
			f.crypto.files[ref] = file
			roto = true
		}
	}
	if !roto {
		t.Fatal("no se encontró el MIME")
	}
	typ, id = sourceArchive(storage.StreamSourceRow{Kind: "outbound", ID: "held"})
	metadatos := objectID(typ, id)
	var leidos atomic.Int32
	f.crypto.alLeer = func(l lecturaFixture) error {
		if l.Objeto == metadatos {
			leidos.Add(1)
		}
		return nil
	}
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 1 || values[0].Subject != "" || leidos.Load() == 0 {
		t.Fatal("la prueba no cubre un MIME roto", values, leidos.Load(), err)
	}
	leidos.Store(0)
	if values, err = f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 {
		t.Fatal(values, err)
	}
	if n := leidos.Load(); n != 0 {
		t.Fatalf("con un MIME roto se volvieron a leer los metadatos: %d veces", n)
	}
}

// «Quitar» no quita lo que otro dispositivo de la bóveda ya publicó para enviarlo y aún
// no ha registrado en el relevo: solo el catálogo lo dice (su mensaje está ahí), y el
// relevo todavía no lo conoce.
//
// VISTO EN ROJO (2026-12-13), sin mirar el catálogo: «se quitó lo que otro dispositivo
// ya había publicado: <nil>».
func TestQuitarNoQuitaLoPublicadoPorOtroDispositivo(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	transport := &outboundTransportFixture{raw: raw}
	relevo := relevoDeRetenidos{transport, nil}
	conRelevo(f, relevo)
	otro, _ := freshOutboundRepository(t, f, relevo)
	attempt, err := otro.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
	if err != nil {
		t.Fatal(err)
	}
	// El otro publica el mensaje (el primer paso de CommitOutbound) y se corta antes de
	// registrarlo en el relevo.
	err = otro.run(t.Context(), true, func(ctx context.Context, s storage.AtomicCatalogSnapshot) error {
		work, err := otro.loadOutbound(attempt.Operation)
		if err != nil {
			return err
		}
		return otro.publishQueueOutbound(ctx, s, &work)
	})
	if err != nil || transport.receipt.Operation != "" {
		t.Fatal("la prueba no cubre lo publicado y sin registrar", transport.receipt, err)
	}
	err = f.repo.DescartarRetenido(t.Context(), "held")
	if !errors.Is(err, model.ErrSubmissionStarted) || fallo.Motivo(err) != "envio_empezado" {
		t.Fatal("se quitó lo que otro dispositivo ya había publicado:", err)
	}
	if transport.receipt.Operation != "" {
		t.Fatal("quitarlo tocó el relevo", transport.receipt)
	}
}

// relevoQueNoCancela contesta 503 a los primeros `fallos` Control.
type relevoQueNoCancela struct {
	relevoDeRetenidos
	fallos *int
}

func (f relevoQueNoCancela) Control(ctx context.Context, change model.SubmissionControlChange) (model.SubmissionReceipt, error) {
	if *f.fallos > 0 {
		*f.fallos--
		return model.SubmissionReceipt{}, &api.Error{Status: http.StatusServiceUnavailable}
	}
	return f.relevoDeRetenidos.Control(ctx, change)
}

// Un «Quitar» que registró la operación y no pudo cancelarla se termina en la próxima
// carga de la lista. Mientras no, otro dispositivo que lo tenía preparado sin confirmar
// no puede registrar su control y su envío se queda atascado; con la cancelación lo da
// por cancelado y vuelve a Borradores.
//
// VISTO EN ROJO (2026-12-13), sin terminarlo al cargar: «el quitar a medias sigue sin
// cancelar: {… Generation:1 …}».
func TestUnQuitarAMediasSeTerminaAlCargar(t *testing.T) {
	t.Parallel()
	zero := 0
	f, raw, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	transport := &outboundTransportFixture{raw: raw}
	fallos := 1
	relevo := relevoQueNoCancela{relevoDeRetenidos{transport, nil}, &fallos}
	conRelevo(f, relevo)
	otro, _ := freshOutboundRepository(t, f, relevo)
	attempt, err := otro.PrepareRetainedOutbound(t.Context(), "held", model.SMTPConsent)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.repo.DescartarRetenido(t.Context(), "held"); err != nil {
		t.Fatal(err)
	}
	if transport.receipt.Canceled || transport.receipt.Generation != 1 || fallos != 0 {
		t.Fatal("la prueba no cubre un quitar a medias", transport.receipt)
	}
	// El otro no puede confirmar: el relevo tiene el control de este.
	if _, err := otro.CommitOutbound(t.Context(), attempt); err == nil {
		t.Fatal("el otro confirmó con el control de este")
	}
	if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 0 {
		t.Fatal("quitado, sigue en la lista", values, err)
	}
	if !transport.receipt.Canceled {
		t.Fatalf("el quitar a medias sigue sin cancelar: %+v", transport.receipt)
	}
	status, err := otro.CommitOutbound(t.Context(), attempt)
	if err != nil || !status.Receipt.Canceled || transport.sent != 0 {
		t.Fatal("el otro sigue atascado", status, err)
	}
	if pending, err := otro.PendingOutbound(t.Context()); err != nil || len(pending) != 0 {
		t.Fatal("el otro sigue con trabajo pendiente", pending, err)
	}
}

// relevoQueEspera contesta 404 a Receipt, y cada llamada espera (como mucho `espera`)
// a que haya `juntas` a la vez.
type relevoQueEspera struct {
	*outboundTransportFixture
	juntas   int32
	espera   time.Duration
	enCurso  *atomic.Int32
	maximo   *atomic.Int32
	llamadas *atomic.Int32
}

func (f relevoQueEspera) Receipt(context.Context, string) (model.SubmissionReceipt, error) {
	f.llamadas.Add(1)
	ahora := f.enCurso.Add(1)
	defer f.enCurso.Add(-1)
	for {
		if m := f.maximo.Load(); ahora <= m || f.maximo.CompareAndSwap(m, ahora) {
			break
		}
	}
	limite := time.Now().Add(f.espera)
	for f.enCurso.Load() < f.juntas && time.Now().Before(limite) {
		time.Sleep(time.Millisecond)
	}
	return model.SubmissionReceipt{}, &api.Error{Status: http.StatusNotFound}
}

// Al relevo se le pregunta por lo retenido sin resolver a la vez, no uno tras otro:
// cada pregunta es un viaje al servidor, y desde esta rama se pregunta también por lo
// que no se puede enviar.
//
// VISTO EN ROJO (2026-12-13), preguntando uno tras otro: «nunca hubo dos preguntas a
// la vez: 1».
func TestAlRelevoSeLePreguntaALaVez(t *testing.T) {
	t.Parallel()
	zero, one := 0, 1
	f := setupImport(t)
	release := time.Now().UTC().Add(-time.Hour)
	f.cuentaDeEnvios()
	raw := revisionMIME(t, "Retained original with exact Message-ID")
	f.ponerEnvio("held", "queued", "scheduled", &zero, release, raw)
	f.ponerEnvio("held2", "deferred", "", &one, release, raw)
	f.importarFuente(t)
	relevo := relevoQueEspera{&outboundTransportFixture{raw: raw}, 2, 2 * time.Second, &atomic.Int32{}, &atomic.Int32{}, &atomic.Int32{}}
	conRelevo(f, relevo)
	values, err := f.repo.RetainedOutbounds(t.Context())
	if err != nil || len(values) != 2 || relevo.llamadas.Load() != 2 {
		t.Fatal("la prueba no pregunta por los dos", values, relevo.llamadas.Load(), err)
	}
	if n := relevo.maximo.Load(); n < 2 {
		t.Fatalf("nunca hubo dos preguntas a la vez: %d", n)
	}
}

// Los metadatos de un envío retenido se leen con un solo viaje al almacén: bajarlos ya
// dice su tamaño, y su SHA-256 está en el recibo. Antes se pedía además su Info, el
// doble de viajes por cada fila del historial de envíos.
//
// VISTO EN ROJO (2026-12-13), leyéndolos con readDocument: «2 viajes por los metadatos
// de un envío, se esperaba 1».
func TestLosMetadatosDeUnRetenidoSonUnViaje(t *testing.T) {
	t.Parallel()
	zero := 0
	f, _, _ := setupRetainedOutbound(t, "queued", "scheduled", &zero)
	typ, id := sourceArchive(storage.StreamSourceRow{Kind: "outbound", ID: "held"})
	metadatos := objectID(typ, id)
	var viajes atomic.Int32
	f.crypto.alLeer = func(l lecturaFixture) error {
		if l.Objeto == metadatos {
			viajes.Add(1)
		}
		return nil
	}
	if values, err := f.repo.RetainedOutbounds(t.Context()); err != nil || len(values) != 1 {
		t.Fatal(values, err)
	}
	if n := viajes.Load(); n != 1 {
		t.Fatalf("%d viajes por los metadatos de un envío, se esperaba 1", n)
	}
}
