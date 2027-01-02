// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// appstore-publicar sube a App Store Connect (API v1) la ficha de cada app de
// apps/fyne/appstore/ y, con una confirmación escrita a mano, envía a revisión
// la versión con su build. Ver «App Store: ficha y envío por la API» en
// docs/operations.md y apps/fyne/appstore/README.md.
//
//	appstore-publicar --seco [app...]      valida textos, capturas y ficha.json; no llama a nadie
//	appstore-publicar --sondear [--version X.Y.Z] [app...]
//	                                       versiones y, con --version, estados de builds. Solo GET
//	appstore-publicar --preparacion [--version X.Y.Z] [app...]
//	                                       metadatos reutilizables y ausencias; solo GET, sin datos personales
//	appstore-publicar --ficha [--version X.Y.Z] [app...]
//	                                       textos, capturas, categoría, edades, precio y países
//	appstore-publicar --paises [app...]    lleva la disponibilidad ya creada a la política de
//	                                       scripts/paises.json; pide APPSTORE_CONFIRMAR_PAISES
//	appstore-publicar --revision --version X.Y.Z [app...]
//	                                       ata el build de esa versión y la ENVÍA A REVISIÓN
//	appstore-publicar --notas --version X.Y.Z [app...]
//	                                       actualiza sólo las notas de la versión exacta existente
//	appstore-publicar --cifrado-exento --version X.Y.Z [app...]
//	                                       completa solo el cifrado pendiente, sin Francia ni revisión
//	appstore-publicar --caducar --version X.Y.Z --build N [app...]
//	                                       caduca en TestFlight esa build y solo esa
//
// Se ejecuta desde la raíz del repositorio (o cualquier carpeta dentro): lee
// apps/fyne/appstore, apps/fyne/cmd/*/FyneApp.toml, apps/fyne/scripts/paises.json
// y, en --cifrado-exento, apps/fyne/xcode/Info-*.plist. Es el puerto a Go de
// apps/fyne/scripts/appstore-publicar.py, con los mismos mensajes y códigos de
// salida; el token se firma en memoria (tools/internal/appstore), sin openssl.
//
// CREDENCIALES: APP_STORE_CONNECT_ISSUER_ID, _KEY_IDENTIFIER y _PRIVATE_KEY,
// secretos de GitHub que .github/workflows/appstore-publicar.yml pasa a esta
// orden. Nunca van al repositorio. Se admite el PEM completo del .p8, sus saltos
// escapados o una copia en base64, y las referencias @file:/@env: de
// codemagic-cli-tools. Un valor ilegible se rechaza antes de llamar a Apple, sin
// imprimirlo.
//
// `--revision` NO se dispara por accidente: exige APPSTORE_CONFIRMAR_REVISION con
// la frase exacta `ENVIAR_<n>_APPS_A_REVISION`, donde <n> es el número de apps que
// se envían (7 si no se nombra ninguna: Sytue One, Mail, Calendar, Notepads, Drive,
// Photos y Rooms),
// y no cancela ni pisa una revisión que ya esté en curso. Tampoco declara el
// cifrado: si el build no tiene contestado el cuestionario, se niega.
//
// `--plataformas "IOS MAC_OS"` (por defecto las dos) acota a una.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/plist"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// api es lo que se usa del cliente de App Store Connect; las pruebas ponen un doble.
type api interface {
	Pedir(metodo, ruta string, cuerpo any, tolerar ...int) (map[string]any, error)
	Lista(ruta string) ([]map[string]any, error)
	Escribir(tipo string, attrs, rels pyjson.Objeto, id, ruta string) (map[string]any, error)
}

// programa lleva el estado que en Python eran globales del módulo.
type programa struct {
	scripts string // apps/fyne/scripts
	fichas  string // apps/fyne/appstore, o APPSTORE_DIR
	cmd     string // apps/fyne/cmd
	xcode   string // apps/fyne/xcode

	excluidos []string // iso3 de paises.json, ordenados
	entorno   func(string) (string, bool)
	salida    io.Writer
	errores   io.Writer
	fallos    int

	// conectar lee las credenciales y construye el cliente (la clase Apple del
	// guion); las pruebas lo cambian por un doble o comprueban que no se llega.
	conectar func() (api, error)
	// subida sube los trozos de cada captura a las URL que da Apple.
	subida *http.Client
	// sinFrancia es comprobarSinFrancia; las pruebas lo cambian por mutantes.
	sinFrancia func(a api, id string)
}

func main() {
	p, err := nuevoPrograma(os.LookupEnv, os.Stdout, os.Stderr)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(p.correr(os.Args[1:]))
}

