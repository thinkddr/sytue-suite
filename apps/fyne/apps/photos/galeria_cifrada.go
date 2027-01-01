// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/galeriacifrada"
)

// # La galería cifrada en nativo (ADR 0086)
//
// Las fotos que viven cifradas en «Fotos» del Drive de la bóveda, con el MISMO índice
// cifrado que la web (`nucleo/photos/galeriacifrada`): fecha de captura, medidas,
// favorita, álbumes y miniatura, escritos y leídos solo en el dispositivo. Como en la
// web:
//
//   - Entran en la línea de tiempo por fecha, con un candado
//     ([galeriacifrada.MezclarLinea]: una cifrada solo aparece cuando la línea del
//     servidor ya ha llegado a su fecha), en favoritas (las marcadas) y en la búsqueda
//     (en el dispositivo, por nombre y por mes, delante de los resultados del servidor).
//   - Se abren en el visor a pantalla completa, como las del servidor (visor_fuente.go):
//     descifradas en memoria, pasando a la anterior y la siguiente de la línea mezclada,
//     con su favorita, sus álbumes cifrados, «Descargar» (solo a donde elige la
//     persona) y «Editar» (editor_cifrado.go), que guarda una versión nueva cifrada.
//   - En «Álbumes», una sección aparte con los álbumes cifrados: crear, abrir, y desde
//     la foto, meterla o sacarla.
//   - Se marcan como las demás: favorita, álbum cifrado, descarga y papelera, que es la
//     del Drive cifrado y no la de Fotos (seleccion.go, app_lote.go).
//   - Lo que necesita al servidor (Sytue AI, parecidas, cerca, recuerdos, girar varias,
//     compartir) no las incluye, y se dice (`gallery.encrypted.note`).
//
// Al servidor no llega nada: ni la foto, ni su miniatura, ni su nombre ni su fecha. En
// la línea de tiempo una cifrada es un api.Photo con el id del fichero de Drive
// precedido de [prefijoCifrada], que ninguna llamada al servidor recibe: las miniaturas
// de esos ids las descifra [miniaturasCifradas], no la red.
//
// El Drive de la bóveda se abre solo al entrar en la galería (Fotos o Álbumes) si la
// clave de desbloqueo de Sytue ID está en el dispositivo ([App.ClaveEnDispositivo]): se
// le pide a su puerta una vez, la sección dice «Descifrando…» mientras abre y, abierto,
// se lee ([App.abrirDriveCifrado]). Sin la clave no se pide solo: la puerta iría a Sytue
// ID a por ella y abriría el navegador sin que nadie lo hubiera pedido; la sección ofrece
// «Mostrar», que es lo que lo pide. Si no abre en [esperaDriveCifrado] o falla, la sección
// dice por qué y ofrece «Reintentar»; y si abre después (la persona lo desbloquea arriba,
// en el panel de la puerta), se lee igual ([App.DriveCifradoAbierto]).

// prefijoCifrada marca en la línea de tiempo las fotos de la galería cifrada. Los ids
// de Drive no llevan «:» (galeriacifrada solo admite letras, cifras, «-» y «_»), así
// que no se confunden con los del servidor.
const prefijoCifrada = "cifrada:"

// reconstruirPorVez es cuántas entradas que faltan se rehacen por apertura (cada una
// descifra el original).
const reconstruirPorVez = 10

// EsCifrada dice si un id de la línea de tiempo es de una foto de la galería cifrada.
func EsCifrada(id string) bool { return strings.HasPrefix(id, prefijoCifrada) }

func idDeLinea(fichero string) string { return prefijoCifrada + fichero }

// FotoDeLinea es una foto cifrada tal y como va en la línea de tiempo.
func FotoDeLinea(f galeriacifrada.Foto) api.Photo {
	return api.Photo{
		ID: idDeLinea(f.Fichero.ID), Name: nombreCifrada(f), ContentType: f.Fichero.ContentType,
		SizeBytes: f.Fichero.SizeBytes, Width: f.Entrada.Ancho, Height: f.Entrada.Alto,
		TakenAt: f.Entrada.Tomada, TakenFromEXIF: f.Entrada.Exif, Favorite: f.Entrada.Favorita,
	}
}

func nombreCifrada(f galeriacifrada.Foto) string {
	if f.Entrada.Nombre != "" {
		return f.Entrada.Nombre
	}
	return f.Fichero.Name
}

// estadoCifradas es lo que la galería sabe de la galería cifrada.
type estadoCifradas struct {
	marcas
	pedida bool
	// enBoveda: el Drive de la persona está en la bóveda; sin ello no hay sección.
	enBoveda bool
	// cerrada: el Drive de la bóveda sigue sin abrir en este dispositivo (sin pedirlo,
	// o pedido y sin abrir a tiempo); al abrirse se lee ([App.DriveCifradoAbierto]).
	cerrada bool
	// cargando: abriendo el Drive de la bóveda o leyendo su índice.
	cargando bool
	fallo    string
	// enFusion: `fallo` es que la organización se está fusionando. No es de las fotos, así
	// que se dice sin rojo.
	enFusion bool
	galeria  *galeriacifrada.Galeria
	drive    *api.Drive
	indice   galeriacifrada.Indice
	// album es el álbum cifrado abierto en «Álbumes»; "", ninguno.
	album string
}

// miniaturasCifradas descifra, a petición de la Fototeca, la miniatura de una foto
// cifrada y, para el visor, su foto grande. Vive aparte del estado de la app porque la
// Fototeca pide desde sus propias goroutines; el estado se cambia en el hilo de la
// interfaz con [miniaturasCifradas.poner].
type miniaturasCifradas struct {
	mu      sync.Mutex
	galeria *galeriacifrada.Galeria
	fotos   map[string]galeriacifrada.Foto
}

func (m *miniaturasCifradas) poner(g *galeriacifrada.Galeria, indice galeriacifrada.Indice) {
	if m == nil {
		return
	}
	fotos := make(map[string]galeriacifrada.Foto, len(indice.Fotos))
	for _, f := range indice.Fotos {
		fotos[f.Fichero.ID] = f
	}
	m.mu.Lock()
	m.galeria, m.fotos = g, fotos
	m.mu.Unlock()
}

