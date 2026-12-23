// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"syscall"

	"git.sytue.eu/sytue/one/tools/internal/perfilcms"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
	"git.sytue.eu/sytue/one/tools/internal/toml"
)

const limitePerfil = 2097152

// cachePerfiles es la caché de perfiles de Xcode de la persona (documentada por
// Apple, no un perfil de navegador). Nunca se cambia HOME ni sus defaults, ni se
// pisa un fichero que ya estaba.
func (l *Llavero) cachePerfiles() string {
	var home string
	if l.Home != nil {
		home = l.Home()
	} else {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			lanzar("RuntimeError")
		}
	}
	biblioteca := filepath.Join(rutaPy(home), "Library")
	propietario(biblioteca, true, false)
	return filepath.Join(biblioteca, "Developer", "Xcode", "UserData", "Provisioning Profiles")
}

// cadenaDeCache son Developer, Xcode, UserData y la caché, de fuera a dentro.
func cadenaDeCache(cache string) []string {
	userData := padre(cache)
	xcode := padre(userData)
	return []string{padre(xcode), xcode, userData, cache}
}

var uuidPerfil = regexp.MustCompile(`^[a-fA-F0-9]{8}(?:-[a-fA-F0-9]{4}){3}-[a-fA-F0-9]{12}$`)

// dirFyne es apps/fyne: SYTUE_APPLE_FYNE si lo pone apple-firma.sh y, si no,
// el primero que haya subiendo desde el directorio actual.
func dirFyne() string {
	fyne, err := perfilcms.DirFyne()
	if err != nil {
		lanzar("FileNotFoundError")
	}
	return fyne
}

// idsDelCatalogo son los Details.ID de los FyneApp.toml de las apps de la ficha.
func idsDelCatalogo(fyne string) []string {
	datos, err := os.ReadFile(filepath.Join(fyne, "appstore", "ficha.json")) //nolint:gosec // G304: ficha del repositorio.
	debe(err)
	ficha, _ := leerJSON(datos).(map[string]any)
	var apps []string
	switch x := ficha["apps"].(type) {
	case []any:
		for _, a := range x {
			s, ok := a.(string)
			if !ok {
				lanzar("TypeError")
			}
			apps = append(apps, s)
		}
	case map[string]any:
		for a := range x {
			apps = append(apps, a)
		}
	default:
		lanzar("KeyError")
	}
	ids := make([]string, 0, len(apps))
	for _, app := range apps {
		texto, err := os.ReadFile(filepath.Join(fyne, "cmd", app, "FyneApp.toml")) //nolint:gosec // G304: catálogo del repositorio.
		debe(err)
		doc, err := toml.Decodificar(string(texto))
		if err != nil {
			lanzar("ValueError")
		}
		detalles, ok := doc["Details"].(map[string]any)
		if !ok {
			lanzar("KeyError")
		}
		id, ok := detalles["ID"].(string)
		if !ok {
			lanzar("KeyError")
		}
		ids = append(ids, id)
	}
	return ids
}

// perfilInvalido es el PerfilInvalido de apple-perfil (tools/internal/perfilcms).
func perfilInvalido() { lanzar("PerfilInvalido") }

// leerPerfil autentica el CMS del perfil; las pruebas lo cambian por un plist
// sin firmar, como el doble de apple-perfil.
var leerPerfil perfilcms.Lector = perfilcms.DesdeArchivo

