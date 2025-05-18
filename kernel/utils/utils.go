package utils

import (
	"encoding/json"
	"fmt"
	"kernel/globals"
	"log/slog"
	"net/http"

	//"io"
	"os"
	"strconv"
	//"bytes"
)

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
		slog.Info("error al decodificar mensaje: ", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Info("me llego un paquete de un cliente")
	slog.Info("Paquete", paquete)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Error("Error al decodificar mensaje: ", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un mensaje de un cliente")
	slog.Info("Mensaje:", mensaje)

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

////////////////////////* CREACION PROCESO *////////////////////////

func CrearProcesoInicial(rutaArcPseudo string, tamanioProceso int) {
	PCB := CrearProceso(0, tamanioProceso)

	//Agregar proceso a la cola NEW y a la cola de procesos
	AgregarACola(PCB, globals.New)

	// Parsear y cargar instrucciones del archivo de pseudocodigo
	// instrucciones, _ := cargarCodigoDesdeArchivo(rutaArcPseudo

	//validarNew()
}

func AgregarACola(proceso *globals.PCB, estado globals.Estado) {
	switch estado {
	case globals.New:
		globals.TodosLosProcesos.Procesos = append(globals.TodosLosProcesos.Procesos, proceso)
		globals.ProcesosNew.Procesos = append(globals.ProcesosNew.Procesos, proceso)
		proceso.EstadoActual = globals.New
		slog.Info("## (<" + strconv.Itoa(proceso.PID) + ">:0) Se crea el proceso - Estado: NEW")

	case globals.Exec:
		proceso.EstadoActual = globals.Exec
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: EXEC")

	case globals.Exit:
		proceso.EstadoActual = globals.Exit
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: EXIT")

	case globals.Ready:
		proceso.EstadoActual = globals.Ready
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: READY")

	case globals.Blocked:
		proceso.EstadoActual = globals.Blocked
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: BLOCKED")

	case globals.SuspBlocked:
		proceso.EstadoActual = globals.SuspBlocked
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: SUSPBLOCKED")

	case globals.SuspReady:
		proceso.EstadoActual = globals.SuspReady
		globals.ProcesosExec.Procesos = append(globals.ProcesosExec.Procesos, proceso)
		slog.Debug("El proceso con PID: " + strconv.Itoa(proceso.PID) + "paso a estado: SUSPREADY")

	}
}
