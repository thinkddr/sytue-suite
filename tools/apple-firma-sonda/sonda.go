// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// errorPython es una excepción de Python con su nombre: lo único que la sonda
// imprime de un fallo es `error_type`.
type errorPython struct {
	Tipo    string
	Mensaje string
}

func (e *errorPython) Error() string { return e.Tipo + ": " + e.Mensaje }

func errorDeValor(mensaje string) error { return &errorPython{Tipo: "ValueError", Mensaje: mensaje} }

// tipoDeError es `type(error).__name__` de lo que habría lanzado Python.
func tipoDeError(err error) string {
	var py *errorPython
	switch {
	case errors.As(err, &py):
		return py.Tipo
	case errors.Is(err, exec.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return "FileNotFoundError"
	case errors.Is(err, fs.ErrExist):
		return "FileExistsError"
	case errors.Is(err, fs.ErrPermission):
		return "PermissionError"
	case errors.Is(err, syscall.ENOTDIR):
		return "NotADirectoryError"
	case errors.Is(err, syscall.EISDIR):
		return "IsADirectoryError"
	}
	return "OSError"
}

// proceso es el CompletedProcess de `subprocess.run(..., text=True)`.
type proceso struct {
	Codigo  int
	Salida  string
	Errores string
}

// correrFn sustituye a subprocess.run en las pruebas.
type correrFn func(argv []string) (proceso, error)

const plazoOrden = 45 * time.Second

// ejecutar corre la orden con 45 s de plazo. Si se atasca, conserva las
// mediciones anteriores: 124 y «timeout (45 s)», como el original.
func ejecutar(argv []string) (proceso, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), plazoOrden)
	defer cancelar()
	orden := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // G204: codesign/security/openssl con argumentos fijos.
	if errors.Is(orden.Err, exec.ErrDot) {
		orden.Err = nil // subprocess también ejecuta lo que encuentra por un PATH relativo.
	}
	orden.WaitDelay = time.Second
	var salida, errores strings.Builder
	orden.Stdout, orden.Stderr = &salida, &errores
	err := orden.Run()
	if ctx.Err() != nil {
		return proceso{Codigo: 124, Errores: "timeout (45 s)"}, nil
	}
	codigo := 0
	var fin *exec.ExitError
	switch {
	case errors.As(err, &fin):
		codigo = fin.ExitCode()
		if estado, ok := fin.Sys().(syscall.WaitStatus); ok && estado.Signaled() {
			codigo = -int(estado.Signal())
		}
	case err != nil:
		return proceso{}, err
	}
	texto := func(s string) (string, error) {
		if !utf8.ValidString(s) {
			return "", &errorPython{Tipo: "UnicodeDecodeError", Mensaje: "salida que no es UTF-8"}
		}
		return comopython.SaltosUniversales(s), nil
	}
	p := proceso{Codigo: codigo}
	if p.Salida, err = texto(salida.String()); err != nil {
		return proceso{}, err
	}
	if p.Errores, err = texto(errores.String()); err != nil {
		return proceso{}, err
	}
	return p, nil
}

// salida son el estado y los últimos 5000 caracteres de stdout+stderr.
func salida(r proceso) map[string]any {
	texto := r.Salida + r.Errores
	if n := utf8.RuneCountInString(texto); n > 5000 {
		for range n - 5000 {
			_, ancho := utf8.DecodeRuneInString(texto)
			texto = texto[ancho:]
		}
	}
	return map[string]any{"status": r.Codigo, "output": texto}
}

func huella(der []byte) string {
	suma := sha256.Sum256(der)
	return strings.ToUpper(hex.EncodeToString(suma[:]))
}

// espacio es `\s` de una expresión de Python sobre str (str.isspace).
const espacio = `[\t-\r\x1c-\x1f\x{85}\p{Z}]`

