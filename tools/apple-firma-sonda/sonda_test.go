// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Regresiones de la sonda de firma sin claves, sin acceso al llavero y sin
// firmar de verdad (fueron apple_firma_sonda-test.py y después
// tools/pruebasfyne/apple_firma_sonda_test.go). El doble `herramientas`
// sustituye en proceso a codesign/security/openssl; la sonda es la real.

const (
	sondaNombre  = "Developer ID Application: Sytue"
	sondaLlavero = "/tmp/probe.keychain-db"
	sondaRaices  = "/System/Library/Keychains/SystemRootCertificates.keychain"
)

var (
	sondaSelector     = strings.Repeat("A", 40)
	sondaOtroSelector = strings.Repeat("B", 40)
	sondaDER          = []byte("expected public certificate")
	sondaOtroDER      = []byte("another public certificate")
)

// exportado es lo que imprime `security find-certificate -Z -p` de un DER.
func exportado(der []byte, selector string) string {
	return "SHA-256 hash: " + huella(der) + "\nSHA-1 hash: " + selector + "\n" +
		string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

type herramientas struct {
	t              *testing.T
	comandos       [][]string
	certificados   string
	globales       bool
	hojas          map[int][]byte
	verificar      int
	extraer        int
	firmar         int
	exportar       int
	identidades    int
	sinHoja        bool
	firmas         int
	firmasFallidas map[int]bool
	// retocar cambia la respuesta, como las subclases del original.
	retocar func(argv []string, p *proceso)
}

func nuevasHerramientas(t *testing.T) *herramientas {
	t.Helper()
	return &herramientas{t: t, certificados: exportado(sondaDER, sondaSelector), hojas: map[int][]byte{}, firmasFallidas: map[int]bool{}}
}

func (h *herramientas) correr(argv []string) (proceso, error) {
	h.comandos = append(h.comandos, slices.Clone(argv))
	p := proceso{}
	dos := strings.Join(argv[:min(2, len(argv))], " ")
	switch {
	case dos == "codesign -f":
		h.firmas++
		p.Codigo = h.firmar
		if p.Codigo == 0 && h.firmasFallidas[h.firmas] {
			p.Codigo = 1
		}
	case dos == "codesign --verify":
		p.Codigo = h.verificar
	case dos == "codesign -d":
		p.Codigo = h.extraer
		_, prefijo, _ := strings.Cut(argv[2], "=")
		partes := strings.Split(filepath.Base(argv[len(argv)-1]), "-")
		indice, err := strconv.Atoi(partes[len(partes)-1])
		if err != nil {
			h.t.Fatal(err)
		}
		if !h.sinHoja {
			hoja, hay := h.hojas[indice]
			if !hay {
				hoja = sondaDER
			}
			h.escribir(prefijo+"0", hoja)
		}
		// Un certificado esperado en el índice 1 no puede sustituir a una hoja ausente.
		h.escribir(prefijo+"1", sondaDER)
	case dos == "security find-identity":
		p.Codigo = h.identidades
		p.Salida = " 1) " + sondaSelector + ` "` + sondaNombre + "\"\n"
		if h.globales && argv[len(argv)-1] != sondaLlavero {
			p.Salida += " 2) " + sondaOtroSelector + ` "` + sondaNombre + "\"\n"
		}
	case dos == "security find-certificate":
		switch argv[len(argv)-1] {
		case sondaLlavero:
			p.Salida, p.Codigo = h.certificados, h.exportar
		case sondaNombre:
			p.Salida = exportado(sondaOtroDER, sondaOtroSelector)
		case sondaRaices:
		default:
			h.t.Fatalf("find-certificate inesperado: %q", argv)
		}
	case argv[0] == "openssl", dos == "security list-keychains", dos == "security show-keychain-info", dos == "security verify-cert":
	default:
		h.t.Fatalf("orden inesperada: %q", argv)
	}
	if h.retocar != nil {
		h.retocar(argv, &p)
	}
	return p, nil
}

func (h *herramientas) escribir(ruta string, datos []byte) {
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		h.t.Fatal(err)
	}
}

func sondearCon(t *testing.T, h *herramientas) map[string]any {
	t.Helper()
	r, err := sondear(sondaLlavero, sondaNombre, h.correr)
	if err != nil {
		t.Fatalf("sondear: %v", err)
	}
	return r
}

