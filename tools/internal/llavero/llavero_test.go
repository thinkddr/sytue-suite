// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package llavero_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/llavero"
	"git.sytue.eu/sytue/one/tools/internal/llavero/llaverotest"
)

// Traducción de apple_llavero-test.py (luego tools/pruebasfyne/apple_llavero_test.go):
// el aislamiento del contexto de firma. Todas las llamadas a Security son
// sintéticas (llaverotest.Security), como en el original.

const instalado = llaverotest.UUIDSintetico + ".mobileprovision"

func nuevoJob(t *testing.T) *llaverotest.Job {
	t.Helper()
	raiz, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return llaverotest.NuevoJob(t, raiz)
}

// motivo exige que err sea un ErrorLlavero (con ese motivo, si se da).
func motivo(t *testing.T, que string, err error, quiere string) {
	t.Helper()
	var e *llavero.ErrorLlavero
	if !errors.As(err, &e) {
		t.Fatalf("%s: se esperaba ErrorLlavero y fue %v", que, err)
	}
	if quiere != "" && e.Motivo != quiere {
		t.Fatalf("%s: motivo %q, no %q", que, e.Motivo, quiere)
	}
}

func hay(ruta string) bool {
	_, err := os.Lstat(ruta)
	return err == nil
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	datos, err := os.ReadFile(ruta) //nolint:gosec // G304: fichero de la prueba.
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

func escribir(t *testing.T, ruta, contenido string, modo os.FileMode) {
	t.Helper()
	if err := os.WriteFile(ruta, []byte(contenido), modo); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, modo); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, ruta string, modo os.FileMode) {
	t.Helper()
	if err := os.Mkdir(ruta, modo); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, modo); err != nil {
		t.Fatal(err)
	}
}

func bien(t *testing.T, que string, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", que, err)
	}
}

func TestCrearYLimpiarConservaDefaultsYCadaEntradaAjena(t *testing.T) {
	j := nuevoJob(t)
	defaults, paths := slices.Clone(j.Security.Defaults), slices.Clone(j.Security.Paths)
	estado := j.Crear()
	if !hay(estado) || !slices.Equal(j.Security.Defaults, defaults) || !slices.Equal(j.Security.Paths[:len(j.Security.Paths)-1], paths) {
		t.Fatalf("crear tocó lo ajeno: %q %q", j.Security.Defaults, j.Security.Paths)
	}
	if !strings.Contains(j.Salida.String(), `{"status": "own_keychain_created", "jobDir": "`+filepath.Dir(estado)+`", "defaultPreserved": true, "foreignSearchListPreserved": true}`) {
		t.Fatalf("salida de crear: %s", j.Salida.String())
	}
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if !slices.Equal(j.Security.Defaults, defaults) || !slices.Equal(j.Security.Paths, paths) || hay(filepath.Dir(estado)) {
		t.Fatalf("limpiar no dejó lo de antes: %q %q", j.Security.Defaults, j.Security.Paths)
	}
}

func TestElEstadoNoLlevaLaContrasenaAlEntornoYEsPrivado(t *testing.T) {
	j := nuevoJob(t)
	estado := j.Crear()
	v := j.Exportados()
	if len(v) != 2 || v["SYTUE_APPLE_JOB_DIR"] != filepath.Dir(estado) || !strings.HasPrefix(filepath.Base(filepath.Dir(estado)), "apple-signing-12345-1-") {
		t.Fatalf("GITHUB_ENV: %v", v)
	}
	if strings.Contains(leer(t, j.Env), "password") {
		t.Fatal("la contraseña llegó a GITHUB_ENV")
	}
	contenido := leer(t, estado)
	for _, s := range []string{`"attempt": "1"`, `"runID": "12345"`, `"schemaVersion": 1`, `"before": {"busqueda": [`} {
		if !strings.Contains(contenido, s) {
			t.Fatalf("el estado no tiene %s:\n%s", s, contenido)
		}
	}
	if _, err := llavero.Propietario(estado, false, true); err != nil {
		t.Fatalf("el estado no es privado: %v", err)
	}
	var salida bytes.Buffer
	j.Llavero.Salida = &salida
	bien(t, "ruta", j.Llavero.Accion("ruta", nil))
	if salida.String() != filepath.Join(filepath.Dir(estado), "firma.keychain-db")+"\n" {
		t.Fatalf("ruta: %q", salida.String())
	}
}

