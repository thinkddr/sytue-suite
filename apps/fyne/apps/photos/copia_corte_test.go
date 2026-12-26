// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// destinoConPasos es «/Fotos» con `keep_both`, como el Drive de verdad —con el nombre
// cogido guarda « (2)»—, que avisa en cada paso de una subida: `alPaso` es el momento en
// el que la app podría morir.
type destinoConPasos struct {
	*destinoDeMentira
	alPaso func(paso string)
}

func (d *destinoConPasos) paso(p string) {
	if d.alPaso != nil {
		d.alPaso(p)
	}
}

func (d *destinoConPasos) Subir(ctx context.Context, ruta, nombre, tipo string) (Subido, error) {
	d.paso("sin subir")
	d.mu.Lock()
	cogidos := map[string]bool{}
	for n := range d.ficheros {
		cogidos[n] = true
	}
	d.mu.Unlock()
	s, err := d.destinoDeMentira.Subir(ctx, ruta, nombreLibre(nombre, cogidos), tipo)
	d.paso("subida, sin contestar")
	return s, err
}

func (d *destinoConPasos) Indexar(ctx context.Context, id string) error {
	d.paso("contestada, sin indexar")
	err := d.destinoDeMentira.Indexar(ctx, id)
	d.paso("indexada, sin contestar")
	return err
}

// retrato es lo que queda si la app muere en un paso: los ficheros del registro tal y como
// están en disco —sin el volcado del final de la ronda, que no llega a correr— y Drive.
type retrato struct {
	paso, ruta string
	destino    *destinoDeMentira
}

func retratar(t *testing.T, paso, ruta string, d *destinoDeMentira) retrato {
	t.Helper()
	dir := t.TempDir()
	hay, err := filepath.Glob(ruta + "*")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range hay {
		datos, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), datos, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return retrato{paso: paso, ruta: filepath.Join(dir, filepath.Base(ruta)), destino: &destinoDeMentira{
		ficheros: maps.Clone(d.ficheros), tipos: maps.Clone(d.tipos), indexados: maps.Clone(d.indexados),
	}}
}

// TestUnCorteAMediaCopiaNoDuplicaNada: la app muere a media copia —en iOS, un fallo o el
// sistema— en CUALQUIER paso de cualquier foto. Al volver a abrirla, la copia sigue por
// donde iba: cada foto queda una vez en Drive, ninguna de las que se podían enseñar se
// queda sin apuntar en la galería y no se vuelve a subir nada de lo que ya había llegado.
func TestUnCorteAMediaCopiaNoDuplicaNada(t *testing.T) {
	g := nuevaGaleria(t)
	quiero := map[string]bool{} // lo que tiene que haber en Drive → si sale en la galería
	for i := range 13 {
		id, contenido := fmt.Sprint("foto", i), fmt.Sprint("contenido ", i)
		switch i % 4 {
		case 1:
			g.poner(id, "IMG_"+id+".HEIC", contenido, tomaCopia.Add(time.Duration(i)*time.Minute))
			quiero["jpeg:"+contenido] = true
		case 3:
			g.poner(id, "VID_"+id+".MOV", contenido, tomaCopia.Add(time.Duration(i)*time.Minute))
			quiero[contenido] = false
		default: // el mismo nombre y la misma hora en varias: suben con « (2)», « (3)»…
			g.poner(id, "IMG_0001.JPG", contenido, tomaCopia)
			quiero[contenido] = true
		}
	}
	ruta := filepath.Join(t.TempDir(), "copia.json")
	d := &destinoConPasos{destinoDeMentira: nuevoDestino()}
	var retratos []retrato
	d.alPaso = func(paso string) {
		retratos = append(retratos, retratar(t, fmt.Sprintf("%s (%d en Drive)", paso, len(d.ficheros)), ruta, d.destinoDeMentira))
	}
	if p, err := NuevaCopia(g, ruta).Ronda(t.Context(), "ana", d, nil); err != nil || p.Subidas != len(quiero) {
		t.Fatalf("la ronda entera: %+v %v", p, err)
	}
	if len(retratos) < 4*len(quiero)-3*2 {
		t.Fatalf("solo %d retratos", len(retratos))
	}
	for _, r := range retratos {
		llegadas := len(r.destino.ficheros)
		despues := &destinoConPasos{destinoDeMentira: r.destino}
		p, err := NuevaCopia(g, r.ruta).Ronda(t.Context(), "ana", despues, nil)
		if err != nil {
			t.Errorf("muere con una %s: al volver, %v", r.paso, err)
			continue
		}
		if p.Subidas != len(quiero)-llegadas {
			t.Errorf("muere con una %s: al volver sube %d; faltaban %d", r.paso, p.Subidas, len(quiero)-llegadas)
		}
		veces := map[string]int{}
		for nombre, contenido := range r.destino.ficheros {
			veces[contenido]++
			if quiero[contenido] && r.destino.indexados[nombre] == 0 {
				t.Errorf("muere con una %s: %q no sale en la galería", r.paso, nombre)
			}
		}
		for contenido := range quiero {
			if veces[contenido] != 1 {
				t.Errorf("muere con una %s: %q está %d veces en Drive", r.paso, contenido, veces[contenido])
			}
		}
	}
}

