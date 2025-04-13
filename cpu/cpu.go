package main

import (
	//"net/http"
	"cpu/globals"
	"cpu/utils"
	"general"
	"log/slog"
)
	

func main() {
	
	globals.ClientConfig = utils.IniciarConfiguracion("cpuConfig.json")

	//Confuración del logger
	general.ConfigurarLogger("cpu.log",globals.ClientConfig.Log_level)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config

	// enviar un mensaje al servidor con el valor de la config
	utils.EnviarMensaje(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory, globals.ClientConfig.Mensaje)

	// leer de la consola el mensaje
	//utils.LeerConsola()

	// generamos un paquete y lo enviamos al servidor
	general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory)

	go func() {

	}()
	select {} // Bloqueamos el programa para que no termine
}
