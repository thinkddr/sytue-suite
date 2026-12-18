// SPDX-License-Identifier: Apache-2.0
package service

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/webport"
)

// En la web, la pregunta de qué envíos de la captura no estaban terminados llega al
// anfitrión como una operación fija con la época, y solo desde Mail. Sin ella el
// transporte la rechazaba y el núcleo leía los metadatos de todos los envíos en cada
// sesión.
//
// VISTO EN ROJO (2026-12-13), sin el caso en classifySourceMigrationPieces:
// «unfinished-outbound: operación "", error webport: scoped host operation rejected».
func TestLaWebPreguntaQueNoEstabaTerminadoSoloDesdeMail(t *testing.T) {
	const epoch = "12345678-1234-1234-1234-123456789abc"
	clasificar := func(service, ruta string, query url.Values) (serviceRequest, error) {
		out, rest, err := classifySourceMigrationPieces(service, strings.Split(ruta, "/"), query, serviceRequest{})
		if err == nil && len(rest) != 0 {
			err = webport.ErrRejected
		}
		return out, err
	}
	out, err := clasificar("mail", epoch+"/unfinished-outbound", nil)
	if err != nil || out.Operation != "mail.source.unfinished" || len(out.Arguments) != 1 || out.Arguments[0] != epoch {
		t.Fatalf("unfinished-outbound: operación %q, error %v", out.Operation, err)
	}
	for _, caso := range []struct {
		service, ruta string
		query         url.Values
	}{
		{"notes", epoch + "/unfinished-outbound", nil},
		{"calendar", epoch + "/unfinished-outbound", nil},
		{"mail", "no-es-una-época/unfinished-outbound", nil},
		{"mail", epoch + "/unfinished-outbound/otra", nil},
		{"mail", epoch + "/unfinished-outbound", url.Values{"after": {"x"}}},
	} {
		if out, err := clasificar(caso.service, caso.ruta, caso.query); !errors.Is(err, webport.ErrRejected) {
			t.Fatalf("%s %s: debía rechazarse; operación %q, error %v", caso.service, caso.ruta, out.Operation, err)
		}
	}
	// Y por la puerta de verdad: el transporte de Mail la clasifica entera.
	req, err := http.NewRequest(http.MethodPost, "https://mail.invalid/api/v1/private-storage/migration/"+epoch+"/unfinished-outbound", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := classifyMail(req, req.URL.EscapedPath(), "", req.URL.Query(), serviceRequest{}); !errors.Is(err, webport.ErrRejected) {
		t.Fatal("se aceptó con POST:", err)
	}
	req.Method = http.MethodGet
	if out, err := classifyMail(req, req.URL.EscapedPath(), "", req.URL.Query(), serviceRequest{}); err != nil || out.Operation != "mail.source.unfinished" {
		t.Fatalf("GET: operación %q, error %v", out.Operation, err)
	}
}
