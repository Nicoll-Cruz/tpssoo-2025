package utils

import (
	"encoding/json"
	"fmt"
	//"general"
	"kernel/globals"
	"log/slog"
	"net/http"
	"time"

	//"path/filepath"
	"bufio"
	//"io"
	"os"
	"strconv"

	//"bytes"
	"strings"
)

// Constantes de Algoritmos de Planificación
const FIFO = "FIFO"
const PMCP = "PMCP"

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type Paquete struct {
	Valores []string `json:"valores"`
}

func RecibirPaquetes(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var paquete Paquete
	err := decoder.Decode(&paquete)
	if err != nil {
		slog.Info("error al decodificar mensaje: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Info("me llego un paquete de un cliente", "Paquete", paquete)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Error("Error al decodificar mensaje: " + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un mensaje de un cliente", "Mensaje:", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error(err.Error())
		return
	}
}
func IniciarConfiguracion(filePath string) *globals.ConfigKernel {
	var config *globals.ConfigKernel
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leídos del .json en la estructura definida para el manejo de configs.

	return config
}

////////////////////////* CREACION PROCESO INICIAL *////////////////////////

func CrearProcesoInicial(rutaArcPseudo string, tamanioProceso int) {
	IniciarPlanificadorLargoPlazo()

	CrearProceso(0, tamanioProceso)

	// Parsear y cargar instrucciones del archivo de pseudocodigo
	// instrucciones, _ := parsearInstrucciones(rutaArchivo)

	ChequeoMemoria()
}

func AgregarACola(proceso *globals.PCB, estado globals.Estado) {
	switch estado {
	case globals.New:
		globals.TodosLosProcesos.Procesos = append(globals.TodosLosProcesos.Procesos, proceso)
		globals.ProcesosNew.Procesos = append(globals.ProcesosNew.Procesos, proceso)
		proceso.EstadoActual = globals.New
		// Comenzar metricas EyT TODO
		slog.Info("## (<" + strconv.Itoa(proceso.PID) + ">:0) Se crea el proceso - Estado: NEW")

	case globals.Exec:
		CambiarEstadoProceso(proceso, globals.Exec)
		//proceso.EstadoActual = globals.Exec
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: EXEC")

	case globals.Exit:
		CambiarEstadoProceso(proceso, globals.Exit)
		//proceso.EstadoActual = globals.exit
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: EXIT")

	case globals.Ready:
		CambiarEstadoProceso(proceso, globals.Ready)
		//proceso.EstadoActual = globals.Ready
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: READY")

	case globals.Blocked:
		CambiarEstadoProceso(proceso, globals.Blocked)
		//proceso.EstadoActual = globals.Blocked
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: BLOCKED")

	case globals.SuspBlocked:
		CambiarEstadoProceso(proceso, globals.SuspBlocked)
		//proceso.EstadoActual = globals.SuspBlocked
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: SUSPBLOCKED")

	case globals.SuspReady:
		CambiarEstadoProceso(proceso, globals.SuspReady)
		//proceso.EstadoActual = globals.SuspReady
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: SUSPREADY")

	default:
		slog.Error("No se logro encolar al proceso")
	}
}

// Esta funcion Valida el espacio Libre en memoria para pasar los procesos de NEW a READY
func ChequeoMemoria() {
	if len(globals.ProcesosNew.Procesos) > 0 && !globals.PlaniLargoPlazoPausado { // cuando es el primer proceso

		proceso := globals.ProcesosNew.Procesos[0]

		var procesoAEnviarAMemoria globals.ProcesoMemoria
		procesoAEnviarAMemoria.PID = proceso.PID
		procesoAEnviarAMemoria.Tamanio = proceso.Tamanio

		// validar que hay espacio disponible en memoria
		hayEspacioDisponible := ValidarEspacioMemoria(procesoAEnviarAMemoria)

		switch globals.ServerConfig.Ready_ingress_algorithm {
		case FIFO:
			// Si hay espacio disponible
			if hayEspacioDisponible {
				// Sacar de cola NEW el proceso
				globals.ProcesosNew.Procesos = globals.ProcesosNew.Procesos[1:]
				slog.Info("El proceso con el PID " + strconv.Itoa(proceso.PID) + "fue sacado de la cola NEW")

				// Encolar en READY
				AgregarACola(proceso, globals.Ready)

				slog.Debug("El proceso con PID " + strconv.Itoa(proceso.PID) + "fue removido de NEW y pasado a READY")
			} else {
				slog.Debug("No hay espacio suficiente para que el proceso pase a READY")
			}
		case PMCP: // TODO

		}

	} else {
	}

}

/* func ValidarEspacioMemoria(proceso globals.ProcesoMemoria) bool {
	mensaje, err := json.Marshal(proceso) // codifica para mandar el espacio a memoria
	if err != nil {
		slog.Error("Error codificando mensaje.")
		return false
	}

	respMemoriaJson, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, mensaje, "/memoriaDisponible")

	if err != nil {
		slog.Debug("No hay espacio suficiente en memoria para almacenar al proceso PID:", "pid", proceso.PID)
		return false
	}

	var respuesta struct {
		Status string `json:"status"`
	}

	err = json.Unmarshal(respMemoriaJson, &respuesta)
	if err != nil {
		slog.Error("Fallo al decodificar la respuesta de memoria para crear el proceso con PID:", "pid", proceso.PID)
		return false
	}

	if respuesta.Status == "OK" {
		slog.Debug("Memoria disponible confirmada para el proceso PID:", "pid", proceso.PID)
		return true
	} else {
		slog.Warn("No hay memoria suficiente para el proceso PID:", "pid", proceso.PID)
		return false
	}

} */

func CambiarEstadoProceso(proceso *globals.PCB, nuevoEstado globals.Estado) {

	//Actualizar métricas EyT
	tiempoActualMilisegundos := time.Now().UnixMilli()
	duracionEstado := tiempoActualMilisegundos - proceso.TiempoEntradaEstado

	proceso.MEyMT[proceso.EstadoActual].Estado = proceso.EstadoActual
	proceso.MEyMT[proceso.EstadoActual].Tiempo += int(duracionEstado)

	proceso.EstadoActual = nuevoEstado                     // Actualizar el estado actual del proceso
	proceso.TiempoEntradaEstado = tiempoActualMilisegundos // Actualizar el tiempo de entrada al nuevo estado

	//actualizar el tiempo y la cantidad de veces que estuvo en ese estado
	proceso.MEyMT[nuevoEstado].Estado = nuevoEstado
	proceso.MEyMT[nuevoEstado].CantVeces++

	//if proceso.EstadoActual == globals.Exit {?????????}

	slog.Info("Estado del proceso " + strconv.Itoa(proceso.PID) + " cambio a " + nuevoEstado.String())
}

func ParsearInstruccionesDesdeArchivo(path string) ([]globals.Instruccion, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("error abriendo el archivo: %w", err)
	}
	defer file.Close()

	var instrucciones []globals.Instruccion
	scanner := bufio.NewScanner(file)

	lineaNum := 1
	for scanner.Scan() {
		linea := strings.TrimSpace(scanner.Text())

		// Ignorar líneas vacías o con solo espacios
		if linea == "" {
			lineaNum++
			continue
		}

		// Separar por espacios
		tokens := strings.Fields(linea)
		if len(tokens) == 0 {
			lineaNum++
			continue
		}

		inst := globals.Instruccion{
			Operacion:  tokens[0],
			Parametros: tokens[1:], // El resto son los parámetros
		}

		instrucciones = append(instrucciones, inst)
		lineaNum++
	}

	// Chequear error durante el escaneo
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error leyendo archivo línea por línea: %w", err)
	}

	return instrucciones, nil
}
