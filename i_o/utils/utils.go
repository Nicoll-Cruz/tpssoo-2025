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
	"general"
	"time"
)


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
func EnviarConfiguracionIO(nombreIO string){
	handshake := map[string]interface{}{
		"nombre": nombreIO,
		"ip":     globals.ClientConfig.Ip_io,
		"puerto": globals.ClientConfig.Port_io,
	}
	slog.Info(fmt.Sprintf("IO <%s> escuchando en puerto %d", nombreIO, globals.ClientConfig.Port_io))
	jsonData, err := json.Marshal(handshake)
	if err != nil {
		slog.Error("Error al serializar el handshake IO:", "error", err)
	} else {
		_, err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "loggearIO")
		if err != nil {
			slog.Error("No se pudo enviar handshake al Kernel", "error", err)
		} else {
			slog.Info("Handshake IO enviado correctamente al Kernel")
		}
	}
}

//para recibir solicitu de KERNEL
func SimularIO(w http.ResponseWriter, r *http.Request) {
	var paquete globals.PaqueteIO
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

	notificacion := map[string]string{
		"nombre": nombreIO,
		"motivo": "FIN_IO",
	}
	jsonData, _ := json.Marshal(notificacion)
	general.EnviarMensaje(ClientConfig.Ip_kernel, ClientConfig.Port_kernel, jsonData, "respuestaIO")
}

func IniciarsimulacionIO (tiempo int){
	time.Sleep(time.Duration(tiempo) * time.Millisecond) // Simulación de I/O

}

func NotificarFinIO(nombre string, pid int) {
	body := map[string]interface{}{
		"nombre": nombre,
		"motivo": "FIN_IO",
	}
	jsonData, _ := json.Marshal(body)
	err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "respuestaIO")
	if err != nil {
		slog.Error("Error al notificar FIN_IO al Kernel", "error", err)
	}
}

func ManejarSignal(nombre string) {
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigs
		body := map[string]interface{}{
			"nombre": nombre,
			"motivo": "DESCONECTADO",
		}
		jsonData, _ := json.Marshal(body)
		err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, jsonData, "respuestaIO")
		if err != nil {
			slog.Error("Error al enviar DESCONECTADO al Kernel", "error", err)
		} else {
			slog.Warn(fmt.Sprintf("IO <%s> desconectado correctamente", nombre))
		}
		os.Exit(0)
	}()
}

func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error(err.Error())
		return
	}
}