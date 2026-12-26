// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// plistDelHost es el Info.plist del .app que se va a firmar.
func plistDelHost(app, plataforma string) (map[string]any, error) {
	if esEnlace(app) || !esDirectorio(app) {
		return nil, errors.New("el host debe ser un bundle real")
	}
	ruta := filepath.Join(app, "Info.plist")
	if plataforma != "ios" {
		ruta = filepath.Join(app, "Contents", "Info.plist")
	}
	crudo, err := os.ReadFile(ruta) //nolint:gosec // G304: el Info.plist del host que se firma.
	if err != nil {
		return nil, err
	}
	datos, err := plist.Dict(crudo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ruta, err)
	}
	return datos, nil
}

// abrePuente dice si el ejecutable lleva, con el NUL de la cadena de C, la ruta del
// puente dentro del bundle: en iOS el host de `fyne package` no lo enlaza, lo abre con
// dlopen por esa ruta (SYTUE_PUENTE_DLOPEN, apps/nucleo/widgets/notify_apple.go).
func abrePuente(ejecutable string) (bool, error) {
	datos, err := os.ReadFile(ejecutable) //nolint:gosec // G304: el ejecutable del host que se firma.
	if err != nil {
		return false, err
	}
	ruta := "@executable_path/Frameworks/" + catalogo.PuenteWidgets + ".framework/" + catalogo.PuenteWidgets + "\x00"
	return bytes.Contains(datos, []byte(ruta)), nil
}

var (
	// En un host que lleva PlugIns o Frameworks como enlace, el contenido iría fuera.
	errFueraDelHost = errors.New("el contenido anidado debe quedar dentro del host")
	errEnlazado     = errors.New("no se sustituye contenido anidado enlazado fuera del bundle")
)

// esPuente: el host enlaza el puente por @rpath, en la forma plana (iOS) o versionada
// (macOS) del framework; nada parecido vale.
func esPuente(biblioteca string) bool {
	p := catalogo.PuenteWidgets
	return biblioteca == "@rpath/"+p+".framework/"+p || biblioteca == "@rpath/"+p+".framework/Versions/A/"+p
}

// plan es una extensión que se mete en el host: su producto, su App ID, su carpeta
// de derechos en apps/fyne/xcode/<app>/ y lo que su perfil tiene que autorizar.
type plan struct {
	nombre, identificador, carpeta, grupo, proteccion, llavero string
}

// anidada es una extensión ya copiada, con los derechos con que se firma.
type anidada struct{ bundle, derechos string }

// insercion es lo que dura una inserción: rutas y resultados intermedios.
type insercion struct {
	w                                    *widgetkit
	host, destino, identidad, plataforma string
	raiz, ejecutable                     string
	extensiones, frameworks              string
	soporteSwift, soporteIphoneos        string
	conWidgets                           bool
}

// insertar mete en `host` (ya empaquetado, sin firmar aún) las extensiones de `a` y el
// puente, con su perfil comprobado, las bibliotecas de Swift y SwiftSupport, y firma
// solo el contenido anidado: el host lo firma después quien empaqueta. File Provider no
// depende de WidgetKit.
func (w *widgetkit) insertar(productos, host, destino, identidad string, a *catalogo.App, conWidgets, conjunto bool) error {
	in := &insercion{w: w, host: host, destino: destino, identidad: identidad, plataforma: "macos", conWidgets: conWidgets}
	if destino == "ios" {
		in.plataforma = "ios"
	}
	if err := in.comprobarHost(a); err != nil {
		return err
	}
	previa := cambiarUmask(0o022)
	defer cambiarUmask(previa)
	for _, carpeta := range []string{in.extensiones, in.frameworks} {
		if esEnlace(carpeta) || !dentroDe(resolver(carpeta), resolver(host)) {
			return errFueraDelHost
		}
		if err := os.MkdirAll(carpeta, 0o777); err != nil { //nolint:gosec // G301: la umask es 022; el modo, justo después.
			return err
		}
		if err := os.Chmod(carpeta, 0o755); err != nil { //nolint:gosec // G302: un bundle se lee por todos.
			return err
		}
	}
	planes, err := in.planes(a, conjunto)
	if err != nil {
		return err
	}
	if len(planes) == 0 {
		return errors.New("la app no declara ninguna extensión seleccionada")
	}
	anidadas, err := in.copiarExtensiones(productos, a, planes)
	if err != nil {
		return err
	}
	puente, err := in.copiarPuente(productos)
	if err != nil {
		return err
	}
	dylibs, idsSoporte, err := in.bibliotecasSwift()
	if err != nil {
		return err
	}
	if err := in.firmar(dylibs, puente, anidadas); err != nil {
		return err
	}
	resumen := pyjson.Objeto{}.Con("host", a.ID)
	var identificadores []string
	for _, p := range planes {
		identificadores = append(identificadores, p.identificador)
	}
	resumen = resumen.Con("extensions", identificadores).Con("distribution", destino).
		Con("profileVerified", true).Con("nestedSignaturesVerified", true)
	if len(idsSoporte) > 0 {
		resumen = resumen.Con("swiftSupport", idsSoporte)
	}
	linea, err := pyjson.Codificar(resumen, pyjson.Linea)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(w.salida, linea)
	return err
}

