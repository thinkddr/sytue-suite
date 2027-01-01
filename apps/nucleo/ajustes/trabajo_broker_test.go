// SPDX-License-Identifier: Apache-2.0
package ajustes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

func brokerFixture() (pedidoTrabajoBroker, AccesoSesion) {
	access := AccesoSesion{Version: 1, Identidad: strings.Repeat("a", 64), Revision: strings.Repeat("1", 32), Activo: true}
	scope := storage.Scope{Tenant: "acme", Subject: "ana", Product: "notes"}
	return pedidoTrabajoBroker{Version: 1, Cuenta: "sesion-" + strings.Repeat("2", 32), Acceso: &access, Ambito: &scope}, access
}

func kernelRequest(exclusive bool) pedidoTrabajoBroker {
	p, _ := brokerFixture()
	p.Ambito = nil
	p.Exclusiva = &exclusive
	return p
}

func brokerResponse(t *testing.T, accion string, p pedidoTrabajoBroker, access AccesoSesion, work *registroTrabajoBroker) string {
	t.Helper()
	raw, err := json.Marshal(access)
	if err != nil {
		t.Fatal(err)
	}
	cabecera := ""
	if p.Ambito != nil {
		var err error
		cabecera, err = storage.EncodeScopeHeader(*p.Ambito)
		if err != nil {
			t.Fatal(err)
		}
	}
	body, err := json.Marshal(respuestaTrabajoBroker{Version: 1, Cuenta: p.Cuenta, Accion: accion, Acceso: raw, Ambito: p.Ambito, Cabecera: cabecera, Operacion: strings.Repeat("3", 32), Permiso: strings.Repeat("4", 32), Trabajo: work})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func readyWorkBroker(reply func(context.Context, string, string) (string, error)) clienteTrabajoBroker {
	return clienteTrabajoBroker{disponible: func() (bool, error) { return true, nil }, pedir: reply}
}

func TestWorkBrokerDistinguishesKnownOldFromNewFailureWithoutFallback(t *testing.T) {
	failure := errors.New("broker unavailable")
	for _, tc := range []struct {
		name      string
		available bool
		failure   error
		native    bool
	}{{"known-old", false, nil, false}, {"new-failed", false, failure, true}, {"new-available", true, nil, true}} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := brokerFixture()
			p.Acceso = nil
			p.Ambito = nil
			calls := 0
			client := clienteTrabajoBroker{disponible: func() (bool, error) { return tc.available, tc.failure }, pedir: func(context.Context, string, string) (string, error) { calls++; return "{}", nil }}
			_, native, err := client.aplicar(t.Context(), "leer", p)
			if native != tc.native || (!tc.available && calls != 0) || (tc.available && calls != 1) {
				t.Fatal("incorrect broker/file routing", native, calls, err)
			}
			if tc.failure != nil && !errors.Is(err, failure) {
				t.Fatal("new broker failure became an old-version fallback", err)
			}
			if tc.available && !errors.Is(err, ErrProtocoloTrabajoSesion) {
				t.Fatal("malformed new response became legacy fallback", err)
			}
		})
	}
}

func TestWorkBrokerValidatesBeforeCapabilityOrTransportIO(t *testing.T) {
	for _, change := range []func(*pedidoTrabajoBroker){func(p *pedidoTrabajoBroker) { p.Cuenta = "../another-account" }, func(p *pedidoTrabajoBroker) { p.Version = 2 }, func(p *pedidoTrabajoBroker) { p.Ambito.Tenant = "" }, func(p *pedidoTrabajoBroker) { p.Ambito = nil }, func(p *pedidoTrabajoBroker) { p.Acceso.Revision = "bad" }} {
		p, _ := brokerFixture()
		change(&p)
		calls := 0
		client := clienteTrabajoBroker{disponible: func() (bool, error) { calls++; return true, nil }, pedir: func(context.Context, string, string) (string, error) { calls++; return "", nil }}
		if _, native, err := client.aplicar(t.Context(), "iniciar", p); !native || !errors.Is(err, ErrProtocoloTrabajoSesion) || calls != 0 {
			t.Fatal("invalid work routing performed native IO", calls, err)
		}
	}
}

