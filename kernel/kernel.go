package main

import(
	"general"
	"kernel/globals"
	"kernel/utils"
	"log/slog"
	"net/http"
	"time"

)
	
func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ServerConfig = utils.IniciarConfiguracion("kernelConfig.json")

	// Configuramos el logger
	general.ConfigurarLogger("kernel.log", globals.ServerConfig.Log_level)
	// Inicializamos el logger
	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", utils.RecibirPaquetes)
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)

	slog.AnyValue(globals.ServerConfig) //loggeamos el valor de la config
	
	// verificamos que se hayan pasado los argumentos necesarios
	if len(os.Args)	< 3 {
		slog.Error("NO se enviaron la cantidad de argumentos necesarios")
	}

	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ServerConfig.Port_kernel, mux)
	}()
	
	// enviar un mensaje al servidor con el valor de la config
	general.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, globals.ServerConfig.Mensaje)


	go func () {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		for {
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory)
		time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación
		}
	}()
	select {} // Bloqueamos el programa para que no termine
	
}