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
	Mensaje string `json:"mensaje"`
}

type Paquete struct {
	Valores []string `json:"valores"`
}

func ConfigurarLogger(ruta_log string, log_level string) error {

	//Crear el archivo modulo.log en modo escritura, si ocurre algún error finalizamos con panic.
	logFile, err := os.OpenFile(ruta_log, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0666)

	if err != nil {
		//panic(err)
		return fmt.Errorf("error al abrir archivo de log: %w", err)

	}

	// Usa io.MultiWriter para escribir a múltiples destinos: consola y archivo.
	mW := io.MultiWriter(os.Stdout, logFile)
	// Convertir el Log_Level del config al tipo slog.Level.
	level, err := convertirLogLevelDeConfig(log_level)

	if err != nil {
        slog.Warn("Nivel de log inválido, se usará INFO por defecto")
        level = slog.LevelInfo
    }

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
	return nil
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

//------------cliente-------------

func LeerConsola() Paquete {
	// Leer de la consola
	reader := bufio.NewReader(os.Stdin)
	paquete := Paquete{}
	log.Println("Ingrese los mensajes (ENTER vacío para finalizar):")
	

	for {
		text, err := reader.ReadString('\n')
		if err != nil {
            slog.Error("Error al leer desde consola:", slog.String("error", err.Error()))
            break
        }
		text = text[:len(text)-1] // Eliminamos el salto de línea

		if text == "" { // Si no se ingresa texto, salimos
			break 
		}

		paquete.Valores = append(paquete.Valores, text) // Añadimos al Paquete
	}

	return paquete
}


func EnviarMensaje(ip string, puerto int, mensajeTxt string) error {
	mensaje := Mensaje{Mensaje: mensajeTxt}
	body, err := json.Marshal(mensaje)
	if err != nil {
		return fmt.Errorf("error codificando mensaje: %w", err)
	}

	url := fmt.Sprintf("http://%s:%d/mensaje", ip, puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("error enviando mensaje a %s:%d - %w", ip, puerto, err)
	} 
	defer resp.Body.Close()

	slog.Info("Mensaje enviado con éxito:", slog.String("estado", resp.Status))
    return nil
}

func GenerarYEnviarPaquete(ip string, puerto int){
	paquete := LeerConsola()
	// Leemos y cargamos el paquete
	slog.Info("Paquete generado:", slog.Any("contenido", paquete.Valores))
	
	// Enviamos el paquete
	err := EnviarPaquete(ip, puerto, paquete)
    if err != nil {
        slog.Error("No se pudo enviar el paquete", slog.String("error", err.Error()))
        return // Evita que el programa siga sin haber enviado correctamente el paquete
    }

    slog.Info("Paquete enviado exitosamente al ", slog.String("ip", ip), slog.Int("puerto", puerto))
}

func EnviarPaquete(ip string, puerto int, paquete Paquete) error {
	body, err := json.Marshal(paquete)
	if err != nil {
		return fmt.Errorf("Error codificando paquete: %w", err) // Retorna el error y no sigue ejecutando
	}

	url := fmt.Sprintf("http://%s:%d/paquetes", ip, puerto)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("Error enviando paquete a %s:%d - %w", ip, puerto, err) // Captura error de conexión
	}
	defer resp.Body.Close()

	slog.Info("Paquete enviado con éxito:", slog.Any("estado", resp.Status))
    return nil
}