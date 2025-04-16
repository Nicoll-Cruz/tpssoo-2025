package main

import (
	//"net/http"
	"cpu/globals"
	"cpu/utils"
	"general"
	"log/slog"
	//"time"
)
	

func main() {
	
	globals.ClientConfig = utils.IniciarConfiguracion("cpuConfig.json")

	//Confuración del logger
	general.ConfigurarLogger("cpu.log",globals.ClientConfig.Log_level)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config

	// enviar un mensaje al servidor MEMORIA con el valor de la config
	general.EnviarMensaje(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory, globals.ClientConfig.Mensaje)


	// enviar un mensaje al servidor KERNEL con el valor de la config
	general.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, globals.ClientConfig.Mensaje)
	
	// generamos un paquete y lo enviamos al servidor
	//general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory)

	go func () {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory)
		//time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación

	}()
	go func () {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel)
		//time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación
	}()
	select {} // Bloqueamos el programa para que no termine
}
