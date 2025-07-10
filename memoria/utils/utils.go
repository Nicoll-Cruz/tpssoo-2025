package utils

import (
	"encoding/json"
	"fmt"
	//"general"
	"log/slog"
	"memoria/globals"
	"net/http"
)

//funcion donde kernel envia json y verifica si hay espacio libre o no 
func VerificarMemoria(peticion http.ResponseWriter, solicitud *http.Request) {
    var proceso globals.EspacioMemoriaProceso

    // Decodificar el JSON recibido
    err := json.NewDecoder(solicitud.Body).Decode(&proceso)
    if err != nil {
        slog.Error("Error al decodificar solicitud de memoria:" ,"error",err.Error())
        http.Error(peticion, "Error al procesar solicitud", http.StatusBadRequest)
		return
    }

    //VERIFICA SI HAY CANTIDAD DE MARCOS LIBRES NECESARIOS PARA LA CANTIDAD DE PAGINAS QUE NECESITA EL PROCESO
    if(EspacioDisponible(proceso.TAMANIO)) {

        err := IniciarProceso(proceso)

        if err != nil {
            slog.Error("Error al crear estructura del proceso", "error",err.Error())
            http.Error(peticion, "Error interno al asignar memoria", http.StatusInternalServerError)
			
			respuesta := globals.Respuesta{
				Status: "ERROR", // Simulación de memoria siempre disponible
			}
			// Codificar y enviar respuesta
			respJson, err := json.Marshal(respuesta)
			if err != nil {
				slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
				http.Error(peticion, "Error al generar respuesta", http.StatusInternalServerError)
				return
			}
	
			peticion.Header().Set("Content-Type", "application/json")
			peticion.WriteHeader(http.StatusOK)
			peticion.Write(respJson)
        }

        // Simulación de respuesta de memoria disponible
        respuesta := globals.Respuesta{
            Status: "OK", // Simulación de memoria siempre disponible
        }
        // Codificar y enviar respuesta
        respJson, err := json.Marshal(respuesta)
        if err != nil {
            slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
            http.Error(peticion, "Error al generar respuesta", http.StatusInternalServerError)
            return
        }

        peticion.Header().Set("Content-Type", "application/json")
        peticion.WriteHeader(http.StatusOK)
        peticion.Write(respJson)

        // Log obligatorio 
        slog.Info(fmt.Sprintf("Creacion de Proceso: ## PID: %d - Proceso Creado - Tamanio: %d", proceso.PID, proceso.TAMANIO))
    } else{
        respuesta := globals.Respuesta{
            Status: "ERROR", // Simulación de memoria siempre disponible
        }
        // Codificar y enviar respuesta
        respJson, err := json.Marshal(respuesta)
        if err != nil {
            slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
            http.Error(peticion, "Error al generar respuesta", http.StatusInternalServerError)
            return
        }

        peticion.Header().Set("Content-Type", "application/json")
        peticion.WriteHeader(http.StatusOK)
        peticion.Write(respJson)

        slog.Debug("No se pudo Asignar Memoria al proceso PID:", "pid", proceso.PID)
    }
}