func TestWorkBrokerRejectsWrongAccountScopeNonceOrVersion(t *testing.T) {
	for _, kind := range []string{"account", "scope", "scope-header", "nonce", "version", "action", "trailing", "unknown-field"} {
		t.Run(kind, func(t *testing.T) {
			p, access := brokerFixture()
			body := brokerResponse(t, "iniciar", p, access, &registroTrabajoBroker{Incierto: true})
			switch kind {
			case "account":
				body = strings.Replace(body, p.Cuenta, "sesion-"+strings.Repeat("9", 32), 1)
			case "scope":
				body = strings.Replace(body, `"tenant":"acme"`, `"tenant":"another"`, 1)
			case "scope-header":
				header, err := storage.EncodeScopeHeader(*p.Ambito)
				if err != nil {
					t.Fatal(err)
				}
				other := *p.Ambito
				other.Tenant = "another"
				foreign, err := storage.EncodeScopeHeader(other)
				if err != nil {
					t.Fatal(err)
				}
				body = strings.Replace(body, header, foreign, 1)
			case "nonce":
				body = strings.Replace(body, access.Revision, strings.Repeat("8", 32), 1)
			case "version":
				body = strings.Replace(body, `"v":1`, `"v":2`, 1)
			case "action":
				body = strings.Replace(body, `"action":"iniciar"`, `"action":"leer"`, 1)
			case "trailing":
				body += " {}"
			case "unknown-field":
				body = strings.TrimSuffix(body, "}") + `,"foreign":true}`
			}
			client := readyWorkBroker(func(context.Context, string, string) (string, error) { return body, nil })
			if _, native, err := client.aplicar(t.Context(), "iniciar", p); !native || err == nil {
				t.Fatal("misrouted response authorized WAL", kind, err)
			}
		})
	}
}

func TestWorkBrokerRequiresDurableDirtyAndEveryCounterFlag(t *testing.T) {
	for _, action := range []string{"iniciar", "resumir"} {
		for _, key := range []string{"pending", "dirty", "discard_applied", "all_discard_requested", "clean-begin"} {
			if action == "resumir" && key == "clean-begin" {
				continue
			}
			t.Run(action+"-"+key, func(t *testing.T) {
				p, access := brokerFixture()
				body := brokerResponse(t, action, p, access, &registroTrabajoBroker{Incierto: true})
				var envelope map[string]json.RawMessage
				if err := json.Unmarshal([]byte(body), &envelope); err != nil {
					t.Fatal(err)
				}
				var work map[string]json.RawMessage
				if err := json.Unmarshal(envelope["work"], &work); err != nil {
					t.Fatal(err)
				}
				if key == "clean-begin" {
					work["dirty"] = json.RawMessage("false")
				} else {
					delete(work, key)
				}
				raw, err := json.Marshal(work)
				if err != nil {
					t.Fatal(err)
				}
				envelope["work"] = raw
				raw, err = json.Marshal(envelope)
				if err != nil {
					t.Fatal(err)
				}
				client := readyWorkBroker(func(context.Context, string, string) (string, error) { return string(raw), nil })
				if _, native, err := client.aplicar(t.Context(), action, p); !native || !errors.Is(err, ErrProtocoloTrabajoSesion) {
					t.Fatal("missing or clean state authorized WAL IO", key, err)
				}
			})
		}
	}
}

