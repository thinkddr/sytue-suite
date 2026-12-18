// SPDX-License-Identifier: Apache-2.0
//go:build linux

package ajustes

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/storage"
)

// En un aparato compartido, ana está dentro (brokerFixture) y bea salió antes con
// «Descartar»: lo suyo de esta app sigue en su carpeta, con el descarte pedido.
var (
	identidadBea = strings.Repeat("b", 64)
	ambitoBea    = storage.Scope{Tenant: "acme", Subject: "bea", Product: "notes"}
	desechoBea   = strings.Repeat("6", 32)
)

// ajenoDeBea es lo que el intermediario manda del descarte de bea: `pendientes` es lo
// que contaba su registro cuando lo pidió.
func ajenoDeBea(t *testing.T, pendientes int) desechoAjenoBroker {
	t.Helper()
	return desechoAjenoBroker{Identidad: identidadBea, Cabecera: cabeceraDe(t, ambitoBea), Desecho: desechoBea, Pendientes: &pendientes}
}

func cabeceraDe(t *testing.T, scope storage.Scope) string {
	t.Helper()
	cabecera, err := storage.EncodeScopeHeader(scope)
	if err != nil {
		t.Fatal(err)
	}
	return cabecera
}

// intermediarioCompartido contesta desechos-ajenos con `ajenos` (o lo rechaza, como uno
// anterior que no conoce la acción) y apunta cada confirmar-desecho-ajeno. El resto lo
// lleva el registro de ana (ledgerFixture).
type intermediarioCompartido struct {
	mu          sync.Mutex
	ledger      ledgerFixture
	ajenos      []desechoAjenoBroker
	anterior    bool
	listados    int
	confirmados []pedidoTrabajoBroker
}

func (b *intermediarioCompartido) respond(t *testing.T) func(string, pedidoTrabajoBroker, AccesoSesion) (string, error) {
	return func(action string, got pedidoTrabajoBroker, access AccesoSesion) (string, error) {
		b.mu.Lock()
		defer b.mu.Unlock()
		switch action {
		case "desechos-ajenos":
			b.listados++
			if b.anterior {
				return "", errors.New("SecurityException: Unknown native work operation")
			}
			raw, err := json.Marshal(access)
			if err != nil {
				t.Fatal(err)
			}
			body, err := json.Marshal(map[string]any{
				"v": 1, "account": got.Cuenta, "action": action, "access": json.RawMessage(raw),
				"scope": got.Ambito, "scope_header": cabeceraDe(t, *got.Ambito), "foreign": append([]desechoAjenoBroker{}, b.ajenos...),
			})
			if err != nil {
				t.Fatal(err)
			}
			return string(body), nil
		case "confirmar-desecho-ajeno":
			b.confirmados = append(b.confirmados, got)
			return brokerResponse(t, action, got, access, &registroTrabajoBroker{Desecho: got.Desecho, DesechoAplicado: true}), nil
		}
		return brokerResponse(t, action, got, access, b.ledger.reply(action, got)), nil
	}
}

// carpetaCompartida es lo que esta app guarda de cada persona (por ámbito) y lo que
// borra: `diario` es lo de siempre (Matrix) y `boveda` lo que solo cuenta y se borra si
// el intermediario avisa de ello (D10); `resiste` es lo que no se deja borrar, `rota` un
// fallo al borrar.
type carpetaCompartida struct {
	mu         sync.Mutex
	diario     map[storage.Scope]int
	boveda     map[storage.Scope]int
	resiste    int
	rota       error
	desechados []storage.Scope
	avisados   []bool
}

func (c *carpetaCompartida) metadatos() MetadatosTrabajoNativo {
	return MetadatosTrabajoNativo{Contar: func(scope storage.Scope, avisado bool) (int, error) {
		c.mu.Lock()
		defer c.mu.Unlock()
		if avisado {
			return c.diario[scope] + c.boveda[scope], nil
		}
		return c.diario[scope], nil
	}, Desechar: func(_ context.Context, scope storage.Scope, avisado bool) error {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.desechados = append(c.desechados, scope)
		c.avisados = append(c.avisados, avisado)
		if c.rota != nil {
			return c.rota
		}
		c.diario[scope] = c.resiste
		if avisado && c.boveda != nil {
			c.boveda[scope] = 0
		}
		return nil
	}}
}