func TestUnReemplazoAtomicoHechoPorUnlockNoPierdeLaProcedencia(t *testing.T) {
	j := nuevoJob(t)
	j.Security.ReemplazarAlDesbloquear = true
	estado := j.Crear()
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if hay(filepath.Dir(estado)) {
		t.Fatal("no se borró el directorio del job")
	}
}

func TestUnaListaDeBusquedaVaciaSeConservaSinEscribirla(t *testing.T) {
	j := nuevoJob(t)
	j.Security.Paths = nil
	defaults := slices.Clone(j.Security.Defaults)
	estado := j.Crear()
	if !slices.Equal(j.Security.Paths, []string{filepath.Join(filepath.Dir(estado), "firma.keychain-db")}) {
		t.Fatalf("lista: %q", j.Security.Paths)
	}
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if !slices.Equal(j.Security.Defaults, defaults) || len(j.Security.Paths) != 0 {
		t.Fatalf("defaults %q, lista %q", j.Security.Defaults, j.Security.Paths)
	}
}

func TestLaLimpiezaConservaCambiosPersonalesPosteriores(t *testing.T) {
	j := nuevoJob(t)
	j.Crear()
	j.Security.Paths = append(j.Security.Paths, "/fixture/anadido-por-la-persona.keychain-db")
	j.Security.Defaults = []string{"/fixture/otro-default.keychain-db", "/fixture/otro-default.keychain-db"}
	defaults, paths := slices.Clone(j.Security.Defaults), slices.Clone(j.Security.Paths)
	propio := paths[len(paths)-2]
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if !slices.Equal(j.Security.Defaults, defaults) {
		t.Fatalf("defaults de la persona: %q", j.Security.Defaults)
	}
	if !slices.Equal(j.Security.Paths, slices.DeleteFunc(paths, func(p string) bool { return p == propio })) {
		t.Fatalf("solo se retira el propio: %q", j.Security.Paths)
	}
}

func TestLaCreacionDetectaUnDefaultModificadoYNoLoRestaura(t *testing.T) {
	j := nuevoJob(t)
	j.Security.CambiarDefaultAlCrear = true
	motivo(t, "crear", j.Llavero.Accion("crear", nil), "")
	j.Adoptar()
	actual := slices.Clone(j.Security.Defaults)
	motivo(t, "limpiar", j.Llavero.Accion("limpiar", nil), "")
	if !slices.Equal(j.Security.Defaults, actual) || j.Security.BorroLlavero() {
		t.Fatalf("restauró el default (%q) o borró llaveros", j.Security.Defaults)
	}
}

func TestNoBorraUnLlaveroQueSustituyeAlCreado(t *testing.T) {
	j := nuevoJob(t)
	estado := j.Crear()
	propio := filepath.Join(filepath.Dir(estado), "firma.keychain-db")
	if err := os.Rename(propio, filepath.Join(filepath.Dir(propio), "original.keychain-db")); err != nil {
		t.Fatal(err)
	}
	escribir(t, propio, "", 0o600)
	motivo(t, "limpiar", j.Llavero.Accion("limpiar", nil), "")
	if !hay(propio) || j.Security.BorroLlavero() {
		t.Fatal("se borró el sustituto")
	}
}

