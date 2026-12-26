// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfiles

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

var (
	// Una identidad de `security find-identity`: su huella SHA-1 y su nombre.
	// Sin el \b de Python delante, que RE2 no tiene para Unicode: lo mira
	// identidades.
	identidadListada = regexp.MustCompile(`([0-9A-Fa-f]{40})[` + claseEspacio + `]+"([^"\n]+)"`)
	// Un certificado de `security find-certificate -a -Z -p`, tras su «SHA-256 hash: ».
	certificadoExportado = regexp.MustCompile(`^([0-9A-Fa-f]{64})[` + claseEspacio + `]+SHA-1 hash: ([0-9A-Fa-f]{40})[` +
		claseEspacio + `]+-----BEGIN CERTIFICATE-----[` + claseEspacio + `]+([A-Za-z0-9+/=` + claseEspacio +
		`]+?)-----END CERTIFICATE-----[` + claseEspacio + `]*$`)
	huellaSHA1 = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// exportado es un certificado del llavero: su selector SHA-1, su DER y su PEM.
type exportado struct {
	selector string
	der      []byte
	pem      []byte
}

// palabra es \w de re en Python: letras, números y _.
func palabra(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) }

// identidades son las huellas (en minúsculas y sin repetir) de las identidades
// de salida cuyo nombre empieza por prefijo y acaba en «(equipo)»: el
// re.findall(r'\b([0-9A-Fa-f]{40})\s+"([^"\n]+)"') del guion.
func identidades(salida, prefijo, equipo string) []string {
	var huellas []string
	for p := 0; p <= len(salida); {
		m := identidadListada.FindStringSubmatchIndex(salida[p:])
		if m == nil {
			break
		}
		inicio := p + m[0]
		if antes := []rune(salida[:inicio]); len(antes) > 0 && palabra(antes[len(antes)-1]) {
			p = inicio + 1 // sin \b: Python prueba en la posición siguiente
			continue
		}
		huella, nombre := strings.ToLower(salida[p+m[2]:p+m[3]]), salida[p+m[4]:p+m[5]]
		if strings.HasPrefix(nombre, prefijo) && strings.HasSuffix(nombre, "("+equipo+")") && !slices.Contains(huellas, huella) {
			huellas = append(huellas, huella)
		}
		p += m[1]
	}
	return huellas
}

// exportar son los certificados del llavero, cada uno autenticado por la huella
// SHA-256 que lo acompaña.
func (p *Programa) exportar(llavero string) []exportado {
	const ilegible = "no se puede verificar la exportación de certificados del llavero efímero"
	salida := capacidades.Debe(p.capturar([]string{"security", "find-certificate", "-a", "-Z", "-p", llavero}))
	bloques := strings.Split(salida, "SHA-256 hash: ")
	if recortar(bloques[0]) != "" {
		capacidades.Lanzar(capacidades.ErrValor, ilegible)
	}
	exportados := make([]exportado, 0, len(bloques)-1)
	for _, bloque := range bloques[1:] {
		m := certificadoExportado.FindStringSubmatch(bloque)
		if m == nil {
			capacidades.Lanzar(capacidades.ErrValor, ilegible)
		}
		limpio := strings.Join(strings.FieldsFunc(m[3], espacio), "")
		der, err := comopython.Base64Estricto(limpio)
		if err != nil {
			capacidades.Lanzar(capacidades.ErrValor, "el llavero efímero no devuelve un certificado válido")
		}
		suma := sha256.Sum256(der)
		if len(der) == 0 || hex.EncodeToString(suma[:]) != strings.ToLower(m[1]) {
			capacidades.Lanzar(capacidades.ErrValor, "el certificado exportado no coincide con su huella SHA-256")
		}
		pem := "-----BEGIN CERTIFICATE-----\n" + limpio + "\n-----END CERTIFICATE-----\n"
		exportados = append(exportados, exportado{strings.ToLower(m[2]), der, []byte(pem)})
	}
	return exportados
}