// raizDelRepo busca hacia arriba la carpeta que contiene apps/fyne/scripts.
func raizDelRepo() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "apps", "fyne", "scripts")); err == nil && info.IsDir() {
			return dir, nil
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			return "", errors.New("appstore-publicar: no encuentro apps/fyne/scripts; ejecútalo dentro del repositorio")
		}
		dir = padre
	}
}

func nuevoPrograma(entorno func(string) (string, bool), salida, errores io.Writer) (*programa, error) {
	raiz, err := raizDelRepo()
	if err != nil {
		return nil, err
	}
	p := &programa{
		scripts: filepath.Join(raiz, "apps", "fyne", "scripts"),
		cmd:     filepath.Join(raiz, "apps", "fyne", "cmd"),
		xcode:   filepath.Join(raiz, "apps", "fyne", "xcode"),
		entorno: entorno,
		salida:  salida,
		errores: errores,
		subida:  &http.Client{Timeout: 300 * time.Second},
	}
	p.conectar = func() (api, error) {
		cred, err := appstore.CredencialesDelEntorno(appstore.Entorno(p.entorno))
		if err != nil {
			return nil, err
		}
		c := appstore.Nuevo(cred)
		if base := p.env("APPSTORE_API"); base != "" {
			c.Base = base
		}
		return c, nil
	}
	p.sinFrancia = p.comprobarSinFrancia
	// APPSTORE_DIR solo lo cambia el guardián, para verlo en rojo.
	p.fichas = p.env("APPSTORE_DIR")
	if p.fichas == "" {
		p.fichas = filepath.Join(raiz, "apps", "fyne", "appstore")
	}
	// Países: todos los territorios de la App Store salvo los excluidos de
	// paises.json (decisión del titular el 2026-11-01; antes, UE + EEE + Suiza).
	// Francia sigue fuera mientras no se tramite su declaración de cifrado ante
	// la ANSSI, y la disponibilidad automática en territorios nuevos sigue
	// desactivada: la lista se calcula y se comprueba. El mismo fichero lo lee
	// play-publicar.sh.
	rutaPaises := p.env("SYTUE_PAISES")
	if rutaPaises == "" {
		rutaPaises = filepath.Join(p.scripts, "paises.json")
	}
	datos, err := os.ReadFile(rutaPaises) //nolint:gosec // G304: ruta del repositorio o de SYTUE_PAISES.
	if err != nil {
		return nil, fmt.Errorf("appstore-publicar: %w", err)
	}
	var paises struct {
		Excluidos []struct {
			ISO3 string `json:"iso3"`
		} `json:"excluidos"`
	}
	if err := json.Unmarshal(datos, &paises); err != nil {
		return nil, fmt.Errorf("appstore-publicar: %s: %w", rutaPaises, err)
	}
	for _, e := range paises.Excluidos {
		if !slices.Contains(p.excluidos, e.ISO3) {
			p.excluidos = append(p.excluidos, e.ISO3)
		}
	}
	slices.Sort(p.excluidos)
	return p, nil
}

func (p *programa) env(clave string) string {
	v, _ := p.entorno(clave)
	return v
}

func (p *programa) excluido(iso3 string) bool { return slices.Contains(p.excluidos, iso3) }

// error anota un fallo de validación, como la función error() del guion.
func (p *programa) error(formato string, args ...any) {
	fmt.Fprintf(p.errores, "::error::"+formato+"\n", args...)
	p.fallos++
}

func (p *programa) aviso(formato string, args ...any) {
	fmt.Fprintf(p.errores, formato+"\n", args...)
}

var (
	reVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	reBuild   = regexp.MustCompile(`^\d+$`)
	modos     = []string{"--seco", "--sondear", "--preparacion", "--ficha", "--paises", "--revision", "--cifrado-exento", "--notas", "--caducar"}
)

const uso = `uso: appstore-publicar --seco|--sondear|--preparacion|--ficha|--paises|--revision|--cifrado-exento|--notas|--caducar [--version X.Y.Z] [--build N] [--plataformas "IOS MAC_OS"] [app...]`

// correr es el main() del guion: devuelve el código de salida.
func (p *programa) correr(argv []string) (codigo int) {
	defer func() {
		switch r := recover().(type) {
		case nil:
		case salir:
			fmt.Fprintln(p.errores, r.msg)
			codigo = 1
		case *excepcion:
			// Lo que Python dejaba escapar como traceback: rojo, con su tipo.
			fmt.Fprintf(p.errores, "appstore-publicar: excepción sin atrapar: %s\n", r.repr())
			codigo = 1
		default:
			panic(r)
		}
	}()
	return p.principal(argv)
}