// PerfilIOSVerificado autentica el perfil de iOS de una app del catálogo, valida
// sus derechos (grupo de la suite y Keychain del equipo de la ficha) y devuelve
// su UUID. Es lo que antes eran `apple_perfil.py decodificar` y `verificar`.
func PerfilIOSVerificado(fichero, appid string) string {
	fyne := dirFyne()
	exigir(slices.Contains(idsDelCatalogo(fyne), appid), "perfil_fuera_del_catalogo")
	datos, err := os.ReadFile(filepath.Join(fyne, "appstore", "ficha.json")) //nolint:gosec // G304: ficha del repositorio.
	debe(err)
	ficha, _ := leerJSON(datos).(map[string]any)
	equipo, ok := ficha["equipo"].(string)
	if !ok {
		lanzar("TypeError")
	}
	leido, err := leerPerfil(fichero, "ios")
	if err != nil {
		perfilInvalido()
	}
	perfil, ok := leido.(map[string]any)
	if !ok {
		perfilInvalido()
	}
	if err := perfilcms.ValidarDerechos(perfil, appid, "ios", "group.eu.sytue.suite", "", equipo+".eu.sytue.suite", "", fyne); err != nil {
		perfilInvalido()
	}
	uuid, _ := perfil["UUID"].(string)
	exigir(uuidPerfil.MatchString(uuid), "uuid_perfil_invalido")
	return uuid
}

func (l *Llavero) perfilVerificado(fichero, appid string) string {
	if l.PerfilVerificado != nil {
		return l.PerfilVerificado(fichero, appid)
	}
	return PerfilIOSVerificado(fichero, appid)
}

func sha256Hex(datos []byte) string {
	suma := sha256.Sum256(datos)
	return hex.EncodeToString(suma[:])
}

func anadirA(estado map[string]any, clave string, entrada pyjson.Objeto) {
	lista, _ := estado[clave].([]any)
	estado[clave] = append(lista, entrada)
}

// instalarPerfil deja un perfil de tienda EXISTENTE en la caché de Xcode solo
// mientras dure el job; lo que ya estaba no se toca.
func (l *Llavero) instalarPerfil(fuente, appid string) {
	c := l.cargar()
	l.validarLlavero(c.estado, c.llavero)
	fichero := rutaPy(fuente)
	exigir(padre(fichero) == filepath.Join(padre(c.ruta), "perfiles-apple"), "perfil_fuera_del_job")
	propietario(padre(fichero), true, true)
	propietario(fichero, false, true)
	info, err := os.Stat(fichero)
	debe(err)
	exigir(info.Size() <= limitePerfil, "perfil_demasiado_grande")
	uuid := l.perfilVerificado(fichero, appid)
	contenido, err := os.ReadFile(fichero) //nolint:gosec // G304: perfil del job validado.
	debe(err)
	digest := sha256Hex(contenido)
	destinoDir := l.cachePerfiles()
	for _, directorio := range cadenaDeCache(destinoDir) {
		if !existe(directorio) {
			debe(os.Mkdir(directorio, 0o700))
			identificador := propietario(directorio, true, true)
			anadirA(c.estado, "createdProfileDirectories", pyjson.O("path", directorio, "identity", identificador.json()))
			c.identidad = guardarEstado(c.ruta, c.estado, c.identidad)
		} else {
			propietario(directorio, true, false)
		}
	}
	cacheID := propietario(destinoDir, true, false)
	if previo, hay := c.estado["profileCacheIdentity"]; hay {
		exigir(cacheID.igual(previo), "cache_perfiles_sustituido_conservar")
	}
	c.estado["profileCacheIdentity"] = cacheID.json()
	c.identidad = guardarEstado(c.ruta, c.estado, c.identidad)
	destino := filepath.Join(destinoDir, uuid+".mobileprovision")
	if existe(destino) {
		propietario(destino, false, false)
		info, err := os.Stat(destino)
		debe(err)
		igual := info.Size() == int64(len(contenido))
		if igual {
			actual, err := os.ReadFile(destino) //nolint:gosec // G304: perfil de la caché validado.
			debe(err)
			igual = bytes.Equal(actual, contenido)
		}
		exigir(igual, "perfil_preexistente_distinto_conservar")
		l.imprimir(pyjson.O("status", "existing_Xcode_profile_reused_without_changes", "createdAppleResources", 0))
		return
	}
	nuevoID := archivoNuevo(destino, contenido)
	anadirA(c.estado, "installedProfiles", pyjson.O("path", destino, "identity", nuevoID.json(), "sha256", digest))
	func() {
		defer func() {
			if r := recover(); r != nil {
				if propietario(destino, false, true) == nuevoID {
					actual, err := os.ReadFile(destino) //nolint:gosec // G304: el perfil que se acaba de crear.
					debe(err)
					if sha256Hex(actual) == digest {
						debe(os.Remove(destino))
					}
				}
				panic(r)
			}
		}()
		guardarEstado(c.ruta, c.estado, c.identidad)
	}()
	l.imprimir(pyjson.O("status", "existing_profile_temporarily_available_to_Xcode", "createdAppleResources", 0))
}