func TestWorkBrokerBindsOperationAndFailedReportCannotBecomeZero(t *testing.T) {
	p, access := brokerFixture()
	calls := 0
	client := readyWorkBroker(func(_ context.Context, action, body string) (string, error) {
		calls++
		var got pedidoTrabajoBroker
		if err := json.Unmarshal([]byte(body), &got); err != nil {
			t.Fatal(err)
		}
		if got.Cuenta != p.Cuenta || got.Ambito == nil || *got.Ambito != *p.Ambito || got.Acceso == nil || *got.Acceso != access {
			t.Fatal("work request lost its captured routing")
		}
		decoded, err := storage.DecodeScopeHeader(got.Cabecera)
		if err != nil || decoded != *p.Ambito {
			t.Fatal("work did not reuse the canonical scope header", err)
		}
		return brokerResponse(t, action, p, access, &registroTrabajoBroker{Incierto: action == "iniciar"}), nil
	})
	result, native, err := client.aplicar(t.Context(), "iniciar", p)
	if err != nil || !native || result.Operacion == "" || result.Trabajo == nil || !result.Trabajo.Incierto {
		t.Fatal("durable work was not registered before IO", err)
	}
	p.Operacion = result.Operacion
	p.Fallo = true
	if _, native, err := client.aplicar(t.Context(), "terminar", p); !native || !errors.Is(err, ErrProtocoloTrabajoSesion) || calls != 2 {
		t.Fatal("failed pending report became zero", calls, err)
	}
}

func TestWorkBrokerCancellationIsCheckedBeforeAndAfterIPC(t *testing.T) {
	p, access := brokerFixture()
	calls := 0
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	client := readyWorkBroker(func(context.Context, string, string) (string, error) { calls++; return "", nil })
	if _, _, err := client.aplicar(ctx, "iniciar", p); !errors.Is(err, context.Canceled) || calls != 0 {
		t.Fatal("canceled work performed IPC", err, calls)
	}
	ctx, cancel = context.WithCancel(t.Context())
	defer cancel()
	client = readyWorkBroker(func(context.Context, string, string) (string, error) {
		cancel()
		return brokerResponse(t, "iniciar", p, access, &registroTrabajoBroker{Incierto: true}), nil
	})
	if _, _, err := client.aplicar(ctx, "iniciar", p); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled response admitted work", err)
	}
}

func TestWorkBrokerExclusiveProofAndCleanupAckAreNotOptional(t *testing.T) {
	for _, action := range []string{"confirmar", "confirmar-desecho"} {
		t.Run(action, func(t *testing.T) {
			p, access := brokerFixture()
			exclusive := true
			p.Exclusiva = &exclusive
			if action == "confirmar" {
				p.Ambito = nil
			} else {
				zero := 0
				p.Pendientes = &zero
				p.Desecho = strings.Repeat("5", 32)
				p.Permiso = strings.Repeat("4", 32)
			}
			body := brokerResponse(t, action, p, access, &registroTrabajoBroker{Desecho: p.Desecho})
			if action == "confirmar" {
				body = strings.Replace(body, strings.Repeat("4", 32), "", 1)
			}
			client := readyWorkBroker(func(context.Context, string, string) (string, error) { return body, nil })
			if _, native, err := client.aplicar(t.Context(), action, p); !native || !errors.Is(err, ErrProtocoloTrabajoSesion) {
				t.Fatal("missing EX proof or unapplied tombstone acknowledged", action, err)
			}
		})
	}
}