func firmasOK(r map[string]any) []bool {
	firmas, _ := r["signatures"].([]any)
	l := make([]bool, 0, len(firmas))
	for _, f := range firmas {
		firma, _ := f.(map[string]any)
		l = append(l, firma["ok"] == true)
	}
	return l
}

func TestSondaLosCertificadosExportadosSeIndexanPorSHA256(t *testing.T) {
	carpeta := t.TempDir()
	archivos, metadatos, err := certificadosPublicos(exportado(sondaDER, sondaSelector), carpeta, "cert", nuevasHerramientas(t).correr)
	if err != nil {
		t.Fatal(err)
	}
	if len(archivos) != 1 || archivos[huella(sondaDER)] == "" {
		t.Fatalf("un solo fichero, por su SHA-256: %v", archivos)
	}
	texto, err := os.ReadFile(archivos[huella(sondaDER)])
	if err != nil {
		t.Fatal(err)
	}
	if der, err := pemADer(string(texto)); err != nil || !bytes.Equal(der, sondaDER) {
		t.Errorf("el PEM guardado no es el DER exportado: %q %v", der, err)
	}
	if sha1 := metadatos[0].(map[string]any)["sha1"]; sha1 != sondaSelector { //nolint:forcetypeassert // forma fija.
		t.Errorf("el selector SHA-1 no queda en los metadatos: %v", sha1)
	}
	selectores, err := certificadosPorSelector(metadatos)
	if err != nil || len(selectores) != 1 || selectores[sondaSelector] != huella(sondaDER) {
		t.Errorf("selector → huella: %v %v", selectores, err)
	}
}

func TestSondaExportacionSinHuellaOConHuellaDistintaFallaCerrada(t *testing.T) {
	casos := map[string]string{
		"PEM sin huellas":         string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: sondaDER})),
		"huella SHA-256 alterada": strings.Replace(exportado(sondaDER, sondaSelector), huella(sondaDER), strings.Repeat("0", 64), 1),
	}
	for nombre, texto := range casos {
		_, _, err := certificadosPublicos(texto, t.TempDir(), "cert", nuevasHerramientas(t).correr)
		if tipoDeError(err) != "ValueError" || err == nil {
			t.Errorf("%s: se esperaba ValueError y fue %v", nombre, err)
		}
	}
}

func TestSondaElMismoSelectorAntiguoParaCertificadosDistintosSeRechaza(t *testing.T) {
	// Modela una colisión SHA-1 sin usar un hash débil ni credenciales reales.
	h := nuevasHerramientas(t)
	h.certificados += exportado(sondaOtroDER, sondaSelector)
	_, err := sondear(sondaLlavero, sondaNombre, h.correr)
	if err == nil || tipoDeError(err) != "ValueError" || !strings.Contains(err.Error(), "ambiguo") {
		t.Errorf("selector ambiguo: %v", err)
	}
}

func TestSondaExportarDosVecesElMismoCertificadoNoEsAmbiguo(t *testing.T) {
	h := nuevasHerramientas(t)
	h.certificados += exportado(sondaDER, sondaSelector)
	if r := sondearCon(t, h); r["production_ok"] != true {
		t.Errorf("production_ok: %v", r)
	}
}

