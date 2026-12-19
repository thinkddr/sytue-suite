// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package listaconfianza

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/externo"
)

// Los topes por omisión. La LOTL ronda los 300 KB y la lista nacional más grande, unos
// pocos MB: el margen es amplio, pero no deja que una respuesta se coma la memoria.
const (
	maxLOTL       = 8 << 20
	maxTSL        = 16 << 20
	maxPaises     = 64
	maxPivotes    = 16
	tiempoRonda   = 5 * time.Minute
	tiempoBajada  = 2 * time.Minute
	refresco      = 12 * time.Hour
	reintento     = 30 * time.Minute
	esperaMinima  = time.Minute
	enParalelo    = 4
	margenFuturo  = 24 * time.Hour
	ficheroIndice = "indice.json"
)

// Opciones de un [Almacen].
type Opciones struct {
	// URL de la LOTL; vacía, [URLDeLaUE].
	URL string
	// Anclas son los certificados con los que la Comisión firma la LOTL, tal y como
	// los publica el Diario Oficial de la UE. Sin ellas no hay almacén: no se descarga
	// nada que no se pueda comprobar.
	Anclas []*x509.Certificate
	// Carpeta donde se guarda la última copia buena de cada lista (ya verificada) para
	// arrancar y seguir sin red; vacía, solo en memoria.
	Carpeta string
	// Cliente con el que se baja: el portero de Sytue Office, o el de una prueba. nil,
	// uno propio con su tiempo. Los topes de [externo.BajarCon] valen siempre.
	Cliente *http.Client
	// Ahora es el reloj; nil, time.Now.
	Ahora func() time.Time
	// Topes; cero, los de por omisión.
	MaxLOTL, MaxTSL       int64
	MaxPaises, MaxPivotes int
	// Tiempo es lo más que dura una actualización entera.
	Tiempo time.Duration
	// Refresco es cada cuánto se renueva la copia (antes, si alguna lista dice que
	// caduca antes); Reintento, cada cuánto se vuelve a probar tras un fallo.
	Refresco, Reintento time.Duration
}

// Almacen guarda la copia en uso de la lista y la renueva.
type Almacen struct {
	o      Opciones
	actual atomic.Pointer[Instantanea]
	mu     sync.Mutex // una renovación a la vez
	cache  *cache
}

// Nuevo prepara un almacén vacío: no baja nada hasta [Almacen.Actualizar] o
// [Almacen.Mantener], ni lee el disco hasta [Almacen.Cargar].
func Nuevo(o Opciones) (*Almacen, error) {
	if len(o.Anclas) == 0 {
		return nil, errors.New("listaconfianza: hacen falta los certificados de firma de la LOTL (los del Diario Oficial de la UE)")
	}
	if o.URL == "" {
		o.URL = URLDeLaUE
	}
	if o.Ahora == nil {
		o.Ahora = time.Now
	}
	if o.Cliente == nil {
		o.Cliente = &http.Client{Timeout: tiempoBajada}
	}
	o.MaxLOTL = cmpOr(o.MaxLOTL, maxLOTL)
	o.MaxTSL = cmpOr(o.MaxTSL, maxTSL)
	o.MaxPaises = cmpOr(o.MaxPaises, maxPaises)
	o.MaxPivotes = cmpOr(o.MaxPivotes, maxPivotes)
	o.Tiempo = cmpOr(o.Tiempo, tiempoRonda)
	o.Refresco = cmpOr(o.Refresco, refresco)
	o.Reintento = cmpOr(o.Reintento, reintento)
	a := &Almacen{o: o}
	if o.Carpeta != "" {
		c, err := abrirCache(o.Carpeta)
		if err != nil {
			return nil, err
		}
		a.cache = c
	}
	return a, nil
}

func cmpOr[T int | int64 | time.Duration](v, def T) T {
	if v > 0 {
		return v
	}
	return def
}

