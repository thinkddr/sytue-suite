// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package espacio

import (
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// Los ajustes compartidos de Sytue Office en Android (compartir.go), con cada app en una
// carpeta y el proveedor de las demás hecho con el mismo `listar` que ata el contrato con
// Java (TestElEstadoDeAndroidEsElMismoEnGoYEnJava). Quién puede pedir y a quién se le pide
// está en AjustesCompartidosPrueba (JVM); Binder, el permiso de firma y PackageManager, sin
// probar en un dispositivo.

// appDePrueba es la raíz de una app de la edición, con su carpeta de ajustes.
func appDePrueba(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	if err := os.MkdirAll(filepath.Join(raiz, "ajustes"), 0o700); err != nil {
		t.Fatal(err)
	}
	return raiz
}

func escribirAjuste(t *testing.T, raiz, ruta, contenido string, hora int64) {
	t.Helper()
	f := filepath.Join(raiz, "ajustes", filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(f, time.UnixMilli(hora), time.UnixMilli(hora)); err != nil {
		t.Fatal(err)
	}
}

// ajuste es el contenido de un ajuste de la app; «∅» si no está.
func ajuste(t *testing.T, raiz, ruta string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(raiz, "ajustes", filepath.FromSlash(ruta)))
	if errors.Is(err, os.ErrNotExist) {
		return "∅"
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// estadoDePrueba es lo que contesta AjustesReglas.estado (Java) para esa raíz.
func estadoDePrueba(raiz string, ahora int64) ([]byte, error) {
	e := estadoPar{Formato: formatoCompartido, Ahora: ahora, Ficheros: []hecho{}}
	if raw, err := os.ReadFile(filepath.Join(raiz, ficheroCompartidos)); err == nil {
		e.Registro = string(raw)
	}
	if st, err := os.Stat(filepath.Join(raiz, "ajustes")); err == nil && st.IsDir() {
		e.Carpeta = true
		root, err := os.OpenRoot(filepath.Join(raiz, "ajustes"))
		if err != nil {
			return nil, err
		}
		defer root.Close()
		ls, err := listar(root)
		if err != nil {
			return nil, err
		}
		for _, r := range slices.Sorted(maps.Keys(ls)) {
			e.Ficheros = append(e.Ficheros, ls[r])
		}
	}
	return json.Marshal(e)
}

// paresDePrueba son las demás apps instaladas: paquete → raíz.
type paresDePrueba struct {
	propia string
	apps   map[string]string
	ahora  int64
	// estados y abrirs, si no son nil, sustituyen a los de las carpetas.
	estados map[string][]byte
	abrirs  func(par, ruta string) (io.ReadCloser, error)
}

func (p *paresDePrueba) carpeta() (string, error) { return p.propia, nil }

func (p *paresDePrueba) lista() ([]string, error) { return slices.Sorted(maps.Keys(p.apps)), nil }

func (p *paresDePrueba) estado(par string) ([]byte, error) {
	if e, ok := p.estados[par]; ok {
		return e, nil
	}
	return estadoDePrueba(p.apps[par], p.ahora)
}

func (p *paresDePrueba) abrir(par, ruta string) (io.ReadCloser, error) {
	if p.abrirs != nil {
		return p.abrirs(par, ruta)
	}
	return os.Open(filepath.Join(p.apps[par], "ajustes", filepath.FromSlash(ruta)))
}

// compartir es lo que hace AbrirMovil en Android: la app raiz, a la hora ahora, con las
// demás (paquete → raíz).
func compartir(t *testing.T, raiz string, ahora int64, otras map[string]string) resumen {
	t.Helper()
	p := &paresDePrueba{propia: filepath.Join(raiz, "ajustes"), apps: otras, ahora: ahora}
	res, err := compartirAjustes(raiz, p.propia, p, func() time.Time { return time.UnixMilli(ahora) })
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Fallos) > 0 {
		t.Fatalf("fallos al compartir: %v", res.Fallos)
	}
	return res
}

// Una app recién instalada se trae los ajustes de otra, secretos incluidos, con su hora
// y en 0600; y desinstalar la primera no se los lleva: la segunda los guarda y se los da a
// la tercera.
// VISTO EN ROJO haciendo que `gana` devuelva siempre false: «Notes no se trajo los
// ajustes de Docus», con Traidos 0.
func TestUnaAppSeTraeLosAjustesDeOtraYNoSeVanAlDesinstalarla(t *testing.T) {
	docus, notes, mail := appDePrueba(t), appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, "perfil.json", `{"nombre":"Ana"}`, 1000)
	escribirAjuste(t, docus, "secretos/ia", "clave", 1100)
	res := compartir(t, notes, 2000, map[string]string{"eu.sytue.office.docus": docus})
	if ajuste(t, notes, "perfil.json") != `{"nombre":"Ana"}` || ajuste(t, notes, "secretos/ia") != "clave" || res.Traidos != 2 {
		t.Fatalf("Notes no se trajo los ajustes de Docus: %+v", res)
	}
	st, err := os.Stat(filepath.Join(notes, "ajustes", "secretos", "ia"))
	if err != nil || st.ModTime().UnixMilli() != 1100 || (runtime.GOOS != "windows" && st.Mode().Perm() != 0o600) {
		t.Fatalf("el secreto traído no lleva su hora ni 0600: %v %v", st, err)
	}
	// Docus se desinstala: Mail, recién instalada, los recibe de Notes.
	if err := os.RemoveAll(docus); err != nil {
		t.Fatal(err)
	}
	compartir(t, mail, 3000, map[string]string{"eu.sytue.office.notes": notes})
	if ajuste(t, mail, "perfil.json") != `{"nombre":"Ana"}` || ajuste(t, mail, "secretos/ia") != "clave" {
		t.Fatal("al desinstalar Docus se perdieron los ajustes que Notes ya tenía")
	}
}

// Dos apps que cambian ajustes: gana el último que guardó, fichero a fichero, y las dos
// acaban igual.
// VISTO EN ROJO invirtiendo la comparación de `gana` (a.V < b.V): las dos acaban con el
// perfil «Eva» y la IA «A», los más viejos, y Docus sin red.json.
func TestGanaElUltimoQueGuardoFicheroAFichero(t *testing.T) {
	docus, notes := appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, "perfil.json", "Ana", 2000)
	escribirAjuste(t, docus, "ia.json", "A", 1000)
	escribirAjuste(t, notes, "perfil.json", "Eva", 1000)
	escribirAjuste(t, notes, "ia.json", "B", 3000)
	escribirAjuste(t, notes, "red.json", "R", 1500)
	compartir(t, docus, 4000, map[string]string{"eu.sytue.office.notes": notes})
	compartir(t, notes, 4000, map[string]string{"eu.sytue.office.docus": docus})
	for _, app := range []string{docus, notes} {
		if ajuste(t, app, "perfil.json") != "Ana" || ajuste(t, app, "ia.json") != "B" || ajuste(t, app, "red.json") != "R" {
			t.Errorf("%s: perfil %q, ia %q, red %q; esperaba Ana, B y R", app,
				ajuste(t, app, "perfil.json"), ajuste(t, app, "ia.json"), ajuste(t, app, "red.json"))
		}
	}
}

