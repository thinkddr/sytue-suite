// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package perfiles es lo que era apps/fyne/scripts/apple-perfiles.py: los
// requisitos del perfil de cada App ID de la suite (los derechos del
// empaquetador y del generador), la identidad de firma del llavero efímero, la
// consulta o preparación de perfiles de aprovisionamiento en App Store Connect
// y la comprobación del recibo del preparador.
//
// Lo usan tools/apple-perfiles (la CLI del guion) y tools/apple-cms-existing-validate
// (la validación de solo lectura de los CMS ya emitidos). Los errores son los de
// Python: excepciones de capacidades (RuntimeError, ValueError…), ErrorProceso
// (CalledProcessError), los de sistema (OSError) y SalirCon (sys.exit).
package perfiles

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/appstore"
	"git.sytue.eu/sytue/one/tools/internal/capacidades"
	"git.sytue.eu/sytue/one/tools/internal/catalogo"
	"git.sytue.eu/sytue/one/tools/internal/perfilcms"
	"git.sytue.eu/sytue/one/tools/internal/pyjson"
)

// Plataformas son las de los perfiles, en el orden del guion (TIPOS).
var Plataformas = []string{"ios", "macappstore", "developerid"}

// tipos es el tipo de perfil de cada plataforma.
var tipos = map[string]string{"ios": "IOS_APP_STORE", "macappstore": "MAC_APP_STORE", "developerid": "MAC_APP_DIRECT"}

// certificados son los tipos de certificado que firman cada plataforma.
var certificados = map[string][]string{
	"ios": {"DISTRIBUTION"}, "macappstore": {"DISTRIBUTION"},
	"developerid": {"DEVELOPER_ID_APPLICATION", "DEVELOPER_ID_APPLICATION_G2"},
}

// API es lo que se usa de App Store Connect: las colecciones, las escrituras y
// una petición suelta, con los objetos en el orden de Apple.
type API interface {
	capacidades.API
	Pedir(metodo, ruta string, cuerpo any) (pyjson.Objeto, error)
}

// Programa es el guion con sus fronteras: el checkout, el sistema (entorno,
// órdenes, reloj) y el validador de perfiles, que las pruebas sustituyen.
type Programa struct {
	Raiz    string
	Entorno appstore.Entorno
	// Ejecutar corre una orden con variables de más y devuelve su salida (Ordenar).
	Ejecutar func(argv, entorno []string) (string, error)
	// Verificar es `apple-perfil verificar …`: su código y su stderr.
	Verificar func(argumentos []string, errores io.Writer) int
	Ahora     func() time.Time
}

// DesdeCheckout es el Programa del checkout que contiene el directorio actual,
// con el entorno, las órdenes y el reloj reales y el validador de
// tools/internal/perfilcms en proceso.
func DesdeCheckout() (*Programa, error) {
	raiz, err := catalogo.BuscarRaiz(".")
	if err != nil {
		return nil, err
	}
	if resuelta, err := filepath.EvalSymlinks(raiz); err == nil {
		raiz = resuelta // como el Path(__file__).resolve() del guion
	}
	// El validador de perfiles busca apps/fyne aquí; que sea el de esta raíz.
	if os.Getenv("SYTUE_APPLE_FYNE") == "" {
		_ = os.Setenv("SYTUE_APPLE_FYNE", catalogo.Fyne(raiz))
	}
	return &Programa{
		Raiz: raiz, Entorno: os.LookupEnv, Ejecutar: Ordenar, Ahora: time.Now,
		Verificar: func(argumentos []string, errores io.Writer) int {
			return perfilcms.Principal(argumentos, io.Discard, errores, perfilcms.DesdeArchivo)
		},
	}, nil
}

// capturar es el capturar del guion: los perfiles se piden para la firma CON
// widgets, que es la que van a autorizar, y se preparan antes de encender
// SYTUE_WIDGETS_APPLE en Sytue.xcconfig.
func (p *Programa) capturar(argv []string) (string, error) {
	return p.Ejecutar(argv, []string{"SYTUE_WIDGETS_APPLE=1"})
}

// ID es el App ID del requisito.
func (r Requisito) ID() string { return r.id }

// Requisitos son los derechos que el perfil del destino d de app debe autorizar.
func (p *Programa) Requisitos(app *catalogo.App, plataforma string, d Destino) Requisito {
	return p.requisitos(app, plataforma, d.widget, d.archivos)
}

// Atrapable dice si err es de los que el guion atrapaba (RuntimeError,
// ValueError, OSError, CalledProcessError): los suyos, los del sistema y los de
// la API (HTTP y red como RuntimeError; respuesta ilegible y clave, ValueError).
func Atrapable(err error) bool {
	var proceso *ErrorProceso
	var texto *errorTexto
	var errHTTP *appstore.ErrorHTTP
	var red *appstore.ErrorRed
	var ilegible *appstore.ErrorJSON
	var clave *appstore.ErrClave
	return capacidades.EsExcepcion(err, capacidades.ErrRuntime, capacidades.ErrValor) ||
		errors.As(err, &proceso) || errors.As(err, &texto) || esErrorSistema(err) ||
		errors.As(err, &errHTTP) || errors.As(err, &red) || errors.As(err, &ilegible) || errors.As(err, &clave)
}
