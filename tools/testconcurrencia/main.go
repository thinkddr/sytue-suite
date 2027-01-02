// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// testconcurrencia ejecuta una suite de pruebas Go en dos pasadas sin perder
// cobertura de datos ni de carreras:
//  1. Todas las pruebas del paquete con `-shuffle=on -json -trace=...` (sin `-race`).
//  2. Reejecución con `-race -shuffle=on` de TODA prueba de primer nivel que durante
//     la primera pasada creó o convivió con algún goroutine ajeno al runtime de Go, o
//     corrió en paralelo (`t.Parallel`) con otra prueba o subprueba.
//
// Si la traza no puede interpretarse o la mayoría del tiempo ya es concurrente, cae
// al modo conservador y ejecuta el paquete entero con `-race`.
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxTestsPorLote    = 150
	scannerMaxLinea    = 4 << 20
	umbralTodoConRaza  = 0.85
	tamanoBufferSalida = 64 << 10
)

type config struct {
	dir     string
	tags    string
	timeout string
	p       int
	umbral  float64
}

type intervaloPrueba struct {
	nombre   string
	inicio   int64
	fin      int64
	duracion float64
	paralela bool
}

type vidaGoroutine struct {
	inicio int64
	fin    int64
}

type eventoTest struct {
	Time    time.Time `json:"Time"`    //nolint:tagliatelle // formato oficial de go test -json
	Action  string    `json:"Action"`  //nolint:tagliatelle // formato oficial de go test -json
	Package string    `json:"Package"` //nolint:tagliatelle // formato oficial de go test -json
	Test    string    `json:"Test"`    //nolint:tagliatelle // formato oficial de go test -json
	Elapsed float64   `json:"Elapsed"` //nolint:tagliatelle // formato oficial de go test -json
	Output  string    `json:"Output"`  //nolint:tagliatelle // formato oficial de go test -json
}

func main() {
	var cfg config
	flag.StringVar(&cfg.dir, "dir", ".", "directorio de trabajo del módulo Go")
	flag.StringVar(&cfg.tags, "tags", "", "build tags para go test")
	flag.StringVar(&cfg.timeout, "timeout", "35m", "timeout por invocación de go test")
	flag.IntVar(&cfg.p, "p", 2, "paquetes en paralelo")
	flag.Float64Var(&cfg.umbral, "umbral-todo", umbralTodoConRaza, "fracción de tiempo concurrente a partir de la cual se corre el paquete entero con -race")
	flag.Parse()

	paquetes := flag.Args()
	if len(paquetes) == 0 {
		fmt.Fprintln(os.Stderr, "uso: testconcurrencia [-dir DIR] [-tags TAGS] [-timeout D] [-p N] <paquete>...")
		os.Exit(2)
	}
	if cfg.p < 1 {
		cfg.p = 1
	}

	if err := ejecutarTodos(context.Background(), cfg, paquetes); err != nil {
		fmt.Fprintf(os.Stderr, "testconcurrencia: %v\n", err)
		os.Exit(1)
	}
}

