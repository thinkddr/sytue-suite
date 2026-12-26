// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

const efimero = "/tmp/ephemeral.keychain-db"

// exportadoFalso es lo que imprime `security find-certificate -a -Z -p` para
// un certificado DER con el selector SHA-1 dado.
func exportadoFalso(der, selector string) string {
	suma := sha256.Sum256([]byte(der))
	return "SHA-256 hash: " + strings.ToUpper(hex.EncodeToString(suma[:])) +
		"\nSHA-1 hash: " + strings.ToUpper(selector) + "\n-----BEGIN CERTIFICATE-----\n" +
		base64.StdEncoding.EncodeToString([]byte(der)) + "\n-----END CERTIFICATE-----\n"
}

// respuestas es un ejecutar que devuelve las salidas en orden y apunta las órdenes.
func respuestas(t *testing.T, salidas ...string) (func(argv, entorno []string) (string, error), *[][]string) {
	var ordenes [][]string
	return func(argv, entorno []string) (string, error) {
		ordenes = append(ordenes, argv)
		if !slices.Equal(entorno, []string{"SYTUE_WIDGETS_APPLE=1"}) {
			t.Errorf("entorno de %q: %q", argv, entorno)
		}
		if len(ordenes) > len(salidas) {
			t.Fatalf("orden de más: %q", argv)
		}
		return salidas[len(ordenes)-1], nil
	}, &ordenes
}

func identidadCon(t *testing.T, ejecutar func(argv, entorno []string) (string, error), plataforma, elegida string) ([]byte, error) {
	t.Helper()
	p := programaDePrueba(t.TempDir(), ejecutar)
	return atrapar(func() []byte { return p.Identidad(plataforma, elegida) })
}

func TestApplePerfilesLaIdentidadSoloValeEnElLlaveroEfimeroYConElEquipoCanonico(t *testing.T) {
	buena, otra := strings.Repeat("a", 40), strings.Repeat("b", 40)
	der := "certificado publico importado"
	lista := " 1) " + buena + ` "Apple Distribution: Sytue (VHC5QW7BZ3)"` + "\n 2) " + otra + ` "Apple Distribution: Otro (ABCDE12345)"`
	salidas := []string{efimero + "\n", lista, exportadoFalso("otro equipo", otra) + exportadoFalso(der, buena)}

	ejecutar, ordenes := respuestas(t, salidas...)
	r, err := identidadCon(t, ejecutar, "ios", "")
	if err != nil || string(r) != der {
		t.Errorf("sin selector: %q %v", r, err)
	}
	if o := *ordenes; len(o) != 3 || !strings.HasSuffix(o[0][1], "apps/fyne/scripts/apple-firma.sh") || o[0][2] != "llavero-efimero" ||
		o[1][len(o[1])-1] != efimero || !slices.Equal(o[2], []string{"security", "find-certificate", "-a", "-Z", "-p", efimero}) {
		t.Errorf("órdenes %q", o)
	}
	ejecutar, _ = respuestas(t, salidas...)
	if r, err := identidadCon(t, ejecutar, "ios", strings.Repeat("AA:", 19)+"AA"); err != nil || string(r) != der {
		t.Errorf("selector con dos puntos: %q %v", r, err)
	}
	ejecutar, _ = respuestas(t, salidas...)
	_, err = identidadCon(t, ejecutar, "ios", otra)
	exigirExcepcion(t, "selector de otro equipo", err, capacidades.ErrValor, "")
	ejecutar, _ = respuestas(t, salidas[0], lista+"\n 3) "+strings.Repeat("c", 40)+` "Apple Distribution: Otro certificado (VHC5QW7BZ3)"`)
	_, err = identidadCon(t, ejecutar, "ios", "")
	exigirExcepcion(t, "dos identidades del equipo", err, capacidades.ErrValor, "")
}

func TestApplePerfilesUnSelectorAmbiguoNoAutenticaCertificadosConSHA1Coincidente(t *testing.T) {
	selector := strings.Repeat("a", 40)
	// Dos DER con el mismo selector SHA-1, cada uno con su SHA-256 real.
	ejecutar, _ := respuestas(t, efimero, " 1) "+selector+` "Apple Distribution: Sytue (VHC5QW7BZ3)"`,
		exportadoFalso("certificado original", selector)+exportadoFalso("certificado colisionado", selector))
	_, err := identidadCon(t, ejecutar, "ios", selector)
	exigirExcepcion(t, "selector ambiguo", err, capacidades.ErrValor, "certificado único")
}