// Actual es la copia en uso, o nil si todavía no hay ninguna.
func (a *Almacen) Actual() *Instantanea {
	if a == nil {
		return nil
	}
	return a.actual.Load()
}

// Cargar pone en uso la última copia guardada en la carpeta, verificándola otra vez
// entera con las anclas (lo que hay en el disco también se puede tocar). No sale a la
// red. Si ya hay una copia en uso, no la cambia.
func (a *Almacen) Cargar(ctx context.Context) error {
	if a.cache == nil {
		return errors.New("listaconfianza: no hay carpeta de donde cargar")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.actual.Load() != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, a.o.Tiempo)
	defer cancel()
	i, err := a.construir(ctx, false)
	if err != nil {
		return err
	}
	a.actual.Store(i)
	return nil
}

// Actualizar baja la LOTL y las listas nacionales, las verifica y, si la LOTL vale,
// pone la nueva copia en uso. Lo que no llegue o no se pueda verificar se toma de la
// última copia buena guardada, y lo dice ([Pais.DeCache]). Solo falla si no hay LOTL
// que valga; un país que se queda fuera va en su [Pais.Error].
func (a *Almacen) Actualizar(ctx context.Context) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, a.o.Tiempo)
	defer cancel()
	i, err := a.construir(ctx, true)
	if err != nil {
		return err
	}
	a.actual.Store(i)
	return nil
}

// Mantener carga la copia guardada (si no hay ninguna en uso) y la renueva hasta que
// se cancele el contexto: cada [Opciones.Refresco], antes si alguna lista caduca antes
// (NextUpdate), y cada [Opciones.Reintento] tras un fallo. Tras cada intento llama a
// informar, si no es nil, con la copia en uso y el fallo.
func (a *Almacen) Mantener(ctx context.Context, informar func(*Instantanea, error)) {
	if a.cache != nil && a.Actual() == nil {
		_ = a.Cargar(ctx)
	}
	for {
		err := a.Actualizar(ctx)
		if ctx.Err() != nil {
			return
		}
		if informar != nil {
			informar(a.Actual(), err)
		}
		espera := a.o.Refresco
		if err != nil {
			espera = a.o.Reintento
		}
		if p := a.Actual().proxima(a.o.Ahora()); !p.IsZero() && p.Before(a.o.Ahora().Add(espera)) {
			espera = p.Sub(a.o.Ahora())
		}
		espera = max(espera, esperaMinima)
		t := time.NewTimer(espera)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
	}
}

// proxima es la primera fecha futura en que alguna de las listas dice que caduca.
func (i *Instantanea) proxima(ahora time.Time) time.Time {
	if i == nil {
		return time.Time{}
	}
	var p time.Time
	anotar := func(t time.Time) {
		if t.After(ahora) && (p.IsZero() || t.Before(p)) {
			p = t
		}
	}
	anotar(i.Siguiente)
	for _, pa := range i.Paises {
		anotar(pa.Siguiente)
	}
	return p
}

// ronda es una renovación: de la red y, lo que falle, del disco; o solo del disco.
type ronda struct {
	a      *Almacen
	red    bool
	ahora  time.Time
	previa *Instantanea

	mu     sync.Mutex
	usadas map[string]bool
}

// copia es de dónde salió una lista.
type copia struct {
	obtenida time.Time
	deCache  bool
}

