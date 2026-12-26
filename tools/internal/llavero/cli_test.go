// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/llavero"
	"git.sytue.eu/sytue/one/tools/internal/llavero/llaverotest"
)

// La CLI de Codemagic solo LEE material de firma existente, con destinos dentro
// del job y la clave por el entorno; sus fallos salen como un código fijo.

func TestNoDelegaLaCreacionDeRecursosEnLaCLI(t *testing.T) {
	j := nuevoJob(t)
	j.Crear()
	j.Llavero.Correr = func([]string, []string, time.Duration) (int, []byte, []byte, error) {
		t.Fatal("la CLI no debía llegar a ejecutarse")
		return 0, nil, nil, nil
	}
	for _, args := range [][]string{
		{"certificates", "create"},
		{"fetch-signing-files", "eu.sytue.contacts", "--create"},
		{"certificates", "list", "--p12-password", "caller-controlled"},
	} {
		motivo(t, strings.Join(args, " "), j.Llavero.Accion("cli", args), "")
	}
}

type cliPreparada struct {
	job               *llaverotest.Job
	carpeta, programa string
	clave, password   string
}

// prepararCLI crea el llavero, la carpeta de certificados del job y una «CLI»
// que nunca se ejecuta. La clave es un PEM sintético sin material criptográfico.
func prepararCLI(t *testing.T) cliPreparada {
	t.Helper()
	j := nuevoJob(t)
	estado := j.Crear()
	c := cliPreparada{job: j, carpeta: filepath.Join(filepath.Dir(estado), "certificates.synthetic")}
	mkdir(t, c.carpeta, 0o700)
	c.programa = filepath.Join(filepath.Dir(estado), "cm", "bin", "app-store-connect")
	if err := os.MkdirAll(filepath.Dir(c.programa), 0o700); err != nil {
		t.Fatal(err)
	}
	escribir(t, c.programa, "synthetic CLI fixture; never executed", 0o700)
	tipo := "RSA PRIVATE KEY"
	c.clave = "-----BEGIN " + tipo + "-----\nc3ludGhldGljIGZpeHR1cmU=\n-----END " + tipo + "-----\n"
	var datos map[string]any
	if err := json.Unmarshal([]byte(leer(t, estado)), &datos); err != nil {
		t.Fatal(err)
	}
	c.password, _ = datos["password"].(string)
	return c
}

func entornoComoMapa(entorno []string) map[string]string {
	res := map[string]string{}
	for _, kv := range entorno {
		k, v, _ := strings.Cut(kv, "=")
		res[k] = v
	}
	return res
}

func TestLaCLILectoraConfinaDestinosYNoVuelcaMaterial(t *testing.T) {
	c := prepararCLI(t)
	t.Setenv("CERTIFICATE_PRIVATE_KEY", c.clave)
	for _, orden := range [][]string{{"certificates", "list", "--save"}, {"fetch-signing-files", "eu.sytue.contacts"}} {
		t.Run(strings.Join(orden, " "), func(t *testing.T) {
			var argv, entorno []string
			c.job.Llavero.Correr = func(a, e []string, _ time.Duration) (int, []byte, []byte, error) {
				argv, entorno = a, e
				return 0, []byte("private fixture"), []byte("private fixture"), nil
			}
			var salida bytes.Buffer
			c.job.Llavero.Salida = &salida
			args := append(slices.Clone(orden), "--certificates-dir", c.carpeta, "--certificate-key", "@env:CERTIFICATE_PRIVATE_KEY")
			bien(t, "cli", c.job.Llavero.Accion("cli", args))
			perfiles := filepath.Join(filepath.Dir(c.carpeta), "perfiles-apple")
			if argv[0] != c.programa || argv[slices.Index(argv, "--profiles-dir")+1] != perfiles ||
				argv[slices.Index(argv, "--p12-password")+1] != c.password {
				t.Fatalf("argv: %q", argv)
			}
			if entornoComoMapa(entorno)["CERTIFICATE_PRIVATE_KEY"] != c.clave || strings.Contains(strings.Join(argv, " "), c.clave) {
				t.Fatal("la clave no va por el entorno o va en argv")
			}
			if salida.Len() != 0 {
				t.Fatalf("volcó la salida de la CLI: %q", salida.String())
			}
		})
	}
	bien(t, "limpiar", c.job.Llavero.Accion("limpiar", nil))
}

