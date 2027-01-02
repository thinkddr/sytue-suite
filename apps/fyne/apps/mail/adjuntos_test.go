// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/eml"
)

// conAdjuntos es un .eml con un PDF y la firma S/MIME del sobre.
const conAdjuntos = "Subject: Presupuesto\r\nMIME-Version: 1.0\r\n" +
	"Content-Type: multipart/mixed; boundary=\"b\"\r\n\r\n" +
	"--b\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nOs lo adjunto.\r\n" +
	"--b\r\nContent-Type: application/pdf; name=\"presupuesto.pdf\"\r\nContent-Disposition: attachment; filename=\"presupuesto.pdf\"\r\n" +
	"Content-Transfer-Encoding: base64\r\n\r\nJVBERi0xLjcK\r\n" +
	"--b\r\nContent-Type: application/pkcs7-signature; name=\"smime.p7s\"\r\nContent-Transfer-Encoding: base64\r\n\r\nAAAA\r\n" +
	"--b--\r\n"

// TestLasFirmasDeSobreNoSonAdjuntos: la firma S/MIME viaja como una parte más y no se
// ofrece para bajar; el PDF sí, con su posición ORIGINAL en el mensaje.
func TestLasFirmasDeSobreNoSonAdjuntos(t *testing.T) {
	m, err := eml.Leer(strings.NewReader(conAdjuntos))
	if err != nil {
		t.Fatal(err)
	}
	vis := Visibles(m.Adjuntos)
	if len(m.Adjuntos) != 2 || len(vis) != 1 || vis[0].Nombre != "presupuesto.pdf" || vis[0].Indice != 0 {
		t.Fatalf("partes %d, visibles %+v", len(m.Adjuntos), vis)
	}
	if !EsFirmaDeSobre(eml.Adjunto{Nombre: "x.bin", Tipo: "application/pgp-signature; name=x"}) ||
		!EsFirmaDeSobre(eml.Adjunto{Nombre: "signature.asc", Tipo: "application/octet-stream"}) ||
		EsFirmaDeSobre(eml.Adjunto{Nombre: "informe.pdf", Tipo: "application/pdf"}) {
		t.Error("la firma de sobre se reconoce mal por tipo o por nombre")
	}
}

type driveFalso struct{ nombre string }

func (d *driveFalso) GuardarAdjunto(_ context.Context, nombre, _ string, _ []byte) (api.Referencia, error) {
	d.nombre = nombre
	return api.Referencia{ID: "f1", Ruta: "/Attachments/presupuesto (2).pdf"}, nil
}

// TestGuardarEnDriveEsExplicitoYDiceDondeQueda: el adjunto va a Drive SOLO al pulsar,
// y el aviso dice el nombre GUARDADO, que no siempre es el del adjunto.
func TestGuardarEnDriveEsExplicitoYDiceDondeQueda(t *testing.T) {
	s := servicioConTodas()
	s.paginas[""][0].HasAttachment = true
	s.crudo["m1"] = conAdjuntos
	d := &driveFalso{}
	b := buzonConAvisos(t, s)
	b.ConDrive(d)
	b.Arrancar(context.Background())
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	if d.nombre != "" {
		t.Fatal("se ha guardado en Drive sin que nadie lo pidiera")
	}
	c, _ := b.P.Lector.Cuerpo("m1")
	vis := Visibles(c.Adjuntos)
	if len(vis) != 1 {
		t.Fatalf("el lector tiene %d adjuntos visibles", len(vis))
	}
	b.P.Lector.AlGuardarEnDrive(b.P.Lector.Conversacion.Mensajes[0], vis[0])
	av := b.P.Avisos.Avisos()
	if d.nombre != "presupuesto.pdf" || len(av) != 1 || !strings.Contains(av[0].Descripcion, "presupuesto (2).pdf") {
		t.Errorf("guardado como %q; avisos %+v", d.nombre, av)
	}
	if len(b.P.Lector.Guardando) != 0 {
		t.Error("el botón se queda apagado después de guardar")
	}
}

// TestElNombreDelOriginalEsElDelBFF: el asunto sin lo que un sistema de ficheros no
// admite, y el id cuando no hay asunto.
func TestElNombreDelOriginalEsElDelBFF(t *testing.T) {
	for _, c := range []struct{ asunto, id, quiero string }{
		{"Re: Factura 3/2026 <urgente>", "m1", "Re Factura 3 2026 urgente.eml"},
		{"   ", "m2", "m2.eml"},
	} {
		if got := NombreOriginal(c.asunto, c.id); got != c.quiero {
			t.Errorf("NombreOriginal(%q) = %q y el BFF da %q", c.asunto, got, c.quiero)
		}
	}
}

