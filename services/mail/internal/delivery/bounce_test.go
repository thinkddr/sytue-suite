// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"bytes"
	"strings"
	"testing"
	"time"

	gosmtp "github.com/emersion/go-smtp"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/services/mail/internal/domain"
	"git.sytue.eu/sytue/one/services/mail/internal/mime"
)

// rechazo550 es lo que contesta un servidor que no conoce al destinatario.
var rechazo550 = &gosmtp.SMTPError{Code: 550, EnhancedCode: gosmtp.EnhancedCode{5, 1, 1}, Message: "unknown recipient"}

// El aviso de no-entrega tiene que ser un correo DE VERDAD: si el parser no lo
// entiende, el sobre entra con asunto vacío y quien lo recibe ve una fila en
// blanco justo cuando hay que leerla. Y una cabecera partida por un asunto con
// salto de línea sería inyección de cabeceras con datos del propio usuario.
func TestAvisoDeNoEntregaEsUnCorreoValido(t *testing.T) {
	t.Parallel()
	it := domain.OutboundMessage{
		ID:         uuid.New(),
		From:       "ana@corporate.sytue.eu",
		Recipients: []string{"cliente@ejemplo.eu", "otro@ejemplo.eu"},
		Subject:    "Presupuesto Q3",
		Attempts:   4,
	}
	a := aviso{causa: avisoRechazo, motivo: "550 5.1.1 unknown recipient", respuestas: conLaMismaRespuesta(it.Recipients, rechazo550)}
	raw := buildBounceNotice(it, a, "mx.sytue.eu", time.Date(2026, 8, 15, 9, 0, 0, 0, time.UTC))

	parsed, err := mime.Parse(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("el aviso no es MIME válido: %v", err)
	}
	if got := parsed.Envelope.Subject; got != "No se ha podido entregar: Presupuesto Q3" {
		t.Errorf("asunto = %q", got)
	}
	if !strings.HasPrefix(parsed.Envelope.FromAddr, "mailer-daemon@") {
		t.Errorf("remitente = %q, quiero el daemon", parsed.Envelope.FromAddr)
	}
	// El motivo y los destinatarios van EN EL TEXTO PARA LA PERSONA: sin ellos el
	// aviso dice que algo falló y no qué, que es tan inútil como no avisar. Se buscan
	// solo ahí: la parte para las máquinas (message/delivery-status) también los
	// nombra, y buscando en el .eml entero la prueba pasaba sin ellos en el texto.
	//
	// VISTO EN ROJO (2026-12-07), quitando a mano de textoDelAviso las líneas
	// «Destinatarios:» (hoy «Direcciones:») y «Motivo:»: el texto para la persona no
	// menciona «550 5.1.1 unknown recipient» (ni a cliente@ ni a otro@).
	texto := textoParaLaPersona(raw)
	for _, quiero := range []string{"550 5.1.1 unknown recipient", "cliente@ejemplo.eu", "otro@ejemplo.eu"} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el texto para la persona no menciona %q", quiero)
		}
	}
	// RFC 3834: sin estas marcas, la respuesta de vacaciones del propio buzón
	// podría contestarle al daemon.
	if !strings.Contains(string(raw), "Auto-Submitted: auto-replied") {
		t.Error("falta Auto-Submitted: un aviso automático sin marcar puede montar un bucle")
	}
}

func TestUnAsuntoConSaltoDeLineaNoParteLaCabecera(t *testing.T) {
	t.Parallel()
	it := domain.OutboundMessage{
		From:       "ana@corporate.sytue.eu",
		Recipients: []string{"x@ejemplo.eu"},
		Subject:    "Hola\r\nBcc: victima@ejemplo.eu",
	}
	raw := buildBounceNotice(it, aviso{motivo: "timeout"}, "", time.Now())
	// Lo que sería inyección es una LÍNEA nueva que empiece por Bcc:; el mismo texto
	// dentro del valor del asunto es inofensivo (y es lo que debe pasar al sanear).
	cabeceras, _, _ := strings.Cut(string(raw), "\r\n\r\n")
	for _, linea := range strings.Split(cabeceras, "\r\n") {
		if strings.HasPrefix(strings.ToLower(linea), "bcc:") {
			t.Fatalf("el asunto inyectó una cabecera:\n%s", cabeceras)
		}
	}
	if !strings.Contains(cabeceras, "Subject: No se ha podido entregar: Hola  Bcc:") {
		t.Errorf("el asunto debe quedar en UNA línea, con el salto convertido:\n%s", cabeceras)
	}
	if _, err := mime.Parse(bytes.NewReader(raw)); err != nil {
		t.Fatalf("el aviso saneado debe seguir siendo válido: %v", err)
	}
}

