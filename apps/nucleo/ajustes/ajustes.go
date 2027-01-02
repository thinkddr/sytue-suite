// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package ajustes guarda lo que es TRANSVERSAL a todas las apps nativas de la suite y
// NO es un secreto: la apariencia y el idioma.
//
// # Por qué existe, y por qué no vale `fyne.Preferences`
//
// La suite instalada son TRECE procesos distintos y la persona espera que elegir tema
// oscuro en Sytue Mail lo cambie también en Drive. `fyne.Preferences` no sirve para eso,
// y no es una opinión: en `fyne.io/fyne/v2@v2.8.1/app/preferences_other.go:18` el
// almacén es `filepath.Join(app.RootConfigDir(), a.UniqueID())`, o sea una carpeta POR
// `ID` de `FyneApp.toml`. Trece apps, trece `preferences.json`, trece temas. En Android e
// iOS sí es una sola carpeta (`preferences_android.go:19`, «we are in a sandbox»), pero
// ahí también es una sola app instalada, así que tampoco comparte nada entre productos.
//
// Aquí hay UNA carpeta para toda la suite, con un fichero que las trece leen y escriben.
//
// # Lo que NO va aquí
//
//   - La SESIÓN. Es un secreto y va al llavero del sistema (apps/nucleo/auth). De ella
//     aquí solo queda una MARCA —un número, sin ningún valor— que dice «ha cambiado, id
//     a preguntarle al llavero».
//   - La PRESENCIA. Vive en el servidor porque la ven los demás; una copia local sería
//     una segunda verdad que se queda vieja en cuanto alguien la cambia desde la web o
//     desde el teléfono. Ver el ADR 0050.
//
// # La regla que ordena todo esto
//
// Un fichero de esta carpeta dice QUÉ ha cambiado, nunca guarda el valor de algo cuya
// verdad está en otro sitio. Por eso la sesión deja una marca y no un token, y por eso
// la presencia no deja ni marca.
package ajustes

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	ficheroAjustes = "ajustes.json"
	ficheroSesion  = "sesion.marca"
	ficheroCerrojo = "cerrojo-v2"

	// permisoCarpeta y permisoFichero: son preferencias, no secretos, pero tampoco hay
	// motivo para que las lea otro usuario de la máquina.
	permisoCarpeta = 0o700
	permisoFichero = 0o600
)

// ErrSesionNoDisponible distingue la pérdida del broker de un fallo ordinario de
// preferencias. Quien tenga tokens en memoria debe olvidarlos y volver a identificar.
var ErrSesionNoDisponible = errors.New("ajustes: el almacén de sesión compartida no está disponible")