// TestLaCapturaConAdjuntosSeGuarda deja el PNG del hilo con adjuntos (SYTUE_CAPTURAS).
func TestLaCapturaConAdjuntosSeGuarda(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	for _, c := range []struct {
		nombre string
		tam    fyne.Size
	}{{"escritorio", fyne.NewSize(1280, 744)}, {"movil", fyne.NewSize(360, 740)}} {
		s := servicioConTodas()
		s.paginas[""][0].HasAttachment = true
		s.crudo["m1"] = conAdjuntos
		b := buzonConAvisos(t, s)
		b.ConDrive(&driveFalso{})
		w := test.NewWindow(b.P.Objeto())
		w.SetPadded(false)
		w.Resize(c.tam)
		b.Arrancar(context.Background())
		b.Abrir(b.P.Bandeja.Conversaciones[0])
		b.P.Refrescar()
		guardar(t, filepath.Join(dir, "adjuntos-"+c.nombre+".png"), w.Canvas().Capture())
		w.Close()
	}
}

// TestLaDescargaQueFallaSeDice: con el disco lleno, el adjunto no se da por bajado en
// silencio: avisa con su nombre. Y si lo que falla es el servidor al pedir el original,
// avisa sin culpar al disco.
func TestLaDescargaQueFallaSeDice(t *testing.T) {
	s := servicioConTodas()
	b, _, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	tr := traductor(t)
	antes := Guardar
	Guardar = func(string, io.Reader) error { return errors.New("no queda espacio") }
	t.Cleanup(func() { Guardar = antes })

	b.descargarAdjunto(Mensaje{}, AdjuntoVisible{Nombre: "informe.pdf"})
	av := b.P.Avisos.Avisos()
	if len(av) == 0 || av[len(av)-1].Tono != ui.AvisoPeligro || av[len(av)-1].Titulo != tr.T("reader.downloadFailed", nil) ||
		!strings.Contains(av[len(av)-1].Descripcion, "informe.pdf") {
		t.Fatalf("el disco lleno no se dice: %+v", av)
	}
	n := len(b.P.Avisos.Avisos())
	b.descargarOriginal(Mensaje{ID: "no-existe", Asunto: "Hola"}) // el doble contesta 404
	if av := b.P.Avisos.Avisos(); len(av) != n+1 || av[n].Titulo != tr.T("reader.downloadFailed", nil) || av[n].Descripcion != "" {
		t.Errorf("el original que no llega: %+v", av[n:])
	}
}

// avisoDeRetrasoAgrupado compone un informe RFC 3464 (`multipart/report; report-type=delivery-status`)
// en el idioma dado, con un bloque por destinatario dentro de `message/delivery-status` y,
// opcionalmente, el mensaje original adjunto (`message/rfc822`).
func avisoDeRetrasoAgrupado(asunto, texto, tipoParte string, destinatarios []string, conOriginal bool) string {
	var b strings.Builder
	b.WriteString("From: Sytue Mail <mailer-daemon@sytue.eu>\r\n")
	b.WriteString("To: ada@sytue.eu\r\n")
	b.WriteString("Subject: " + asunto + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: multipart/report; report-type=delivery-status; boundary=\"dsn\"\r\n\r\n")
	b.WriteString("--dsn\r\n")
	b.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n\r\n")
	b.WriteString(texto + "\r\n")
	b.WriteString("--dsn\r\n")
	b.WriteString("Content-Type: " + tipoParte + "\r\n\r\n")
	b.WriteString("Reporting-MTA: dns; mx.sytue.eu\r\n")
	b.WriteString("Arrival-Date: Tue, 22 Dec 2026 09:00:00 +0000\r\n")
	for _, d := range destinatarios {
		b.WriteString("\r\nFinal-Recipient: rfc822; " + d + "\r\n")
		b.WriteString("Action: delayed\r\n")
		b.WriteString("Status: 4.4.1\r\n")
		b.WriteString("Will-Retry-Until: Fri, 25 Dec 2026 09:00:00 +0000\r\n")
	}
	if conOriginal {
		b.WriteString("--dsn\r\n")
		b.WriteString("Content-Type: message/rfc822\r\n")
		b.WriteString("Content-Disposition: attachment; filename=\"original.eml\"\r\n\r\n")
		b.WriteString("From: ada@sytue.eu\r\nSubject: Original\r\n\r\nBody\r\n")
	}
	b.WriteString("--dsn--\r\n")
	return b.String()
}