func TestSinAsuntoElAvisoSigueDiciendoAlgo(t *testing.T) {
	t.Parallel()
	raw := buildBounceNotice(domain.OutboundMessage{
		From: "ana@corporate.sytue.eu", Recipients: []string{"x@ejemplo.eu"},
	}, aviso{motivo: "conexión rechazada"}, "", time.Now())
	if !strings.Contains(string(raw), "(sin asunto)") {
		t.Error("un mensaje sin asunto debe rebotar como «(sin asunto)», no con la línea a medias")
	}
}

// textoParaLaPersona es la parte text/plain del aviso, sin la parte para las
// máquinas, que repite direcciones y respuestas del servidor.
func textoParaLaPersona(raw []byte) string {
	texto, _, _ := strings.Cut(string(raw), "Content-Type: message/delivery-status")
	return texto
}

// enUnaLinea es el texto con cada salto de línea, y la sangría o el relleno que
// lo sigue, cambiado por un espacio: las pruebas buscan frases, y dónde se parte
// una línea depende del idioma y de la longitud de lo que va delante.
func enUnaLinea(texto string) string { return strings.Join(strings.Fields(texto), " ") }

// informe devuelve los bloques de la parte message/delivery-status del aviso:
// el del mensaje primero y uno por destinatario después, cada uno como
// cabecera → valor.
func informe(t *testing.T, raw []byte) []map[string]string {
	t.Helper()
	_, resto, ok := strings.Cut(string(raw), "Content-Type: message/delivery-status\r\n\r\n")
	if !ok {
		t.Fatalf("el aviso no lleva la parte message/delivery-status (RFC 3464):\n%s", raw)
	}
	resto, _, _ = strings.Cut(resto, "\r\n--")
	partes := strings.Split(strings.TrimSpace(resto), "\r\n\r\n")
	bloques := make([]map[string]string, 0, len(partes))
	for _, bloque := range partes {
		campos := map[string]string{}
		for _, linea := range strings.Split(bloque, "\r\n") {
			if k, v, ok := strings.Cut(linea, ": "); ok {
				campos[k] = v
			}
		}
		bloques = append(bloques, campos)
	}
	return bloques
}