// El intermediario con D10 dice en el registro de cada ámbito si avisa de ese producto
// al salir (`counted`) y si el descarte por aplicar lo avisó en una salida que llegó a
// cerrarse (`discard_counted`). Van dentro de `work`, que las apps publicadas leen sin
// rechazar campos de más (fuera de él sí los rechazan, «unknown-field» arriba). Uno
// anterior no los manda, y sin ellos la app no cuenta ni borra lo que solo avisa uno
// nuevo. Un descarte avisado sin descarte por aplicar es una respuesta imposible.
//
// VISTO EN ROJO (2026-12-14), sin leer los dos campos: «el intermediario dijo que
// avisa y no se leyó {2 true 55555555555555555555555555555555 false false false
// false}»; y sin la comprobación: «un descarte avisado sin descarte por aplicar se dio
// por bueno».
func TestWorkBrokerReadsWhatTheBrokerWarnsAbout(t *testing.T) {
	p, access := brokerFixture()
	const desecho = "55555555555555555555555555555555"
	leer := func(work string) (EstadoTrabajoNativo, error) {
		t.Helper()
		var envelope map[string]json.RawMessage
		if err := json.Unmarshal([]byte(brokerResponse(t, "resumir", p, access, &registroTrabajoBroker{})), &envelope); err != nil {
			t.Fatal(err)
		}
		envelope["work"] = json.RawMessage(work)
		raw, err := json.Marshal(envelope)
		if err != nil {
			t.Fatal(err)
		}
		client := readyWorkBroker(func(context.Context, string, string) (string, error) { return string(raw), nil })
		r, _, err := client.aplicar(t.Context(), "resumir", p)
		if err != nil {
			return EstadoTrabajoNativo{}, err
		}
		return estadoNativo(r.Trabajo), nil
	}
	anterior, err := leer(`{"pending":2,"dirty":true,"discard":"` + desecho + `","discard_applied":false,"all_discard_requested":false}`)
	if err != nil || anterior.Avisa || anterior.DesechoAvisado {
		t.Fatal("un intermediario anterior a D10 pasó por uno que avisa", anterior, err)
	}
	nuevo, err := leer(`{"pending":2,"dirty":true,"discard":"` + desecho + `","discard_applied":false,"all_discard_requested":false,"counted":true,"discard_counted":true}`)
	if err != nil || !nuevo.Avisa || !nuevo.DesechoAvisado {
		t.Fatal("el intermediario dijo que avisa y no se leyó", nuevo, err)
	}
	for _, work := range []string{
		`{"pending":0,"dirty":false,"discard_applied":false,"all_discard_requested":false,"counted":true,"discard_counted":true}`,
		`{"pending":0,"dirty":false,"discard":"` + desecho + `","discard_applied":true,"all_discard_requested":false,"counted":true,"discard_counted":true}`,
	} {
		if _, err := leer(work); !errors.Is(err, ErrProtocoloTrabajoSesion) {
			t.Fatal("un descarte avisado sin descarte por aplicar se dio por bueno", work, err)
		}
	}
}

// Los nombres con que el intermediario de Android dice qué avisa (D10) son los que lee
// la app. Si uno cambiara en un lado, la app leería siempre false: no rompería nada,
// pero D10 quedaría apagado sin que lo viera nadie (las subidas de la bóveda no avisarían
// al salir desde otra app). Es Java y no se puede importar; se lee el fuente.
//
// VISTO EN ROJO (2026-12-14), con «counted» renombrado en SesionProveedor.java: «el
// registro de un ámbito no manda "counted" con SesionTrabajo.avisa(trabajo)».
func TestElIntermediarioMandaLoQueLaAppLeeDeD10(t *testing.T) {
	java, err := os.ReadFile("../../fyne/android/java/eu/sytue/nativo/SesionProveedor.java")
	if err != nil {
		t.Fatal(err)
	}
	inicio := bytes.Index(java, []byte("private static JSONObject registroTrabajo("))
	if inicio < 0 {
		t.Fatal("SesionProveedor.java ya no tiene registroTrabajo")
	}
	cuerpo := java[inicio:]
	fin := bytes.Index(cuerpo, []byte("\n    }\n"))
	if fin < 0 {
		t.Fatal("registroTrabajo no termina donde se espera")
	}
	cuerpo = cuerpo[:fin]
	campos := reflect.TypeFor[registroTrabajoBroker]()
	for campo, regla := range map[string]string{"Avisa": "SesionTrabajo.avisa(trabajo)", "DesechoAvisado": "SesionTrabajo.desechoAvisado(trabajo, marca)"} {
		f, ok := campos.FieldByName(campo)
		if !ok {
			t.Fatal("registroTrabajoBroker ya no tiene", campo)
		}
		nombre, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if !bytes.Contains(cuerpo, []byte(`.put("`+nombre+`", `+regla+`)`)) {
			t.Fatalf("el registro de un ámbito no manda %q con %s", nombre, regla)
		}
	}
}

