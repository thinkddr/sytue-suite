// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// nodoMemoria es una carpeta o un fichero de driveMemoria.
type nodoMemoria struct {
	id, padre, nombre string
	carpeta, borrado  bool
	versiones         []string
	favorito          bool
}

// driveMemoria es un Drive de verdad en memoria: lo que hace una pantalla se comprueba en
// lo que queda, no en qué peticiones mandó.
type driveMemoria struct {
	mu    sync.Mutex
	nodos []*nodoMemoria
	sigue int
	// antesDe se llama con cada petición, sin el cerrojo: para meter un cambio de otra
	// persona o cortar a mitad.
	antesDe func(metodo, ruta string)
	// falla dice con qué estado se rechaza la subida de ese nombre: 0, con ninguno; -1, se
	// corta la conexión.
	falla func(nombre string) int
	// sinCarpetas responde 409 a crear una carpeta: hay un fichero con su nombre.
	sinCarpetas bool
}

func nuevoDriveMemoria(nodos ...*nodoMemoria) *driveMemoria {
	return &driveMemoria{nodos: append([]*nodoMemoria{{id: "raiz", carpeta: true}}, nodos...)}
}

func carpetaMem(id, padre, nombre string) *nodoMemoria {
	return &nodoMemoria{id: id, padre: padre, nombre: nombre, carpeta: true}
}

func ficheroMem(id, padre, nombre, contenido string) *nodoMemoria {
	return &nodoMemoria{id: id, padre: padre, nombre: nombre, versiones: []string{contenido}}
}

func (d *driveMemoria) nodo(id string) *nodoMemoria {
	for _, n := range d.nodos {
		if n.id == id {
			return n
		}
	}
	return nil
}

// con hace algo con un nodo como lo haría otra persona.
func (d *driveMemoria) con(id string, f func(*nodoMemoria)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	f(d.nodo(id))
}

// arbol es lo que hay a la vista, «ruta=contenido» por orden.
func (d *driveMemoria) arbol() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []string
	var baja func(padre, ruta string)
	baja = func(padre, ruta string) {
		for _, n := range d.nodos {
			if n.padre != padre || n.borrado || n.id == "raiz" {
				continue
			}
			if n.carpeta {
				out = append(out, ruta+n.nombre+"/")
				baja(n.id, ruta+n.nombre+"/")
				continue
			}
			out = append(out, ruta+n.nombre+"="+n.versiones[len(n.versiones)-1])
		}
	}
	baja("raiz", "")
	slices.Sort(out)
	return out
}

func (d *driveMemoria) json(n *nodoMemoria) map[string]any {
	hoy := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	m := map[string]any{"id": n.id, "name": n.nombre, "created_at": hoy, "updated_at": hoy}
	if n.borrado {
		m["deleted_at"] = hoy
	}
	if n.carpeta {
		if n.id == "raiz" {
			m["is_root"] = true
		} else {
			m["parent_id"] = n.padre
		}
		return m
	}
	c := n.versiones[len(n.versiones)-1]
	suma := sha256.Sum256([]byte(c))
	m["folder_id"], m["size_bytes"], m["version"], m["checksum"] = n.padre, len(c), len(n.versiones), hex.EncodeToString(suma[:])
	return m
}

