// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"

	"git.sytue.eu/sytue/one/tools/internal/comopython"
)

// Los códigos de publicar-acotado que lee `apple-firma.sh subir`.
const (
	codigoLimiteInvalido = 2   // un límite de 0 o menos: no se intenta nada
	codigoDuplicado      = 3   // App Store Connect ya tenía ese build
	codigoAgotado        = 124 // dos intentos sin acabar dentro del límite
)

// publicarAcotado es publicar_acotado: ejecuta la orden (`app-store-connect publish
// --path <paquete>`) en su propia sesión con un límite de tiempo, y si vence mata su
// grupo de procesos entero (altool se ha colgado 3 h 36 min sin escribir ni salir) y
// lo intenta una vez más. Nunca reintenta un rechazo de Apple. La salida de cada
// intento va a stderr cuando acaba, con los saltos de línea de un fichero de texto de
// Python. Sale con el código de la orden, con 3 si falló porque ese build ya estaba
// subido, con 124 tras dos tiempos agotados y con 2 si el límite no es positivo.
func publicarAcotado(e *entorno, args []string) error {
	// float() de Python: espacios alrededor, inf y nan valen, y lo que no cabe es infinito.
	limite, err := strconv.ParseFloat(strings.TrimFunc(args[0], espacioPy), 64)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return fmt.Errorf("could not convert string to float: %q", args[0])
	}
	if limite <= 0 {
		return &fin{codigo: codigoLimiteInvalido}
	}
	orden := args[1:]
	for intento := 1; intento <= 2; intento++ {
		texto, estado, agotado, err := intentarAcotado(orden, limite)
		if err != nil {
			return err
		}
		fmt.Fprint(e.errores, comopython.SaltosUniversales(texto))
		if agotado {
			fmt.Fprintf(e.errores, "::warning::tiempo agotado (%ss) subiendo %s (intento %d/2)\n", formatoG(limite), orden[len(orden)-1], intento)
			continue
		}
		if estado != 0 && strings.Contains(texto, "ENTITY_ERROR.ATTRIBUTE.INVALID.DUPLICATE") {
			return &fin{codigo: codigoDuplicado}
		}
		if estado != 0 {
			return &fin{codigo: estado}
		}
		return nil
	}
	return &fin{codigo: codigoAgotado}
}

// intentarAcotado lanza la orden con su salida (y su stderr) a un temporal, como el
// Popen con start_new_session=True del original, y espera hasta el límite.
func intentarAcotado(orden []string, limite float64) (texto string, estado int, agotado bool, err error) {
	temporal, err := os.CreateTemp("", "apple-guion-publicar-")
	if err != nil {
		return "", 0, false, err
	}
	defer func() {
		_ = temporal.Close()
		_ = os.Remove(temporal.Name())
	}()
	// Sin contexto que la cancele: el límite lo lleva el temporizador, que mata el grupo entero.
	cmd := exec.CommandContext(context.Background(), orden[0], orden[1:]...) //nolint:gosec // G204: la orden que pasa apple-firma.sh.
	cmd.Stdout, cmd.Stderr = temporal, temporal
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return "", 0, false, err
	}
	hecho := make(chan error, 1)
	go func() { hecho <- cmd.Wait() }()
	var reloj <-chan time.Time
	// Con un límite infinito o NaN, wait(timeout=…) de Python no vencía nunca.
	if limite < math.MaxInt64/float64(time.Second) {
		temporizador := time.NewTimer(time.Duration(limite * float64(time.Second)))
		defer temporizador.Stop()
		reloj = temporizador.C
	}
	var errEspera error
	select {
	case errEspera = <-hecho:
	case <-reloj:
		agotado = true
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
			return "", 0, false, err
		}
		<-hecho //nolint:errcheck // el estado de un intento agotado no cuenta
	}
	if _, err := temporal.Seek(0, io.SeekStart); err != nil {
		return "", 0, false, err
	}
	leido, err := io.ReadAll(temporal)
	if err != nil {
		return "", 0, false, err
	}
	if agotado {
		return string(leido), 0, true, nil
	}
	return string(leido), codigoDeSalida(cmd, errEspera), false, nil
}

// codigoDeSalida es el returncode de Popen pasado por sys.exit: si la orden murió
// por una señal N, returncode es -N y el proceso sale con 256-N.
func codigoDeSalida(cmd *exec.Cmd, err error) int {
	if err == nil {
		return 0
	}
	if st, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && st.Signaled() {
		return (256 - int(st.Signal())) & 0xFF
	}
	return cmd.ProcessState.ExitCode()
}

// formatoG es `f"{limite:g}"`: seis cifras significativas, sin ceros de sobra.
func formatoG(f float64) string {
	s := strconv.FormatFloat(f, 'g', 6, 64)
	if mantisa, exponente, ok := strings.Cut(s, "e"); ok && len(exponente) == 2 {
		return mantisa + "e" + exponente[:1] + "0" + exponente[1:]
	}
	return s
}
