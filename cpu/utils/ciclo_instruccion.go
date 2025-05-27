package utils

import (
	//"bufio"
	//"bytes"
	"cpu/globals"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

// Simula pedirle a la memoria la instrucción actual según el PC del proceso
// Por ahora lo devolvemos fijo para probar
// fetch se conecta con el módulo Memoria para pedir la instrucción en la posición PC del proceso
func Fetch(p globals.Proceso) string {
	// Armamos la URL de la petición
	ip := globals.ClientConfig.Ip_memory
	port := strconv.Itoa(globals.ClientConfig.Port_memory)
	url := fmt.Sprintf("http://%s:%s/instruccion?pid=%d&pc=%d", ip, port, p.PID, p.PC) //no deberia enviarse de esta manera

	// Hacemos la petición GET
	resp, err := http.Get(url)
	if err != nil {
		slog.Error("Error al hacer GET a Memoria", "error", err)
		return "EXIT" // En caso de error, terminamos el proceso
	}
	defer resp.Body.Close()

	// Leemos el body de la respuesta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Error("Error al leer la respuesta de Memoria", "error", err)
		return "EXIT"
	}

	// Estructura esperada de la respuesta JSON
	var res struct {
		Instruccion string `json:"instruccion"`
	}

	err = json.Unmarshal(body, &res)
	if err != nil {
		slog.Error("Error al parsear el JSON de Memoria", "error", err)
		return "EXIT"
	}

	slog.Info("Instrucción obtenida desde Memoria", "instr", res.Instruccion)

	return res.Instruccion
}

// Simula la ejecución de instrucciones según su tipo
// Devuelve false si hay que cortar el ciclo (ej: EXIT o instrucción no válida)
func Execute(p globals.Proceso, instruccion string) bool {
	slog.Info("## Ejecutando instrucción", "PID", p.PID, "PC", p.PC, "Instr", instruccion)

	switch {
	case instruccion == "NOOP":
		return true

	case instruccion == "EXIT":
		slog.Info("## Finaliza el proceso", "PID", p.PID)
		return false

	case strings.HasPrefix(instruccion, "IO"):
		// Parseamos el valor después de "IO "
		partes := strings.Split(instruccion, " ")
		if len(partes) != 2 {
			slog.Warn("Instrucción IO mal formada", "instr", instruccion)
			return false
		}
		tiempo, err := strconv.Atoi(partes[1])
		if err != nil {
			slog.Warn("No se pudo interpretar el tiempo de IO", "instr", instruccion)
			return false
		}

		SyscallIO(p, tiempo)
		return false // el proceso se bloquea, termina el ciclo

	default:
		slog.Warn("Instrucción no reconocida", "Instr", instruccion)
		return false
	}

}

// Esta función simula el ciclo de instrucción de una CPU real (Fetch → Decode → Execute → CheckInterrupt)
func CicloInstruccion(p globals.Proceso) {
	for {
		// Etapa 1: FETCH
		// En este paso se "busca" la próxima instrucción a ejecutar
		slog.Info("FETCH", "PID", p.PID, "PC", p.PC)
		instruccion := Fetch(p)

		// Etapa 2: DECODE
		// Acá se interpreta la instrucción obtenida
		slog.Info("DECODE", "Instrucción", instruccion)

		// Etapa 3: EXECUTE
		// Se ejecuta la instrucción. Si devuelve false, se corta el ciclo (proceso terminado o error)
		if !Execute(p, instruccion) {
			break
		}

		// Si la instrucción no fue un GOTO (que modificaría el PC), avanzamos al siguiente
		p.PC++

		// Etapa 4: CHECK INTERRUPT
		// Se consulta si el Kernel mandó una interrupción para este proceso
		if CheckInterrupt(p) {
			slog.Info("## Llega interrupción al puerto Interrupt", "PID", p.PID)
			break
		}
	}
}