func (a *Almacen) construir(ctx context.Context, red bool) (*Instantanea, error) {
	r := &ronda{a: a, red: red, ahora: a.o.Ahora(), previa: a.actual.Load(), usadas: map[string]bool{}}
	var lotl *lista
	cop, err := r.conseguir(ctx, a.o.URL, a.o.MaxLOTL, func(b []byte, deCache bool) error {
		l, err := r.verificarLOTL(ctx, b)
		if err != nil {
			return err
		}
		if !deCache && r.previa != nil && l.emitida.Before(r.previa.Emitida) {
			return fmt.Errorf("listaconfianza: la LOTL recibida (%s) es más antigua que la que ya se usa (%s)",
				l.emitida.Format(time.DateOnly), r.previa.Emitida.Format(time.DateOnly))
		}
		lotl = l
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("listaconfianza: la LOTL no vale: %w", err)
	}

	punteros := r.punterosDePaises(lotl)
	paises := make([]Pais, len(punteros))
	servicios := make([][]*Servicio, len(punteros))
	turno := make(chan struct{}, enParalelo)
	var wg sync.WaitGroup
	for n, p := range punteros {
		paises[n] = Pais{Codigo: p.territorio, URL: p.url}
		wg.Go(func() {
			turno <- struct{}{}
			defer func() { <-turno }()
			servicios[n] = r.pais(ctx, p, &paises[n])
		})
	}
	wg.Wait()

	var todos []*Servicio
	for _, s := range servicios {
		todos = append(todos, s...)
	}
	i := nuevaInstantanea(todos)
	i.Obtenida, i.DeCache = cop.obtenida, cop.deCache
	i.Emitida, i.Siguiente = lotl.emitida, lotl.siguiente
	i.Paises = paises
	if r.red {
		r.a.cache.podar(r.usadas)
	}
	return i, nil
}

// punterosDePaises son los punteros de la LOTL a la lista en XML de cada país: uno por
// territorio, sin el de la propia LOTL y con el tope de países.
func (r *ronda) punterosDePaises(lotl *lista) []puntero {
	var out []puntero
	vistos := map[string]bool{}
	for _, p := range lotl.punteros {
		if p.esLOTL() || !p.esXML() || p.territorio == "" || vistos[p.territorio] {
			continue
		}
		if len(out) >= r.a.o.MaxPaises {
			break
		}
		vistos[p.territorio] = true
		out = append(out, p)
	}
	return out
}

// pais baja, verifica y lee la lista nacional de un puntero, y apunta en `pa` lo que
// pasó.
func (r *ronda) pais(ctx context.Context, p puntero, pa *Pais) []*Servicio {
	if len(p.certs) == 0 {
		pa.Error = "la LOTL no da certificados con los que comprobar esta lista"
		return nil
	}
	anterior := r.previa.paisDe(p.territorio)
	var l *lista
	cop, err := r.conseguir(ctx, p.url, r.a.o.MaxTSL, func(b []byte, deCache bool) error {
		f, err := verificarFirma(b, p.certs, r.ahora.Add(margenFuturo))
		if err != nil {
			return err
		}
		x, err := leerLista(f.xml)
		if err != nil {
			return err
		}
		switch {
		case !x.emitida.Equal(f.hora):
			return errors.New("listaconfianza: la fecha de emisión firmada no es la que se leyó")
		case x.territorio != p.territorio:
			return fmt.Errorf("listaconfianza: la lista es de %q y la LOTL la da para %q", x.territorio, p.territorio)
		case !deCache && anterior != nil && x.emitida.Before(anterior.Emitida):
			return fmt.Errorf("listaconfianza: la lista recibida (%s) es más antigua que la que ya se usa (%s)",
				x.emitida.Format(time.DateOnly), anterior.Emitida.Format(time.DateOnly))
		}
		l = x
		return nil
	})
	if err != nil {
		pa.Error = err.Error()
		return nil
	}
	pa.Obtenida, pa.DeCache = cop.obtenida, cop.deCache
	pa.Emitida, pa.Siguiente = l.emitida, l.siguiente
	s := l.servicios(pa)
	pa.Servicios = len(s)
	return s
}

func (i *Instantanea) paisDe(codigo string) *Pais {
	if i == nil {
		return nil
	}
	for n := range i.Paises {
		if i.Paises[n].Codigo == codigo && i.Paises[n].Error == "" {
			return &i.Paises[n]
		}
	}
	return nil
}

// verificarLOTL comprueba la firma de la LOTL con las anclas; si no cuadra, prueba a
// llegar a los certificados de ahora por los pivotes que enlaza la propia lista.
func (r *ronda) verificarLOTL(ctx context.Context, b []byte) (*lista, error) {
	limite := r.ahora.Add(margenFuturo)
	f, err := verificarFirma(b, r.a.o.Anclas, limite)
	if errors.Is(err, ErrFirma) {
		certs, errP := r.porPivotes(ctx, b, limite)
		if errP != nil {
			return nil, fmt.Errorf("%w; ni por los pivotes: %w", err, errP)
		}
		f, err = verificarFirma(b, certs, limite)
	}
	if err != nil {
		return nil, err
	}
	l, err := leerLista(f.xml)
	if err != nil {
		return nil, err
	}
	if !l.emitida.Equal(f.hora) {
		return nil, errors.New("listaconfianza: la fecha de emisión firmada no es la que se leyó")
	}
	if l.tipo != tipoLOTL {
		return nil, errors.New("listaconfianza: no es la lista de las listas de la UE")
	}
	return l, nil
}

// porPivotes sigue la cadena de LOTL «pivote» (Decisión de Ejecución (UE) 2015/1505,
// art. 4): cuando la Comisión cambia los certificados de firma, publica una LOTL
// firmada con los anteriores que da los nuevos en su puntero a sí misma, y la enlaza
// en SchemeInformationURI. Las que cuentan son las enlazadas ANTES de la primera
// publicación en el Diario Oficial (eur-lex), que es de cuando son las anclas; se
// recorren de la más antigua a la más reciente, cada una comprobada con los
// certificados que dio la anterior. Las direcciones se leen de la lista aún sin
// verificar, pero no importa: cada pivote se verifica, y al final la propia LOTL.
func (r *ronda) porPivotes(ctx context.Context, b []byte, limite time.Time) ([]*x509.Certificate, error) {
	sinVerificar, err := leerLista(b)
	if err != nil {
		return nil, err
	}
	var urls []string
	for _, u := range sinVerificar.uris {
		if strings.Contains(strings.ToLower(u), "eur-lex.europa.eu") {
			break
		}
		if strings.HasSuffix(strings.ToLower(u), ".xml") && u != r.a.o.URL {
			urls = append(urls, u)
		}
	}
	switch {
	case len(urls) == 0:
		return nil, errors.New("la lista no enlaza pivotes")
	case len(urls) > r.a.o.MaxPivotes:
		return nil, fmt.Errorf("la lista enlaza %d pivotes y el tope es %d", len(urls), r.a.o.MaxPivotes)
	}
	certs := r.a.o.Anclas
	for _, url := range slices.Backward(urls) {
		var siguientes []*x509.Certificate
		_, err := r.conseguir(ctx, url, r.a.o.MaxLOTL, func(pb []byte, _ bool) error {
			f, err := verificarFirma(pb, certs, limite)
			if err != nil {
				return err
			}
			pl, err := leerLista(f.xml)
			if err != nil {
				return err
			}
			for _, p := range pl.punteros {
				if p.esLOTL() && len(p.certs) > 0 {
					siguientes = p.certs
					return nil
				}
			}
			return errors.New("el pivote no da los certificados de la LOTL")
		})
		if err != nil {
			return nil, fmt.Errorf("el pivote %s: %w", url, err)
		}
		certs = siguientes
	}
	return certs, nil
}

// conseguir trae una lista y se la pasa a `usar`, que la verifica y la lee. Primero de
// la red (en una ronda con red); si no llega o no vale, la última copia buena del
// disco. Solo se guarda en el disco lo que `usar` dio por bueno.
func (r *ronda) conseguir(ctx context.Context, url string, tope int64, usar func(b []byte, deCache bool) error) (copia, error) {
	r.mu.Lock()
	r.usadas[url] = true
	r.mu.Unlock()
	var fallo error
	if r.red {
		b, _, err := externo.BajarCon(ctx, r.a.o.Cliente, url, tope)
		if err == nil {
			err = usar(b, false)
		}
		if err == nil {
			ahora := r.a.o.Ahora()
			r.a.cache.guardar(url, b, ahora)
			return copia{obtenida: ahora}, nil
		}
		fallo = err
	}
	if b, obtenida, ok := r.a.cache.leer(url, tope); ok {
		err := usar(b, true)
		if err == nil {
			return copia{obtenida: obtenida, deCache: true}, nil
		}
		if fallo == nil {
			fallo = err
		}
	}
	if fallo == nil {
		fallo = errors.New("no hay copia guardada")
	}
	return copia{}, fallo
}

// ----- La carpeta de copias -----

// cache guarda la última copia buena de cada lista: un fichero por dirección y un
// índice con de cuándo es cada una.
type cache struct {
	dir    string
	mu     sync.Mutex
	indice map[string]entrada
}

type entrada struct {
	Archivo  string    `json:"archivo"`
	Obtenida time.Time `json:"obtenida"`
}

func abrirCache(dir string) (*cache, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("listaconfianza: la carpeta de copias: %w", err)
	}
	c := &cache{dir: dir, indice: map[string]entrada{}}
	if b, err := os.ReadFile(filepath.Join(dir, ficheroIndice)); err == nil {
		// Un índice ilegible es como no tenerlo: las copias se vuelven a bajar.
		_ = json.Unmarshal(b, &c.indice)
	}
	return c, nil
}