// En el mismo milisegundo con contenidos distintos, todas eligen lo mismo; y un borrado
// gana a un contenido de su misma hora.
// VISTO EN ROJO cambiando el desempate final de `gana` por `return false`: Docus se queda
// con «A» y Notes con «B», cada una con lo suyo.
func TestEnElMismoMilisegundoTodasEligenLoMismo(t *testing.T) {
	docus, notes := appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, "perfil.json", "A", 5000)
	escribirAjuste(t, notes, "perfil.json", "B", 5000)
	compartir(t, docus, 6000, map[string]string{"eu.sytue.office.notes": notes})
	compartir(t, notes, 6000, map[string]string{"eu.sytue.office.docus": docus})
	if a, b := ajuste(t, docus, "perfil.json"), ajuste(t, notes, "perfil.json"); a != b {
		t.Fatalf("Docus tiene %q y Notes %q: no convergen", a, b)
	}
	if !gana(version{V: 7}, version{V: 7, H: "f"}) || gana(version{V: 7, H: "f"}, version{V: 7}) {
		t.Error("un borrado no gana a un contenido de su misma hora")
	}
}

// Quitar una cuenta en una app la quita en las demás, y la copia vieja de otra no la
// resucita, ni la de quien la quitó ni la de quien la recibió.
// VISTO EN ROJO quitando de `actualizar` la línea que pone las lápidas: «Notes conserva el
// secreto que Docus borró», con Borrados 0.
func TestUnBorradoNoVuelveDeLaCopiaDeOtra(t *testing.T) {
	docus, notes, mail := appDePrueba(t), appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, "secretos/cuenta", "token", 1000)
	compartir(t, docus, 1100, nil)
	compartir(t, notes, 1500, map[string]string{"eu.sytue.office.docus": docus})
	compartir(t, mail, 1600, map[string]string{"eu.sytue.office.docus": docus})
	if ajuste(t, notes, "secretos/cuenta") != "token" || ajuste(t, mail, "secretos/cuenta") != "token" {
		t.Fatal("el secreto no llegó a Notes y Mail")
	}
	// Docus quita la cuenta con Docus abierta; Notes se abre después y lo nota en el
	// estado de Docus, aunque Docus aún no lo haya apuntado.
	if err := os.Remove(filepath.Join(docus, "ajustes", "secretos", "cuenta")); err != nil {
		t.Fatal(err)
	}
	res := compartir(t, notes, 2000, map[string]string{"eu.sytue.office.docus": docus})
	if ajuste(t, notes, "secretos/cuenta") != "∅" || res.Borrados != 1 {
		t.Fatalf("Notes conserva el secreto que Docus borró: %+v", res)
	}
	// Mail, que aún lo tiene, ni se lo devuelve a nadie ni se lo queda.
	todas := map[string]string{"eu.sytue.office.docus": docus, "eu.sytue.office.notes": notes, "eu.sytue.office.mail": mail}
	for _, app := range []string{docus, mail, notes} {
		otras := map[string]string{}
		for k, v := range todas {
			if v != app {
				otras[k] = v
			}
		}
		compartir(t, app, 3000, otras)
	}
	for _, app := range []string{docus, notes, mail} {
		if ajuste(t, app, "secretos/cuenta") != "∅" {
			t.Errorf("%s: el secreto borrado volvió", app)
		}
	}
}

