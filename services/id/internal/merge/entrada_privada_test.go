// SPDX-License-Identifier: Apache-2.0

package merge

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"git.sytue.eu/sytue/one/services/id/internal/domain"
)

// marcadorDePurgaDeEntrada es el de platform/pkg/pg (privateIngressPurgeMarkerV1):
// una base que lo lleva en una migración ha expandido la puerta de la purga de su
// entrada privada. Que toda base con entrada privada lo lleve lo vigila
// TestCadaEntradaPrivadaLaVeLaPurga, en ese paquete.
var marcadorDePurgaDeEntrada = []byte("\n-- sytue:private-ingress-purge-v1\n")

// basesConPurgaDeEntrada recorre services/*/db/migrations y devuelve las bases que
// expanden la purga de la entrada privada.
func basesConPurgaDeEntrada(t *testing.T) []string {
	t.Helper()
	// El paquete vive en services/id/internal/merge.
	raiz := filepath.Join("..", "..", "..")
	dirs, err := os.ReadDir(raiz)
	if err != nil {
		t.Fatalf("listar services/: %v", err)
	}
	var out []string
	for _, d := range dirs {
		ficheros, err := filepath.Glob(filepath.Join(raiz, d.Name(), "db", "migrations", "*.up.sql"))
		if err != nil {
			t.Fatalf("glob %s: %v", d.Name(), err)
		}
		for _, f := range ficheros {
			sql, err := os.ReadFile(f) //nolint:gosec // ruta derivada del propio árbol del repo.
			if err != nil {
				t.Fatalf("leer %s: %v", f, err)
			}
			if bytes.Contains(sql, marcadorDePurgaDeEntrada) {
				out = append(out, d.Name())
				break
			}
		}
	}
	return out
}

// Toda base que monta la entrada privada, salvo Mail (que la borra dentro de
// mail_private_purge), pasa por la supresión: si una base nueva la montara y nadie
// la añadiera a productosConEntradaPrivada, la supresión se daría por terminada con
// las claves, los aparatos y lo sellado de la persona todavía en ella. Y al revés:
// un producto de la lista sin la puerta haría que toda supresión fallara con
// pg.ErrPrivateIngressPurgeMissing.
//
// VISTO EN ROJO (2026-12-14): sin «calendar» en productosConEntradaPrivada,
// «calendar expande la purga de su entrada privada y la supresión no pasa por ella».
func TestCadaEntradaPrivadaEstaEnLaSupresion(t *testing.T) {
	enDisco := basesConPurgaDeEntrada(t)
	if !slices.Contains(enDisco, "mail") || !slices.Contains(enDisco, "hub") {
		t.Fatalf("el recorrido no ve las bases que ya expanden la purga: %v", enDisco)
	}
	enLaSupresion := map[string]bool{}
	for _, f := range FuentesConEntradaPrivada() {
		enLaSupresion[f.Base] = true
	}
	for _, base := range enDisco {
		if base != "mail" && !enLaSupresion[base] {
			t.Errorf("%s expande la purga de su entrada privada y la supresión no pasa por ella", base)
		}
	}
	for base := range enLaSupresion {
		if !slices.Contains(enDisco, base) {
			t.Errorf("la supresión pasa por la entrada privada de %s, y su base no tiene la puerta", base)
		}
	}
	if len(FuentesConEntradaPrivada()) != len(productosConEntradaPrivada) {
		t.Errorf("%v: algún producto no es una fuente de FuentesRetenidas", productosConEntradaPrivada)
	}
}

// La entrada privada se borra en las mismas cuentas que lo privado de Mail: solo
// con una supresión RGPD ya ejecutada sobre una cuenta que existe.
//
// VISTO EN ROJO (2026-12-14): decidiendo por la cuenta cerrada sin mirar la
// supresión (`q.Estado == domain.StatusDeleted`), «baja propia: "erasure", true;
// quiero borrar=false».
func TestLaEntradaPrivadaSoloSeBorraEnUnaSupresion(t *testing.T) {
	casos := []struct {
		nombre string
		q      QuienSeFue
		borra  bool
	}{
		{"supresión", QuienSeFue{CuentaExiste: true, Estado: domain.StatusDeleted, Supresion: true}, true},
		{"baja propia", QuienSeFue{CuentaExiste: true, Estado: domain.StatusDeleted, BajaPropia: true}, false},
		{"cuenta viva", QuienSeFue{CuentaExiste: true, Estado: domain.StatusActive}, false},
		{"cuenta que no conoce", QuienSeFue{}, false},
	}
	for _, c := range casos {
		motivo, ok := DecidirPurgaDeEntrada(c.q)
		if ok != c.borra || (ok && motivo != "erasure") {
			t.Errorf("%s: %q, %v; quiero borrar=%v", c.nombre, motivo, ok, c.borra)
		}
	}
}
