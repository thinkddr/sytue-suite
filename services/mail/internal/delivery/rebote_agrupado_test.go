// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/store"
)

// emisorQueNoSeLlama falla la prueba si alguien intenta entregar.
type emisorQueNoSeLlama struct{ t *testing.T }

func (e emisorQueNoSeLlama) Send(context.Context, string, []string, io.Reader) (bool, error) {
	e.t.Error("la fila que ya rebotó y esperaba para avisar se vuelve a entregar")
	return false, nil
}

// Un mensaje a varios dominios que lo rechazan da UN aviso de no entrega (D22): la
// fila que rebota se lleva las hermanas que rebotaron por lo mismo y esperaban
// (Store.Rebotar), y el aviso las nombra a todas, con el motivo de cada dominio en
// el texto y una entrada «failed» por dirección en la parte que leen los
// programas. Antes eran un aviso por fila, iguales salvo la dirección.
//
// VISTO EN ROJO (2026-12-14), sin pasar r.Hermanas al aviso en bounce: «el aviso
// nombra 0 filas hermanas; quiero 1».
func TestUnRebotePorMensajeNombraLasHermanasQueRebotaron(t *testing.T) {
	ultimo := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	hermana := domain.OutboundMessage{
		ID: uuid.New(), Recipients: []string{"eva@otro.example.test"}, Attempts: 2, UpdatedAt: ultimo,
		LastError: "SMTP error 550: no such user here",
	}
	cola := &colaQueRecuerda{rebote: store.ReboteAgrupado{Resultado: store.ReboteAvisa, Hermanas: []domain.OutboundMessage{hermana}}}
	q, avisos := workerConCola(cola, emisorQueContesta{permanente: true, err: rechazo550}, QueueConfig{})
	fila := filaDeAna(time.Minute, 0)
	fila.Subject = "Acta"
	q.deliver(context.Background(), fila)

	if len(cola.rebotadas) != 1 || cola.rebotadas[0].causa != "rechazo" {
		t.Fatalf("el rechazo no se cierra con su causa: %+v", cola.rebotadas)
	}
	if len(*avisos) != 1 || len((*avisos)[0].otras) != 1 {
		n := -1
		if len(*avisos) == 1 {
			n = len((*avisos)[0].otras)
		}
		t.Fatalf("el aviso nombra %d filas hermanas; quiero 1 (%d avisos)", n, len(*avisos))
	}
	a := (*avisos)[0]
	raw := buildBounceNotice(fila, a, "mx.acme.sytue.eu", ultimo.Add(time.Minute))
	texto := enUnaLinea(textoParaLaPersona(raw))
	for _, quiero := range []string{
		enUnaLinea(a.t("rechazo")),
		"bea@example.test, eva@otro.example.test",
		"otro.example.test: SMTP error 550: no such user here",
	} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el aviso agrupado no dice %q:\n%s", quiero, texto)
		}
	}
	bloques := informe(t, raw)
	if len(bloques) != 3 {
		t.Fatalf("la parte message/delivery-status tiene %d bloques; quiero 3:\n%s", len(bloques), raw)
	}
	for _, d := range bloques[1:] {
		if d["Action"] != "failed" || !strings.HasPrefix(d["Status"], "5.") || d["Will-Retry-Until"] != "" {
			t.Errorf("%s: Action %q, Status %q, Will-Retry-Until %q; quiero failed, 5.x.x y nada",
				d["Final-Recipient"], d["Action"], d["Status"], d["Will-Retry-Until"])
		}
	}
	if got := bloques[2]["Last-Attempt-Date"]; got != fechaRFC(ultimo) {
		t.Errorf("Last-Attempt-Date de la hermana = %q; quiero %q", got, fechaRFC(ultimo))
	}
}

