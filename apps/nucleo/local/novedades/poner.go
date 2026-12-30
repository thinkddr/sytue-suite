// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package novedades

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/firma"
	"git.sytue.eu/sytue/one/apps/nucleo/sistema/escritorio"
)

// # Poner la versión nueva
//
// La release pública lleva los mismos instaladores que sirve el Hub, su SHA256SUMS y la firma
// de este (`release-desktop.yml`, «Espejar instaladores directos»). Se comprueba con la clave
// EMBEBIDA al compilar, como el actualizador de la suite conectada: quien sirve el fichero
// —GitHub, o quien se ponga en medio— no puede cambiarlo, ni colar una versión vieja, porque
// lo firmado dice de qué versión es. Sin firma buena no se instala nada.
//
// Y no interrumpe a nadie: la versión nueva se deja en su sitio (escritorio.Poner) y se usa la
// próxima vez que se abra la app. La pone la primera app que la ve, a ella y a las demás de la
// suite instaladas en el equipo.

const (
	sumasPublicas = "SHA256SUMS-escritorio"
	// maxSumas acota lo que se lee de las sumas y de su firma, y maxFallos, cuántas veces se
	// vuelve a bajar una versión que no se deja poner: son cientos de megas.
	maxSumas  = 1 << 20
	maxFallos = 3
	// turnoCaduca: una app que se cerró a mitad de ponerla no para a las demás para siempre.
	turnoCaduca = 2 * time.Hour
)

var (
	// ErrNoSePone es que esta instalación no se pone al día sola: ver [Novedades.SePone].
	ErrNoSePone = errors.New("novedades: esta instalación no se puede poner al día sola")
	// ErrAunNo es que la release aún no lleva las sumas firmadas: se crea antes de que acabe
	// de compilarse lo que se adjunta.
	ErrAunNo = errors.New("novedades: la versión aún no tiene sus instaladores firmados")
	// ErrOcupado es que otra app del equipo la está poniendo.
	ErrOcupado = errors.New("novedades: otra app la está poniendo")

	errSuma = errors.New("novedades: el instalador bajado no tiene la suma firmada")
)

// sistema es lo que depende del equipo.
type sistema struct {
	plataforma, arq string
	estaApp         func() (escritorio.Hermana, bool)
	hermanas        func() []escritorio.Hermana
	poner           func(ctx context.Context, ruta string, destinos []string) error
}

var elSistema = sistema{
	plataforma: escritorio.Plataforma(), arq: runtime.GOARCH,
	estaApp: escritorio.EstaApp, hermanas: escritorio.Hermanas, poner: escritorio.Poner,
}

// InstaladaDePrueba hace como si esta app fuera una instalada que se puede poner al día sola,
// con `clave` por clave de publicación y `poner` por instalador del sistema. Es SOLO para las
// pruebas de otros paquetes (TestPuntualDePruebaSoloEnPruebas).
func (n *Novedades) InstaladaDePrueba(clave []byte, esta escritorio.Hermana, poner func(ctx context.Context, ruta string, destinos []string) error) {
	n.clave = clave
	n.sistema = sistema{
		plataforma: "linux", arq: "amd64", poner: poner,
		estaApp:  func() (escritorio.Hermana, bool) { return esta, true },
		hermanas: func() []escritorio.Hermana { return nil },
	}
}

// SePone dice si esta app se puede poner al día sola: es de la suite, está en una carpeta de
// la persona y trae la clave con que se comprueba.
func (n *Novedades) SePone() bool {
	_, ok := n.sistema.estaApp()
	return ok && len(n.clave) > 0 && n.fichero("hub") != ""
}

// fichero es el instalador del bundle que lleva `app`, con el nombre que pone
// `empaquetar.sh publicables`; vacío si no se publica para este equipo.
func (n *Novedades) fichero(app string) string {
	bundle := "sytue-one"
	if app == "drive" {
		bundle = "sytue-drive"
	}
	switch {
	case n.sistema.plataforma == "macos":
		return bundle + "-macos-universal.dmg"
	case n.sistema.plataforma == "windows" && n.sistema.arq == "amd64":
		return bundle + "-windows-amd64-installer.exe"
	case n.sistema.plataforma == "linux" && (n.sistema.arq == "amd64" || n.sistema.arq == "arm64"):
		return bundle + "-linux-" + n.sistema.arq + ".tar.xz"
	}
	return ""
}

// PorReabrir es la versión que ya está puesta, si esta app se abrió antes de ponerla y sigue
// con la suya; vacía si no.
func (n *Novedades) PorReabrir(actual string, abierta time.Time) string {
	if e := n.leer(); abierta.Before(e.PuestaCuando) && escritorio.MasNueva(actual, e.Puesta) {
		return e.Puesta
	}
	return ""
}

// SeDejaPoner dice si merece la pena volver a intentar esa versión.
func (n *Novedades) SeDejaPoner(version string) bool {
	e := n.leer()
	return e.Fallida != version || e.Fallos < maxFallos
}