// de es la galería y la foto del id de la línea `id`.
func (m *miniaturasCifradas) de(id string) (*galeriacifrada.Galeria, galeriacifrada.Foto, bool) {
	if m == nil {
		return nil, galeriacifrada.Foto{}, false
	}
	fichero, _ := strings.CutPrefix(id, prefijoCifrada)
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.fotos[fichero]
	return m.galeria, f, ok && m.galeria != nil
}

// leer es la miniatura descifrada del id de la línea `id`.
func (m *miniaturasCifradas) leer(ctx context.Context, id string) ([]byte, error) {
	g, f, ok := m.de(id)
	if !ok || f.Entrada.Miniatura == "" {
		return nil, galeriacifrada.ErrSinFoto
	}
	return g.LeerMiniatura(ctx, f.Entrada)
}

// grande es la foto grande del visor de una cifrada: el original descifrado en memoria,
// orientado y reducido a [galeriacifrada.LadoVista], como la variante «grande» del
// servidor. Si el original no se puede (demasiado grande, un formato que aquí no se
// decodifica), la miniatura.
func (m *miniaturasCifradas) grande(ctx context.Context, id string) ([]byte, error) {
	g, f, ok := m.de(id)
	if !ok {
		return nil, galeriacifrada.ErrSinFoto
	}
	if datos, err := g.Vista(ctx, f.Fichero, galeriacifrada.LadoVista); err == nil {
		return datos, nil
	} else if ctx.Err() != nil {
		return nil, err
	}
	return m.leer(ctx, id)
}

// desviarCifradas hace que las Fototecas de la galería pidan las miniaturas de las fotos
// cifradas a [miniaturasCifradas] y nunca al servidor. Se llama al arrancar, antes de
// la primera descarga y después de que el binario ponga `Pedir`.
func (a *App) desviarCifradas() {
	if a.GaleriaCifrada == nil || a.cifDesviadas {
		return
	}
	a.cifDesviadas = true
	desviar := func(t *Fototeca, cifrada func(context.Context, string) ([]byte, error)) {
		if t == nil {
			return
		}
		red := t.Pedir
		t.Pedir = func(ctx context.Context, id, variante string) ([]byte, error) {
			if EsCifrada(id) {
				return cifrada(ctx, id)
			}
			if red == nil {
				return nil, errors.New("photos: sin red")
			}
			return red(ctx, id, variante)
		}
	}
	desviar(a.v.Teca, a.minisCif.leer)
	// La del visor enseña la foto grande, descifrada en el dispositivo; si es la misma
	// Fototeca que la de la galería, la miniatura.
	if a.v.TecaGrande != a.v.Teca {
		desviar(a.v.TecaGrande, a.minisCif.grande)
	}
}

// esperaDriveCifrado es lo que se espera, con la app abierta, a que la puerta de la
// bóveda abra el Drive cifrado que se le acaba de pedir: abrirlo con la clave del
// dispositivo lleva unos segundos, y si hace falta la persona (volver a entrar en Sytue
// ID), puede que algo más. Lo mismo que la copia en fondo (esperaBovedaFondo). Las
// pruebas lo acortan.
var esperaDriveCifrado = time.Minute

// aperturaCifrada avisa a quien espera a que se abra el Drive de la bóveda: su canal se
// cierra en [App.DriveCifradoAbierto] y se cambia por otro. Es de la App y se usa desde
// las goroutines que esperan y desde el hilo de la interfaz, de ahí el cerrojo.
type aperturaCifrada struct {
	mu sync.Mutex
	ch chan struct{}
}

// senal es el canal que se cerrará cuando abra. Se coge ANTES de pedir abrirlo: si abre
// entre la petición y la espera, la espera lo ve igual.
func (s *aperturaCifrada) senal() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ch == nil {
		s.ch = make(chan struct{})
	}
	return s.ch
}

// abierto despierta a quien espera.
func (s *aperturaCifrada) abierto() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ch != nil {
		close(s.ch)
		s.ch = nil
	}
}