func (d *driveMemoria) servidor(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if d.antesDe != nil {
			d.antesDe(r.Method, r.URL.Path)
		}
		cuerpo, err := io.ReadAll(r.Body)
		if err != nil {
			return // se cortó la subida: no queda nada
		}
		// `falla`, lo último: la prueba la cambia entre subidas, mientras la lista se recarga.
		if r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/files") && d.falla != nil {
			if estado := d.falla(r.URL.Query().Get("name")); estado > 0 {
				w.WriteHeader(estado)
				return
			} else if estado < 0 {
				panic(http.ErrAbortHandler)
			}
		}
		d.mu.Lock()
		defer d.mu.Unlock()
		d.atender(w, r, strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/"), cuerpo)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (d *driveMemoria) atender(w http.ResponseWriter, r *http.Request, p []string, cuerpo []byte) {
	dar := func(x any) { _ = json.NewEncoder(w).Encode(x) }
	var datos map[string]any
	_ = json.Unmarshal(cuerpo, &datos)
	texto := func(k string) string { s, _ := datos[k].(string); return s }
	lista := func(si func(*nodoMemoria) bool) map[string]any {
		carpetas, ficheros := []any{}, []any{}
		for _, n := range d.nodos {
			switch {
			case n.id == "raiz" || !si(n):
			case n.carpeta:
				carpetas = append(carpetas, d.json(n))
			default:
				ficheros = append(ficheros, d.json(n))
			}
		}
		return map[string]any{"folders": carpetas, "files": ficheros}
	}
	switch {
	case p[0] == "search": // como el de la bóveda, corta a los 50
		q := strings.ToLower(texto("q"))
		if v, err := url.ParseQuery(string(cuerpo)); q == "" && err == nil {
			q = strings.ToLower(v.Get("q") + r.URL.Query().Get("q"))
		}
		hallados := []any{}
		for _, n := range d.nodos {
			if n.id == "raiz" || n.borrado || !strings.Contains(strings.ToLower(n.nombre), q) || len(hallados) == topeBusqueda {
				continue
			}
			m := d.json(n)
			m["is_directory"], m["path"] = n.carpeta, "/"+n.nombre
			if n.padre != "raiz" {
				m["path"] = "/" + d.nodo(n.padre).nombre + "/" + n.nombre
			}
			hallados = append(hallados, m)
		}
		dar(map[string]any{"files": hallados})
		return
	case p[0] == "trash":
		dar(lista(func(n *nodoMemoria) bool { return n.borrado }))
		return
	case p[0] == "favorites" && r.Method == http.MethodPost:
		id := texto("file_id") + texto("folder_id")
		d.nodo(id).favorito, _ = datos["favorite"].(bool)
		w.WriteHeader(http.StatusNoContent)
		return
	case p[0] == "folders" && len(p) == 1 && d.sinCarpetas:
		w.WriteHeader(http.StatusConflict)
		return
	case p[0] == "folders" && len(p) == 1:
		d.sigue++
		n := carpetaMem(fmt.Sprint("n", d.sigue), texto("parent_id"), texto("name"))
		d.nodos = append(d.nodos, n)
		dar(d.json(n))
		return
	case len(p) < 2 || (p[0] != "folders" && p[0] != "files"):
		w.WriteHeader(http.StatusNotFound)
		return
	case p[1] == "root":
		dar(d.json(d.nodos[0]))
		return
	}
	n := d.nodo(p[1])
	if n == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	resto := strings.Join(p[2:], "/")
	switch {
	case resto == "children":
		dar(lista(func(x *nodoMemoria) bool { return x.padre == n.id && !x.borrado }))
	case resto == "files": // subir: el mismo nombre es una versión nueva
		nombre := r.URL.Query().Get("name")
		for _, x := range d.nodos {
			if x.padre == n.id && x.nombre == nombre && !x.borrado && !x.carpeta {
				x.versiones = append(x.versiones, string(cuerpo))
				dar(d.json(x))
				return
			}
		}
		d.sigue++
		x := ficheroMem(fmt.Sprint("n", d.sigue), n.id, nombre, string(cuerpo))
		d.nodos = append(d.nodos, x)
		dar(d.json(x))
	case resto == "content":
		_, _ = io.WriteString(w, n.versiones[len(n.versiones)-1])
	case resto == "versions":
		vs := []any{}
		for i := len(n.versiones); i > 0; i-- {
			vs = append(vs, map[string]any{"version": i, "size_bytes": len(n.versiones[i-1]), "is_current": i == len(n.versiones)})
		}
		dar(map[string]any{"versions": vs})
	case strings.HasPrefix(resto, "versions/"):
		var i int
		_, _ = fmt.Sscanf(resto, "versions/%d/content", &i)
		_, _ = io.WriteString(w, n.versiones[i-1])
	case resto == "shares":
		dar(map[string]any{"shares": []any{}})
	case resto == "restore":
		n.borrado = false
		if x := d.nodo(n.padre); x.borrado { // como la bóveda: sin su carpeta, a la raíz
			n.padre = "raiz"
		}
		w.WriteHeader(http.StatusNoContent)
	case resto != "":
		w.WriteHeader(http.StatusNotFound)
	case r.Method == http.MethodDelete:
		n.borrado = true
		w.WriteHeader(http.StatusNoContent)
	case r.Method == http.MethodPatch:
		if s := texto("name"); s != "" {
			n.nombre = s
		}
		if s := texto("new_parent_id") + texto("new_folder_id"); s != "" {
			n.padre = s
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		dar(d.json(n))
	}
}

// pantallaCon es la pantalla sobre ese Drive, con su carpeta raíz ya cargada.
func pantallaCon(t *testing.T, d *driveMemoria) *Pantalla {
	t.Helper()
	p := pantallaDePrueba(t, d.servidor(t))
	p.dentro = true
	p.explor.Ventana, p.papelera.Ventana = 1280, 1280
	p.cargarCarpeta("")
	if p.explor.Fase != Exito && p.explor.Fase != Vacia {
		t.Fatalf("la carpeta no carga: %v", p.explor.Fase)
	}
	return p
}

func (p *Pantalla) elementoDePrueba(t *testing.T, id string) Elemento {
	t.Helper()
	for _, el := range p.explor.Elementos {
		if el.ID == id {
			return el
		}
	}
	t.Fatalf("no está %q", id)
	return Elemento{}
}

func igualArbol(t *testing.T, d *driveMemoria, quiero ...string) {
	t.Helper()
	slices.Sort(quiero)
	if got := d.arbol(); !slices.Equal(got, quiero) {
		t.Errorf("queda\n%q\ny quiero\n%q", got, quiero)
	}
}

// Deshacer devuelve lo movido, y lo que otra persona tocó después se queda como lo dejó.
func TestDeshacerMoverNoPisaLoQueCambioOtro(t *testing.T) {
	d := nuevoDriveMemoria(carpetaMem("c", "raiz", "Destino"), ficheroMem("a", "raiz", "a.txt", "A"), ficheroMem("b", "raiz", "b.txt", "B"))
	p := pantallaCon(t, d)
	p.moverVarios([]Elemento{p.elementoDePrueba(t, "a"), p.elementoDePrueba(t, "b")}, "c", func(n int) string { return fmt.Sprint("movidos ", n) })
	igualArbol(t, d, "Destino/", "Destino/a.txt=A", "Destino/b.txt=B")
	aviso := ultimoAviso(p)
	if aviso.Titulo != "movidos 2" || aviso.AlPulsarAccion == nil {
		t.Fatalf("mover no ofrece deshacer: %q", aviso.Titulo)
	}
	// Otra persona saca b de ahí a otro sitio antes de que se deshaga.
	d.con("b", func(n *nodoMemoria) { n.padre = "raiz"; n.nombre = "suyo.txt" })
	aviso.AlPulsarAccion()
	igualArbol(t, d, "Destino/", "a.txt=A", "suyo.txt=B")
	if got := ultimoAviso(p).Titulo; got != p.tr.T("files.undo.partial", map[string]any{"count": 1}) {
		t.Errorf("el aviso dice %q", got)
	}
}

// Un lote que se para deja hecho lo hecho, dice cuántos no llegaron y no sigue.
func TestUnLoteSePara(t *testing.T) {
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "a.txt", "A"), ficheroMem("b", "raiz", "b.txt", "B"), ficheroMem("c", "raiz", "c.txt", "C"))
	p := pantallaCon(t, d)
	d.antesDe = func(metodo, _ string) {
		if metodo == http.MethodDelete {
			p.explor.Subida.Cancelar()
		}
	}
	p.mandarAPapelera(slices.Clone(p.explor.Elementos))
	if got := len(d.arbol()); got != 2 {
		t.Errorf("quedan %d y quiero 2", got)
	}
	aviso := ultimoAviso(p)
	if !strings.Contains(aviso.Descripcion+aviso.Titulo, p.tr.T("files.batch.stopped", map[string]any{"count": 2})) {
		t.Errorf("no dice que se paró: %q %q", aviso.Titulo, aviso.Descripcion)
	}
	if p.explor.Subida != nil {
		t.Error("la franja se queda puesta")
	}
	aviso.AlPulsarAccion() // Deshacer
	if got := len(d.arbol()); got != 3 {
		t.Errorf("tras deshacer quedan %d", got)
	}
}

