// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package perfilcms autentica los perfiles de aprovisionamiento de Apple (CMS
// SignedData firmado por Apple) y valida sus derechos, sin consultar ni importar
// nada a ningún llavero. Es lo que era apps/fyne/scripts/apple_perfil.py y su
// CLI es tools/apple-perfil: mismos subcomandos, misma salida, mismos motivos.
//
// La estructura DER se comprueba aquí con límites estrictos; toda la
// criptografía (firma, cadena hasta la raíz de Apple fijada por su huella, rol
// del firmante) la hace OpenSSL 3, como antes.
package perfilcms

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"syscall"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/openssl3"
)

// HuellaRaiz es el SHA-256 de .github/actions/apple/AppleRootCA.cer.
const HuellaRaiz = "b0b1730ecbc7ff4505142c49f1295e6eda6bcaed7e2c68c5be91b5a11001f024"

// Limite es el tamaño máximo de un perfil y de su contenido firmado.
const Limite = 2 * 1024 * 1024

// Firmantes es el sujeto (RFC 2253) del certificado de Apple que firma los
// perfiles de cada plataforma.
var Firmantes = map[string]string{
	"ios":         "subject=C=US,O=Apple Inc.,CN=Apple iPhone OS Provisioning Profile Signing",
	"macappstore": "subject=C=US,O=Apple Inc.,CN=Mac OS X Provisioning Profile Signing",
	"developerid": "subject=C=US,O=Apple Inc.,CN=Mac OS X Provisioning Profile Signing",
}

// Invalido es el PerfilInvalido de apple_perfil.py: Motivo es siempre un texto
// fijo de este paquete, nunca datos del perfil.
type Invalido struct{ Motivo string }

func (e *Invalido) Error() string { return e.Motivo }

func exigir(condicion bool, motivo string) error {
	if condicion {
		return nil
	}
	return &Invalido{motivo}
}

var (
	oidSignedData = []byte{0x2a, 0x86, 0x48, 0x86, 0xf7, 0x0d, 0x01, 0x07, 0x02}
	oidData       = []byte{0x2a, 0x86, 0x48, 0x86, 0xf7, 0x0d, 0x01, 0x07, 0x01}
)

// identidad es (st_dev, st_ino) de un fichero.
type identidad struct{ dev, ino uint64 }

func identidadDe(info fs.FileInfo) identidad {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return identidad{}
	}
	return identidad{uint64(st.Dev), st.Ino} //nolint:gosec,unconvert // G115: Dev es int32 en macOS y uint64 en Linux.
}

// LeerLimitado lee solo ficheros regulares de 1 a limite bytes: ni enlaces ni
// dispositivos ni lectura sin límite. Un FIFO no bloquea (O_NONBLOCK).
func LeerLimitado(ruta string, limite int64) ([]byte, error) {
	fd, err := syscall.Open(ruta, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: ruta, Err: err}
	}
	f := os.NewFile(uintptr(fd), ruta)
	defer func() { _ = f.Close() }()
	dato, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if dato.IsDir() {
		// open() de Python sobre un directorio es IsADirectoryError, no un motivo.
		return nil, &os.PathError{Op: "read", Path: ruta, Err: syscall.EISDIR}
	}
	if err := exigir(dato.Mode().IsRegular() && dato.Size() > 0 && dato.Size() <= limite, "profile_input_invalid"); err != nil {
		return nil, err
	}
	contenido, err := io.ReadAll(io.LimitReader(f, limite+1))
	if err != nil {
		return nil, err
	}
	if err := exigir(int64(len(contenido)) == dato.Size(), "profile_input_changed_or_over_bound"); err != nil {
		return nil, err
	}
	return contenido, nil
}

// elementoDER es una etiqueta y su contenido.
type elementoDER struct {
	etiqueta  byte
	contenido []byte
}

func (e elementoDER) es(etiqueta byte, contenido []byte) bool {
	return e.etiqueta == etiqueta && bytes.Equal(e.contenido, contenido)
}

