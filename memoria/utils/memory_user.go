package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"memoria/globals"
	"net/http"
	//"fmt"
	//"io"
	//"os"
	//"strconv"
)

// Estructura general de la memoria del usuario
type MemoriaUsuario struct {
	Procesos     map[int]*globals.Proceso
	MarcosLibres []bool
}

// Instancia única de MemoriaUsuario exportada
var MemoryUser = MemoriaUsuario{
	Procesos:     make(map[int]*globals.Proceso),
	MarcosLibres: make([]bool, globals.ServerConfig.Memory_size / globals.ServerConfig.Page_size),
}

// Definir un espacio de memoria de 1024 bytes
    var memoriaUsuario = make([]byte, globals.ServerConfig.Memory_size)

//crear lista de procesos
	var procesos = make(map[int]*globals.Proceso)

//------------Conexion con Kernel ---------

//funcion donde kernel envia json y verifica si hay espacio libre o no 
func VerificarMemoria(peticion http.ResponseWriter, solicitud *http.Request) {
    var proceso globals.EspacioMemoriaProceso

    // Decodificar el JSON recibido
    err := json.NewDecoder(solicitud.Body).Decode(&proceso)
    if err != nil {
        slog.Error("Error al decodificar solicitud de memoria:" ,"error",err.Error())
        http.Error(peticion, "Error al procesar solicitud", http.StatusBadRequest)
        return
    }

    
	//falta crear las estructuras del proceso que llegó de kernel.
    if(EspacioDisponible(proceso.TAMANIO)) {

        err := crearEstructuraProceso(proceso)
        if err != nil {
            slog.Error("Error al crear estructura del proceso", "error",err.Error())
            http.Error(peticion, "Error interno al asignar memoria", http.StatusInternalServerError)
            return
        }

        // Simulación de respuesta de memoria disponible
        respuesta := globals.Respuesta{
            Status: "OK", // Simulación de memoria siempre disponible
        }
        // Codificar y enviar respuesta
        respJson, err := json.Marshal(respuesta)
        if err != nil {
            slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
            http.Error(peticion, "Error al generar respuesta", http.StatusInternalServerError)
            return
        }

        peticion.Header().Set("Content-Type", "application/json")
        peticion.WriteHeader(http.StatusOK)
        peticion.Write(respJson)

        // Log obligatorio 
        slog.Info(fmt.Sprintf("Creacion de Proceso: ## PID: %d - Proceso Creado - Tamanio: %d", proceso.PID, proceso.TAMANIO))
    } else{
        respuesta := globals.Respuesta{
            Status: "ERROR", // Simulación de memoria siempre disponible
        }
        // Codificar y enviar respuesta
        respJson, err := json.Marshal(respuesta)
        if err != nil {
            slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
            http.Error(peticion, "Error al generar respuesta", http.StatusInternalServerError)
            return
        }

        peticion.Header().Set("Content-Type", "application/json")
        peticion.WriteHeader(http.StatusOK)
        peticion.Write(respJson)

        slog.Debug("No se pudo Asignar Memoria al proceso PID:", "pid", proceso.PID)
    }
}

func EspacioDisponible(tamanio int) (bool){
    //TODO: calcular el tamaño del proceso para alojarse en memoria
    return true
}
/*
func espacioDisponible(tamanio int) bool {
    espacioLibre := ObtenerEspacioLibreMock() // Simulación de espacio libre disponible
    return espacioLibre >= tamanio
}
*/
