package main

import (
	"general"
	"i_o/globals"
	"i_o/utils"
	"os"

	"log/slog"
	"net/http"
)

func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ClientConfig = utils.IniciarConfiguracion("ioConfig.json")

	//Confuración del logger
	general.ConfigurarLogger("entradaSalida.log", globals.ClientConfig.Log_level)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config

	// Verificamos si se introdujo bien el parámetro
	if len(os.Args) < 2 {
		slog.Error("Falta el parámetro para iniciar la Entrada/Salida, se debe escribir el NOMBRE.")
		os.Exit(1) // fin de la ejecución
	}

	globals.NombreIO = os.Args[1] //argumeto pasado por parametro: Nombre de la io

	// Maneja señales de desconexión (SIGINT, SIGTERM)
	utils.ManejoDeDesconeccion(globals.NombreIO)
	// Enviamos la configuración de IO al KERNEL, handshake
	utils.EnviarConfiguracionIO(globals.NombreIO)

	// Crear enrutador HTTP para manejar múltiples endpoints.
	mux := http.NewServeMux()

	// Este handler se encargará de procesar solicitudes relacionadas con el envío y recepción de paquetes.
	mux.HandleFunc("/IORequest", utils.SimularIO)

	//Servidor HTTP para recibir instrucciones
	go utils.IniciarServer(globals.ClientConfig.Port_io, mux)
	select {} // Bloqueamos el programa para que no termine
}