// Una fila que rebota mientras una hermana se está entregando espera a ella, y no
// avisa todavía: su aviso lo dará ella misma al volver, o la hermana, si rebota
// también. Y si al volver ya la cerró una hermana, tampoco: ya va en su aviso.
//
// VISTO EN ROJO (2026-12-14), sin el return del caso ReboteEspera en bounce: «el
// rebote que espera avisa ya (1 avisos)».
func TestUnReboteQueEsperaNoAvisaTodavia(t *testing.T) {
	for _, r := range []store.ResultadoDelRebote{store.ReboteEspera, store.ReboteYaAvisado} {
		cola := &colaQueRecuerda{rebote: store.ReboteAgrupado{Resultado: r}}
		q, avisos := workerConCola(cola, emisorQueContesta{permanente: true, err: rechazo550}, QueueConfig{})
		q.deliver(context.Background(), filaDeAna(time.Minute, 0))
		if len(cola.rebotadas) != 1 {
			t.Fatalf("resultado %d: el rebote no se apunta: %+v", r, cola.rebotadas)
		}
		if len(*avisos) != 0 {
			t.Fatalf("resultado %d: el rebote que espera avisa ya (%d avisos)", r, len(*avisos))
		}
	}
}

// La fila que ya rebotó y esperaba para avisar (bounce_pending) no se vuelve a
// entregar: el destino ya la rechazó, o su plazo ya venció. Vuelve a rebotar con la
// causa que guardó y con el motivo que dejó en last_error, y su aviso dice lo que
// pasó: que la rechazó el destino, aunque sus respuestas ya no estén. Por el
// barrido igual, y aunque se haya quedado a medias las veces de una envenenada: su
// causa es la que guardó.
//
// VISTO EN ROJO (2026-12-14), sin la rama de bounce_pending en deliver: «la fila que
// ya rebotó y esperaba para avisar se vuelve a entregar»; y sin la de cerrarRecogida:
// «el barrido la rebota como envenenado; quiero rechazo».
func TestLaFilaQueEsperabaNoSeVuelveAEntregar(t *testing.T) {
	fila := filaDeAna(time.Hour, 3)
	fila.BouncePending = "rechazo"
	fila.LastError = "todos los MX fallaron: SMTP error 550: unknown recipient"
	fila.Attempts = 2

	cola := &colaQueRecuerda{}
	q, avisos := workerConCola(cola, emisorQueNoSeLlama{t}, QueueConfig{MaxRecoveries: 3})
	q.deliver(context.Background(), fila)
	if len(cola.rebotadas) != 1 || cola.rebotadas[0].causa != "rechazo" || cola.rebotadas[0].motivo != fila.LastError {
		t.Fatalf("la fila que esperaba no rebota con su causa y su motivo: %+v", cola.rebotadas)
	}
	if len(*avisos) != 1 {
		t.Fatalf("la fila que esperaba no avisa: %d avisos", len(*avisos))
	}
	a := (*avisos)[0]
	texto := enUnaLinea(textoParaLaPersona(buildBounceNotice(fila, a, "mx.acme.sytue.eu", time.Now())))
	for _, quiero := range []string{enUnaLinea(a.t("rechazo")), "SMTP error 550: unknown recipient", a.t("etiqueta.intentos") + ": 3"} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el aviso de la fila que esperaba no dice %q:\n%s", quiero, texto)
		}
	}

	cola = &colaQueRecuerda{recogidas: []domain.OutboundMessage{fila}}
	q, _ = workerConCola(cola, emisorQueNoSeLlama{t}, QueueConfig{MaxRecoveries: 3})
	q.recuperarColgadas(context.Background())
	if len(cola.rebotadas) != 1 || cola.rebotadas[0].causa != "rechazo" {
		causa := ""
		if len(cola.rebotadas) == 1 {
			causa = cola.rebotadas[0].causa
		}
		t.Fatalf("el barrido la rebota como %s; quiero rechazo (%d rebotadas, %d aplazadas)", causa, len(cola.rebotadas), len(cola.diferidas))
	}
}

