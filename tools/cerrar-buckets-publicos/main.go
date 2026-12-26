// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command cerrar-buckets-publicos corrige la política de los buckets que los
// dejaba PÚBLICOS.
//
//	go run ./tools/cerrar-buckets-publicos [--aplicar]   (sin --aplicar solo informa)
//	go run ./tools/cerrar-buckets-publicos --principal application_id:<uuid> --aplicar
//	go run ./tools/cerrar-buckets-publicos --restaurar   (¡reabre a internet!)
//
// Credenciales: SCW_ACCESS_KEY / SCW_SECRET_KEY del entorno (o `scw config`).
// Necesita la CLI `scw` para listar los buckets.
//
// La política de object storage llevaba un `Allow` de `s3:*` al principal `*`
// condicionado a `SecureTransport = true`, con la intención de exigir TLS. Un
// `Allow` a `*` concede a los anónimos: cualquiera podía listar y descargar los
// buckets con solo usar https (medido el 2026-08-13 contra producción). La forma
// correcta de exigir TLS es DENEGAR cuando no lo hay.
//
// Esta herramienta lee la política de cada bucket, sustituye ese statement por
// su equivalente en Deny y la vuelve a escribir. No toca ningún otro statement:
// los `AllowNamedReaders`/`AllowNamedWriters` y el `AllowAnonymousDownloads` del
// bucket de descargas se conservan tal cual.
//
// Existe porque el arreglo en Terraform (infra/terraform/modules/object-storage)
// es el estado declarado y correcto, pero `tofu plan` contra el estado remoto de
// producción tarda decenas de minutos, y esto era una fuga de datos abierta. Al
// aplicar el módulo después, el estado converge: la política resultante es la
// misma que esto deja.
//
// Antes era deploy/production/cerrar-buckets-publicos.py; opciones, informe y
// códigos de salida son los mismos.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/sigv4"
)

// Identidades internas que SÍ deben acceder. El `Allow` a "*" no solo abría los
// buckets a internet: era también por donde entraban los servicios, así que
// quitarlo a secas dejó a Drive sin poder leer sus blobs (`/readyz` en 503).
// Scaleway evalúa TODO acceso contra la política cuando la hay —no hay bypass
// del dueño como en AWS—, así que hay que nombrarlas. `project_id:` no vale: la
// API lo rechaza como obsoleto en la versión 2023-04-17 de la política.
//
// POR FAMILIA de bucket. Una sola lista para todos era un error al cerrar la
// fuga del 2026-08-13: metía las de Sytue Git en los buckets de la suite
// —tapado por el `DenyForeignPrincipals`, pero conceder y denegar lo mismo en la
// misma política es una trampa para el siguiente que la lea— y, peor, metía las
// de la SUITE en los buckets de Git, donde no hay ningún Deny: `sytue-one-app`
// tenía acceso real al código y los respaldos de la forja. Radio de explosión
// gratis en las dos direcciones.
//
// La IaC entra en todo porque es quien aplica la infraestructura.
const iac = "user_id:1267c666-f29b-4a61-99d6-a187c23eb8fb"

var suite = []string{
	iac,
	"application_id:c09fb787-ed8d-4668-bbb7-a0d66ee62ee5", // sytue-prod-object-storage
	"application_id:f4aeee88-3c21-4a93-b664-b7fb9565cf0c", // sytue-one-app
	"application_id:8d26e530-6b55-41ab-95d6-7f33c9abc793", // lector de descargas
	"application_id:6af022da-e883-4789-bfa1-efa2ed5ee34a", // publicador de descargas
}

var git = []string{
	iac,
	"application_id:38ceffc2-03c9-48b8-ac21-7f285719e584", // forgejo-storage (LFS, adjuntos)
	"application_id:aa5d0dd5-95ce-4337-86bf-7bc193e8b360", // sytue-git-storage
	"application_id:0129960a-6810-400b-8652-c9d7b11555b5", // respaldo diario de Sytue Git
}