// nodo lee un elemento DER desde inicio con límites estrictos y devuelve dónde acaba.
func nodo(datos []byte, inicio int) (elementoDER, int, error) {
	if inicio+2 > len(datos) {
		return elementoDER{}, 0, &Invalido{"cms_der_invalid"}
	}
	etiqueta, longitud := datos[inicio], int(datos[inicio+1])
	cursor := inicio + 2
	if longitud&0x80 != 0 {
		cantidad := longitud & 0x7f
		if cantidad < 1 || cantidad > 4 || cursor+cantidad > len(datos) {
			return elementoDER{}, 0, &Invalido{"cms_der_invalid"}
		}
		if datos[cursor] == 0 {
			return elementoDER{}, 0, &Invalido{"cms_der_nonminimal"}
		}
		longitud = 0
		for _, b := range datos[cursor : cursor+cantidad] {
			longitud = longitud<<8 | int(b)
		}
		if longitud < 128 {
			return elementoDER{}, 0, &Invalido{"cms_der_nonminimal"}
		}
		cursor += cantidad
	}
	fin := cursor + longitud
	if fin > len(datos) {
		return elementoDER{}, 0, &Invalido{"cms_der_invalid"}
	}
	return elementoDER{etiqueta, datos[cursor:fin]}, fin, nil
}

// hijos son los elementos seguidos de datos, como mucho 16.
func hijos(datos []byte) ([]elementoDER, error) {
	var resultado []elementoDER
	for cursor := 0; cursor < len(datos); {
		if len(resultado) >= 16 {
			return nil, &Invalido{"cms_der_too_many_elements"}
		}
		e, fin, err := nodo(datos, cursor)
		if err != nil {
			return nil, err
		}
		resultado = append(resultado, e)
		cursor = fin
	}
	return resultado, nil
}

func etiquetas(elementos []elementoDER) string {
	b := make([]byte, len(elementos))
	for i, e := range elementos {
		b[i] = e.etiqueta
	}
	return string(b)
}

// ContenidoFirmado es el contenido adjunto de un CMS SignedData con un solo
// firmante y sin datos posteriores.
func ContenidoFirmado(datos []byte) ([]byte, error) { //nolint:gocyclo // las comprobaciones de contenido_firmado, una tras otra.
	raiz, fin, err := nodo(datos, 0)
	if err != nil {
		return nil, err
	}
	if err := exigir(raiz.etiqueta == 0x30 && fin == len(datos), "cms_content_info_invalid_or_trailing"); err != nil {
		return nil, err
	}
	exterior, err := hijos(raiz.contenido)
	if err != nil {
		return nil, err
	}
	if err := exigir(len(exterior) == 2 && exterior[0].es(0x06, oidSignedData) && exterior[1].etiqueta == 0xa0, "cms_signed_data_required"); err != nil {
		return nil, err
	}
	envuelto, err := hijos(exterior[1].contenido)
	if err != nil {
		return nil, err
	}
	if err := exigir(len(envuelto) == 1 && envuelto[0].etiqueta == 0x30, "cms_signed_data_invalid"); err != nil {
		return nil, err
	}
	firmado, err := hijos(envuelto[0].contenido)
	if err != nil {
		return nil, err
	}
	valido := len(firmado) >= 4 && len(firmado) <= 6 && etiquetas(firmado[:3]) == "\x02\x31\x30" && firmado[len(firmado)-1].etiqueta == 0x31
	if valido {
		switch etiquetas(firmado[3 : len(firmado)-1]) {
		case "", "\xa0", "\xa1", "\xa0\xa1":
		default:
			valido = false
		}
	}
	if err := exigir(valido, "cms_signed_data_invalid"); err != nil {
		return nil, err
	}
	firmantes, err := hijos(firmado[len(firmado)-1].contenido)
	if err != nil {
		return nil, err
	}
	if err := exigir(len(firmantes) == 1 && firmantes[0].etiqueta == 0x30, "cms_exactly_one_signer_required"); err != nil {
		return nil, err
	}
	adjunto, err := hijos(firmado[2].contenido)
	if err != nil {
		return nil, err
	}
	if err := exigir(len(adjunto) == 2 && adjunto[0].es(0x06, oidData) && adjunto[1].etiqueta == 0xa0, "cms_attached_content_required"); err != nil {
		return nil, err
	}
	octetos, err := hijos(adjunto[1].contenido)
	if err != nil {
		return nil, err
	}
	if err := exigir(len(octetos) == 1 && octetos[0].etiqueta == 0x04 && len(octetos[0].contenido) > 0 && len(octetos[0].contenido) <= Limite,
		"cms_attached_content_invalid"); err != nil {
		return nil, err
	}
	return octetos[0].contenido, nil
}