func TestSondaHojaValidaConservaLosSelectoresNativosYLaSondaEnFrio(t *testing.T) {
	h := nuevasHerramientas(t)
	r := sondearCon(t, h)
	if r["production_ok"] != true || r["expected_signatures"] != 5 {
		t.Fatalf("production_ok y 5 firmas esperadas: %v", r)
	}
	for i, f := range r["signatures"].([]any) { //nolint:forcetypeassert // forma fija.
		firma := f.(map[string]any) //nolint:forcetypeassert // forma fija.
		cadena, _ := firma["chain"].([]any)
		if firma["ok"] != true || len(cadena) == 0 || cadena[0].(map[string]any)["sha256"] != huella(sondaDER) { //nolint:forcetypeassert // forma fija.
			t.Errorf("la cadena de la firma %d no empieza por la hoja esperada: %v", i, firma)
		}
	}
	var firmas, politicas []int
	var selectores []string
	for i, c := range h.comandos {
		switch {
		case c[0] == "codesign" && c[1] == "-f":
			firmas = append(firmas, i)
			selectores = append(selectores, c[3])
		case c[0] == "security" && c[1] == "verify-cert":
			politicas = append(politicas, i)
			if !slices.Contains(c, "-L") {
				t.Errorf("verify-cert sin -L: %q", c)
			}
		case c[0] == "codesign" && c[1] == "-d":
			if len(c) != 4 || !strings.HasPrefix(c[2], "--extract-certificates=") {
				t.Errorf("extracción con forma inesperada: %q", c)
			}
		}
	}
	if len(firmas) == 0 || firmas[0] != 0 {
		t.Errorf("la primera orden tiene que ser la firma en frío: %q", h.comandos[0])
	}
	if want := []string{sondaNombre, sondaNombre, sondaNombre, sondaSelector, sondaSelector}; !slices.Equal(selectores, want) {
		t.Errorf("selectores de codesign: %q", selectores)
	}
	politicasR, _ := r["policies"].([]any)
	if len(politicasR) != 4 {
		t.Errorf("se esperaban 4 políticas: %v", politicasR)
	}
	tipos := map[any]bool{}
	for _, p := range politicasR {
		politica := p.(map[string]any) //nolint:forcetypeassert // forma fija.
		if politica["sha256"] != huella(sondaDER) {
			t.Errorf("política sobre otro certificado: %v", politica)
		}
		tipos[politica["policy"]] = true
	}
	if len(tipos) != 2 || !tipos["basic"] || !tipos["codeSign"] {
		t.Errorf("las políticas tienen que ser basic y codeSign: %v", politicasR)
	}
	if len(firmas) > 0 && len(politicas) > 0 && firmas[len(firmas)-1] >= politicas[0] {
		t.Errorf("las políticas se comprueban después de todas las firmas")
	}
}

func TestSondaOtraHojaSeRechazaAunqueCodesignVerifique(t *testing.T) {
	h := nuevasHerramientas(t)
	for i := range 5 {
		h.hojas[i] = sondaOtroDER
	}
	r := sondearCon(t, h)
	if r["production_ok"] != false || !slices.Equal(firmasOK(r), []bool{false, false, false, false, false}) {
		t.Errorf("ninguna firma vale: %v", firmasOK(r))
	}
}

func TestSondaSinHojaNoSeSustituyePorElIntermedioEsperado(t *testing.T) {
	h := nuevasHerramientas(t)
	h.sinHoja = true
	r := sondearCon(t, h)
	if r["production_ok"] != false || !slices.Equal(firmasOK(r), []bool{false, false, false, false, false}) {
		t.Errorf("ninguna firma vale: %v", firmasOK(r))
	}
}

func TestSondaFallosDeCodesignYDeExportacionNoPasan(t *testing.T) {
	for _, opcion := range []string{"verificar", "extraer", "firmar", "exportar", "identidades"} {
		t.Run(opcion, func(t *testing.T) {
			h := nuevasHerramientas(t)
			campos := map[string]*int{
				"verificar": &h.verificar, "extraer": &h.extraer, "firmar": &h.firmar,
				"exportar": &h.exportar, "identidades": &h.identidades,
			}
			*campos[opcion] = 1
			if r := sondearCon(t, h); r["production_ok"] != false {
				t.Errorf("production_ok: %v", r)
			}
		})
	}
}

func TestSondaUnFalloEnFrioNoLoTapanFirmasValidasPosteriores(t *testing.T) {
	h := nuevasHerramientas(t)
	h.firmasFallidas[1] = true
	r := sondearCon(t, h)
	if r["production_ok"] != false || !slices.Equal(firmasOK(r), []bool{false, true, true, true, true}) {
		t.Errorf("firmas: %v", firmasOK(r))
	}
}

func TestSondaUnFalloPorNombreNoLoTapanLosSelectoresPorHash(t *testing.T) {
	h := nuevasHerramientas(t)
	h.firmasFallidas = map[int]bool{1: true, 2: true, 3: true}
	r := sondearCon(t, h)
	if r["production_ok"] != false || !slices.Equal(firmasOK(r), []bool{false, false, false, true, true}) {
		t.Errorf("firmas: %v", firmasOK(r))
	}
}

