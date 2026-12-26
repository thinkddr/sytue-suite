// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"syscall"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

func sinEste(lista []string, quitar string) []string {
	var res []string
	for _, p := range lista {
		if p != quitar {
			res = append(res, p)
		}
	}
	return res
}

// crear hace el directorio exclusivo del job, su estado y un llavero propio
// desbloqueado, sin tocar los defaults ni la lista de búsqueda ajena.
func (l *Llavero) crear() {
	temporal, run, intento := l.entorno()
	raiz, err := os.MkdirTemp(temporal, "apple-signing-"+run+"-"+intento+"-")
	debe(err)
	raizID := propietario(raiz, true, true)
	antes := l.metadatos()
	estado := map[string]any{
		"schemaVersion": 1, "runID": run, "attempt": intento, "ownerUID": os.Getuid(),
		"rootIdentity": raizID.json(), "password": fichaAleatoria(32), "before": antes.json(), "keychainIdentity": nil,
	}
	ruta := filepath.Join(raiz, "estado.json")
	identidad := archivoNuevo(ruta, jsonBytes(estado))
	// Publicar solo la RUTA del estado antes de crear: always() puede limpiar
	// aunque falle un paso posterior. Nunca exportar la contraseña.
	destinoEnv, hay := os.LookupEnv("GITHUB_ENV")
	if !hay {
		lanzar("KeyError")
	}
	destinoEnv = rutaPy(destinoEnv)
	propietario(destinoEnv, false, false)
	f, err := os.OpenFile(destinoEnv, os.O_WRONLY|os.O_APPEND|syscall.O_NOFOLLOW, 0) //nolint:gosec // G304: GITHUB_ENV validado.
	debe(err)
	_, err = f.WriteString("SYTUE_APPLE_SIGNING_STATE=" + ruta + "\n" + "SYTUE_APPLE_JOB_DIR=" + raiz + "\n")
	if cerrar := f.Close(); err == nil {
		err = cerrar
	}
	debe(err)
	llavero := filepath.Join(raiz, "firma.keychain-db")
	password, _ := estado["password"].(string)
	func() {
		defer func() {
			if existe(llavero) {
				estado["keychainIdentity"] = propietario(llavero, false, true).json()
				identidad = guardarEstado(ruta, estado, identidad)
			}
		}()
		l.herramienta([]string{"/usr/bin/security", "create-keychain", "-p", password, llavero}, false)
	}()
	actual := l.validarLlavero(estado, llavero)
	cuenta := 0
	for _, p := range actual.Busqueda {
		if p == llavero {
			cuenta++
		}
	}
	exigir(slices.Equal(actual.Defaults, antes.Defaults) && cuenta <= 1 &&
		slices.Equal(sinEste(actual.Busqueda, llavero), antes.Busqueda), "metadatos_ajenos_cambiaron")
	l.herramienta([]string{"/usr/bin/security", "set-keychain-settings", "-lut", "14400", llavero}, false)
	// Security puede reemplazar atómicamente el DB en una escritura nuestra. La
	// identidad se actualiza solo justo después de ESA operación; una
	// sustitución posterior sin una operación controlada se sigue rechazando.
	estado["keychainIdentity"] = propietario(llavero, false, true).json()
	identidad = guardarEstado(ruta, estado, identidad)
	l.validarLlavero(estado, llavero)
	l.herramienta([]string{"/usr/bin/security", "unlock-keychain", "-p", password, llavero}, false)
	estado["keychainIdentity"] = propietario(llavero, false, true).json()
	guardarEstado(ruta, estado, identidad)
	final := l.validarLlavero(estado, llavero)
	exigir(slices.Equal(final.Defaults, antes.Defaults) &&
		slices.Equal(sinEste(final.Busqueda, llavero), antes.Busqueda), "metadatos_ajenos_cambiaron")
	l.imprimir(pyjson.O("status", "own_keychain_created", "jobDir", raiz, "defaultPreserved", true, "foreignSearchListPreserved", true))
}

