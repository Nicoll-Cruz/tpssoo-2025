package main

import(
	"general"
	"kernel/globals"
	"kernel/utils"
	"log/slog"
	"net/http"

)
	
func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ServerConfig = utils.IniciarConfiguracion("kernelConfig.json")

	// Configuramos el logger
	general.ConfigurarLogger("memoria.log", globals.ServerConfig.Log_level)
	// Inicializamos el logger
	mux := http.NewServeMux()

	mux.HandleFunc("/paquetes", utils.RecibirPaquetes)
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)

	slog.AnyValue(globals.ServerConfig) //loggeamos el valor de la config

	// enviar un mensaje al servidor con el valor de la config
	utils.EnviarMensaje(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory, globals.ServerConfig.Mensaje)

	// leer de la consola el mensaje
	//utils.LeerConsola()

	// generamos un paquete y lo enviamos al servidor
	general.GenerarYEnviarPaquete(globals.ServerConfig.Ip_memory, globals.ServerConfig.Port_memory)

	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ServerConfig.Port_memory, mux)
	}()
	select {} 
}