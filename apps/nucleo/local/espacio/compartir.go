// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package espacio

// # Los ajustes de la edición en Android: una copia en cada app
//
// En iOS las apps de la edición comparten una carpeta, el App Group, y los ajustes viven
// allí una sola vez. Android no tiene nada parecido: cada app solo ve su almacenamiento
// privado. Lo que sí tiene es el proveedor de contenido, que otra app puede consultar, y
// el permiso de firma (`protectionLevel="signature"`), que el sistema solo concede a las
// apps firmadas con la misma clave.
//
// QUIÉN LOS GUARDA: TODAS. Cada app conserva una copia entera en su carpeta privada
// (`<raíz>/ajustes`, la de siempre: el resto del código sigue leyendo y escribiendo
// ficheros como hasta ahora) y la sirve por su proveedor (AjustesCompartidos.java). Al
// abrirse, una app pregunta a cada una de las demás instaladas qué tiene y se trae lo más
// nuevo. Desinstalar una no se lleva nada que otra ya haya visto. Se descartó una dueña:
// una fija puede no estar instalada, y «la primera instalada que siga presente» se lleva
// al desinstalarse todo lo que solo guardaba ella, así que las demás tendrían que guardar
// copia igual; y que las demás le pidieran cada lectura por IPC obligaría a cambiar todo
// lo que hoy lee un fichero.
//
// QUÉ GANA: el último que guardó, fichero a fichero (la hora de modificación en
// milisegundos, que es el mismo reloj para todas las apps del teléfono). Dos apps abiertas
// que cambian ficheros distintos conservan los dos cambios; si cambian el mismo, gana el
// más reciente, y el otro se pierde, como en iOS cuando dos apps escriben el mismo fichero
// del grupo. Un borrado deja una lápida con su hora para que la cuenta que se quitó en una
// app no vuelva de la copia de otra. Así la fusión es un registro «gana el último» por
// fichero: conmutativa, asociativa e idempotente, y da igual en qué orden se pregunten las
// apps o si una se queda a medias; todas acaban con lo mismo.
//
// LO QUE NO SE COMPARTE: `instalacion`, que es el sujeto con que esa app escribe sus
// almacenes (con otro, `storage.Record.Validate` los rechaza y la app dejaría de ver sus
// datos); los ficheros ocultos (los temporales de EscribirAtomico); lo que no es un fichero
// normal; y lo que pasa de [topeCompartido], que se queda en su app.
//
// LAS REGLAS SON LAS MISMAS EN JAVA (AjustesReglas.java), que sirve el estado de una app
// sin que su Go esté cargado. Las ata testdata/estado-android.json: el Java lo genera y
// aquí se lee (TestElEstadoDeAndroidEsElMismoEnGoYEnJava).

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// ficheroInstalacion es el identificador de la instalación (Espacio.ID).
	ficheroInstalacion = "instalacion"
	// ficheroCompartidos es el registro de versiones de la copia de esta app, al lado de
	// la carpeta de ajustes y no dentro: no es un ajuste ni se comparte.
	ficheroCompartidos = "ajustes-compartidos.json"
	// CarpetaAntesDeCompartir guarda, la primera vez que una app comparte, los ajustes que
	// tenía: lo que otra app tenga más nuevo los sustituye, y así no se pierde nada (en iOS
	// la carpeta de la app se queda como estaba, `llevarAjustes`).
	CarpetaAntesDeCompartir = "ajustes-antes-de-compartir"

	// topeCompartido: un fichero más grande se queda en su app. Cabe de sobra cualquier
	// ajuste; lo que se acerca es estado de una app (lo ya importado del carrete).
	topeCompartido = 8 << 20
	// maxCompartidos y maxProfundidad acotan el recorrido. Pasarse de ficheros NO recorta
	// el listado: lo da por fallido, porque uno a medias parecería una lista de borrados.
	maxCompartidos = 1024
	maxProfundidad = 8
	maxRuta        = 1024
	// plazoCompartir: la app no se pinta hasta que acaba, y cada app que no está abierta
	// arranca su proceso para contestar. Lo que no dé tiempo, la próxima vez.
	plazoCompartir = 5 * time.Second
	// formatoCompartido es la versión del estado y del registro.
	formatoCompartido = 1
)

// version es la de un fichero en el registro: cuándo se guardó (milisegundos) y su huella
// SHA-256; sin huella, es una lápida (borrado a esa hora).
type version struct {
	V int64  `json:"v"`
	H string `json:"h,omitempty"`
}

