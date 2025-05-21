package general

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"

	//"globals"
	"encoding/json"
)

type Mensaje struct {
	Mensaje []byte `json:"mensaje"` //contiene un slice de bytes
}

type Paquete struct {
	Valores []string `json:"valores"`
}

func ConfigurarLogger(ruta_log string, log_level string) {

	//Crear el archivo modulo.log en modo escritura, si ocurre algún error finalizamos con panic.
	logFile, err := os.OpenFile(ruta_log, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)

	if err != nil {
		panic(err)
	}

	// Usa io.MultiWriter para escribir a múltiples destinos: consola y archivo.
	//mW := io.MultiWriter(os.Stdout, logFile)
	mW := io.MultiWriter(os.Stdout, logFile)
	// Convertir el Log_Level del config al tipo slog.Level.
	level, err := convertirLogLevelDeConfig(log_level)

	// Crear un nuevo manejador de registros (handler) para colocar.
	handler := slog.NewTextHandler(mW, &slog.HandlerOptions{
		Level: level, // Toma el valor del level_log que se define arriba con convertirLogLevelDeConfig.
	})

	// Configura slog para que use el manejador que creamos anteriormente.
	slog.SetDefault(slog.New(handler))

	// Escribimos en el log el warning que obtenemos por no setear el log_level
	if err != nil {
		slog.Warn(err.Error())
	}

	slog.Debug("Se ha configurado correctamente el logger y el archivo de configuración")
}

// El objetivo de esta función es seterar dinámicamente el nivel de log que deseamos tener en el sistema.
func convertirLogLevelDeConfig(levelStr string) (slog.Level, error) {
	switch levelStr {
	case "DEBUG":
		return slog.LevelDebug, nil
	case "INFO":
		return slog.LevelInfo, nil
	case "WARN":
		return slog.LevelWarn, nil
	case "ERROR":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("no hay un Log_level seteado, se coloca INFO por default")
	}
}

// ------server---
func RecibirPaquetes(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var paquete Paquete
	err := decoder.Decode(&paquete)
	if err != nil {
		slog.Info("error al decodificar mensaje:", "Error: ", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Info("me llego un paquete de un cliente\n")
	//slog.Info("%+v\n", paquete)
	slog.Info(" ", "", paquete)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Info("error al decodificar mensaje:", "Error: ", err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un mensaje de un cliente")
	slog.Info(" ", " ", mensaje) //REVISARRRR

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

//------------cliente-------------

func LeerConsola() Paquete {
	// Leer de la consola
	reader := bufio.NewReader(os.Stdin)
	log.Println("Ingrese los mensajes:")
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
}

func GenerarYEnviarPaquete(ip string, puerto int) {
	paquete := LeerConsola()
	// Leemos y cargamos el paquete
	slog.Info("Paquete a enviar:" ,"paquete", paquete)
	// Enviamos el paquete
	EnviarPaquete(ip, puerto, paquete)
}

func EnviarMensaje(ip string, puerto int, mensajeTxt []byte, endpoint string)([]byte, error)  { //endpoint: define la ruta o el punto final específico en el servidor al que se enviará el mensaje.
	mensaje := Mensaje{Mensaje: mensajeTxt}
	body, err := json.Marshal(mensaje)
	if err != nil {
		slog.Info("error codificando mensaje: ", "Error", err.Error())
		return nil, err
	}

	url := fmt.Sprintf("http://%s:%d/%s", ip, puerto, endpoint)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensaje a ip:%s puerto:%d", ip, puerto)
		return nil, err
	}
	defer resp.Body.Close()

	log.Printf("Estado de la respuesta del servidor del MENSAJE: %s", resp.Status)//Para saber si la solicitud fue exitosa o fallida a nivel HTTP
	
	respBody, err := io.ReadAll(resp.Body) //Lee todo el contenido del cuerpo de la respuesta HTTP (resp.Body) utilizando la función io.ReadAll() del paquete io.
	if err != nil {
		log.Printf("error leyendo la respuesta del servidor: %v", err)
		return nil, err
	}
	
	log.Printf("Cuerpo de la respuesta del servidor del MENSAJE: %s", string(respBody))//Para ver el contenido que devolvió el servidor
	return respBody, nil
}

func EnviarPaquete(ip string, puerto int, paquete Paquete) {
	body, err := json.Marshal(paquete)
	if err != nil {
		log.Printf("error codificando mensajes: %s", err.Error())
	}

	url := fmt.Sprintf("http://%s:%d/paquetes", ip, puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		log.Printf("error enviando mensajes a ip:%s puerto:%d", ip, puerto)
	}

	log.Printf("Respuesta del servidor del PAQUETE: %s", resp.Status)
}