// Los avisos son informes de entrega de los de siempre (RFC 3464): un cliente de
// correo los reconoce y enseña qué pasó con cada destinatario, y un programa lee
// «failed» o «delayed» sin entender castellano. Lo que leen las máquinas va aparte
// y no cuenta como adjunto: sin eso, cada aviso llevaría el clip de un fichero que
// no hay.
//
// VISTO EN ROJO (2026-12-07), con la acción fija a «failed» a mano: el aviso de
// retraso de rfc822; bea@example.test dice Action "failed" (y lo mismo carl);
// quiero «delayed». Y sin esInformeDeEntrega en mime: el aviso sale con el clip de
// un adjunto.
func TestElAvisoEsUnInformeDeEntrega(t *testing.T) {
	t.Parallel()
	encolado := time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC)
	ahora := encolado.Add(4 * time.Hour)
	it := domain.OutboundMessage{
		From: "ana@acme.sytue.eu", Recipients: []string{"bea@example.test", "carl@example.test"},
		Subject: "Acta", Attempts: 9, CreatedAt: encolado,
	}

	rechazo := buildBounceNotice(it, aviso{
		causa: avisoRechazo, motivo: "bea: 550; carl: sin respuesta",
		respuestas: []RechazoRCPT{{Destinatario: "bea@example.test", Err: rechazo550}},
	}, "mx.sytue.eu", ahora)
	if !bytes.Contains(rechazo, []byte("Content-Type: multipart/report; report-type=delivery-status;")) {
		t.Fatalf("el aviso no es un multipart/report:\n%s", rechazo)
	}
	parsed, err := mime.Parse(bytes.NewReader(rechazo))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Envelope.HasAttach {
		t.Error("el aviso sale con el clip de un adjunto: la parte para las máquinas no es un fichero")
	}
	if !strings.HasPrefix(parsed.Envelope.Snippet, "Tu mensaje no ha llegado") {
		t.Errorf("el extracto de la lista no es el texto para la persona: %q", parsed.Envelope.Snippet)
	}
	bloques := informe(t, rechazo)
	if len(bloques) != 3 || bloques[0]["Reporting-MTA"] != "dns; mx.sytue.eu" || bloques[0]["Arrival-Date"] == "" {
		t.Fatalf("el informe no tiene el bloque del mensaje y uno por destinatario: %v", bloques)
	}
	bea, carl := bloques[1], bloques[2]
	if bea["Final-Recipient"] != "rfc822; bea@example.test" || bea["Action"] != "failed" || bea["Status"] != "5.1.1" ||
		bea["Diagnostic-Code"] != "smtp; 550 5.1.1 unknown recipient" {
		t.Errorf("bea: %v; quiero failed, 5.1.1 y la respuesta del servidor", bea)
	}
	// Sin respuesta del servidor, el código genérico y ningún diagnóstico inventado.
	if carl["Status"] != "5.0.0" || carl["Diagnostic-Code"] != "" {
		t.Errorf("carl: %v; quiero 5.0.0 y sin Diagnostic-Code", carl)
	}

	aplazado := &gosmtp.SMTPError{Code: 451, EnhancedCode: gosmtp.EnhancedCode{4, 7, 0}, Message: "greylisted"}
	hasta := encolado.Add(PlazoDeReintentos)
	retraso := buildBounceNotice(it, aviso{
		causa: avisoRetraso, motivo: "451", hasta: hasta,
		respuestas: conLaMismaRespuesta(it.Recipients, aplazado),
	}, "mx.sytue.eu", ahora)
	for _, d := range informe(t, retraso)[1:] {
		if d["Action"] != "delayed" || d["Status"] != "4.7.0" || d["Will-Retry-Until"] != hasta.Format(time.RFC1123Z) {
			t.Errorf("el aviso de retraso de %s dice Action %q, Status %q, Will-Retry-Until %q; quiero «delayed», 4.7.0 y %s",
				d["Final-Recipient"], d["Action"], d["Status"], d["Will-Retry-Until"], hasta.Format(time.RFC1123Z))
		}
	}
	if !bytes.Contains(retraso, []byte("Subject: Todavía no se ha entregado: Acta")) {
		t.Errorf("el asunto del aviso de retraso no lo distingue de un rebote:\n%s", retraso)
	}
}