// principalesDe dice quién debe poder entrar en ESTE bucket. El nombre manda:
// los `sytue-git-*` son de la forja y el resto de la suite. El tfstate lo
// escribe la IaC, pero también lo lee `sytue-prod-object-storage` al aplicar,
// así que va con la suite.
func principalesDe(bucket, extra string) []string {
	lista := suite
	if strings.HasPrefix(bucket, "sytue-git-") {
		lista = git
	}
	if extra != "" {
		return append(slices.Clone(lista), extra)
	}
	return lista
}

const region = "fr-par"

func main() {
	os.Exit(ejecutar(os.Args, os.Stdout, &s3{
		dominio: "s3." + region + ".scw.cloud",
		esquema: "https",
		http:    &http.Client{Timeout: 30 * time.Second},
		ahora:   time.Now,
	}))
}

// s3 habla con el Object Storage en estilo «virtual host»: <bucket>.<dominio>.
type s3 struct {
	dominio string
	esquema string
	cred    sigv4.Credenciales
	http    *http.Client
	ahora   func() time.Time
}

// peticion lleva `?policy=` al bucket y devuelve el código y el cuerpo, sea
// cual sea el código: solo un fallo de red es error.
func (c *s3) peticion(metodo, bucket string, cuerpo []byte) (int, []byte, error) {
	host := bucket + "." + c.dominio
	var datos io.Reader = http.NoBody
	if len(cuerpo) > 0 {
		datos = bytes.NewReader(cuerpo)
	}
	req, err := http.NewRequestWithContext(context.Background(), metodo, c.esquema+"://"+host+"/?policy=", datos)
	if err != nil {
		return 0, nil, err
	}
	sigv4.Firmar(sigv4.Peticion{Metodo: metodo, Host: host, Ruta: "/", Consulta: "policy=", Cuerpo: cuerpo}, c.cred, c.ahora()).Poner(req.Header)
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	leido, err := io.ReadAll(resp.Body)
	return resp.StatusCode, leido, err
}

// opciones se leen como antes: basta con que la palabra esté en la línea de
// órdenes, en cualquier sitio, y lo demás se ignora.
type opciones struct {
	aplicar, restaurar bool
	// principal añade un Allow para una identidad concreta
	// («application_id:<uuid>» o «user_id:<uuid>»). Es la salida buena cuando el
	// servicio se queda sin acceso: se le nombra en la política en vez de volver
	// a abrir el bucket al mundo.
	principal string
}

func leerOpciones(argv []string) opciones {
	op := opciones{aplicar: slices.Contains(argv, "--aplicar"), restaurar: slices.Contains(argv, "--restaurar")}
	if i := slices.Index(argv, "--principal"); i >= 0 && i+1 < len(argv) {
		op.principal = argv[i+1]
	}
	return op
}

// credencial sale del entorno o, si no está, de `scw config get <campo>`.
func credencial(nombre, campo string) string {
	if v := os.Getenv(nombre); v != "" {
		return v
	}
	salida, err := exec.CommandContext(context.Background(), "scw", "config", "get", campo).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(salida))
}

// listarBuckets usa la CLI de Scaleway, como antes.
func listarBuckets() ([]string, error) {
	// Como antes, no importa con qué código salga: cuenta lo que escribió.
	salida, err := exec.CommandContext(context.Background(), "scw", "object", "bucket", "list", "-o", "json").Output()
	var sale *exec.ExitError
	if err != nil && !errors.As(err, &sale) {
		return nil, err
	}
	if len(bytes.TrimSpace(salida)) == 0 {
		salida = []byte("[]")
	}
	var lista []map[string]any
	if err := json.Unmarshal(salida, &lista); err != nil {
		return nil, fmt.Errorf("la salida de `scw object bucket list` no es una lista JSON: %w", err)
	}
	var buckets []string
	for _, b := range lista {
		nombre, _ := o(b["Name"], b["name"]).(string)
		if nombre != "" {
			buckets = append(buckets, nombre)
		}
	}
	slices.Sort(buckets)
	return buckets, nil
}