// Identidad es el DER del certificado de la identidad de firma importada en el
// llavero efímero: la única válida del equipo para la plataforma o la de la
// huella SHA-1 elegida.
//
//nolint:gocognit // el flujo de selección del guion original, con su recuperación de find-identity.
func (p *Programa) Identidad(plataforma, elegida string) []byte {
	const ajena = "la huella no corresponde a una identidad válida importada en el llavero efímero"
	// El selector compartido rechaza el llavero personal antes de inspeccionarlo.
	llavero := recortar(capacidades.Debe(p.capturar([]string{"bash", filepath.Join(catalogo.Guiones(p.Raiz), "apple-firma.sh"), "llavero-efimero"})))
	salida := capacidades.Debe(p.capturar([]string{"security", "find-identity", "-v", "-p", "codesigning", llavero}))
	prefijo := "Apple Distribution: "
	if plataforma == "developerid" {
		prefijo = "Developer ID Application: "
	}
	validas := identidades(salida, prefijo, catalogo.Equipo)
	if elegida != "" {
		elegida = strings.ToLower(strings.ReplaceAll(elegida, ":", ""))
		if !huellaSHA1.MatchString(elegida) {
			capacidades.Lanzar(capacidades.ErrValor, ajena)
		}
	}
	var exportados []exportado
	leidos := false
	// En macOS actual, el clasificador legado de find-identity -v omite identidades
	// cuya evaluación nativa sí es válida (como en apple-firma.sh identidad). Se
	// acepta solo un candidato inequívoco del llavero propio y se verifica su
	// cadena sin AIA.
	if len(validas) == 0 {
		sinClasificador := capacidades.Debe(p.capturar([]string{"security", "find-identity", "-p", "codesigning", llavero}))
		candidatas := identidades(sinClasificador, prefijo, catalogo.Equipo)
		if len(candidatas) == 1 && (elegida == "" || elegida == candidatas[0]) {
			exportados, leidos = p.exportar(llavero), true
			var coincidencias []exportado
			for _, e := range exportados {
				if e.selector == candidatas[0] {
					coincidencias = append(coincidencias, e)
				}
			}
			if len(coincidencias) == 1 && p.verificarCadena(llavero, coincidencias[0].pem) {
				validas = candidatas
			}
		}
	}
	if elegida != "" {
		if !slices.Contains(validas, elegida) {
			capacidades.Lanzar(capacidades.ErrValor, ajena)
		}
	} else {
		if len(validas) != 1 {
			capacidades.Lanzar(capacidades.ErrValor, "se necesita una identidad válida única; selecciona su huella pública con --certificado-sha1")
		}
		elegida = validas[0]
	}
	// SHA-1 solo selecciona la identidad de codesign en este llavero. Se conserva
	// el DER local para autenticar por igualdad el certificado que devuelve Apple.
	// -Z incluye ambos identificadores junto a cada PEM; no se consulta el llavero
	// personal ni se aceptan dos certificados distintos con el mismo selector.
	if !leidos {
		exportados = p.exportar(llavero)
	}
	var certificados [][]byte
	for _, e := range exportados {
		if e.selector == elegida {
			certificados = append(certificados, e.der)
		}
	}
	if len(certificados) != 1 {
		capacidades.Lanzar(capacidades.ErrValor, "la identidad importada no tiene un certificado único en el llavero efímero")
	}
	return certificados[0]
}

// verificarCadena pasa el PEM de la candidata por `security verify-cert` en el
// llavero efímero, desde un fichero temporal (0600) del directorio del job que
// se borra siempre. Un rechazo de verify-cert es un no; cualquier otro fallo corta.
func (p *Programa) verificarCadena(llavero string, pem []byte) bool {
	dir := padrePathlib(llavero)
	if job, _ := p.Entorno("SYTUE_APPLE_JOB_DIR"); job != "" {
		dir = RutaPathlib(job)
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		capacidades.Debe(0, crearDirectorio(dir, 0o700))
	}
	dir = capacidades.Debe(filepath.Abs(dir)) // mkstemp devuelve la ruta absoluta
	fichero := capacidades.Debe(os.CreateTemp(dir, "identity.*"))
	ruta := fichero.Name()
	defer func() {
		if _, err := os.Lstat(ruta); err == nil {
			_ = os.Remove(ruta)
		}
	}()
	_, err := fichero.Write(pem)
	if errCerrar := fichero.Close(); err == nil {
		err = errCerrar
	}
	capacidades.Debe(0, err)
	_, err = p.capturar([]string{"security", "verify-cert", "-L", "-p", "codeSign", "-c", ruta, "-k", llavero})
	var rechazo *ErrorProceso
	if errors.As(err, &rechazo) {
		return false
	}
	capacidades.Debe(0, err)
	return true
}

// CertificadoDeIdentidad es el id en App Store Connect del certificado vigente
// cuyo DER es exactamente el de la identidad importada.
func (p *Programa) CertificadoDeIdentidad(api API, plataforma string, identidad []byte) string {
	if len(identidad) == 0 {
		capacidades.Lanzar(capacidades.ErrValor, "se necesita el certificado DER de la identidad importada")
	}
	admitidos := certificados[plataforma]
	consulta := "filter%5BcertificateType%5D=" + strings.Join(admitidos, "%2C") + "&limit=200"
	var candidatos []any
	for _, certificado := range capacidades.Debe(api.Lista("/v1/certificates?" + consulta)) {
		attrs := capacidades.Get(certificado, "attributes", pyjson.Objeto{})
		tipo := capacidades.Get(attrs, "certificateType", nil)
		activado, esBool := capacidades.Get(attrs, "activated", nil).(bool)
		if !slices.ContainsFunc(admitidos, func(t string) bool { return capacidades.Igual(tipo, t) }) ||
			!vigente(capacidades.Get(attrs, "expirationDate", nil), p.Ahora()) || (esBool && !activado) {
			continue
		}
		contenido, hay := capacidades.Dict(attrs).Valor("certificateContent")
		texto, esTexto := contenido.(string)
		if !hay || !esTexto {
			continue
		}
		der, err := comopython.Base64Estricto(texto)
		// El selector SHA-1 de codesign no autentica datos remotos: se exige
		// exactamente el certificado DER exportado del llavero efímero.
		if err == nil && bytes.Equal(der, identidad) {
			candidatos = append(candidatos, capacidades.Item(certificado, "id"))
		}
	}
	if len(candidatos) != 1 {
		capacidades.Lanzar(capacidades.ErrValor, "Apple no devuelve un certificado vigente único para la identidad importada")
	}
	return concatenar(candidatos[0])
}