// comprobarHost: que sea el bundle de la app, dentro del Payload en iOS, y que cargue
// el puente (por enlace o, en iOS, por dlopen) con un rpath que lo encuentre.
func (in *insercion) comprobarHost(a *catalogo.App) error {
	info, err := plistDelHost(in.host, in.plataforma)
	if err != nil {
		return err
	}
	if info["CFBundleIdentifier"] != a.ID {
		return errors.New("el bundle host no corresponde a la app del catálogo")
	}
	padre := filepath.Dir(in.host)
	if in.plataforma == "ios" && (filepath.Base(padre) != "Payload" || esEnlace(padre)) {
		return errors.New("el host iOS debe estar dentro del Payload real del IPA")
	}
	in.raiz = in.host
	if in.plataforma != "ios" {
		in.raiz = filepath.Join(in.host, "Contents")
	}
	nombre, ok := info["CFBundleExecutable"].(string)
	if !ok {
		return errors.New("'CFBundleExecutable'")
	}
	in.ejecutable = filepath.Join(in.raiz, nombre)
	if in.plataforma != "ios" {
		in.ejecutable = filepath.Join(in.raiz, "MacOS", nombre)
	}
	in.extensiones, in.frameworks = filepath.Join(in.raiz, "PlugIns"), filepath.Join(in.raiz, "Frameworks")
	in.soporteSwift = filepath.Join(filepath.Dir(filepath.Dir(in.host)), "SwiftSupport")
	in.soporteIphoneos = filepath.Join(in.soporteSwift, "iphoneos")
	if !in.conWidgets {
		return nil
	}
	if in.plataforma == "ios" {
		abre, err := abrePuente(in.ejecutable)
		if err != nil || abre {
			return err
		}
	}
	// Lo que antes se miraba con `otool -L` y `otool -l`, en cada arquitectura.
	rodajas, err := in.w.leerMachO(in.ejecutable)
	if err != nil {
		return fmt.Errorf("el ejecutable del host: %w", err)
	}
	if len(rodajas) == 0 || slices.ContainsFunc(rodajas, func(r rodaja) bool { return !slices.ContainsFunc(r.bibliotecas, esPuente) }) {
		return errors.New("el host no carga el puente WidgetKit; no se incorpora un widget sin actualización")
	}
	rpath := "@executable_path/../Frameworks"
	if in.plataforma == "ios" {
		rpath = "@executable_path/Frameworks"
	}
	if slices.ContainsFunc(rodajas, func(r rodaja) bool { return !slices.Contains(r.rpaths, rpath) }) {
		return errors.New("el host no puede resolver su framework WidgetKit")
	}
	return nil
}