func TestSondaLaBusquedaGlobalPorNombreUsaElCertificadoExportadoYElLlaveroSigueLocal(t *testing.T) {
	h := nuevasHerramientas(t)
	h.globales = true
	for i := range 5 {
		h.hojas[i] = sondaOtroDER
	}
	r := sondearCon(t, h)
	if r["production_ok"] != true {
		t.Errorf("production_ok: %v", r)
	}
	if fuera, _ := r["identities_outside_ephemeral"].([]string); !slices.Equal(fuera, []string{sondaOtroSelector}) {
		t.Errorf("identidades fuera del llavero efímero: %v", r["identities_outside_ephemeral"])
	}
	if !slices.Equal(firmasOK(r), []bool{true, true, false, false, false}) {
		t.Errorf("firmas: %v", firmasOK(r))
	}
	buscada := []string{"security", "find-certificate", "-a", "-Z", "-p", "-c", sondaNombre}
	if !slices.ContainsFunc(h.comandos, func(c []string) bool { return slices.Equal(c, buscada) }) {
		t.Error("no exporta el certificado buscado por nombre")
	}
}

func TestSondaUnaColisionDeSelectorEntreLlaverosSeRechaza(t *testing.T) {
	h := nuevasHerramientas(t)
	h.globales = true
	h.retocar = func(argv []string, p *proceso) {
		if argv[1] == "find-certificate" && argv[len(argv)-1] == sondaNombre {
			p.Salida += exportado(sondaOtroDER, sondaSelector)
		}
	}
	_, err := sondear(sondaLlavero, sondaNombre, h.correr)
	if err == nil || tipoDeError(err) != "ValueError" || !strings.Contains(err.Error(), "ambiguo") {
		t.Errorf("colisión global: %v", err)
	}
}

func TestSondaUnaIdentidadGlobalSinCertificadoExportadoNoSeFiaPorSelector(t *testing.T) {
	h := nuevasHerramientas(t)
	h.globales = true
	h.retocar = func(argv []string, p *proceso) {
		if argv[1] == "find-certificate" && argv[len(argv)-1] == sondaNombre {
			p.Salida = ""
		}
	}
	if r := sondearCon(t, h); r["production_ok"] != false {
		t.Errorf("production_ok: %v", r)
	}
}

// --- más allá del original: la línea impresa, la salida y los errores ---

func TestSondaPrincipalSoloEnUnJobDePrueba(t *testing.T) {
	for _, entorno := range []map[string]string{
		{}, {"GITHUB_ACTIONS": "true"}, {"SYTUE_PRUEBA": "si"}, {"GITHUB_ACTIONS": "1", "SYTUE_PRUEBA": "si"},
	} {
		var salidaOK, errores bytes.Buffer
		codigo := principal([]string{sondaLlavero, sondaNombre}, func(k string) string { return entorno[k] },
			func([]string) (proceso, error) { t.Fatal("no se ejecuta nada"); return proceso{}, nil }, &salidaOK, &errores)
		if codigo != 1 || salidaOK.Len() != 0 ||
			errores.String() != "sonda: solo en un job de GitHub Actions (runner sytue-macos) con SYTUE_PRUEBA=si\n" {
			t.Errorf("%v: %d %q %q", entorno, codigo, salidaOK.String(), errores.String())
		}
	}
}

func TestSondaPrincipalImprimeElJSONOrdenadoYSaleSegunProduccion(t *testing.T) {
	entorno := map[string]string{"GITHUB_ACTIONS": "true", "SYTUE_PRUEBA": "si"}
	for _, caso := range []struct {
		verificar int
		codigo    int
	}{{0, 0}, {1, 1}} {
		h := nuevasHerramientas(t)
		h.verificar = caso.verificar
		var salidaOK, errores bytes.Buffer
		codigo := principal([]string{sondaLlavero, sondaNombre}, func(k string) string { return entorno[k] }, h.correr, &salidaOK, &errores)
		linea, hay := strings.CutPrefix(salidaOK.String(), "SYTUE_FIRMA_SONDA=")
		if codigo != caso.codigo || !hay || !strings.HasSuffix(linea, "}\n") || strings.Count(linea, "\n") != 1 {
			t.Fatalf("salida %d: %q", codigo, salidaOK.String())
		}
		var r map[string]any
		if err := json.Unmarshal([]byte(linea), &r); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(linea, `{"certificates": [{"metadata": {"output": "", "status": 0}, "sha1": "`) {
			t.Errorf("no es json.dumps(sort_keys=True): %q", linea[:80])
		}
	}
}

