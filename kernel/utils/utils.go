package utils

import (
	"encoding/json"
	"fmt"
	"kernel/globals"
	"log/slog"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"
)

// Constantes de Algoritmos de Planificación
const FIFO = "FIFO"
const PMCP = "PMCP"
const SJF = "SJF"
const SRT = "SRT"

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

func CrearProcesoKernel(ArcPseudo string, tamanioProceso int) {
	pcb := CrearProceso(0, tamanioProceso, ArcPseudo)

	mem := globals.ProcesoMemoria{
		PID:        pcb.PID,
		Tamanio:    pcb.Tamanio,
		NombreArch: ArcPseudo,
	}

	ValidarEspacioMemoria(mem)

	go EjecutarPlanificadorLargoPlazo()
	go EjecutarPlanificadorCortoPlazo()
	// go EjecutarPlanificadorMedianoPlazo()

}

func BuscarPCB(pid int) *globals.PCB {
	todasLasColas := []*globals.ColaProcesos{
		&globals.ProcesosNew,
		&globals.ProcesosReady,
		&globals.ProcesosExec,
		&globals.ProcesosBlocked,
		&globals.ProcesosSuspReady,
		&globals.ProcesosSuspBlocked,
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

	QuitarDeCola(proceso.EstadoActual, proceso.PID)
	ActualizarMetricasYCambiarEstado(proceso, nuevoEstado)
	AgregarACola(proceso, nuevoEstado)

	// VALIDAR
	if nuevoEstado == globals.Blocked {
		go iniciarTimerSuspension(proceso)
	}
}

func ActualizarMetricasYCambiarEstado(proceso *globals.PCB, nuevoEstado globals.Estado) {

	//Actualizar métricas EyT
	tiempoActualMilisegundos := time.Now().UnixMilli()
	duracionEstado := tiempoActualMilisegundos - proceso.TiempoEntradaEstado

	proceso.MEyMT[proceso.EstadoActual].Estado = proceso.EstadoActual
	proceso.MEyMT[proceso.EstadoActual].Tiempo += int(duracionEstado)

	proceso.EstadoActual = nuevoEstado                     // Actualizar el estado actual del proceso
	proceso.TiempoEntradaEstado = tiempoActualMilisegundos // Actualizar el tiempo de entrada al nuevo estado

	proceso.MEyMT[nuevoEstado].Estado = nuevoEstado
	proceso.MEyMT[nuevoEstado].CantVeces++

	slog.Info(fmt.Sprintf("## (%d) Pasa del estado %s al estado %s",
		proceso.PID,
		proceso.EstadoActual.String(),
		nuevoEstado.String()))

}

// //////////////////////* MANEJO DE COLAS *////////////////////////
func AgregarACola(proceso *globals.PCB, estado globals.Estado) {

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
	case globals.Exit:
		globals.ProcesosExit.Procesos = append(globals.ProcesosExit.Procesos, proceso)
		slog.Debug(fmt.Sprintf("Proceso PID %d pasó a EXIT", proceso.PID))
	default:
		slog.Warn(fmt.Sprintf("Estado no reconocido para proceso PID %d", proceso.PID))
	}
}

func QuitarDeCola(estado globals.Estado, pid int) {
	var cola *globals.ColaProcesos

	switch estado {
	case globals.New:
		cola = &globals.ProcesosNew
	case globals.Ready:
		cola = &globals.ProcesosReady
	case globals.Exec:
		cola = &globals.ProcesosExec
	case globals.Blocked:
		cola = &globals.ProcesosBlocked
	case globals.SuspReady:
		cola = &globals.ProcesosSuspReady
	case globals.SuspBlocked:
		cola = &globals.ProcesosSuspBlocked
	case globals.Exit:
		// No se quita de la cola de exit, ya que no es necesario
		slog.Warn(fmt.Sprintf("No se puede quitar un proceso de la cola Exit, PID: %d", pid))
	default:
		slog.Warn(fmt.Sprintf("Estado no reconocido: %s", estado.String()))
		return
	}

	// Buscar y eliminar el proceso
	for i, p := range cola.Procesos {
		if p.PID == pid {
			cola.Procesos = append(cola.Procesos[:i], cola.Procesos[i+1:]...)
			slog.Debug(fmt.Sprintf("Proceso PID %d eliminado de cola %s", pid, estado.String()))
			return
		}
	}
	slog.Debug(fmt.Sprintf("Proceso PID %d no encontrado en cola %s", pid, estado.String()))
}

func QuitarDeColaPorPID(pid int) {
	colas := []*globals.ColaProcesos{
		&globals.ProcesosNew,
		&globals.ProcesosReady,
		&globals.ProcesosExec,
		&globals.ProcesosBlocked,
		&globals.ProcesosSuspReady,
		&globals.ProcesosSuspBlocked,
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


////////////////////////* CALCULO SJF *////////////////////////

// Metodo que calcula el tiempo restante
func TiempoEjecutado(p *globals.PCB) float64 {
	for _, metrica := range p.MEyMT {
		if metrica.Estado == globals.Exec {
			return float64(time.Now().UnixNano()-p.TiempoEntradaEstado) / 1e6 // Division por milisegundos 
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