func (in *insercion) planes(a *catalogo.App, conjunto bool) ([]plan, error) {
	proteccion := ""
	if in.plataforma == "ios" {
		proteccion = "NSFileProtectionComplete"
	}
	var planes []plan
	if in.conWidgets {
		grupo, err := catalogo.GrupoWidgets(in.w.raiz)
		if err != nil {
			return nil, delCatalogo(err)
		}
		planes = append(planes, plan{productoWidgets(a, conjunto), a.ID + ".widgets", "widgets", grupo, proteccion, ""})
	}
	if a.Archivos {
		planes = append(planes, plan{
			"Archivos.appex", a.ID + ".archivos", "archivos", "group." + a.ID, proteccion,
			catalogo.Equipo + "." + a.ID + ".shared",
		})
	}
	return planes, nil
}

// copiarExtensiones comprueba el perfil de cada extensión contra sus derechos
// (apple-firma.sh verificar-perfil-grupo), la copia a PlugIns con su perfil dentro y la
// deja legible.
func (in *insercion) copiarExtensiones(productos string, a *catalogo.App, planes []plan) ([]anidada, error) {
	firma := filepath.Join(catalogo.Guiones(in.w.raiz), "apple-firma.sh")
	plataformaDerechos := "macos.entitlements"
	if in.plataforma == "ios" {
		plataformaDerechos = "ios.entitlements"
	}
	var anidadas []anidada
	for _, p := range planes {
		ruta, err := in.w.capturar([]string{"bash", firma, "perfil-ruta", p.identificador, in.destino})
		if err != nil {
			return nil, err
		}
		perfil := strings.TrimSpace(ruta)
		derechos := filepath.Join(catalogo.Xcode(in.w.raiz), a.Clave, p.carpeta, plataformaDerechos)
		if err := in.w.ejecutar([]string{
			"bash", firma, "verificar-perfil-grupo", perfil,
			p.identificador, in.destino, p.grupo, p.proteccion, p.llavero, derechos,
		}); err != nil {
			return nil, err
		}
		bundle := filepath.Join(in.extensiones, p.nombre)
		if err := sustituir(filepath.Join(productos, p.nombre), bundle); err != nil {
			return nil, err
		}
		perfilDestino := filepath.Join(bundle, "embedded.mobileprovision")
		if in.plataforma != "ios" {
			perfilDestino = filepath.Join(bundle, "Contents", "embedded.provisionprofile")
		}
		if err := copiarContenido(perfil, perfilDestino); err != nil {
			return nil, err
		}
		// El perfil se copia del almacén privado del job Apple: mientras se monta, solo
		// para su dueño (0600). Instalado pertenece a root y debe poder leerlo quien
		// ejecuta la app (90255): esa lectura pública, y solo esa (0444), la concede
		// después, a propósito y para todo el bundle, hacerLegiblePublico.
		if err := os.Chmod(perfilDestino, 0o600); err != nil {
			return nil, err
		}
		if err := hacerLegiblePublico(bundle); err != nil {
			return nil, err
		}
		anidadas = append(anidadas, anidada{bundle, derechos})
	}
	return anidadas, nil
}

// sustituir copia el producto `origen` en `destino`, quitando antes lo que hubiera;
// nunca a través de un enlace.
func sustituir(origen, destino string) error {
	if esEnlace(destino) {
		return errEnlazado
	}
	if existe(destino) {
		if err := os.RemoveAll(destino); err != nil {
			return err
		}
	}
	return copiarArbol(origen, destino)
}

func (in *insercion) copiarPuente(productos string) (string, error) {
	if !in.conWidgets {
		return "", nil
	}
	nombre := catalogo.PuenteWidgets + ".framework"
	puente := filepath.Join(in.frameworks, nombre)
	if err := sustituir(filepath.Join(productos, nombre), puente); err != nil {
		return "", err
	}
	return puente, hacerLegiblePublico(puente)
}

