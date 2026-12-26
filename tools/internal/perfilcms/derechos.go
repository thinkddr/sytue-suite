// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package perfilcms

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/toml"
)

// errFormato es el ValueError (o InvalidFileException) de plistlib: datos que
// no son una plist válida. Un XML mal formado es otra cosa (ExpatError), que
// apple_perfil.py no atrapaba y acababa en el mensaje genérico.
var errFormato = errors.New("perfilcms: no es una plist válida")

// errConfiguracion es cualquier OSError, ValueError, KeyError, TypeError o
// AttributeError dentro de validar_derechos.
var errConfiguracion = errors.New("perfilcms: el perfil o la configuración no son válidos")

// cargarPlist es plistlib.loads con su forma de fallar: cabecera desconocida o
// contenido imposible es errFormato; XML mal formado, el error de sintaxis.
func cargarPlist(datos []byte) (any, error) {
	if !bytes.HasPrefix(datos, []byte("bplist00")) && !esXML(datos) {
		return nil, errFormato
	}
	v, err := plist.Leer(datos)
	var sintaxis *xml.SyntaxError
	switch {
	case err == nil:
		return v, nil
	case errors.As(err, &sintaxis):
		return nil, err
	default:
		return nil, errFormato
	}
}

// esXML es _is_fmt_xml de plistlib (las variantes UTF-16/32 con BOM no las
// lee el lector de Go y quedan como formato desconocido).
func esXML(datos []byte) bool {
	datos = bytes.TrimPrefix(datos, []byte("\xef\xbb\xbf"))
	return bytes.HasPrefix(datos, []byte("<?xml")) || bytes.HasPrefix(datos, []byte("<plist"))
}

// LeerPlist es plistlib.loads de un fichero: lo que usa el doble de pruebas de
// apple-perfil en lugar del CMS.
func LeerPlist(ruta string) (any, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: la ruta que se le pasa a la CLI.
	if err != nil {
		return nil, err
	}
	return cargarPlist(datos)
}

func contiene(lista []any, valor string) bool {
	return slices.ContainsFunc(lista, func(v any) bool { s, ok := v.(string); return ok && s == valor })
}

// valorO es d.get(clave, defecto) de un diccionario.
func valorO(d map[string]any, clave string, defecto any) any {
	if v, hay := d[clave]; hay {
		return v
	}
	return defecto
}

// obtener es d.get(clave, defecto) de un valor cualquiera: si no es un
// diccionario, el AttributeError de Python.
func obtener(d any, clave string, defecto any) (any, error) {
	m, ok := d.(map[string]any)
	if !ok {
		return nil, errConfiguracion
	}
	return valorO(m, clave, defecto), nil
}

// todasCadenas es isinstance(l, list) and all(isinstance(x, str) for x in l).
func todasCadenas(v any) ([]string, bool) {
	l, ok := v.([]any)
	if !ok {
		return nil, false
	}
	r := make([]string, 0, len(l))
	for _, x := range l {
		s, ok := x.(string)
		if !ok {
			return nil, false
		}
		r = append(r, s)
	}
	return r, true
}

// autoriza es any(isinstance(p, str) and fnmatchcase(nombre, p) for p in permitidos).
func autoriza(permitidos []any, nombre string) bool {
	return slices.ContainsFunc(permitidos, func(p any) bool {
		s, ok := p.(string)
		return ok && comopython.FnmatchCase(nombre, s)
	})
}

var (
	appIDAdmitido   = regexp.MustCompile(`^eu\.sytue\.[a-z0-9.]+$`)
	grupoAdmitido   = regexp.MustCompile(`^(?:group\.[a-z0-9.]+|[A-Z0-9]{10}\.[a-z0-9.]+)$`)
	grupoSuiteDelGo = regexp.MustCompile(`(?m)^const GrupoSuite = "([A-Z0-9]{10}\.[a-z0-9.]+)"$`)
)

// FuenteGrupo es apps/nucleo/ajustes/grupo_apple.go visto desde apps/fyne.
func FuenteGrupo(fyne string) string {
	return filepath.Join(fyne, "..", "nucleo", "ajustes", "grupo_apple.go")
}

// leerTexto es Path.read_text(): UTF-8 con los saltos de línea universales.
func leerTexto(ruta string) (string, error) {
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: ficheros del repositorio.
	if err != nil || !utf8.Valid(datos) {
		return "", errConfiguracion
	}
	return strings.ReplaceAll(strings.ReplaceAll(string(datos), "\r\n", "\n"), "\r", "\n"), nil
}

