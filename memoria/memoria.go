package main

import (
	"general"
	"memoria/globals"
	"memoria/utils"
	"net/http"
)

func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ServerConfig = utils.IniciarConfiguracion("memoriaConfig.json")

	// Configuramos el logger
	general.ConfigurarLogger("memoria.log", globals.ServerConfig.Log_level)
	
	utils.InicializarMemoriaUsuario()
	utils.InicializarFrame()
	utils.InicializarSwap()


	//	Crea un multiplexor HTTP para gestionar rutas
	mux := http.NewServeMux()
	//mux.HandleFunc("/paquetes", utils.RecibirPaquetes)
	//mux.HandleFunc("/mensaje", utils.RecibirMensaje)
	mux.HandleFunc("/memoriaDisponible", utils.VerificarMemoria)//sirve para crear el procesoInicial y los demas por syscalls
	mux.HandleFunc("/obtenerInstruccion", utils.ObtenerInstruccion)
	mux.HandleFunc("/leer", utils.LeerEspacioUsuario)
	mux.HandleFunc("/instruccion", utils.EscribirEspacioUsuario)

	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ServerConfig.Port_memory, mux)
	}()
	select {}
}
