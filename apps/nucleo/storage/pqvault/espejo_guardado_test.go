// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pqvault

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/storage"
	"git.sytue.eu/sytue/one/apps/nucleo/storage/pqvaulttest"
)

// dispositivo es un equipo con su carpeta de espejos: cada abrir es arrancar una app.
type dispositivo struct {
	t        *testing.T
	servidor *servidorContado
	cfg      Config
}

func nuevoDispositivo(t *testing.T) (*dispositivo, *pqvaulttest.Fake) {
	t.Helper()
	fake, cfg := newFake(t, testScope)
	contado := &servidorContado{Server: cfg.Server}
	cfg.Server, cfg.Espejo, cfg.UnlockKey = contado, t.TempDir(), unlockKey(1)
	return &dispositivo{t: t, servidor: contado, cfg: cfg}, fake
}

// otro es otro equipo de la misma persona.
func (d *dispositivo) otro() *dispositivo {
	copia := *d
	copia.cfg.Espejo = d.t.TempDir()
	return &copia
}

func (d *dispositivo) abrir() *Vault {
	d.t.Helper()
	vault, err := Open(d.t.Context(), d.cfg)
	if err != nil {
		d.t.Fatal(err)
	}
	d.t.Cleanup(func() {
		vault.Close()
		vault.guardarEspejo() // cerrada no guarda nada: espera al guardado en curso, que aún escribe en la carpeta
	})
	// Lo del disco, ya cargado, antes de contar nada.
	vault.espejo.mu.Lock()
	defer vault.espejo.mu.Unlock()
	d.servidor.paginas, d.servidor.minSeqs, d.servidor.sueltos = nil, nil, 0
	return vault
}

// cerrar guarda lo pendiente, sin esperar al temporizador, y cierra.
func cerrar(vault *Vault) {
	vault.guardarEspejo()
	vault.Close()
}

func (d *dispositivo) ficheros() []string {
	d.t.Helper()
	var out []string
	err := filepath.WalkDir(d.cfg.Espejo, func(name string, entry fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(name, ".json") {
			out = append(out, name)
		}
		return err
	})
	if err != nil {
		d.t.Fatal(err)
	}
	return out
}

func publicarContenido(t *testing.T, vault *Vault, objeto string, tamano int) storage.Reference {
	t.Helper()
	ref, err := vault.Put(t.Context(), "txn_c_"+objeto, record(testScope, objeto, "rev_c", fmt.Appendf(nil, `{"d":"%s"}`, strings.Repeat("s", tamano))))
	if err != nil {
		t.Fatal(err)
	}
	return ref
}

// El motivo de la ADR 0098: abrir la app otra vez no vuelve a bajar ni a descifrar la
// bóveda. Visto en rojo sin la carpeta: 4 páginas y ningún contenido de memoria.
func TestAbrirOtraVezSoloPideLaCabeza(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	vault := d.abrir()
	publicar(t, vault, 0, 300)
	pequeno := publicarContenido(t, vault, "ficha", 200)
	primero := recorrer(t, vault, 100)
	cerrar(vault)

	vault = d.abrir()
	if segundo := recorrer(t, vault, 100); !slices.Equal(segundo, primero) || len(segundo) != 300 {
		t.Fatalf("lo recuperado no es lo mismo: %d de %d", len(segundo), len(primero))
	}
	leido, err := vault.Read(t.Context(), pequeno)
	if err != nil || leido.ObjectID != "ficha" || len(leido.Payload) != 208 {
		t.Fatalf("el contenido pequeño no vuelve: %v %+v", err, leido)
	}
	if len(d.servidor.paginas) != 0 || d.servidor.sueltos != 0 {
		t.Fatalf("la segunda apertura sin cambios pidió %q y %d sueltos", d.servidor.paginas, d.servidor.sueltos)
	}
}