func escribirPrivado(ruta string, contenido []byte) error {
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0o600) //nolint:gosec // G304: ruta del directorio privado recién creado.
	if err != nil {
		return err
	}
	_, err = f.Write(contenido)
	if errCerrar := f.Close(); err == nil {
		err = errCerrar
	}
	return err
}

var (
	versionOpenSSL3   = regexp.MustCompile(`\AOpenSSL 3\.\d+\.\d+[^\r\n]*\r?\n?\z`)
	certificadoUnico  = regexp.MustCompile(`\A-----BEGIN CERTIFICATE-----\r?\n[A-Za-z0-9+/=\r\n]+-----END CERTIFICATE-----\r?\n?\z`)
	errOpenSSLAusente = &Invalido{"openssl3_required"}
)

// firmaBinario es (st_dev, st_ino, st_size, st_mtime_ns) del ejecutable.
type firmaBinario struct {
	identidad
	tam, mtime int64
}

func firmaDe(info fs.FileInfo) firmaBinario {
	return firmaBinario{identidadDe(info), info.Size(), info.ModTime().UnixNano()}
}

// openssl ejecuta siempre el mismo binario, con su configuración vacía, dentro
// de un plazo total de 25 s y como mucho 10 s por orden.
type openssl struct {
	ruta  string
	firma firmaBinario
	plazo time.Time
	env   []string
}

// buscarOpenSSL usa el que diga SYTUE_OPENSSL (en el CI ya llega elegido) y, si no,
// lo busca como el CI, con tools/internal/openssl3: en el Mac el `openssl` del PATH
// es LibreSSL o el 4 de Homebrew, y el 3 vive en openssl@3. La versión se comprueba
// igual más abajo; esto solo decide dónde buscar.
func buscarOpenSSL() (*openssl, error) {
	candidato := os.Getenv("SYTUE_OPENSSL")
	if candidato == "" {
		candidato, _ = openssl3.Seleccionar(openssl3.Candidatos(), openssl3.Ejecutar)
	}
	if candidato == "" {
		candidato, _ = exec.LookPath("openssl")
	}
	if candidato == "" || !filepath.IsAbs(candidato) {
		return nil, errOpenSSLAusente
	}
	ejecutable, err := filepath.EvalSymlinks(candidato)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(ejecutable) //nolint:gosec // G703: es el OpenSSL que se va a comprobar, no una ruta de datos.
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0o022 != 0 || syscall.Access(ejecutable, 1) != nil {
		return nil, errOpenSSLAusente
	}
	return &openssl{ruta: ejecutable, firma: firmaDe(info), plazo: time.Now().Add(25 * time.Second)}, nil
}