// Ajustes son las preferencias transversales de la persona.
type Ajustes struct {
	// DriveSistemaDesactivado retira Drive del explorador de archivos de este equipo.
	// Sin elección explícita se integra al iniciar sesión, sin configuración manual.
	DriveSistemaDesactivado bool `json:"drive_sistema_desactivado,omitempty"`
	// Tema es "claro", "oscuro", "traslucido" o "" (el del sistema).
	Tema string `json:"tema,omitempty"`
	// Color es el color de la suite que eligió la persona: "petroleo" o uno de los que
	// declara la hoja de tokens ("cobalto", "app"), o "" si no ha elegido (y entonces
	// manda el de su organización y, si no, el de cada app). Es un eje aparte del tema
	// (ADR 0071).
	Color string `json:"color,omitempty"`
	// Idioma es una etiqueta BCP-47 ("es-ES") o "" (el del sistema).
	Idioma string `json:"idioma,omitempty"`
	// Bloqueo pide al dueño que diga quién es (Touch ID, Windows Hello, la contraseña del
	// equipo) antes de que una app abra la sesión guardada. No es un secreto: lo que
	// guarda es la sesión, en el llavero; esto solo dice si se pregunta.
	Bloqueo bool `json:"bloqueo,omitempty"`
	// Invisible dice que la persona ELIGIÓ aparecer desconectada desde una de las apps de
	// este equipo. Hace falta porque el Hub no lo distingue: «desconectada» es también lo
	// que contesta de quien no ha latido en un rato, y sin esto la primera app que se
	// abría lo adoptaba y lo volvía a publicar, con la persona desconectada para todos
	// mientras trabajaba (visto en una ventana real el 2026-09-27).
	Invisible bool `json:"invisible,omitempty"`
	// SubirAlAbrir dice que la persona autorizó en este dispositivo subir al servicio los
	// ficheros del equipo que abre con Docus, Calcus, Diapos o CertiPDF desde el sistema
	// (FYP-02).
	SubirAlAbrir bool `json:"subir_al_abrir,omitempty"`
	// DespertarWidgets es «Actualizar los widgets con la app cerrada»: la persona deja
	// que el Hub despierte las apps de iOS con un aviso vacío de Apple cuando cambia algo
	// suyo (ADR 0039, enmienda del 2026-11-06). APAGADO por defecto: encenderlo es
	// decirle a Apple qué app tiene algo nuevo y cuándo. Es de quien lo encendió, no del
	// aparato: salir lo apaga (sesion.SalirConError).
	DespertarWidgets bool `json:"despertar_widgets,omitempty"`
	// DespertarDe es la huella de quien encendió DespertarWidgets (sesion.huellaDespertar,
	// sin el sujeto en claro): con otra persona dentro cuenta como apagado, aunque la
	// sesión anterior se acabara sin salir.
	DespertarDe string `json:"despertar_de,omitempty"`
	// PrimerosPasosOcultos son las huellas de quienes han pulsado «Ocultar» en la
	// tarjeta «Primeros pasos» del Hub (HuellaPrimerosPasos): es el `localStorage` por
	// persona y organización de la portada web. Huellas y no identificadores, como
	// DespertarDe: el fichero no dice quién ha entrado en este equipo. Separadas por
	// espacios y no en una lista: `Ajustes` se compara con `==` para saber si otra app
	// ha cambiado algo (Vigilar), y una lista lo dejaría de poder comparar.
	PrimerosPasosOcultos string `json:"primeros_pasos_ocultos,omitempty"`
	// ActualizarAMano apaga la actualización automática de la suite conectada: el Hub avisa de
	// la versión nueva y la pone cuando la persona lo pide. Sin elección explícita se pone
	// sola (sesion/actualizar.go). Sin cuenta es al revés y va en otro sitio
	// (`local/novedades`): ahí nada sale a la red que la persona no haya encendido.
	ActualizarAMano bool `json:"actualizar_a_mano,omitempty"`
	// Modo dice cómo trabajan las apps de la suite en este equipo: [ModoEquipo], sin
	// cuenta; [ModoCuenta], con la de Sytue; "", sin elegir (modo.go, ADR 0116).
	Modo string `json:"modo,omitempty"`
}

// Estado es todo lo transversal que otra app de la suite puede haber cambiado.
type Estado struct {
	Ajustes
	// Sesion es una marca OPACA: lo único que significa es que, si ha cambiado desde
	// la última vez, la sesión guardada en el llavero ya no es la que se leyó.
	Sesion string
	// Epoca solo cambia cuando cambia QUIÉN ha entrado (epoca.go), no en cada
	// renovación. EpocaConfirmada es la marca de sesión con la que se escribió: si no
	// es Sesion, la sesión la cambió una compilación que no conoce la época.
	Epoca, EpocaConfirmada string
	// Equipo es la época de este equipo sin cuenta (epoca_equipo.go), "" con cuenta. Si la
	// hay, para los widgets manda ella y Epoca no cuenta.
	Equipo string
}

// Carpeta es dónde vive todo esto, ya creada: `<config del usuario>/sytue`. En la
// variante de la Mac App Store, el contenedor de grupo de la suite (base_tienda_darwin.go).
func Carpeta() (string, error) {
	base, err := base()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "sytue")
	if err := os.MkdirAll(dir, permisoCarpeta); err != nil {
		return "", err
	}
	return dir, nil
}

// Leer devuelve lo transversal que haya guardado. Sin ajustes legibles, la suite
// abre con el tema claro y el idioma del sistema. Un fichero existente sin tema
// conserva la elección del sistema, que se serializa omitiendo ese campo.
func Leer() Estado {
	e, ok := LeerSiLegible()
	if !ok {
		return estadoPlataforma(Estado{Tema: "claro"})
	}
	return e
}

