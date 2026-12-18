// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package delivery

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/platform/pkg/objectstore"
	"git.sytue.eu/sytue/one/platform/pkg/smtptest"
	"git.sytue.eu/sytue/one/platform/pkg/tenancy"
	"git.sytue.eu/sytue/one/services/mail/internal/domain"
)

// almacenSinEml es un almacén al que le falta el .eml de la fila.
type almacenSinEml struct{}

func (almacenSinEml) Put(context.Context, tenancy.Tenant, string, io.Reader, int64, objectstore.PutOptions) error {
	return nil
}

func (almacenSinEml) Get(context.Context, tenancy.Tenant, string) (io.ReadCloser, error) {
	return nil, errors.New("api error NoSuchKey: the specified key does not exist")
}

// motivosDeEnvioReales son los last_error en los que este servidor escribe algo
// suyo, en castellano, sacados del camino de verdad: un aplazamiento del destino
// (con el «todos los MX fallaron: » de Send delante), la colgada de esa misma fila,
// el .eml que ya no está, el relé que no acepta las credenciales y el relé sin
// STARTTLS.
func motivosDeEnvioReales(t *testing.T) map[string]string {
	t.Helper()
	aplazado := lastErrorTrasAplazar(t, func(string) string { return "451 4.7.0 greylisted, try again later" }, "bea@example.test")
	envio := func(configurar func(*SMTPSender)) string {
		t.Helper()
		sender, _ := emisorContraSMTPDePrueba(t, smtptest.Config{})
		configurar(sender)
		_, err := sender.Send(t.Context(), "ana@acme.sytue.eu", []string{"bea@example.test"}, strings.NewReader("Subject: x\r\n\r\nhola\r\n"))
		if err == nil {
			t.Fatal("el envío ha salido bien; quiero el fallo del servidor")
		}
		return err.Error()
	}
	q := NewQueueWorker(nil, almacenSinEml{}, nil, slog.New(slog.DiscardHandler), QueueConfig{})
	_, sinCopia := q.enviar(t.Context(), domain.OutboundMessage{Tenant: "acme", BlobKey: "messages/x.eml"})
	if sinCopia == nil {
		t.Fatal("sin el .eml, enviar no falla")
	}
	return map[string]string{
		"aplazado":  aplazado,
		"colgada":   motivoColgada(domain.OutboundMessage{LastError: aplazado}),
		"sin copia": sinCopia.Error(),
		"relé": envio(func(s *SMTPSender) {
			s.relay.Username, s.relay.Password = "ana", "secreta"
		}),
		"certificado": envio(func(s *SMTPSender) {
			s.privateTLSConfig = &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: x509.NewCertPool()}
		}),
		"sin TLS": envio(func(s *SMTPSender) {
			s.relay.Host, s.relay.Port = releSinSTARTTLS(t)
		}),
	}
}

// releSinSTARTTLS es un servidor SMTP que no ofrece STARTTLS: saluda, contesta al
// EHLO sin extensiones y cuelga. smtptest siempre lo ofrece.
func releSinSTARTTLS(t *testing.T) (host, puerto string) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				_, _ = io.WriteString(conn, "220 rele.example.test ESMTP\r\n")
				linea := bufio.NewReader(conn)
				for {
					orden, err := linea.ReadString('\n')
					if err != nil {
						return
					}
					switch {
					case strings.HasPrefix(strings.ToUpper(orden), "EHLO"), strings.HasPrefix(strings.ToUpper(orden), "HELO"):
						_, _ = io.WriteString(conn, "250 rele.example.test\r\n")
					case strings.HasPrefix(strings.ToUpper(orden), "QUIT"):
						_, _ = io.WriteString(conn, "221 adios\r\n")
						return
					default:
						_, _ = io.WriteString(conn, "502 no\r\n")
					}
				}
			}()
		}
	}()
	host, puerto, err = net.SplitHostPort(l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	return host, puerto
}

// El «Motivo» de un aviso dice lo que contestó el destino, tal cual, y no lo que
// este servidor escribe en castellano en last_error para quien opera (H6): una
// cuenta en alemán leía «Grund: example.test: todos los MX fallaron: SMTP error
// 451: …». El «todos los MX fallaron: » que va delante de casi todo aplazamiento se
// quita, porque no dice nada que no diga ya la respuesta, y lo demás (el .eml que
// no está, el relé que no acepta las credenciales o no cifra, la entrega que se
// quedó a medias) se dice en el idioma del aviso. En la línea de la fila que avisa
// y en la de cada hermana, que sale de su last_error.
//
// VISTO EN ROJO (2026-12-14), con legible traduciendo solo la colgada (lo de
// antes): en los 26 idiomas el aviso lleva «todos los MX fallaron:» (aplazado,
// colgada, certificado y sin TLS), y en los 25 que no son el castellano, también
// «blob no encontrado», «el relé rechazó la autenticación» y «SMTP: STARTTLS
// obligatorio y no disponible».
func TestElMotivoDelAvisoNoLlevaElCastellanoDelServidor(t *testing.T) {
	t.Parallel()
	motivos := motivosDeEnvioReales(t)
	castellano := []string{
		strings.TrimSpace(prefijoTodosLosMX), motivoSinCopiaBase, motivoReleBase, motivoSinTLSBase, motivoColgadaBase,
		// Lo que escribía antes el relé, por si vuelve.
		"autenticación rechazada",
	}
	encolado := time.Date(2026, 12, 7, 5, 0, 0, 0, time.UTC)
	it := domain.OutboundMessage{
		From: "ana@acme.sytue.eu", Recipients: []string{"bea@example.test"}, Subject: "Acta",
		CreatedAt: encolado, Attempts: 4,
	}
	for _, idioma := range i18n.Locales {
		for nombre, motivo := range motivos {
			a := aviso{
				causa: avisoRetraso, motivo: motivo, hasta: encolado.Add(PlazoDeReintentos), idioma: idioma,
				otras: []domain.OutboundMessage{{Recipients: []string{"eva@otro.example.test"}, Attempts: 2, LastError: motivo}},
			}
			_, cuerpo := textoDelAviso(it, a, it.Subject)
			texto := enUnaLinea(cuerpo)
			for _, c := range castellano {
				if idioma == idiomaPorDefecto && c != strings.TrimSpace(prefijoTodosLosMX) {
					// En castellano, lo que dice el aviso puede parecerse a lo de last_error.
					continue
				}
				if strings.Contains(texto, c) {
					t.Errorf("%s, %s: el aviso lleva «%s»:\n%s", idioma, nombre, c, texto)
				}
			}
		}
	}

	// Lo que contestó el destino sigue ahí, tal cual, en todos.
	a := aviso{causa: avisoRetraso, motivo: motivos["aplazado"], hasta: encolado.Add(PlazoDeReintentos), idioma: "de"}
	if _, cuerpo := textoDelAviso(it, a, it.Subject); !strings.Contains(enUnaLinea(cuerpo), "SMTP error 451: greylisted, try again later") {
		t.Errorf("el aviso ya no dice lo que contestó el destino:\n%s", cuerpo)
	}
}