func (o *openssl) ejecutar(entrada []byte, argumentos ...string) ([]byte, error) {
	info, err := os.Stat(o.ruta)
	if err != nil {
		return nil, err
	}
	if err := exigir(firmaDe(info) == o.firma, "openssl_executable_changed"); err != nil {
		return nil, err
	}
	restante := time.Until(o.plazo)
	if err := exigir(restante > 0, "cms_verification_timeout"); err != nil {
		return nil, err
	}
	ctx, cancelar := context.WithTimeout(context.Background(), min(10*time.Second, restante))
	defer cancelar()
	cmd := exec.CommandContext(ctx, o.ruta, argumentos...) //nolint:gosec // G204: el OpenSSL 3 comprobado, con argumentos fijos.
	cmd.Env = o.env
	cmd.WaitDelay = time.Second
	if entrada != nil {
		cmd.Stdin = bytes.NewReader(entrada)
	}
	var salida bytes.Buffer
	cmd.Stdout, cmd.Stderr = &salida, io.Discard
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, &Invalido{"cms_verification_timeout"}
	}
	var salidaDeError *exec.ExitError
	if err != nil && !errors.As(err, &salidaDeError) {
		return nil, err
	}
	if err := exigir(err == nil && salida.Len() <= 16384, "cms_signature_chain_or_tool_verification_failed"); err != nil {
		return nil, err
	}
	return salida.Bytes(), nil
}

// salidaPrivada comprueba que lo que escribió OpenSSL sigue siendo el fichero
// privado que se le preparó.
func salidaPrivada(ruta string, esperada identidad) error {
	info, err := os.Lstat(ruta)
	if err != nil {
		return err
	}
	st, _ := info.Sys().(*syscall.Stat_t)
	modo := info.Mode() & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky)
	return exigir(info.Mode().IsRegular() && st != nil && int(st.Uid) == os.Getuid() && st.Nlink == 1 &&
		modo == 0o600 && identidadDe(info) == esperada, "private_cms_output_required")
}

// DecodificarConRaiz autentica el CMS contra la raíz DER dada y devuelve el
// perfil. Producción usa Decodificar, que fija la raíz de Apple por su huella;
// esta primitiva es para las pruebas con una CA efímera.
func DecodificarConRaiz(datos []byte, plataforma string, raizDER []byte) (map[string]any, error) { //nolint:gocognit,gocyclo // los pasos de _decodificar_con_raiz, en orden.
	_, conocida := Firmantes[plataforma]
	if err := exigir(conocida && len(datos) > 0 && len(datos) <= Limite, "profile_input_or_platform_invalid"); err != nil {
		return nil, err
	}
	contenido, err := ContenidoFirmado(datos)
	if err != nil {
		return nil, err
	}
	o, err := buscarOpenSSL()
	if err != nil {
		return nil, err
	}
	temporal, err := os.MkdirTemp("", "sytue-profile-cms-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(temporal) }()
	info, err := os.Stat(temporal)
	if err != nil {
		return nil, err
	}
	if err := exigir(info.Mode()&(fs.ModePerm|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) == 0o700, "private_cms_directory_required"); err != nil {
		return nil, err
	}
	configuracion, raiz := filepath.Join(temporal, "openssl.cnf"), filepath.Join(temporal, "root.pem")
	firmante, claro := filepath.Join(temporal, "signer.pem"), filepath.Join(temporal, "profile.plist")
	for _, f := range []struct {
		ruta      string
		contenido []byte
	}{
		{configuracion, nil}, {raiz, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raizDER})}, {firmante, nil}, {claro, nil},
	} {
		if err := escribirPrivado(f.ruta, f.contenido); err != nil {
			return nil, err
		}
	}
	inodos := map[string]identidad{}
	for _, ruta := range []string{firmante, claro} {
		info, err := os.Stat(ruta)
		if err != nil {
			return nil, err
		}
		inodos[ruta] = identidadDe(info)
	}
	o.env = append(os.Environ(), "OPENSSL_CONF="+configuracion)
	version, err := o.ejecutar(nil, "version")
	if err != nil {
		return nil, err
	}
	if !versionOpenSSL3.Match(version) {
		return nil, errOpenSSLAusente
	}
	if _, err := o.ejecutar(datos, "cms", "-verify", "-inform", "DER", "-CAfile", raiz,
		"-no-CApath", "-no-CAstore", "-purpose", "any", "-signer", firmante, "-out", claro); err != nil {
		return nil, err
	}
	for _, ruta := range []string{firmante, claro} {
		if err := salidaPrivada(ruta, inodos[ruta]); err != nil {
			return nil, err
		}
	}
	certificado, err := LeerLimitado(firmante, 65536)
	if err != nil {
		return nil, err
	}
	if err := exigir(certificadoUnico.Match(certificado), "cms_exactly_one_signer_certificate_required"); err != nil {
		return nil, err
	}
	sujeto, err := o.ejecutar(nil, "x509", "-in", firmante, "-noout", "-subject", "-nameopt", "RFC2253")
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(sujeto) {
		return nil, errors.New("perfilcms: el sujeto del firmante no es UTF-8")
	}
	if err := exigir(comopython.Strip(string(sujeto)) == Firmantes[plataforma], "cms_official_profile_signer_required"); err != nil {
		return nil, err
	}
	verificado, err := LeerLimitado(claro, Limite)
	if err != nil {
		return nil, err
	}
	if err := exigir(bytes.Equal(verificado, contenido), "cms_verified_content_differs"); err != nil {
		return nil, err
	}
	leido, err := cargarPlist(verificado)
	if errors.Is(err, errFormato) {
		return nil, &Invalido{"cms_profile_plist_invalid"}
	}
	if err != nil {
		return nil, err
	}
	perfil, _ := leido.(map[string]any)
	derechos, _ := perfil["Entitlements"].(map[string]any)
	plataformas, esLista := perfil["Platform"].([]any)
	sistema := "OSX"
	if plataforma == "ios" {
		sistema = "iOS"
	}
	if err := exigir(perfil != nil && derechos != nil && esLista && contiene(plataformas, sistema), "cms_profile_platform_invalid"); err != nil {
		return nil, err
	}
	directo, esBool := valorO(perfil, "ProvisionsAllDevices", false).(bool)
	if err := exigir(esBool && directo == (plataforma == "developerid"), "cms_profile_distribution_invalid"); err != nil {
		return nil, err
	}
	return perfil, nil
}