func TestLoPublicadoConLaAppCerradaEntraAlAbrir(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	vault := d.abrir()
	publicar(t, vault, 0, 130)
	recorrer(t, vault, 100)
	cerrar(vault)

	otro := d.otro().abrir()
	publicar(t, otro, 130, 150)
	otro.Close()

	// Dos veces: la primera pide el delta (2 páginas con min_seq); la segunda, con la
	// versión ya guardada, 0 peticiones de registros.
	for vuelta, paginas := range []int{2, 0} {
		vault = d.abrir()
		vistos := recorrer(t, vault, 100)
		if len(vistos) != 280 || vistos[0] != "contact_279" || vistos[279] != "contact_0" {
			t.Fatalf("vuelta %d: %d registros", vuelta, len(vistos))
		}
		if len(d.servidor.paginas) != paginas {
			t.Fatalf("vuelta %d: pidió %q", vuelta, d.servidor.paginas)
		}
		cerrar(vault)
	}
}

// Guardar tras añadir uno reescribe el último trozo y la cabecera, no la bóveda.
func TestGuardarSoloReescribeLoQueCambia(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	vault := d.abrir()
	publicar(t, vault, 0, 3*entradasPorTrozo+5)
	recorrer(t, vault, 100)
	vault.guardarEspejo()
	antes := map[string][]byte{}
	for _, name := range d.ficheros() {
		antes[name], _ = os.ReadFile(name)
	}
	if len(antes) != 5 {
		t.Fatalf("hay %d ficheros, no cuatro trozos y la cabecera", len(antes))
	}
	publicar(t, vault, 1000, 1)
	recorrer(t, vault, 100)
	vault.guardarEspejo()
	cambiados := 0
	for _, name := range d.ficheros() {
		if ahora, _ := os.ReadFile(name); !bytes.Equal(ahora, antes[name]) {
			cambiados++
		}
	}
	if cambiados != 2 || len(d.ficheros()) != 5 {
		t.Fatalf("cambiaron %d ficheros de %d", cambiados, len(d.ficheros()))
	}
	// Y al llenarse, abre otro.
	publicar(t, vault, 2000, entradasPorTrozo)
	recorrer(t, vault, 100)
	cerrar(vault)
	if n := len(d.ficheros()); n != 6 {
		t.Fatalf("quedan %d ficheros", n)
	}
	if vistos := recorrer(t, d.abrir(), 100); len(vistos) != 4*entradasPorTrozo+6 {
		t.Fatalf("se recuperan %d", len(vistos))
	}
}

// En el disco no hay nada en claro, y sin la clave de desbloqueo no hay cómo leerlo:
// ninguna clave se guarda en el equipo.
func TestLoGuardadoNoSeLeeSinAbrirLaBoveda(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	vault := d.abrir()
	publicar(t, vault, 0, 3)
	publicarContenido(t, vault, "secretisimo", 64)
	recorrer(t, vault, 100)
	vaultID := vault.VaultID()
	cerrar(vault)
	total := 0
	err := filepath.WalkDir(d.cfg.Espejo, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		total++
		raw, err := os.ReadFile(name)
		for _, claro := range []string{"contact_1", "secretisimo", "ssssssss", vaultID, testScope.Subject, `"key"`} {
			if bytes.Contains(raw, []byte(claro)) || strings.Contains(name, claro) {
				t.Errorf("%s lleva %q en claro", name, claro)
			}
		}
		return err
	})
	if err != nil || total == 0 {
		t.Fatal(err, total)
	}
	// Otra bóveda en la misma carpeta (otra cuenta, o esta vaciada) no lo abre.
	owner := bytes.Repeat([]byte{7}, ownerKeyLen)
	ajeno := abrirGuardado(t.Context(), d.cfg.Espejo, testScope, vaultID, owner)
	if _, tirar, err := ajeno.leer(&Vault{vaultID: vaultID}); err == nil || !tirar {
		t.Fatalf("una clave de propietario distinta lo abrió: %v", err)
	}
}