var (
	// security -Z -p entrega ambos identificadores junto al PEM. SHA-1 solo se
	// conserva como selector opaco para find-identity/codesign; no decide confianza.
	bloqueExportado = regexp.MustCompile(`(?ms)^SHA-256 hash: ([0-9a-fA-F]{64})` + espacio + `*\nSHA-1 hash: ([0-9a-fA-F]{40})` +
		espacio + `*\n(-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----)`)
	identidadEncontrada = regexp.MustCompile(`(?m)^` + espacio + `*\p{Nd}+\)` + espacio + `+([0-9a-fA-F]{40})` + espacio + `+"([^"]+)"`)
)

const (
	cabeceraPEM = "-----BEGIN CERTIFICATE-----"
	pieDePEM    = "-----END CERTIFICATE-----"
)

// pemADer es ssl.PEM_cert_to_DER_cert: lo de entre las marcas, en base64.
func pemADer(pem string) ([]byte, error) {
	if !strings.HasPrefix(pem, cabeceraPEM) {
		return nil, errorDeValor("Invalid PEM encoding; must start with " + cabeceraPEM)
	}
	recortado := strings.TrimSpace(pem)
	if !strings.HasSuffix(recortado, pieDePEM) {
		return nil, errorDeValor("Invalid PEM encoding; must end with " + pieDePEM)
	}
	cuerpo := recortado[len(cabeceraPEM) : len(recortado)-len(pieDePEM)]
	for _, c := range cuerpo {
		if c >= utf8.RuneSelf {
			return nil, &errorPython{Tipo: "UnicodeEncodeError", Mensaje: "'ascii' codec can't encode character"}
		}
	}
	return base64Laxo(cuerpo)
}

// base64Laxo es binascii.a2b_base64 sin strict_mode (el de Python 3.13):
// descarta lo que no es del alfabeto, ignora el relleno a mitad de texto y solo
// exige al final un cuarteto completo o completado con su relleno. Sus errores
// son binascii.Error, cuyo nombre de clase es «Error».
func base64Laxo(s string) ([]byte, error) {
	const alfabeto = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var datos []byte
	posicion, rellenos := 0, 0
	var resto byte
	for i := range len(s) {
		c := s[i]
		if c == '=' {
			if posicion >= 2 {
				rellenos++
			}
			continue
		}
		v := strings.IndexByte(alfabeto, c)
		if v < 0 {
			continue
		}
		valor := byte(v) //nolint:gosec // G115: índice de un alfabeto de 64 símbolos.
		rellenos = 0
		switch posicion {
		case 0:
			resto = valor
		case 1:
			datos = append(datos, resto<<2|valor>>4)
			resto = valor & 0x0f
		case 2:
			datos = append(datos, resto<<4|valor>>2)
			resto = valor & 0x03
		case 3:
			datos = append(datos, resto<<6|valor)
			resto = 0
		}
		posicion = (posicion + 1) % 4
	}
	switch {
	case posicion == 1:
		return nil, &errorPython{Tipo: "Error", Mensaje: "Invalid base64-encoded string"}
	case posicion != 0 && posicion+rellenos < 4:
		return nil, &errorPython{Tipo: "Error", Mensaje: "Incorrect padding"}
	}
	return datos, nil
}

// certificadosPublicos guarda cada certificado exportado en carpeta y devuelve
// sus rutas por SHA-256 y sus metadatos públicos.
func certificadosPublicos(pem, carpeta, prefijo string, correr correrFn) (map[string]string, []any, error) {
	archivos, metadatos := map[string]string{}, []any{}
	bloques := bloqueExportado.FindAllStringSubmatch(pem, -1)
	if len(bloques) != strings.Count(pem, cabeceraPEM) {
		return nil, nil, errorDeValor("certificado sin los identificadores de security -Z")
	}
	for indice, bloque := range bloques {
		suma, sha1, certificado := strings.ToUpper(bloque[1]), strings.ToUpper(bloque[2]), bloque[3]
		der, err := pemADer(certificado)
		if err != nil {
			return nil, nil, err
		}
		if huella(der) != suma {
			return nil, nil, errorDeValor("SHA-256 no corresponde al certificado exportado")
		}
		archivo := filepath.Join(carpeta, prefijo+"-"+strconv.Itoa(indice)+".pem")
		if err := os.WriteFile(archivo, []byte(certificado+"\n"), 0o666); err != nil { //nolint:gosec // G306: certificado público, como write_text.
			return nil, nil, err
		}
		archivos[suma] = archivo
		r, err := correr([]string{"openssl", "x509", "-in", archivo, "-noout", "-subject", "-issuer", "-dates", "-serial", "-fingerprint", "-sha256"})
		if err != nil {
			return nil, nil, err
		}
		metadatos = append(metadatos, map[string]any{"sha1": sha1, "sha256": suma, "metadata": salida(r)})
	}
	return archivos, metadatos, nil
}