// declaraProveedor es si algún FyneApp.toml del catálogo declara la app host
// con su proveedor de archivos (Development.archivos = "si").
func declaraProveedor(fuente, host string) (bool, error) {
	resuelta, err := filepath.EvalSymlinks(fuente)
	if err != nil {
		resuelta = filepath.Clean(fuente)
	}
	cmd := filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(resuelta))), "fyne", "cmd")
	rutas, err := filepath.Glob(filepath.Join(cmd, "*", "FyneApp.toml"))
	if err != nil {
		return false, errConfiguracion
	}
	declarados := make([]map[string]any, 0, len(rutas))
	for _, ruta := range rutas {
		texto, err := leerTexto(ruta)
		if err != nil {
			return false, err
		}
		doc, err := toml.Decodificar(texto)
		if err != nil {
			return false, errConfiguracion
		}
		declarados = append(declarados, doc)
	}
	for _, a := range declarados {
		detalles, err := obtener(valorO(a, "Details", map[string]any{}), "ID", nil)
		if err != nil {
			return false, err
		}
		if id, _ := detalles.(string); id != host {
			continue
		}
		archivos, err := obtener(valorO(a, "Development", map[string]any{}), "archivos", nil)
		if err != nil {
			return false, err
		}
		if s, _ := archivos.(string); s == "si" {
			return true, nil
		}
	}
	return false, nil
}

// ValidarDerechos son las guardas semánticas de validar_derechos, después de
// autenticar el CMS: equipo, AppID, plataforma, caducidad, distribución,
// AppGroups, protección de datos, Keychain y, con solicitados (los derechos que
// se van a firmar), que el perfil los autorice todos. fyne es apps/fyne, de
// donde salen grupo_apple.go y el catálogo.
func ValidarDerechos(perfil any, appid, modo, grupo, proteccion, llavero, solicitados, fyne string) error {
	err := validarDerechos(perfil, appid, modo, grupo, proteccion, llavero, solicitados, FuenteGrupo(fyne))
	if errors.Is(err, errConfiguracion) || errors.Is(err, errFormato) {
		return &Invalido{"el perfil o la configuración no son válidos"}
	}
	return err
}