func TestNoAceptaElEstadoDeOtroJob(t *testing.T) {
	j := nuevoJob(t)
	j.Crear()
	j.Llavero.Entorno = func() (string, string, string) { return j.Raiz, "99999", "1" }
	motivo(t, "cargar en otro job", j.Llavero.Accion("ruta", nil), "estado_fuera_del_job")
}

func TestNoImportaUnP12DeOtroDirectorio(t *testing.T) {
	j := nuevoJob(t)
	j.Crear()
	fuera := filepath.Join(j.Raiz, "certificates.ajeno")
	mkdir(t, fuera, 0o700)
	motivo(t, "importar de fuera", j.Llavero.Accion("importar", []string{fuera, "codesign"}), "certificados_fuera_del_job")
}

func TestLaImportacionControladaActualizaLaIdentidadYLimpia(t *testing.T) {
	j := nuevoJob(t)
	estado := j.Crear()
	carpeta := filepath.Join(filepath.Dir(estado), "certificates.synthetic")
	mkdir(t, carpeta, 0o700)
	escribir(t, filepath.Join(carpeta, "synthetic.p12"), "synthetic fixture without a private key", 0o600)
	j.Security.ReemplazarAlImportar = true
	bien(t, "importar", j.Llavero.Accion("importar", []string{carpeta, "codesign", "productbuild"}))
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if hay(filepath.Dir(estado)) {
		t.Fatal("no se borró el directorio del job")
	}
}

func TestImportarDeduplicaCopiasP12DelCatalogoYToleraUnItemYaExistente(t *testing.T) {
	j := nuevoJob(t)
	estado := j.Crear()
	carpeta := filepath.Join(filepath.Dir(estado), "certificates.catalogo")
	mkdir(t, carpeta, 0o700)
	for i := range 15 {
		escribir(t, filepath.Join(carpeta, fmt.Sprintf("DISTRIBUTION_9A8B7C6D5E_%08d.p12", i)), "synthetic distribution fixture", 0o600)
	}
	escribir(t, filepath.Join(carpeta, "MAC_INSTALLER_DISTRIBUTION_1122334455_1234_567.p12"), "synthetic installer fixture", 0o600)
	bien(t, "importar", j.Llavero.Accion("importar", []string{carpeta, "codesign", "productsign", "productbuild"}))
	importadas := 0
	for _, l := range j.Security.Llamadas {
		if l[1] == "import" {
			importadas++
			if l[len(l)-6] != "-T" || l[len(l)-1] != "/usr/bin/productbuild" {
				t.Fatalf("import sin las herramientas: %q", l)
			}
		}
	}
	if importadas != 2 {
		t.Fatalf("%d importaciones, no 2 identidades distintas", importadas)
	}

	// Segunda importación en el mismo job (preparar macappstore tras ios):
	// security import sale 1 cuando el ítem ya existe en el llavero. Con la
	// herramienta de verdad sobre un subprocess.run de mentira.
	security := j.Security
	conImport := func(stderr string) func([]string, []string, time.Duration) (int, []byte, []byte, error) {
		return func(argv, _ []string, _ time.Duration) (int, []byte, []byte, error) {
			if argv[1] == "import" {
				return 1, nil, []byte(stderr), nil
			}
			return 0, security.Herramienta(argv, false), nil, nil
		}
	}
	j.Llavero.Herramienta = nil
	j.Llavero.Correr = conImport("security: SecKeychainItemImport: The specified item already exists in the keychain.\n")
	bien(t, "un ítem ya existente se tolera", j.Llavero.Accion("importar", []string{carpeta, "codesign", "productsign", "productbuild"}))
	j.Llavero.Correr = conImport("security: SecKeychainItemImport: MAC verification failed\n")
	motivo(t, "otro error de security", j.Llavero.Accion("importar", []string{carpeta, "codesign"}), "herramienta_del_llavero_fallo")

	j.Llavero.Herramienta, j.Llavero.Correr = security.Herramienta, nil
	exceso := filepath.Join(filepath.Dir(estado), "certificates.exceso")
	mkdir(t, exceso, 0o700)
	for i := range 9 {
		escribir(t, filepath.Join(exceso, fmt.Sprintf("DISTRIBUTION_CERT%06d_abcdefgh.p12", i)), "synthetic excess fixture", 0o600)
	}
	motivo(t, "demasiadas identidades", j.Llavero.Accion("importar", []string{exceso, "codesign"}), "cantidad_de_identidades_invalida")
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
}