// abrirDriveCifrado pide el Drive de la bóveda con `pedir` (que pide abrirlo si aún no lo
// está: [App.DriveDeSubida], o [App.GaleriaCifrada] con `abrir`) y, si se está abriendo
// ([ErrDriveCifradoCerrado]), avisa con `alEsperar` (si no es nil), espera a que abra
// hasta [esperaDriveCifrado] y lo pide otra vez: abierto, `pedir` lo devuelve sin tocar
// la puerta. Si no abre a tiempo, [ErrDriveCifradoCerrado], como si no se hubiera
// esperado. Corre FUERA del hilo de la interfaz, y `alEsperar` también.
//
// La espera es por [App.DriveCifradoAbierto] y no mirando cada poco, como la copia en
// fondo ([App.driveCifradoEnFondo]): mirar sin pedir es una consulta al servidor cada
// vez, y volver a pedirlo a medio abrir reinicia la puerta de la bóveda. Así se pide UNA
// vez por llamada, nunca en bucle.
func (a *App) abrirDriveCifrado(ctx context.Context, pedir func(context.Context) (*api.Drive, error), alEsperar func()) (*api.Drive, error) {
	abierto := a.aperturaCif.senal()
	drive, err := pedir(ctx)
	if !errors.Is(err, ErrDriveCifradoCerrado) {
		return drive, err
	}
	if alEsperar != nil {
		alEsperar()
	}
	plazo := time.NewTimer(esperaDriveCifrado)
	defer plazo.Stop()
	select {
	case <-abierto:
		return pedir(ctx)
	case <-plazo.C:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// claveEnDispositivo: la puerta de la bóveda puede abrir sola el Drive cifrado, con la
// clave de desbloqueo de este dispositivo.
func (a *App) claveEnDispositivo() bool {
	return a.ClaveEnDispositivo != nil && a.ClaveEnDispositivo()
}

// entrarEnCifradas es la galería cifrada al entrar en Fotos o en Álbumes: la primera vez
// en la sesión se lee y, si el Drive está en la bóveda y la clave en el dispositivo, se
// pide abrirlo sin que la persona pulse nada. Una vez: después se queda con lo leído, y
// lo que cambie lo traen [App.DriveCifradoAbierto], las subidas y «Reintentar». Con el
// Drive en el servidor (`legacy`) no hay nada que abrir ni sección.
func (a *App) entrarEnCifradas() {
	if !a.cif.pedida {
		a.cargarCifradas(a.claveEnDispositivo())
	}
}

// cargarCifradas lee la galería cifrada. Con `abrir`, pide abrir el Drive de la bóveda si
// aún no lo está y espera a que abra ([App.abrirDriveCifrado]); mientras, la sección dice
// «Descifrando…». Sin `abrir`, si está cerrado se queda cerrado.
func (a *App) cargarCifradas(abrir bool) {
	if a.GaleriaCifrada == nil || a.cif.cargando {
		return
	}
	album, antes := a.cif.album, sumasCifradas(a.cif.indice)
	a.cif.pedida, a.cif.cargando, a.cif.fallo = true, true, ""
	gen := a.gen
	a.enSesion(func(vida context.Context) {
		c, fin := context.WithTimeout(vida, PlazoSubida(0))
		defer fin()
		drive, err := a.driveDeCifradas(c, abrir, func() {
			// Está en la bóveda y abriéndose: la sección sale ya, con «Descifrando…».
			fyne.Do(func() {
				if vida.Err() == nil && a.cif.cargando && !a.cif.enBoveda {
					a.cif.enBoveda = true
					if gen == a.gen {
						a.pintar()
					}
				}
			})
		})
		if drive == nil && err == nil {
			fyne.Do(func() { a.cif = estadoCifradas{pedida: true} })
			return
		}
		var leido estadoCifradas
		if err == nil {
			leido, err = leerCifradas(c, drive, a.EnPausa)
		}
		fyne.Do(func() {
			if vida.Err() != nil {
				return
			}
			leido.album = album
			a.recibirCifradas(leido, err, abrir, antes, gen)
		})
	})
}

// driveDeCifradas es el Drive de la bóveda para leer la galería cifrada: con `abrir`,
// pidiendo abrirlo y esperando a que abra (`alEsperar` avisa de que se espera); sin él,
// el que haya. Corre FUERA del hilo de la interfaz.
func (a *App) driveDeCifradas(ctx context.Context, abrir bool, alEsperar func()) (*api.Drive, error) {
	if !abrir {
		return a.GaleriaCifrada(ctx, false)
	}
	pedir := func(c context.Context) (*api.Drive, error) { return a.GaleriaCifrada(c, true) }
	return a.abrirDriveCifrado(ctx, pedir, alEsperar)
}

// recibirCifradas pone lo leído de la galería cifrada (o por qué no) en la app y repinta
// si sigue en la misma pantalla. `antes` son las sumas de lo que había, para volver a
// pedir solo las miniaturas que cambiaron. En el hilo de la interfaz.
func (a *App) recibirCifradas(leido estadoCifradas, err error, abrir bool, antes map[string]string, gen int) {
	leido.marcas = a.cif.marcas
	a.cif = leido
	a.cif.pedida, a.cif.enBoveda = true, true
	switch {
	case errors.Is(err, ErrDriveCifradoCerrado):
		a.cif.cerrada = true
		if abrir {
			// Pedido y sin abrir a tiempo: la puerta, arriba, dice qué le falta; aquí,
			// que no se pudo y «Reintentar». Si abre más tarde, se lee.
			a.cif.fallo = a.v.Traduce("gallery.encrypted.failed")
		}
	case err != nil:
		clave := motivoSubida(err)
		if clave == "" {
			clave = "gallery.encrypted.failed"
		}
		a.cif.fallo, a.cif.enFusion = a.v.Traduce(clave), clave == claveFusion
	}
	a.minisCif.poner(a.cif.galeria, a.cif.indice)
	// La miniatura de lo que cambió (otra versión, una que faltaba) se vuelve a pedir, y la
	// de lo que ya no está (tirado o eliminado del todo, aquí o en otro dispositivo) se
	// olvida; la de lo demás se queda en la caché. Sin poder leer no se sabe qué hay.
	ahora := sumasCifradas(a.cif.indice)
	for id, previa := range antes {
		suma, sigue := ahora[id]
		if suma == previa || !sigue && err != nil {
			continue
		}
		for _, t := range []*Fototeca{a.v.Teca, a.v.TecaGrande} {
			if t != nil {
				t.Tirar(idDeLinea(id))
			}
		}
	}
	if gen == a.gen {
		a.pintar()
	}
}

// sumasCifradas es, por foto, lo que identifica su miniatura: la suma del contenido
// indexado y el fichero de la miniatura.
func sumasCifradas(indice galeriacifrada.Indice) map[string]string {
	out := make(map[string]string, len(indice.Fotos))
	for _, f := range indice.Fotos {
		out[f.Fichero.ID] = f.Entrada.Suma + "\x00" + f.Entrada.Miniatura
	}
	return out
}

// leerCifradas lee el índice y rehace unas pocas entradas pendientes. Las miniaturas
// se descifran después, las que se vayan a ver. `pausa` es App.EnPausa.
func leerCifradas(ctx context.Context, drive *api.Drive, pausa func() bool) (estadoCifradas, error) {
	g := galeriacifrada.Nueva(drive, nil)
	indice, err := g.Leer(ctx)
	if err != nil {
		return estadoCifradas{}, err
	}
	indice = reconstruirPendientes(ctx, g, indice, pausa)
	return estadoCifradas{galeria: g, drive: drive, indice: indice}, nil
}

// reconstruirPendientes rehace unas pocas entradas que faltan o son de otro contenido
// y vuelve a leer el índice si cambió algo. Lo que no se rehace sigue saliendo con lo
// que dice Drive: nunca se pierde nada. Cada una baja y descomprime la foto entera, así que
// con `pausa` (la app fuera de la pantalla en iOS) se deja para la siguiente lectura.
func reconstruirPendientes(ctx context.Context, g *galeriacifrada.Galeria, indice galeriacifrada.Indice, pausa func() bool) galeriacifrada.Indice {
	hechas := 0
	for _, f := range indice.Fotos {
		if hechas >= reconstruirPorVez || ctx.Err() != nil || pausa() {
			break
		}
		if f.Pendiente && g.Reconstruir(ctx, f.Fichero) == nil {
			hechas++
		}
	}
	if hechas == 0 {
		return indice
	}
	if nuevo, err := g.Leer(ctx); err == nil {
		return nuevo
	}
	return indice
}

// cifradasDeLaVista son las que van en la línea abierta: todas o, en favoritas, las
// marcadas; con una búsqueda, las que coinciden por nombre o por mes.
func (a *App) cifradasDeLaVista() []galeriacifrada.Foto {
	fotos := a.cif.indice.Fotos
	if a.soloFavoritas() {
		fotos = a.cif.indice.Favoritas()
	}
	var fecha func(time.Time) string
	if a.v.T != nil {
		locale := a.v.T.Locale()
		fecha = func(t time.Time) string { return i18n.FormatMonthYear(locale, t) }
	}
	return galeriacifrada.Buscar(fotos, a.g.texto, fecha)
}

// lineaMezclada es la línea de tiempo que se enseña: la del servidor con las cifradas
// por fecha (sin galería cifrada leída, la del servidor tal cual).
func (a *App) lineaMezclada() []api.Photo {
	if a.cif.galeria == nil || len(a.cif.indice.Fotos) == 0 {
		return a.g.fotos
	}
	l := galeriacifrada.MezclarLinea(a.g.fotos, func(p api.Photo) time.Time { return p.TakenAt }, a.cifradasDeLaVista(),
		galeriacifrada.OpcionesLinea{Fin: a.g.fin, Desde: a.g.desde, Busqueda: strings.TrimSpace(a.g.texto) != ""})
	out := make([]api.Photo, len(l))
	for i, e := range l {
		if e.EsCifrada {
			out[i] = FotoDeLinea(e.Cifrada)
		} else {
			out[i] = e.Servidor
		}
	}
	return out
}

// hayCifradas: la galería cifrada está leída y tiene fotos. Es cuando las pantallas
// que pasan por el servidor (parecidas, cerca) dicen que no las incluyen.
func (a *App) hayCifradas() bool { return a.cif.galeria != nil && len(a.cif.indice.Fotos) > 0 }

// cifradaDeLinea es la foto cifrada de un id de la línea.
func (a *App) cifradaDeLinea(id string) (galeriacifrada.Foto, bool) {
	fichero, ok := strings.CutPrefix(id, prefijoCifrada)
	if !ok {
		return galeriacifrada.Foto{}, false
	}
	for _, f := range a.cif.indice.Fotos {
		if f.Fichero.ID == fichero {
			return f, true
		}
	}
	return galeriacifrada.Foto{}, false
}

// abrirDeLinea abre una foto de la línea en el visor a pantalla completa: la del
// servidor y la cifrada, que el visor descifra en el dispositivo (visor_fuente.go).
// fotosAlbumCifrado son las fotos del álbum cifrado abierto en «Álbumes», como van en la
// línea de tiempo: la lista por la que pasa el visor abierto desde ahí.
func (a *App) fotosAlbumCifrado() []api.Photo {
	if a.cif.album == "" {
		return nil
	}
	fotos := a.cif.indice.DelAlbum(a.cif.album)
	out := make([]api.Photo, len(fotos))
	for i, f := range fotos {
		out[i] = FotoDeLinea(f)
	}
	return a.comoSeVen(a.cif.album, out, a.campoEnCifrado)
}

// favoritaDeLinea es el corazón de una tesela de la línea: la cifrada, solo en la
// bóveda; la del servidor, en el servidor.
func (a *App) favoritaDeLinea(f api.Photo) {
	if c, ok := a.cifradaDeLinea(f.ID); ok {
		a.favoritaCifrada(c, !c.Entrada.Favorita)
		return
	}
	a.cambiarFavorita(f, !f.Favorite)
}

// cambiarCifrada pone en el índice leído lo que devolvió una escritura.
func (a *App) cambiarCifrada(f galeriacifrada.Foto) {
	for i := range a.cif.indice.Fotos {
		if a.cif.indice.Fotos[i].Fichero.ID == f.Fichero.ID {
			a.cif.indice.Fotos[i] = f
		}
	}
	a.minisCif.poner(a.cif.galeria, a.cif.indice)
}

// seccionCifradas es la cabecera de la galería cifrada en la línea de tiempo; nil si la
// persona no tiene el Drive en la bóveda (o la app no sabe de él).
func (a *App) seccionCifradas() fyne.CanvasObject {
	if a.GaleriaCifrada == nil || !a.cif.enBoveda {
		return nil
	}
	d := a.datosCifradas()
	if d.callada() {
		return nil // un título solo, encima de la galería, no dice nada
	}
	return SeccionCifradas(a.v, d)
}

func (a *App) datosCifradas() DatosCifradas {
	return DatosCifradas{
		Cerrada:  a.cif.cerrada,
		Cargando: a.cif.cargando,
		Fallo:    a.cif.fallo,
		EnFusion: a.cif.enFusion,
		Vacia:    a.cif.galeria != nil && len(a.cif.indice.Fotos) == 0,
		AlAbrir: func() {
			// Ya pedido, el botón se va y la sección dice «Descifrando…» mientras abre.
			a.cargarCifradas(true)
			a.pintar()
		},
		SinNota: a.leerPersonal(claveNotaCifradas) == "1",
		AlCerrarNota: func() {
			a.ponerPersonal(claveNotaCifradas, "1")
			a.pintar()
		},
	}
}

// DatosCifradas es lo que pinta [SeccionCifradas].
type DatosCifradas struct {
	// Cerrada: el Drive de la bóveda sigue sin abrir en este dispositivo.
	Cerrada bool
	// Cargando: abriéndolo o leyendo el índice («Descifrando…»).
	Cargando bool
	// Fallo es por qué no se abrió o no se leyó; EnFusion, que basta con esperar a que
	// acabe la fusión de la organización.
	Fallo    string
	EnFusion bool
	// Vacia: el índice se leyó y no hay ninguna foto.
	Vacia bool
	// SinNota es que la nota de lo que no las incluye ya se cerró en este dispositivo;
	// AlCerrarNota es «Entendido».
	SinNota      bool
	AlCerrarNota func()
	// AlAbrir pide abrir el Drive de la bóveda y leer la galería cifrada. Se ofrece
	// cuando hace falta pedirlo: «Reintentar» tras un fallo, y «Mostrar» si sigue cerrada
	// sin haberlo pedido (sin la clave en el dispositivo no se abre solo). Mientras abre,
	// nada.
	AlAbrir func()
}

// callada es que no queda nada que decir: ni la nota, ni un estado, ni un botón.
func (d DatosCifradas) callada() bool {
	return d.SinNota && !d.Cerrada && !d.Cargando && d.Fallo == "" && !d.Vacia
}

// SeccionCifradas es «En tu Drive cifrado»: el estado de la galería cifrada
// (descifrando, el fallo con «Reintentar», cerrada con «Mostrar» o vacía) y el aviso de
// lo que no incluye a esas fotos (Sytue AI, parecidas, cerca, recuerdos). Las fotos van
// en la línea de tiempo.
func SeccionCifradas(v Vista, d DatosCifradas) fyne.CanvasObject {
	return recuadro(v, "", "border", tema.RadioMD,
		ui.Margen{Izq: tema.Espacio(4), Der: tema.Espacio(4), Arr: tema.Espacio(3), Abj: tema.Espacio(3)},
		ui.PilaBloques(bloquesCifradas(v, "gallery.encrypted.title", d, nil)...))
}

// bloquesCifradas son la cabecera (candado, título, «Reintentar» o «Mostrar», y `extra`),
// la nota y el estado.
func bloquesCifradas(v Vista, titulo string, d DatosCifradas, extra fyne.CanvasObject) []ui.Bloque {
	cabecera := []fyne.CanvasObject{
		iconos.Trazo(iconos.Candado, iconos.TallaSM, "text", v.Variante).Objeto(),
		ParrafoEn(v.Traduce(titulo), tema.TextoSM, ui.SemiNegrita, "text", v.Variante),
	}
	if clave := claveAbrirCifradas(d); clave != "" {
		cabecera = append(cabecera, ui.NuevoBoton(v.Traduce(clave), d.AlAbrir).Con(ui.Fantasma, ui.TallaXS))
	} else if extra != nil {
		cabecera = append(cabecera, extra)
	}
	bloques := []ui.Bloque{
		{Obj: container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 2, Partir: true, SaltoFila: tema.Espacio(2)}, cabecera...), Margen: tema.Espacio(1)},
	}
	if !d.SinNota {
		bloques = append(bloques, ui.Bloque{Obj: ui.NuevoParrafo(v.Traduce("gallery.encrypted.note"), tema.TextoXS, ui.Normal, "text-muted", v.Variante)})
		if d.AlCerrarNota != nil {
			bloques[len(bloques)-1].Margen = tema.Espacio(1)
			bloques = append(bloques, ui.Bloque{Obj: container.New(ui.FilaAuto{Derecha: 1},
				ui.NuevoBoton(v.Traduce("gallery.encrypted.hideNote"), d.AlCerrarNota).Con(ui.Fantasma, ui.TallaXS))})
		}
	}
	var estado fyne.CanvasObject
	switch {
	case d.Cargando:
		estado = ParrafoEn(v.Traduce("gallery.encrypted.opening"), tema.TextoSM, ui.Normal, "text-muted", v.Variante)
	case d.Fallo != "":
		tinta := "danger-text"
		if d.EnFusion {
			tinta = "text-muted"
		}
		estado = ui.NuevoParrafo(d.Fallo, tema.TextoSM, ui.Normal, tinta, v.Variante)
	case d.Cerrada:
	case d.Vacia:
		vacio := ui.NuevoVacio(v.Traduce("gallery.encrypted.empty"), "")
		vacio.Compacto = true
		estado = vacio
	}
	if estado != nil {
		bloques[len(bloques)-1].Margen = tema.Espacio(2)
		bloques = append(bloques, ui.Bloque{Obj: estado})
	}
	return bloques
}