func nombreDe(url string) string {
	h := sha256.Sum256([]byte(url))
	return hex.EncodeToString(h[:]) + ".xml"
}

func (c *cache) leer(url string, tope int64) ([]byte, time.Time, bool) {
	if c == nil {
		return nil, time.Time{}, false
	}
	c.mu.Lock()
	e, ok := c.indice[url]
	c.mu.Unlock()
	if !ok || e.Archivo != nombreDe(url) {
		return nil, time.Time{}, false
	}
	ruta := filepath.Join(c.dir, e.Archivo)
	if st, err := os.Stat(ruta); err != nil || st.Size() > tope {
		return nil, time.Time{}, false
	}
	b, err := os.ReadFile(ruta)
	if err != nil {
		return nil, time.Time{}, false
	}
	return b, e.Obtenida, true
}

// guardar escribe la copia y el índice sin dejar nunca un fichero a medias: primero a
// uno temporal y luego se renombra. Un fallo del disco no para nada: la copia en
// memoria sigue valiendo.
func (c *cache) guardar(url string, b []byte, obtenida time.Time) {
	if c == nil {
		return
	}
	nombre := nombreDe(url)
	if escribir(filepath.Join(c.dir, nombre), b) != nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.indice[url] = entrada{Archivo: nombre, Obtenida: obtenida}
	c.escribirIndice()
}

// podar borra las copias de las direcciones que ya no se usan (un país que salió de la
// LOTL, un pivote viejo).
func (c *cache) podar(usadas map[string]bool) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cambio := false
	for url, e := range c.indice {
		if !usadas[url] {
			_ = os.Remove(filepath.Join(c.dir, e.Archivo))
			delete(c.indice, url)
			cambio = true
		}
	}
	if cambio {
		c.escribirIndice()
	}
}

func (c *cache) escribirIndice() {
	if b, err := json.Marshal(c.indice); err == nil {
		_ = escribir(filepath.Join(c.dir, ficheroIndice), b)
	}
}

func escribir(ruta string, b []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(ruta), ".tmp-*")
	if err != nil {
		return err
	}
	_, err = tmp.Write(b)
	if errC := tmp.Close(); err == nil {
		err = errC
	}
	if err == nil {
		err = os.Rename(tmp.Name(), ruta)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}