func raizDelRepo(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for !hay(filepath.Join(dir, ".github", "actions", "apple")) {
		arriba := filepath.Dir(dir)
		if arriba == dir {
			t.Fatal("no se encuentra la raíz del repositorio")
		}
		dir = arriba
	}
	return dir
}

func TestElDERPublicoFijadoNoSeDuplicaYUnDERAlteradoNoSeImporta(t *testing.T) {
	j := nuevoJob(t)
	j.Crear()
	fijado := filepath.Join(raizDelRepo(t), ".github", "actions", "apple", "AppleRootCA.cer")
	bien(t, "publicos", j.Llavero.Accion("publicos", []string{fijado}))
	bien(t, "publicos otra vez", j.Llavero.Accion("publicos", []string{fijado}))
	if len(j.Security.Certificados) != 1 {
		t.Fatalf("%d copias del DER fijado, no 1", len(j.Security.Certificados))
	}
	alterado := filepath.Join(j.Raiz, "AppleRootCA.cer")
	escribir(t, alterado, leer(t, fijado)+"changed", 0o600)
	motivo(t, "DER alterado", j.Llavero.Accion("publicos", []string{alterado}), "certificado_publico_no_fijado")
	if len(j.Security.Certificados) != 1 {
		t.Fatal("el DER alterado entró en el llavero")
	}
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	// Los cuatro espejados son los de la lista fijada, y nada más.
	todos := make([]string, 0, len(llavero.HuellasPublicas)+1)
	for nombre := range llavero.HuellasPublicas {
		todos = append(todos, filepath.Join(filepath.Dir(fijado), nombre))
	}
	bien(t, "verificar-publicos", llavero.VerificarPublicos(todos))
	motivo(t, "ninguno", llavero.VerificarPublicos(nil), "certificados_publicos_invalidos")
	motivo(t, "cinco", llavero.VerificarPublicos(append(todos, todos[0])), "certificados_publicos_invalidos")
	enlace := filepath.Join(j.Raiz, "DeveloperIDCA.cer")
	if err := os.Symlink(filepath.Join(filepath.Dir(fijado), "DeveloperIDCA.cer"), enlace); err != nil {
		t.Fatal(err)
	}
	motivo(t, "enlace", llavero.VerificarPublicos([]string{enlace}), "certificado_publico_no_fijado")
}

func TestUnPerfilExistenteSeInstalaTemporalmenteYSoloSeRetiraLaCopiaPropia(t *testing.T) {
	j := nuevoJob(t)
	estado, fuente, cache := j.PerfilSintetico()
	bien(t, "instalar", j.Llavero.Accion("instalar-perfil", []string{fuente, "eu.sytue.contacts"}))
	if leer(t, filepath.Join(cache, instalado)) != leer(t, fuente) {
		t.Fatal("la copia no es idéntica")
	}
	if !strings.Contains(j.Salida.String(), `{"status": "existing_profile_temporarily_available_to_Xcode", "createdAppleResources": 0}`) {
		t.Fatalf("salida: %s", j.Salida.String())
	}
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if hay(filepath.Join(cache, instalado)) || hay(filepath.Dir(estado)) || hay(cache) {
		t.Fatal("quedó el perfil, el estado o la caché creada")
	}
}

