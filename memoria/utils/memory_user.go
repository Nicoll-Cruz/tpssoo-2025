package utils

import (
	"encoding/json"
	"net/http"
	"memoria/globals"
	"log/slog"
	//"fmt"
	//"io"
	//"os"
	//"strconv"
	//"byte"
)

//funcion donde kernel envia json y verifica si hay espacio libre o no 
func VerificarMemoria(w http.ResponseWriter, r *http.Request) {
    var proceso globals.EspacioMemoriaProceso

    // Decodificar el JSON recibido
    err := json.NewDecoder(r.Body).Decode(&proceso)
    if err != nil {
        slog.Error("Error al decodificar solicitud de memoria para PID:", "pid", proceso.PID)
        http.Error(w, "Error al procesar solicitud", http.StatusBadRequest)
        return
    }

    // Simulación de respuesta de memoria disponible
    respuesta := globals.Respuesta{
        Status: "OK", // Simulación de memoria siempre disponible
    }
	//falta crear las estructuras del proceso que llegó de kernel.

	
    // Codificar y enviar respuesta
    respJson, err := json.Marshal(respuesta)
    if err != nil {
        slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
        http.Error(w, "Error al generar respuesta", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write(respJson)

    slog.Debug("Memoria verificada para PID:", "pid", proceso.PID)
}
