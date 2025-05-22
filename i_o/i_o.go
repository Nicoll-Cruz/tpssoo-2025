package main

import(
	"i_o/utils"
	"i_o/globals"
	"general"
	//"net/http"
	"log/slog"
	"time"

)
	

func main() {
	
	globals.ClientConfig = utils.IniciarConfiguracion("ioConfig.json")
	
	//Confuración del logger
	general.ConfigurarLogger("entradaSalida.log",globals.ClientConfig.Log_level)
	
	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config
	
	// enviar un mensaje al servidor con el valor de la config
	general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, []byte(globals.ClientConfig.Mensaje), "/mensaje")
	
	// leer de la consola el mensaje
	//utils.LeerConsola()
	
	// generamos un paquete y lo enviamos al servidor
	//general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel)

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
	