// La primera vez que una app comparte, lo que tenía se guarda aparte antes de que lo
// sustituya lo más nuevo de otra: la migración no pierde nada. Solo la primera vez.
// VISTO EN ROJO saltando la llamada a llevarAjustes de compartirAjustes: no existe
// ajustes-antes-de-compartir/perfil.json y perfil.json ya es «Ana». Quitando `primera` de su
// condición: «lo de después de compartir también se guarda aparte». Quitando `len(ls) > 0`:
// «una app nueva guarda una carpeta de antes».
func TestLaPrimeraVezGuardaAparteLosAjustesDeAntes(t *testing.T) {
	docus, notes := appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, notes, "perfil.json", "Eva", 1000)
	escribirAjuste(t, docus, "perfil.json", "Ana", 2000)
	compartir(t, notes, 3000, map[string]string{"eu.sytue.office.docus": docus})
	antes := filepath.Join(notes, CarpetaAntesDeCompartir, "perfil.json")
	if raw, err := os.ReadFile(antes); err != nil || string(raw) != "Eva" || ajuste(t, notes, "perfil.json") != "Ana" {
		t.Fatalf("la migración no guardó «Eva» aparte: %q %v; ahora %q", raw, err, ajuste(t, notes, "perfil.json"))
	}
	escribirAjuste(t, docus, "perfil.json", "Ana López", 4000)
	escribirAjuste(t, notes, "red.json", "R", 4500)
	compartir(t, notes, 5000, map[string]string{"eu.sytue.office.docus": docus})
	if raw, _ := os.ReadFile(antes); string(raw) != "Eva" {
		t.Fatalf("lo de antes de compartir se reescribió: %q", raw)
	}
	if _, err := os.Stat(filepath.Join(notes, CarpetaAntesDeCompartir, "red.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lo de después de compartir también se guarda aparte: %v", err)
	}
	// Una app recién instalada no deja una carpeta de antes vacía.
	nueva := appDePrueba(t)
	compartir(t, nueva, 6000, map[string]string{"eu.sytue.office.docus": docus})
	if _, err := os.Stat(filepath.Join(nueva, CarpetaAntesDeCompartir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("una app nueva guarda una carpeta de antes: %v", err)
	}
}