// pulsarEn espera a que haya un diálogo con ese botón y lo pulsa.
func pulsarEn(t *testing.T, p *Pantalla, rotulo string) {
	t.Helper()
	for range 400 {
		esperar()
		if top := p.win.Canvas().Overlays().Top(); top != nil {
			if b := botonCon(top, rotulo); b != nil {
				test.Tap(b)
				return
			}
		}
	}
	t.Fatalf("no sale ningún diálogo con «%s»", rotulo)
}

// Subir con un nombre que ya está pregunta: no sustituye sin elegirlo.
func TestSubirConUnNombreQueYaEstaPregunta(t *testing.T) {
	for _, c := range []struct {
		clave  string
		quiero []string
	}{
		{"files.repeated.skip", []string{"a.txt=vieja", "b.txt=B"}},
		{"files.repeated.both", []string{"a.txt=vieja", "a (2).txt=nueva", "b.txt=B"}},
		{"files.repeated.version", []string{"a.txt=nueva", "b.txt=B"}},
	} {
		d := nuevoDriveMemoria(ficheroMem("a", "raiz", "a.txt", "vieja"))
		p := pantallaCon(t, d)
		entrada := func(nombre, s string) Entrada {
			return Entrada{Nombre: nombre, Tamano: int64(len(s)), Flujo: io.NopCloser(strings.NewReader(s))}
		}
		fin := make(chan error, 1)
		go func() {
			entradas, err := p.decidirRepetidos("", []Entrada{entrada("a.txt", "nueva"), entrada("b.txt", "B")})
			if err == nil {
				err = SubirArbol(t.Context(), p.svc, "", entradas, NuevoProgreso(0)).Err
			}
			fin <- err
		}()
		pulsarEn(t, p, p.tr.T(c.clave, nil))
		if err := <-fin; err != nil {
			t.Fatal(err)
		}
		igualArbol(t, d, c.quiero...)
		if c.clave == "files.repeated.version" {
			d.con("a", func(n *nodoMemoria) {
				if len(n.versiones) != 2 || n.versiones[0] != "vieja" {
					t.Errorf("la versión anterior se pierde: %q", n.versiones)
				}
			})
		}
	}
}

// Cancelar una subida no deja un fichero a medias ni sigue con los demás.
func TestCancelarUnaSubidaNoDejaNadaAMedias(t *testing.T) {
	d := nuevoDriveMemoria()
	p := pantallaCon(t, d)
	// El segundo se corta mientras se lee.
	cortado := &lectorQueCorta{cortar: func() { p.explor.Subida.Cancelar() }}
	p.subirYa("", []Entrada{
		{Nombre: "uno.txt", Tamano: 1, Flujo: io.NopCloser(strings.NewReader("1"))},
		{Nombre: "dos.txt", Tamano: 100, Flujo: cortado},
		{Nombre: "tres.txt", Tamano: 1, Flujo: io.NopCloser(strings.NewReader("3"))},
	})
	igualArbol(t, d, "uno.txt=1")
	if got := ultimoAviso(p); got.Titulo != p.tr.T("files.upload.canceled", map[string]any{"count": 1}) || got.Tono != ui.AvisoInfo {
		t.Errorf("cancelar dice %q", got.Titulo)
	}
}

type lectorQueCorta struct {
	cortar func()
	leido  bool
}

func (l *lectorQueCorta) Read(b []byte) (int, error) {
	if !l.leido {
		l.leido = true
		return copy(b, "a medias"), nil
	}
	l.cortar()
	time.Sleep(20 * time.Millisecond)
	return 0, errors.New("cortado")
}

func (l *lectorQueCorta) Close() error { return nil }