// Al abrir la app, ana borra lo que dejó aquí la salida con «Descartar» de bea y se lo
// confirma al intermediario, una vez por ciclo; y lo suyo no lo toca. Antes se quedaba
// cifrado en esta carpeta hasta que volviera bea, quizá nunca.
//
// VISTO EN ROJO (2026-12-14): sin llamar a aplicarDesechosAjenos al preparar, «lo que
// descartó bea se quedó en esta app map[{acme ana notes}:2 {acme bea notes}:1]
// map[{acme bea notes}:3] []»; y
// buscándolo también en la preparación que repite terminar, «se buscó lo ajeno en cada
// operación 2».
func TestLaAppBorraLoQueDescartoLaSalidaDeOtraPersona(t *testing.T) {
	broker := &intermediarioCompartido{ajenos: []desechoAjenoBroker{ajenoDeBea(t, 4)}}
	work, scope, _ := nativeWorkFixtureRespuesta(t, broker.respond(t))
	carpeta := &carpetaCompartida{diario: map[storage.Scope]int{scope: 2, ambitoBea: 1}, boveda: map[storage.Scope]int{ambitoBea: 3}}
	broker.ledger.own.Pendientes = 2
	done, err := work.ArrendamientoPrivado(scope, carpeta.metadatos())(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if carpeta.diario[ambitoBea] != 0 || carpeta.boveda[ambitoBea] != 0 || len(broker.confirmados) != 1 {
		t.Fatal("lo que descartó bea se quedó en esta app", carpeta.diario, carpeta.boveda, broker.confirmados)
	}
	confirmado := broker.confirmados[0]
	if *confirmado.Ambito != ambitoBea || confirmado.Identidad != identidadBea || confirmado.Desecho != desechoBea ||
		confirmado.Pendientes == nil || *confirmado.Pendientes != 0 || confirmado.Fallo {
		t.Fatal("se confirmó otro descarte", confirmado)
	}
	if len(carpeta.desechados) != 1 || carpeta.desechados[0] != ambitoBea || !carpeta.avisados[0] || carpeta.diario[scope] != 2 {
		t.Fatal("se borró algo más que lo que descartó bea", carpeta.desechados, carpeta.diario)
	}
	done()
	if broker.listados != 1 {
		t.Fatal("se buscó lo ajeno en cada operación", broker.listados)
	}
}

// Lo de bea se borra solo hasta donde lo contaba el aviso que ella vio. Si en su carpeta
// hay más (lo escribió una app o un intermediario anteriores a D10, que no contaban la
// bóveda, o una operación que murió a medias), se borra lo de siempre y la bóveda se
// queda, igual que si volviera ella: perderla serían subidas o correos de los que nadie
// avisó. El descarte se confirma igualmente, para no volver a mirarlo en cada apertura;
// lo que queda vuelve a contar en cuanto bea abre esta app.
//
// VISTO EN ROJO (2026-12-14), borrando con el descarte avisado sin mirar el recuento:
// «se borró lo que no estaba en el aviso de bea map[{acme bea notes}:0] [true]».
func TestLoAjenoNoSeBorraMasAllaDeLoQueSeAviso(t *testing.T) {
	broker := &intermediarioCompartido{ajenos: []desechoAjenoBroker{ajenoDeBea(t, 2)}}
	work, scope, _ := nativeWorkFixtureRespuesta(t, broker.respond(t))
	carpeta := &carpetaCompartida{diario: map[storage.Scope]int{ambitoBea: 2}, boveda: map[storage.Scope]int{ambitoBea: 50}}
	done, err := work.ArrendamientoPrivado(scope, carpeta.metadatos())(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	done()
	if carpeta.boveda[ambitoBea] != 50 || !slices.Equal(carpeta.avisados, []bool{false}) {
		t.Fatal("se borró lo que no estaba en el aviso de bea", carpeta.boveda, carpeta.avisados)
	}
	if carpeta.diario[ambitoBea] != 0 || len(broker.confirmados) != 1 {
		t.Fatal("no se borró ni se confirmó lo que sí se avisó", carpeta.diario, broker.confirmados)
	}
}

// Borrar lo ajeno corre con el EX y en la primera operación de quien está dentro, así
// que no se lleva más que su presupuesto: pasado, no se empieza otro ámbito, y lo que
// queda se borra en las aperturas siguientes, al menos uno en cada una.
//
// VISTO EN ROJO (2026-12-14), sin mirar el presupuesto: «una apertura borró más de un
// ámbito ajeno sin presupuesto [{acme bea notes} {acme bea2 notes} {acme bea3 notes}]».
func TestLoAjenoNoSeLlevaMasQueSuPresupuesto(t *testing.T) {
	antes := presupuestoAjenos
	presupuestoAjenos = 0
	t.Cleanup(func() { presupuestoAjenos = antes })
	ambitos := []storage.Scope{ambitoBea, {Tenant: "acme", Subject: "bea2", Product: "notes"}, {Tenant: "acme", Subject: "bea3", Product: "notes"}}
	broker := &intermediarioCompartido{}
	carpeta := &carpetaCompartida{diario: map[storage.Scope]int{}}
	for _, ambito := range ambitos {
		pendientes := 1
		broker.ajenos = append(broker.ajenos, desechoAjenoBroker{Identidad: identidadBea, Cabecera: cabeceraDe(t, ambito), Desecho: desechoBea, Pendientes: &pendientes})
		carpeta.diario[ambito] = 1
	}
	work, scope, _ := nativeWorkFixtureRespuesta(t, broker.respond(t))
	for apertura := 1; apertura <= len(ambitos); apertura++ {
		done, err := work.ArrendamientoPrivado(scope, carpeta.metadatos())(t.Context())
		if err != nil {
			t.Fatal("lo ajeno impidió abrir la app:", err)
		}
		done()
		if len(carpeta.desechados) != apertura {
			t.Fatal("una apertura borró más de un ámbito ajeno sin presupuesto", carpeta.desechados)
		}
		// El intermediario ya no lo ofrece: está confirmado.
		broker.mu.Lock()
		broker.ajenos = broker.ajenos[1:]
		broker.mu.Unlock()
	}
	if len(broker.confirmados) != len(ambitos) || carpeta.diario[ambitos[2]] != 0 {
		t.Fatal("lo ajeno no se acabó de borrar en las aperturas siguientes", broker.confirmados, carpeta.diario)
	}
}

// Lo de bea nunca impide a ana abrir la app, y lo que no se pudo borrar no se confirma:
// el descarte sigue pedido para la próxima vez. Ni un intermediario anterior, que no
// conoce la acción, ni un fallo al borrar, ni algo que sigue ahí después.
//
// VISTO EN ROJO (2026-12-14): devolviendo desde prepararAmbito el error de
// desechos-ajenos, «lo de otra persona impidió abrir la app: intermediario anterior
// ajustes: native session work protocol is unavailable or inconsistent»; y confirmando
// sin volver a contar, «se confirmó un descarte que no borró todo: queda algo 1».
func TestLoAjenoQueNoSePuedeBorrarNiImpideAbrirNiSeConfirma(t *testing.T) {
	for _, tc := range []struct {
		nombre   string
		anterior bool
		rota     error
		resiste  int
	}{
		{nombre: "intermediario anterior", anterior: true},
		{nombre: "fallo al borrar", rota: errors.New("disco lleno")},
		{nombre: "queda algo", resiste: 1},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			broker := &intermediarioCompartido{anterior: tc.anterior, ajenos: []desechoAjenoBroker{ajenoDeBea(t, 4)}}
			work, scope, _ := nativeWorkFixtureRespuesta(t, broker.respond(t))
			carpeta := &carpetaCompartida{diario: map[storage.Scope]int{ambitoBea: 4}, rota: tc.rota, resiste: tc.resiste}
			done, err := work.ArrendamientoPrivado(scope, carpeta.metadatos())(t.Context())
			if err != nil {
				t.Fatal("lo de otra persona impidió abrir la app:", tc.nombre, err)
			}
			done()
			if len(broker.confirmados) != 0 {
				t.Fatal("se confirmó un descarte que no borró todo:", tc.nombre, len(broker.confirmados))
			}
		})
	}
}

