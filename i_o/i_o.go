package main

import(
	"i_o/utils"
	"i_o/globals"
	"general"
	//"net/http"
	"log/slog"
	

)
	

func main() {
	
		globals.ClientConfig = utils.IniciarConfiguracion("ioConfig.json")
	
		//Confuración del logger
		general.ConfigurarLogger("entradaSalida.log",globals.ClientConfig.Log_level)
	
		slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config
	
		// enviar un mensaje al servidor con el valor de la config
		utils.EnviarMensaje(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel, globals.ClientConfig.Mensaje)
	
		// leer de la consola el mensaje
		//utils.LeerConsola()
	
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel)
	
	}
	
