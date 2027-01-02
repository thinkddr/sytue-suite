// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2/container"
	"github.com/google/uuid"

	"git.sytue.eu/sytue/one/apps/fyne/llamada"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/video"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/offline"
)

// Lo grabado sin emitir no está en ningún otro sitio hasta que se sube. Se escribe, según se
// graba, en el almacén cifrado de la suite (sesion.Almacen) y a nombre de la cuenta: ahí se
// queda si la app se cierra o se cae, y al volver a entrar se ofrece. Cerrar sesión avisa de
// lo que haya y lo borra con lo demás de ese almacén.

const (
	espacioGrabaciones = api.EspacioGrabaciones     // una ficha por grabación
	espacioTrozos      = api.EspacioTrozosGrabacion // y lo grabado, a trozos
	trozoGrabado       = 256 << 10
	// guardarCada es lo más que se pierde si la app se cae a media grabación.
	guardarCada = 5 * time.Second
	// remateMax es lo que se espera al cerrar la app a que una grabación en curso se remate.
	remateMax = 3 * time.Second
	// prefijoGrabacion distingue una grabación guardada de un fichero del disco: su ruta es
	// el prefijo, su identificador y su nombre.
	prefijoGrabacion = "sytue-cast-grabacion/"
)

var errGrabacionBorrada = errors.New("cast: la grabación ya no está")

// Grabaciones son las que una cuenta tiene sin subir en este dispositivo.
type Grabaciones struct {
	s     *offline.Store
	dueno string
	// dePaso es la carpeta de las que no sobreviven a la app (grabacionesDePaso).
	dePaso string

	mu      sync.Mutex
	cogidas map[string]chan struct{}
	cerrada bool
}

// fichaGrabacion es lo que se sabe de una sin abrirla.
type fichaGrabacion struct {
	Nombre string `json:"nombre"`
	// Tamano es lo que hay guardado: crece según se graba.
	Tamano int64 `json:"tamano"`
	// Sobra es un recorte sin acabar o una que se estaba borrando: no se ofrece, se borra.
	Sobra bool `json:"sobra,omitempty"`
	// Borrada ya no admite más trozos de quien siga grabando.
	Borrada bool `json:"borrada,omitempty"`
}

// NuevasGrabaciones las guarda en `s` a nombre de `cuenta`; nil si no hay almacén cifrado o
// no hay nadie dentro.
func NuevasGrabaciones(s *offline.Store, cuenta string) *Grabaciones {
	if cuenta == "" || !s.Encrypted() {
		return nil
	}
	return &Grabaciones{s: s, dueno: cuenta}
}

func esGrabacion(ruta string) bool { return strings.HasPrefix(ruta, prefijoGrabacion) }

func rutaDeGrabacion(id, nombre string) string { return prefijoGrabacion + id + "/" + nombre }

func idDeGrabacion(ruta string) string {
	id, _, _ := strings.Cut(strings.TrimPrefix(ruta, prefijoGrabacion), "/")
	return id
}

func trozoDe(id string, n int64) string { return id + "_" + strconv.FormatInt(n, 10) }

// coger la deja a nombre de esta app hasta soltar: ni otra ventana ni otra app de la suite
// ofrecen lo que se está grabando o subiendo aquí. Si la app se cae, el sistema la suelta.
func (g *Grabaciones) coger(id string) bool {
	ctx, cancelar := context.WithTimeout(context.Background(), time.Second)
	cogida, fin := make(chan bool, 1), make(chan struct{})
	go func() {
		defer cancelar()
		_ = g.s.Exclusive(ctx, g.dueno, espacioGrabaciones, id, func() error {
			cogida <- true
			<-fin
			return nil
		})
		cogida <- false
	}()
	if !<-cogida {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cerrada { // la app se cerró mientras tanto: nadie la soltaría
		close(fin)
		return false
	}
	if g.cogidas == nil {
		g.cogidas = map[string]chan struct{}{}
	}
	g.cogidas[id] = fin
	return true
}

func (g *Grabaciones) soltar(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if fin, ok := g.cogidas[id]; ok {
		delete(g.cogidas, id)
		close(fin)
	}
}

// cerrar las suelta todas: lo guardado se queda, salvo lo que era de paso.
func (g *Grabaciones) cerrar() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cerrada = true
	for id, fin := range g.cogidas {
		delete(g.cogidas, id)
		close(fin)
	}
	if g.dePaso != "" {
		_ = os.RemoveAll(g.dePaso)
	}
}