// verificarPublicos exige que cada fichero sea uno de los DER públicos de Apple
// espejados, regular, sin enlace y con su huella fijada.
func verificarPublicos(archivos []string) {
	exigir(len(archivos) > 0 && len(archivos) <= len(HuellasPublicas), "certificados_publicos_invalidos")
	for _, archivo := range archivos {
		huella, conocido := HuellasPublicas[nombre(archivo)]
		ok := conocido
		if ok {
			info, err := os.Stat(archivo)
			ok = err == nil && info.Mode().IsRegular() && !esEnlace(archivo)
		}
		if ok {
			datos, err := os.ReadFile(archivo) //nolint:gosec // G304: certificado público con nombre de la lista fijada.
			debe(err)
			suma := sha256.Sum256(datos)
			ok = hex.EncodeToString(suma[:]) == huella
		}
		exigir(ok, "certificado_publico_no_fijado")
	}
}

// VerificarPublicos comprueba los DER públicos sin tocar ningún llavero (la
// orden `verificar-publicos`, para diagnosticar y para las pruebas de
// apple-firma.sh).
func VerificarPublicos(archivos []string) (err error) {
	defer atrapar(&err)
	verificarPublicos(archivos)
	return nil
}

var bloquePEM = regexp.MustCompile(`(?s)-{5}BEGIN CERTIFICATE-{5}.*?-{5}END CERTIFICATE-{5}`)

// derDePEM es ssl.PEM_cert_to_DER_cert: el base64 entre las marcas, sin mirar
// los caracteres que no son del alfabeto (binascii.a2b_base64).
func derDePEM(pem string) []byte {
	interior := strings.TrimSuffix(strings.TrimPrefix(pem, "-----BEGIN CERTIFICATE-----"), "-----END CERTIFICATE-----")
	limpio := strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '+' || r == '/' {
			return r
		}
		return -1
	}, interior)
	der, err := base64.RawStdEncoding.DecodeString(limpio)
	if err != nil {
		lanzar("Error")
	}
	return der
}

func (l *Llavero) publicos(archivos []string) {
	verificarPublicos(archivos)
	c := l.cargar()
	l.validarLlavero(c.estado, c.llavero)
	pem := l.herramienta([]string{"/usr/bin/security", "find-certificate", "-a", "-p", c.llavero}, true)
	for _, b := range pem {
		if b >= 0x80 {
			lanzar("UnicodeDecodeError")
		}
	}
	existentes := map[string]bool{}
	for _, p := range bloquePEM.FindAllString(string(pem), -1) {
		suma := sha256.Sum256(derDePEM(p))
		existentes[hex.EncodeToString(suma[:])] = true
	}
	for _, archivo := range archivos {
		if existentes[HuellasPublicas[nombre(archivo)]] {
			continue
		}
		l.escrituraNativa(&c, []string{"/usr/bin/security", "add-certificates", "-k", c.llavero, archivo})
	}
}

var (
	carpetaCertificados = regexp.MustCompile(`^certificates\.[a-zA-Z0-9_]+$`)
	identidadP12        = regexp.MustCompile(`^((?:DEVELOPER_ID_APPLICATION(?:_G2)?|DISTRIBUTION|MAC_INSTALLER_DISTRIBUTION)_[A-Za-z0-9]+)_.+\.p12$`)
)

