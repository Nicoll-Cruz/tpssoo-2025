package main

import (
	//"net/http"
	"bytes"
	"cpu/globals"
	"cpu/utils"
	"encoding/json"
	"fmt"
	"general"
	"io/ioutil"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	//"time"
)

func main() {

	globals.ClientConfig = utils.IniciarConfiguracion("cpuConfig.json")

	//Confuración del logger
	general.ConfigurarLogger("cpu.log", globals.ClientConfig.Log_level)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config

	// Log de control para verificar que el mensaje existe
	slog.Info("Mensaje a enviar:", "msg", globals.ClientConfig.Mensaje)

	// enviar un mensaje al servidor MEMORIA con el valor de la config
	// general.EnviarMensaje(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory, globals.ClientConfig.Mensaje)

	// enviar un mensaje al servidor KERNEL con el valor de la config
	// general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, globals.ClientConfig.Mensaje)

	// generamos un paquete y lo enviamos al servidor
	//general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory)

	go func() {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory)
		//time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación

	}()
	go func() {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel)
		//time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación
	}()

	go CicloInstruccion(Proceso{PID: 1, PC: 0})

	select {} // Bloqueamos el programa para que no termine
}

// Estructura que representa un proceso simulado para el ciclo de instrucción
type Proceso struct {
	PID int // Identificador del proceso
	PC  int // Program Counter: indica qué instrucción debe ejecutar
}

// Esta función simula el ciclo de instrucción de una CPU real (Fetch → Decode → Execute → CheckInterrupt)
func CicloInstruccion(p Proceso) {
	for {
		// Etapa 1: FETCH
		// En este paso se "busca" la próxima instrucción a ejecutar
		slog.Info("FETCH", "PID", p.PID, "PC", p.PC)
		instruccion := fetch(p)

		// Etapa 2: DECODE
		// Acá se interpreta la instrucción obtenida
		slog.Info("DECODE", "Instrucción", instruccion)

		// Etapa 3: EXECUTE
		// Se ejecuta la instrucción. Si devuelve false, se corta el ciclo (proceso terminado o error)
		if !execute(p, instruccion) {
			break
		}

		// Si la instrucción no fue un GOTO (que modificaría el PC), avanzamos al siguiente
		p.PC++

		// Etapa 4: CHECK INTERRUPT
		// Se consulta si el Kernel mandó una interrupción para este proceso
		if checkInterrupt(p) {
			slog.Info("## Llega interrupción al puerto Interrupt", "PID", p.PID)
			break
		}
	}
}

// Simula pedirle a la memoria la instrucción actual según el PC del proceso
// Por ahora lo devolvemos fijo para probar
// fetch se conecta con el módulo Memoria para pedir la instrucción en la posición PC del proceso
func fetch(p Proceso) string {
	// Armamos la URL de la petición
	ip := globals.ClientConfig.Ip_memory
	port := strconv.Itoa(globals.ClientConfig.Port_memory)
	url := fmt.Sprintf("http://%s:%s/instruccion?pid=%d&pc=%d", ip, port, p.PID, p.PC)//no deberia enviarse de esta manera

	// Hacemos la petición GET
	resp, err := http.Get(url)
	if err != nil {
		slog.Error("Error al hacer GET a Memoria", "error", err)
		return "EXIT" // En caso de error, terminamos el proceso
	}
	defer resp.Body.Close()

	// Leemos el body de la respuesta
	body, err := ioutil.ReadAll(resp.Body)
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
func execute(p Proceso, instruccion string) bool {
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

		syscallIO(p, tiempo)
		return false // el proceso se bloquea, termina el ciclo

	default:
		slog.Warn("Instrucción no reconocida", "Instr", instruccion)
		return false
	}

}

// Función que simula consultar al Kernel si hay una interrupción para este proceso
// Por ahora devuelve siempre false
func checkInterrupt(p Proceso) bool {
	return false
}

func syscallIO(p Proceso, tiempo int) {
	ip := globals.ClientConfig.Ip_kernel
	port := strconv.Itoa(globals.ClientConfig.Port_kernel)
	url := fmt.Sprintf("http://%s:%s/io", ip, port)

	payload := map[string]interface{}{
		"pid":    p.PID,
		"tiempo": tiempo,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		slog.Error("Error al serializar JSON para syscall IO", "error", err)
		return
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al hacer POST de syscall IO al Kernel", "error", err)
		return
	}
	defer resp.Body.Close()

	slog.Info("Syscall IO enviada al Kernel", "PID", p.PID, "tiempo", tiempo)
}
