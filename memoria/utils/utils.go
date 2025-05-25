package utils

import (
	"encoding/json"
	"net/http"
	"memoria/globals"
	"log/slog"
	"fmt"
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
type PedidoInstruccion struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}

func RecibirPaquetes(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var paquete Paquete
	err := decoder.Decode(&paquete)
	if err != nil {
		slog.Info("Error al decodificar mensaje", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un paquete de un cliente")
	slog.Info("Paquete", paquete)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Info("Error al decodificar mensaje", err.Error())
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
	err := http.ListenAndServe(":" + strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error("Error al Iniciar Servidor", err.Error())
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
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leídos del .json en la estructura definida para el manejo de configs.

	return config
}

var instrucciones = map[int][]string{
	1: {"NOOP", "WRITE 0 data", "EXIT"},
	2: {"READ 0 20", "EXIT"},
} //va en otro archivo

func RecibirInstruccion(w http.ResponseWriter, r *http.Request) {
	var pedido PedidoInstruccion
	err := json.NewDecoder(r.Body).Decode(&pedido)

	if err != nil {
		slog.Info("Error al decodificar pedido de instrucción", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("error al decodificar pedido"))
		return
	}
	instr := "NOOP" // sino encuentra nada, devuelvepor defecto

	if lista, ok := instrucciones[pedido.PID]; ok && pedido.PC < len(lista) {
		instr = lista[pedido.PC]
	} //si existe proceso y el PC esta dentro de los limites 

	slog.Info("PID:", "pid", pedido.PID, "PC", pedido.PC, "Instrucción", instr)

	json.NewEncoder(w).Encode(map[string]string{
		"instruccion": instr,
	}) //devuelve una respuesta json
}