func TestSondaPrincipalUnErrorSoloDejaSuTipo(t *testing.T) {
	entorno := map[string]string{"GITHUB_ACTIONS": "true", "SYTUE_PRUEBA": "si"}
	h := nuevasHerramientas(t)
	h.certificados = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: sondaDER}))
	var salidaOK, errores bytes.Buffer
	codigo := principal([]string{sondaLlavero, sondaNombre}, func(k string) string { return entorno[k] }, h.correr, &salidaOK, &errores)
	if codigo != 1 || salidaOK.String() != "SYTUE_FIRMA_SONDA={\"error_type\": \"ValueError\", \"production_ok\": false}\n" {
		t.Errorf("%d %q", codigo, salidaOK.String())
	}
	sinOrden := func([]string) (proceso, error) {
		return proceso{}, &os.PathError{Op: "fork/exec", Path: "codesign", Err: os.ErrNotExist}
	}
	salidaOK.Reset()
	principal([]string{sondaLlavero, sondaNombre}, func(k string) string { return entorno[k] }, sinOrden, &salidaOK, &errores)
	if salidaOK.String() != "SYTUE_FIRMA_SONDA={\"error_type\": \"FileNotFoundError\", \"production_ok\": false}\n" {
		t.Errorf("%q", salidaOK.String())
	}
}

func TestSondaSalidaGuardaLosUltimos5000Caracteres(t *testing.T) {
	r := salida(proceso{Codigo: 3, Salida: strings.Repeat("a", 4000), Errores: strings.Repeat("ñ", 2000)})
	texto, _ := r["output"].(string)
	if r["status"] != 3 || len([]rune(texto)) != 5000 || !strings.HasSuffix(texto, strings.Repeat("ñ", 2000)) || !strings.HasPrefix(texto, "aaa") {
		t.Errorf("salida: %d caracteres", len([]rune(texto)))
	}
}

func TestSondaBase64ComoBinascii(t *testing.T) {
	bien := base64.StdEncoding.EncodeToString([]byte("expected public certificate!"))
	for entrada, esperado := range map[string]string{
		bien: "expected public certificate!",
		" \n" + bien[:10] + "\n" + bien[10:] + "\n": "expected public certificate!",
		"YWJj=ZGVm": "abcdef",
		"YWI=":      "ab",
		"YQ==":      "a",
		"YQ===":     "a",
		"YQ==Zg==":  "a\x06`",
		"Y=WJj":     "abc",
		"Y*W*J*j":   "abc",
	} {
		got, err := base64Laxo(entrada)
		if err != nil || string(got) != esperado {
			t.Errorf("%q → %q %v", entrada, got, err)
		}
	}
	for _, entrada := range []string{"YWJjZ", "YWJjZG", "YQ", "YQ=", "YWI=Zg==", "YQ==x"} {
		if _, err := base64Laxo(entrada); tipoDeError(err) != "Error" {
			t.Errorf("%q: se esperaba binascii.Error y fue %v", entrada, err)
		}
	}
}

func TestSondaEjecutarDeVerdad(t *testing.T) {
	r, err := ejecutar([]string{"sh", "-c", `printf 'a\r\nb\rc'; printf 'e' >&2; exit 3`})
	if err != nil || r.Codigo != 3 || r.Salida != "a\nb\nc" || r.Errores != "e" {
		t.Errorf("%+v %v", r, err)
	}
	r, err = ejecutar([]string{"sh", "-c", `kill -TERM $$`})
	if err != nil || r.Codigo != -15 {
		t.Errorf("señal: %+v %v", r, err)
	}
	if _, err = ejecutar([]string{"sh", "-c", `printf '\377'`}); tipoDeError(err) != "UnicodeDecodeError" {
		t.Errorf("no UTF-8: %v", err)
	}
	if _, err = ejecutar([]string{"/no/existe/codesign"}); tipoDeError(err) != "FileNotFoundError" {
		t.Errorf("sin orden: %v", err)
	}
}