// Lo que es de cada app no se comparte: `instalacion` (el sujeto de sus almacenes), los
// temporales y lo que pasa del tope, que tampoco lo pisa nadie.
// VISTO EN ROJO quitando `r == ficheroInstalacion` de rutaValida: «se compartió lo de cada
// app: instalacion "d"», la de Docus.
func TestLoQueEsDeCadaAppNoSeComparte(t *testing.T) {
	docus, notes := appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, ficheroInstalacion, "d", 9000)
	escribirAjuste(t, docus, ".perfil.json.1.tmp", "a medias", 9000)
	escribirAjuste(t, docus, "grande.bin", "pequeño en Docus", 9000)
	escribirAjuste(t, notes, ficheroInstalacion, "n", 1000)
	escribirAjuste(t, notes, "grande.bin", "", 1000)
	if err := os.Truncate(filepath.Join(notes, "ajustes", "grande.bin"), topeCompartido+1); err != nil {
		t.Fatal(err)
	}
	compartir(t, notes, 10000, map[string]string{"eu.sytue.office.docus": docus})
	if ajuste(t, notes, ficheroInstalacion) != "n" || ajuste(t, notes, ".perfil.json.1.tmp") != "∅" {
		t.Fatalf("se compartió lo de cada app: instalacion %q", ajuste(t, notes, ficheroInstalacion))
	}
	if st, err := os.Stat(filepath.Join(notes, "ajustes", "grande.bin")); err != nil || st.Size() != topeCompartido+1 {
		t.Fatalf("el fichero grande de Notes lo pisó Docus: %v %v", st, err)
	}
}

// Lo que diga otra app no saca nada de la carpeta de ajustes: rutas con «..», absolutas o
// raras se ignoran sin intentarlo, y un fichero cuya huella no es la anunciada no se
// escribe.
// VISTO EN ROJO quitando `rutaValida` del filtro de estadoDe y de fusionar: las tres rutas
// con «..» o absolutas se intentan y os.Root las para («path escapes from parent»), pero
// Notes acaba con la `instalacion` «fuera». Y saltando la comparación de huellas de
// `aplicar`: sin fallos y con perfil.json «otra cosa».
func TestLoQueDiceOtraAppNoSaleDeLaCarpeta(t *testing.T) {
	notes := appDePrueba(t)
	escribirAjuste(t, notes, "perfil.json", "Eva", 1000)
	hFuera := huella([]byte("fuera"))
	registroMalo, _ := json.Marshal(registro{
		Formato: formatoCompartido,
		Ficheros: map[string]version{
			"../../borrar.json": {V: 9000},
			"perfil.json":       {V: 500, H: huella([]byte("Eva"))},
		},
	})
	estadoMalo, _ := json.Marshal(estadoPar{
		Formato:  formatoCompartido,
		Ahora:    9000,
		Carpeta:  true,
		Registro: string(registroMalo),
		Ficheros: []hecho{
			{R: "../fuera.json", H: hFuera, M: 9000},
			{R: "/tmp/fuera.json", H: hFuera, M: 9000},
			{R: "secretos/../../fuera.json", H: hFuera, M: 9000},
			{R: "instalacion", H: hFuera, M: 9000},
			{R: "perfil.json", H: huella([]byte("Ana")), M: 9000},
		},
	})
	p := &paresDePrueba{
		propia: filepath.Join(notes, "ajustes"), apps: map[string]string{"eu.sytue.office.mala": ""},
		estados: map[string][]byte{"eu.sytue.office.mala": estadoMalo},
		abrirs: func(_, ruta string) (io.ReadCloser, error) {
			if ruta == "perfil.json" {
				return io.NopCloser(strings.NewReader("otra cosa")), nil
			}
			return io.NopCloser(strings.NewReader("fuera")), nil
		},
	}
	res, err := compartirAjustes(notes, p.propia, p, func() time.Time { return time.UnixMilli(10000) })
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Fallos) != 1 || !errors.Is(res.Fallos[0], errHuella) {
		t.Errorf("esperaba solo el fallo de huella de perfil.json: %v", res.Fallos)
	}
	if ajuste(t, notes, "perfil.json") != "Eva" || ajuste(t, notes, ficheroInstalacion) != "∅" {
		t.Errorf("se escribió lo que no cuadra: perfil %q, instalacion %q", ajuste(t, notes, "perfil.json"), ajuste(t, notes, ficheroInstalacion))
	}
	for _, f := range []string{filepath.Join(notes, "fuera.json"), filepath.Join(filepath.Dir(notes), "fuera.json")} {
		if _, err := os.Stat(f); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("se escribió fuera de la carpeta: %s", f)
		}
	}
}