// importar mete en NUESTRO llavero las identidades P12 que dejó la CLI de
// Codemagic en el directorio del job, una por certificado.
func (l *Llavero) importar(directorio string, herramientas []string) {
	c := l.cargar()
	l.validarLlavero(c.estado, c.llavero)
	permitidas := []string{"codesign", "productsign", "productbuild"}
	validas := len(herramientas) > 0
	for _, h := range herramientas {
		validas = validas && slices.Contains(permitidas, h)
	}
	exigir(validas, "herramientas_de_firma_invalidas")
	carpeta := rutaPy(directorio)
	exigir(padre(carpeta) == padre(c.ruta) && carpetaCertificados.MatchString(nombre(carpeta)), "certificados_fuera_del_job")
	propietario(carpeta, true, true)
	certificados, err := filepath.Glob(filepath.Join(escaparGlob(carpeta), "*.p12"))
	debe(err)
	sort.Strings(certificados)
	exigir(len(certificados) >= 1 && len(certificados) <= 128, "cantidad_de_identidades_invalida")
	// fetch-signing-files exporta un .p12 nuevo (<TIPO>_<ID>_<sufijo>.p12) por
	// cada App ID del catálogo aunque todos reutilicen el mismo certificado: se
	// deduplica por identidad tras comprobar permisos y dueño de todos.
	vistos := map[string]bool{}
	var unicos []string
	for _, certificado := range certificados {
		propietario(certificado, false, true)
		clave := nombre(certificado)
		if m := identidadP12.FindStringSubmatch(clave); m != nil {
			clave = m[1]
		}
		if vistos[clave] {
			continue
		}
		vistos[clave] = true
		unicos = append(unicos, certificado)
	}
	exigir(len(unicos) >= 1 && len(unicos) <= 8, "cantidad_de_identidades_invalida")
	for _, certificado := range unicos {
		argv := make([]string, 0, 9+2*len(herramientas))
		argv = append(argv, "/usr/bin/security", "import", certificado, "-f", "pkcs12", "-k", c.llavero, "-P", c.password())
		for _, h := range herramientas {
			argv = append(argv, "-T", "/usr/bin/"+h)
		}
		l.escrituraNativa(&c, argv)
	}
	l.escrituraNativa(&c, []string{"/usr/bin/security", "set-key-partition-list", "-S", "apple-tool:,apple:,codesign:", "-s", "-k", c.password(), c.llavero})
}