// Una carpeta se copia entera donde el servicio no sabe, y si algo falla la copia a medias
// va a la papelera.
func TestCopiarUnaCarpetaEnteraONada(t *testing.T) {
	nodos := func() []*nodoMemoria {
		return []*nodoMemoria{
			carpetaMem("c", "raiz", "Viaje"), ficheroMem("a", "c", "a.txt", "A"),
			carpetaMem("s", "c", "Fotos"), ficheroMem("b", "s", "b.txt", "B"),
		}
	}
	d := nuevoDriveMemoria(nodos()...)
	p := pantallaCon(t, d)
	if err := p.copiarArbol(t.Context(), p.elementoDePrueba(t, "c"), NuevoProgreso(0)); err != nil {
		t.Fatal(err)
	}
	copia := p.tr.T("files.copy.name", map[string]any{"name": "Viaje"})
	igualArbol(t, d, "Viaje/", "Viaje/a.txt=A", "Viaje/Fotos/", "Viaje/Fotos/b.txt=B",
		copia+"/", copia+"/a.txt=A", copia+"/Fotos/", copia+"/Fotos/b.txt=B")

	d = nuevoDriveMemoria(nodos()...)
	p = pantallaCon(t, d)
	ctx, cortar := context.WithCancel(t.Context())
	d.antesDe = func(_, ruta string) {
		if strings.HasSuffix(ruta, "/b/content") {
			cortar()
		}
	}
	if err := p.copiarArbol(ctx, p.elementoDePrueba(t, "c"), NuevoProgreso(0)); err == nil {
		t.Error("una copia cortada dice que salió bien")
	}
	igualArbol(t, d, "Viaje/", "Viaje/a.txt=A", "Viaje/Fotos/", "Viaje/Fotos/b.txt=B")
}

// Renombrar varios enseña cómo quedan, no deja aplicar un choque y se deshace.
func TestRenombrarVariosDesdeSuDialogo(t *testing.T) {
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "IMG_1.jpg", "A"), ficheroMem("b", "raiz", "IMG_2.jpg", "B"), ficheroMem("x", "raiz", "Playa_2.jpg", "X"))
	p := pantallaCon(t, d)
	sel := []Elemento{p.elementoDePrueba(t, "a"), p.elementoDePrueba(t, "b")}
	r := p.dialogoRenombrarVarios(sel, p.explor.Elementos)
	r.d.Mostrar(p.win.Canvas())
	r.buscar.PonerTexto("IMG")
	r.por.PonerTexto("Playa")
	r.calcular()
	if !r.aplicar.Inerte {
		t.Fatal("deja aplicar un nombre que ya está")
	}
	r.enviar()
	igualArbol(t, d, "IMG_1.jpg=A", "IMG_2.jpg=B", "Playa_2.jpg=X")
	r.por.PonerTexto("Monte")
	r.calcular()
	if r.aplicar.Inerte {
		t.Fatal("no deja aplicar unos nombres libres")
	}
	r.enviar()
	igualArbol(t, d, "Monte_1.jpg=A", "Monte_2.jpg=B", "Playa_2.jpg=X")
	ultimoAviso(p).AlPulsarAccion()
	igualArbol(t, d, "IMG_1.jpg=A", "IMG_2.jpg=B", "Playa_2.jpg=X")
}

// Los filtros afinan lo encontrado; y si el servicio cortó la lista, buscan en el árbol
// entero en vez de decir «nada» de algo que está.
func TestAfinarLaBusqueda(t *testing.T) {
	d := nuevoDriveMemoria(carpetaMem("c", "raiz", "C"), ficheroMem("a", "raiz", "informe a.txt", "A"), ficheroMem("b", "c", "informe b.txt", "B"))
	p := pantallaCon(t, d)
	buscar := func(p *Pantalla) {
		p.explor.Consulta = "informe"
		p.ejecutarBusqueda("informe")
		esperar()
	}
	buscar(p)
	if n := len(p.explor.Visibles()); n != 2 {
		t.Fatalf("encuentra %d", n)
	}
	p.afinarBusqueda(FiltroBusqueda{Tamano: "grande"})
	if n := len(p.explor.Visibles()); n != 0 {
		t.Errorf("de más de 100 MB salen %d", n)
	}
	p.afinarBusqueda(FiltroBusqueda{})
	if n := len(p.explor.Visibles()); n != 2 {
		t.Errorf("sin filtros salen %d", n)
	}
	p.explor.RutaAqui = "/C"
	p.afinarBusqueda(FiltroBusqueda{Aqui: true})
	if vis := p.explor.Visibles(); len(vis) != 1 || vis[0].ID != "b" {
		t.Errorf("en esta carpeta salen %+v", vis)
	}

	nodos := append(make([]*nodoMemoria, 0, 62), carpetaMem("c", "raiz", "C"))
	for i := range 60 {
		nodos = append(nodos, ficheroMem(fmt.Sprint("x", i), "raiz", fmt.Sprintf("informe %d.txt", i), "x"))
	}
	p = pantallaCon(t, nuevoDriveMemoria(append(nodos, ficheroMem("z", "c", "informe último.txt", "z"))...))
	buscar(p)
	if n := len(p.explor.Elementos); n != topeBusqueda {
		t.Fatalf("el servicio da %d", n)
	}
	p.explor.RutaAqui = "/C"
	p.afinarBusqueda(FiltroBusqueda{Aqui: true})
	esperar()
	if vis := p.explor.Visibles(); len(vis) != 1 || vis[0].ID != "z" {
		t.Errorf("de lo que cortó el servicio salen %d", len(vis))
	}
}

// La carpeta nueva con la selección la crea y mueve; los favoritos en lote se ponen y,
// si ya lo son todos, se quitan.
func TestCarpetaConLaSeleccionYFavoritosEnLote(t *testing.T) {
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "a.txt", "A"), ficheroMem("b", "raiz", "b.txt", "B"), ficheroMem("c", "raiz", "c.txt", "C"))
	p := pantallaCon(t, d)
	marcar := func() { p.explor.Seleccion["a"], p.explor.Seleccion["b"] = true, true }
	favoritos := func() (n int) {
		for _, x := range d.nodos {
			if x.favorito {
				n++
			}
		}
		return n
	}
	marcar()
	p.favoritosLote()
	if favoritos() != 2 || !p.favoritos["a"] {
		t.Errorf("hay %d favoritos", favoritos())
	}
	marcar()
	p.favoritosLote()
	if favoritos() != 0 {
		t.Errorf("quedan %d favoritos", favoritos())
	}
	marcar()
	p.pedirCarpetaConSeleccion()
	recorrer(p.win.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			e.PonerTexto("Juntos")
		}
	})
	pulsarEn(t, p, p.tr.T("files.create", nil))
	igualArbol(t, d, "Juntos/", "Juntos/a.txt=A", "Juntos/b.txt=B", "c.txt=C")
}