// La causa que una fila guarda mientras espera (bounce_pending) vuelve a ser la del
// aviso, y solo se juntan las de la misma. Un rechazo del destino y un fallo nuestro
// (el .eml que ya no está) son causas distintas: su texto no es el mismo. Una clave
// que no se conoce se avisa como un fallo.
//
// VISTO EN ROJO (2026-12-14), con claveDelRebote sin mirar rechazoDelDestino: la
// clave «rechazo» vuelve como «fallo».
func TestLasCausasDelReboteVanYVuelven(t *testing.T) {
	t.Parallel()
	for _, c := range causasDelRebote {
		if got := claveDelRebote(avisoPendiente(domain.OutboundMessage{BouncePending: c.clave})); got != c.clave {
			t.Errorf("la clave %q vuelve como %q", c.clave, got)
		}
	}
	conRespuesta := aviso{causa: avisoRechazo, respuestas: conLaMismaRespuesta([]string{"bea@example.test"}, rechazo550)}
	if got := claveDelRebote(conRespuesta); got != "rechazo" {
		t.Errorf("un rechazo con respuesta del destino se guarda como %q", got)
	}
	if got := claveDelRebote(aviso{causa: avisoRechazo, motivo: motivoSinCopiaBase}); got != "fallo" {
		t.Errorf("un fallo nuestro se guarda como %q", got)
	}
	if a := avisoPendiente(domain.OutboundMessage{BouncePending: "de otra versión"}); a.causa != avisoRechazo || a.rechazoDelDestino {
		t.Errorf("una clave que no se conoce se avisa como %+v; quiero un fallo", a)
	}
}

// Al pasar a la bóveda, lo pendiente de un mismo mensaje da un aviso, no uno por
// fila (D22). Sin copia en Enviados no se sabe de qué mensaje es, y cada fila va
// sola. Una fila que ya había rebotado por otra cosa y esperaba para avisar lleva
// su causa, no la de la bóveda, y va aparte.
//
// VISTO EN ROJO (2026-12-14), con gruposAntesDeLaBoveda poniendo cada fila en su
// grupo: «5 grupos; quiero 4».
func TestAntesDeLaBovedaUnAvisoPorMensaje(t *testing.T) {
	mensaje := uuid.New()
	fila := func(destino, lastError string) domain.OutboundMessage {
		f := filaDeAna(time.Hour, 0)
		f.MessageID, f.Recipients, f.LastError, f.Attempts = mensaje, []string{destino}, lastError, 3
		return f
	}
	a1 := fila("bea@example.test", "todos los MX fallaron: SMTP error 451: greylisted")
	a2 := fila("eva@otro.example.test", "SMTP error 452: mailbox over quota")
	a3 := fila("fil@tercero.example.test", "SMTP error 550: no such user here")
	a3.BouncePending = "rechazo"
	b1, b2 := filaDeAna(time.Hour, 0), filaDeAna(time.Hour, 0)
	b1.MessageID, b2.MessageID = uuid.Nil, uuid.Nil

	grupos := gruposAntesDeLaBoveda([]domain.OutboundMessage{a1, b1, a2, a3, b2})
	if len(grupos) != 4 {
		t.Fatalf("%d grupos; quiero 4 (el mensaje, cada fila sin copia y la que esperaba por otra cosa)", len(grupos))
	}
	ids := func(g []filaQueRebota) (out []uuid.UUID) {
		for _, f := range g {
			out = append(out, f.it.ID)
		}
		return out
	}
	for i, quiero := range [][]uuid.UUID{{a1.ID, a2.ID}, {b1.ID}, {a3.ID}, {b2.ID}} {
		if got := ids(grupos[i]); !slices.Equal(got, quiero) {
			t.Fatalf("grupo %d: %v; quiero %v", i, got, quiero)
		}
	}
	if c := grupos[2][0].a; c.causa != avisoRechazo || !c.rechazoDelDestino {
		t.Fatalf("la que esperaba se avisa como %+v; quiero el rechazo que guardó", c)
	}

	cola := &colaQueRecuerda{}
	q, avisos := workerConCola(cola, nil, QueueConfig{})
	q.cerrarGrupoAntesDeLaBoveda(context.Background(), grupos[0])
	if len(cola.rebotadas) != 2 || len(*avisos) != 1 {
		t.Fatalf("el mensaje cierra %d filas con %d avisos; quiero 2 con 1", len(cola.rebotadas), len(*avisos))
	}
	a := (*avisos)[0]
	if a.causa != avisoBovedaRemitente || len(a.otras) != 1 || a.otras[0].ID != a2.ID || a.otras[0].Attempts != 4 {
		t.Fatalf("el aviso no nombra a la hermana con el intento que la cierra: %+v", a)
	}
	texto := enUnaLinea(textoParaLaPersona(buildBounceNotice(a1, a, "mx.acme.sytue.eu", time.Now())))
	for _, quiero := range []string{"bea@example.test, eva@otro.example.test", "example.test: SMTP error 451: greylisted", "otro.example.test: SMTP error 452: mailbox over quota"} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el aviso de la bóveda no dice %q:\n%s", quiero, texto)
		}
	}
}