func escaparGlob(ruta string) string {
	return strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`).Replace(ruta)
}

// entornoCLI quita lo que hace fallar a app-store-connect: una
// CERTIFICATE_PRIVATE_KEY_PASSWORD heredada (aunque esté vacía; la clave ya va
// en PEM sin cifrar) y las APP_STORE_CONNECT_* opcionales vacías
// (TypedCliArgument mira `key in os.environ`).
func entornoCLI(base []string, claveFirma string) []string {
	requeridas := []string{"APP_STORE_CONNECT_ISSUER_ID", "APP_STORE_CONNECT_KEY_IDENTIFIER", "APP_STORE_CONNECT_PRIVATE_KEY"}
	var res []string
	for _, kv := range base {
		clave, valor, _ := strings.Cut(kv, "=")
		switch {
		case clave == "CERTIFICATE_PRIVATE_KEY_PASSWORD", clave == "CERTIFICATE_PRIVATE_KEY":
		case strings.HasPrefix(clave, "APP_STORE_CONNECT_") && !slices.Contains(requeridas, clave) && valor == "":
		default:
			res = append(res, kv)
		}
	}
	return append(res, "CERTIFICATE_PRIVATE_KEY="+claveFirma)
}

var colores = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func algunaEn(texto string, marcas ...string) bool {
	for _, m := range marcas {
		if strings.Contains(texto, m) {
			return true
		}
	}
	return false
}

// motivoFalloCLI clasifica el fallo de app-store-connect en un código fijo, sin
// volcar su salida ni secretos.
func motivoFalloCLI(codigo int, salida, errores []byte) string {
	texto := colores.ReplaceAllString(comopython.DecodificarUTF8(errores)+"\n"+comopython.DecodificarUTF8(salida), "")
	switch {
	case algunaEn(texto, "Not a valid certificate private key", "Invalid private key passphrase",
		"Invalid private key PEM content", "without certificate private key",
		`environment variable "CERTIFICATE_PRIVATE_KEY"`, "argument --certificate-key",
		"argument --certificate-key-password"):
		return "consulta_clave_certificado_invalida"
	case strings.Contains(texto, "Did not find Signing certificate"):
		return "consulta_certificado_no_coincide_con_clave"
	case regexp.MustCompile(`Did not find [^\n]*Profiles? for Bundle ID`).MatchString(texto):
		return "consulta_perfil_no_encontrado"
	case strings.Contains(texto, "Did not find Bundle ID"):
		return "consulta_bundle_id_no_encontrado"
	case algunaEn(texto, "returned 403", "FORBIDDEN_ERROR", "FORBIDDEN"):
		return "consulta_api_apple_sin_permiso_403"
	case algunaEn(texto, "returned 401", "NOT_AUTHORIZED", "Invalid App Store Connect API key"):
		return "consulta_api_apple_no_autorizada_401"
	case regexp.MustCompile(`returned 5\d\d`).MatchString(texto) || algunaEn(texto, "Timed out", "ConnectionError", "SSLError"):
		return "consulta_api_apple_red_o_servidor"
	case algunaEn(texto, "OpenSSL executable is not present", "Unable to export certificate", "Cannot create encrypted PKCS12"):
		return "consulta_exportacion_p12_fallo"
	case codigo == 9 || strings.Contains(texto, "failed unexpectedly"):
		return "consulta_cli_excepcion_interna"
	case codigo == 2 || strings.Contains(texto, "error: argument"):
		return "consulta_argumentos_cli_invalidos"
	}
	return "consulta_de_material_existente_fallo"
}

func contar(lista []string, valor string) int {
	n := 0
	for _, v := range lista {
		if v == valor {
			n++
		}
	}
	return n
}

// ejecutarCLI corre la CLI de Codemagic del job SOLO para leer material de
// firma existente, con los destinos confinados al directorio del job y la
// clave por el entorno.
func (l *Llavero) ejecutarCLI(argumentos []string) {
	c := l.cargar()
	l.validarLlavero(c.estado, c.llavero)
	exigir(len(argumentos) > 0 && (argumentos[0] == "fetch-signing-files" ||
		(len(argumentos) >= 2 && argumentos[0] == "certificates" && argumentos[1] == "list")), "solo_lecturas_de_firma_existente")
	prohibido := false
	for _, v := range argumentos {
		for _, p := range []string{"--create", "--delete-stale-profiles", "--p12-password"} {
			prohibido = prohibido || v == p || strings.HasPrefix(v, p+"=")
		}
	}
	exigir(!prohibido, "creacion_o_password_externo_prohibido")
	opciones := []string{"--type", "--platform", "--certificates-dir", "--certificate-key", "--strict-match-identifier", "--save"}
	dentro := true
	for _, v := range argumentos {
		dentro = dentro && (!strings.HasPrefix(v, "-") || slices.Contains(opciones, v))
	}
	exigir(dentro, "opcion_cli_fuera_del_contrato")
	exigir(contar(argumentos, "--certificates-dir") == 1 && contar(argumentos, "--certificate-key") == 1, "destino_o_clave_no_unicos")
	indice := slices.Index(argumentos, "--certificates-dir") + 1
	exigir(indice < len(argumentos), "falta_directorio_certificados")
	carpeta := rutaPy(argumentos[indice])
	exigir(padre(carpeta) == padre(c.ruta) && carpetaCertificados.MatchString(nombre(carpeta)), "certificados_fuera_del_job")
	propietario(carpeta, true, true)
	indice = slices.Index(argumentos, "--certificate-key") + 1
	exigir(indice < len(argumentos) && argumentos[indice] == "@env:CERTIFICATE_PRIVATE_KEY", "clave_fuera_del_contrato")
	perfiles := filepath.Join(padre(c.ruta), "perfiles-apple")
	if err := os.Mkdir(perfiles, 0o700); err != nil && (!errors.Is(err, fs.ErrExist) || !esDirectorio(perfiles)) {
		panic(err)
	}
	propietario(perfiles, true, true)
	clave, err := appstore.NormalizarClaveFirma(os.Getenv("CERTIFICATE_PRIVATE_KEY"))
	debe(err)
	entorno := entornoCLI(os.Environ(), clave)
	// La CLI existente exporta el material solo como P12 cifrado; la clave
	// privada se queda en el contrato @env de la herramienta ya fijada.
	programa := filepath.Join(padre(c.ruta), "cm", "bin", "app-store-connect")
	propietario(programa, false, false)
	argv := append(append([]string{programa}, argumentos...), "--profiles-dir", perfiles, "--p12-password", c.password())
	codigo, salida, errores, err := l.correr(argv, entorno, 240*time.Second)
	if err != nil {
		panic(&ErrorLlavero{Motivo: "consulta_de_material_no_disponible"})
	}
	if codigo != 0 {
		panic(&ErrorLlavero{Motivo: motivoFalloCLI(codigo, salida, errores)})
	}
}

func esDirectorio(ruta string) bool {
	info, err := os.Stat(ruta)
	return err == nil && info.IsDir()
}

// limpiar borra NUESTRO llavero, los perfiles que se instalaron y el
// directorio del job, y comprueba que lo ajeno sigue igual.
func (l *Llavero) limpiar() {
	c := l.cargar()
	antes := l.metadatos()
	exigir(!slices.Contains(antes.Defaults, c.llavero), "llavero_propio_es_default_conservar")
	if existe(c.llavero) {
		l.validarLlavero(c.estado, c.llavero)
		l.herramienta([]string{"/usr/bin/security", "delete-keychain", c.llavero}, false)
	}
	despues := l.metadatos()
	exigir(slices.Equal(despues.Defaults, antes.Defaults) &&
		slices.Equal(despues.Busqueda, sinEste(antes.Busqueda, c.llavero)), "limpieza_cambio_metadatos_ajenos")
	l.limpiarPerfiles(c.estado)
	raiz := padre(c.ruta)
	exigir(propietario(raiz, true, true).igual(c.estado["rootIdentity"]), "raiz_propia_sustituida")
	// Solo NUESTRO directorio exclusivo. Sin seguir enlaces del venv ni de las
	// cachés, y nunca ~/Library/codemagic-cli-tools ni perfiles de la persona.
	debe(filepath.WalkDir(raiz, func(ruta string, _ fs.DirEntry, err error) error {
		if ruta == raiz || err != nil {
			return nil //nolint:nilerr // os.walk sin onerror: un directorio ilegible se salta.
		}
		dato := lstat(ruta)
		exigir(int(dato.Uid) == os.Getuid(), "archivo_ajeno_en_raiz_propia_conservar")
		modo := uint32(dato.Mode) //nolint:unconvert // uint16 en darwin.
		if modo&tipoMascara == tipoDir {
			//nolint:gosec // G122: la ruta se acaba de comprobar con lstat (no es enlace) y es del job.
			debe(os.Chmod(ruta, fs.FileMode(modo&0o777|0o700)|modoEspecial(modo)))
		}
		return nil
	}))
	debe(os.RemoveAll(raiz))
	l.imprimir(pyjson.O("status", "own_keychain_and_job_directory_removed", "defaultPreserved", true, "foreignSearchListPreserved", true))
}

// modoEspecial traduce setuid, setgid y sticky de st_mode a os.FileMode, para
// que el chmod conserve lo que conservaba Python.
func modoEspecial(modo uint32) fs.FileMode {
	var m fs.FileMode
	if modo&0o4000 != 0 {
		m |= fs.ModeSetuid
	}
	if modo&0o2000 != 0 {
		m |= fs.ModeSetgid
	}
	if modo&0o1000 != 0 {
		m |= fs.ModeSticky
	}
	return m
}
