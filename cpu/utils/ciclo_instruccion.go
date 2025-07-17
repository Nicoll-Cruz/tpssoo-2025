package utils

import (
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

func Fetch(proceso globals.PedidoDeInstruccion) (string, error) {
	// Armamos el request con PID y PC
	req := globals.PedidoDeInstruccion{
		PID: proceso.PID,
		PC:  proceso.PC,
	}

	// Lo convertimos a JSON (Marshal)
	reqBytes, err := json.Marshal(req)
	if err != nil {
		slog.Error("Error al codificar request para Memoria", "error", err)
		return "EXIT", nil
	}

	// Hacemos la peticion POST a Memoria (usando tu funcion EnviarMensaje)
	bodyBytes, err := general.EnviarMensaje(
		globals.ClientConfig.Ip_memory,
		globals.ClientConfig.Port_memory,
		reqBytes, // ahora enviamos el JSON correcto
		"obtenerInstruccion",
	)
	if err != nil {
		slog.Error("Error al hacer peticion a Memoria", "error", err)
		return "EXIT", nil
	}

	// Estructura esperada de la respuesta JSON
	var res struct {
		Instruccion string `json:"instruccion"`
	}

	// Parseamos el JSON recibido (Unmarshal)
	err = json.Unmarshal(bodyBytes, &res)
	if err != nil {
		slog.Error("Error al parsear el JSON de Memoria", "error", err)
		return "EXIT", nil
	}

	slog.Info("Instruccion obtenida desde Memoria", "instr", res.Instruccion)
	return res.Instruccion, nil
}

// Decode
func Decode(instruccion string) (globals.InstruccionDecodificada, error) {
	partes := strings.Fields(instruccion)

	if len(partes) == 0 {
		return globals.InstruccionDecodificada{}, fmt.Errorf("instruccion vacia")
	}

	return globals.InstruccionDecodificada{
		Operacion:  partes[0],
		Parametros: partes[1:],
	}, nil
}

// Execute
func Execute(p globals.PedidoDeInstruccion, instr globals.InstruccionDecodificada) bool {
	slog.Info("## Ejecutando instruccion", "PID", p.PID, "PC", p.PC, "Instr", instr.Operacion)

	switch instr.Operacion {
	case "NOOP":
		time.Sleep(1 * time.Second)
		return true

	case "WRITE":
		valorTexto := instr.Parametros[1]
		valorInt := hashString(valorTexto)
		EscribirEnMemoria(p.PID, instr.DireccionLogica, valorInt)
		slog.Info(fmt.Sprintf("## PID:%d - WRITE - Dirección física:%d - Dato:%s - Valor guardado:%d",
			p.PID, instr.DireccionLogica, valorTexto, valorInt))
		return true

	case "READ":
		tam, _ := strconv.Atoi(instr.Parametros[1])
		valor := LeerDeMemoria(p.PID, instr.DireccionLogica, tam)
		valorLeido := string(valor)
		slog.Info(fmt.Sprintf("## PID:%d - READ - Dirección física:%d - Tamaño:%d - Valor:%s",
			p.PID, instr.DireccionLogica, tam, valorLeido))
		return true

	case "GOTO":
		nuevoPC, _ := strconv.Atoi(instr.Parametros[0])
		p.PC = nuevoPC
		slog.Info("GOTO ejecutado", "nuevo PC", nuevoPC)
		return true

	case "IO":
		SyscallIO(p, instr.Operacion, instr.Parametros)
		return false

	case "INIT_PROC":

		SyscallInitProc(p.PID, instr.Operacion, instr.Parametros)
		return true

	case "DUMP_MEMORY":
		SyscallDumpMemory(p.PID, instr.Operacion, instr.Parametros)
		return false

	case "EXIT":
		slog.Info("## Finaliza el proceso", "PID", p.PID)
		LimpiarTLB(p.PID)
		LimpiarCache(p.PID)
		SyscallExit(p.PID, instr.Operacion, instr.Parametros)
		return false

	default:
		slog.Warn("Instrucción no reconocida", "Instr", instr.Operacion)
		return false
	}
}

func CicloInstruccion(proceso globals.PedidoDeInstruccion) {
	for {
		// FETCH
		rawInstr, err := Fetch(proceso)
		if err != nil {
			slog.Error("Error obteniendo instrucción", "error", err)
			break
		}
		// DECODE
		decoded, err := Decode(rawInstr)
		if err != nil {
			slog.Error("Error en Decode", "error", err)
			break
		}

		// EXECUTE
		continuar := Execute(proceso, decoded)
		if !continuar {
			break
		}

		// CHECK INTERRUPT + PC++
		proceso.PC++
	}
}