var nombrePerfilCache = regexp.MustCompile(`^[a-fA-F0-9-]{36}\.mobileprovision$`)

func listaDe(estado map[string]any, clave string) []any {
	lista, _ := estado[clave].([]any)
	return lista
}

func campo(entrada any, clave string) any {
	m, ok := entrada.(map[string]any)
	if !ok {
		lanzar("TypeError")
	}
	v, hay := m[clave]
	if !hay {
		lanzar("KeyError")
	}
	return v
}

func campoTexto(entrada any, clave string) string {
	s, ok := campo(entrada, clave).(string)
	if !ok {
		lanzar("TypeError")
	}
	return s
}

// limpiarPerfiles retira solo los perfiles y directorios que este job creó y
// que siguen siendo exactamente los suyos.
func (l *Llavero) limpiarPerfiles(estado map[string]any) { //nolint:gocognit,gocyclo // traducción línea a línea de limpiar_perfiles.
	instalados, creados := listaDe(estado, "installedProfiles"), listaDe(estado, "createdProfileDirectories")
	if len(instalados) == 0 && len(creados) == 0 {
		return
	}
	destinoDir := l.cachePerfiles()
	cadena := cadenaDeCache(destinoDir)
	if existe(destinoDir) {
		for _, directorio := range cadena {
			propietario(directorio, true, false)
		}
		cacheID, hay := estado["profileCacheIdentity"]
		if (!hay || cacheID == nil) && len(instalados) == 0 {
			// Puede fallar tras registrar el directorio nuevo y antes de guardar
			// profileCacheIdentity: solo su identidad registrada permite limpiarlo.
			var propios []any
			for _, entrada := range creados {
				if campoTexto(entrada, "path") == destinoDir {
					propios = append(propios, campo(entrada, "identity"))
				}
			}
			cacheID = nil
			if len(propios) == 1 {
				cacheID = propios[0]
			}
		}
		exigir(propietario(destinoDir, true, false).igual(cacheID), "cache_perfiles_sustituido_conservar")
	}
	for _, perfil := range instalados {
		destino := rutaPy(campoTexto(perfil, "path"))
		exigir(padre(destino) == destinoDir && nombrePerfilCache.MatchString(nombre(destino)), "limpieza_perfil_fuera_del_cache")
		if !existe(destino) {
			continue
		}
		ok := propietario(destino, false, true).igual(campo(perfil, "identity"))
		if ok {
			info, err := os.Stat(destino)
			debe(err)
			ok = info.Size() <= limitePerfil
		}
		if ok {
			actual, err := os.ReadFile(destino) //nolint:gosec // G304: perfil de la caché validado.
			debe(err)
			ok = sha256Hex(actual) == campo(perfil, "sha256")
		}
		exigir(ok, "perfil_cache_sustituido_conservar")
		debe(os.Remove(destino))
	}
	for i := len(creados) - 1; i >= 0; i-- {
		directorio := rutaPy(campoTexto(creados[i], "path"))
		if !existe(directorio) {
			continue
		}
		exigir(slices.Contains(cadena, directorio) && propietario(directorio, true, true).igual(campo(creados[i], "identity")),
			"directorio_cache_sustituido_conservar")
		if err := syscall.Rmdir(directorio); err != nil && !errors.Is(err, syscall.ENOTEMPTY) {
			panic(&os.PathError{Op: "rmdir", Path: directorio, Err: err})
		}
	}
}
