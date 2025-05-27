package main

import (
	"cpu/globals"
	"cpu/utils"
	"general"
	"log/slog"
	"net/http"
	//"strings"
	//"time"
)

func main() {

	globals.ClientConfig = utils.IniciarConfiguracion("cpuConfig.json")

	//Confuración del logger
	general.ConfigurarLogger("cpu.log", globals.ClientConfig.Log_level)

	slog.AnyValue(globals.ClientConfig) //loggeamos el valor de la config

	// Log de control para verificar que el mensaje existe
	slog.Info("Mensaje a enviar:", "msg", globals.ClientConfig.Mensaje)

	// Crear enrutador HTTP para manejar múltiples endpoints.
	mux := http.NewServeMux()

	// Este handler se encarga de procesar solicitudes relacionadas con el envío y recepción de paquetes.
	//mux.HandleFunc("/recibirPIDyPC", func(w http.ResponseWriter, r *http.Request) {
	// decodificar el PCB y arrancar el ciclo
	//})

	// Este handler se encargará de procesar mensajes simples enviados por el cliente.
	mux.HandleFunc("/mensaje", utils.RecibirMensaje)

	//Servidor HTTP para recibir instrucciones
	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ClientConfig.Port_cpu, mux)
	}()

	go func() {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory)
		//time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación

	}()
	go func() {
		// leer de la consola el mensaje
		//utils.LeerConsola()
		// generamos un paquete y lo enviamos al servidor
		general.GenerarYEnviarPaquete(globals.ClientConfig.Ip_kernel, globals.ClientConfig.Port_kernel)
		//time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación
	}()

	go utils.CicloInstruccion(globals.Proceso{PID: 1, PC: 0})

	select {} // Bloqueamos el programa para que no termine
}