// LeerSiLegible lee lo compartido e informa si la carpeta y sus ficheros se pudieron leer.
// Devuelve false si el sistema deniega el acceso (en iOS con el teléfono bloqueado, los
// ficheros del App Group llevan NSFileProtectionComplete y devuelven EPERM) o si un
// fichero existente no se pudo leer: quien vigila no debe confundir eso con un reinicio
// a valores por defecto ni lanzar un cambio de sesión ni un cerrojo de fichero.
func LeerSiLegible() (Estado, bool) {
	dir, err := Carpeta()
	if err != nil {
		return Estado{}, false
	}
	a, ok := leerAjustesSiLegible(dir)
	if !ok {
		return Estado{}, false
	}
	e := Estado{Ajustes: a}
	if crudo, err := os.ReadFile(filepath.Join(dir, ficheroSesion)); err == nil {
		e.Sesion = string(crudo)
	} else if !errors.Is(err, os.ErrNotExist) {
		return Estado{}, false
	}
	if epoca, err := leerEpoca(dir); err == nil {
		e.Epoca, e.EpocaConfirmada = epoca.epoca, epoca.confirmada
	} else if !errors.Is(err, os.ErrNotExist) {
		return Estado{}, false
	}
	if e.Equipo, err = leerEquipo(dir); err != nil {
		return Estado{}, false
	}
	return estadoPlataforma(e), true
}

func leerAjustes(dir string) Ajustes {
	a, ok := leerAjustesSiLegible(dir)
	if !ok {
		return Ajustes{Tema: "claro"}
	}
	return a
}

func leerAjustesSiLegible(dir string) (Ajustes, bool) {
	var a Ajustes
	crudo, err := os.ReadFile(filepath.Join(dir, ficheroAjustes))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Ajustes{Tema: "claro"}, true
		}
		return Ajustes{}, false
	}
	// Un ajustes.json que no es JSON no es «ilegible» (eso es el EPERM pasajero de iOS
	// con el teléfono bloqueado): se escribe siempre con temporal y Rename, así que está
	// roto para siempre. Como ilegible, Leer perdía también la sesión y la época, y quien
	// vigila no veía ya ningún cambio. Valen los ajustes por defecto, y el siguiente
	// Cambiar lo reescribe entero.
	if err := json.Unmarshal(crudo, &a); err != nil {
		slog.Warn("ajustes: ajustes.json no es JSON; se usan los de por defecto", "error", err)
		return Ajustes{Tema: "claro"}, true
	}
	return a, true
}

// Cambiar aplica `cambio` a lo guardado y lo escribe, TODO bajo el cerrojo entre
// procesos: si Mail está poniendo el tema mientras Drive pone el idioma, no se pierde
// ninguno de los dos.
func Cambiar(cambio func(*Ajustes)) error { return CambiarCon(context.Background(), cambio) }

// CambiarCon es Cambiar con el plazo de quien llama para esperar el cerrojo.
func CambiarCon(ctx context.Context, cambio func(*Ajustes)) error {
	dir, err := Carpeta()
	if err != nil {
		return err
	}
	soltar, err := Cerrojo(ctx)
	if err != nil {
		return err
	}
	defer soltar()

	a := leerAjustes(dir)
	cambio(&a)
	crudo, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return EscribirEntero(filepath.Join(dir, ficheroAjustes), crudo)
}

// MarcarSesion deja dicho que la sesión guardada ha cambiado. Lo llama auth.Save; no
// escribe NADA de la sesión, solo el instante en que cambió.
func MarcarSesion() {
	dir, err := Carpeta()
	if err != nil {
		return
	}
	// Sin leer-modificar-escribir a propósito: el valor no significa nada, solo que sea
	// distinto del anterior, así que un instante en nanosegundos basta y no hace falta
	// cerrojo para escribirlo.
	_ = EscribirEntero(filepath.Join(dir, ficheroSesion), []byte(strconv.FormatInt(time.Now().UnixNano(), 10)))
}