//Devuelve como respuesta un string
func ObtenerInstruccion(w http.ResponseWriter, r *http.Request) {
	var pedido globals.PedidoDeInstruccion

	// Decodificamos el JSON que envia la CPU
	err := json.NewDecoder(r.Body).Decode(&pedido)
	if err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	// Buscamos las instrucciones del proceso en nuestra "memoria"
	instruccion, err := BuscarInstruccion(pedido.PID, pedido.PC)
	if err != nil {
		http.Error(w, "PID o PC invalido", http.StatusNotFound)
		return
	}

	// Codificar y enviar respuesta
	respJson, err := json.Marshal(instruccion)
	if err != nil {
		http.Error(w, "Error al generar respuesta", http.StatusInternalServerError)
		return
	}

	// Devolvemos la instruccion como JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respJson) // Enviamos la instrucción

	// Log obligatorio
	slog.Info(fmt.Sprintf("Obtener instruccion: ## PID:%d PC: %d -> Instruccion:%s", pedido.PID, pedido.PC, instruccion))

}
//Devuelve un slyde de bytes
func LeerEspacioUsuario(w http.ResponseWriter, r *http.Request) {
	var lectura globals.LecturaMemoria

	if err := json.NewDecoder(r.Body).Decode(&lectura); 
	err != nil {
		http.Error(w, "Error de decodificación", http.StatusBadRequest)
		return
	}

	contenido, err := LeerMemoria(lectura.PID, lectura.DireccionFisica, lectura.Tamanio)
	if err != nil{
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(contenido)
}

func EscribirEspacioUsuario(w http.ResponseWriter, r *http.Request) {
	var req globals.EscrituraMemoria

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn(fmt.Sprintf("Error al decodificar solicitud de escritura: %v", err))
		http.Error(w, "Solicitud mal formada", http.StatusBadRequest)
		return
	}

	//Validar campos
	if req.PID < 0 || req.DireccionFisica < 0 || req.Datos == "" {
		http.Error(w, "Campos inválidos en la solicitud", http.StatusBadRequest)
		return
	}

	//Ejecutar la escritura en memoria principal
	if err := EscribirMemoria(req.PID, req.DireccionFisica, req.Datos); err != nil {
		slog.Error(fmt.Sprintf("Error al escribir en memoria: %v", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	//Respuesta: OK
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func ObtenerMarco(w http.ResponseWriter, r *http.Request) {
	var req globals.SolicitudMarco

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Error en request", http.StatusBadRequest)
		return
	}

	proceso, ok := globals.Procesos[req.PID]
	if !ok {
		json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: fmt.Sprintf("PID %d no existe", req.PID)})
		return
	}

	actual := proceso.TablaPaginas
	for i, indice := range req.Entradas {
		if indice < 0 || indice >= len(actual) {
			json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: fmt.Sprintf("Índice %d fuera de rango en nivel %d", indice, i+1)})
			return
		}

		entrada := actual[indice]
		proceso.Metricas.AccesosATablaPaginas++ // cuenta por cada nivel

		if entrada == nil {
			json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: fmt.Sprintf("Entrada no inicializada en nivel %d", i+1)})
			return
		}

		if i == len(req.Entradas)-1 {
			// Último nivel
			if !entrada.Presente {
				if len(proceso.MarcosAsignados) == 0 {
					json.NewEncoder(w).Encode(globals.RespuestaMarco{
						Error: "Sin marcos disponibles para asignar",
					})
					return
				}

				marco := proceso.MarcosAsignados[0]
				proceso.MarcosAsignados = proceso.MarcosAsignados[1:]

				entrada.Marco = marco
				entrada.Presente = true
				entrada.Modificado = false

				slog.Info(fmt.Sprintf("PID: %d - OBTENER MARCO - Página asignada - Marco: %d", req.PID, marco))

				//codificamos y enviamos
				respuesta := globals.RespuestaMarco{
					Marco:    entrada.Marco,
					Presente: true,
				}
				
				respJson, err := json.Marshal(respuesta)
				if err != nil {
					slog.Error(fmt.Sprintf("Error al serializar respuesta de marco presente: %v", err))
					http.Error(w, "Error interno al codificar respuesta", http.StatusInternalServerError)
					return
				}
				
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				w.Write(respJson)
				return
			}

			// Ya estaba presente
			slog.Info(fmt.Sprintf("PID: %d - OBTENER MARCO - Página ya presente - Marco: %d", req.PID, entrada.Marco))

			respuesta := globals.RespuestaMarco{
				Marco:    entrada.Marco,
				Presente: true,
			}
			
			respJson, err := json.Marshal(respuesta)
			if err != nil {
				slog.Error(fmt.Sprintf("Error al serializar respuesta de marco presente: %v", err))
				http.Error(w, "Error interno al codificar respuesta", http.StatusInternalServerError)
				return
			}
			
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write(respJson)
			return
		}

		if entrada.Subtabla == nil {
			json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: fmt.Sprintf("Subtabla vacía en nivel %d", i+1)})
			return
		}

		actual = entrada.Subtabla
	}
}
//finaliza el proceso
func FinalizarProceso(w http.ResponseWriter, r *http.Request){

}

func SuspenderProceso(w http.ResponseWriter, r *http.Request){

}

func DesuspenderProceso(w http.ResponseWriter, r *http.Request){

}

/* func RecibirPaquetes(respuesta http.ResponseWriter, solicitud *http.Request) {
	decoder := json.NewDecoder(solicitud.Body)
	var paquete general.Paquete

	err := decoder.Decode(&paquete)
	if err != nil {

		slog.Info("Error al decodificar mensaje" + err.Error())
		respuesta.WriteHeader(http.StatusBadRequest)
		respuesta.Write([]byte("error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un paquete de un cliente", "Paquete", paquete)

	respuesta.WriteHeader(http.StatusOK)
	respuesta.Write([]byte("ok"))
}

func RecibirMensaje(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	var mensaje general.Mensaje
	err := decoder.Decode(&mensaje)
	if err != nil {
		slog.Info("Error al decodificar mensaje" + err.Error())
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Error al decodificar mensaje"))
		return
	}

	slog.Info("Me llego un mensaje de un cliente", "Mensaje:", mensaje)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
} */