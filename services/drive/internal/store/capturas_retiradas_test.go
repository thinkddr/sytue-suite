// SPDX-License-Identifier: Apache-2.0

package store

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Qué hace la retirada con cada captura. Solo se retira la de una época soltada
// hace más de la retención de la papelera, que la plataforma da por muerta
// (sytue_merge_row_dead), sin retención legal ni fusión en curso; la que no está
// muerta, la que no consta como soltada y la soltada hace poco se dejan, y la
// retenida o en fusión espera.
//
// VISTO EN ROJO (2026-12-14): sin la retención en el caso de esperar de
// decidirRetirada, una captura retenida salía a retirar; con el corte en «después
// de» en vez de «antes de», la soltada hace poco salía a retirar y la antigua se
// dejaba; y sin mirar `muerta`, la que la plataforma da por viva (la vigente, o una
// con `alive_if`) salía a retirar.
func TestLaRetiradaDecideQueHacerConCadaCapturaSoltada(t *testing.T) {
	corte := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	antigua, reciente := corte.Add(-time.Hour), corte.Add(time.Hour)
	for _, c := range []struct {
		nombre string
		vista  vistaDeRetirada
		quiere accionRetirada
	}{
		{"soltada hace tiempo", vistaDeRetirada{muerta: true, soltada: antigua}, retirarCaptura},
		{"soltada hace poco", vistaDeRetirada{muerta: true, soltada: reciente}, dejarCaptura},
		{"soltada justo en el corte", vistaDeRetirada{muerta: true, soltada: corte}, dejarCaptura},
		{"sin constar como soltada", vistaDeRetirada{muerta: true}, dejarCaptura},
		{"viva para la plataforma", vistaDeRetirada{soltada: antigua}, dejarCaptura},
		{"retenida", vistaDeRetirada{muerta: true, soltada: antigua, retenida: true}, esperarCaptura},
		{"en fusión", vistaDeRetirada{muerta: true, soltada: antigua, enFusion: true}, esperarCaptura},
		{"retenida y soltada hace poco", vistaDeRetirada{muerta: true, soltada: reciente, retenida: true}, dejarCaptura},
		{"viva y retenida", vistaDeRetirada{soltada: antigua, retenida: true}, dejarCaptura},
		{"sin fila de estado", vistaDeRetirada{}, dejarCaptura},
	} {
		if got := decidirRetirada(c.vista, corte); got != c.quiere {
			t.Errorf("%s: %d, quiero %d", c.nombre, got, c.quiere)
		}
	}
}

