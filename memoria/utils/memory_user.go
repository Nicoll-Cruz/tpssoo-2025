package utils

import (
	"encoding/json"
	"net/http"
	"memoria/globals"
	"log/slog"
	"fmt"
	"io"
	"os"
	"strconv"
)
//------------Conexion con Kernel ---------

//funcion donde kernel envia json y verifica si hay espacio libre o no 
func VerificarMemoria(peticion http.ResponseWriter, solicitud *http.Request) {
    var proceso globals.EspacioMemoriaProceso

    // Decodificar el JSON recibido
    err := json.NewDecoder(solicitud.Body).Decode(&proceso)
    if err != nil {
        slog.Error("Error al decodificar solicitud de memoria:", err)
        http.Error(peticion, "Error al procesar solicitud", http.StatusBadRequest)
        return
    }

    
	//falta crear las estructuras del proceso que llegó de kernel.
    if(espacioDisponible(proceso.TAMANIO)) {

        err := crearEstructuraProceso(proceso)
        if err != nil {
            slog.Error("Error al crear estructura del proceso PID:", proceso.PID, err)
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
        slog.Info("Creacion de Proceso: ## PID: ", proceso.PID,"- Proceso Creado - Tamanio:", proceso.TAMANIO)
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

func espacioDisponible(tamanio int) (bool){
    //TODO: calcular el tamaño del proceso para alojarse en memoria
    return true
}
/*
func espacioDisponible(tamanio int) bool {
    espacioLibre := ObtenerEspacioLibreMock() // Simulación de espacio libre disponible
    return espacioLibre >= tamanio
}
*/