func validarDerechos(perfil any, appid, modo, grupo, proteccion, llavero, solicitados, fuente string) error { //nolint:gocognit,gocyclo,funlen // las guardas de validar_derechos, en su orden.
	mal := func(motivo string) error { return &Invalido{motivo} }
	if !slices.Contains([]string{"ios", "macappstore", "developerid"}, modo) || !appIDAdmitido.MatchString(appid) {
		return mal("AppID o plataforma no admitidos")
	}
	if !grupoAdmitido.MatchString(grupo) {
		return mal("grupo no admitido")
	}
	if proteccion != "" && (modo != "ios" || proteccion != "NSFileProtectionComplete") {
		return mal("protección no admitida")
	}
	texto, err := leerTexto(fuente)
	if err != nil {
		return err
	}
	gruposLlavero := grupoSuiteDelGo.FindAllStringSubmatch(texto, -1)
	if len(gruposLlavero) != 1 {
		return mal("no hay un equipo canónico en ajustes/grupo_apple.go")
	}
	grupoSuite := gruposLlavero[0][1]
	equipo, _, _ := strings.Cut(grupoSuite, ".")
	llaveroProveedor := ""
	if host, esProveedor := strings.CutSuffix(appid, ".archivos"); esProveedor {
		declarado, err := declaraProveedor(fuente, host)
		if err != nil {
			return err
		}
		if !declarado {
			return mal("el catálogo no declara este proveedor de archivos")
		}
		llaveroProveedor = equipo + "." + host + ".shared"
		if grupo != "group."+host || llavero != llaveroProveedor {
			return mal("el proveedor exige su propio AppGroup y Keychain")
		}
	} else if llavero != "" && llavero != grupoSuite {
		return mal("el grupo de Keychain no es el canónico de la suite")
	}
	p, ok := perfil.(map[string]any)
	if !ok {
		return errConfiguracion
	}
	derechos, hay := p["Entitlements"]
	if !hay {
		return errConfiguracion
	}
	if l, ok := valorO(p, "TeamIdentifier", nil).([]any); !ok || len(l) != 1 || l[0] != any(equipo) {
		return mal("el equipo no es el de la suite")
	}
	clave := "com.apple.application-identifier"
	if modo == "ios" {
		clave = "application-identifier"
	}
	if v, err := obtener(derechos, clave, nil); err != nil {
		return err
	} else if v != any(equipo+"."+appid) {
		return mal("el AppID no coincide exactamente")
	}
	sistema := "OSX"
	if modo == "ios" {
		sistema = "iOS"
	}
	if l, ok := valorO(p, "Platform", []any{}).([]any); !ok || !contiene(l, sistema) {
		return mal("la plataforma del perfil no coincide")
	}
	caduca, hay := p["ExpirationDate"]
	if !hay {
		return errConfiguracion
	}
	fecha, ok := caduca.(time.Time)
	if !ok {
		return errConfiguracion
	}
	if !fecha.After(time.Now()) {
		return mal("el perfil ha caducado")
	}
	depura, _ := obtener(derechos, "get-task-allow", nil)
	depuraMac, _ := obtener(derechos, "com.apple.security.get-task-allow", nil)
	if _, dispositivos := p["ProvisionedDevices"]; dispositivos || comopython.Verdadero(depura) || comopython.Verdadero(depuraMac) {
		return mal("se requiere distribución, sin dispositivos de desarrollo")
	}
	if directo, ok := valorO(p, "ProvisionsAllDevices", false).(bool); !ok || directo != (modo == "developerid") {
		return mal("el tipo de distribución no coincide")
	}
	v, _ := obtener(derechos, "com.apple.security.application-groups", []any{})
	grupos, ok := v.([]any)
	if !ok || !contiene(grupos, grupo) {
		return mal("el perfil no autoriza el AppGroup: registrar/asociar el grupo y regenerar el perfil")
	}
	if proteccion != "" {
		if v, _ := obtener(derechos, "com.apple.developer.default-data-protection", nil); v != any(proteccion) {
			return mal("el perfil no autoriza Data Protection Complete")
		}
	}
	if llavero != "" {
		v, _ := obtener(derechos, "keychain-access-groups", []any{})
		if permitidos, ok := v.([]any); !ok || !autoriza(permitidos, llavero) {
			return mal("el perfil no autoriza el grupo de Keychain de la sesión")
		}
	}
	if solicitados == "" {
		return nil
	}
	peticion, err := LeerPlist(solicitados)
	if err != nil {
		var sintaxis *xml.SyntaxError
		if errors.As(err, &sintaxis) {
			return err
		}
		return errConfiguracion
	}
	v, err = obtener(peticion, "com.apple.security.application-groups", nil)
	if err != nil {
		return err
	}
	clavesV, _ := obtener(peticion, "keychain-access-groups", []any{})
	gruposPedidos, todas := todasCadenas(v)
	if l, esLista := v.([]any); !esLista || !contiene(l, grupo) || !todas {
		return mal("los derechos no declaran los AppGroups esperados")
	}
	clavesPedidas, ok := todasCadenas(clavesV)
	if !ok {
		return mal("los derechos de Keychain no son una lista válida")
	}
	if llavero != "" && !slices.Contains(clavesPedidas, llavero) {
		return mal("los derechos del host omiten el Keychain de la suite")
	}
	if strings.HasSuffix(appid, ".widgets") && len(clavesPedidas) > 0 {
		return mal("los widgets no pueden solicitar acceso al Keychain")
	}
	if llaveroProveedor != "" && !slices.Equal(clavesPedidas, []string{llaveroProveedor}) {
		return mal("File Provider no puede leer el Keychain de la sesión ni de otra app")
	}
	// El despertar del widget por aviso silencioso (SYTUE_DESPERTAR_APPLE): solo
	// `production`, y solo si el perfil lo autoriza; si no, la app se instalaría sin
	// recibir nada, o no se instalaría.
	if aps, _ := obtener(peticion, "aps-environment", nil); aps != nil {
		autorizado, _ := obtener(derechos, "aps-environment", nil)
		if aps != any("production") || autorizado != aps {
			return mal("el perfil no autoriza los avisos: activar Push Notifications en el App ID y regenerar el perfil")
		}
	}
	for _, pedido := range gruposPedidos {
		// macOS autoriza también grupos <TeamID>.* mediante la firma del
		// mismo equipo. El grupo legado se conserva sólo para migrar MAS.
		legadoMac := modo != "ios" && pedido == grupoSuite
		if !legadoMac && !contiene(grupos, pedido) {
			return mal("el perfil no autoriza todos los AppGroups solicitados")
		}
	}
	v, _ = obtener(derechos, "keychain-access-groups", []any{})
	permitidos, ok := v.([]any)
	if !ok || slices.ContainsFunc(clavesPedidas, func(g string) bool { return !autoriza(permitidos, g) }) {
		return mal("el perfil no autoriza todos los grupos de Keychain solicitados")
	}
	return nil
}