// Al pasar a la bóveda, una fila que esperaba para avisar puede cerrarla antes una
// hermana del mismo mensaje que ClaimDue reclamó a la vez, y nombrarla en su aviso
// (store.Store.Rebotar). La bóveda no la vuelve a nombrar: el aviso del grupo sale
// de las que sí cierra, con la primera de ellas delante, y si no cierra ninguna, no
// sale.
//
// VISTO EN ROJO (2026-12-14), avisando también de la que RebotarReclamada no cerró:
// «el aviso de la bóveda nombra a una fila que ya avisó una hermana:
// [bea@example.test eva@otro.example.test fil@tercero.example.test]».
func TestAntesDeLaBovedaNoAvisaDeLoQueYaCerroUnaHermana(t *testing.T) {
	mensaje := uuid.New()
	fila := func(destino string) filaQueRebota {
		f := filaDeAna(time.Hour, 0)
		f.MessageID, f.Recipients, f.LastError, f.BouncePending = mensaje, []string{destino}, "SMTP error 550: no such user here", "rechazo"
		return filaQueRebota{it: f, a: avisoPendiente(f)}
	}
	yaCerrada, a2, a3 := fila("bea@example.test"), fila("eva@otro.example.test"), fila("fil@tercero.example.test")

	// nombradas son las direcciones de cada aviso: las de la fila que avisa y las de
	// sus hermanas.
	var nombradas [][]string
	cerrar := func(grupo ...filaQueRebota) {
		cola := &colaQueRecuerda{cerradasPorOtra: map[uuid.UUID]bool{yaCerrada.it.ID: true}}
		q, _ := workerConCola(cola, nil, QueueConfig{})
		nombradas = nil
		q.avisar = func(_ context.Context, it domain.OutboundMessage, a aviso) error {
			dirs := slices.Clone(it.Recipients)
			for _, h := range a.otras {
				dirs = append(dirs, h.Recipients...)
			}
			nombradas = append(nombradas, dirs)
			return nil
		}
		q.cerrarGrupoAntesDeLaBoveda(context.Background(), grupo)
	}

	cerrar(yaCerrada, a2, a3)
	if len(nombradas) != 1 {
		t.Fatalf("%d avisos; quiero 1", len(nombradas))
	}
	if slices.Contains(nombradas[0], "bea@example.test") {
		t.Fatalf("el aviso de la bóveda nombra a una fila que ya avisó una hermana: %v", nombradas[0])
	}
	if !slices.Equal(nombradas[0], []string{"eva@otro.example.test", "fil@tercero.example.test"}) {
		t.Fatalf("el aviso nombra %v; quiero las dos que cierra la bóveda", nombradas[0])
	}

	cerrar(yaCerrada)
	if len(nombradas) != 0 {
		t.Fatalf("sin cerrar ninguna, la bóveda avisa: %v", nombradas)
	}
}

