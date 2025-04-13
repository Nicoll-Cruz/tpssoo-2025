package main

import(
	"general"
	"kernel/globals"
	"kernel/utils"
	//"log/slog"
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
	

	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ServerConfig.Port_memory, mux)
	}()
	select {} 
}