// TestUnaSubidaQueLlegoSinContestarNoSeRepite: se corta la red después de que Drive guarde
// la foto y antes de que conteste (iOS suspende la app, un túnel). Para la app es un fallo,
// pero la foto está: la ronda siguiente lo ve, no la sube con « (2)» y la apunta.
func TestUnaSubidaQueLlegoSinContestarNoSeRepite(t *testing.T) {
	g := nuevaGaleria(t)
	g.poner("1", "IMG_1.HEIC", "uno", tomaCopia)
	d := &destinoSinRespuesta{destinoDeMentira: nuevoDestino(), corta: true}
	c := NuevaCopia(g, "")
	if p, err := c.Ronda(t.Context(), "ana", d, nil); err != nil || p.Fallidas != 1 || len(d.ficheros) != 1 {
		t.Fatalf("con la red cortada: %+v %v, destino %v", p, err, d.ficheros)
	}
	d.corta = false
	if p, err := c.Ronda(t.Context(), "ana", d, nil); err != nil || p.Subidas != 0 || len(d.ficheros) != 1 {
		t.Fatalf("al volver la red: %+v %v, destino %v", p, err, d.ficheros)
	}
	const nombre = "2024-05-01 12.00.00 IMG_1.jpg"
	if d.indexados[nombre] != 1 {
		t.Fatalf("la foto que llegó sin contestar no sale en la galería: %v", d.indexados)
	}
}

type destinoSinRespuesta struct {
	*destinoDeMentira
	corta bool
}

func (d *destinoSinRespuesta) Subir(ctx context.Context, ruta, nombre, tipo string) (Subido, error) {
	s, err := d.destinoDeMentira.Subir(ctx, ruta, nombre, tipo)
	if d.corta && err == nil {
		return Subido{}, errors.New("conexión cortada")
	}
	return s, err
}

// TestUnCorteConElDriveEnLaBovedaNoDuplicaNada: con el Drive en la bóveda, lo que un corte
// dejó a medias lo termina también la sección de Drive (ResumeUploads). Llegue antes de que
// la copia lea «/Fotos» o justo después, la foto queda una vez.
func TestUnCorteConElDriveEnLaBovedaNoDuplicaNada(t *testing.T) {
	const nombre = "2024-05-01 12.00.00 IMG_1.jpg"
	for _, cuando := range []string{"antes de leer", "después de leer", "nunca"} {
		t.Run(cuando, func(t *testing.T) {
			g := nuevaGaleria(t)
			g.poner("1", "IMG_1.jpg", "uno", tomaCopia)
			ruta := filepath.Join(t.TempDir(), "copia.json")
			d := &destinoConPasos{destinoDeMentira: nuevoDestino()}
			var r retrato
			d.alPaso = func(paso string) {
				if paso == "sin subir" {
					r = retratar(t, paso, ruta, d.destinoDeMentira)
				}
			}
			if _, err := NuevaCopia(g, ruta).Ronda(t.Context(), "ana", d, nil); err != nil {
				t.Fatal(err)
			}

			privado := &drivePrivadoFalso{t: t, fotos: map[string]string{}, carpeta: true}
			switch cuando {
			case "antes de leer":
				privado.fotos[nombre] = "uno"
			case "después de leer":
				privado.alListar = func() { privado.fotos[nombre] = "uno" }
			}
			drive, err := api.NewDrive("http://sin.servidor", nil, nil).WithPrivateData(privado)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := NuevaCopia(g, r.ruta).Ronda(t.Context(), "ana", nuevoDestinoDrive(drive, nil), nil); err != nil {
				t.Fatal(err)
			}
			if len(privado.fotos) != 1 || privado.fotos[nombre] != "uno" {
				t.Fatalf("en la bóveda queda %v", privado.fotos)
			}
		})
	}
}

// TestSoloLoQueNoSeSabeVuelveALeerFotos: leer «/Fotos» entera cuesta, así que solo se
// adelanta si no se sabe cómo acabó una subida. Un NO del servidor (no cabe, es demasiado
// grande) se sabe: ni se vuelve a leer ni deja su nombre cogido.
func TestSoloLoQueNoSeSabeVuelveALeerFotos(t *testing.T) {
	for _, c := range []struct {
		fallo    error
		lecturas int
	}{
		{&api.Error{Status: http.StatusRequestEntityTooLarge}, 1},
		{&api.Error{Status: http.StatusInsufficientStorage}, 1},
		{&api.Error{Status: http.StatusBadGateway}, 2},
		{errors.New("sin red"), 2},
	} {
		g, d := nuevaGaleria(t), nuevoDestino()
		g.poner("1", "IMG_1.jpg", "uno", tomaCopia)
		d.fallar = func(string) error { return c.fallo }
		copia := NuevaCopia(g, "")
		if p, err := copia.Ronda(t.Context(), "ana", d, nil); err != nil || p.Fallidas != 1 {
			t.Fatalf("%v: %+v %v", c.fallo, p, err)
		}
		d.fallar = nil
		if p, err := copia.Ronda(t.Context(), "ana", d, nil); err != nil || p.Subidas != 1 {
			t.Fatalf("%v: %+v %v", c.fallo, p, err)
		}
		if d.leidas != c.lecturas {
			t.Errorf("%v: «/Fotos» se ha leído %d veces; quiero %d", c.fallo, d.leidas, c.lecturas)
		}
		if d.ficheros["2024-05-01 12.00.00 IMG_1.jpg"] != "uno" || len(d.ficheros) != 1 {
			t.Errorf("%v: el nombre se había quedado cogido: %v", c.fallo, d.ficheros)
		}
	}
}

