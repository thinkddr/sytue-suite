// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package widgets

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/ajustes"
)

// # El lienzo: el widget diseñado con Fyne (ADR 0096)
//
// Un widget nativo lo pinta el sistema en otro proceso, que no puede correr Fyne: en iOS y
// macOS, una extensión de SwiftUI con unos 30 MB; en Android, RemoteViews en el lanzador.
// Lo que sí pueden enseñar es una IMAGEN y unas ZONAS pulsables encima. Así que la app
// diseña su widget con objetos de Fyne, lo pinta en su proceso para cada superficie
// (familia y tamaño reales, los que le dice el lector) y cada tema, y deja en
// `widgets/lienzos/<snapshot>/` las imágenes y un manifiesto.
//
// El lienzo es una CAPA sobre el snapshot, no otro canal: vale solo si es de ese mismo
// snapshot (época y `updated_at`), mientras no pase `valid_until` (a los 15 min, cuando el
// lector tiene que decir «Actualizado hace X», o a medianoche) y si el SHA-256 de la imagen
// es el del manifiesto. Si algo falla, el lector pinta como siempre, en nativo. No lleva
// nada que no esté ya en el snapshot.

const (
	carpetaLienzos = "lienzos"
	// Los ficheros de la carpeta de un lienzo; las imágenes son `<familia>.<tema>.png`.
	ficheroManifiesto  = "manifiesto.json"
	ficheroSuperficies = "superficies.json"
	// VersionLienzo es el formato del manifiesto y de las superficies.
	VersionLienzo = 1
	// MaxSuperficies son las que un lector puede pedir.
	MaxSuperficies = 8
	// MaxZonas son las zonas de una imagen.
	MaxZonas = 24
	// MaxBytesImagen es lo que puede pesar una imagen.
	MaxBytesImagen      = 2 << 20
	maxBytesManifiesto  = 32 << 10
	maxBytesSuperficies = 4 << 10
	maxLadoSuperficie   = 1200
	// plazoLienzo es lo que espera la ronda a que se pinte: hasta entonces no se avisa al
	// sistema, para que recargue el widget una sola vez.
	plazoLienzo = 3 * time.Second
)

// Tipos de zona.
const (
	ZonaAbrir  = "open"   // abre la app
	ZonaFila   = "item"   // abre un elemento del snapshot: su Route
	ZonaRuta   = "route"  // una acción rápida del widget (Rutas)
	ZonaAccion = "action" // pide una acción sobre un elemento (Ref y Accion)
)

var (
	// Rutas son las acciones rápidas que puede nombrar una zona: las declaradas de los
	// widgets, que el lector convierte en el enlace de su esquema; nunca una URL.
	Rutas          = []string{"compose", "create", "upload"}
	familiaPattern = regexp.MustCompile(`^[a-z][A-Za-z0-9]{0,23}$`)
	// ErrSinLienzo: no hay lienzo que pintar (ningún lector ha pedido superficies).
	ErrSinLienzo = errors.New("widgets: no canvas")
)

// Superficie es dónde se enseña el widget: la familia (`small`, `medium`… en Apple;
// `android` y su número en Android) y su tamaño en puntos o dp, con la densidad de la
// pantalla.
type Superficie struct {
	Familia string  `json:"family"`
	Ancho   float32 `json:"width"`
	Alto    float32 `json:"height"`
	Escala  float32 `json:"scale"`
}

func (s Superficie) valida() bool {
	return familiaPattern.MatchString(s.Familia) && s.Ancho >= 20 && s.Alto >= 20 &&
		s.Ancho <= maxLadoSuperficie && s.Alto <= maxLadoSuperficie && s.Escala >= 1 && s.Escala <= 4
}

// Zona es un área pulsable sobre la imagen, en puntos de la superficie.
type Zona struct {
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	Ancho float32 `json:"w"`
	Alto  float32 `json:"h"`
	Tipo  string  `json:"kind"`
	// Ruta es la Route del elemento (ZonaFila) o una de Rutas (ZonaRuta).
	Ruta     string `json:"route,omitempty"`
	Ref      string `json:"ref,omitempty"`
	Accion   string `json:"action,omitempty"`
	Etiqueta string `json:"label,omitempty"` // para VoiceOver y TalkBack
}

// Pintura es una imagen pintada para una superficie y un tema.
type Pintura struct {
	Superficie
	Oscuro bool
	PNG    []byte
	Zonas  []Zona
}

// Pintor dibuja el snapshot ya publicado en cada superficie y tema. Lo da la app (con
// Fyne: apps/fyne/lienzo); este paquete no depende de la interfaz.
type Pintor func(ctx context.Context, s Snapshot, superficies []Superficie) ([]Pintura, error)

type manifiesto struct {
	Version    int      `json:"version"`
	Product    string   `json:"product"`
	Generation string   `json:"generation"`
	UpdatedAt  int64    `json:"updated_at"`
	ValidUntil int64    `json:"valid_until"`
	Renders    []render `json:"renders"`
}

