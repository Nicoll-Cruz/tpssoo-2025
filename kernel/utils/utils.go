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
	"bytes"
)

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type Paquete struct {
	Valores []string `json:"valores"`
}


type IO struct {
	Nombre string `json:"nombre"`
	IP     string `json:"ip"`
	Puerto int    `json:"puerto"`
}

var ioRegistrado = make(map[string]IO) // Almacena los módulos IO conectados

func RegistrarIO(w http.ResponseWriter, r *http.Request) {
	var nuevoIO IO
	if err := json.NewDecoder(r.Body).Decode(&nuevoIO); err != nil {
		slog.Error("Error en handshake IO", slog.String("error", err.Error()))
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}

	ioRegistrado[nuevoIO.Nombre] = nuevoIO // Guardamos el módulo IO en la tabla del Kernel
	slog.Info("IO registrado correctamente", slog.String("Nombre", nuevoIO.Nombre), slog.String("IP", nuevoIO.IP), slog.Int("Puerto", nuevoIO.Puerto))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Handshake exitoso"))
}
//---------------Manejar la ejecución de IO
func SyscallIO(pid int, nombreIO string, tiempoIO int) {
    ioDestino, existe := ioRegistrado[nombreIO]
    
    if !existe {
        slog.Error("La IO solicitada no existe", slog.String("NombreIO", nombreIO))
        MoverProcesoAEstado(pid, "EXIT") // Si la IO no existe, el proceso se va a EXIT
        return
    }

    if ioOcupada(nombreIO) {
        slog.Info("IO ocupada, proceso bloqueado", slog.Int("PID", pid), slog.String("IO", nombreIO))
        AgregarAColaDeBloqueados(pid, nombreIO) // Se bloquea el proceso y se encola en la IO
    } else {
        slog.Info("IO libre, enviando solicitud a módulo IO", slog.Int("PID", pid), slog.Int("TiempoIO", tiempoIO))
        EnviarPaqueteIO(pid, tiempoIO, nombreIO) // Se envía el paquete al módulo IO
    }
}
//-----------Código para manejar procesos bloqueados
var colaBloqueados = make(map[string][]int) // Lista de procesos bloqueados por IO

func ioOcupada(nombreIO string) bool {
	return len(colaBloqueados[nombreIO]) > 0 // Si hay procesos bloqueados, la IO está ocupada
}

func AgregarAColaDeBloqueados(pid int, nombreIO string) {
	colaBloqueados[nombreIO] = append(colaBloqueados[nombreIO], pid)
}

func VerificarColaDeIO(nombreIO string) {
	if len(colaBloqueados[nombreIO]) > 0 {
		proceso := colaBloqueados[nombreIO][0]
		colaBloqueados[nombreIO] = colaBloqueados[nombreIO][1:]
		EnviarPaqueteIO(proceso, 500, nombreIO) // Envía la solicitud al módulo IO
	}
}
//-----------Recibir respuesta de io

func RecibirRespuestaIO(w http.ResponseWriter, r *http.Request) {
	var respuesta struct {
		PID    int    `json:"pid"`
		Estado string `json:"estado"`
	}

	if err := json.NewDecoder(r.Body).Decode(&respuesta); err != nil {
		slog.Error("Error al decodificar respuesta de IO", slog.String("error", err.Error()))
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}

	slog.Info("IO completó operación", slog.Int("PID", respuesta.PID), slog.String("Estado", respuesta.Estado))

	if respuesta.Estado == "finalizado" {
		MoverProcesoAEstado(respuesta.PID, "READY") // El proceso ahora está listo para continuar
		VerificarColaDeIO(respuesta.PID) // Si hay procesos esperando, se los asigna
	} else if respuesta.Estado == "desconectado" {
		MoverProcesoAEstado(respuesta.PID, "EXIT") // Si la IO se desconectó, el proceso finaliza
	}
}



//------------------------------------------------------------------------------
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