func TestLaCLILimpiaEntornoYClasificaFallosSinVolcarSalida(t *testing.T) {
	c := prepararCLI(t)
	args := []string{
		"fetch-signing-files", "eu.sytue.calendar", "--platform", "IOS", "--type", "IOS_APP_STORE",
		"--strict-match-identifier", "--certificates-dir", c.carpeta, "--certificate-key", "@env:CERTIFICATE_PRIVATE_KEY",
	}
	// 1. Higiene del entorno: fuera CERTIFICATE_PRIVATE_KEY_PASSWORD (vacía o con
	// valor) y las APP_STORE_CONNECT_* opcionales vacías heredadas de Codemagic.
	for _, pwd := range []string{"", "frase-de-paso-ajena"} {
		t.Run("higiene/"+pwd, func(t *testing.T) {
			for k, v := range map[string]string{
				"CERTIFICATE_PRIVATE_KEY": c.clave, "CERTIFICATE_PRIVATE_KEY_PASSWORD": pwd,
				"APP_STORE_CONNECT_ISSUER_ID": "issuer-ok", "APP_STORE_CONNECT_KEY_IDENTIFIER": "KEYID12345",
				"APP_STORE_CONNECT_PRIVATE_KEY": "pem-api", "APP_STORE_CONNECT_API_UNAUTHORIZED_RETRIES": "",
				"APP_STORE_CONNECT_DISABLE_JWT_CACHE": "true",
			} {
				t.Setenv(k, v)
			}
			var entorno map[string]string
			c.job.Llavero.Correr = func(_, e []string, _ time.Duration) (int, []byte, []byte, error) {
				entorno = entornoComoMapa(e)
				return 0, nil, nil, nil
			}
			bien(t, "cli", c.job.Llavero.Accion("cli", args))
			_, conPwd := entorno["CERTIFICATE_PRIVATE_KEY_PASSWORD"]
			_, conVacia := entorno["APP_STORE_CONNECT_API_UNAUTHORIZED_RETRIES"]
			if conPwd || conVacia || entorno["APP_STORE_CONNECT_DISABLE_JWT_CACHE"] != "true" || entorno["APP_STORE_CONNECT_ISSUER_ID"] != "issuer-ok" {
				t.Fatalf("entorno de la CLI: pwd %v, vacía %v, %v", conPwd, conVacia, entorno)
			}
		})
	}
	// 2. Clasificación en lista blanca: nunca texto arbitrario ni secretos.
	t.Setenv("CERTIFICATE_PRIVATE_KEY", c.clave)
	centinela := "SECRETO_NO_FILTRAR_12345"
	for _, caso := range []struct {
		nombre, motivo, salida, errores string
		codigo                          int
	}{
		{"clave_invalida", "consulta_clave_certificado_invalida", "", "error: argument --certificate-key: Not a valid certificate private key (" + centinela + ")", 2},
		{"certificado_no_coincide", "consulta_certificado_no_coincide_con_clave", "", "\x1b[31mDid not find Signing certificates with type DISTRIBUTION, IOS_DISTRIBUTION " + centinela + "\x1b[0m", 1},
		{"perfil_no_encontrado", "consulta_perfil_no_encontrado", "", `Did not find IOS_APP_STORE Profiles for Bundle IDs: "eu.sytue.calendar" ` + centinela, 1},
		{"bundle_no_encontrado", "consulta_bundle_id_no_encontrado", "", "Did not find Bundle IDs with identifier eu.sytue.calendar " + centinela, 1},
		{"api_403", "consulta_api_apple_sin_permiso_403", "", "GET https://api.appstoreconnect.apple.com/v1/certificates returned 403: FORBIDDEN_ERROR " + centinela, 1},
		{"api_401", "consulta_api_apple_no_autorizada_401", "", "GET https://api.appstoreconnect.apple.com/v1/certificates returned 401: NOT_AUTHORIZED " + centinela, 1},
		{"api_5xx", "consulta_api_apple_red_o_servidor", "", "GET https://api.appstoreconnect.apple.com/v1/certificates returned 503: " + centinela, 1},
		{"p12_fallo", "consulta_exportacion_p12_fallo", "", "Unable to export certificate: Failed to create PKCS12 container " + centinela, 1},
		{"excepcion_interna", "consulta_cli_excepcion_interna", "", `Executing "app-store-connect fetch-signing-files" failed unexpectedly. ` + centinela, 9},
		{"argumentos", "consulta_argumentos_cli_invalidos", "", "error: argument --platform: invalid choice " + centinela, 2},
		{"desconocido", "consulta_de_material_existente_fallo", "otro fallo " + centinela, "", 1},
	} {
		t.Run("fallo/"+caso.nombre, func(t *testing.T) {
			c.job.Llavero.Correr = func([]string, []string, time.Duration) (int, []byte, []byte, error) {
				return caso.codigo, []byte(caso.salida), []byte(caso.errores), nil
			}
			var salida bytes.Buffer
			c.job.Llavero.Salida = &salida
			err := c.job.Llavero.Accion("cli", args)
			motivo(t, caso.nombre, err, caso.motivo)
			if salida.Len() != 0 || strings.Contains(err.Error(), centinela) {
				t.Fatal("volcó la salida o filtró el centinela")
			}
		})
	}
	c.job.Llavero.Correr = func([]string, []string, time.Duration) (int, []byte, []byte, error) {
		return 0, nil, nil, os.ErrDeadlineExceeded
	}
	motivo(t, "sin CLI", c.job.Llavero.Accion("cli", args), "consulta_de_material_no_disponible")
	bien(t, "limpiar", c.job.Llavero.Accion("limpiar", nil))
}