func respuestaAjenos(t *testing.T, p pedidoTrabajoBroker, access AccesoSesion, foreign string) string {
	t.Helper()
	raw, err := json.Marshal(access)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := json.Marshal(p.Ambito)
	if err != nil {
		t.Fatal(err)
	}
	cuerpo := `{"v":1,"account":"` + p.Cuenta + `","action":"desechos-ajenos","access":` + string(raw) + `,"scope":` + string(scope) +
		`,"scope_header":"` + cabeceraDe(t, *p.Ambito) + `"`
	if foreign != "" {
		cuerpo += `,"foreign":` + foreign
	}
	return cuerpo + `}`
}

func ajenoJSON(t *testing.T, identidad string, scope storage.Scope, desecho string) string {
	t.Helper()
	pendientes := 3
	raw, err := json.Marshal(desechoAjenoBroker{Identidad: identidad, Cabecera: cabeceraDe(t, scope), Desecho: desecho, Pendientes: &pendientes})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// La app va a borrar por dueño lo que diga cada cabecera de desechos-ajenos, así que una
// lista con algo imposible no se aplica, ni en parte: lo de quien está dentro (su sujeto
// o su identidad), lo de otro producto, una cabecera que no es la canónica, un aviso mal
// formado, un repetido, más de los que manda el intermediario, o la lista donde no toca.
//
// VISTO EN ROJO (2026-12-14), quitando cada comprobación: sin el sujeto, «se aceptó lo
// de ana con otra identidad <nil>»; sin la identidad, «se aceptó la identidad de ana
// <nil>»; sin el producto, «se aceptó otro producto <nil>»; sin la cabecera canónica,
// «se aceptó una cabecera que no es la canónica <nil>»; sin los repetidos, «se aceptó un
// repetido <nil>»; sin el límite, «se aceptaron más de ocho <nil>»; sin exigir lo que
// se contó en el aviso, «se aceptó un aviso sin lo que se contó en él <nil>»; y sin su
// rango, «se aceptó un recuento negativo <nil>».
func TestLaListaDeDesechosAjenosNoTraeNadaDeQuienEstaDentro(t *testing.T) {
	p, access := brokerFixture()
	p.Permiso = strings.Repeat("4", 32)
	pedir := func(t *testing.T, accion, body string) (resultadoTrabajoBroker, error) {
		t.Helper()
		client := readyWorkBroker(func(context.Context, string, string) (string, error) { return body, nil })
		r, _, err := client.aplicar(t.Context(), accion, p)
		return r, err
	}
	bea := ajenoJSON(t, identidadBea, ambitoBea, desechoBea)
	r, err := pedir(t, "desechos-ajenos", respuestaAjenos(t, p, access, "["+bea+"]"))
	if err != nil || len(r.Ajenos) != 1 || r.Ajenos[0] != (desechoAjeno{Identidad: identidadBea, Ambito: ambitoBea, Desecho: desechoBea, Pendientes: 3}) {
		t.Fatal("no se aceptó lo de bea", r.Ajenos, err)
	}
	if r, err := pedir(t, "desechos-ajenos", respuestaAjenos(t, p, access, "[]")); err != nil || r.Ajenos == nil || len(r.Ajenos) != 0 {
		t.Fatal("no se aceptó una lista vacía", r.Ajenos, err)
	}
	ochoDeMas := make([]string, 9)
	for i := range ochoDeMas {
		ochoDeMas[i] = ajenoJSON(t, identidadBea, storage.Scope{Tenant: "acme", Subject: "bea" + strings.Repeat("x", i), Product: "notes"}, desechoBea)
	}
	desordenada := `{"identity_hash":"` + identidadBea + `","scope_header":"v1.` +
		base64.RawURLEncoding.EncodeToString([]byte(`{"product":"notes","subject":"bea","tenant":"acme"}`)) + `","discard":"` + desechoBea + `","pending":3}`
	conRecuento := func(pendientes string) string {
		return `[{"identity_hash":"` + identidadBea + `","scope_header":"` + cabeceraDe(t, ambitoBea) + `","discard":"` + desechoBea + `"` + pendientes + `}]`
	}
	for _, tc := range []struct{ motivo, foreign string }{
		{"se aceptó lo de ana con otra identidad", "[" + ajenoJSON(t, identidadBea, storage.Scope{Tenant: "otra", Subject: "ana", Product: "notes"}, desechoBea) + "]"},
		{"se aceptó la identidad de ana", "[" + ajenoJSON(t, access.Identidad, ambitoBea, desechoBea) + "]"},
		{"se aceptó otro producto", "[" + ajenoJSON(t, identidadBea, storage.Scope{Tenant: "acme", Subject: "bea", Product: "drive"}, desechoBea) + "]"},
		{"se aceptó una cabecera que no es la canónica", "[" + desordenada + "]"},
		{"se aceptó un aviso mal formado", "[" + ajenoJSON(t, identidadBea, ambitoBea, "no") + "]"},
		{"se aceptó un repetido", "[" + bea + "," + bea + "]"},
		{"se aceptaron más de ocho", "[" + strings.Join(ochoDeMas, ",") + "]"},
		{"se aceptó un campo de más", conRecuento(`,"pending":3,"extra":1`)},
		{"se aceptó un aviso sin lo que se contó en él", conRecuento(``)},
		{"se aceptó un recuento nulo", conRecuento(`,"pending":null`)},
		{"se aceptó un recuento negativo", conRecuento(`,"pending":-1`)},
		{"se aceptó un recuento imposible", conRecuento(`,"pending":1000001`)},
		{"se aceptó la respuesta sin lista", ""},
		{"se aceptó una lista nula", "null"},
	} {
		if _, err := pedir(t, "desechos-ajenos", respuestaAjenos(t, p, access, tc.foreign)); !errors.Is(err, ErrProtocoloTrabajoSesion) {
			t.Fatal(tc.motivo, err)
		}
	}
	// La lista solo la trae desechos-ajenos.
	resumen := strings.TrimSuffix(brokerResponse(t, "resumir", p, access, &registroTrabajoBroker{}), "}") + `,"foreign":[` + bea + `]}`
	if _, err := pedir(t, "resumir", resumen); !errors.Is(err, ErrProtocoloTrabajoSesion) {
		t.Fatal("se aceptó la lista en otra acción", err)
	}
}

// confirmar-desecho-ajeno solo sale con lo de otra identidad, borrado y comprobado: ni la
// de quien está dentro, ni un fallo, ni algo pendiente. Y la respuesta tiene que decir
// que el descarte quedó aplicado y a cero.
//
// VISTO EN ROJO (2026-12-14), sin comparar la identidad: «se pidió confirmar con la
// identidad de ana <nil> 1»; y aceptando cualquier recuento: «se pidió confirmar con
// algo pendiente <nil> 1».
func TestConfirmarLoAjenoExigeOtraIdentidadYNadaPendiente(t *testing.T) {
	base, access := brokerFixture()
	base.Ambito = &ambitoBea
	base.Permiso = strings.Repeat("4", 32)
	base.Identidad = identidadBea
	base.Desecho = desechoBea
	cero, uno := 0, 1
	base.Pendientes = &cero
	llamadas := 0
	client := readyWorkBroker(func(_ context.Context, accion, raw string) (string, error) {
		llamadas++
		var got pedidoTrabajoBroker
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			return "", err
		}
		return brokerResponse(t, accion, got, access, &registroTrabajoBroker{Desecho: desechoBea, DesechoAplicado: true}), nil
	})
	if _, _, err := client.aplicar(t.Context(), "confirmar-desecho-ajeno", base); err != nil || llamadas != 1 {
		t.Fatal("no se confirmó lo de bea", err)
	}
	for _, tc := range []struct {
		motivo string
		cambia func(*pedidoTrabajoBroker)
	}{
		{"se pidió confirmar con la identidad de ana", func(p *pedidoTrabajoBroker) { p.Identidad = access.Identidad }},
		{"se pidió confirmar con algo pendiente", func(p *pedidoTrabajoBroker) { p.Pendientes = &uno }},
		{"se pidió confirmar sin recuento", func(p *pedidoTrabajoBroker) { p.Pendientes = nil }},
		{"se pidió confirmar un fallo", func(p *pedidoTrabajoBroker) { p.Fallo = true }},
		{"se pidió confirmar sin aviso", func(p *pedidoTrabajoBroker) { p.Desecho = "" }},
		{"se pidió confirmar sin EX", func(p *pedidoTrabajoBroker) { p.Permiso = "" }},
		{"se pidió confirmar sin ámbito", func(p *pedidoTrabajoBroker) { p.Ambito = nil }},
	} {
		p := base
		tc.cambia(&p)
		llamadas = 0
		if _, _, err := client.aplicar(t.Context(), "confirmar-desecho-ajeno", p); !errors.Is(err, ErrProtocoloTrabajoSesion) || llamadas != 0 {
			t.Fatal(tc.motivo, err, llamadas)
		}
	}
	sinAplicar := readyWorkBroker(func(_ context.Context, accion, raw string) (string, error) {
		var got pedidoTrabajoBroker
		if err := json.Unmarshal([]byte(raw), &got); err != nil {
			return "", err
		}
		return brokerResponse(t, accion, got, access, &registroTrabajoBroker{Pendientes: 2, Incierto: true, Desecho: desechoBea}), nil
	})
	if _, _, err := sinAplicar.aplicar(t.Context(), "confirmar-desecho-ajeno", base); !errors.Is(err, ErrProtocoloTrabajoSesion) {
		t.Fatal("se dio por confirmado un descarte que el intermediario no aplicó", err)
	}
}