// certificadosPorSelector rechaza un selector SHA-1 que apunte a dos
// certificados distintos.
func certificadosPorSelector(metadatos []any) (map[string]string, error) {
	selectores := map[string]string{}
	for _, m := range metadatos {
		certificado, _ := m.(map[string]any)
		selector, _ := certificado["sha1"].(string)
		suma, _ := certificado["sha256"].(string)
		if anterior, hay := selectores[selector]; hay && anterior != suma {
			return nil, errorDeValor("selector de codesign ambiguo entre certificados distintos")
		}
		selectores[selector] = suma
	}
	return selectores, nil
}

// copiar es shutil.copyfile: el contenido, sin modo ni metadatos.
func copiar(origen, destino string) error {
	entrada, err := os.Open(origen) //nolint:gosec // G304: /usr/bin/true.
	if err != nil {
		return err
	}
	defer func() { _ = entrada.Close() }()
	salidaF, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666) //nolint:gosec // G302,G304: copia en el temporal privado de la sonda.
	if err != nil {
		return err
	}
	if _, err := io.Copy(salidaF, entrada); err != nil {
		_ = salidaF.Close()
		return err
	}
	return salidaF.Close()
}

func firmar(temporal string, indice int, variante, identidad string, argumentos []string, correr correrFn) (map[string]any, string, error) {
	binario := filepath.Join(temporal, "sonda-"+strconv.Itoa(indice))
	if err := copiar("/usr/bin/true", binario); err != nil {
		return nil, "", err
	}
	if err := os.Chmod(binario, 0o700); err != nil {
		return nil, "", err
	}
	argv := append(append([]string{"codesign", "-f", "-s", identidad}, argumentos...),
		"--options", "runtime", "--timestamp", "--identifier", "eu.sytue.firma.sonda", binario)
	r, err := correr(argv)
	if err != nil {
		return nil, "", err
	}
	return map[string]any{"variant": variante, "selector": identidad, "sign": salida(r), "ok": false}, binario, nil
}

func comprobarFirma(firma map[string]any, binario, temporal string, indice int, esperado map[string]bool, correr correrFn) error {
	if firmado, _ := firma["sign"].(map[string]any); firmado["status"] != 0 {
		return nil
	}
	verificacion, err := correr([]string{"codesign", "--verify", "--strict", binario})
	if err != nil {
		return err
	}
	firma["verify"] = salida(verificacion)
	nombreBase := "cadena-" + strconv.Itoa(indice) + "-"
	// El argumento es opcional: separado se interpreta como otro binario, no prefijo.
	extraer, err := correr([]string{"codesign", "-d", "--extract-certificates=" + filepath.Join(temporal, nombreBase), binario})
	if err != nil {
		return err
	}
	firma["extract"] = salida(extraer)
	entradas, err := os.ReadDir(temporal)
	if err != nil {
		return err
	}
	cadena, hoja := []any{}, ""
	for _, e := range entradas {
		if !strings.HasPrefix(e.Name(), nombreBase) {
			continue
		}
		certificado := filepath.Join(temporal, e.Name())
		der, err := os.ReadFile(certificado) //nolint:gosec // G304: lo que codesign extrajo al temporal privado.
		if err != nil {
			return err
		}
		suma := huella(der)
		if e.Name() == nombreBase+"0" {
			hoja = suma
		}
		r, err := correr([]string{"openssl", "x509", "-inform", "DER", "-in", certificado, "-noout", "-subject", "-issuer", "-fingerprint", "-sha256"})
		if err != nil {
			return err
		}
		cadena = append(cadena, map[string]any{"sha256": suma, "metadata": salida(r)})
	}
	firma["chain"] = cadena
	firma["ok"] = verificacion.Codigo == 0 && extraer.Codigo == 0 && hoja != "" && esperado[hoja]
	return nil
}