func ejecutarTodos(ctx context.Context, cfg config, paquetes []string) error {
	trabajo := make(chan string, len(paquetes))
	for _, pkg := range paquetes {
		trabajo <- pkg
	}
	close(trabajo)

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		fallos []string
	)
	for range min(cfg.p, len(paquetes)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for pkg := range trabajo {
				resumen, err := ejecutarPaquete(ctx, cfg, pkg)
				mu.Lock()
				if resumen != "" {
					fmt.Fprintln(os.Stdout, resumen)
				}
				if err != nil {
					fmt.Fprintf(os.Stderr, "FAIL %s: %v\n", pkg, err)
					fallos = append(fallos, pkg)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(fallos) > 0 {
		return fmt.Errorf("fallaron %d paquetes: %s", len(fallos), strings.Join(fallos, ", "))
	}
	return nil
}

func ejecutarPaquete(ctx context.Context, cfg config, pkg string) (string, error) {
	tmp, err := os.MkdirTemp("", "testconcurrencia-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	traza := filepath.Join(tmp, "trace.out")
	inicio := time.Now()
	intervalos, salidaFallo, err := correrPasadaUno(ctx, cfg, pkg, traza)
	durUno := time.Since(inicio)
	if err != nil {
		if salidaFallo != "" {
			fmt.Fprint(os.Stderr, salidaFallo)
		}
		return "", fmt.Errorf("pasada sin -race: %w", err)
	}
	if len(intervalos) == 0 {
		return fmt.Sprintf("ok  \t%s\t%.1fs\t(0 pruebas)", pkg, durUno.Seconds()), nil
	}

	concurrentes, durConc, durTotal, errTraza := seleccionarConcurrentes(ctx, traza, intervalos)
	if errTraza != nil {
		return correrTodoConRaza(ctx, cfg, pkg, len(intervalos), durUno, fmt.Sprintf("respaldo completo (%v)", errTraza))
	}
	if len(concurrentes) == 0 {
		return fmt.Sprintf("ok  \t%s\t%.1fs\t(%d pruebas, 0 con goroutines)", pkg, durUno.Seconds(), len(intervalos)), nil
	}
	if len(concurrentes) == len(intervalos) || (durTotal > 0 && durConc/durTotal >= cfg.umbral) {
		return correrTodoConRaza(ctx, cfg, pkg, len(intervalos), durUno, fmt.Sprintf("%d/%d concurrentes", len(concurrentes), len(intervalos)))
	}

	inicioRaza := time.Now()
	if err := correrSubconjuntoConRaza(ctx, cfg, pkg, concurrentes); err != nil {
		return "", fmt.Errorf("pasada -race (%d/%d pruebas): %w", len(concurrentes), len(intervalos), err)
	}
	durRaza := time.Since(inicioRaza)
	return fmt.Sprintf("ok  \t%s\t%.1fs + -race %.1fs\t(%d/%d con goroutines)", pkg, durUno.Seconds(), durRaza.Seconds(), len(concurrentes), len(intervalos)), nil
}

func correrTodoConRaza(ctx context.Context, cfg config, pkg string, total int, durUno time.Duration, motivo string) (string, error) {
	inicio := time.Now()
	args := argsGoTest(cfg, true)
	args = append(args, pkg)
	if out, err := ejecutarGoTest(ctx, cfg.dir, args); err != nil {
		fmt.Fprint(os.Stderr, out)
		return "", fmt.Errorf("-race completo: %w", err)
	}
	return fmt.Sprintf("ok  \t%s\t%.1fs + -race %.1fs\t(%d pruebas, %s)", pkg, durUno.Seconds(), time.Since(inicio).Seconds(), total, motivo), nil
}

func correrSubconjuntoConRaza(ctx context.Context, cfg config, pkg string, nombres []string) error {
	for inicio := 0; inicio < len(nombres); inicio += maxTestsPorLote {
		fin := min(inicio+maxTestsPorLote, len(nombres))
		escapados := make([]string, 0, fin-inicio)
		for _, n := range nombres[inicio:fin] {
			escapados = append(escapados, regexp.QuoteMeta(n))
		}
		patron := "^(" + strings.Join(escapados, "|") + ")$"
		args := argsGoTest(cfg, true)
		args = append(args, "-run", patron, pkg)
		if out, err := ejecutarGoTest(ctx, cfg.dir, args); err != nil {
			fmt.Fprint(os.Stderr, out)
			return err
		}
	}
	return nil
}

func argsGoTest(cfg config, conRaza bool) []string {
	args := []string{"test", "-count=1", "-shuffle=on", "-timeout=" + cfg.timeout}
	if conRaza {
		args = append(args, "-race")
	}
	if cfg.tags != "" {
		args = append(args, "-tags="+cfg.tags)
	}
	return args
}

func ejecutarGoTest(ctx context.Context, dir string, args []string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", args...) //nolint:gosec // herramienta interna de CI sobre paquetes Go propios
	cmd.Dir = dir
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	return buf.String(), err
}

func correrPasadaUno(ctx context.Context, cfg config, pkg, traza string) ([]intervaloPrueba, string, error) {
	args := argsGoTest(cfg, false)
	args = append(args, "-json", "-trace="+traza, pkg)
	cmd := exec.CommandContext(ctx, "go", args...) //nolint:gosec // herramienta interna de CI sobre paquetes Go propios
	cmd.Dir = cfg.dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, "", err
	}
	if err := cmd.Start(); err != nil {
		return nil, "", err
	}
	intervalos, fallosTexto, parseErr := leerEventosJSON(stdout)
	waitErr := cmd.Wait()
	if waitErr != nil {
		return nil, fallosTexto + stderr.String(), waitErr
	}
	if parseErr != nil {
		return nil, stderr.String(), parseErr
	}
	return intervalos, "", nil
}

func leerEventosJSON(r io.Reader) ([]intervaloPrueba, string, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, tamanoBufferSalida), scannerMaxLinea)

	porNombre := map[string]*intervaloPrueba{}
	subpruebas := map[string][]intervaloPrueba{}
	subActivas := map[string]int64{}
	salidas := map[string]*strings.Builder{}
	var fallidas []string

	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var ev eventoTest
		if err := json.Unmarshal(line, &ev); err != nil {
			continue
		}
		registrarEvento(ev, porNombre, subpruebas, subActivas, salidas, &fallidas)
	}
	if err := sc.Err(); err != nil {
		return nil, "", err
	}

	var buf strings.Builder
	for _, n := range fallidas {
		if sb := salidas[n]; sb != nil {
			buf.WriteString(sb.String())
		}
	}

	resultado := consolidarIntervalos(porNombre, subpruebas)
	return resultado, buf.String(), nil
}