// bibliotecasSwift copia con swift-stdlib-tool las bibliotecas de Swift que piden las
// extensiones y el puente (y, en iOS, su copia sin firmar en SwiftSupport del IPA), y
// comprueba que solo quede lo que App Store Connect admite. Devuelve las dylibs de
// Frameworks que hay que firmar y el signing ID de cada una de SwiftSupport.
func (in *insercion) bibliotecasSwift() ([]string, pyjson.Objeto, error) {
	plataformaSDK := "macosx"
	if in.plataforma == "ios" {
		plataformaSDK = "iphoneos"
	}
	orden := []string{
		"xcrun", "swift-stdlib-tool", "--copy", "--platform", plataformaSDK,
		"--scan-executable", in.ejecutable, "--scan-folder", in.extensiones,
		"--scan-folder", in.frameworks, "--destination", in.frameworks, "--sign", in.identidad,
	}
	if in.plataforma == "ios" {
		if esEnlace(in.soporteSwift) || (existe(in.soporteSwift) && esEnlace(in.soporteIphoneos)) {
			return nil, nil, errors.New("SwiftSupport no puede ser un enlace simbólico")
		}
		if (existe(in.soporteSwift) && !esDirectorio(in.soporteSwift)) || (existe(in.soporteIphoneos) && !esDirectorio(in.soporteIphoneos)) {
			return nil, nil, errors.New("SwiftSupport/iphoneos debe ser un directorio")
		}
		// swift-stdlib-tool añade por su cuenta el subdirectorio <platform> (iphoneos)
		// bajo --unsigned-destination: pasar SwiftSupport/iphoneos creaba
		// SwiftSupport/iphoneos/iphoneos y disparaba el rechazo 90430 en Apple.
		// Tampoco se pasa --strip-bitcode (retirado en Xcode 16+).
		if err := os.MkdirAll(in.soporteSwift, 0o777); err != nil { //nolint:gosec // G301: la umask es 022; el modo, justo después.
			return nil, nil, err
		}
		if err := os.Chmod(in.soporteSwift, 0o755); err != nil { //nolint:gosec // G302: lo lee App Store Connect.
			return nil, nil, err
		}
		orden = append(orden, "--unsigned-destination", in.soporteSwift)
	} else {
		orden = append(orden, "--Xcodesign", "--options=runtime", "--Xcodesign", "--timestamp")
	}
	if err := in.w.ejecutar(orden); err != nil {
		return nil, nil, err
	}
	if err := in.quitarOriginales(); err != nil {
		return nil, nil, err
	}
	dylibs, err := in.dylibsDeFrameworks()
	if err != nil {
		return nil, nil, err
	}
	for _, carpeta := range []string{in.extensiones, in.frameworks} {
		if err := hacerLegiblePublico(carpeta); err != nil {
			return nil, nil, err
		}
	}
	if in.plataforma != "ios" || !existe(in.soporteSwift) {
		return dylibs, nil, nil
	}
	ids, err := in.soporteSwiftComprobado(dylibs)
	return dylibs, ids, err
}

// quitarOriginales borra las copias *.dylib.original que deja swift-stdlib-tool de
// Xcode 27, firmadas con el certificado de cadena antiguo de Apple (serie 33, caducado),
// que App Store Connect y notarytool rechazan (90284, 41166113491 en Sytue Cast/Rooms).
func (in *insercion) quitarOriginales() error {
	carpetas := []string{in.frameworks}
	if in.plataforma == "ios" {
		carpetas = append(carpetas, in.soporteSwift)
	}
	for _, carpeta := range carpetas {
		if !existe(carpeta) {
			continue
		}
		rutas, err := descendientes(carpeta)
		if err != nil {
			return err
		}
		for _, residuo := range rutas {
			if !strings.HasSuffix(filepath.Base(residuo), ".original") {
				continue
			}
			if esEnlace(residuo) || !esFichero(residuo) {
				return errors.New("residuo .original inesperado en soporte Swift")
			}
			if err := os.Remove(residuo); err != nil {
				return err
			}
		}
	}
	return nil
}