// claveAbrirCifradas es el rótulo del botón que pide abrir el Drive de la bóveda, o "" si
// no toca: mientras abre, nada (ya se pidió); tras un fallo, «Reintentar»; cerrada sin
// haberlo pedido, «Mostrar». Abierta y leída, tampoco.
func claveAbrirCifradas(d DatosCifradas) string {
	switch {
	case d.AlAbrir == nil || d.Cargando:
		return ""
	case d.Fallo != "":
		return "action.retry"
	case d.Cerrada:
		return "gallery.encrypted.show"
	default:
		return ""
	}
}

// escribirCifrada corre una escritura en la galería cifrada y, al volver, pone la foto
// cambiada en el índice o dice que no se pudo.
func (a *App) escribirCifrada(escribir func(context.Context, *galeriacifrada.Galeria) (galeriacifrada.Foto, error)) {
	g := a.cif.galeria
	if g == nil {
		return
	}
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		f, err := escribir(c, g)
		fyne.Do(func() {
			if vida.Err() != nil || a.cif.galeria != g {
				return
			}
			if err != nil {
				a.avisarFalloCifrado(err)
			} else if f.Fichero.ID != "" {
				a.cambiarLista(func() { a.cambiarCifrada(f) })
			}
			a.pintar()
		})
	})
}