type variante struct {
	nombre, identidad string
	argumentos        []string
}

// sondear mide la firma de producción con el llavero efímero y la identidad.
//
//nolint:gocognit,gocyclo,funlen // traducción lineal de la sonda original, en su orden.
func sondear(llavero, nombre string, correr correrFn) (map[string]any, error) {
	firmas := []any{}
	resultado := map[string]any{"identity_name": nombre, "keychain": llavero, "signatures": firmas, "production_ok": false}
	temporal, err := os.MkdirTemp("", "sytue-firma-sonda-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(temporal) }()
	// Medir el selector de producción antes de consultar identidades o evaluar
	// confianza otra vez: esas lecturas podrían cambiar el estado de trustd.
	fria, binarioFrio, err := firmar(temporal, 0, "name_search_cold", nombre, nil, correr)
	if err != nil {
		return nil, err
	}
	firmas = append(firmas, fria)
	resultado["signatures"] = firmas
	identidades := map[string]any{}
	coincidencias := map[string][]string{}
	for _, alcance := range []struct {
		nombre     string
		argumentos []string
	}{{"search_list", nil}, {"keychain", []string{llavero}}} {
		r, err := correr(append([]string{"security", "find-identity", "-v", "-p", "codesigning"}, alcance.argumentos...))
		if err != nil {
			return nil, err
		}
		lista := []any{}
		for _, m := range identidadEncontrada.FindAllStringSubmatch(r.Salida, -1) {
			if m[2] == nombre {
				lista = append(lista, map[string]any{"sha1": strings.ToUpper(m[1]), "name": m[2]})
				coincidencias[alcance.nombre] = append(coincidencias[alcance.nombre], strings.ToUpper(m[1]))
			}
		}
		identidades[alcance.nombre] = map[string]any{"status": r.Codigo, "matching": lista}
	}
	resultado["identities"] = identidades
	for _, i := range identidades {
		if medida, _ := i.(map[string]any); medida["status"] != 0 {
			resultado["error"] = "no se pudieron consultar las identidades de firma"
			return resultado, nil
		}
	}
	medir := func(clave string, argv ...string) error {
		r, err := correr(argv)
		if err == nil {
			resultado[clave] = salida(r)
		}
		return err
	}
	if err := medir("search_list", "security", "list-keychains", "-d", "user"); err != nil {
		return nil, err
	}
	if err := medir("keychain_settings", "security", "show-keychain-info", llavero); err != nil {
		return nil, err
	}
	r, err := correr([]string{"security", "find-certificate", "-a", "-Z", "-p", llavero})
	if err != nil {
		return nil, err
	}
	certificados, efimeros, err := certificadosPublicos(r.Salida, temporal, "efimero", correr)
	if err != nil {
		return nil, err
	}
	resultado["certificates"] = efimeros
	resultado["certificates_status"] = r.Codigo
	if r.Codigo != 0 {
		resultado["error"] = "no se pudieron exportar los certificados del llavero efímero"
		return resultado, nil
	}
	selectores, err := certificadosPorSelector(efimeros)
	if err != nil {
		return nil, err
	}
	r, err = correr([]string{"security", "find-certificate", "-a", "-Z", "-p", "-c", "Apple Root CA", "/System/Library/Keychains/SystemRootCertificates.keychain"})
	if err != nil {
		return nil, err
	}
	_, raices, err := certificadosPublicos(r.Salida, temporal, "raiz", correr)
	if err != nil {
		return nil, err
	}
	resultado["system_apple_roots"] = map[string]any{"status": r.Codigo, "certificates": raices}
	globales := map[string]bool{}
	for _, h := range coincidencias["search_list"] {
		globales[h] = true
	}
	var hashes []string
	for _, h := range coincidencias["keychain"] {
		if !slices.Contains(hashes, h) {
			hashes = append(hashes, h)
		}
	}
	fuera := []string{}
	for h := range globales {
		if !slices.Contains(hashes, h) {
			fuera = append(fuera, h)
		}
	}
	slices.Sort(fuera)
	resultado["identities_outside_ephemeral"] = fuera
	medibles := len(hashes) > 0 && len(hashes) <= 8
	for _, h := range hashes {
		if _, hay := selectores[h]; !hay {
			medibles = false
		}
	}
	if !medibles {
		resultado["error"] = "no hay identidades medibles del llavero efímero o hay más de ocho"
		return resultado, nil
	}

	// También las identidades fuera del llavero efímero necesitan el PEM real:
	// el selector de 40 caracteres, por sí solo, no autentica la hoja firmante.
	selectoresGlobales := selectores
	if len(fuera) > 0 {
		r, err := correr([]string{"security", "find-certificate", "-a", "-Z", "-p", "-c", nombre})
		if err != nil {
			return nil, err
		}
		_, buscados, err := certificadosPublicos(r.Salida, temporal, "global", correr)
		if err != nil {
			return nil, err
		}
		resultado["search_certificates"] = map[string]any{"status": r.Codigo, "certificates": buscados}
		if selectoresGlobales, err = certificadosPorSelector(append(slices.Clone(efimeros), buscados...)); err != nil {
			return nil, err
		}
		todos := r.Codigo == 0
		for h := range globales {
			if _, hay := selectoresGlobales[h]; !hay {
				todos = false
			}
		}
		if !todos {
			resultado["error"] = "no se pudieron identificar los certificados de la búsqueda global"
			return resultado, nil
		}
	}
	esperadosLocales, esperadosGlobales := map[string]bool{}, map[string]bool{}
	for _, h := range hashes {
		esperadosLocales[selectores[h]] = true
		esperadosGlobales[selectores[h]] = true
	}
	for h := range globales {
		esperadosGlobales[selectoresGlobales[h]] = true
	}
	if err := comprobarFirma(fria, binarioFrio, temporal, 0, esperadosGlobales, correr); err != nil {
		return nil, err
	}
	variantes := []variante{{"name_search", nombre, nil}, {"name_keychain", nombre, []string{"--keychain", llavero}}}
	for _, sha1 := range hashes {
		variantes = append(variantes, variante{"hash_search", sha1, nil}, variante{"hash_keychain", sha1, []string{"--keychain", llavero}})
	}
	for i, v := range variantes {
		indice := i + 1
		firma, binario, err := firmar(temporal, indice, v.nombre, v.identidad, v.argumentos, correr)
		if err != nil {
			return nil, err
		}
		esperado := esperadosLocales
		switch {
		case strings.HasPrefix(v.nombre, "hash_"):
			esperado = map[string]bool{selectores[v.identidad]: true}
		case v.nombre == "name_search":
			esperado = esperadosGlobales
		}
		if err := comprobarFirma(firma, binario, temporal, indice, esperado, correr); err != nil {
			return nil, err
		}
		firmas = append(firmas, firma)
		resultado["signatures"] = firmas
	}
	// El warning de CMS construye BasicX509, distinto del find-identity CodeSigning.
	// Estas evaluaciones quedan después de todas las firmas, nunca como arreglo.
	politicas := []any{}
	for _, sha1 := range hashes {
		for _, politica := range []string{"basic", "codeSign"} {
			for _, alcance := range []struct {
				nombre     string
				argumentos []string
			}{{"search_list", nil}, {"keychain", []string{"-k", llavero}}} {
				suma := selectores[sha1]
				r, err := correr(append([]string{"security", "verify-cert", "-L", "-v", "-p", politica, "-c", certificados[suma]}, alcance.argumentos...))
				if err != nil {
					return nil, err
				}
				medida := salida(r)
				medida["sha1"], medida["sha256"], medida["policy"], medida["scope"] = sha1, suma, politica, alcance.nombre
				politicas = append(politicas, medida)
			}
		}
	}
	resultado["policies"] = politicas
	resultado["expected_signatures"] = len(variantes) + 1
	resultado["production_ok"] = len(firmas) == len(variantes)+1 && fria["ok"] == true
	return resultado, nil
}