// Poner baja la versión, la comprueba y la deja puesta: esta app y las de la suite instaladas
// en el equipo que sean anteriores (de las que no se sabe, se supone `actual`). Las de otro
// bundle que fallen no paran a esta.
func (n *Novedades) Poner(ctx context.Context, cliente *http.Client, version, actual string) error {
	esta, ok := n.sistema.estaApp()
	if !ok || !n.SePone() {
		return ErrNoSePone
	}
	soltar, err := n.turno()
	if err != nil {
		return err
	}
	defer soltar()
	err = n.ponerCon(ctx, cliente, version, actual, esta)
	if errors.Is(err, ErrAunNo) || ctx.Err() != nil {
		return err // no es que no se deje: se intenta otro día
	}
	apuntar := n.cambiar(func(e *estado) {
		if err == nil {
			e.Puesta, e.PuestaCuando, e.Fallida, e.Fallos = version, time.Now(), "", 0
			return
		}
		if e.Fallida != version {
			e.Fallida, e.Fallos = version, 0
		}
		e.Fallos++
	})
	return errors.Join(err, apuntar)
}

func (n *Novedades) ponerCon(ctx context.Context, cliente *http.Client, version, actual string, esta escritorio.Hermana) error {
	// El plazo lo pone `ctx`, no el cliente: los treinta segundos del permiso puntual no dan
	// para un instalador.
	c := *cliente
	c.Timeout = 0
	desde := n.publicadas + "download/v" + version + "/"
	sumas, err := leer(ctx, &c, desde+sumasPublicas)
	if err != nil {
		return err
	}
	sig, err := leer(ctx, &c, desde+sumasPublicas+".sig")
	if err != nil {
		return err
	}
	lista, err := firma.VerificarSumas(n.clave, sumas, string(sig), version)
	if err != nil {
		return err
	}

	propio := n.fichero(esta.App)
	otros := map[string][]string{}
	destinos := []string{}
	for _, h := range n.sistema.hermanas() {
		if !escritorio.MasNueva(cmp.Or(h.Version, actual), version) {
			continue
		}
		if f := n.fichero(h.App); f == propio {
			destinos = append(destinos, h.Destino)
		} else {
			otros[f] = append(otros[f], h.Destino)
		}
	}
	for f, ds := range otros {
		if err := n.bajarYPoner(ctx, &c, desde, f, lista[f], ds); err != nil {
			slog.Warn("novedades: no se ha podido poner otro bundle", "fichero", f, "error", err)
		}
	}
	return n.bajarYPoner(ctx, &c, desde, propio, lista[propio], append(destinos, esta.Destino))
}

func (n *Novedades) bajarYPoner(ctx context.Context, c *http.Client, desde, fichero, suma string, destinos []string) error {
	if suma == "" {
		return fmt.Errorf("novedades: %s no está en las sumas firmadas", fichero)
	}
	ruta, err := n.bajar(ctx, c, desde+fichero, fichero, suma)
	if err != nil {
		return err
	}
	return errors.Join(n.sistema.poner(ctx, ruta, destinos), os.Remove(ruta))
}

// bajar deja el fichero en la caché con su nombre, y solo si su SHA-256 es la firmada; si no,
// no deja nada.
func (n *Novedades) bajar(ctx context.Context, c *http.Client, direccion, nombre, suma string) (string, error) {
	res, err := pedir(ctx, c, direccion)
	if err != nil {
		return "", err
	}
	defer func() { _ = res.Body.Close() }()
	f, err := os.CreateTemp(n.carpeta(), "*.parte")
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), res.Body)
	err = errors.Join(err, f.Close())
	if err == nil && !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), suma) {
		err = errSuma
	}
	final := filepath.Join(n.carpeta(), nombre)
	if err == nil {
		// Con su nombre: Windows solo ejecuta el instalador si acaba en .exe.
		err = os.Rename(f.Name(), final)
	}
	if err != nil {
		return "", errors.Join(err, os.Remove(f.Name()))
	}
	return final, nil
}

func leer(ctx context.Context, c *http.Client, direccion string) ([]byte, error) {
	res, err := pedir(ctx, c, direccion)
	if err != nil {
		return nil, err
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxSumas+1))
	if err == nil && len(b) > maxSumas {
		err = fmt.Errorf("novedades: %s ocupa demasiado", direccion)
	}
	return b, err
}

func pedir(ctx context.Context, c *http.Client, direccion string) (*http.Response, error) {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, http.NoBody)
	if err != nil {
		return nil, err
	}
	r.Header.Set("User-Agent", "Sytue")
	res, err := c.Do(r)
	if err != nil {
		return nil, err
	}
	switch res.StatusCode {
	case http.StatusOK:
		return res, nil
	case http.StatusNotFound:
		err = ErrAunNo
	default:
		err = fmt.Errorf("novedades: %s responde %s", direccion, res.Status)
	}
	_ = res.Body.Close()
	return nil, err
}

func (n *Novedades) carpeta() string { return filepath.Join(n.cache, "actualizaciones") }

// turno toma la vez entre las apps del equipo: dos bajando y poniendo lo mismo a la vez se
// pisarían. Quien lo tiene lo suelta al acabar.
func (n *Novedades) turno() (soltar func(), err error) {
	if err := os.MkdirAll(n.carpeta(), 0o700); err != nil {
		return nil, err
	}
	ruta := filepath.Join(n.carpeta(), "en-curso")
	if info, err := os.Stat(ruta); err == nil && time.Since(info.ModTime()) > turnoCaduca {
		_ = os.Remove(ruta)
	}
	f, err := os.OpenFile(ruta, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil, ErrOcupado
	}
	if err != nil {
		return nil, err
	}
	_ = f.Close()
	// Lo que dejara a medias quien tuvo el turno antes.
	restos, _ := filepath.Glob(filepath.Join(n.carpeta(), "*.parte"))
	for _, r := range restos {
		_ = os.Remove(r)
	}
	return func() { _ = os.Remove(ruta) }, nil
}