// Una app cuya carpeta de ajustes no existe no ha borrado nada: su registro dice que
// tenía ficheros, pero eso no se convierte en lápidas.
// VISTO EN ROJO quitando `if !e.Carpeta` de estadoDe: «una app sin carpeta de ajustes
// borró los de Notes».
func TestUnaAppSinCarpetaNoBorraNada(t *testing.T) {
	docus, notes := appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, "perfil.json", "Ana", 1000)
	compartir(t, docus, 1100, nil)
	compartir(t, notes, 1200, map[string]string{"eu.sytue.office.docus": docus})
	if err := os.RemoveAll(filepath.Join(docus, "ajustes")); err != nil {
		t.Fatal(err)
	}
	compartir(t, notes, 2000, map[string]string{"eu.sytue.office.docus": docus})
	if ajuste(t, notes, "perfil.json") != "Ana" {
		t.Fatal("una app sin carpeta de ajustes borró los de Notes")
	}
}

// Si el proveedor de esta app sirviera otra carpeta que la que usa Go, las demás leerían
// otra cosa: no se comparte nada.
// VISTO EN ROJO saltando la comparación con mismaCarpeta: «compartió con el proveedor
// sirviendo otra carpeta».
func TestSinLaMismaCarpetaNoSeComparte(t *testing.T) {
	docus, notes := appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, "perfil.json", "Ana", 1000)
	p := &paresDePrueba{propia: t.TempDir(), apps: map[string]string{"eu.sytue.office.docus": docus}, ahora: 2000}
	if _, err := compartirAjustes(notes, filepath.Join(notes, "ajustes"), p, time.Now); err == nil {
		t.Fatal("compartió con el proveedor sirviendo otra carpeta")
	}
	if ajuste(t, notes, "perfil.json") != "∅" {
		t.Fatal("se trajo ajustes con el proveedor sirviendo otra carpeta")
	}
}

