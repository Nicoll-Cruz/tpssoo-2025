package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"general"
	"kernel/globals"
	"log/slog"
	"math"
	"net/http"

	//"path/filepath"
	"bufio"
	//"io"
	"os"
	"strconv"
	"time"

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

// //////////////////////* CREACION PROCESO INICIAL *////////////////////////
func CrearProceso(nuevoPID int, tamanio int) *globals.PCB {
	PCB := &globals.PCB{
		PID:          nuevoPID,
		PC:           0,
		EstadoActual: globals.New,
		Tamanio:      tamanio,
		MEyMT: [7]globals.MetEstadoYTiempo{
			0: {
				Estado:    globals.New,
				Tiempo:    0,
				CantVeces: 1,
			},
			// Los otros 6 elementos quedan con valores por defecto (Estado: "", Tiempo: 0, CantVeces: 0)
		},
		DuracionEstimada: globals.ServerConfig.Initial_estimate,
		UltimaRafagaReal: 0,
	}

	// Cargar pseudocódigo si corresponde
	/*if rutaCodigo != "" {
		instrucciones, err := ParsearInstruccionesDesdeArchivo(rutaCodigo)
		if err == nil {
			proceso.Instrucciones = instrucciones
		} else {
			slog.Warn(fmt.Sprintf("PID %d: No se pudieron cargar instrucciones", pid))
		}
	}
	*/

	//Agregar proceso a la cola NEW y a la cola de procesos
	AgregarACola(PCB, globals.New)
	return PCB
}

func CrearProcesoKernel(rutaArcPseudo string, tamanioProceso int) {

	CrearProceso(0, tamanioProceso)
	ChequeoMemoria()

	EjecutarPlanificadorLargoPlazo()
	EjecutarPlanificadorCortoPlazo()
	// PlanificadorMedianoPlazo()

}

func BuscarPCB(pid int) *globals.PCB {
	todasLasColas := []*globals.ColaProcesos{
		&globals.ProcesosNew,
		&globals.ProcesosReady,
		&globals.ProcesosExec,
		&globals.ProcesosBlocked,
	}

	for _, cola := range todasLasColas {
		for _, pcb := range cola.Procesos {
			if pcb.PID == pid {
				return pcb
			}
		}
	}

	return nil
}

////////////////////////* MANEJO DE PROCESOS *////////////////////////

func CambiarEstadoProceso(proceso *globals.PCB, nuevoEstado globals.Estado) {

	//Actuallizar métricas EyT
	tiempoActualMilisegundos := time.Now().UnixMilli()
	duracionEstado := tiempoActualMilisegundos - proceso.TiempoEntradaEstado

	proceso.MEyMT[proceso.EstadoActual].Estado = proceso.EstadoActual
	proceso.MEyMT[proceso.EstadoActual].Tiempo += int(duracionEstado)

	proceso.EstadoActual = nuevoEstado                     // Actualizar el estado actual del proceso
	proceso.TiempoEntradaEstado = tiempoActualMilisegundos // Actualizar el tiempo de entrada al nuevo estado
	proceso.EstadoActual = nuevoEstado
	//actualizar el tiempo y la cantidad de veces que estuvo en ese estado
	slog.Info("Estado del proceso " + strconv.Itoa(proceso.PID) + " cambio a " + nuevoEstado.String())

	//if proceso.EstadoActual == globals.Exit {?????????}
}

