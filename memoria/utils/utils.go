package utils

import (
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	"memoria/globals"
	"net/http"
	//"io"
	"os"
	"strconv"
	//"byte"
)

func Instruccion(w http.ResponseWriter, r *http.Request) {
    var pedido globals.PedidoDeInstruccion

    // Decodificamos el JSON que envia la CPU
    err := json.NewDecoder(r.Body).Decode(&pedido)
    if err != nil {
        http.Error(w, "JSON invalido", http.StatusBadRequest)
        return
    }

	// Buscamos las instrucciones del proceso en nuestra "memoria"
	instruccion,err := ObtenerInstruccion(pedido.PID, pedido.PC)
    if err != nil  {
        http.Error(w, "PID o PC invalido", http.StatusNotFound)
        return
    }
	
    // Codificar y enviar respuesta
    respJson, err := json.Marshal(instruccion)
    if err != nil {
        http.Error(w, "Error al generar respuesta", http.StatusInternalServerError)
        return
    }

    // Devolvemos la instruccion como JSON
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    w.Write(respJson) // Enviamos la instrucción

    // Log obligatorio 
    slog.Info(fmt.Sprintf("Obtener instruccion: ## PID:%d PC: %d -> Instruccion:%s", pedido.PID, pedido.PC, instruccion))

}

func RecibirPaquetes(respuesta http.ResponseWriter, solicitud *http.Request) {
	decoder := json.NewDecoder(solicitud.Body)
	var paquete general.Paquete
	err := decoder.Decode(&paquete)
	if err != nil {
		slog.Info("Error al decodificar mensaje" + err.Error())
		respuesta.WriteHeader(http.StatusBadRequest)
		respuesta.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un paquete de un cliente","Paquete", paquete)

	respuesta.WriteHeader(http.StatusOK)
	respuesta.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje general.Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Info("Error al decodificar mensaje" + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un mensaje de un cliente","Mensaje:", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":" + strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error("Error al Iniciar Servidor"+ err.Error())
		return
	}
}

func IniciarConfiguracion(filePath string) *globals.MemoriaConfig {
	var config *globals.MemoriaConfig
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leidos del .json en la estructura definida para el manejo de configs.

	return config
}
