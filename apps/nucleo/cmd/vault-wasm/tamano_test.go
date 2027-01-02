// SPDX-License-Identifier: Apache-2.0
//go:build !js

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// nucleos son los WebAssembly que el navegador rechaza si pasan de su tope, con lo que puede
// pesar cada uno y lo que no puede enlazar. Los topes están en httpx (compilerModuleMaximum) y
// en `clientCoreModuleBounds` del frontal; el presupuesto es menor, para enterarse antes.
var nucleos = []struct {
	dir         string
	presupuesto int64
	vetados     []string
}{
	// `vault` lo descarga toda app con bóveda antes de pintar nada. Medido el 2026-11-24 con
	// `scripts/client-core-assets.sh` (go1.27.4, -trimpath -ldflags "-s -w"): 7.743.303 bytes,
	// frente a los 11.343.873 del núcleo completo de antes de partirlo. El margen (~8 %) deja
	// crecer el código de la bóveda, no volver a meter el SDK de Matrix: eso son 2,7 MB de
	// golpe (docs/decisions.md#0086). El paquete raíz de mautrix trae su cliente HTTP y
	// zerolog, y net/http trae TLS y http2.
	{"../vault-wasm", 8 << 20, []string{
		"maunium.net/go/mautrix",
		"maunium.net/go/mautrix/event",
		"github.com/rs/zerolog",
		"net/http",
		"crypto/tls",
		"git.sytue.eu/sytue/one/apps/nucleo/webport",
		"git.sytue.eu/sytue/one/apps/nucleo/storage/ingress/matrixproof",
	}},
	// `core`, el completo: 11.404.191 bytes el 2026-12-23. El cliente de los servicios trae el
	// motor de PDF y la ofimática: con él pasó a 41 MB, y ni Matrix ni Rooms arrancaban.
	{"../pqc-wasm", 12 << 20, []string{
		"git.sytue.eu/sytue/one/apps/nucleo/api",
		"git.sytue.eu/sytue/one/apps/nucleo/pdf",
		"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvault",
	}},
	// `pdf`, el motor de PDF: 32.345.091 bytes el 2026-12-23, 4,3 MB de ellos sus letras.
	{"../pdf-wasm", 40 << 20, []string{
		"git.sytue.eu/sytue/one/apps/nucleo/api",
		"git.sytue.eu/sytue/one/apps/nucleo/webport",
		"maunium.net/go/mautrix",
	}},
	// `photos`, el motor del editor: 11.604.268 bytes el 2026-12-28, con las letras de la suite.
	{"../photos-wasm", 16 << 20, []string{
		"git.sytue.eu/sytue/one/apps/nucleo/api",
		"git.sytue.eu/sytue/one/apps/nucleo/pdf",
		"git.sytue.eu/sytue/one/apps/nucleo/webport",
		"maunium.net/go/mautrix",
		"net/http",
	}},
}

func wasmEnv() []string {
	return append(os.Environ(), "CGO_ENABLED=0", "GOOS=js", "GOARCH=wasm", "GOFLAGS=")
}

func TestLosNucleosNoArrastranLoQueNoEsSuyo(t *testing.T) {
	for _, n := range nucleos {
		cmd := exec.Command("go", "list", "-deps", n.dir)
		cmd.Env = wasmEnv()
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("go list: %v\n%s", err, out)
		}
		deps := strings.Fields(string(out))
		for _, vetado := range n.vetados {
			if slices.Contains(deps, vetado) {
				t.Errorf("%s enlaza %s, que no es suyo", filepath.Base(n.dir), vetado)
			}
		}
	}
}

func TestLosNucleosCabenEnSuPresupuesto(t *testing.T) {
	if testing.Short() {
		t.Skip("compila los módulos wasm")
	}
	for _, n := range nucleos {
		salida := filepath.Join(t.TempDir(), "core.wasm")
		// Las mismas opciones que scripts/client-core-assets.sh: es lo que se sirve.
		cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w", "-o", salida, n.dir)
		cmd.Env = wasmEnv()
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go build: %v\n%s", err, out)
		}
		info, err := os.Stat(salida)
		if err != nil {
			t.Fatal(err)
		}
		if info.Size() > n.presupuesto {
			t.Errorf("%s pesa %d bytes y su presupuesto es %d: algo pesado ha entrado en él", filepath.Base(n.dir), info.Size(), n.presupuesto)
		}
		t.Logf("%s: %d bytes de %d", filepath.Base(n.dir), info.Size(), n.presupuesto)
	}
}