// //////////////////////* MANEJO DE COLAS *////////////////////////
func AgregarACola(proceso *globals.PCB, estado globals.Estado) {
	proceso.EstadoActual = estado
	proceso.TiempoEntradaEstado = time.Now().UnixMilli()

	// Actualizar métricas EyT iniciales
	proceso.MEyMT[estado] = globals.MetEstadoYTiempo{
		Estado: estado,
		Tiempo: 0,
	}

	switch estado {
	case globals.New:
		globals.TodosLosProcesos.Procesos = append(globals.TodosLosProcesos.Procesos, proceso)
		globals.ProcesosNew.Procesos = append(globals.ProcesosNew.Procesos, proceso)
		slog.Info(fmt.Sprintf("## (%d:0) Se crea el proceso - Estado: NEW", proceso.PID))

	case globals.Ready:
		globals.ProcesosReady.Procesos = append(globals.ProcesosReady.Procesos, proceso)
		slog.Info(fmt.Sprintf("## (%d) Pasa a estado: READY", proceso.PID))

	case globals.Exec:
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug(fmt.Sprintf("Proceso PID %d pasó a EXEC", proceso.PID))

	case globals.Blocked:
		globals.ProcesosBlocked.Procesos = append(globals.ProcesosBlocked.Procesos, proceso)
		slog.Debug(fmt.Sprintf("Proceso PID %d pasó a BLOCKED", proceso.PID))

	case globals.SuspBlocked:
		globals.ProcesosSuspBlocked.Procesos = append(globals.ProcesosSuspBlocked.Procesos, proceso)
		slog.Debug(fmt.Sprintf("Proceso PID %d pasó a SUSPBLOCKED", proceso.PID))

	case globals.SuspReady:
		globals.ProcesosSuspReady.Procesos = append(globals.ProcesosSuspReady.Procesos, proceso)
		slog.Debug(fmt.Sprintf("Proceso PID %d pasó a SUSPREADY", proceso.PID))

	default:
		slog.Warn(fmt.Sprintf("⚠️ Estado no reconocido para proceso PID %d", proceso.PID))
	}
}

func QuitarDeCola(cola *globals.ColaProcesos, pid int) {
	for i, p := range cola.Procesos {
		if p.PID == pid {
			cola.Procesos = append(cola.Procesos[:i], cola.Procesos[i+1:]...)
			return
		}
	}
}

func QuitarDeColaPorPID(pid int) {
	colas := []*globals.ColaProcesos{
		&globals.ProcesosNew,
		&globals.ProcesosReady,
		&globals.ProcesosExec,
		&globals.ProcesosBlocked,
	}

	for _, cola := range colas {
		var nuevos []*globals.PCB
		for _, p := range cola.Procesos {
			if p.PID != pid {
				nuevos = append(nuevos, p)
			}
		}
		cola.Procesos = nuevos
	}
}

////////////////////////* VALIDACION MEMORIA *////////////////////////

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

func ValidarEspacioMemoria(proceso globals.ProcesoMemoria) bool {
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

func LiberarMemoria(p globals.ProcesoMemoria) bool {
	body, _ := json.Marshal(p)
	resp, err := general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, body, "/finalizarProceso")

	if err != nil {
		slog.Error("Error al liberar memoria", "PID", p.PID)
		return false
	}

	var r struct{ Status string }
	json.Unmarshal(resp, &r)

	if r.Status == "OK" {
		slog.Debug("Memoria liberada para PID:", "PID", p.PID)
		return true
	}

	return false
}

////////////////////////* CALCULO SJF *////////////////////////

// Metodo que calcula el tiempo restante
func TiempoEjecutado(p *globals.PCB) float64 {
	for _, metrica := range p.MEyMT {
		if metrica.Estado == globals.Exec {
			return float64(metrica.Tiempo) / 1000.0 // tiempo en segundos
		}
	}
	return 0
}

func TiempoRestante(p *globals.PCB) float64 {
	return math.Max(0, p.DuracionEstimada-TiempoEjecutado(p))
}

func ActualizarEstimacionSJF(p *globals.PCB, rafagaReal float64) {
	α := globals.ServerConfig.Alpha
	anterior := p.DuracionEstimada
	nueva := α*rafagaReal + (1-α)*anterior
	p.DuracionEstimada = nueva

	slog.Info(fmt.Sprintf("Estimación actualizada - PID %d: R(n)=%.2f | Est(n)=%.2f → Est(n+1)=%.2f",
		p.PID, rafagaReal, anterior, nueva))
}

////////////////////////* COMUNICACION *////////////////////////

func EnviarACPU(proceso *globals.PCB) {
	body := map[string]int{
		"PID": proceso.PID,
		"PC":  proceso.PC,
	}
	jsonData, _ := json.Marshal(body)
	http.Post("http://CPU_IP/dispatch", "application/json", bytes.NewBuffer(jsonData))
}

func EnviarIO(nombre string, solicitud *globals.SolicitudIO) {
	body := map[string]interface{}{
		"PID":    solicitud.Proceso.PID,
		"Tiempo": solicitud.Tiempo,
	}

	jsonData, _ := json.Marshal(body)
	http.Post(fmt.Sprintf("http://%s/io", globals.DispositivosIO[nombre].URL), "application/json", bytes.NewBuffer(jsonData))
}
