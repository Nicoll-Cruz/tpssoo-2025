package main

import (
	"general"
	"i_o/globals"
	"i_o/utils"
	"os"

	"net/http"
	"log/slog"
	"time"
)
	

func main() {
	// Inicializamos el archivo de configuración .json para el seteo de variables globales.
	globals.ClientConfig = utils.IniciarConfiguracion("ioConfig.json")
	
	//Confuración del logger
	//general.ConfigurarLogger("entradaSalida.log",globals.ClientConfig.Log_level)
	if err := general.ConfigurarLogger("entradaSalida.log", globals.ClientConfig.Log_level); err != nil {
		slog.Error("No se pudo configurar el logger:", slog.String("error", err.Error()))
	}
	
	// Crear enrutador HTTP para manejar múltiples endpoints.
	mux := http.NewServeMux()

	// Este handler se encargará de procesar solicitudes relacionadas con el envío y recepción de paquetes.
	mux.HandleFunc("/paquetes", utils.RecibirPaquetesIO)
	
	// Este handler se encargará de procesar mensajes simples enviados por el cliente.
	mux.HandleFunc("/mensaje", utils.RecibirMensajeIO)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config

	//Servidor HTTP para recibir instrucciones
	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ClientConfig.Port_io, mux)
	}()

	// Verificamos si se introdujo bien el parámetro
	if len(os.Args) < 2 {
		slog.Error("Falta el parámetro para iniciar la Entrada/Salida, se debe escribir el NOMBRE.")
	}

	var nombreIO = os.Args[1] //argumeto pasado por parametro: Nombre de la io

	// enviar un mensaje al servidor con el valor de la config
	// en el handshake inicial le enviará su nombre, ip y puerto para que él lo pueda identificar y quedará esperando las peticiones del mismo.
	if err := general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, nombreIO); err != nil {
		slog.Error("No se pudo enviar el mensaje al Kernel:", slog.String("error", err.Error()))
	}
	
	//Ejecutar instrucciones periódicamente
	go func() {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		for {
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel)
		time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación
		}

	}()
	select {} // Bloqueamos el programa para que no termine
	
}
	