func registrarEvento(
	ev eventoTest,
	porNombre map[string]*intervaloPrueba,
	subpruebas map[string][]intervaloPrueba,
	subActivas map[string]int64,
	salidas map[string]*strings.Builder,
	fallidas *[]string,
) {
	if ev.Test == "" {
		return
	}
	ts := ev.Time.UnixNano()
	raiz, sub, esSub := strings.Cut(ev.Test, "/")
	if esSub && sub != "" {
		registrarSubprueba(raiz, ev, ts, subpruebas, subActivas)
		return
	}
	switch ev.Action {
	case "run":
		porNombre[ev.Test] = &intervaloPrueba{nombre: ev.Test, inicio: ts, fin: ts}
	case "output":
		sb := salidas[ev.Test]
		if sb == nil {
			sb = &strings.Builder{}
			salidas[ev.Test] = sb
		}
		sb.WriteString(ev.Output)
	case "pass", "fail", "skip":
		iv := porNombre[ev.Test]
		if iv == nil {
			iv = &intervaloPrueba{nombre: ev.Test, inicio: ts}
			porNombre[ev.Test] = iv
		}
		iv.fin = max(ts, iv.inicio)
		iv.duracion = ev.Elapsed
		if ev.Action == "fail" {
			*fallidas = append(*fallidas, ev.Test)
		}
	}
}

func registrarSubprueba(raiz string, ev eventoTest, ts int64, subpruebas map[string][]intervaloPrueba, subActivas map[string]int64) {
	switch ev.Action {
	case "run":
		subActivas[ev.Test] = ts
	case "pass", "fail", "skip":
		inicio, ok := subActivas[ev.Test]
		if !ok {
			return
		}
		delete(subActivas, ev.Test)
		subpruebas[raiz] = append(subpruebas[raiz], intervaloPrueba{nombre: ev.Test, inicio: inicio, fin: max(ts, inicio)})
	}
}

func consolidarIntervalos(porNombre map[string]*intervaloPrueba, subpruebas map[string][]intervaloPrueba) []intervaloPrueba {
	lista := make([]intervaloPrueba, 0, len(porNombre))
	for _, iv := range porNombre {
		if haySolape(subpruebas[iv.nombre]) {
			iv.paralela = true
		}
		lista = append(lista, *iv)
	}
	slices.SortFunc(lista, func(a, b intervaloPrueba) int {
		if c := cmp.Compare(a.inicio, b.inicio); c != 0 {
			return c
		}
		return strings.Compare(a.nombre, b.nombre)
	})
	return lista
}

func haySolape(subs []intervaloPrueba) bool {
	if len(subs) < 2 {
		return false
	}
	slices.SortFunc(subs, func(a, b intervaloPrueba) int {
		return cmp.Compare(a.inicio, b.inicio)
	})
	maxFin := subs[0].fin
	for i := 1; i < len(subs); i++ {
		if subs[i].inicio < maxFin {
			return true
		}
		if subs[i].fin > maxFin {
			maxFin = subs[i].fin
		}
	}
	return false
}

type resultadoTraza struct {
	offsetNs int64
	pruebas  []vidaGoroutine // testing.tRunner lanzados desde G=1 en orden de ejecución
	usuarios []vidaGoroutine // goroutines de usuario en reloj de traza
}