func ejecutar(argv []string, salida io.Writer, c *s3) int {
	op := leerOpciones(argv)
	c.cred = sigv4.Credenciales{
		Acceso:  credencial("SCW_ACCESS_KEY", "access-key"),
		Secreto: credencial("SCW_SECRET_KEY", "secret-key"),
		Region:  region,
	}
	if c.cred.Acceso == "" || c.cred.Secreto == "" {
		fmt.Fprintln(salida, "✗ sin credenciales de Scaleway (SCW_ACCESS_KEY/SCW_SECRET_KEY o `scw config`)")
		return 1
	}

	buckets, err := listarBuckets()
	if err != nil {
		fmt.Fprintf(os.Stderr, "cerrar-buckets-publicos: %v\n", err)
		return 1
	}
	if len(buckets) == 0 {
		fmt.Fprintln(salida, "✗ no se pudo listar ningún bucket")
		return 1
	}

	fallos, publicos := 0, 0
	for _, b := range buckets {
		f, abierto, err := revisar(c, b, op, salida)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cerrar-buckets-publicos: %s: %v\n", b, err)
			return 1
		}
		fallos += f
		if abierto {
			publicos++
		}
	}
	// La línea que se mira de un vistazo. Sin ella hay que contar a ojo 19 líneas
	// para saber si queda algo abierto, y es la pregunta que trae aquí a nadie.
	fmt.Fprintln(salida)
	if publicos > 0 {
		aviso := ""
		if !op.aplicar {
			aviso = " — usa --aplicar"
		}
		fmt.Fprintf(salida, "⚠ %d bucket(s) ABIERTOS a internet%s\n", publicos, aviso)
	} else {
		fmt.Fprintln(salida, "✓ ningún bucket abierto a internet")
	}
	if fallos > 0 {
		return 1
	}
	return 0
}

// revisar trata un bucket: lo informa y, con --aplicar, lo corrige. Devuelve
// si falló la escritura y si estaba abierto a internet.
func revisar(c *s3, b string, op opciones, salida io.Writer) (fallo int, abierto bool, err error) {
	estado, cuerpo, err := c.peticion(http.MethodGet, b, nil)
	if err != nil {
		return 0, false, err
	}
	if estado != http.StatusOK {
		fmt.Fprintf(salida, "  %-26s sin política legible (%d)\n", b, estado)
		return 0, false, nil
	}
	politica, err := leerPolitica(cuerpo)
	if err != nil {
		return 0, false, err
	}
	if op.restaurar {
		// VUELVE A ABRIR EL BUCKET A INTERNET. Solo como parada de emergencia
		// si el cierre deja sin servicio a la suite y no se sabe todavía qué
		// identidad nombrar. Deja rastro en la salida a propósito.
		for _, st := range declaraciones(politica) {
			if st["Sid"] == "DenyNonTLSRequests" {
				st["Sid"] = "AllowTLSRequestsOnly"
				st["Effect"] = "Allow"
				st["Condition"] = map[string]any{"Bool": map[string]any{"aws:SecureTransport": "true"}}
			}
		}
		est, _, err := c.peticion(http.MethodPut, b, escribirPolitica(politica))
		if err != nil {
			return 0, false, err
		}
		fmt.Fprintf(salida, "  %-26s ⚠ RESTAURADO A PÚBLICO (%d)\n", b, est)
		return 0, false, nil
	}

	cambiada, abierto := corregir(politica, principalesDe(b, op.principal))
	if !cambiada {
		fmt.Fprintf(salida, "  %-26s ya estaba bien\n", b)
		return 0, abierto, nil
	}
	if !op.aplicar {
		// Distinguir las dos cosas: un bucket abierto a internet es una fuga, y
		// que le falte una identidad interna es una molestia. Decir «PÚBLICO» a
		// las dos convierte el informe en ruido.
		que := "cerrado, pero le faltan identidades internas"
		if abierto {
			que = "PÚBLICO"
		}
		fmt.Fprintf(salida, "  %-26s %s — se corregiría (usa --aplicar)\n", b, que)
		return 0, abierto, nil
	}
	est, resp, err := c.peticion(http.MethodPut, b, escribirPolitica(politica))
	if err != nil {
		return 0, abierto, err
	}
	if est == http.StatusOK || est == http.StatusNoContent {
		fmt.Fprintf(salida, "  %-26s ✓ corregido\n", b)
		return 0, abierto, nil
	}
	fmt.Fprintf(salida, "  %-26s ✗ error al escribir (%d): %s\n", b, est, comopython.ReprBytes(resp[:min(len(resp), 120)]))
	return 1, abierto, nil
}