// Con `runtime_enabled: false` (sesión Android aislada por app), cada app usa su testigo
// y cerrojos locales en vez de fallar con auth.work / ErrTrabajoCompartidoNoDisponible.
// Con la sesión compartida encendida (`runtime_enabled: true`), un intermediario viejo
// (versión 0) o un error cierran en falso y nunca caen a ficheros locales.
func TestEstadoTrabajoAndroidAisladoYCompartido(t *testing.T) {
	fallo := errors.New("ipc caido")
	t.Run("sesion compartida apagada usa testigo local sin broker", func(t *testing.T) {
		capacidadLlamada := false
		disp, broker, err := estadoTrabajoAndroid(
			func() (bool, error) { return false, nil },
			func() (int, error) { capacidadLlamada = true; return 0, nil },
		)
		if !disp || broker || err != nil || capacidadLlamada {
			t.Fatalf("aislado: disp=%v broker=%v err=%v capacidad=%v", disp, broker, err, capacidadLlamada)
		}
	})
	t.Run("sesion compartida encendida con broker v1", func(t *testing.T) {
		disp, broker, err := estadoTrabajoAndroid(
			func() (bool, error) { return true, nil },
			func() (int, error) { return 1, nil },
		)
		if !disp || !broker || err != nil {
			t.Fatalf("broker v1: disp=%v broker=%v err=%v", disp, broker, err)
		}
	})
	t.Run("sesion compartida encendida con broker viejo cierra en falso", func(t *testing.T) {
		disp, broker, err := estadoTrabajoAndroid(
			func() (bool, error) { return true, nil },
			func() (int, error) { return 0, nil },
		)
		if disp || !broker || err != nil {
			t.Fatalf("broker viejo: disp=%v broker=%v err=%v", disp, broker, err)
		}
	})
	t.Run("sesion compartida encendida con version desconocida cierra en falso", func(t *testing.T) {
		disp, broker, err := estadoTrabajoAndroid(
			func() (bool, error) { return true, nil },
			func() (int, error) { return 2, nil },
		)
		if disp || !broker || !errors.Is(err, ErrProtocoloTrabajoSesion) {
			t.Fatalf("version desconocida: disp=%v broker=%v err=%v", disp, broker, err)
		}
	})
	t.Run("fallo al consultar capacidad cierra en falso", func(t *testing.T) {
		disp, broker, err := estadoTrabajoAndroid(
			func() (bool, error) { return true, nil },
			func() (int, error) { return 0, fallo },
		)
		if disp || !broker || !errors.Is(err, ErrProtocoloTrabajoSesion) || !errors.Is(err, fallo) {
			t.Fatalf("fallo capacidad: disp=%v broker=%v err=%v", disp, broker, err)
		}
	})
	t.Run("fallo al consultar catalogo cierra en falso", func(t *testing.T) {
		capacidadLlamada := false
		disp, broker, err := estadoTrabajoAndroid(
			func() (bool, error) { return false, fallo },
			func() (int, error) { capacidadLlamada = true; return 1, nil },
		)
		if disp || !broker || !errors.Is(err, ErrProtocoloTrabajoSesion) || !errors.Is(err, fallo) || capacidadLlamada {
			t.Fatalf("fallo catalogo: disp=%v broker=%v err=%v capacidad=%v", disp, broker, err, capacidadLlamada)
		}
	})
	t.Run("acceso_sesion_android delega en estadoTrabajoAndroid y suelta el broker si esta apagado", func(t *testing.T) {
		fuente, err := os.ReadFile("acceso_sesion_android.go")
		if err != nil {
			t.Fatal(err)
		}
		for _, fragmento := range []string{
			"estadoTrabajoAndroid(sistema.SesionAndroidHabilitada, sistema.CapacidadTrabajoSesionAndroid)",
			"if activa, err := sistema.SesionAndroidHabilitada(); err == nil && !activa {\n\t\treturn nil, false\n\t}",
		} {
			if !bytes.Contains(fuente, []byte(fragmento)) {
				t.Fatalf("acceso_sesion_android.go no contiene %q", fragmento)
			}
		}
	})
}