// registro es lo que esta app sabe de cada fichero, incluidos los borrados.
type registro struct {
	Formato  int                `json:"formato"`
	Ficheros map[string]version `json:"ficheros"`
}

// hecho es un fichero tal como está en el disco: ruta con «/», huella, hora de
// modificación en milisegundos y si pasa del tope (entonces, sin huella).
type hecho struct {
	R string `json:"r"`
	H string `json:"h,omitempty"`
	M int64  `json:"m"`
	G bool   `json:"g,omitempty"`
}

// estadoPar es lo que contesta el proveedor de otra app (AjustesReglas.estado): su hora,
// si su carpeta existe, su registro tal cual lo dejó su Go y lo que hay ahora en el disco.
type estadoPar struct {
	Formato  int     `json:"formato"`
	Ahora    int64   `json:"ahora"`
	Carpeta  bool    `json:"carpeta"`
	Registro string  `json:"manifiesto"`
	Ficheros []hecho `json:"ficheros"`
}

// pares es el transporte con las demás apps de la edición: en Android, AjustesCompartidos
// por JNI (compartir_android.go); en las pruebas, carpetas.
type pares interface {
	// carpeta es la de ajustes que sirve el proveedor de esta app: si no es la que usa Go,
	// las demás leerían otra.
	carpeta() (string, error)
	// lista son las otras apps instaladas de la edición con la misma clave de firma.
	lista() ([]string, error)
	// estado es el JSON de [estadoPar] de una de ellas.
	estado(par string) ([]byte, error)
	// abrir lee un fichero de sus ajustes.
	abrir(par, ruta string) (io.ReadCloser, error)
}

// resumen dice qué hizo una vuelta, para el registro y las pruebas.
type resumen struct {
	Pares, Traidos, Borrados, SinTiempo int
	Fallos                              []error
}

// nombreValido es un componente de ruta que se comparte: ni oculto (los temporales de
// EscribirAtomico empiezan por «.»), ni con barras ni caracteres de control, en UTF-8
// válido (Java lee un nombre que no lo es con U+FFFD, y no podría volver a abrirlo) y de
// 255 bytes como mucho.
func nombreValido(n string) bool {
	if n == "" || n[0] == '.' || len(n) > 255 || !utf8.ValidString(n) {
		return false
	}
	for _, c := range n {
		if c < 0x20 || c == 0x7f || c == '/' || c == '\\' || c == utf8.RuneError {
			return false
		}
	}
	return true
}

// rutaValida es una ruta relativa con «/» que se comparte; `instalacion`, en la raíz, no.
func rutaValida(r string) bool {
	if len(r) > maxRuta {
		return false
	}
	partes := strings.Split(r, "/")
	if len(partes) > maxProfundidad || r == ficheroInstalacion {
		return false
	}
	for _, p := range partes {
		if !nombreValido(p) {
			return false
		}
	}
	return true
}

// huella es la SHA-256 en hexadecimal.
func huella(datos []byte) string {
	s := sha256.Sum256(datos)
	return hex.EncodeToString(s[:])
}

// listar es lo que se comparte de la carpeta de ajustes. Con más de [maxCompartidos]
// ficheros falla en vez de recortar: un listado a medias parecería una lista de borrados.
func listar(root *os.Root) (map[string]hecho, error) {
	ls := map[string]hecho{}
	err := fs.WalkDir(root.FS(), ".", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ruta == "." {
			return nil
		}
		if !rutaValida(ruta) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		// Un enlace no se sigue: WalkDir no entra en uno a una carpeta, y uno a un fichero
		// no es un fichero normal. Java, que sí los sigue, los quita por su ruta canónica.
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if len(ls) >= maxCompartidos {
			return fmt.Errorf("espacio: más de %d ficheros en los ajustes", maxCompartidos)
		}
		h := hecho{R: ruta, M: info.ModTime().UnixMilli()}
		if info.Size() > topeCompartido {
			h.G = true
		} else {
			datos, err := root.ReadFile(filepath.FromSlash(ruta))
			if err != nil {
				return err
			}
			h.H = huella(datos)
		}
		ls[ruta] = h
		return nil
	})
	return ls, err
}