// Los nombres de desechos-ajenos y el límite son los mismos en el intermediario y en la
// app. Si uno cambiara en un lado, la app rechazaría la lista entera (no se aplica en
// parte) y lo descartado por otra persona se quedaría sin borrar sin que lo viera nadie.
// Es Java y no se puede importar; se lee el fuente.
//
// VISTO EN ROJO (2026-12-14), con «scope_header» renombrado en SesionProveedor.java:
// «desechos-ajenos no manda .put("scope_header", ajeno.ambito)»; con «pending»
// renombrado: «desechos-ajenos no manda .put("pending", ajeno.pendientes)»; y con
// LIMITE_AJENOS = 9 en SesionTrabajo.java: «el intermediario no tiene LIMITE_AJENOS = 8».
func TestElIntermediarioMandaLosDesechosAjenosQueLaAppLee(t *testing.T) {
	proveedor, err := os.ReadFile("../../fyne/android/java/eu/sytue/nativo/SesionProveedor.java")
	if err != nil {
		t.Fatal(err)
	}
	inicio := bytes.Index(proveedor, []byte(`case "desechos-ajenos": {`))
	if inicio < 0 {
		t.Fatal("SesionProveedor.java ya no tiene desechos-ajenos")
	}
	cuerpo := proveedor[inicio:]
	fin := bytes.Index(cuerpo, []byte("break;"))
	if fin < 0 {
		t.Fatal("desechos-ajenos no termina donde se espera")
	}
	cuerpo = cuerpo[:fin]
	campos := reflect.TypeFor[desechoAjenoBroker]()
	for campo, java := range map[string]string{"Identidad": "ajeno.identidad", "Cabecera": "ajeno.ambito", "Desecho": "ajeno.desecho", "Pendientes": "ajeno.pendientes"} {
		f, ok := campos.FieldByName(campo)
		if !ok {
			t.Fatal("desechoAjenoBroker ya no tiene", campo)
		}
		if put := `.put("` + f.Tag.Get("json") + `", ` + java + `)`; !bytes.Contains(cuerpo, []byte(put)) {
			t.Fatal("desechos-ajenos no manda", put)
		}
	}
	lista, ok := reflect.TypeFor[respuestaTrabajoBroker]().FieldByName("Ajenos")
	if !ok {
		t.Fatal("respuestaTrabajoBroker ya no tiene Ajenos")
	}
	nombre, _, _ := strings.Cut(lista.Tag.Get("json"), ",")
	if put := `respuesta.put("` + nombre + `", ajenos)`; !bytes.Contains(cuerpo, []byte(put)) {
		t.Fatal("desechos-ajenos no manda", put)
	}
	reglas, err := os.ReadFile("../../fyne/android/java/eu/sytue/nativo/SesionTrabajo.java")
	if err != nil {
		t.Fatal(err)
	}
	if limite := "LIMITE_AJENOS = " + strconv.Itoa(limiteDesechosAjenos) + ";"; !bytes.Contains(reglas, []byte(limite)) {
		t.Fatal("el intermediario no tiene", strings.TrimSuffix(limite, ";"))
	}
}