// Vigilar avisa cuando otra app cambia algo, y vuelve cuando ctx muere.
//
// `desde` es lo que quien llama YA leyó y aplicó. Se pide en vez de leerlo aquí porque
// entre el `Leer` del arranque y el primer latido de esta goroutine caben cambios de otra
// app, y leyéndolo aquí esos cambios se perdían sin que nadie se enterara: la app se
// quedaba con el tema viejo hasta el siguiente. Se vio como un `Vigilar` que no avisaba.
//
// ponytail: es un sondeo, no un `inotify`/`FSEvents`/`ReadDirectoryChangesW`. Son dos
// lecturas de menos de 100 bytes cada `cada`; con 2 s eso es una app entera por debajo
// del ruido de fondo, y a cambio no entra ni una dependencia ni una implementación por
// plataforma. El día que se mida que molesta, fsnotify.
func Vigilar(ctx context.Context, cada time.Duration, desde Estado, cambio func(Estado)) {
	anterior := desde
	reloj := time.NewTicker(cada)
	defer reloj.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-reloj.C:
			if ahora, ok := LeerSiLegible(); ok && ahora != anterior {
				anterior = ahora
				cambio(ahora)
			}
		}
	}
}

// EscribirEntero deja el fichero completo o no lo toca: se escribe al lado, 0600, y se
// renombra. Lo usa también auth para la sesión cifrada sin llavero.
// Sin esto, quien esté vigilando puede leer un JSON a medio escribir y creer que se han
// borrado las preferencias.
func EscribirEntero(destino string, datos []byte) error {
	return escribirEntero(destino, datos, false)
}

func escribirEntero(destino string, datos []byte, soloNuevo bool) error {
	return escribirProtegido(destino, datos, soloNuevo, protegerFichero)
}

func escribirProtegido(destino string, datos []byte, soloNuevo bool, proteger func(string) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(destino), filepath.Base(destino)+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // si el rename salió bien, ya no existe
	// El temporal no contiene datos hasta que el sistema autoriza su protección.
	// En iOS también alcanza los snapshots y marcas del App Group compartido.
	if err := proteger(tmp.Name()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := llenarTemporal(tmp, datos); err != nil {
		return err
	}
	if soloNuevo {
		if err := os.Link(tmp.Name(), destino); err != nil && !errors.Is(err, os.ErrExist) {
			return err
		}
		return nil
	}
	return os.Rename(tmp.Name(), destino)
}

// EscribirEnRaiz comparte la escritura duradera y atómica de preferencias, pero
// conserva el confinamiento del descriptor os.Root para las cachés cifradas.
// AbrirCreandoEnRaiz abre un fichero dentro de una raíz ya resuelta, creándolo si
// falta, con reintentos acotados.
//
// En darwin, el openat con O_CREAT puede fallar con ENOENT de forma TRANSITORIA
// cuando otro proceso o hilo renombra ficheros en el mismo directorio —el churn
// de EscribirEnRaiz, temporal y Rename—: el directorio existe, el nombre existe,
// la llamada simplemente pierde una carrera del VFS y no se reintenta sola. Linux
// revuelve dentro del syscall y no le pasa. Sin esto, dos apps abriendo la misma
// caché a la vez —o un write de un registro mientras otro abre su cerrojo— fallan
// con «no such file» sobre un fichero que está ahí. Medido el 2026-11-01 con
// TestConcurrentAppOpenKeepsOneCacheKey, que lo reproducía en cada iteración.
func AbrirCreandoEnRaiz(raiz *os.Root, nombre string, banderas int, perm fs.FileMode) (*os.File, error) {
	var (
		f   *os.File
		err error
	)
	for intento := 0; ; intento++ {
		f, err = raiz.OpenFile(nombre, banderas|os.O_CREATE, perm)
		if err == nil || !errors.Is(err, fs.ErrNotExist) || intento == 7 {
			return f, err
		}
		time.Sleep(time.Duration(1<<intento) * time.Millisecond)
	}
}

func EscribirEnRaiz(raiz *os.Root, destino string, datos []byte) error {
	return escribirEnRaizConRenombre(raiz, destino, datos, raiz.Rename)
}

func escribirEnRaizConRenombre(raiz *os.Root, destino string, datos []byte, renombrar func(string, string) error) error {
	_, err := escribirEnRaizDetalle(raiz, destino, datos, renombrar, nil, nil, false)
	return err
}

// El booleano indica que ya se intentó renombrar: su resultado puede ser incierto.
func escribirEnRaizDetalle(raiz *os.Root, destino string, datos []byte, renombrar func(string, string) error, syncFile, closeFile func(*os.File) error, retenerTrasFallo bool) (bool, error) {
	if err := raiz.MkdirAll(filepath.Dir(destino), permisoCarpeta); err != nil {
		return false, err
	}
	temporal := destino + ".tmp-" + rand.Text()
	tmp, err := AbrirCreandoEnRaiz(raiz, temporal, os.O_EXCL|os.O_WRONLY, permisoFichero)
	if err != nil {
		return false, err
	}
	pendiente := true
	defer func() {
		if pendiente {
			_ = raiz.Remove(temporal)
		}
	}()
	if err := llenarTemporalConSync(tmp, datos, syncFile, closeFile); err != nil {
		return false, err
	}
	if err := renombrar(temporal, destino); err != nil {
		if retenerTrasFallo {
			pendiente = false
		}
		return true, err
	}
	pendiente = false
	return true, nil
}

func llenarTemporal(tmp *os.File, datos []byte) error {
	return llenarTemporalConSync(tmp, datos, nil, nil)
}

func llenarTemporalConSync(tmp *os.File, datos []byte, syncFile, closeFile func(*os.File) error) error {
	if _, err := tmp.Write(datos); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(permisoFichero); err != nil {
		_ = tmp.Close()
		return err
	}
	// Persistir el contenido antes de que su nombre sustituya al anterior.
	if syncFile == nil {
		syncFile = (*os.File).Sync
	}
	if err := syncFile(tmp); err != nil {
		_ = tmp.Close()
		return err
	}
	if closeFile == nil {
		closeFile = (*os.File).Close
	}
	return closeFile(tmp)
}

// Cerrojo excluye procesos mediante un bloqueo del sistema operativo. El fichero es
// estable: no se borra ni caduca mientras otra app renueva. El sistema libera el
// bloqueo incluso si la app muere, sin confundir una red lenta con un proceso muerto.
func Cerrojo(ctx context.Context) (soltar func(), err error) {
	dir, err := Carpeta()
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, ficheroCerrojo), os.O_CREATE|os.O_RDWR, permisoFichero)
	if err != nil {
		return nil, err
	}
	return CerrojoFichero(ctx, f)
}