// pendientes son las rutas de las que se quedaron sin subir, la última primero, y quedan
// cogidas. De paso acaba de borrar las que se quedaron a medias de borrarse.
func (g *Grabaciones) pendientes() []string {
	hay, err := g.s.List(g.dueno, espacioGrabaciones)
	if err != nil {
		slog.Warn("cast: no se pueden leer las grabaciones sin subir", "error", err)
		return nil
	}
	var out []string
	for _, r := range hay {
		var f fichaGrabacion
		if json.Unmarshal(r.Value, &f) != nil || !g.coger(r.ID) {
			continue
		}
		ruta := rutaDeGrabacion(r.ID, f.Nombre)
		if f.Sobra || f.Borrada || f.Tamano == 0 {
			g.borrar(ruta)()
			continue
		}
		out = append(out, ruta)
	}
	return out
}

// crear empieza una; `sobra`, que no vale hasta darla por completa.
func (g *Grabaciones) crear(nombre string, sobra bool) (*cintaGuardada, error) {
	c := &cintaGuardada{g: g, id: uuid.NewString(), n: -1, alDia: time.Now(), ficha: fichaGrabacion{Nombre: nombre, Sobra: sobra}}
	if !g.coger(c.id) {
		return nil, offline.ErrEncryptedStore
	}
	if err := g.s.Write(g.dueno, espacioGrabaciones, c.id, c.ficha); err != nil {
		g.soltar(c.id)
		return nil, err
	}
	return c, nil
}

// abrir la abre para leerla.
func (g *Grabaciones) abrir(ruta string) (*cintaGuardada, error) {
	c := &cintaGuardada{g: g, id: idDeGrabacion(ruta), n: -1}
	hay, err := g.s.Read(g.dueno, espacioGrabaciones, c.id, &c.ficha)
	if err != nil {
		return nil, err
	}
	if !hay || c.ficha.Borrada {
		return nil, fs.ErrNotExist
	}
	return c, nil
}

// cambiar cambia la ficha de una que siga ahí.
func (g *Grabaciones) cambiar(id string, f func(*fichaGrabacion)) error {
	return g.s.Mutate(g.dueno, espacioGrabaciones, id, func(antes json.RawMessage) (any, error) {
		var x fichaGrabacion
		if antes == nil {
			return nil, errGrabacionBorrada
		}
		if err := json.Unmarshal(antes, &x); err != nil {
			return nil, err
		}
		if x.Borrada {
			return nil, errGrabacionBorrada
		}
		f(&x)
		return x, nil
	})
}

// completa da por bueno un recorte ya escrito entero.
func (g *Grabaciones) completa(ruta string) error {
	return g.cambiar(idDeGrabacion(ruta), func(f *fichaGrabacion) { f.Sobra = false })
}