// Si una captura retiene un objeto lo dice UNA definición, capturasQueRetienen. Una
// consulta nueva que leyera drive_private_storage_source_blobs a pelo para decidir
// si un objeto sigue en uso contaría como retenido lo ya retirado (fuga) o, al
// revés, no contaría una captura viva (pérdida). Y quien purga no decide con
// blobReferenced, que solo dice sí o no: decide con huerfanasTrasPurgar, que encola
// lo que solo retiene una captura (encolarRetenidasPorCaptura). Sin eso, una purga
// y una retirada a la vez podían no verse y dejar el objeto para siempre, y eso es
// lo que permite que la retirada no lleve cerrojo propio. Compara por igualdad:
// también falla si una de estas lecturas desaparece y nadie quita su entrada.
//
// VISTO EN ROJO (2026-12-14): sobre el código anterior a la 0053 (las tres
// consultas con la tabla a pelo) salían blobReferenced, markOrphanedBlobs y
// mirarCandidato; con purgeFileTx decidiendo otra vez con blobReferenced, salían
// purgeFileTx sin huerfanasTrasPurgar y blobReferenced llamado desde una purga; y
// quitando la llamada a encolarRetenidasPorCaptura de huerfanasTrasPurgar, salía
// huerfanasTrasPurgar.
func TestSoloUnaDefinicionDiceQueRetieneUnaCaptura(t *testing.T) {
	// Quién lee la tabla de la fuente retenida, y para qué. Ninguno decide si se
	// borra un objeto: eso va por capturasQueRetienen.
	permitidos := map[string]string{
		"capturasQueRetienen":      "la definición",
		"privateBlobCaptureSQL":    "la captura escribe sus filas",
		"PrivateStorageSourceBlob": "la importación lee una de la época vigente",
		"RetirarCapturasSoltadas":  "limpia los apuntes de capturas que ya no existen",
		"listarCapturasSoltadas":   "busca las capturas soltadas que aún retienen algo",
		"apuntarRetirada":          "encola las claves de la captura que se retira",
		"mirarRetirada":            "nombra la tabla para que sytue_merge_row_dead busque su regla",
		"borrarFicherosDeLaFuente": "lee las claves de lo que se elimina en la bóveda; si se sueltan lo dice huerfanasTrasPurgar",
	}
	// Los que preguntan si un objeto sigue en uso, o qué retiene una captura: usan
	// la definición.
	deciden := []string{"usoDeClaves", "mirarCandidato", "encolarRetenidasPorCaptura", "marcarCifradoSinCitar"}
	// Quién llama a blobReferenced, que no encola nada: solo el barrido (para saber
	// si algo del nombre donde está el objeto lo usa) y el de las subidas caducadas.
	// Una purga que lo llamara para decidir si suelta un objeto se saltaría la cola.
	llamanABlobReferenced := []string{"BlobReferenciado", "consultaEn"}
	// Quién llama a qué: las purgas, a huerfanasTrasPurgar; esta, a la cola.
	debenLlamar := map[string]string{
		"purgeFileTx":         "huerfanasTrasPurgar",
		"markOrphanedBlobs":   "huerfanasTrasPurgar",
		"huerfanasTrasPurgar": "encolarRetenidasPorCaptura",
		// Lo que se elimina en la bóveda se suelta como en una purga.
		"soltarClavesDeLaFuente": "huerfanasTrasPurgar",
	}

	ficheros, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	leen := map[string]bool{}
	usanDefinicion := map[string]bool{}
	llaman := map[string]map[string]bool{}
	for _, nombre := range ficheros {
		if strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		fuente, err := os.ReadFile(nombre)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, nombre, fuente, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			for _, d := range declaracionesDe(decl) {
				quien := d.nombre
				ast.Inspect(d.nodo, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.BasicLit:
						if n.Kind == token.STRING && strings.Contains(n.Value, "drive_private_storage_source_blobs") {
							leen[quien] = true
						}
					case *ast.Ident:
						if n.Name == "capturasQueRetienen" && quien != "capturasQueRetienen" {
							usanDefinicion[quien] = true
						}
					case *ast.CallExpr:
						if id, ok := n.Fun.(*ast.Ident); ok {
							if llaman[id.Name] == nil {
								llaman[id.Name] = map[string]bool{}
							}
							llaman[id.Name][quien] = true
						}
					}
					return true
				})
			}
		}
	}
	if got, quiere := slices.Sorted(maps.Keys(leen)), slices.Sorted(maps.Keys(permitidos)); !slices.Equal(got, quiere) {
		t.Errorf("leen drive_private_storage_source_blobs a pelo: %v\n\tquiero exactamente: %v\n\t"+
			"Si es para saber si un objeto sigue retenido, usa capturasQueRetienen.", got, quiere)
	}
	for _, f := range deciden {
		if !usanDefinicion[f] {
			t.Errorf("%s pregunta por las capturas sin capturasQueRetienen", f)
		}
	}
	if got := slices.Sorted(maps.Keys(llaman["blobReferenced"])); !slices.Equal(got, llamanABlobReferenced) {
		t.Errorf("llaman a blobReferenced: %v\n\tquiero exactamente: %v\n\t"+
			"Una purga decide con huerfanasTrasPurgar, que encola lo que solo retiene una captura.", got, llamanABlobReferenced)
	}
	for quien, aQuien := range debenLlamar {
		if !llaman[aQuien][quien] {
			t.Errorf("%s no llama a %s", quien, aQuien)
		}
	}
}

