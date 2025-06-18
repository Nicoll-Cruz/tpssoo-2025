package main

import (
	"general"
	"memoria/globals"
	"net/http"
	"memoria/utils"
)
	
func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ServerConfig = utils.IniciarConfiguracion("memoriaConfig.json")

	// Configuramos el logger
	general.ConfigurarLogger("memoria.log", globals.ServerConfig.Log_level)
	
	utils.InicializarMemoriaUsuario()

	utils.CrearEsquemaMemoria()

	//	Crea un multiplexor HTTP para gestionar rutas
	mux := http.NewServeMux()
	mux.HandleFunc("/paquetes", utils.RecibirPaquetes)
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)
	mux.HandleFunc("/memoriaDisponible", utils.VerificarMemoria)
	mux.HandleFunc("/instruccion", utils.Instruccion)
	

	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ServerConfig.Port_memory, mux)
	}()
	select {} 
}
