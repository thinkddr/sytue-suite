// SPDX-License-Identifier: Apache-2.0
// Package smtptest provides a disposable loopback TLS SMTP receiver. It never
// contacts a provider and holds accepted synthetic messages only in memory.
package smtptest

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/textproto"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type (
	Config struct {
		LoseDataACK, LoseQuitACK bool
		// RCPT decide la respuesta a cada destinatario, con su código: «450 4.2.1
		// ...» para aplazarlo o «550 5.1.1 ...» para rechazarlo. Nil, o una
		// respuesta vacía, es 250. Sirve para probar lo que hace un cliente cuando
		// el destino acepta a unos destinatarios del mensaje y a otros no.
		RCPT func(address string) string
	}
	Server struct {
		Host, Port     string
		Roots          *x509.CertPool
		CertificatePEM []byte
		Received       chan []byte
		accepted       atomic.Int32
		config         Config
		listener       net.Listener
		connections    sync.Map
		mu             sync.Mutex
		envelopes      [][]string
	}
)

func New(t *testing.T, config Config) *Server {
	t.Helper()
	public, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	certificate := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "localhost"}, DNSNames: []string{"localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	encoded, err := x509.CreateCertificate(rand.Reader, certificate, certificate, public, key)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(encoded)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(parsed)
	serverTLS := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{encoded}, PrivateKey: key}}}
	var lc net.ListenConfig
	listener, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{Host: "localhost", Port: port, Roots: roots, CertificatePEM: pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: encoded}), Received: make(chan []byte, 1024), config: config, listener: listener}
	t.Cleanup(server.Close)
	go func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			server.connections.Store(connection, struct{}{})
			go server.serve(connection, serverTLS)
		}
	}()
	return server
}

func (s *Server) Accepted() int32 { return s.accepted.Load() }

// AcceptedRecipients devuelve, por cada mensaje aceptado en DATA y en orden, los
// destinatarios a los que el servidor contestó 250 en esa transacción: a quién
// le ha llegado de verdad.
func (s *Server) AcceptedRecipients() [][]string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([][]string, len(s.envelopes))
	for i, rcpts := range s.envelopes {
		out[i] = append([]string(nil), rcpts...)
	}
	return out
}

func (s *Server) Close() {
	_ = s.listener.Close()
	s.connections.Range(func(key, _ any) bool {
		if conn, ok := key.(net.Conn); ok {
			_ = conn.Close()
		}
		return true
	})
}

func (s *Server) serve(connection net.Conn, config *tls.Config) {
	original := connection
	defer func() { _ = original.Close(); s.connections.Delete(original) }()
	_ = connection.SetDeadline(time.Now().Add(30 * time.Second))
	writer := bufio.NewWriter(connection)
	reader := textproto.NewReader(bufio.NewReader(connection))
	reply := func(text string) bool {
		if _, err := writer.WriteString(text + "\r\n"); err != nil {
			return false
		}
		return writer.Flush() == nil
	}
	if !reply("220 localhost ESMTP") {
		return
	}
	encrypted := false
	var rcpts []string
	for {
		line, err := reader.ReadLine()
		if err != nil {
			return
		}
		switch {
		case strings.HasPrefix(line, "EHLO "):
			if !ehloReply(encrypted, reply) {
				return
			}
		case line == "STARTTLS":
			if !reply("220 Begin TLS") {
				return
			}
			secure := tls.Server(connection, config)
			if secure.HandshakeContext(context.Background()) != nil {
				return
			}
			connection = secure
			writer = bufio.NewWriter(secure)
			reader = textproto.NewReader(bufio.NewReader(secure))
			encrypted = true
		case strings.HasPrefix(line, "MAIL FROM:"), strings.HasPrefix(line, "RCPT TO:"):
			if !s.handleEnvelope(encrypted, line, reply, &rcpts) {
				return
			}
		case line == "DATA":
			if !s.handleData(encrypted, reader, reply, rcpts) {
				return
			}
		case line == "QUIT":
			if !s.config.LoseQuitACK {
				reply("221 Bye")
			}
			return
		default:
			if !reply("500 Unsupported") {
				return
			}
		}
	}
}

// handleEnvelope contesta a MAIL FROM, que empieza una transacción sin
// destinatarios, y a RCPT TO, con la respuesta configurada: solo los que reciben
// 250 cuentan como destinatarios del mensaje.
func (s *Server) handleEnvelope(encrypted bool, line string, reply func(string) bool, rcpts *[]string) bool {
	if !encrypted {
		return false
	}
	if strings.HasPrefix(line, "MAIL FROM:") {
		*rcpts = nil
		return reply("250 OK")
	}
	answer := s.rcptReply(line)
	if strings.HasPrefix(answer, "250") {
		*rcpts = append(*rcpts, rcptAddress(line))
	}
	return reply(answer)
}

// rcptReply es la respuesta a una línea «RCPT TO:<dirección> ...».
func (s *Server) rcptReply(line string) string {
	if s.config.RCPT != nil {
		if answer := s.config.RCPT(rcptAddress(line)); answer != "" {
			return answer
		}
	}
	return "250 OK"
}

// rcptAddress saca la dirección de entre los ángulos de «RCPT TO:<...>».
func rcptAddress(line string) string {
	rest := strings.TrimPrefix(line, "RCPT TO:")
	start, end := strings.IndexByte(rest, '<'), strings.IndexByte(rest, '>')
	if start < 0 || end < start {
		return strings.TrimSpace(rest)
	}
	return rest[start+1 : end]
}

func ehloReply(encrypted bool, reply func(string) bool) bool {
	if !encrypted {
		return reply("250-localhost\r\n250 STARTTLS")
	}
	return reply("250 localhost")
}

func (s *Server) handleData(encrypted bool, reader *textproto.Reader, reply func(string) bool, rcpts []string) bool {
	if !encrypted || !reply("354 Send message") {
		return false
	}
	raw, err := reader.ReadDotBytes()
	if err != nil {
		return false
	}
	s.accepted.Add(1)
	s.mu.Lock()
	s.envelopes = append(s.envelopes, append([]string(nil), rcpts...))
	s.mu.Unlock()
	select {
	case s.Received <- raw:
	default:
		clear(raw)
		return false
	}
	if s.config.LoseDataACK {
		return false
	}
	return reply("250 Message accepted")
}