func TestUnPadreDePerfilesSustituidoPorSymlinkNoSeLee(t *testing.T) {
	j := nuevoJob(t)
	estado, fuente, cache := j.PerfilSintetico()
	contenido := leer(t, fuente)
	fuera := filepath.Join(j.Raiz, "outside-profiles")
	if err := os.Rename(filepath.Dir(fuente), fuera); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fuera, filepath.Dir(fuente)); err != nil {
		t.Fatal(err)
	}
	j.Llavero.PerfilVerificado = func(string, string) string {
		t.Fatal("no leer fuera del job")
		return ""
	}
	motivo(t, "instalar a través del symlink", j.Llavero.Accion("instalar-perfil", []string{fuente, "eu.sytue.contacts"}), "")
	if hay(cache) {
		t.Fatal("se creó la caché")
	}
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if hay(filepath.Dir(estado)) || leer(t, filepath.Join(fuera, filepath.Base(fuente))) != contenido {
		t.Fatal("quedó el estado o se tocó lo de fuera")
	}
}

// cacheParcial registra en el estado los cuatro directorios de la caché como
// creados por el job (como si hubiera fallado antes de guardar profileCacheIdentity).
func cacheParcial(t *testing.T, j *llaverotest.Job) (estado, cache string) {
	t.Helper()
	estado, _, cache = j.PerfilSintetico()
	entradas := make([]string, 0, 4)
	for _, d := range []string{filepath.Dir(filepath.Dir(filepath.Dir(cache))), filepath.Dir(filepath.Dir(cache)), filepath.Dir(cache), cache} {
		mkdir(t, d, 0o700)
		id, err := llavero.Propietario(d, true, true)
		bien(t, "propietario", err)
		entradas = append(entradas, fmt.Sprintf(`{"identity": [%s, %s], "path": %q}`, id[0], id[1], d))
	}
	contenido := strings.TrimSuffix(leer(t, estado), "}\n") + `, "createdProfileDirectories": [` + strings.Join(entradas, ", ") + "]}\n"
	// Mismo inodo: la identidad del estado no cambia.
	f, err := os.OpenFile(estado, os.O_WRONLY|os.O_TRUNC, 0)
	bien(t, "abrir estado", err)
	_, err = f.WriteString(contenido)
	bien(t, "escribir estado", err)
	bien(t, "cerrar estado", f.Close())
	return estado, cache
}

func TestLosDirectoriosRegistradosAntesDelFalloSeLimpianPorIdentidad(t *testing.T) {
	j := nuevoJob(t)
	estado, cache := cacheParcial(t, j)
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	developer := filepath.Dir(filepath.Dir(filepath.Dir(cache)))
	if hay(developer) || !hay(filepath.Dir(developer)) || hay(filepath.Dir(estado)) {
		t.Fatal("no se retiraron los directorios creados, se tocó el padre o quedó el estado")
	}
}

func TestUnaCacheParcialSustituidaSeConserva(t *testing.T) {
	j := nuevoJob(t)
	estado, cache := cacheParcial(t, j)
	original := filepath.Join(filepath.Dir(cache), "original-cache")
	if err := os.Rename(cache, original); err != nil {
		t.Fatal(err)
	}
	mkdir(t, cache, 0o700)
	otro := filepath.Join(cache, "user-file.mobileprovision")
	escribir(t, otro, "synthetic user replacement; preserve", 0o600)
	motivo(t, "limpiar", j.Llavero.Accion("limpiar", nil), "cache_perfiles_sustituido_conservar")
	if !hay(original) || !hay(filepath.Dir(estado)) || leer(t, otro) != "synthetic user replacement; preserve" {
		t.Fatal("se tocó la caché de la persona o el estado")
	}
}