// TestElDiarioDeLaCopia: una línea a medias no estropea las siguientes; las de una serie
// anterior (un corte entre volcar el registro y borrar el diario) no cuentan; y con el
// registro ilegible, un diario suelto no lo pisa.
func TestElDiarioDeLaCopia(t *testing.T) {
	g := nuevaGaleria(t)
	ruta := filepath.Join(t.TempDir(), "copia.json")
	diario := ruta + sufijoDiario
	hecha := func(id string) anotacion {
		return anotacion{Paso: pasoHecha, Elemento: id, subidaEnVuelo: subidaEnVuelo{Suma: suma(id)}}
	}
	hechas := func(c *Copia) (n int) {
		c.con("ana", func(r *registroCopia) { n = len(r.Hechas) })
		return n
	}
	c := NuevaCopia(g, ruta)
	if err := c.CambiarAjustes(func(a *AjustesCopia) { a.Activa = true }); err != nil {
		t.Fatal(err)
	}
	c.anotar("ana", hecha("1"))
	entero, err := os.ReadFile(diario)
	if err != nil {
		t.Fatal("el paso no está en disco:", err)
	}
	if err := os.WriteFile(diario, append(entero, "\n{\"serie\":1,\"cuen"...), 0o600); err != nil {
		t.Fatal(err)
	}
	c.anotar("ana", hecha("2"))
	viejo, err := os.ReadFile(diario)
	if err != nil {
		t.Fatal(err)
	}

	c = NuevaCopia(g, ruta)
	if n := hechas(c); n != 2 || !c.Ajustes().Activa {
		t.Fatalf("tras el corte recuerda %d; quiero las dos y los ajustes %+v", n, c.Ajustes())
	}
	if _, err := os.Stat(diario); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("volcado el registro, el diario sigue ahí: %v", err)
	}

	// Lo que se olvidó después no vuelve por un diario que no llegó a borrarse.
	c.Olvidar("ana")
	if err := os.WriteFile(diario, viejo, 0o600); err != nil {
		t.Fatal(err)
	}
	if n := hechas(NuevaCopia(g, ruta)); n != 0 {
		t.Errorf("un diario de otra serie ha devuelto %d fotos", n)
	}

	for fichero, datos := range map[string][]byte{ruta: []byte("ilegible"), diario: viejo} {
		if err := os.WriteFile(fichero, datos, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	_ = NuevaCopia(g, ruta).Ajustes()
	if datos, err := os.ReadFile(ruta); err != nil || string(datos) != "ilegible" {
		t.Errorf("solo por leer, el registro ilegible ha quedado en %q (%v)", datos, err)
	}
}

// TestUnRegistroDeAntesDelDiarioSeCompruebaUnaVez: a un registro de una versión anterior le
// pueden faltar subidas de un corte. La primera ronda tras actualizar lee «/Fotos» aunque
// sea del mismo día, y no repite nada; la siguiente ya no la lee.
func TestUnRegistroDeAntesDelDiarioSeCompruebaUnaVez(t *testing.T) {
	g, d := nuevaGaleria(t), nuevoDestino()
	g.poner("1", "IMG_1.jpg", "uno", tomaCopia)
	d.ficheros["2024-05-01 12.00.00 IMG_1.jpg"] = "uno" // llegó, y la app murió sin guardarlo
	ruta := filepath.Join(t.TempDir(), "copia.json")
	viejo := fmt.Sprintf(`{"ajustes":{"activa":true},"cuentas":{%q:{"hechas":{},"sumas":{},"nombres":{},"leido":%q}}}`,
		claveCuenta("ana"), time.Now().Format(time.RFC3339))
	if err := os.WriteFile(ruta, []byte(viejo), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		c := NuevaCopia(g, ruta)
		if p, err := c.Ronda(t.Context(), "ana", d, nil); err != nil || p.Subidas+p.Fallidas != 0 || len(d.ficheros) != 1 || !c.Ajustes().Activa {
			t.Fatalf("%+v %v, destino %v, ajustes %+v", p, err, d.ficheros, c.Ajustes())
		}
	}
	if d.leidas != 1 {
		t.Errorf("«/Fotos» se ha leído %d veces; quiero una", d.leidas)
	}
}
