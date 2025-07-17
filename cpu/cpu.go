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
	utils.InicializarTLB(globals.ClientConfig.Tlb_entries)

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
	//kernel te enviael pid y pc para iniciar el fetch
	mux.HandleFunc("/CPURequest", utils.IniciarProceso)

	//Servidor HTTP para recibir instrucciones
	go func() {
		//Iniciamos el servidor
		utils.IniciarServer(globals.ClientConfig.Port_cpu, mux)
	}()

	go func() {
		err := utils.SolicitarConfiguracionMemoria()
		if err != nil {
			slog.Error(" No se pudo realizar handshake con Memoria: %v", err)
		} else {
			slog.Info("Handshake realiado correctamente")
		}
	}()
	go func() {
		//
		err := utils.EnviarConfiguracionCPU()
		if err != nil {
			slog.Error(" No se pudo realizar handshake con Kernel: %v", err)
		} else {
			slog.Info("Handshake realiado correctamente")
		}
		//time.Sleep(2 * time.Second) // Pausa de 2 segundos entre envíos para evitar saturación
	}()

	/* go utils.CicloInstruccion(&globals.Proceso{ //Crea el proceso y se pasa la referencia del puntero
		PID:       1,
		PC:        0,
		Registros: make(map[string]int), //CRea el mapa vacio donde se van a guardar los valores de SET,COPY, etc
	})
	*/
	select {} // Bloqueamos el programa para que no termine
}