// Qué hace una purga con la clave que suelta: si una fila la usa, nada; si solo la
// retiene una captura, la encola; si nadie, es huérfana.
//
// VISTO EN ROJO (2026-12-14): con soloCapturas escrito como «u.capturas», la clave
// que usan a la vez una fila y una captura salía a encolar.
func TestLoQueHaceUnaPurgaConLaClaveQueSuelta(t *testing.T) {
	for _, c := range []struct {
		uso                 usoDeBlob
		enUso, soloCapturas bool
	}{
		{usoDeBlob{}, false, false},
		{usoDeBlob{filas: true}, true, false},
		{usoDeBlob{capturas: true}, true, true},
		{usoDeBlob{filas: true, capturas: true}, true, false},
	} {
		if got := c.uso.enUso(); got != c.enUso {
			t.Errorf("%+v: enUso=%v, quiero %v", c.uso, got, c.enUso)
		}
		if got := c.uso.soloCapturas(); got != c.soloCapturas {
			t.Errorf("%+v: soloCapturas=%v, quiero %v", c.uso, got, c.soloCapturas)
		}
	}
}

// Nadie espera en círculo por los cerrojos de la cola de huérfanos porque el
// barrido, el único que lo pide en exclusiva, lo pide SIN ESPERAR
// (pg_try_advisory_xact_lock). Quien suelta claves (la baja, la papelera, la purga
// del tenant, la retirada y las purgas que encolan lo que solo retiene una captura)
// lo toma en compartido. Si alguien convirtiera la toma exclusiva en bloqueante, una
// petición exclusiva esperando pondría en cola detrás de ella a todas las
// compartidas nuevas —todas las purgas de todas las organizaciones— y podría haber
// un ciclo con cualquier otra espera. Lo mira en las migraciones de Drive y en el
// código del paquete.
//
// VISTO EN ROJO (2026-12-14): con drive_blobs_candidatos_al_sacar cambiada a mano a
// pg_advisory_xact_lock en la 0052, fallaba con esa línea; sobre la 0053 anterior,
// que tenía un cerrojo exclusivo bloqueante de las capturas, fallaba con
// drive-capturas-retiradas.
func TestNingunCerrojoDeLaColaSeEsperaEnExclusiva(t *testing.T) {
	migraciones, err := filepath.Glob("../../db/migrations/*.up.sql")
	if err != nil || len(migraciones) == 0 {
		t.Fatalf("migraciones de Drive: %v (%d)", err, len(migraciones))
	}
	codigo, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	vistos := 0
	for _, nombre := range append(migraciones, codigo...) {
		if strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		fuente, err := os.ReadFile(nombre)
		if err != nil {
			t.Fatal(err)
		}
		for i, linea := range strings.Split(string(fuente), "\n") {
			for _, clave := range []string{"'drive-blobs-candidatos'", "'drive-capturas-retiradas'"} {
				if !strings.Contains(linea, clave) {
					continue
				}
				vistos++
				if !strings.Contains(linea, "pg_advisory_xact_lock_shared(") && !strings.Contains(linea, "pg_try_advisory_xact_lock(") {
					t.Errorf("%s:%d toma %s en exclusiva y esperando: %s", nombre, i+1, clave, strings.TrimSpace(linea))
				}
			}
		}
	}
	if vistos == 0 {
		t.Fatal("no encuentro el cerrojo de la cola: ¿ha cambiado de nombre?")
	}
}

// declaracion es un nombre de primer nivel y lo que lo define.
type declaracion struct {
	nombre string
	nodo   ast.Node
}

// declaracionesDe da los nombres de una declaración de primer nivel con lo que
// define cada uno: la función entera, o el valor de cada constante o variable (un
// bloque const con varias no le atribuye a una lo que dice otra).
func declaracionesDe(decl ast.Decl) []declaracion {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		return []declaracion{{d.Name.Name, d}}
	case *ast.GenDecl:
		var ds []declaracion
		for _, spec := range d.Specs {
			v, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, n := range v.Names {
				var nodo ast.Node = v
				if i < len(v.Values) {
					nodo = v.Values[i]
				}
				ds = append(ds, declaracion{n.Name, nodo})
			}
		}
		return ds
	}
	return nil
}