func TestLaCLIConfinaElDirectorioYLaClave(t *testing.T) {
	c := prepararCLI(t)
	fuera := filepath.Join(c.job.Raiz, "certificates.fuera")
	mkdir(t, fuera, 0o700)
	for _, caso := range []struct {
		args   []string
		motivo string
	}{
		{[]string{"fetch-signing-files", "x", "--certificates-dir", fuera, "--certificate-key", "@env:CERTIFICATE_PRIVATE_KEY"}, "certificados_fuera_del_job"},
		{[]string{"fetch-signing-files", "x", "--certificates-dir", c.carpeta, "--certificate-key", "@file:/x"}, "clave_fuera_del_contrato"},
		{[]string{"fetch-signing-files", "x", "--certificates-dir", c.carpeta}, "destino_o_clave_no_unicos"},
		{[]string{"fetch-signing-files", "x", "--certificate-key", "@env:CERTIFICATE_PRIVATE_KEY", "--certificates-dir"}, "falta_directorio_certificados"},
		{[]string{"fetch-signing-files", "--otra"}, "opcion_cli_fuera_del_contrato"},
		{[]string{"bundle-ids", "list"}, "solo_lecturas_de_firma_existente"},
		{nil, "solo_lecturas_de_firma_existente"},
	} {
		motivo(t, strings.Join(caso.args, " "), c.job.Llavero.Accion("cli", caso.args), caso.motivo)
	}
}

func TestPrincipalPublicaSoloElMotivo(t *testing.T) {
	j := nuevoJob(t)
	var errores bytes.Buffer
	if c := llavero.Principal(j.Llavero, []string{"otra"}, &errores); c != 2 || !strings.HasPrefix(errores.String(), "uso: apple-llavero") {
		t.Fatalf("acción desconocida: %d %q", c, errores.String())
	}
	errores.Reset()
	t.Setenv("SYTUE_APPLE_SIGNING_STATE", filepath.Join(j.Raiz, "no", "estado.json"))
	if c := llavero.Principal(j.Llavero, []string{"ruta"}, &errores); c != 1 ||
		errores.String() != `{"status": "owned_keychain_operation_stopped", "reason": "estado_fuera_del_job"}`+"\n" {
		t.Fatalf("ruta sin estado: %d %q", c, errores.String())
	}
	errores.Reset()
	os.Unsetenv("SYTUE_APPLE_SIGNING_STATE") //nolint:errcheck,gosec // t.Setenv lo restaura.
	if c := llavero.Principal(j.Llavero, []string{"limpiar"}, &errores); c != 1 ||
		errores.String() != `{"status": "owned_keychain_operation_stopped", "reason": "KeyError"}`+"\n" {
		t.Fatalf("limpiar sin estado: %d %q", c, errores.String())
	}
}
