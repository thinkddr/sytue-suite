// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Command apple-cms-existing-validate valida por GET los 93 CMS de los perfiles
// de Apple ya emitidos (31 destinos del catálogo por plataforma): no firma, no
// instala y no usa llaveros. Era apps/fyne/scripts/apple-cms-existing-validate.py,
// con la misma salida y los mismos códigos.
//
// Cada destino imprime una línea de JSON con su App ID, la plataforma y si su
// perfil existente es válido (CMSValidated), y al final un resumen. Sale con 0
// solo si los 93 son válidos. Cualquier fallo (credenciales, catálogo, API)
// imprime un único ::error:: sin detalle, para que nada de la API ni de la
// credencial acabe en el log, y sale con 1.
//
// Solo consulta el origen de App Store Connect (appstore.APIPorDefecto; APPSTORE_API
// no puede apuntar a otro), solo con GET de las rutas de App IDs y perfiles, y no
// sigue redirecciones con la credencial puesta. Se ejecuta desde el checkout.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/perfiles"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

const (
	// origen es el único que se consulta, el de tools/internal/appstore.
	origen = appstore.APIPorDefecto
	fallo  = "::error::No se pudieron validar los 93 CMS existentes de Apple."
	// apps y destinos que exige el catálogo: 15 apps, 31 App IDs por plataforma.
	apps     = 15
	destinos = 31
)

// rutas son las de App Store Connect que puede consultar: App IDs, sus
// capacidades y perfiles, y cada perfil con sus certificados.
var rutas = regexp.MustCompile(`^/v1/(?:bundleIds(?:/[A-Za-z0-9-]+/(?:bundleIdCapabilities|profiles))?|profiles/[A-Za-z0-9-]+(?:/certificates)?)$`)

type programa struct {
	salida  io.Writer
	errores io.Writer
	entorno appstore.Entorno
	// cargar es el Programa de perfiles del checkout (perfiles.DesdeCheckout).
	cargar func() (*perfiles.Programa, error)
	// conectar es el cliente de la API, sin la guarda de solo lectura.
	conectar   func(entorno appstore.Entorno) (appstore.Ordenado, error)
	requisitos func(p *perfiles.Programa, app *catalogo.App, plataforma string, d perfiles.Destino) perfiles.Requisito
	preparar   func(p *perfiles.Programa, api perfiles.API, r perfiles.Requisito, plataforma, certificado string,
		salida *string, soloExistentes bool) pyjson.Objeto
}

func main() {
	p := &programa{
		salida: os.Stdout, errores: os.Stderr, entorno: os.LookupEnv, cargar: perfiles.DesdeCheckout,
		conectar: conectar, requisitos: (*perfiles.Programa).Requisitos, preparar: (*perfiles.Programa).Preparar,
	}
	os.Exit(p.principal())
}

// conectar abre App Store Connect en el origen fijado con un cliente HTTP que
// no sigue redirecciones: la respuesta 3xx es un error y la credencial no sale
// del origen.
func conectar(entorno appstore.Entorno) (appstore.Ordenado, error) {
	cred, err := appstore.CredencialesDelEntorno(entorno)
	if err != nil {
		return nil, err
	}
	c := appstore.Nuevo(cred)
	c.Base = origen
	c.HTTP.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return c, nil
}

// soloLectura rechaza, antes de autenticarse siquiera, toda petición que no
// sea un GET sin cuerpo de una ruta de perfiles en el origen fijado.
type soloLectura struct{ appstore.Ordenado }

func (s soloLectura) PedirOrdenado(metodo, ruta string, cuerpo any) (pyjson.Objeto, error) {
	if !permitida(metodo, ruta, cuerpo) {
		return nil, &capacidades.Excepcion{Tipo: capacidades.ErrValor, Mensaje: "se requiere una consulta GET de perfiles al origen Apple fijado"}
	}
	return s.Ordenado.PedirOrdenado(metodo, ruta, nil)
}