// actualizar pone el registro al día con lo que hay en el disco a la hora ahora: un
// fichero con otra huella es un cambio de esa app, con su hora de modificación (y nunca
// anterior a la versión que sustituye, por si el reloj fue hacia atrás); uno que estaba y
// ya no está es un borrado, fechado cuando se nota. Lo que pasa del tope no opina: ni
// cambia ni se borra en ningún sitio por él. Sirve igual para esta app y para el estado de
// otra, así que el borrado que otra aún no ha anotado también se ve.
func actualizar(r registro, ls map[string]hecho, ahora int64) registro {
	n := registro{Formato: formatoCompartido, Ficheros: map[string]version{}}
	for ruta, v := range r.Ficheros {
		if rutaValida(ruta) && v.V > 0 {
			n.Ficheros[ruta] = v
		}
	}
	for ruta, h := range ls {
		if h.G {
			delete(n.Ficheros, ruta)
			continue
		}
		antes := n.Ficheros[ruta]
		if antes.H != h.H || antes.H == "" {
			n.Ficheros[ruta] = version{V: max(h.M, antes.V+1), H: h.H}
		}
	}
	for ruta, v := range n.Ficheros {
		if _, esta := ls[ruta]; !esta && v.H != "" {
			n.Ficheros[ruta] = version{V: max(ahora, v.V+1)}
		}
	}
	return n
}

// gana dice si la versión a sustituye a la b. Gana la más reciente; en el mismo
// milisegundo con otro contenido, el borrado (lo que se quitó no vuelve), y entre dos
// contenidos, la huella mayor, para que todas las apps elijan lo mismo.
func gana(a, b version) bool {
	switch {
	case a.V != b.V:
		return a.V > b.V
	case a.H == b.H:
		return false
	case a.H == "":
		return true
	case b.H == "":
		return false
	}
	return a.H > b.H
}

// cambio es lo que hay que hacer en esta app con una ruta para quedarse con la versión de
// otra: traerla o, si es una lápida, borrarla.
type cambio struct {
	ruta string
	v    version
}

// fusionar son los cambios que trae remoto, en orden de ruta. Lo que aquí pasa del tope no
// lo pisa nadie.
func fusionar(local, remoto registro, ls map[string]hecho) []cambio {
	var cs []cambio
	for ruta, v := range remoto.Ficheros {
		if !rutaValida(ruta) || v.V <= 0 || ls[ruta].G {
			continue
		}
		if gana(v, local.Ficheros[ruta]) {
			cs = append(cs, cambio{ruta: ruta, v: v})
		}
	}
	slices.SortFunc(cs, func(a, b cambio) int { return strings.Compare(a.ruta, b.ruta) })
	return cs
}

var (
	errHuella = errors.New("espacio: el fichero de la otra app cambió mientras se leía")
	errGrande = errors.New("espacio: el fichero de la otra app pasa del tope")
)

