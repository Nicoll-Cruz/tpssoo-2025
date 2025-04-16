package utils

import (
	//"bufio"
	//"bytes"
	"i_o/globals"
	"encoding/json"
	"fmt"
	//"log/slog"
	//"net/http"
	"os"
	//"general"
    //"io"
)

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type Paquete struct {
	Valores []string `json:"valores"`
}

// Función que recibe cómo parámetro la ubicación del .json con las configuraciones
func IniciarConfiguracion(filePath string) *globals.ConfigIO{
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
/* 
func LeerConsola() Paquete {
	reader := bufio.NewReader(os.Stdin)
	paquete := Paquete{}

	for {
		text, _ := reader.ReadString('\n')
		//text = text[:len(text)-1] // Eliminamos el salto de línea

		if text == "\n" { // Si no se ingresa texto, salimos
			break
		}

		paquete.Valores = append(paquete.Valores, text) // Añadimos al Paquete
	}

	return paquete
} */
/* 
func GenerarYEnviarPaquete() {
	paquete := Paquete{}
	// Leemos y cargamos el paquete

	slog.Info("paqute a enviar: %+v", paquete)
	// Enviamos el paqute
} */

/* func EnviarMensaje(ip string, puerto int, mensajeTxt string) {
	mensaje := Mensaje{Mensaje: mensajeTxt}
	body, err := json.Marshal(mensaje)
	if err != nil {
		slog.Info("error codificando mensaje: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/mensaje", ip, puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		slog.Info("error enviando mensaje a ip:%s puerto:%d", ip, puerto)
	}

	slog.Info("respuesta del servidor: %s", resp.Status)
}

func EnviarPaquete(ip string, puerto int, paquete Paquete) {
	body, err := json.Marshal(paquete)
	if err != nil {
		slog.Info("error codificando mensajes: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/paquetes", ip, puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		slog.Info("error enviando mensajes a ip:%s puerto:%d", ip, puerto)
	}

	slog.Info("respuesta del servidor: %s", resp.Status)
}
 */