// CerrojoSesion usa el mismo bloqueo del sistema que Cerrojo. En Android obtiene
// el inode del UID propietario del broker; las preferencias ordinarias siguen locales.
func CerrojoSesion(ctx context.Context) (soltar func(), err error) {
	f, compartido, err := abrirCerrojoSesion()
	if err != nil {
		return nil, errors.Join(ErrSesionNoDisponible, err)
	}
	if !compartido {
		return Cerrojo(ctx)
	}
	return CerrojoFichero(ctx, f)
}

// CerrojoFichero excludes processes on a caller-selected file using the same OS
// mechanism as the suite locks. It takes ownership of f: release or any error closes
// it. A separate file avoids coupling cache writes to OIDC/preferences locks.
func CerrojoFichero(ctx context.Context, f *os.File) (soltar func(), err error) {
	return cerrojoFichero(ctx, f, false)
}

// CerrojoFicheroCompartido admits independent readers of one native scope. A
// shutdown takes the exclusive form without holding the global OIDC lock.
func CerrojoFicheroCompartido(ctx context.Context, f *os.File) (func(), error) {
	return cerrojoFichero(ctx, f, true)
}

// cerrojoFichero es por donde pasan todos: en iOS, ninguno se queda tomado con la app
// suspendida (sostener.go).
func cerrojoFichero(ctx context.Context, f *os.File, compartido bool) (func(), error) {
	if sostenidos.vigila(f) {
		// Una sola tarea de fondo para toda la espera, y no una por intento.
		defer sostenidos.interesar()()
	}
	for vuelta := 1; ; vuelta++ {
		if err := ctx.Err(); err != nil {
			_ = f.Close()
			return nil, err
		}
		soltar, libre, err := sostenidos.intentar(ctx, f, compartido)
		if err != nil {
			_ = f.Close()
			return nil, err
		}
		if libre {
			return soltar, nil
		}
		if err := sostenidos.otraVuelta(ctx, vuelta); err != nil {
			_ = f.Close()
			return nil, err
		}
	}
}