func TestUnPerfilPreexistenteIdenticoYOtrosArchivosSeConservan(t *testing.T) {
	j := nuevoJob(t)
	estado, fuente, cache := j.PerfilSintetico()
	// Datos de Xcode preexistentes y propios, sin depender del umask; lo que
	// crea el ayudante sigue siendo 0700/0600.
	for _, d := range []string{filepath.Dir(filepath.Dir(filepath.Dir(cache))), filepath.Dir(filepath.Dir(cache)), filepath.Dir(cache), cache} {
		mkdir(t, d, 0o755)
	}
	destino := filepath.Join(cache, instalado)
	escribir(t, destino, leer(t, fuente), 0o644)
	antes, err := os.Stat(destino)
	bien(t, "stat", err)
	otro := filepath.Join(cache, "unrelated-existing.mobileprovision")
	escribir(t, otro, "unrelated user data, do not modify", 0o644)
	bien(t, "instalar", j.Llavero.Accion("instalar-perfil", []string{fuente, "eu.sytue.contacts"}))
	if !strings.Contains(j.Salida.String(), `{"status": "existing_Xcode_profile_reused_without_changes", "createdAppleResources": 0}`) {
		t.Fatalf("salida: %s", j.Salida.String())
	}
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	despues, err := os.Stat(destino)
	bien(t, "stat", err)
	info, err := os.Stat(cache)
	bien(t, "stat", err)
	if !os.SameFile(antes, despues) || despues.Mode().Perm() != 0o644 || info.Mode().Perm() != 0o755 ||
		leer(t, otro) != "unrelated user data, do not modify" || hay(filepath.Dir(estado)) {
		t.Fatal("se tocó lo preexistente o quedó el estado")
	}
}

func TestNoSobrescribeUnPerfilPreexistenteDistinto(t *testing.T) {
	j := nuevoJob(t)
	_, fuente, cache := j.PerfilSintetico()
	for _, d := range []string{filepath.Dir(filepath.Dir(filepath.Dir(cache))), filepath.Dir(filepath.Dir(cache)), filepath.Dir(cache), cache} {
		mkdir(t, d, 0o755)
	}
	destino := filepath.Join(cache, instalado)
	escribir(t, destino, "preexisting user file", 0o644)
	motivo(t, "instalar", j.Llavero.Accion("instalar-perfil", []string{fuente, "eu.sytue.contacts"}), "perfil_preexistente_distinto_conservar")
	bien(t, "limpiar", j.Llavero.Accion("limpiar", nil))
	if leer(t, destino) != "preexisting user file" {
		t.Fatal("se pisó el perfil de la persona")
	}
}

func TestNoBorraElPerfilQueLaPersonaHaSustituido(t *testing.T) {
	j := nuevoJob(t)
	_, fuente, cache := j.PerfilSintetico()
	bien(t, "instalar", j.Llavero.Accion("instalar-perfil", []string{fuente, "eu.sytue.contacts"}))
	destino := filepath.Join(cache, instalado)
	if err := os.Rename(destino, filepath.Join(cache, "saved-copy.mobileprovision")); err != nil {
		t.Fatal(err)
	}
	escribir(t, destino, "user replacement, do not delete", 0o600)
	motivo(t, "limpiar", j.Llavero.Accion("limpiar", nil), "perfil_cache_sustituido_conservar")
	if leer(t, destino) != "user replacement, do not delete" {
		t.Fatal("se borró el perfil de la persona")
	}
}

func TestInstalarPerfilFueraDelJobOMalLlamadoNoSeLee(t *testing.T) {
	j := nuevoJob(t)
	_, fuente, _ := j.PerfilSintetico()
	fuera := filepath.Join(j.Raiz, "profile.mobileprovision")
	escribir(t, fuera, "x", 0o600)
	motivo(t, "fuera del job", j.Llavero.Accion("instalar-perfil", []string{fuera, "eu.sytue.contacts"}), "perfil_fuera_del_job")
	motivo(t, "sin appid", j.Llavero.Accion("instalar-perfil", []string{fuente}), "faltan_perfil_o_appid")
	motivo(t, "sin herramientas", j.Llavero.Accion("importar", []string{"x"}), "faltan_certificados_o_herramientas")
}
