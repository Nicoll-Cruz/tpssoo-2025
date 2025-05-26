package utils

import (
	//"bufio"
	//"bytes"
	"encoding/json"
	"fmt"
	"i_o/globals"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	//"general"
	"time"
)

type MensajeIO struct {
	Mensaje string `json:"mensaje"`
}

type PaqueteIO struct {
	PID      int `json:"pid"`
    TiempoIO int    `json:"tiempo_io"`

}

// Función que recibe cómo parámetro la ubicación del .json con las configuraciones
func IniciarConfiguracion(filePath string) *globals.ConfigIO {


	var config *globals.ConfigIO
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leídos del .json en la estructura definida para el manejo de configs.

	return config
}

//Funciones propias de Servidor:

//para el handshake
func RecibirMensajeIO(w http.ResponseWriter, r *http.Request) {
	var mensaje MensajeIO

	decoder := json.NewDecoder(r.Body)
	
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Error("Error al decodificar mensaje:", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al procesar el mensaje"))
		return
	}

	slog.Info("Mensaje recibido:", slog.String("contenido", mensaje.Mensaje))

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

//para recibir paquetes de KERNEL
func RecibirPaquetesIO(w http.ResponseWriter, r *http.Request) {
	var paquete PaqueteIO
	decoder := json.NewDecoder(r.Body)

	err := decoder.Decode(&paquete)
	if err != nil {
		slog.Error("Error al decodificar paquete:", slog.String("error", err.Error()))
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al procesar el paquete"))
		return
	}

	// Validar que el PID no esté vacío y que el tiempo sea mayor a 0
    if paquete.PID <0 || paquete.TiempoIO <= 0 {
        slog.Error("Datos inválidos recibidos", slog.Int("PID", paquete.PID), slog.Int("TiempoIO", paquete.TiempoIO))
        http.Error(w, "PID o Tiempo de I/O inválidos", http.StatusBadRequest)
        return
    }

	slog.Info("## PID: <" + strconv.Itoa(paquete.PID) + "> - Inicio de IO - Tiempo: <" + strconv.Itoa(paquete.TiempoIO) +">")//slo.info recibe solo cadenas de caracteres. 
	
	IniciarsimulacionIO(paquete.TiempoIO)

	slog.Info("## PID <" + strconv.Itoa(paquete.PID) + "> - Fin de IO")
	
	// Construir la respuesta para el Kernel con el PID y estado "finalizado"
    respuesta := map[string]interface{}{
        "pid": paquete.PID,
        "estado": "finalizado",
    }
	
    w.Header().Set("Content-Type", "application/json") // Especificamos que la respuesta es JSON
    w.WriteHeader(http.StatusOK)                       // Código 200 → operación exitosa
    json.NewEncoder(w).Encode(respuesta)               // Enviar respuesta al Kernel
}

func IniciarsimulacionIO (tiempo int){
	time.Sleep(time.Duration(tiempo) * time.Millisecond) // Simulación de I/O

}

func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error(err.Error())
		return
	}
}