// El texto del rebote depende de por qué rebota (D23). Quien lee «el servidor de
// destino lo ha rechazado» corrige una dirección que estaba bien; si el problema
// era el plazo, o que la otra persona aún no ha pasado su correo a la bóveda, lo
// que tiene que hacer es otra cosa.
//
// VISTO EN ROJO (2026-12-07), con la rama de avisoBovedaDestino quitada a mano (cae
// en la del rechazo): bóveda del destinatario: el aviso no dice «pendiente de
// pasarlo a la bóveda». Y con el Status del plazo como el de un rechazo: plazo:
// Status "5.0.0"; quiero 4.4.7 (y lo mismo la bóveda del destinatario).
//
// VISTO EN ROJO (2026-12-14), sin la fila de las interrupciones a mano: envenenado:
// el aviso no dice "Interrupciones: 3".
func TestElTextoDelReboteDependeDelMotivo(t *testing.T) {
	t.Parallel()
	encolado := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	ahora := encolado.Add(PlazoDeReintentos)
	it := domain.OutboundMessage{From: "ana@acme.sytue.eu", Recipients: []string{"bea@acme.sytue.eu"}, Subject: "Hola", CreatedAt: encolado, Attempts: 230}
	boveda := &gosmtp.SMTPError{Code: 450, EnhancedCode: gosmtp.EnhancedCode{4, 2, 1}, Message: "Mailbox temporarily unavailable, try again later"}

	casos := []struct {
		nombre   string
		aviso    aviso
		dice     []string
		noDice   []string
		estado   string
		accion   string
		conFecha bool
	}{
		{
			"plazo",
			aviso{causa: avisoPlazo, motivo: "451 4.3.0 espera", respuestas: conLaMismaRespuesta(it.Recipients, boveda)},
			[]string{"lo ha ido aplazando", "al acabarse el plazo", "No es un rechazo"},
			[]string{"bóveda", "lo ha rechazado"},
			"4.4.7", "failed", true,
		},
		{
			"bóveda del destinatario",
			aviso{causa: avisoBovedaDestino, motivo: "450 4.2.1", respuestas: conLaMismaRespuesta(it.Recipients, boveda)},
			[]string{"pendiente de pasarlo a la bóveda", "abra Sytue Mail", "al acabarse el plazo"},
			[]string{"lo ha rechazado"},
			"4.4.7", "failed", true,
		},
		{
			"rechazo",
			aviso{causa: avisoRechazo, motivo: "550 5.1.1", respuestas: conLaMismaRespuesta(it.Recipients, rechazo550)},
			[]string{"el servidor de destino lo ha rechazado", "corregir la dirección"},
			[]string{"bóveda", "aplazando"},
			"5.1.1", "failed", true,
		},
		{
			"rechazo sin servidor",
			aviso{causa: avisoRechazo, motivo: "blob no encontrado"},
			[]string{"no se ha podido enviar"},
			[]string{"servidor de destino lo ha"},
			"5.0.0", "failed", true,
		},
		{
			"bóveda de quien escribe",
			aviso{causa: avisoBovedaRemitente, motivo: "se cerró al pasar tu correo a la bóveda"},
			[]string{"pasaste tu correo a la bóveda", "Vuelve a enviarlo desde la bóveda"},
			[]string{"lo ha rechazado"},
			"5.3.0", "failed", false,
		},
		{
			"envenenado",
			aviso{causa: avisoEnvenenado, motivo: "a medias 3 veces", recuperaciones: 3},
			[]string{"se ha interrumpido una y otra vez", "Interrupciones: 3", "pregúntalo antes de reenviarlo"},
			[]string{"bóveda"},
			"5.3.0", "failed", false,
		},
	}
	for _, c := range casos {
		raw := buildBounceNotice(it, c.aviso, "mx.sytue.eu", ahora)
		texto := enUnaLinea(textoParaLaPersona(raw))
		for _, quiero := range c.dice {
			if !strings.Contains(texto, quiero) {
				t.Errorf("%s: el aviso no dice %q:\n%s", c.nombre, quiero, texto)
			}
		}
		for _, no := range c.noDice {
			if strings.Contains(texto, no) {
				t.Errorf("%s: el aviso dice %q, que es de otro motivo:\n%s", c.nombre, no, texto)
			}
		}
		d := informe(t, raw)[1]
		if d["Status"] != c.estado || d["Action"] != c.accion {
			t.Errorf("%s: Status %q y Action %q; quiero %s y %s", c.nombre, d["Status"], d["Action"], c.estado, c.accion)
		}
		if _, tiene := d["Last-Attempt-Date"]; tiene != c.conFecha {
			t.Errorf("%s: Last-Attempt-Date presente = %v; quiero %v", c.nombre, tiene, c.conFecha)
		}
	}
}

// El aviso de retraso dice desde cuándo y hasta cuándo se va a seguir, con fechas
// de persona. Y si quien lo va a recibir espera a pasar su correo a la bóveda, se
// lo dice a quien escribió, que puede avisarle a tiempo.
//
// VISTO EN ROJO (2026-12-14), quitando a mano la fila «Enviado» de textoDelAviso:
// el aviso de retraso no dice «Enviado: 7 de diciembre de 2026 a las 5:00 (UTC)».
// Y con la fecha en time.RFC1123Z en vez de fechaLegible: no dice «Se intentará
// hasta: 12 de diciembre de 2026 a las 5:00 (UTC)».
func TestElAvisoDeRetrasoDiceDesdeCuandoYHastaCuando(t *testing.T) {
	t.Parallel()
	encolado := time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC)
	it := domain.OutboundMessage{From: "ana@acme.sytue.eu", Recipients: []string{"bea@acme.sytue.eu"}, Subject: "Hola", CreatedAt: encolado}
	a := aviso{causa: avisoRetraso, motivo: "450 4.2.1", hasta: encolado.Add(PlazoDeReintentos), boveda: it.Recipients}
	texto := enUnaLinea(textoParaLaPersona(buildBounceNotice(it, a, "", encolado.Add(4*time.Hour))))
	for _, quiero := range []string{
		"Enviado: 7 de diciembre de 2026 a las 5:00 (UTC)",
		"Se intentará hasta: 12 de diciembre de 2026 a las 5:00 (UTC)",
		"El correo de bea@acme.sytue.eu está en Sytue y pendiente de pasar a la bóveda",
		"no se te volverá a avisar",
	} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("el aviso de retraso no dice %q:\n%s", quiero, texto)
		}
	}
	a.boveda = nil
	if texto := textoParaLaPersona(buildBounceNotice(it, a, "", encolado.Add(4*time.Hour))); strings.Contains(texto, "bóveda") {
		t.Errorf("sin bóveda de por medio, el aviso de retraso la menciona:\n%s", texto)
	}
}
