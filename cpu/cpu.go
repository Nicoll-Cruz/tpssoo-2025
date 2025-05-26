package main

import (
	//"net/http"
	"bytes"
	"cpu/globals"
	"cpu/utils"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	//"time"
	"io"
	
)

func main() {

	globals.ClientConfig = utils.IniciarConfiguracion("cpuConfig.json")

	//Confuración del logger
	general.ConfigurarLogger("cpu.log", globals.ClientConfig.Log_level)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config

	// Log de control para verificar que el mensaje existe
	slog.Info("Mensaje a enviar:", "msg", globals.ClientConfig.Mensaje)

	// Crear enrutador HTTP para manejar múltiples endpoints.
	mux := http.NewServeMux()

	// Este handler se encargará de procesar solicitudes relacionadas con el envío y recepción de paquetes.
	mux.HandleFunc("/recibirPIDyPC", utils.Fetch)
	
	// Este handler se encargará de procesar mensajes simples enviados por el cliente.
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)

	//Servidor HTTP para recibir instrucciones
	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ClientConfig.Port_cpu, mux)
	}()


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
		if CheckInterrupt(p) {
			slog.Info("## Llega interrupción al puerto Interrupt", "PID", p.PID)
			break
		}
	}
}



// Función que simula consultar al Kernel si hay una interrupción para este proceso
// Por ahora devuelve siempre false
func CheckInterrupt(p Proceso) bool {
	return false
}

func SyscallIO(p Proceso, tiempo int) {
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