type render struct {
	Superficie
	Variant string `json:"variant"` // light | dark
	SHA256  string `json:"sha256"`
	Zonas   []Zona `json:"zones"`
}

func (r render) fichero() string { return r.Familia + "." + r.Variant + ".png" }

// superficiesPedidas es lo que escribe el lector con lo que de verdad mide cada widget
// puesto.
type superficiesPedidas struct {
	Version  int          `json:"version"`
	Surfaces []Superficie `json:"surfaces"`
}

func carpetaLienzo(bundle, seccion string) (string, error) {
	ruta, err := rutaEn(carpetaLienzos, bundle, seccion)
	if err != nil {
		return "", err
	}
	ruta = strings.TrimSuffix(ruta, ".json")
	return ruta, os.MkdirAll(ruta, 0o700)
}

// superficiesDe son las que ha pedido el lector, una por familia: sin ellas no hay ningún
// widget puesto y no se pinta nada.
func superficiesDe(dir string) []Superficie {
	var p superficiesPedidas
	if leerJSON(filepath.Join(dir, ficheroSuperficies), maxBytesSuperficies, &p) != nil || p.Version != VersionLienzo {
		return nil
	}
	var out []Superficie
	for _, s := range p.Surfaces {
		if len(out) < MaxSuperficies && s.valida() &&
			!slices.ContainsFunc(out, func(o Superficie) bool { return o.Familia == s.Familia }) {
			out = append(out, s)
		}
	}
	return out
}

// PedirSuperficies es lo que hace un lector, y es SOLO para tests (de este paquete y de la
// suite): Swift y Java escriben el mismo fichero.
func PedirSuperficies(bundle, seccion string, s ...Superficie) error {
	dir, err := carpetaLienzo(bundle, seccion)
	if err != nil {
		return err
	}
	datos, err := json.Marshal(superficiesPedidas{Version: VersionLienzo, Surfaces: s})
	if err != nil {
		return err
	}
	return ajustes.EscribirEntero(filepath.Join(dir, ficheroSuperficies), datos)
}

// validoHasta es hasta cuándo una imagen de este snapshot dice la verdad: hasta que el
// lector tenga que poner «Actualizado hace X» (Fresco) o hasta la medianoche local, cuando
// «hoy» cambia. Un diseño para Calendar, cuyos eventos terminan, necesitaría su corte.
func validoHasta(s Snapshot, now time.Time) int64 {
	medianoche := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).Unix()
	return min(s.UpdatedAt+int64(Fresco/time.Second), s.ExpiresAt, medianoche)
}

// publicarLienzo pinta el snapshot visible de la vista y deja imágenes y manifiesto. Solo
// si la sesión capturada sigue siendo la actual y el snapshot es el que se pintó; si el
// lienzo ya es de ese snapshot y de esas superficies, no repinta. `nuevo` dice si hay que
// avisar al lector.
func publicarLienzo(ctx context.Context, v View, pintor Pintor) (nuevo bool, err error) {
	if !hayLector() {
		return false, ErrSinLector
	}
	dir, err := carpetaLienzo(v.bundle, v.seccion)
	if err != nil {
		return false, err
	}
	superficies := superficiesDe(dir)
	if len(superficies) == 0 {
		return false, ErrSinLienzo
	}
	s, err := ReadSeccion(v.bundle, v.seccion)
	if err != nil {
		return false, err
	}
	if s.Product != v.product || s.Generation != v.scope.generation {
		return false, ErrPrivate
	}
	if manifiestoDe(dir).es(s, superficies) {
		return false, nil
	}
	ctx, parar := context.WithTimeout(ctx, plazoLienzo)
	defer parar()
	pinturas, err := pintor(ctx, s, superficies)
	if err != nil {
		return false, err
	}
	if err := guardarLienzo(ctx, v, s, pinturas); err != nil {
		return false, err
	}
	return true, nil
}