// Lo que no cuadra no se cree: se tira o se pide otra vez, y el catálogo sale entero.
func TestUnEspejoEstropeadoSeVuelveAPedir(t *testing.T) {
	t.Parallel()
	for nombre, estropear := range map[string]func(*testing.T, []string){
		"un trozo cambiado": func(t *testing.T, names []string) {
			t.Helper()
			for _, name := range names {
				raw, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				raw[len(raw)-1] ^= 1
				if err := os.WriteFile(name, raw, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		},
		"cada fichero, de uno en uno, borrado": func(t *testing.T, names []string) {
			t.Helper()
			if err := os.Remove(names[len(names)/2]); err != nil {
				t.Fatal(err)
			}
		},
		"dos trozos cambiados de sitio": func(t *testing.T, names []string) {
			t.Helper()
			a, b := names[0], names[1]
			if err := errors.Join(os.Rename(a, a+".x"), os.Rename(b, a), os.Rename(a+".x", b)); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			d, _ := nuevoDispositivo(t)
			vault := d.abrir()
			publicar(t, vault, 0, 2*entradasPorTrozo+3)
			bien := recorrer(t, vault, 100)
			cerrar(vault)
			estropear(t, d.ficheros())
			vault = d.abrir()
			if vistos := recorrer(t, vault, 100); !slices.Equal(vistos, bien) {
				t.Fatalf("se ven %d de %d", len(vistos), len(bien))
			}
			cerrar(vault)
			vault = d.abrir()
			recorrer(t, vault, 100)
			if len(d.servidor.paginas) != 0 {
				t.Fatalf("no se volvió a guardar bien: pidió %q", d.servidor.paginas)
			}
		})
	}
}

// Dos apps con la misma bóveda escriben en la misma carpeta sin ponerse de acuerdo.
func TestDosAppsCompartenElEspejo(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	drive, photos := d.abrir(), d.abrir()
	publicar(t, drive, 0, 150)
	recorrer(t, drive, 100)
	drive.guardarEspejo()
	// Photos arranca después: ni una página de lo que Drive ya descifró.
	pdf := d.abrir()
	if vistos := recorrer(t, pdf, 100); len(vistos) != 150 || len(d.servidor.paginas) != 0 {
		t.Fatalf("la segunda app ve %d y pidió %q", len(vistos), d.servidor.paginas)
	}
	publicar(t, drive, 150, 3)
	recorrer(t, photos, 100)
	photos.guardarEspejo()
	publicar(t, drive, 153, 3)
	recorrer(t, drive, 100)
	drive.guardarEspejo()
	photos.guardarEspejo() // la de antes, encima
	if vistos := recorrer(t, d.abrir(), 100); len(vistos) != 156 || vistos[155] != "contact_0" {
		t.Fatalf("tras pisarse se ven %d", len(vistos))
	}
}

// Una bóveda vaciada estrena identidad: lo de la anterior no se abre ni se queda.
func TestVaciarTiraLoGuardado(t *testing.T) {
	t.Parallel()
	d, fake := nuevoDispositivo(t)
	fake.RecentLogin = true
	vault := d.abrir()
	publicar(t, vault, 0, 5)
	recorrer(t, vault, 100)
	cerrar(vault)
	if len(d.ficheros()) == 0 {
		t.Fatal("no se guardó nada")
	}
	vault, err := Reset(t.Context(), d.cfg)
	if err != nil {
		t.Fatal(err)
	}
	if vistos := recorrer(t, vault, 100); len(vistos) != 0 {
		t.Fatalf("la bóveda nueva enseña %d registros de la vieja", len(vistos))
	}
	if quedan := d.ficheros(); len(quedan) != 0 {
		t.Fatalf("queda en el disco %q", quedan)
	}
	vault.Close()
}

// Eliminar del todo quita el contenido también del disco, en este equipo al momento y en
// los demás cuando ven que el objeto ya no existe.
func TestEliminarQuitaElContenidoDelDisco(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	otro := d.otro()
	vault := d.abrir()
	ref := publicarContenido(t, vault, "ficha", 100)
	queda := publicarContenido(t, vault, "otra", 100)
	publicar(t, vault, 0, 2)
	recorrer(t, vault, 100)
	vault.guardarEspejo()

	segundo := otro.abrir()
	recorrer(t, segundo, 100)
	cerrar(segundo)

	vault.forget([]string{ref.EventID}) // lo que hace eraseBatch con lo que borró
	vault.Close()
	vault = d.abrir()
	if _, ok := vault.espejo.conocido(ref.EventID); ok {
		t.Fatal("lo eliminado sigue guardado en el equipo que lo eliminó")
	}
	if _, ok := vault.espejo.conocido(queda.EventID); !ok {
		t.Fatal("se perdió lo que no se eliminó")
	}
	commit := record(testScope, "ficha", "rev_2", []byte(`{"kind":"object","state":"deleted","metadata":{}}`))
	commit.Role = "index"
	if _, err := vault.Put(t.Context(), "txn_del", commit); err != nil {
		t.Fatal(err)
	}

	segundo = otro.abrir()
	recorrer(t, segundo, 100)
	cerrar(segundo)
	segundo = otro.abrir()
	if _, ok := segundo.espejo.conocido(ref.EventID); ok {
		t.Fatal("lo eliminado sigue guardado en el otro equipo")
	}
}

// Otro equipo eliminó lo último que se escribió: el servidor ya no lo da, pero el resto
// del historial es el mismo y no hay que volver a leerlo.
func TestSiFaltaLaCimaYNoEraIndiceSeSigueEnlazando(t *testing.T) {
	t.Parallel()
	d, fake := nuevoDispositivo(t)
	vault := d.abrir()
	publicar(t, vault, 0, 120)
	ref := publicarContenido(t, vault, "ficha", 100)
	recorrer(t, vault, 100)
	cerrar(vault)
	fake.Records = slices.DeleteFunc(fake.Records, func(r api.PQVaultRecord) bool { return r.EventID == ref.EventID })
	vault = d.abrir()
	if vistos := recorrer(t, vault, 100); len(vistos) != 120 || len(d.servidor.paginas) != 1 {
		t.Fatalf("se ven %d y pidió %q", len(vistos), d.servidor.paginas)
	}
	if _, ok := vault.espejo.conocido(ref.EventID); ok {
		t.Fatal("se sigue sirviendo lo que ya no existe")
	}
	// Un índice no se borra nunca: si falta, el historial es otro y no vale nada.
	cerrar(vault)
	fake.Records = fake.Records[:len(fake.Records)-1]
	vault = d.abrir()
	if vistos := recorrer(t, vault, 100); len(vistos) != 119 || len(d.servidor.paginas) < 2 {
		t.Fatalf("sin su cima, se ven %d y pidió %q", len(vistos), d.servidor.paginas)
	}
}

// Un registro partido recuerda sus trozos: al eliminarlo después hay que borrarlos.
func TestLosFragmentosVuelvenConSuRegistro(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	vault := d.abrir()
	grande := record(testScope, "grande", "rev_1", []byte(`{"d":"`+strings.Repeat("x", 29<<10)+`"}`))
	grande.Role = "index"
	ref, err := vault.Put(t.Context(), "txn_g", grande)
	if err != nil {
		t.Fatal(err)
	}
	recorrer(t, vault, 100)
	partes := vault.fragmentsOf(ref.EventID)
	cerrar(vault)
	vault = d.abrir()
	recorrer(t, vault, 100)
	if vuelta := vault.fragmentsOf(ref.EventID); len(partes) < 2 || !slices.Equal(vuelta, partes) {
		t.Fatalf("tenía %d trozos y vuelven %d", len(partes), len(vuelta))
	}
}

// Lo recuperado del disco puede ir por detrás del servidor: hasta preguntarle, no se sabe
// qué falta, y un cursor de fuera no se contesta con huecos.
func TestLoRecuperadoNoDecideHastaPreguntarPorLaCabeza(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	vault := d.abrir()
	publicar(t, vault, 0, 10)
	recorrer(t, vault, 100)
	cerrar(vault)
	otro := d.otro().abrir()
	nuevos := publicar(t, otro, 10, 10)
	pagina, err := otro.indices(t.Context(), "", 5)
	if err != nil {
		t.Fatal(err)
	}

	vault = d.abrir()
	if faltan := vault.espejo.ausentes(map[string]bool{nuevos[0].EventID: true}); len(faltan) != 0 {
		t.Fatal("da por borrado lo que aún no ha visto")
	}
	resto, err := vault.indices(t.Context(), pagina.Next, 100)
	if err != nil || len(resto.Entries) != 15 {
		t.Fatalf("detrás del cursor hay 15 y da %d: %v", len(resto.Entries), err)
	}
}

func TestSinDiscoLaBovedaAbreIgual(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	fichero := filepath.Join(t.TempDir(), "no-es-una-carpeta")
	if err := os.WriteFile(fichero, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	d.cfg.Espejo = fichero
	vault := d.abrir()
	publicar(t, vault, 0, 4)
	if len(recorrer(t, vault, 100)) != 4 {
		t.Fatal("sin disco no se ve la bóveda")
	}
	cerrar(vault)
}

func TestAbrirConDeltaUsaMinSeqYTailReaderIncremental(t *testing.T) {
	t.Parallel()
	d, _ := nuevoDispositivo(t)
	vault := d.abrir()
	publicar(t, vault, 0, 120)
	recorrer(t, vault, 100)
	cerrar(vault)

	otro := d.otro().abrir()
	publicar(t, otro, 120, 3)
	otro.Close()

	vault = d.abrir()
	vistos := recorrer(t, vault, 100)
	if len(vistos) != 123 || vistos[0] != "contact_122" {
		t.Fatalf("delta: %d registros, primero %q", len(vistos), vistos[0])
	}
	if !slices.Equal(d.servidor.paginas, []string{""}) || !slices.Equal(d.servidor.minSeqs, []int64{120}) {
		t.Fatalf("delta pidió paginas=%q minSeqs=%v; quería [\"\"] y [120]", d.servidor.paginas, d.servidor.minSeqs)
	}

	cerrar(vault)

	// CatalogTailReader: la primera carga trae todo; tras publicar 2 objetos más,
	// StorageObjectTail devuelve solo los 2 nuevos con la misma generación y
	// LoadAtomicCatalogFrom extiende el snapshot anterior sin rehacerlo.
	d2, _ := nuevoDispositivo(t)
	v2 := d2.abrir()
	ctx, target := t.Context(), v2.PublicationTarget()
	publicarObjeto := func(desde, cuantos int) {
		t.Helper()
		for i := desde; i < desde+cuantos; i++ {
			id := fmt.Sprintf("contact_%d", i)
			content, err := v2.PutStorageRecordAt(ctx, target, fmt.Sprintf("txn_c_%d", i), record(testScope, id, "rev_1", fmt.Appendf(nil, `{"n":%d}`, i)))
			if err != nil {
				t.Fatal(err)
			}
			commit := storage.ObjectCommit{
				Kind:     storage.ObjectKind,
				State:    "live",
				Metadata: []byte(`{}`),
				Content:  &storage.ContentPointer{Kind: "record", RevisionID: "rev_1", Reference: content},
			}
			if _, err := v2.PutStorageObjectAt(ctx, target, fmt.Sprintf("txn_%d", i), id, "rev_1", commit); err != nil {
				t.Fatal(err)
			}
		}
	}
	publicarObjeto(0, 3)
	snap1, err := storage.LoadAtomicCatalog(ctx, v2, testScope)
	if err != nil || len(snap1.Entries) != 3 {
		t.Fatalf("snap1: entries=%d err=%v", len(snap1.Entries), err)
	}
	tail1, mark1, ok1, err := v2.StorageObjectTail(ctx, v2.VaultID(), storage.TailMark{})
	if err != nil || !ok1 || len(tail1) != 3 || mark1.Generation == 0 {
		t.Fatalf("tail1: ok=%v entries=%d mark=%+v err=%v", ok1, len(tail1), mark1, err)
	}
	publicarObjeto(3, 2)
	tail2, mark2, ok2, err := v2.StorageObjectTail(ctx, v2.VaultID(), mark1)
	if err != nil || !ok2 || len(tail2) != 2 || mark2.Generation != mark1.Generation {
		t.Fatalf("tail2: ok=%v entries=%d mark=%+v prev=%+v err=%v", ok2, len(tail2), mark2, mark1, err)
	}
	snap2, err := storage.LoadAtomicCatalogFrom(ctx, v2, testScope, snap1)
	if err != nil || len(snap2.Entries) != 5 || len(snap2.Heads) != 5 {
		t.Fatalf("snap2: entries=%d heads=%d err=%v", len(snap2.Entries), len(snap2.Heads), err)
	}
	cerrar(v2)
}