// dylibsDeFrameworks comprueba que en Frameworks solo haya dylibs y frameworks reales
// y devuelve las dylibs, en orden.
func (in *insercion) dylibsDeFrameworks() ([]string, error) {
	entradas, err := os.ReadDir(in.frameworks)
	if err != nil {
		return nil, err
	}
	var dylibs []string
	for _, e := range entradas {
		ruta := filepath.Join(in.frameworks, e.Name())
		admitida := !esEnlace(ruta) && ((esFichero(ruta) && sufijo(e.Name()) == ".dylib") ||
			(esDirectorio(ruta) && sufijo(e.Name()) == ".framework"))
		if !admitida {
			return nil, errors.New("contenido no admitido en Frameworks: " + e.Name())
		}
		if coincide, _ := filepath.Match("*.dylib", e.Name()); coincide && esFichero(ruta) {
			dylibs = append(dylibs, ruta)
		}
	}
	return dylibs, nil
}

// soporteSwiftComprobado exige que SwiftSupport/iphoneos tenga exactamente las dylibs
// de Frameworks, y nada más. Vacío se borra: App Store Connect rechaza un SwiftSupport
// vacío (90430).
func (in *insercion) soporteSwiftComprobado(dylibs []string) (pyjson.Objeto, error) {
	rutas, err := descendientes(in.soporteSwift)
	if err != nil {
		return nil, err
	}
	var soporte []string
	for _, e := range rutas {
		nombre := filepath.Base(e)
		info, err := os.Lstat(e)
		if err != nil {
			return nil, err
		}
		switch {
		case info.Mode()&fs.ModeSymlink != 0:
			return nil, errors.New("contenido no admitido en SwiftSupport: " + nombre)
		case info.IsDir():
			if e != in.soporteIphoneos {
				return nil, errors.New("contenido no admitido en SwiftSupport: " + nombre)
			}
			continue
		case filepath.Dir(e) != in.soporteIphoneos || !info.Mode().IsRegular() || sufijo(nombre) != ".dylib":
			return nil, errors.New("contenido no admitido en SwiftSupport: " + nombre)
		}
		soporte = append(soporte, e)
	}
	nombresSoporte, nombresFrameworks := nombres(soporte), nombres(dylibs)
	if !slices.Equal(nombresSoporte, nombresFrameworks) {
		return nil, fmt.Errorf("SwiftSupport no coincide con Frameworks: %s != %s", reprLista(nombresSoporte), reprLista(nombresFrameworks))
	}
	if len(soporte) == 0 {
		return nil, os.RemoveAll(in.soporteSwift)
	}
	if err := hacerLegiblePublico(in.soporteSwift); err != nil {
		return nil, err
	}
	ids := pyjson.Objeto{}
	for _, dylib := range soporte {
		id, err := in.w.identificadorFirma(dylib)
		if err != nil {
			return nil, err
		}
		ids = ids.Con(filepath.Base(dylib), id)
	}
	return ids, nil
}

func nombres(rutas []string) []string {
	n := make([]string, len(rutas))
	for i, r := range rutas {
		n[i] = filepath.Base(r)
	}
	return n
}

// firmar firma las dylibs, el puente y las extensiones (con sus derechos), nunca el
// host, y lo verifica todo con `codesign --verify --strict`. En macOS, con hardened
// runtime y sello de tiempo.
func (in *insercion) firmar(dylibs []string, puente string, anidadas []anidada) error {
	firma := []string{"codesign", "-f", "-s", in.identidad}
	if in.plataforma == "macos" {
		firma = append(firma, "--options", "runtime", "--timestamp")
	}
	con := func(resto ...string) []string { return append(slices.Clone(firma), resto...) }
	var verificar []string
	for _, dylib := range dylibs {
		if err := in.w.ejecutar(con(dylib)); err != nil {
			return err
		}
	}
	verificar = append(verificar, dylibs...)
	if puente != "" {
		if err := in.w.ejecutar(con(puente)); err != nil {
			return err
		}
		verificar = append(verificar, puente)
	}
	for _, a := range anidadas {
		if err := in.w.ejecutar(con("--entitlements", a.derechos, a.bundle)); err != nil {
			return err
		}
		verificar = append(verificar, a.bundle)
	}
	for _, ruta := range verificar {
		if err := in.w.ejecutar([]string{"codesign", "--verify", "--strict", ruta}); err != nil {
			return err
		}
	}
	return nil
}