// aplicar hace un cambio dentro de root (que no deja salir de la carpeta, ni por «..» ni
// por un enlace): borra, o escribe lo que da abrir con temporal y renombrado, con la hora
// de la versión y solo si su huella es la anunciada.
func aplicar(root *os.Root, c cambio, abrir func() (io.ReadCloser, error)) error {
	nombre := filepath.FromSlash(c.ruta)
	if c.v.H == "" {
		if err := root.Remove(nombre); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	f, err := abrir()
	if err != nil {
		return err
	}
	datos, err := io.ReadAll(io.LimitReader(f, topeCompartido+1))
	f.Close()
	if err != nil {
		return err
	}
	if len(datos) > topeCompartido {
		return errGrande
	}
	if huella(datos) != c.v.H {
		return errHuella
	}
	if dir := path.Dir(c.ruta); dir != "." {
		if err := root.MkdirAll(filepath.FromSlash(dir), 0o700); err != nil {
			return err
		}
	}
	tmp := filepath.Join(filepath.Dir(nombre), "."+filepath.Base(nombre)+"."+rand.Text()+".tmp")
	if err := escribirEn(root, tmp, datos); err != nil {
		_ = root.Remove(tmp)
		return err
	}
	t := time.UnixMilli(c.v.V)
	if err := root.Chtimes(tmp, t, t); err != nil {
		_ = root.Remove(tmp)
		return err
	}
	if err := root.Rename(tmp, nombre); err != nil {
		_ = root.Remove(tmp)
		return err
	}
	return nil
}

func escribirEn(root *os.Root, nombre string, datos []byte) error {
	f, err := root.OpenFile(nombre, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(datos); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// mismaCarpeta compara dos rutas ya resueltas.
func mismaCarpeta(a, b string) bool {
	resolver := func(s string) string {
		if r, err := filepath.EvalSymlinks(s); err == nil {
			return r
		}
		return filepath.Clean(s)
	}
	return resolver(a) == resolver(b)
}

// leerRegistro lee el registro de esta app; uno que no se entiende cuenta como vacío (se
// pierden sus lápidas, no los ajustes). primera dice si no lo había: la app no ha
// compartido nunca.
func leerRegistro(ruta string) (r registro, primera bool, err error) {
	raw, err := os.ReadFile(ruta) //nolint:gosec // G304: el registro de la propia app, en su carpeta privada
	if errors.Is(err, fs.ErrNotExist) {
		return registro{}, true, nil
	}
	if err != nil {
		return registro{}, false, err
	}
	return registroDe(string(raw)), false, nil
}

// registroDe lee un registro; vacío si no lo entiende. Si es el de otra app, sin lápidas lo
// que no está en su disco no se da por borrado.
func registroDe(s string) registro {
	var r registro
	if s == "" || json.Unmarshal([]byte(s), &r) != nil || r.Formato != formatoCompartido {
		return registro{}
	}
	return r
}

// compartirAjustes deja en la carpeta de ajustes de esta app (ajustes, dentro de raiz) lo
// más nuevo de cada una de las demás apps de la edición, y apunta en su registro lo que
// esta app cambió o borró desde la última vez, para que las demás lo vean. Lo que falla con
// una app no para a las otras; si falla todo, la app abre con los ajustes que ya tenía.
func compartirAjustes(raiz, ajustes string, p pares, reloj func() time.Time) (resumen, error) {
	var res resumen
	servida, err := p.carpeta()
	if err != nil {
		return res, err
	}
	if !mismaCarpeta(servida, ajustes) {
		return res, fmt.Errorf("espacio: el proveedor sirve %q y los ajustes están en %q", servida, ajustes)
	}
	root, err := os.OpenRoot(ajustes)
	if err != nil {
		return res, err
	}
	defer root.Close()
	ls, err := listar(root)
	if err != nil {
		return res, err
	}
	rutaRegistro := filepath.Join(raiz, ficheroCompartidos)
	r, primera, err := leerRegistro(rutaRegistro)
	if err != nil {
		return res, err
	}
	if primera && len(ls) > 0 {
		if err := llevarAjustes(ajustes, filepath.Join(raiz, CarpetaAntesDeCompartir)); err != nil {
			return res, err
		}
	}
	r = actualizar(r, ls, reloj().UnixMilli())
	if err := EscribirJSON(rutaRegistro, r); err != nil {
		return res, err
	}
	otras, err := p.lista()
	if err != nil {
		return res, err
	}
	limite := reloj().Add(plazoCompartir)
	for i, par := range otras {
		if reloj().After(limite) {
			res.SinTiempo = len(otras) - i
			break
		}
		res.Pares++
		remoto, err := estadoDe(p, par)
		if err != nil {
			res.Fallos = append(res.Fallos, fmt.Errorf("%s: %w", par, err))
			continue
		}
		for _, c := range fusionar(r, remoto, ls) {
			err := aplicar(root, c, func() (io.ReadCloser, error) { return p.abrir(par, c.ruta) })
			if err != nil {
				res.Fallos = append(res.Fallos, fmt.Errorf("%s: %s: %w", par, c.ruta, err))
				continue
			}
			r.Ficheros[c.ruta] = c.v
			if c.v.H == "" {
				res.Borrados++
			} else {
				res.Traidos++
			}
		}
		if err := EscribirJSON(rutaRegistro, r); err != nil {
			return res, err
		}
	}
	return res, nil
}

// estadoDe pide a otra app su estado y lo convierte en un registro con lo que hay en su
// disco. Una carpeta que no existe no opina (no es «lo ha borrado todo»).
func estadoDe(p pares, par string) (registro, error) {
	crudo, err := p.estado(par)
	if err != nil {
		return registro{}, err
	}
	var e estadoPar
	if err := json.Unmarshal(crudo, &e); err != nil {
		return registro{}, err
	}
	if e.Formato != formatoCompartido {
		return registro{}, fmt.Errorf("espacio: formato %d del estado", e.Formato)
	}
	if !e.Carpeta {
		return registro{}, nil
	}
	if len(e.Ficheros) > maxCompartidos {
		return registro{}, fmt.Errorf("espacio: más de %d ficheros en el estado", maxCompartidos)
	}
	ls := make(map[string]hecho, len(e.Ficheros))
	for _, h := range e.Ficheros {
		if !rutaValida(h.R) {
			continue
		}
		// Una huella que no lo es no opina, como lo que pasa del tope: quitarla del
		// listado la convertiría en un borrado.
		if _, err := hex.DecodeString(h.H); err != nil || len(h.H) != sha256.Size*2 {
			h.G = true
		}
		ls[h.R] = h
	}
	return actualizar(registroDe(e.Registro), ls, cmp.Or(e.Ahora, 1)), nil
}