func seleccionarConcurrentes(ctx context.Context, traza string, intervalos []intervaloPrueba) ([]string, float64, float64, error) {
	rt, err := extraerVidasGoroutines(ctx, traza)
	if err != nil {
		return nil, 0, 0, err
	}
	sinEjemplos := make([]int, 0, len(intervalos))
	for i, iv := range intervalos {
		if !strings.HasPrefix(iv.nombre, "Example") {
			sinEjemplos = append(sinEjemplos, i)
		}
	}
	usarRelojTraza := len(rt.pruebas) == len(sinEjemplos) && len(sinEjemplos) > 0
	if usarRelojTraza {
		aplicarRelojTraza(intervalos, sinEjemplos, rt.pruebas)
	} else {
		for i := range rt.usuarios {
			rt.usuarios[i].inicio += rt.offsetNs
			if rt.usuarios[i].fin < infinitoTraza {
				rt.usuarios[i].fin += rt.offsetNs
			}
		}
	}
	marcarSolapesTopLevel(intervalos)

	var (
		concurrentes      = make([]string, 0, len(intervalos))
		durConc, durTotal float64
	)
	for _, iv := range intervalos {
		durTotal += iv.duracion
		if iv.paralela || solapaConGoroutine(iv, rt.usuarios) {
			concurrentes = append(concurrentes, iv.nombre)
			durConc += iv.duracion
		}
	}
	slices.Sort(concurrentes)
	return concurrentes, durConc, durTotal, nil
}

func aplicarRelojTraza(intervalos []intervaloPrueba, sinEjemplos []int, pruebas []vidaGoroutine) {
	for k, idx := range sinEjemplos {
		intervalos[idx].inicio = pruebas[k].inicio
		intervalos[idx].fin = pruebas[k].fin
	}
}

func marcarSolapesTopLevel(intervalos []intervaloPrueba) {
	orden := make([]int, len(intervalos))
	for i := range intervalos {
		orden[i] = i
	}
	slices.SortFunc(orden, func(a, b int) int {
		return cmp.Compare(intervalos[a].inicio, intervalos[b].inicio)
	})
	var maxFin int64
	for k, idx := range orden {
		if k > 0 && intervalos[idx].inicio < maxFin {
			intervalos[idx].paralela = true
			intervalos[orden[k-1]].paralela = true
		}
		if intervalos[idx].fin > maxFin {
			maxFin = intervalos[idx].fin
		}
	}
}

func fusionarVidas(vidas []vidaGoroutine) []vidaGoroutine {
	if len(vidas) <= 1 {
		return vidas
	}
	slices.SortFunc(vidas, func(a, b vidaGoroutine) int {
		if c := cmp.Compare(a.inicio, b.inicio); c != 0 {
			return c
		}
		return cmp.Compare(a.fin, b.fin)
	})
	out := make([]vidaGoroutine, 0, len(vidas))
	actual := vidas[0]
	for _, g := range vidas[1:] {
		if g.inicio <= actual.fin {
			actual.fin = max(actual.fin, g.fin)
			continue
		}
		out = append(out, actual)
		actual = g
	}
	return append(out, actual)
}

func solapaConGoroutine(iv intervaloPrueba, vidas []vidaGoroutine) bool {
	idx, _ := slices.BinarySearchFunc(vidas, iv.inicio, func(g vidaGoroutine, objetivo int64) int {
		return cmp.Compare(g.fin, objetivo)
	})
	return idx < len(vidas) && vidas[idx].inicio <= iv.fin
}

const infinitoTraza int64 = 1<<62 - 1

func extraerVidasGoroutines(ctx context.Context, traza string) (resultadoTraza, error) {
	cmd := exec.CommandContext(ctx, "go", "tool", "trace", "-d=parsed", traza) //nolint:gosec // traza temporal creada por esta herramienta
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return resultadoTraza{}, err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return resultadoTraza{}, err
	}
	rt, parseErr := parsearTraza(stdout)
	waitErr := cmd.Wait()
	if waitErr != nil {
		return resultadoTraza{}, fmt.Errorf("go tool trace: %w (%s)", waitErr, strings.TrimSpace(stderr.String()))
	}
	return rt, parseErr
}

type estadoTraza struct {
	tieneSync      bool
	offsetNs       int64
	esperando      int
	pendID         int64
	pendPadre      int64
	pendTime       int64
	esUsuario      map[int64]bool
	corriendoDesde map[int64]int64
	activasTest    map[int64]int
	pruebas        []vidaGoroutine
	usuarios       []vidaGoroutine
}

func parsearTraza(r io.Reader) (resultadoTraza, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, tamanoBufferSalida), scannerMaxLinea)

	st := estadoTraza{
		esUsuario:      map[int64]bool{},
		corriendoDesde: map[int64]int64{},
		activasTest:    map[int64]int{},
	}
	for sc.Scan() {
		st.procesarLinea(sc.Text())
	}
	if err := sc.Err(); err != nil {
		return resultadoTraza{}, err
	}
	if !st.tieneSync {
		return resultadoTraza{}, errors.New("la traza no contiene marca Sync")
	}
	for _, inicio := range st.corriendoDesde {
		st.usuarios = append(st.usuarios, vidaGoroutine{inicio: inicio, fin: infinitoTraza})
	}
	return resultadoTraza{
		offsetNs: st.offsetNs,
		pruebas:  st.pruebas,
		usuarios: fusionarVidas(st.usuarios),
	}, nil
}