// borrar la quita en el acto y devuelve lo que falta, que con una larga tarda: si no llega a
// acabarse, lo acaba `pendientes` la próxima vez.
func (g *Grabaciones) borrar(ruta string) (acabar func()) {
	id, tamano := idDeGrabacion(ruta), int64(0)
	err := g.cambiar(id, func(f *fichaGrabacion) { f.Borrada, tamano = true, f.Tamano })
	return func() {
		defer g.soltar(id)
		if errors.Is(err, errGrabacionBorrada) {
			// Ya estaba marcada (una caída a medio borrar): el tamaño lo dice su ficha.
			var f fichaGrabacion
			_, err = g.s.Read(g.dueno, espacioGrabaciones, id, &f)
			tamano = f.Tamano
		}
		for n := tamano / trozoGrabado; n >= 0 && err == nil; n-- {
			err = g.s.Delete(g.dueno, espacioTrozos, trozoDe(id, n))
		}
		if err == nil {
			err = g.s.Delete(g.dueno, espacioGrabaciones, id)
		}
		if err != nil {
			slog.Warn("cast: no se ha acabado de borrar una grabación", "error", err)
		}
	}
}

// cintaGuardada es una grabación abierta, como un fichero. No es segura para varias rutinas:
// quien graba, el visor y el recorte abren cada uno la suya.
type cintaGuardada struct {
	g     *Grabaciones
	id    string
	ficha fichaGrabacion
	pos   int64
	// n es el trozo que hay en datos, o -1; sucio, que está sin guardar.
	n     int64
	datos []byte
	sucio bool
	alDia time.Time
}

func (c *cintaGuardada) ruta() string { return rutaDeGrabacion(c.id, c.ficha.Nombre) }

func (c *cintaGuardada) Seek(en int64, desde int) (int64, error) {
	switch desde {
	case io.SeekCurrent:
		en += c.pos
	case io.SeekEnd:
		en += c.ficha.Tamano
	}
	if en < 0 {
		return c.pos, fs.ErrInvalid
	}
	c.pos = en
	return en, nil
}

// cargar trae el trozo `n`, guardando antes el que hubiera; al final, uno vacío.
func (c *cintaGuardada) cargar(n int64) error {
	if n == c.n {
		return nil
	}
	if err := c.guardar(); err != nil {
		return err
	}
	c.n, c.datos = -1, nil
	if n*trozoGrabado < c.ficha.Tamano {
		hay, err := c.g.s.Read(c.g.dueno, espacioTrozos, trozoDe(c.id, n), &c.datos)
		if err != nil {
			return err
		}
		if !hay {
			return io.ErrUnexpectedEOF
		}
	}
	c.n = n
	return nil
}

func (c *cintaGuardada) Read(p []byte) (int, error) {
	if c.pos >= c.ficha.Tamano {
		return 0, io.EOF
	}
	if err := c.cargar(c.pos / trozoGrabado); err != nil {
		return 0, err
	}
	en := c.pos % trozoGrabado
	if en >= int64(len(c.datos)) {
		return 0, io.ErrUnexpectedEOF
	}
	n := copy(p[:min(int64(len(p)), c.ficha.Tamano-c.pos)], c.datos[en:])
	c.pos += int64(n)
	return n, nil
}

func (c *cintaGuardada) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		if err := c.cargar(c.pos / trozoGrabado); err != nil {
			return total, err
		}
		en := int(c.pos % trozoGrabado)
		n := min(len(p), trozoGrabado-en)
		if falta := en + n - len(c.datos); falta > 0 {
			c.datos = append(c.datos, make([]byte, falta)...)
		}
		copy(c.datos[en:], p[:n])
		c.sucio = true
		c.pos += int64(n)
		c.ficha.Tamano = max(c.ficha.Tamano, c.pos)
		p, total = p[n:], total+n
	}
	if time.Since(c.alDia) >= guardarCada {
		return total, c.guardar()
	}
	return total, nil
}

// guardar escribe el trozo y después la ficha, que nunca promete más de lo que hay.
func (c *cintaGuardada) guardar() error {
	if !c.sucio {
		return nil
	}
	if err := c.g.s.Write(c.g.dueno, espacioTrozos, trozoDe(c.id, c.n), c.datos); err != nil {
		return err
	}
	err := c.g.cambiar(c.id, func(f *fichaGrabacion) { f.Tamano = c.ficha.Tamano })
	if errors.Is(err, errGrabacionBorrada) { // se descartó mientras se grababa
		_ = c.g.s.Delete(c.g.dueno, espacioTrozos, trozoDe(c.id, c.n))
	}
	if err == nil {
		c.sucio, c.alDia = false, time.Now()
	}
	return err
}