// En Android, AbrirMovil se trae los ajustes de las demás ANTES de leer el perfil, y el
// identificador sigue siendo el de esta app.
// VISTO EN ROJO llamando a compartirAjustes después de LeerJSON del perfil: «Notes abrió
// sin los ajustes de Docus», con el perfil vacío.
func TestAbrirMovilEnAndroidTraeLosAjustesAntesDeLeerlos(t *testing.T) {
	t.Setenv("SYTUE_OFFICE_DATOS", "")
	docus, notes := appDePrueba(t), appDePrueba(t)
	escribirAjuste(t, docus, "perfil.json", `{"nombre":"Ana"}`, 1000)
	escribirAjuste(t, docus, ficheroInstalacion, "de-docus\n", 1000)
	p := &paresDePrueba{propia: filepath.Join(notes, "ajustes"), apps: map[string]string{"eu.sytue.office.docus": docus}, ahora: 2000}
	e, err := abrirMovil(notes, "", p, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if e.Perfil.Nombre != "Ana" || e.ID == "" || e.ID == "de-docus" || e.Rutas.Ajustes != filepath.Join(notes, "ajustes") {
		t.Fatalf("Notes abrió sin los ajustes de Docus o con su instalación: %+v %q", e.Perfil, e.ID)
	}
}

// El estado de una app es el mismo en Go y en Java: el árbol de AjustesCompartidosPrueba,
// listado aquí, da los ficheros de testdata/estado-android.json, que genera el Java; y su
// registro se lee. Si las reglas de qué se comparte divergen, Go tomaría por borrado lo
// que Java no lista.
// VISTO EN ROJO cambiando en `listar` el tope por `>=`: Go da justo.bin sin huella, como
// si pasara del tope, y el Java con ella.
func TestElEstadoDeAndroidEsElMismoEnGoYEnJava(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("el árbol lleva enlaces simbólicos y un nombre con un carácter de control")
	}
	raw, err := os.ReadFile(filepath.Join("testdata", "estado-android.json"))
	if err != nil {
		t.Fatal(err)
	}
	var e estadoPar
	if err := json.Unmarshal(raw, &e); err != nil {
		t.Fatal(err)
	}
	raiz := t.TempDir()
	clave := strings.Repeat("a", 64)
	if err := os.WriteFile(filepath.Join(raiz, ficheroCompartidos), []byte(`{"formato":1,"ficheros":{"viejo.json":{"v":1600000000000,"h":"`+clave+`"}}}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	escribirAjuste(t, raiz, "perfil.json", "{\"nombre\":\"Ana\"}\n", 1700000000000)
	escribirAjuste(t, raiz, "secretos/0123456789abcdef01234567", "token-secreto", 1700000001000)
	escribirAjuste(t, raiz, `anclas/raiz "1".pem`, "-----BEGIN CERTIFICATE-----\n", 1700000002000)
	escribirAjuste(t, raiz, "secretos/instalacion", "y", 1700000003000)
	escribirAjuste(t, raiz, "p1/p2/p3/p4/p5/p6/p7/hondo.json", "{}", 1700000006000)
	escribirAjuste(t, raiz, "p1/p2/p3/p4/p5/p6/p7/p8/mas.json", "{}", 1700000007000)
	escribirAjuste(t, raiz, "instalacion", "id\n", 1700000008000)
	escribirAjuste(t, raiz, ".perfil.json.1234.tmp", "x", 1700000008000)
	escribirAjuste(t, raiz, ".oculta/dentro.json", "x", 1700000008000)
	escribirAjuste(t, raiz, "mal\x01nombre", "z", 1700000008000)
	for nombre, tam := range map[string]int64{"grande.bin": topeCompartido + 1, "justo.bin": topeCompartido} {
		hora := map[string]int64{"grande.bin": 1700000004000, "justo.bin": 1700000005000}[nombre]
		escribirAjuste(t, raiz, nombre, "", hora)
		f := filepath.Join(raiz, "ajustes", nombre)
		if err := os.Truncate(f, tam); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(f, time.UnixMilli(hora), time.UnixMilli(hora)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(raiz, "ajustes", "perfil.json"), filepath.Join(raiz, "ajustes", "enlace.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(raiz, filepath.Join(raiz, "ajustes", "fuera")); err != nil {
		t.Fatal(err)
	}
	crudo, err := estadoDePrueba(raiz, e.Ahora)
	if err != nil {
		t.Fatal(err)
	}
	var deGo estadoPar
	if err := json.Unmarshal(crudo, &deGo); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(deGo.Ficheros, e.Ficheros) || deGo.Registro != e.Registro || !e.Carpeta || e.Formato != formatoCompartido {
		t.Fatalf("Go y Java no dan el mismo estado:\nGo:   %+v\nJava: %+v", deGo, e)
	}
	// El registro de la otra app, leído con su listado: lo que ya no está es un borrado de
	// su hora, y lo grande no opina.
	r := actualizar(registroDe(e.Registro), map[string]hecho{"perfil.json": e.Ficheros[4], "grande.bin": e.Ficheros[1]}, e.Ahora)
	if r.Ficheros["viejo.json"] != (version{V: e.Ahora}) || r.Ficheros["perfil.json"].H != e.Ficheros[4].H {
		t.Fatalf("el registro de testdata no se lee: %+v", r.Ficheros)
	}
	if _, opina := r.Ficheros["grande.bin"]; opina {
		t.Fatal("un fichero que pasa del tope opina")
	}
}