// permitida es la guarda de la clase SoloLectura de Python sobre
// urllib.parse.urlsplit: la ruta (relativa al origen o absoluta) tiene que ser
// del origen exacto (sin usuario ni puerto), sin fragmento y con una ruta de
// perfiles. A diferencia de urlsplit, que quita tabuladores y saltos de línea
// antes de mirar, una ruta con caracteres de control se rechaza.
func permitida(metodo, ruta string, cuerpo any) bool {
	if metodo != http.MethodGet || cuerpo != nil {
		return false
	}
	direccion := ruta
	if !strings.HasPrefix(ruta, "https://") {
		direccion = origen + ruta
	}
	if strings.ContainsFunc(direccion, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
		return false
	}
	resto := strings.TrimPrefix(direccion, "https://")
	nombre := resto
	if fin := strings.IndexAny(resto, "/?#"); fin >= 0 {
		nombre, resto = resto[:fin], resto[fin:]
	} else {
		resto = ""
	}
	resto, fragmento, _ := strings.Cut(resto, "#")
	camino, _, _ := strings.Cut(resto, "?")
	return nombre == strings.TrimPrefix(origen, "https://") && fragmento == "" && rutas.MatchString(camino)
}

// principal es el programa entero; devuelve el código de salida.
func (p *programa) principal() (codigo int) {
	defer func() {
		// Como el guion, que atrapaba toda excepción (también la salida del
		// firmante JWT): un único mensaje, sin el detalle.
		if recover() != nil {
			fmt.Fprintln(p.errores, fallo)
			codigo = 1
		}
	}()
	if base, hay := p.entorno("APPSTORE_API"); hay && base != origen {
		panic("no se admite otro origen Apple")
	}
	for _, v := range []string{appstore.VarEmisor, appstore.VarClave, appstore.VarPEM} {
		if valor, _ := p.entorno(v); valor == "" {
			panic("faltan credenciales de lectura Apple")
		}
	}
	base := capacidades.Debe(p.cargar())
	api := appstore.Ordenada{Ordenado: soloLectura{capacidades.Debe(p.conectar(p.entorno))}}
	return p.validarTodos(base, api)
}

// validarTodos consulta, plataforma a plataforma, el perfil existente de cada
// destino del catálogo e imprime si su CMS autoriza los derechos de la firma.
func (p *programa) validarTodos(base *perfiles.Programa, api perfiles.API) int {
	cat := capacidades.Debe(catalogo.Cargar(base.Raiz))
	if len(cat.Apps) != apps {
		panic("el catálogo debe conservar las quince apps")
	}
	validados, total := 0, 0
	for _, plataforma := range perfiles.Plataformas {
		var requisitos []perfiles.Requisito
		unicos := map[string]bool{}
		for _, app := range cat.Apps {
			for _, d := range perfiles.Destinos(app) {
				r := p.requisitos(base, app, plataforma, d)
				requisitos = append(requisitos, r)
				unicos[r.ID()] = true
			}
		}
		if len(requisitos) != destinos || len(unicos) != destinos {
			panic("se requieren 31 destinos únicos por plataforma")
		}
		for _, r := range requisitos {
			resultado := p.preparar(base, api, r, plataforma, "", nil, true)
			listo, _ := resultado.Valor("profile_ready")
			creado, _ := resultado.Valor("created")
			valido := listo == true && creado == false
			total++
			if valido {
				validados++
			}
			// Solo identificadores del catálogo y el resultado, nunca CMS, API ni certificados.
			fmt.Fprintln(p.salida, pyjson.Debe(pyjson.O("app_id", r.ID(), "platform", plataforma, "CMSValidated", valido), false))
		}
	}
	completo := total == 3*destinos && validados == total
	fmt.Fprintln(p.salida, pyjson.Debe(pyjson.O("kind", "existing_cms_validation", "expected", 3*destinos,
		"validated", validados, "complete", completo, "writesPerformed", 0, "keychainAccessed", false,
		"signingIdentityChecked", false, "signingReady", false), false))
	if completo {
		return 0
	}
	return 1
}