func (st *estadoTraza) procesarLinea(linea string) {
	if st.esperando == 2 && strings.HasPrefix(linea, "\t") {
		st.registrarCreacion(linea)
		return
	}
	if st.esperando == 1 && strings.HasPrefix(linea, "TransitionStack=") {
		st.esperando = 2
		return
	}
	if !strings.HasPrefix(linea, "M=") {
		return
	}
	st.esperando = 0
	if !st.tieneSync && strings.Contains(linea, " Sync ") {
		st.leerSync(linea)
		return
	}
	if !strings.Contains(linea, "GoID=") {
		return
	}
	if strings.Contains(linea, "NotExist->Runnable") {
		if id, padre, ts, ok := leerCreacion(linea); ok {
			st.pendID, st.pendPadre, st.pendTime, st.esperando = id, padre, ts, 1
		}
		return
	}
	if strings.Contains(linea, "->Running") {
		st.registrarEjecucionInicio(linea)
		return
	}
	if strings.Contains(linea, "Running->") {
		st.registrarEjecucionFin(linea)
	}
}

func (st *estadoTraza) registrarCreacion(linea string) {
	st.esperando = 0
	fn, _, _ := strings.Cut(strings.TrimSpace(linea), " @ 0x")
	if fn == "testing.tRunner" {
		if st.pendPadre == 1 {
			idx := len(st.pruebas)
			st.pruebas = append(st.pruebas, vidaGoroutine{inicio: st.pendTime, fin: infinitoTraza})
			st.activasTest[st.pendID] = idx
		}
		return
	}
	if esGoroutineUsuario(fn) {
		st.esUsuario[st.pendID] = true
		st.usuarios = append(st.usuarios, vidaGoroutine{inicio: st.pendTime, fin: st.pendTime})
	}
}

func (st *estadoTraza) registrarEjecucionInicio(linea string) {
	id, _, ts, ok := leerCreacion(linea)
	if !ok || !st.esUsuario[id] {
		return
	}
	st.corriendoDesde[id] = ts
}

func (st *estadoTraza) registrarEjecucionFin(linea string) {
	id, _, ts, ok := leerCreacion(linea)
	if !ok {
		return
	}
	esMuerte := strings.Contains(linea, "Running->NotExist")
	if esMuerte {
		if idx, esTest := st.activasTest[id]; esTest {
			st.pruebas[idx].fin = ts
			delete(st.activasTest, id)
			return
		}
	}
	if !st.esUsuario[id] {
		return
	}
	if inicio, activo := st.corriendoDesde[id]; activo {
		st.usuarios = append(st.usuarios, vidaGoroutine{inicio: inicio, fin: max(ts, inicio)})
		delete(st.corriendoDesde, id)
	}
	if esMuerte {
		delete(st.esUsuario, id)
	}
}

func (st *estadoTraza) leerSync(linea string) {
	traceStr, okT := valorCampo(linea, "Trace=")
	wallStr, okW := valorCampo(linea, "Wall=")
	if !okT || !okW {
		return
	}
	traceNs, errT := strconv.ParseInt(traceStr, 10, 64)
	wall, errW := time.Parse(time.RFC3339Nano, wallStr)
	if errT != nil || errW != nil {
		return
	}
	st.offsetNs = wall.UnixNano() - traceNs
	st.tieneSync = true
}

func leerCreacion(linea string) (id, padre, ts int64, ok bool) {
	idStr, okID := valorCampo(linea, "GoID=")
	tStr, okT := valorCampo(linea, "Time=")
	if !okID || !okT {
		return 0, 0, 0, false
	}
	id, errID := strconv.ParseInt(idStr, 10, 64)
	ts, errT := strconv.ParseInt(tStr, 10, 64)
	if errID != nil || errT != nil {
		return 0, 0, 0, false
	}
	if pStr, okP := valorCampo(linea, " G="); okP {
		padre, _ = strconv.ParseInt(pStr, 10, 64)
	}
	return id, padre, ts, true
}

func valorCampo(linea, clave string) (string, bool) {
	_, resto, ok := strings.Cut(linea, clave)
	if !ok {
		return "", false
	}
	val, _, _ := strings.Cut(resto, " ")
	return val, val != ""
}

func esGoroutineUsuario(fn string) bool {
	if fn == "" || fn == "testing.tRunner" {
		return false
	}
	return !strings.HasPrefix(fn, "runtime.") && !strings.HasPrefix(fn, "runtime/trace.")
}