// Los duplicados salen por contenido y no por nombre, de cada grupo siempre queda uno, y
// nada va a la papelera sin preguntar.
func TestLosDuplicadosNoSeBorranSolos(t *testing.T) {
	d := nuevoDriveMemoria(carpetaMem("c", "raiz", "C"), ficheroMem("a", "raiz", "a.txt", "lo mismo"),
		ficheroMem("b", "c", "copia.txt", "lo mismo"), ficheroMem("x", "c", "a.txt", "otra cosa"))
	p := pantallaCon(t, d)
	de := p.pedirEspacio(true)
	if len(de.grupos) != 1 || len(de.grupos[0]) != 2 {
		t.Fatalf("grupos: %+v", de.grupos)
	}
	queda, sobra := de.grupos[0][0], de.grupos[0][1]
	if de.marcados[queda.ID] || !de.casillas[queda.ID].Disabled() || !de.marcados[sobra.ID] {
		t.Errorf("deja marcar todo el grupo: %v", de.marcados)
	}
	antes := d.arbol()
	de.aLaPapelera()
	igualArbol(t, d, antes...)
	pulsarEn(t, p, p.tr.T("files.batch.trashCta", nil))
	esperar()
	quiero := slices.DeleteFunc(slices.Clone(antes), func(s string) bool { return s == strings.TrimPrefix(sobra.Ruta, "/")+"=lo mismo" })
	if len(quiero) != len(antes)-1 {
		t.Fatalf("%q no está en %q", sobra.Ruta, antes)
	}
	igualArbol(t, d, quiero...)
}

// escribirEn pone el texto en el editor como quien lo teclea.
func escribirEn(dt *dialogoTexto, s string) { dt.area.PonerTexto(s); dt.pie() }

// Editar guarda una versión nueva; si alguien cambió el fichero mientras tanto lo dice, no
// lo pisa y ofrece guardar lo escrito como copia.
func TestEditarTextoNoPisaElCambioDeOtro(t *testing.T) {
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "nota.txt", "\ufeffuno\r\ndos"))
	p := pantallaCon(t, d)
	el := p.elementoDePrueba(t, "a")
	dt := p.pedirTexto(el, "")
	if dt.area.Texto() != "uno\ndos" || dt.sucio() {
		t.Fatalf("abre %q (sucio %v)", dt.area.Texto(), dt.sucio())
	}
	escribirEn(dt, "uno\ntres")
	dt.guardar(false)
	d.con("a", func(n *nodoMemoria) {
		if len(n.versiones) != 2 || n.versiones[1] != "\ufeffuno\r\ntres" {
			t.Fatalf("queda %q", n.versiones)
		}
		n.versiones = append(n.versiones, "lo de otra persona") // y ahora lo cambia otro
	})
	escribirEn(dt, "uno\ncuatro")
	dt.guardar(false)
	igualArbol(t, d, "nota.txt=lo de otra persona")
	if !dt.conflicto || dt.area.Texto() != "uno\ncuatro" || botonCon(dt.d, p.tr.T("text.saveCopy", nil)) == nil {
		t.Fatalf("el choque no se dice o se pierde lo escrito: %q", dt.area.Texto())
	}
	test.Tap(botonCon(dt.d, p.tr.T("text.saveCopy", nil)))
	igualArbol(t, d, "nota.txt=lo de otra persona", "nota (2).txt=\ufeffuno\r\ncuatro")
	if dt.sucio() || dt.conflicto {
		t.Error("tras guardar la copia sigue el choque")
	}
}

// Cambiarlo justo mientras se guarda tampoco se pisa donde el servicio no compara: se mira
// antes de escribir. Y cerrar con algo escrito pregunta.
func TestElEditorPreguntaAntesDePerderLoEscrito(t *testing.T) {
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "Sin título.txt", "A"))
	p := pantallaCon(t, d)
	dt := p.pedirTexto(Elemento{}, "pegado")
	if !dt.sucio() {
		t.Error("lo pegado cuenta como guardado")
	}
	dt.guardar(false)
	if dt.problema != "files.renameMany.taken" {
		t.Errorf("con el nombre cogido dice %q", dt.problema)
	}
	igualArbol(t, d, "Sin título.txt=A")
	dt.d.Descartar()
	if !dt.d.Abierto() {
		t.Fatal("cerrar tira lo escrito sin preguntar")
	}
	pulsarEn(t, p, p.tr.T("text.keep", nil))
	dt.nombre.PonerTexto("lista")
	dt.guardar(false)
	igualArbol(t, d, "Sin título.txt=A", "lista.txt=pegado")
	dt.d.Descartar()
	if dt.d.Abierto() {
		t.Error("guardado, cerrar sigue preguntando")
	}
}

func TestPegarTextoAbreElEditorSinGuardar(t *testing.T) {
	d := nuevoDriveMemoria()
	p := pantallaCon(t, d)
	fyne.CurrentApp().Clipboard().SetContent(" ")
	p.pegarComoTexto()
	if p.win.Canvas().Overlays().Top() != nil || ultimoAviso(p).Titulo != p.tr.T("files.paste.empty", nil) {
		t.Error("con el portapapeles vacío abre el editor")
	}
	fyne.CurrentApp().Clipboard().SetContent("una\r\ndos")
	p.pegarComoTexto()
	if len(d.arbol()) != 0 {
		t.Error("pegar guarda sin preguntar")
	}
	hallado := false
	recorrer(p.win.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if a, ok := o.(*ui.AreaTexto); ok && a.Texto() == "una\ndos" {
			hallado = true
		}
	})
	if !hallado {
		t.Error("el editor no trae lo copiado")
	}
}