func TestApplePerfilesUnaExportacionInvalidaOSinCertificadoNoSeAcepta(t *testing.T) {
	identidad := " 1) " + strings.Repeat("a", 40) + ` "Apple Distribution: Sytue (VHC5QW7BZ3)"`
	certificado := exportadoFalso("certificado original", strings.Repeat("a", 40))
	suma := sha256.Sum256([]byte("certificado original"))
	casos := map[string]string{
		"vacía":            "",
		"otro selector":    exportadoFalso("otro", strings.Repeat("b", 40)),
		"SHA-256 alterado": strings.Replace(certificado, strings.ToUpper(hex.EncodeToString(suma[:])), strings.Repeat("0", 64), 1),
		"sin SHA-1":        strings.Replace(certificado, "SHA-1 hash:", "hash:", 1),
		"texto delante":    "error de exportación\n" + certificado,
		"base64 roto":      strings.Replace(certificado, "b3JpZ2luYWw=", "@@@", 1),
	}
	for nombre, salida := range casos {
		ejecutar, _ := respuestas(t, efimero, identidad, salida)
		_, err := identidadCon(t, ejecutar, "ios", "")
		exigirExcepcion(t, nombre, err, capacidades.ErrValor, "")
	}
}

func TestApplePerfilesElSelectorSigueSiendoSHA1NoSHA256(t *testing.T) {
	identidad := " 1) " + strings.Repeat("a", 40) + ` "Apple Distribution: Sytue (VHC5QW7BZ3)"`
	for _, selector := range []string{strings.Repeat("a", 39), strings.Repeat("a", 41), strings.Repeat("a", 64), strings.Repeat("g", 40)} {
		ejecutar, _ := respuestas(t, efimero, identidad)
		_, err := identidadCon(t, ejecutar, "ios", selector)
		exigirExcepcion(t, selector, err, capacidades.ErrValor, "")
	}
}

func certificadoAPI(t *testing.T, nombre, der string, attrs ...any) any {
	a := pyjson.O("certificateType", "DISTRIBUTION", "expirationDate", caduca,
		"certificateContent", base64.StdEncoding.EncodeToString([]byte(der)))
	for i := 0; i < len(attrs); i += 2 {
		a = a.Con(attrs[i].(string), attrs[i+1])
	}
	return pyjson.O("id", nombre, "attributes", a)
}

func certificadoCon(t *testing.T, api *apiFalsa, identidad []byte) (string, error) {
	t.Helper()
	p := programaDePrueba(t.TempDir(), sinOrdenes(t))
	return atrapar(func() string { return p.CertificadoDeIdentidad(api, "ios", identidad) })
}

// La huella SHA-1 no autentica certificados remotos: se elige por DER, no por
// nombre ni por orden (el código ni siquiera calcula SHA-1 de lo que da Apple).
func TestApplePerfilesElCertificadoDeLaAPISeEligePorDERNoPorNombreNiOrden(t *testing.T) {
	api := nuevaAPI(t)
	der := "certificado publico importado"
	api.certs = []any{certificadoAPI(t, "otra-clave", "otra clave"), certificadoAPI(t, "correcto", der)}
	elegido, err := certificadoCon(t, api, []byte(der))
	if err != nil || elegido != "correcto" {
		t.Errorf("elegido %q %v", elegido, err)
	}
	if !slices.Equal(api.gets, []string{"/v1/certificates?filter%5BcertificateType%5D=DISTRIBUTION&limit=200"}) {
		t.Errorf("consultas %q", api.gets)
	}
	api.certs[1] = certificadoAPI(t, "correcto", der, "expirationDate", "2020-01-01T00:00:00Z")
	_, err = certificadoCon(t, api, []byte(der))
	exigirExcepcion(t, "certificado caducado", err, capacidades.ErrValor, "")
	if len(api.escritos) > 0 {
		t.Error("escribió")
	}
}

func TestApplePerfilesUnCertificadoRemotoDistintoNoSeAceptaAunqueSHA1Colisionara(t *testing.T) {
	api := nuevaAPI(t)
	api.certs = []any{certificadoAPI(t, "colisionado", "certificado colisionado")}
	_, err := certificadoCon(t, api, []byte("certificado original"))
	exigirExcepcion(t, "otro DER", err, capacidades.ErrValor, "vigente único")
	if len(api.escritos) > 0 {
		t.Error("escribió")
	}
}

func TestApplePerfilesCertificadosDeLaAPIInactivosIncorrectosInvalidosODuplicadosNoSeAceptan(t *testing.T) {
	der := "certificado original"
	casos := map[string][]any{
		"inactivo":           {certificadoAPI(t, "inactivo", der, "activated", false)},
		"otro tipo":          {certificadoAPI(t, "otro-tipo", der, "certificateType", "DEVELOPER_ID_APPLICATION")},
		"contenido inválido": {certificadoAPI(t, "invalido", der, "certificateContent", "@@@")},
		"duplicado":          {certificadoAPI(t, "duplicado-1", der), certificadoAPI(t, "duplicado-2", der)},
	}
	for nombre, certs := range casos {
		api := nuevaAPI(t)
		api.certs = certs
		_, err := certificadoCon(t, api, []byte(der))
		exigirExcepcion(t, nombre, err, capacidades.ErrValor, "")
		if len(api.escritos) > 0 {
			t.Errorf("%s: escribió", nombre)
		}
	}
	// Sin DER (vacío o ausente) no se consulta la API. En Python también lo era
	// un selector en texto; aquí el tipo []byte ya lo impide.
	for _, identidad := range [][]byte{{}, nil} {
		api := nuevaAPI(t)
		_, err := certificadoCon(t, api, identidad)
		exigirExcepcion(t, "sin DER", err, capacidades.ErrValor, "")
		if len(api.gets) > 0 {
			t.Errorf("consultó la API: %q", api.gets)
		}
	}
}