// Lo que este servidor escribe en last_error en castellano para quien opera no sale
// en el aviso, que ya cuenta qué pasó en el idioma de quien lo lee: tampoco el de
// la fila que esperó para avisar (su last_error es ya ese motivo) ni el de sus
// hermanas. Y de las cerradas sin intentar (bóveda, envenenadas), ni su fecha de
// último intento, como la fila del aviso.
//
// VISTO EN ROJO (2026-12-14), con sinMotivoPropio devolviendo el last_error tal cual:
// «el aviso dice el motivo que el servidor escribe para quien opera» y no dice
// «example.test: SMTP error 451: greylisted». Y sin la excepción en las hermanas del
// informe: «Last-Attempt-Date de la hermana envenenada = "Mon, 14 Dec 2026 08:00:00
// +0000"; quiero ninguna».
func TestElAvisoAgrupadoNoEnseñaElMotivoQueEscribeElServidor(t *testing.T) {
	t.Parallel()
	encolado := time.Date(2026, 12, 14, 5, 0, 0, 0, time.UTC)
	it := domain.OutboundMessage{
		From: "ana@acme.sytue.eu", Recipients: []string{"bea@example.test"}, Subject: "Acta",
		CreatedAt: encolado, Attempts: 4, Recoveries: 3, BouncePending: "envenenado",
		LastError: motivoEnvenenada(domain.OutboundMessage{Recoveries: 3, LastError: "todos los MX fallaron: SMTP error 451: greylisted"}),
	}
	hermana := domain.OutboundMessage{
		ID: uuid.New(), Recipients: []string{"eva@otro.example.test"}, Attempts: 5, UpdatedAt: encolado.Add(3 * time.Hour),
		LastError: motivoEnvenenada(domain.OutboundMessage{Recoveries: 3, LastError: "SMTP error 452: mailbox over quota"}),
	}
	a := avisoPendiente(it)
	a.otras = []domain.OutboundMessage{hermana}
	raw := buildBounceNotice(it, a, "mx.acme.sytue.eu", encolado.Add(4*time.Hour))
	texto := enUnaLinea(textoParaLaPersona(raw))
	if strings.Contains(texto, motivoEnvenenadaInicio) {
		t.Errorf("el aviso dice el motivo que el servidor escribe para quien opera:\n%s", texto)
	}
	for _, quiero := range []string{"example.test: SMTP error 451: greylisted", "otro.example.test: SMTP error 452: mailbox over quota"} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el aviso no dice %q:\n%s", quiero, texto)
		}
	}
	bloques := informe(t, raw)
	if len(bloques) != 3 {
		t.Fatalf("la parte message/delivery-status tiene %d bloques; quiero 3", len(bloques))
	}
	if got := bloques[2]["Last-Attempt-Date"]; got != "" {
		t.Errorf("Last-Attempt-Date de la hermana envenenada = %q; quiero ninguna", got)
	}
	if bloques[2]["Action"] != "failed" || bloques[2]["Status"] != "5.3.0" {
		t.Errorf("la hermana envenenada: Action %q, Status %q; quiero failed y 5.3.0", bloques[2]["Action"], bloques[2]["Status"])
	}

	casos := map[string]string{
		motivoBoveda(domain.OutboundMessage{LastError: "SMTP error 451: greylisted"}): "SMTP error 451: greylisted",
		motivoBoveda(domain.OutboundMessage{}):                                        "",
		motivoEnvenenada(domain.OutboundMessage{Recoveries: 12}):                      "",
		motivoColgadaBase + "; antes: SMTP error 451: greylisted":                     motivoColgadaBase + "; antes: SMTP error 451: greylisted",
		"la entrega se quedó a medias muchas veces y se ha dejado de intentar":        "la entrega se quedó a medias muchas veces y se ha dejado de intentar",
		"SMTP error 550: no such user here":                                           "SMTP error 550: no such user here",
	}
	for entrada, quiero := range casos {
		if got := sinMotivoPropio(entrada); got != quiero {
			t.Errorf("sinMotivoPropio(%q) = %q; quiero %q", entrada, got, quiero)
		}
	}
}