//nolint:gocognit,gocyclo // una comprobación tras otra, en el orden del guion original.
func (p *programa) principal(argv []string) int {
	modo, version, build, plataformas := "", "", "", []string{"IOS", "MAC_OS"}
	var apps []string
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case slices.Contains(modos, a):
			if modo != "" {
				panic(salir{"appstore-publicar: un solo modo cada vez"})
			}
			modo = a[2:]
		case a == "--version" && i+1 < len(argv):
			i++
			version = argv[i]
		case a == "--build" && i+1 < len(argv):
			i++
			build = argv[i]
		case a == "--plataformas" && i+1 < len(argv):
			i++
			plataformas = strings.Fields(argv[i])
		case strings.HasPrefix(a, "-"):
			modo = ""
			i = len(argv)
		default:
			apps = append(apps, a)
		}
	}
	if modo == "" || len(plataformas) == 0 || slices.ContainsFunc(plataformas, func(x string) bool { return x != "IOS" && x != "MAC_OS" }) {
		p.aviso("%s", uso)
		return 2
	}
	if version != "" && !reVersion.MatchString(version) {
		p.aviso("appstore-publicar: la versión tiene que ser X.Y.Z y es «%s»", version)
		return 2
	}
	if len(apps) == 0 {
		apps = p.lasDeLaTienda()
	}

	if modo == "notas" {
		if version == "" {
			p.aviso("appstore-publicar: notas requiere --version X.Y.Z de una versión existente")
			return 2
		}
		if repetidas(apps) || repetidas(plataformas) {
			p.aviso("appstore-publicar: notas no admite apps o plataformas repetidas")
			return 2
		}
	}

	if modo == "cifrado-exento" {
		if p.env("APPSTORE_CONFIRMAR_CIFRADO") != "ESTANDAR_EXENTO_SIN_FRANCIA" || version == "" {
			p.aviso("appstore-publicar: cifrado-exento requiere --version X.Y.Z y APPSTORE_CONFIRMAR_CIFRADO=ESTANDAR_EXENTO_SIN_FRANCIA")
			return 2
		}
		// Esta política es la ya revisada para la suite, no un clasificador automático.
		if !p.excluido("FRA") {
			p.aviso("appstore-publicar: Francia está en la política de distribución; no se declara exención")
			return 2
		}
		for _, so := range []string{"ios", "macos"} {
			if !p.xcodeExento(so) {
				p.aviso("appstore-publicar: la política de Xcode no declara exención estándar")
				return 2
			}
		}
	}

	// Cambiar países es visible para todo el mundo: frase fija, antes de leer credenciales.
	if modo == "paises" && p.env("APPSTORE_CONFIRMAR_PAISES") != "GLOBAL_SALVO_EXCLUIDOS" {
		p.aviso("appstore-publicar: --paises requiere APPSTORE_CONFIRMAR_PAISES=GLOBAL_SALVO_EXCLUIDOS")
		return 2
	}

	// El envío a revisión no admite atajos: la frase exacta, con el número de apps, o nada.
	// Se comprueba ANTES de leer una sola credencial.
	if modo == "revision" {
		frase := fmt.Sprintf("ENVIAR_%d_APPS_A_REVISION", len(apps))
		if p.env("APPSTORE_CONFIRMAR_REVISION") != frase {
			p.aviso("appstore-publicar: la revisión requiere APPSTORE_CONFIRMAR_REVISION=%s", frase)
			return 2
		}
		if version == "" {
			p.aviso("appstore-publicar: la revisión requiere --version X.Y.Z, la del build que se envía")
			return 2
		}
	}

	// Caducar deja la build fuera de TestFlight para siempre: la frase con el número de
	// build, o nada. Se comprueba ANTES de leer una sola credencial.
	if modo == "caducar" {
		if version == "" || !reBuild.MatchString(build) {
			p.aviso("appstore-publicar: caducar requiere --version X.Y.Z y --build N")
			return 2
		}
		frase := "CADUCAR_BUILD_" + build
		if p.env("APPSTORE_CONFIRMAR_CADUCAR") != frase {
			p.aviso("appstore-publicar: caducar requiere APPSTORE_CONFIRMAR_CADUCAR=%s", frase)
			return 2
		}
	}

	ficha, err := p.leerFicha()
	if err != nil {
		p.aviso("appstore-publicar: %v", err)
		return 1
	}
	if !slices.Contains([]string{"sondear", "preparacion", "cifrado-exento", "paises", "caducar"}, modo) {
		p.validarComun(ficha)
		for _, app := range apps {
			p.validar(app, ficha)
		}
	} else {
		for _, app := range apps {
			if _, ok := km(ficha, "apps")[app]; !ok {
				p.error("%s: no está en ficha.json", app)
			}
		}
	}
	if p.fallos > 0 {
		p.aviso("appstore-publicar: %d errores de validación", p.fallos)
		return 1
	}
	if modo == "seco" {
		fmt.Fprintf(p.salida, "appstore-publicar --seco: %d apps válidas (%s)\n", len(apps), strings.Join(apps, " "))
		return 0
	}

	for _, v := range []string{appstore.VarEmisor, appstore.VarClave, appstore.VarPEM} {
		if p.env(v) == "" {
			p.aviso("::error::falta %s: es un secreto de GitHub Actions (APP_STORE_CONNECT_*, CERTIFICATE_PRIVATE_KEY) que pasa appstore-publicar.yml", v)
			return 1
		}
	}
	asc, err := p.conectar()
	if err != nil {
		// Solo categorías constantes: no se imprime la referencia, el nombre de
		// otra variable, una ruta, el PEM ni el error de una biblioteca externa.
		tipo := tipoDeEntrada(p.env(appstore.VarPEM))
		p.aviso("::error::%s: %v (entrada %s); usa PEM del .p8, saltos escapados, base64 PEM/DER o referencias @file:/@env: de codemagic-cli-tools", appstore.VarPEM, err, tipo)
		return 1
	}
	switch modo {
	case "cifrado-exento":
		return p.completarExencion(asc, apps, ficha, plataformas, version)
	case "notas":
		return p.actualizarNotas(asc, apps, ficha, plataformas, version)
	}
	hacer := map[string]func(api, string, map[string]any, []string, string){
		"sondear":     p.sondear,
		"preparacion": p.preparacion,
		"ficha":       p.publicarFicha,
		"paises":      p.ajustarPaises,
		"revision":    p.enviarARevision,
		"caducar": func(a api, app string, ficha map[string]any, plataformas []string, version string) {
			p.caducar(a, app, ficha, plataformas, version, build)
		},
	}[modo]
	var malas []string
	for _, app := range apps {
		e := atrapar(func() { hacer(asc, app, ficha, plataformas, version) }, errRuntime, errClave, errIteracion, errURL)
		if e != nil {
			if e.tipo == errRuntime {
				p.aviso("✗ %s: %s", app, e.msg)
			} else {
				p.aviso("✗ %s: %s", app, e.repr())
			}
			malas = append(malas, app)
		}
	}
	if len(malas) > 0 {
		p.aviso("::error::sin terminar: %s", strings.Join(malas, " "))
		return 1
	}
	return 0
}