func (c *cintaGuardada) Close() error { return c.guardar() }

// recortar deja lo que hay entre los dos extremos en otra grabación, que sobra hasta que se
// da por completa: si la app se cierra antes, se ofrece la entera y no media.
func (g *Grabaciones) recortar(nombre string, cinta *video.Cinta, desde, hasta time.Duration) (string, error) {
	c, err := g.crear(nombre, true)
	if err != nil {
		return "", err
	}
	if err := errors.Join(cinta.Recortar(c, desde, hasta), c.Close()); err != nil {
		g.borrar(c.ruta())()
		return "", err
	}
	return c.ruta(), nil
}

// abrirGrabado deja la grabación lista para revisarla. Se abre dos veces: el reproductor y
// el recorte leen cada uno por su sitio.
func (g *Grabaciones) abrirGrabado(ruta string, audio llamada.Dispositivo, v Vista) (grabado, error) {
	paraVer, err := g.abrir(ruta)
	if err != nil {
		return grabado{}, err
	}
	paraCortar, err := g.abrir(ruta)
	if err != nil {
		return grabado{}, err
	}
	lo := grabado{tamano: paraVer.ficha.Tamano}
	if lo.cinta, err = video.AbrirCinta(paraCortar); err == nil {
		lo.r, err = video.Nuevo(paraVer, audio)
	}
	if err != nil {
		return grabado{}, err
	}
	lo.visor = NuevoVisor(v)
	lo.cerrar = lo.r.Cerrar
	return lo, nil
}

// ---- En la app ----

// guardarGrabaciones es dónde se graba: el almacén de la cuenta o, sin él, uno de paso.
func (a *App) guardarGrabaciones() (*Grabaciones, error) {
	if a.Grabaciones == nil {
		g, err := grabacionesDePaso()
		if err != nil {
			return nil, err
		}
		a.Grabaciones = g
	}
	return a.Grabaciones, nil
}

// pesa es lo que ocupa lo que se va a subir: una grabación guardada o un fichero del disco.
func (a *App) pesa(ruta string) int64 {
	if esGrabacion(ruta) {
		if c, err := a.Grabaciones.abrir(ruta); err == nil {
			return c.ficha.Tamano
		}
		return 0
	}
	if fi, err := os.Stat(ruta); err == nil {
		return fi.Size()
	}
	return 0
}

// abrirParaSubir abre lo que `pesa` mide.
func (a *App) abrirParaSubir(ruta string) (io.ReadCloser, int64, error) {
	if esGrabacion(ruta) {
		c, err := a.Grabaciones.abrir(ruta)
		if err != nil {
			return nil, 0, err
		}
		return c, c.ficha.Tamano, nil
	}
	if a.AbrirFichero != nil {
		return a.AbrirFichero(ruta)
	}
	return abrirLocal(ruta)
}

// HayGrabacion dice si hay algo grabado, o grabándose, que no se ha acabado de subir y por lo
// que no se ha preguntado aún al cerrar.
func (a *App) HayGrabacion() bool {
	if a.cierreAceptado {
		return false
	}
	if g := a.grabadora; g != nil && g.paso != pasoAntesala {
		return true
	}
	return slices.ContainsFunc(a.sub.preparados, func(p Preparado) bool { return esGrabacion(p.Ruta) }) ||
		slices.ContainsFunc(a.sub.cola, enCamino)
}

// enCamino es una grabación que está en la cola y aún no ha subido.
func enCamino(e Envio) bool {
	return esGrabacion(e.Ruta) && (e.Fase == Esperando || e.Fase == Subiendo)
}