// guardarLienzo comprueba las pinturas y las deja en el disco con su manifiesto.
func guardarLienzo(ctx context.Context, v View, s Snapshot, pinturas []Pintura) error {
	if len(pinturas) == 0 || len(pinturas) > 2*MaxSuperficies {
		return ErrSinLienzo
	}
	m := manifiesto{
		Version: VersionLienzo, Product: s.Product, Generation: s.Generation,
		UpdatedAt: s.UpdatedAt, ValidUntil: validoHasta(s, time.Now()),
	}
	for _, p := range pinturas {
		r, ok := renderDe(s, p)
		if !ok {
			return ErrInvalid
		}
		m.Renders = append(m.Renders, r)
	}
	datos, err := json.Marshal(m)
	if err != nil || len(datos) > maxBytesManifiesto {
		return ErrInvalid
	}
	release, err := ajustes.Cerrojo(ctx)
	if err != nil {
		return err
	}
	defer release()
	// Se vuelve a mirar bajo el cerrojo: si entretanto ha cambiado la sesión o el snapshot,
	// este lienzo ya no es de nadie.
	if actual, err := ReadSeccion(v.bundle, v.seccion); err != nil || actual.Generation != s.Generation || actual.UpdatedAt != s.UpdatedAt {
		return ErrPrivate
	}
	dir, err := carpetaLienzo(v.bundle, v.seccion) // otra vez: un Clear se la pudo llevar
	if err != nil {
		return err
	}
	// Primero las imágenes y después el manifiesto que las nombra: un lector que lea a
	// medias ve el anterior, cuyas huellas ya no casan, y pinta en nativo.
	nombres := []string{ficheroManifiesto, ficheroSuperficies}
	for i, p := range pinturas {
		nombre := m.Renders[i].fichero()
		if err := ajustes.EscribirEntero(filepath.Join(dir, nombre), p.PNG); err != nil {
			return err
		}
		nombres = append(nombres, nombre)
	}
	if err := ajustes.EscribirEntero(filepath.Join(dir, ficheroManifiesto), datos); err != nil {
		return err
	}
	// Las imágenes de superficies que ya no se piden.
	entradas, _ := os.ReadDir(dir)
	for _, e := range entradas {
		if strings.HasSuffix(e.Name(), ".png") && !slices.Contains(nombres, e.Name()) {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
	return nil
}

// renderDe comprueba una pintura y la describe para el manifiesto.
func renderDe(s Snapshot, p Pintura) (render, bool) {
	if !p.valida() || len(p.PNG) > MaxBytesImagen || len(p.Zonas) > MaxZonas {
		return render{}, false
	}
	// Con un punto de margen: Fyne redondea hacia arriba (una densidad de 2,625 en Android).
	cfg, err := png.DecodeConfig(bytes.NewReader(p.PNG))
	if err != nil || math.Abs(float64(cfg.Width)-float64(p.Ancho*p.Escala)) > 1 ||
		math.Abs(float64(cfg.Height)-float64(p.Alto*p.Escala)) > 1 {
		return render{}, false
	}
	for _, z := range p.Zonas {
		if !zonaValida(z, p.Superficie, s.Items) {
			return render{}, false
		}
	}
	variante := "light"
	if p.Oscuro {
		variante = "dark"
	}
	suma := sha256.Sum256(p.PNG)
	return render{Superficie: p.Superficie, Variant: variante, SHA256: hex.EncodeToString(suma[:]), Zonas: p.Zonas}, true
}

// zonaValida: dentro de la superficie, de un tipo conocido y pidiendo solo lo que el
// snapshot ofrece: la ruta de una de sus filas o la acción de uno de sus elementos.
func zonaValida(z Zona, s Superficie, items []Item) bool {
	dentro := z.X >= 0 && z.Y >= 0 && z.Ancho > 0 && z.Alto > 0 && z.X+z.Ancho <= s.Ancho+0.5 && z.Y+z.Alto <= s.Alto+0.5
	// Cada tipo lleva sus campos y ninguno de los otros.
	soloRuta := z.Ref == "" && z.Accion == ""
	if !dentro || !validTextField(z.Etiqueta, MaxTitleBytes) || (z.Tipo != ZonaAccion) != soloRuta {
		return false
	}
	switch z.Tipo {
	case ZonaAbrir:
		return z.Ruta == ""
	case ZonaRuta:
		return slices.Contains(Rutas, z.Ruta)
	case ZonaFila:
		return z.Ruta != "" &&
			slices.ContainsFunc(items, func(it Item) bool { return it.Route == z.Ruta })
	case ZonaAccion:
		return z.Ruta == "" && z.Ref != "" &&
			slices.ContainsFunc(items, func(it Item) bool { return it.Ref == z.Ref && it.Action == z.Accion })
	}
	return false
}

func manifiestoDe(dir string) manifiesto {
	var m manifiesto
	if leerJSON(filepath.Join(dir, ficheroManifiesto), maxBytesManifiesto, &m) != nil || m.Version != VersionLienzo {
		return manifiesto{}
	}
	return m
}

// es: el lienzo publicado es el de este snapshot en estas superficies.
func (m manifiesto) es(s Snapshot, superficies []Superficie) bool {
	return m.Generation == s.Generation && m.UpdatedAt == s.UpdatedAt &&
		!slices.ContainsFunc(superficies, func(p Superficie) bool {
			return !slices.ContainsFunc(m.Renders, func(r render) bool { return r.Superficie == p })
		})
}

// leerJSON lee un fichero pequeño sin campos desconocidos.
func leerJSON(ruta string, limite int64, destino any) error {
	f, err := os.Open(ruta)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	d := json.NewDecoder(io.LimitReader(f, limite))
	d.DisallowUnknownFields()
	return d.Decode(destino)
}