// claveFusion es lo que se dice, como la puerta de la bóveda, mientras la organización se
// está fusionando y nada se puede escribir.
const claveFusion = "vault.releaseMerging"

// avisarFalloCifrado dice que no se pudo escribir en la bóveda; en plena fusión, que hay
// que esperar, sin tono de error (el `avisoDeFallo` de la web).
func (a *App) avisarFalloCifrado(err error) {
	if errors.Is(err, api.ErrFusionEnCurso) {
		a.avisar(ui.AvisoInfo, a.v.Traduce(claveFusion), "")
		return
	}
	a.avisar(ui.AvisoPeligro, a.v.Traduce("gallery.encrypted.actionFailed"), "")
}

// favoritaCifrada marca o desmarca una foto cifrada, solo en la bóveda.
func (a *App) favoritaCifrada(f galeriacifrada.Foto, valor bool) {
	a.escribirCifrada(func(c context.Context, g *galeriacifrada.Galeria) (galeriacifrada.Foto, error) {
		e, err := g.Actualizar(c, f.Fichero, func(e *galeriacifrada.Entrada) { e.Favorita = valor })
		f.Entrada, f.ConEntrada = e, true
		return f, err
	})
}

// albumCifrado mete (`dentro`) o saca una foto de un álbum cifrado, solo en su entrada
// del índice.
func (a *App) albumCifrado(f galeriacifrada.Foto, album string, dentro bool) {
	a.escribirCifrada(func(c context.Context, g *galeriacifrada.Galeria) (galeriacifrada.Foto, error) {
		e, err := g.PonerEnAlbum(c, f.Fichero, album, dentro)
		f.Entrada, f.ConEntrada = e, true
		return f, err
	})
}