// Decodificar autentica el perfil contra la raíz de Apple del repositorio,
// fijada por su huella.
func Decodificar(datos []byte, plataforma string) (map[string]any, error) {
	fyne, err := DirFyne()
	if err != nil {
		return nil, err
	}
	raiz, err := LeerLimitado(filepath.Join(fyne, "..", "..", ".github", "actions", "apple", "AppleRootCA.cer"), 65536)
	if err != nil {
		return nil, err
	}
	suma := sha256.Sum256(raiz)
	if err := exigir(hex.EncodeToString(suma[:]) == HuellaRaiz, "pinned_apple_root_invalid"); err != nil {
		return nil, err
	}
	return DecodificarConRaiz(datos, plataforma, raiz)
}

// DesdeArchivo lee el perfil (con LeerLimitado) y lo autentica.
func DesdeArchivo(ruta, plataforma string) (any, error) {
	datos, err := LeerLimitado(ruta, Limite)
	if err != nil {
		return nil, err
	}
	return Decodificar(datos, plataforma)
}

// DirFyne es apps/fyne: SYTUE_APPLE_FYNE si está puesto y, si no, el primero
// que haya subiendo desde el directorio actual. (apple_perfil.py se situaba por
// su propia ruta; un binario no puede.)
func DirFyne() (string, error) {
	if d := os.Getenv("SYTUE_APPLE_FYNE"); d != "" {
		return d, nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		candidato := filepath.Join(dir, "apps", "fyne")
		if info, err := os.Stat(filepath.Join(candidato, "scripts")); err == nil && info.IsDir() {
			return candidato, nil
		}
		arriba := filepath.Dir(dir)
		if arriba == dir {
			return "", &os.PathError{Op: "buscar", Path: "apps/fyne", Err: fs.ErrNotExist}
		}
		dir = arriba
	}
}