// PreguntarPorGrabacion pregunta antes de cerrar la ventana con una grabación sin subir. Al
// aceptar, sigue; no la toca, que la ventana aún puede no cerrarse.
func (a *App) PreguntarPorGrabacion(seguir func()) {
	al := func() { a.cierreAceptado = true; seguir() }
	if a.Grabaciones.dePaso != "" {
		a.confirmar(a.v.Traduce("record.discardTitle"), a.v.Traduce("record.discardBody"), a.v.Traduce("upload.prepare.discard"), al)
	} else {
		a.preguntar(a.v.Traduce("record.pendingTitle"), a.v.Traduce("record.pendingClose"), a.v.Traduce("ui.close"), false, al)
	}
}

// dejarGrabaciones: al cerrar la app se para lo que se graba y lo que se sube, y lo grabado
// se queda guardado y sin nadie.
func (a *App) dejarGrabaciones() {
	if g := a.grabadora; g != nil {
		g.dejar()
	}
	a.sub.cola = slices.DeleteFunc(a.sub.cola, func(e Envio) bool {
		if !enCamino(e) {
			return false
		}
		if cancelar := a.sub.cancelar[e.Clave]; cancelar != nil {
			cancelar()
		}
		return true
	})
	if a.Grabaciones != nil {
		a.Grabaciones.cerrar()
	}
}

// ofrecerGrabaciones busca lo que se quedó sin subir la última vez y lo ofrece.
func (a *App) ofrecerGrabaciones() {
	g := a.Grabaciones
	if g == nil || a.w == nil {
		return
	}
	a.lanzar(func() {
		rutas := g.pendientes()
		a.enLaInterfaz(func() { a.ofrecer(rutas) })
	})
}

// ofrecer pregunta por la primera. Cerrar el diálogo no decide: se vuelve a ofrecer al volver
// a entrar.
func (a *App) ofrecer(rutas []string) {
	if len(rutas) == 0 || a.grabadora != nil {
		return
	}
	v, ruta := a.v, rutas[0]
	que := strings.TrimSuffix(filepath.Base(ruta), filepath.Ext(ruta)) + " · " + Tamano(v, a.pesa(ruta))
	ancho := ui.AnchoCuerpoTalla(ui.DialogoSM, ui.AreaUtil(a.w.Canvas()))
	d := ui.NuevoDialogo(v.Traduce("record.pendingTitle"), ui.AlAncho(ancho, Parrafo(v, que, tema.TextoSM, ui.Normal, "text")))
	descartar := ui.NuevoBoton(v.Traduce("upload.prepare.discard"), func() {
		a.confirmar(v.Traduce("record.discardTitle"), v.Traduce("record.discardBody"), v.Traduce("upload.prepare.discard"), func() {
			d.Cerrar()
			a.soltarCopia(ruta)
			a.ofrecer(rutas[1:])
		})
	}).Con(ui.Secundario, ui.TallaMD)
	recuperar := ui.NuevoBoton(v.Traduce("record.recover"), func() { d.Cerrar(); a.recuperar(ruta) }).Con(ui.Primario, ui.TallaMD)
	d.Con(ui.DialogoSM, container.New(ui.PieAcciones{}, descartar, recuperar))
	d.NoDescartable, d.RotuloCerrar = true, v.Traduce("ui.close")
	d.Mostrar(a.w.Canvas())
}

// recuperar la abre donde se quedó: en la revisión, para verla, recortarla y usarla.
func (a *App) recuperar(ruta string) {
	g := a.montarGrabadora(pasoProcesando)
	g.ruta = ruta
	audio, vista := a.Audio, a.v
	a.lanzar(func() {
		lo, err := a.Grabaciones.abrirGrabado(ruta, audio, vista)
		a.enLaInterfaz(func() { g.acabada(&cintaEnMarcha{}, lo, err) })
	})
}