// El zoom y el giro no salen de sus topes, y la imagen gira de verdad.
func TestZoomYGiroDeUnaImagen(t *testing.T) {
	img := image.NewRGBA(image.Rect(5, 5, 8, 7)) // 3×2, con el origen fuera de (0,0)
	rojo := color.RGBA{R: 255, A: 255}
	img.Set(5, 5, rojo) // arriba a la izquierda
	for cuartos, quiero := range map[int]image.Point{0: {5, 5}, 1: {1, 0}, 2: {2, 1}, 3: {0, 2}} {
		g := girada(img, cuartos)
		if r, _, _, _ := g.At(quiero.X, quiero.Y).RGBA(); r != 0xffff {
			t.Errorf("con %d cuartos el píxel no está en %v", cuartos, quiero)
		}
		if (cuartos%2 == 1) != (g.Bounds().Dx() == 2) {
			t.Errorf("con %d cuartos mide %v", cuartos, g.Bounds())
		}
	}

	jpg := string(jpegDePrueba(t))
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "a.jpg", jpg), ficheroMem("n", "raiz", "n.txt", "N"), ficheroMem("b", "raiz", "b.jpg", jpg))
	p := pantallaCon(t, d)
	vp := p.pasarFotos()
	if vp == nil || len(vp.lista) != 2 || vp.foto == nil || !vp.pase || vp.reloj == nil {
		t.Fatalf("el pase no empieza con las dos fotos: %+v", vp)
	}
	ajustada := vp.foto.medida()
	vp.teclas.TypedRune('+')
	if m := vp.foto.medida(); m.Width != ajustada.Width*1.5 || vp.foto.porciento.Text != "150\u00a0%" {
		t.Errorf("ampliada mide %v de %v y dice %q", m, ajustada, vp.foto.porciento.Text)
	}
	for range 20 {
		vp.teclas.TypedRune('+')
	}
	if !vp.foto.mas.Inerte || vp.foto.lienzo.Size().Width <= vp.foto.caja.Size().Width/8 {
		t.Error("el zoom no para en el máximo")
	}
	vp.foto.girar()
	if m := vp.foto.medida(); m.Height <= m.Width {
		t.Errorf("girada mide %v", m)
	}
	vp.teclas.TypedRune('0')
	if vp.foto.medida() != ajustada || !vp.foto.ajustar.Inerte {
		t.Error("«0» no la deja como estaba")
	}
	if vp.siguienteFoto() != 1 {
		t.Errorf("la siguiente es la %d", vp.siguienteFoto())
	}
	vp.pasar(1)
	if vp.siguienteFoto() != 0 {
		t.Error("el pase no da la vuelta")
	}
	vp.alternarPase()
	if vp.reloj != nil || vp.pase {
		t.Error("parar el pase deja su reloj")
	}
	vp.alternarPase()
	vp.cerrar()
	if vp.reloj != nil {
		t.Error("cerrar deja el pase en marcha")
	}
}

// Markdown y CSV se ven con formato, con la vuelta al texto, y el Markdown no carga nada.
func TestMarkdownYCSVConFormato(t *testing.T) {
	d := nuevoDriveMemoria(
		ficheroMem("m", "raiz", "a.md", "# Título\n\n- uno\n\n![foto](https://fuera.invalid/x.png) <script>alert(1)</script>"),
		ficheroMem("c", "raiz", "b.csv", "nombre;edad\nAna;40"))
	p := pantallaCon(t, d)
	vp := p.pedirVista(p.elementoDePrueba(t, "m"))
	if textoDelVisor(vp.d) != "" || botonCon(vp.d, p.tr.T("text.edit", nil)) == nil {
		t.Error("el Markdown no sale con formato, o no se puede editar")
	}
	var seg *ui.Segmentado
	recorrer(vp.d, func(o fyne.CanvasObject) {
		if s, ok := o.(*ui.Segmentado); ok {
			seg = s
		}
	})
	seg.AlElegir(1)
	if !strings.HasPrefix(textoDelVisor(vp.d), "# Título") {
		t.Errorf("«Texto» enseña %q", textoDelVisor(vp.d))
	}
	vp.pasar(1)
	var tabla *ui.Tabla
	recorrer(vp.d, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Tabla); ok {
			tabla = x
		}
	})
	if tabla == nil || tabla.Columnas[1].Rotulo != "edad" || tabla.Celda(0, 0) != "Ana" || tabla.Filas() != 1 {
		t.Fatalf("el CSV no sale como tabla: %+v", tabla)
	}
	if botonCon(vp.d, p.tr.T("text.edit", nil)) != nil {
		t.Error("ofrece editar un CSV")
	}
	vp.cerrar()
}