func TestApplePerfilesUnaIdentidadQueFindIdentityVOmiteSoloValeSiVerifyCertLocalPasa(t *testing.T) {
	selector, otra := strings.Repeat("a", 40), strings.Repeat("b", 40)
	der := "developer id g2 publico"
	candidata := " 1) " + selector + ` "Developer ID Application: Sytue (VHC5QW7BZ3)" (CSSMERR_TP_NOT_TRUSTED)` + "\n     0 valid identities found"
	job := t.TempDir()
	llavero := filepath.Join(job, "firma.keychain-db")
	var vistos []string
	rechazar := false
	ejecutar := func(argv, _ []string) (string, error) {
		switch {
		case argv[len(argv)-1] == "llavero-efimero":
			return llavero + "\n", nil
		case slices.Equal(argv, []string{"security", "find-identity", "-v", "-p", "codesigning", llavero}):
			return "     0 valid identities found\n", nil
		case slices.Equal(argv, []string{"security", "find-identity", "-p", "codesigning", llavero}):
			return candidata, nil
		case slices.Equal(argv, []string{"security", "find-certificate", "-a", "-Z", "-p", llavero}):
			return exportadoFalso(der, selector), nil
		case len(argv) == 9 && slices.Equal(argv[:5], []string{"security", "verify-cert", "-L", "-p", "codeSign"}):
			ruta := argv[slices.Index(argv, "-c")+1]
			vistos = append(vistos, ruta)
			if filepath.Dir(ruta) != job {
				t.Errorf("certificado fuera del job: %s", ruta)
			}
			if argv[slices.Index(argv, "-k")+1] != llavero {
				t.Error("verify-cert fuera del llavero efímero")
			}
			if pem, _ := os.ReadFile(ruta); !strings.Contains(string(pem), "-----BEGIN CERTIFICATE-----") {
				t.Error("verify-cert sin PEM")
			}
			if rechazar {
				return "", &ErrorProceso{Argv: argv, Codigo: 1}
			}
			return "", nil
		}
		t.Fatalf("orden inesperada: %q", argv)
		return "", nil
	}
	p := programaDePrueba(t.TempDir(), ejecutar)
	p.Entorno = entornoDe(map[string]string{"SYTUE_APPLE_JOB_DIR": job})
	if r, err := atrapar(func() []byte { return p.Identidad("developerid", "") }); err != nil || string(r) != der {
		t.Errorf("verify-cert la acepta: %q %v", r, err)
	}
	if len(vistos) != 1 {
		t.Fatalf("verify-cert %d veces", len(vistos))
	}
	if _, err := os.Stat(vistos[0]); !os.IsNotExist(err) {
		t.Error("el PEM temporal no se borra")
	}
	rechazar = true
	_, err := atrapar(func() []byte { return p.Identidad("developerid", "") })
	exigirExcepcion(t, "verify-cert la rechaza", err, capacidades.ErrValor, "identidad válida única")
	if _, err := os.Stat(vistos[len(vistos)-1]); !os.IsNotExist(err) {
		t.Error("el PEM temporal no se borra al rechazar")
	}
	ambiguas := candidata + "\n 2) " + otra + ` "Developer ID Application: Otro (VHC5QW7BZ3)" (CSSMERR_TP_NOT_TRUSTED)`
	ejecutar2, _ := respuestas(t, llavero+"\n", "     0 valid identities found\n", ambiguas)
	p.Ejecutar = ejecutar2
	_, err = atrapar(func() []byte { return p.Identidad("developerid", "") })
	exigirExcepcion(t, "dos candidatas", err, capacidades.ErrValor, "identidad válida única")
}

// identidades() replica el \b de la expresión de Python: el nombre del equipo
// cierra con «)» y la huella va entre límites de palabra.
func TestApplePerfilesLasIdentidadesDeFindIdentity(t *testing.T) {
	a, b := strings.Repeat("a", 40), strings.Repeat("B", 40)
	salida := strings.Join([]string{
		" 1) " + a + ` "Apple Distribution: Sytue (VHC5QW7BZ3)"`,
		" 2) " + b + ` "Apple Distribution: Sytue (VHC5QW7BZ3)" (CSSMERR_TP_NOT_TRUSTED)`,
		" 3) x" + a + ` "Apple Distribution: Sytue (VHC5QW7BZ3)"`,
		" 4) " + a + `1 "Apple Distribution: Sytue (VHC5QW7BZ3)"`,
		" 5) " + a + ` "Apple Distribution: Sytue (OTRO)"`,
		" 6) " + a + ` "Developer ID Application: Sytue (VHC5QW7BZ3)"`,
	}, "\n")
	if r := identidades(salida, "Apple Distribution: ", "VHC5QW7BZ3"); !slices.Equal(r, []string{a, strings.ToLower(b)}) {
		t.Errorf("identidades %q", r)
	}
}