// nuevoAlbumCifrado pregunta el título y crea un álbum cifrado; con `con`, mete esa foto.
// El álbum nuevo queda abierto en «Álbumes», y `listo` (si no es nil) lo recibe.
func (a *App) nuevoAlbumCifrado(con *galeriacifrada.Foto, listo func(api.Album)) {
	g := a.cif.galeria
	if g == nil {
		return
	}
	a.preguntar(a.v.Traduce("gallery.encrypted.newAlbum"), a.v.Traduce("albums.title"), a.v.Traduce("gallery.newAlbumCreate"), "", func(titulo string) {
		a.enSesion(func(vida context.Context) {
			c, fin := ctx(vida)
			defer fin()
			album, err := g.CrearAlbum(c, titulo)
			var foto galeriacifrada.Foto
			if err == nil && con != nil {
				foto = *con
				foto.Entrada, err = g.PonerEnAlbum(c, con.Fichero, album.ID, true)
				foto.ConEntrada = true
			}
			fyne.Do(func() {
				if vida.Err() == nil && a.cif.galeria == g {
					a.albumCifradoCreado(album, foto, err, listo)
				}
			})
		})
	})
}

// albumCifradoCreado enseña el álbum recién creado. Puede haberse creado y no haber
// entrado la foto: se ven las dos cosas.
func (a *App) albumCifradoCreado(album galeriacifrada.Album, foto galeriacifrada.Foto, err error, listo func(api.Album)) {
	if album.ID != "" {
		a.ponerAlbumCifrado(album)
		if a.ruta == RutaAlbumes && a.vis == nil { // el visor pasa por el que hay abierto
			a.cif.marcas, a.cif.album = marcas{}, album.ID
		}
	}
	if err != nil {
		a.avisarFalloCifrado(err)
	} else {
		if foto.Fichero.ID != "" {
			a.cambiarCifrada(foto)
		}
		if listo != nil {
			listo(api.Album{ID: album.ID, Title: album.Titulo})
		}
	}
	a.pintar()
}

// ponerAlbumCifrado pone en el índice leído un álbum nuevo, renombrado o recuperado.
func (a *App) ponerAlbumCifrado(album galeriacifrada.Album) {
	lista := slices.DeleteFunc(slices.Clone(a.cif.indice.Albumes), func(x galeriacifrada.Album) bool { return x.ID == album.ID })
	lista = append(lista, album)
	slices.SortFunc(lista, func(x, y galeriacifrada.Album) int {
		return strings.Compare(strings.ToLower(x.Titulo), strings.ToLower(y.Titulo))
	})
	a.cif.indice.Albumes = lista
}

func (a *App) quitarAlbumCifrado(id string) {
	a.cif.indice.Albumes = slices.DeleteFunc(slices.Clone(a.cif.indice.Albumes), func(x galeriacifrada.Album) bool { return x.ID == id })
}

// escribirAlbumCifrado corre un cambio de un álbum cifrado y, al volver, lo enseña con
// `listo` o dice que no se pudo.
func (a *App) escribirAlbumCifrado(escribir func(context.Context, *galeriacifrada.Galeria) error, listo func()) {
	g := a.cif.galeria
	if g == nil {
		return
	}
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		err := escribir(c, g)
		fyne.Do(func() {
			if vida.Err() != nil || a.cif.galeria != g {
				return
			}
			if err != nil {
				a.avisarFalloCifrado(err)
			} else {
				listo()
			}
			a.pintar()
		})
	})
}

// albumCifradoDe es el del índice con ese id.
func (a *App) albumCifradoDe(id string) (galeriacifrada.Album, bool) {
	i := slices.IndexFunc(a.cif.indice.Albumes, func(x galeriacifrada.Album) bool { return x.ID == id })
	if i < 0 {
		return galeriacifrada.Album{}, false
	}
	return a.cif.indice.Albumes[i], true
}

// renombrarAlbumCifrado pregunta el título y lo cambia en la bóveda.
func (a *App) renombrarAlbumCifrado(id string) {
	al, hay := a.albumCifradoDe(id)
	if !hay {
		return
	}
	a.preguntar(a.v.Traduce("album.rename"), a.v.Traduce("album.renamePrompt"), a.v.Traduce("ui.save"), al.Titulo, func(escrito string) {
		nuevo := tituloRenombrado(al.Titulo, escrito)
		if nuevo == "" {
			return
		}
		var cambiado galeriacifrada.Album
		a.escribirAlbumCifrado(func(c context.Context, g *galeriacifrada.Galeria) (err error) {
			cambiado, err = g.RenombrarAlbum(c, al.ID, nuevo)
			return err
		}, func() {
			a.ponerAlbumCifrado(cambiado)
			a.avisar(ui.AvisoExito, a.v.Traduce("album.renamed"), "")
		})
	})
}