// Un ZIP se ve por dentro y se extrae a una carpeta nueva: ni «..» sale de ella ni dos
// con la misma ruta se pisan.
func TestUnZipSeVeYSeExtraeEnSuCarpeta(t *testing.T) {
	datos := string(zipDe(t, map[string][]byte{"../../fuera.txt": []byte("F"), "sub/a.txt": []byte("A"), "/fuera.txt": []byte("G")}))
	d := nuevoDriveMemoria(ficheroMem("z", "raiz", "cosas.zip", datos), carpetaMem("c", "raiz", "cosas"))
	p := pantallaCon(t, d)
	p.abrir(p.elementoDePrueba(t, "z"))
	top := p.win.Canvas().Overlays().Top()
	if top == nil || !contieneTexto(top, p.tr.T("zip.count", map[string]any{"count": 3})) || !contieneTexto(top, "a.txt") {
		t.Fatal("abrir un ZIP no enseña lo que lleva")
	}
	pulsarEn(t, p, p.tr.T("zip.extractAll", nil))
	esperar()
	d.con("z", func(n *nodoMemoria) { n.versiones = []string{"zip"} })
	got := d.arbol()
	for _, x := range got {
		if x != "cosas/" && x != "cosas.zip=zip" && !strings.HasPrefix(x, "cosas (2)/") {
			t.Errorf("sale de su carpeta: %q", x)
		}
	}
	if len(got) != 7 || !slices.Contains(got, "cosas (2)/sub/a.txt=A") {
		t.Errorf("extraído: %q", got)
	}
}

func TestUnZipDemasiadoGrandeNoSeExtrae(t *testing.T) {
	if _, _, err := EntradasDeZip(t.Context(), []EntradaZip{{Ruta: "a", Tamano: MaxDescomprimido}, {Ruta: "b", Tamano: 1}}); !errors.Is(err, errZipGrande) {
		t.Errorf("pasa del tope: %v", err)
	}
	entradas, fuera, err := EntradasDeZip(t.Context(), []EntradaZip{{Ruta: "a", Cifrada: true, Tamano: MaxDescomprimido}, {Ruta: "b", Tamano: 1}, {Ruta: "b", Tamano: 1}})
	if err != nil || fuera != 1 || len(entradas) != 2 || entradas[1].Nombre == entradas[0].Nombre {
		t.Errorf("%+v %d %v", entradas, fuera, err)
	}
}

// conCaja dice si el campo está colocado por dentro, y no solo en su sitio.
func conCaja(e *ui.Entrada) bool {
	return slices.ContainsFunc(test.WidgetRenderer(e).Objects(), func(o fyne.CanvasObject) bool {
		r, ok := o.(*canvas.Rectangle)
		return ok && r.Visible() && r.Size().Width > 100
	})
}

// El buscador de «Mi unidad» sigue con su caja al volver de otra sección.
func TestElBuscadorVuelveConSuCaja(t *testing.T) {
	p := pantallaCon(t, nuevoDriveMemoria(ficheroMem("a", "raiz", "a.txt", "A")))
	p.win.SetContent(p.Objeto())
	esperar()
	for _, s := range []Seccion{Papelera, MiUnidad} {
		fyne.DoAndWait(func() { p.irA(s) })
		esperar()
	}
	if !conCaja(p.explor.buscador) {
		t.Error("el buscador vuelve sin caja")
	}
}

// La papelera se busca y se restauran varios; lo que la búsqueda tapa no se restaura.
func TestLaPapeleraSeBuscaYRestauraVarios(t *testing.T) {
	borrado := func(n *nodoMemoria) *nodoMemoria { n.borrado = true; return n }
	d := nuevoDriveMemoria(borrado(ficheroMem("a", "raiz", "Factura de energía.pdf", "A")), borrado(ficheroMem("b", "raiz", "factura.pdf", "B")), borrado(ficheroMem("c", "raiz", "foto.jpg", "C")))
	p := pantallaCon(t, d)
	p.irA(Papelera)
	p.cargarPapelera()
	v := p.papelera
	p.win.SetContent(p.Objeto())
	for _, id := range []string{"a", "b", "c"} {
		v.Marcados[id] = true
	}
	// Al recargar, el buscador se va y vuelve: tiene que volver con su caja.
	p.cargarPapelera()
	esperar()
	if !conCaja(v.buscador) {
		t.Error("tras recargar, el buscador se queda sin caja")
	}
	v.buscador.PonerTexto("ENERGIA")
	if vis := v.Visibles(); len(vis) != 1 || vis[0].ID != "a" {
		t.Fatalf("la búsqueda da %+v", vis)
	}
	v.buscador.PonerTexto("factura")
	esperar()
	b := botonCon(v.barra, p.tr.T("trash.restore", nil))
	if b == nil {
		t.Fatal("no sale «Restaurar» con varios marcados")
	}
	test.Tap(b)
	igualArbol(t, d, "Factura de energía.pdf=A", "factura.pdf=B")
	if got := ultimoAviso(p).Titulo; got != p.tr.T("files.batch.restored", map[string]any{"count": 2}) {
		t.Errorf("dice %q", got)
	}
}

// Desde «Mover a» se crea la carpeta y se entra en ella, sin mover nada todavía.
func TestMoverACreaLaCarpeta(t *testing.T) {
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", "a.txt", "A"))
	p := pantallaCon(t, d)
	s := &selectorCarpeta{p: p, el: p.elementoDePrueba(t, "a")}
	p.abrirSelector(s, "Mover")
	for range 200 {
		esperar()
		if s.carpetas != nil {
			break
		}
	}
	if s.nueva.Inerte {
		t.Fatal("no deja crear carpeta")
	}
	s.pedirCarpeta()
	recorrer(p.win.Canvas().Overlays().Top(), func(o fyne.CanvasObject) {
		if e, ok := o.(*ui.Entrada); ok {
			e.PonerTexto("Nueva")
		}
	})
	pulsarEn(t, p, p.tr.T("files.create", nil))
	for range 200 {
		esperar()
		if s.nombreDestino() == "Nueva" {
			break
		}
	}
	if s.nombreDestino() != "Nueva" || !s.d.Abierto() {
		t.Fatalf("el destino es %q", s.nombreDestino())
	}
	igualArbol(t, d, "Nueva/", "a.txt=A")
}

type almacenMapa map[string]string