// tipoDeEntrada clasifica la clave para el mensaje de error sin mostrarla.
func tipoDeEntrada(valor string) string {
	entrada := strings.TrimLeft(strings.TrimSpace(valor), "\ufeff")
	pem := strings.Repeat("-", 5) + "BEGIN "
	for _, prefijo := range []string{"@file:", "@env:", pem} {
		if strings.HasPrefix(entrada, prefijo) {
			return prefijo
		}
	}
	if strings.HasPrefix(entrada, "{") || strings.HasPrefix(entrada, "[") || strings.HasPrefix(entrada, `"`) {
		return "JSON"
	}
	return "contenido"
}

func repetidas(lista []string) bool {
	vistas := map[string]bool{}
	for _, x := range lista {
		if vistas[x] {
			return true
		}
		vistas[x] = true
	}
	return false
}

// xcodeExento dice si Info-<so>.plist declara ITSAppUsesNonExemptEncryption = false.
func (p *programa) xcodeExento(so string) bool {
	datos, err := os.ReadFile(filepath.Join(p.xcode, "Info-"+so+".plist")) //nolint:gosec // G304: ruta fija del repositorio.
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: %v", err)})
	}
	m, err := plist.Dict(datos)
	if err != nil {
		panic(salir{fmt.Sprintf("appstore-publicar: Info-%s.plist: %v", so, err)})
	}
	v, ok := m["ITSAppUsesNonExemptEncryption"]
	return ok && v == false
}

func (p *programa) leerFicha() (map[string]any, error) {
	datos, err := os.ReadFile(filepath.Join(p.fichas, "ficha.json"))
	if err != nil {
		return nil, err
	}
	var ficha map[string]any
	if err := appstore.Decodificar(datos, &ficha); err != nil {
		return nil, fmt.Errorf("ficha.json: %w", err)
	}
	return ficha, nil
}