// borrarAlbumCifrado manda el álbum a la papelera de Drive. Sus fotos se quedan, y se
// dice al preguntar; en qué álbumes está cada una lo guarda la foto, así que
// recuperarlo lo devuelve lleno.
func (a *App) borrarAlbumCifrado(id string) {
	al, hay := a.albumCifradoDe(id)
	if !hay {
		return
	}
	a.confirmar(a.v.Traduce("albums.delete"), a.v.Traduce("albums.deleteConfirm"), a.v.Traduce("albums.delete"), func() {
		a.escribirAlbumCifrado(func(c context.Context, g *galeriacifrada.Galeria) error { return g.BorrarAlbum(c, al.ID) }, func() {
			a.quitarAlbumCifrado(al.ID)
			if a.cif.album == al.ID {
				a.cif.marcas, a.cif.album = marcas{}, ""
			}
			a.avisarDeshacer(a.v.T.T("gallery.encrypted.albumDeleted", i18n.Vars{"title": al.Titulo}), func() {
				a.escribirAlbumCifrado(func(c context.Context, g *galeriacifrada.Galeria) error { return g.RecuperarAlbum(c, al) },
					func() { a.ponerAlbumCifrado(al) })
			})
		})
	})
}

// ---- Los álbumes cifrados ----

// DatosAlbumesCifrados es lo que pinta [SeccionAlbumesCifrados].
type DatosAlbumesCifrados struct {
	Estado  DatosCifradas
	Albumes []api.Album
	// Elegido es el álbum abierto; Fotos, las suyas (como van en la línea de tiempo).
	Elegido *api.Album
	Fotos   []api.Photo
	// AlNuevo crea un álbum cifrado; nil, todavía no se puede (sin índice leído).
	AlNuevo  func()
	AlElegir func(id string)
	// Teselas es lo que hacen las fotos del álbum abierto —abrirse, favorita, marcarse— y
	// la barra de selección (los mismos datos que la galería).
	Teselas Galeria
	// AlRenombrar y AlBorrar cambian el álbum abierto; borrarlo no borra sus fotos.
	AlRenombrar, AlBorrar func()
	// Fijados van delante; Menu es el «⋯» de cada tarjeta.
	Fijados []string
	Menu    func(api.Album) func() []fyne.CanvasObject
	// Todas son las que tiene el álbum abierto; Fotos, las que se ven: en el Orden elegido
	// y con lo que se busca.
	Todas     int
	Buscador  *ui.Entrada
	Buscado   string
	AlLimpiar func()
	Orden     ordenFotos
	AlOrdenar func(ordenFotos)
}

// SeccionAlbumesCifrados es «Álbumes cifrados» en la página de álbumes, como la web
// (AlbumesCifrados.tsx): el estado de la galería cifrada, las tarjetas y, del elegido,
// sus fotos. Los álbumes se crean y se llenan solo en la bóveda.
func SeccionAlbumesCifrados(v Vista, d DatosAlbumesCifrados) fyne.CanvasObject {
	var nuevo fyne.CanvasObject
	if d.AlNuevo != nil {
		nuevo = ui.NuevoBoton(v.Traduce("gallery.encrypted.newAlbum"), d.AlNuevo).Con(ui.Fantasma, ui.TallaSM).ConIcono(iconos.Mas, 0)
	}
	bloques := bloquesCifradas(v, "gallery.encrypted.albums", d.Estado, nuevo)
	if len(d.Albumes) > 0 {
		tarjetas := make([]fyne.CanvasObject, len(d.Albumes))
		for i, al := range d.Albumes {
			o := opcionesTarjeta{
				AlAbrir: func(al api.Album) {
					if d.AlElegir != nil {
						d.AlElegir(al.ID)
					}
				},
				Fijado:  slices.Contains(d.Fijados, al.ID),
				Abierto: d.Elegido != nil && d.Elegido.ID == al.ID,
			}
			if d.Menu != nil {
				o.Menu = d.Menu(al)
			}
			tarjetas[i] = tarjetaAlbum(v, al, o)
		}
		r := rejillaDeAlbumes(v.Ventana, HuecoAlbumes)
		bloques[len(bloques)-1].Margen = tema.Espacio(4)
		bloques = append(bloques, ui.Bloque{
			Obj:  container.New(r, tarjetas...),
			Alto: func(ancho float32) float32 { return r.MinSizeCon(tarjetas, ancho).Height },
		})
	}
	if d.Elegido != nil {
		bloques[len(bloques)-1].Margen = tema.Espacio(6)
		bloques = append(bloques, ui.Bloque{Obj: cabeceraAlbumCifrado(v, d), Margen: tema.Espacio(2)})
		if d.Todas > 1 {
			bloques = append(bloques, ui.Bloque{Obj: filaDeBusqueda(v, d.Buscador, selectorOrdenFotos(v, d.Orden, d.AlOrdenar)), Margen: tema.Espacio(3)})
		}
		if d.Teselas.EnSeleccion {
			barra := barraSeleccion(v, d.Teselas)
			if d.Teselas.AlBarra != nil {
				d.Teselas.AlBarra(barra)
			}
			bloques = append(bloques, ui.Bloque{Obj: barra, Margen: tema.Espacio(3)})
		}
		switch {
		case len(d.Fotos) == 0 && d.Buscado != "" && d.Todas > 0:
			bloques = append(bloques, ui.Bloque{Obj: vacioDeFiltro(v, v.T.T("gallery.noResults.title", i18n.Vars{"query": d.Buscado}), d.AlLimpiar)})
		case len(d.Fotos) == 0:
			vacio := ui.NuevoVacio(v.Traduce("gallery.encrypted.albumEmpty"), "")
			vacio.Compacto = true
			bloques = append(bloques, ui.Bloque{Obj: vacio})
		default:
			bloques = append(bloques, ui.Bloque{Obj: rejillaDeFotos(v, d.Fotos, d.Teselas)})
		}
	}
	return ui.PilaBloques(bloques...)
}