func (a almacenMapa) Leer(k string) string { return a[k] }
func (a almacenMapa) Poner(k, v string)    { a[k] = v }

// Las fijadas guardan ids y nunca el nombre, salen en el menú y desaparecen de él con la
// carpeta en la papelera.
func TestLasCarpetasFijadas(t *testing.T) {
	d := nuevoDriveMemoria(carpetaMem("c", "raiz", "Nóminas secretas"), ficheroMem("a", "raiz", "a.txt", "A"))
	p := pantallaCon(t, d)
	carpeta := p.elementoDePrueba(t, "c")
	if len(p.accionesFijar(carpeta)) != 0 {
		t.Error("sin almacén ofrece fijar")
	}
	guardado := almacenMapa{}
	p.Almacen = guardado
	if len(p.accionesFijar(p.elementoDePrueba(t, "a"))) != 0 {
		t.Error("ofrece fijar un fichero")
	}
	p.accionesFijar(carpeta)[0].hacer()
	if len(p.lateral.Fijadas) != 1 || !contieneTexto(lateralMontado(p), "Nóminas secretas") {
		t.Fatalf("no sale en el menú: %+v", p.lateral.Fijadas)
	}
	for k, x := range guardado {
		if strings.Contains(k+x, "ecreta") || !strings.Contains(x, `"c"`) {
			t.Errorf("guarda %q=%q", k, x)
		}
	}
	if got := p.accionesFijar(carpeta)[0].texto; got != p.tr.T("files.unpin", nil) {
		t.Errorf("fijada, el menú dice %q", got)
	}
	d.con("c", func(n *nodoMemoria) { n.borrado = true })
	p.cargarFijadas()
	if len(p.lateral.Fijadas) != 0 || contieneTexto(lateralMontado(p), "Nóminas secretas") {
		t.Error("una carpeta en la papelera sigue en el menú")
	}
	var ids []string
	for i := range 25 {
		ids = alternarFijada(ids, fmt.Sprint(i))
	}
	if len(ids) != maxFijadas || ids[0] != "5" {
		t.Errorf("con el tope lleno quedan %q", ids)
	}
}

// «Detalles» de una carpeta dice cuánto lleva dentro, y los de un fichero, su huella.
func TestDetallesDeCarpetaYHuella(t *testing.T) {
	d := nuevoDriveMemoria(carpetaMem("c", "raiz", "C"), carpetaMem("s", "c", "S"), ficheroMem("a", "c", "a.txt", "12345"), ficheroMem("b", "s", "b.txt", "123"))
	p := pantallaCon(t, d)
	filas := func(el Elemento) map[string]string {
		dd := p.pedirDetalles(el)
		if dd.detalles == nil {
			t.Fatal("los detalles no llegan")
		}
		out := map[string]string{}
		for _, f := range FilasDetalles(p.tr, el, *dd.detalles) {
			out[f[0]] = f[1]
		}
		dd.d.Cerrar()
		return out
	}
	f := filas(p.elementoDePrueba(t, "c"))
	if f["Contenido"] != "2 archivos · 1 carpeta" || f["Tamaño"] != Tamano("es", 8) {
		t.Errorf("la carpeta dice %q", f)
	}
	f = filas(Elemento{ID: "a", Nombre: "a.txt"})
	if len(f["Huella SHA-256"]) != 64 {
		t.Errorf("el fichero dice %q", f)
	}
}

// Comparar enseña qué cambió de esa versión a la actual y se vuelve a la lista.
func TestCompararUnaVersionConLaActual(t *testing.T) {
	a := ficheroMem("a", "raiz", "a.txt", "uno\ndos")
	a.versiones = append(a.versiones, "uno\ntres")
	d := nuevoDriveMemoria(a, ficheroMem("z", "raiz", "z.zip", "PK"))
	p := pantallaCon(t, d)
	dv := p.pedirVersiones(p.elementoDePrueba(t, "a"))
	if botonCon(dv.d, p.tr.T("versions.compare", nil)) == nil {
		t.Fatal("no ofrece comparar")
	}
	dv.comparar(1)
	if got := textoDelVisor(dv.d); got != "  uno\n− dos\n+ tres" {
		t.Errorf("la comparación es %q", got)
	}
	test.Tap(botonCon(dv.d, p.tr.T("versions.compareBack", nil)))
	if dv.comparada != 0 || textoDelVisor(dv.d) != "" {
		t.Error("no vuelve a la lista")
	}
	dv.d.Cerrar()
	d.con("z", func(n *nodoMemoria) { n.versiones = append(n.versiones, "PK2") })
	if dv = p.pedirVersiones(p.elementoDePrueba(t, "z")); botonCon(dv.d, p.tr.T("versions.compare", nil)) != nil {
		t.Error("ofrece comparar un ZIP")
	}
}

// El listado de la carpeta sale como CSV en la carpeta de descargas.
func TestExportarElListado(t *testing.T) {
	casa := t.TempDir()
	t.Setenv("HOME", casa)
	t.Setenv("XDG_DOWNLOAD_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(casa, ".config"))
	d := nuevoDriveMemoria(ficheroMem("a", "raiz", `=1+1;"a".txt`, "A"))
	p := pantallaCon(t, d)
	p.exportarCSV()
	hallados, err := filepath.Glob(filepath.Join(casa, "Downloads", "*.csv"))
	if err != nil || len(hallados) != 1 {
		t.Fatalf("salen %q (%v)", hallados, err)
	}
	b, err := os.ReadFile(hallados[0])
	if err != nil || !bytes.Contains(b, []byte(`'=1+1;""a"".txt`)) {
		t.Errorf("el CSV es %q (%v)", b, err)
	}
}