// TestElInformeDeEntregaNoEsUnAdjunto vigila D22 (R4): los avisos de entrega y de retraso
// agrupados se filtran por su tipo MIME (`multipart/report; report-type=delivery-status`,
// `message/delivery-status`, `message/global-delivery-status`), nunca por frases en
// castellano, y funcionan en cualquiera de los 26 idiomas. El original adjunto de un
// servidor externo (`message/rfc822`) sigue visible con su índice original.
func TestElInformeDeEntregaNoEsUnAdjunto(t *testing.T) {
	// 1. Aviso de retraso agrupado con 4 destinatarios en varios idiomas no castellanos.
	casos := []struct {
		idioma, asunto, texto, tipo string
	}{
		{"de", "Verzögerte Zustellung: Angebot", "Ihre Nachricht konnte noch nicht zugestellt werden.", "message/delivery-status"},
		{"fr", "Livraison retardée : Devis", "Votre message n’a pas encore pu être remis.", "MESSAGE/DELIVERY-STATUS; charset=us-ascii"},
		{"el", "Καθυστέρηση παράδοσης", "Το μήνυμά σας δεν έχει παραδοθεί ακόμη.", "message/global-delivery-status"},
		{"pl", "Opóźnienie doręczenia", "Twoja wiadomość nadal oczekuje na doręczenie.", "message/delivery-status"},
	}
	destinos := []string{"uno@example.de", "dos@example.fr", "tres@example.gr", "cuatro@example.pl"}
	for _, c := range casos {
		crudo := avisoDeRetrasoAgrupado(c.asunto, c.texto, c.tipo, destinos, false)
		m, err := eml.Leer(strings.NewReader(crudo))
		if err != nil {
			t.Fatalf("%s: eml.Leer: %v", c.idioma, err)
		}
		if !strings.Contains(m.Texto, c.texto) {
			t.Errorf("%s: se perdió el texto del aviso: %q", c.idioma, m.Texto)
		}
		if len(m.Adjuntos) != 1 {
			t.Fatalf("%s: esperaba 1 parte técnica, tengo %d", c.idioma, len(m.Adjuntos))
		}
		if vis := Visibles(m.Adjuntos); len(vis) != 0 {
			t.Errorf("%s: message/delivery-status salió como adjunto visible: %+v", c.idioma, vis)
		}
	}

	// 2. Con original adjunto (`message/rfc822`): oculta `message/delivery-status` (índice 0)
	// y conserva el original en su índice original (1).
	conOrig := avisoDeRetrasoAgrupado("Undelivered Mail", "Could not be delivered.", "message/delivery-status", []string{"bob@example.com"}, true)
	m, err := eml.Leer(strings.NewReader(conOrig))
	if err != nil {
		t.Fatal(err)
	}
	vis := Visibles(m.Adjuntos)
	if len(m.Adjuntos) != 2 || len(vis) != 1 || vis[0].Indice != 1 || vis[0].Nombre != "original.eml" {
		t.Fatalf("con original: partes=%d, visibles=%+v", len(m.Adjuntos), vis)
	}

	// 3. Reconocimiento por Content-Type MIME (`multipart/report; report-type=delivery-status`),
	// nunca por frases en castellano ni confundiendo otros tipos.
	if !EsAvisoDeEntrega(`multipart/report; report-type=delivery-status; boundary="dsn"`) ||
		!EsAvisoDeEntrega(`MULTIPART/REPORT; REPORT-TYPE="DELIVERY-STATUS"; boundary=x`) ||
		EsAvisoDeEntrega(`multipart/report; report-type=disposition-notification; boundary="x"`) ||
		EsAvisoDeEntrega(`multipart/mixed; boundary="x"`) {
		t.Error("EsAvisoDeEntrega no clasifica bien Content-Type")
	}
	if !EsInformeDeEntrega(eml.Adjunto{Tipo: `multipart/report; report-type=delivery-status`}) ||
		!EsInformeDeEntrega(eml.Adjunto{Tipo: `message/delivery-status`}) ||
		!EsInformeDeEntrega(eml.Adjunto{Tipo: `message/global-delivery-status; charset=utf-8`}) ||
		EsInformeDeEntrega(eml.Adjunto{Tipo: `message/rfc822`}) ||
		EsInformeDeEntrega(eml.Adjunto{Nombre: "aviso-no-entregado.pdf", Tipo: "application/pdf"}) {
		t.Error("EsInformeDeEntrega clasifica mal el tipo MIME")
	}

	// 4. En el lector (TarjetaMensaje), un aviso de entrega en alemán con ConAdjunto=true
	// (p. ej. sobre de bóveda) no enseña bloque de adjuntos.
	s := servicioConTodas()
	s.paginas[""][0].HasAttachment = true
	s.crudo["m1"] = avisoDeRetrasoAgrupado("Verzögerte Zustellung", "Wird später erneut versucht.", "message/delivery-status", destinos, false)
	b := buzonConAvisos(t, s)
	b.Arrancar(context.Background())
	b.Abrir(b.P.Bandeja.Conversaciones[0])
	tarjeta := &TarjetaMensaje{L: b.P.Lector, Mensaje: b.P.Lector.Conversacion.Mensajes[0], Expandida: true}
	if vis, bloque := tarjeta.adjuntos(); len(vis) != 0 || bloque {
		t.Fatalf("el lector enseña adjunto en un aviso de entrega: vis=%+v bloque=%v", vis, bloque)
	}
}