// cabeceraAlbumCifrado es el título del álbum abierto con seleccionar, renombrar y borrar.
func cabeceraAlbumCifrado(v Vista, d DatosAlbumesCifrados) fyne.CanvasObject {
	hijos := []fyne.CanvasObject{textoTruncable(v, d.Elegido.Title, tema.TextoSM, ui.SemiNegrita, "text")}
	boton := func(clave string, ic iconos.Icono, al func()) {
		if al == nil {
			return
		}
		b := ui.NuevoBoton(v.Traduce(clave), al).Con(ui.Fantasma, ui.TallaSM).ConIcono(ic, 0)
		if v.Ventana < ui.CorteSM {
			b.Rotulo, b.Texto = b.Texto, ""
		}
		hijos = append(hijos, b)
	}
	if len(d.Fotos) > 0 && !d.Teselas.EnSeleccion {
		boton("gallery.select", iconos.Tic, d.Teselas.AlSeleccionar)
	}
	boton("album.rename", iconos.Lapiz, d.AlRenombrar)
	if d.AlBorrar != nil {
		borrar := ui.NuevoBotonIcono(iconos.Papelera, v.Traduce("albums.delete"), d.AlBorrar)
		borrar.Lado, borrar.TamIcono = ui.LadoIconoLG, IconoMando
		borrar.FondoEncima, borrar.TrazoEncima = "bg-subtle", "danger-text"
		hijos = append(hijos, borrar)
	}
	return container.New(filaCabeceraCifrada{ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: 1, Partir: true, SaltoFila: tema.Espacio(1)}}, hijos...)
}

// filaCabeceraCifrada es una fila normal con nombre propio: así se la encuentra al abrir el
// álbum, para llevar la página hasta ella (elegirAlbumCifrado).
type filaCabeceraCifrada struct{ ui.FilaAuto }

// seccionAlbumesCifrados es la sección de la página de álbumes; nil sin galería cifrada, o
// si lo que se busca no está en ninguno de los suyos.
func (a *App) seccionAlbumesCifrados(texto string) fyne.CanvasObject {
	if a.GaleriaCifrada == nil || !a.cif.enBoveda {
		return nil
	}
	d := DatosAlbumesCifrados{
		Estado:   a.datosCifradas(),
		AlElegir: a.elegirAlbumCifrado,
		Fijados:  a.fijados(),
		Menu: func(al api.Album) func() []fyne.CanvasObject {
			return menuDeAlbum(a.v, slices.Contains(a.fijados(), al.ID), func() { a.alternarFijado(al.ID) },
				func() { a.renombrarAlbumCifrado(al.ID) }, func() { a.borrarAlbumCifrado(al.ID) })
		},
	}
	// Sin fotos el estado lo dice la línea de tiempo: aquí basta con los álbumes.
	d.Estado.Vacia = false
	if a.cif.galeria != nil {
		d.AlNuevo = func() { a.nuevoAlbumCifrado(nil, nil) }
	}
	cuantas, portadas := map[string]int{}, map[string]string{}
	for _, f := range a.cif.indice.Fotos {
		for _, al := range f.Entrada.Albumes {
			cuantas[al]++
			if _, ya := portadas[al]; !ya && f.Entrada.Miniatura != "" {
				portadas[al] = idDeLinea(f.Fichero.ID)
			}
		}
	}
	for _, al := range a.cif.indice.Albumes {
		if !coincide(texto, al.Titulo) {
			continue
		}
		album := api.Album{ID: al.ID, Title: al.Titulo, Count: cuantas[al.ID], CoverAssetID: portadas[al.ID]}
		d.Albumes = append(d.Albumes, album)
		if al.ID == a.cif.album {
			d.Elegido = &album
		}
	}
	if texto != "" && len(d.Albumes) == 0 {
		return nil
	}
	// Los cifrados no guardan cuándo se modificaron: con «Modificados recientemente» se
	// quedan en el orden del índice.
	if o := a.ordenAlbumes(); o != OrdenAlbumReciente {
		d.Albumes = OrdenarAlbumes(d.Albumes, o, a.v.T.Locale())
	}
	d.Albumes = conFijados(d.Albumes, d.Fijados, idDeAlbum)
	if d.Elegido != nil {
		id := d.Elegido.ID
		d.Fotos, d.Todas = a.fotosAlbumCifrado(), d.Elegido.Count
		d.Buscador, d.Buscado = a.campoEnCifrado, strings.TrimSpace(a.campoEnCifrado.Texto())
		d.AlLimpiar = a.limpiarBuscador(a.campoEnCifrado)
		d.Orden, d.AlOrdenar = a.ordenDeFotos(id), a.ordenarEl(id)
		d.AlRenombrar = func() { a.renombrarAlbumCifrado(id) }
		d.AlBorrar = func() { a.borrarAlbumCifrado(id) }
		d.Teselas = a.teselasDe(func(f api.Photo) {
			if i := posicion(a.fotosAlbumCifrado(), f.ID); i >= 0 {
				a.abrirVisor(desdeAlbumCifrado, i)
			}
		})
		d.Teselas.AlFavorita = a.favoritaDeLinea
		if d.Teselas.EnSeleccion {
			d.Teselas.Lote = a.loteDelAlbumCifrado(d.Fotos)
		}
		a.recoger(&d.Teselas)
	}
	return SeccionAlbumesCifrados(a.v, d)
}

// elegirAlbumCifrado abre un álbum cifrado o, si ya lo estaba, lo cierra. Lo marcado era
// del otro.
//
// Se abre debajo de las tarjetas, casi siempre fuera de la vista: la página baja hasta su
// título y el foco va a su primer mando. Al cerrarlo, vuelve a su tarjeta.
func (a *App) elegirAlbumCifrado(id string) {
	a.cif.marcas = marcas{}
	cerrar := a.cif.album == id
	a.cif.album = "" // vaciar el campo repinta: que no sea con las fotos del otro
	a.campoEnCifrado.PonerTexto("")
	if cerrar {
		a.pintar()
		a.enfocarTarjeta(id)
		return
	}
	a.cif.album = id
	a.pintar()
	cabecera, _ := buscarObjeto(a.scroll.Content, func(o fyne.CanvasObject) bool {
		c, ok := o.(*fyne.Container)
		if !ok {
			return false
		}
		_, es := c.Layout.(filaCabeceraCifrada)
		return es
	}).(*fyne.Container)
	if cabecera == nil {
		return
	}
	if f, ok := buscarObjeto(cabecera, esEnfocable).(fyne.Focusable); ok {
		a.enfocar(f)
	}
	a.llevarA(cabecera)
}

func esEnfocable(o fyne.CanvasObject) bool {
	_, ok := o.(fyne.Focusable)
	return ok
}
