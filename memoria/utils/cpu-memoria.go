package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"memoria/globals"
	"net/http"
)


// Devuelve como respuesta un string
func ObtenerInstruccion(w http.ResponseWriter, r *http.Request) {
	var pedido globals.PedidoDeInstruccion

	// Decodificamos el JSON que envia la CPU
	err := json.NewDecoder(r.Body).Decode(&pedido)
	if err != nil {
		http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
		return
	}

	// Buscamos las instrucciones del proceso en nuestra "memoria"
	instruccion, err := BuscarInstruccion(pedido.PID, pedido.PC)
	if err != nil {
		http.Error(w, "PID o PC invalido", http.StatusNotFound)
		return
	}

	globals.MutexProcesos.Lock()
	proceso := globals.Procesos[pedido.PID]
	proceso.Metricas.CantidadInstrucciones++
	globals.MutexProcesos.Unlock()

	var resp struct {
		Instruccion string `json:"instruccion"`
	}
	resp.Instruccion = instruccion
	// Codificar y enviar respuesta
	respJson, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, "Error al generar respuesta", http.StatusInternalServerError)
		return
	}

	// Devolvemos la instruccion como JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respJson) // Enviamos la instruccion

	// Log obligatorio
	slog.Info(fmt.Sprintf("Obtener instruccion: ## PID:%d PC: %d -> Instruccion:%s", pedido.PID, pedido.PC, instruccion))

}

// Devuelve un slice de bytes
func LeerEspacioUsuario(w http.ResponseWriter, r *http.Request) {
	var lectura globals.LecturaMemoria

	if err := json.NewDecoder(r.Body).Decode(&lectura); err != nil {
		http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
		return
	}

	contenido, err := LeerMemoria(lectura.PID, lectura.DireccionFisica, lectura.Tamanio)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(contenido)
}
//nueva propuesta 1: se le agrega la opcion de si un proceso esta suspendido
func ObtenerMarco1(w http.ResponseWriter, r *http.Request) {
    var req globals.SolicitudMarco

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
        return
    }

    globals.MutexProcesos.Lock()
    proceso, ok := globals.Procesos[req.PID]
    globals.MutexProcesos.Unlock()
    if !ok || proceso == nil {
        http.Error(w, "Proceso no encontrado en memoria", http.StatusNotFound)
        return
    }

    // Si está suspendido, traerlo de SWAP
    if proceso.Estado == "SUSPENDIDO" {
        if err := DesSuspender(req.PID); err != nil {
            http.Error(w, fmt.Sprintf("Error al des-suspender proceso: %v", err), http.StatusInternalServerError)
            return
        }
        slog.Info(fmt.Sprintf("PID: %d - Proceso des-suspendido para asignar marco", req.PID))
    }

    entradaFinal, err := AccederTablaPagina(req.PID, req.Entradas)
    if err != nil {
        http.Error(w, fmt.Sprintf("Error en tabla de páginas: %v", err), http.StatusInternalServerError)
        return
    }

    if entradaFinal == nil {
        http.Error(w, "Entrada final en tabla de páginas es nula", http.StatusInternalServerError)
        return
    }

    // Asignar marco si no está presente
    if !entradaFinal.Presente {
        if proceso.MarcosAsignados == nil || len(proceso.MarcosAsignados) == 0 {
            http.Error(w, "Sin marcos disponibles para asignar", http.StatusConflict)
            return
        }

        marco := proceso.MarcosAsignados[0]
        proceso.MarcosAsignados = proceso.MarcosAsignados[1:]

        entradaFinal.Marco = marco
        entradaFinal.Presente = true
        entradaFinal.Modificado = false

        slog.Debug(fmt.Sprintf("PID: %d - Pagina asignada - Marco: %d", req.PID, marco))
    } else {
        slog.Debug(fmt.Sprintf("PID: %d - Pagina ya presente - Marco: %d", req.PID, entradaFinal.Marco))
    }

    respuesta := globals.RespuestaMarco{
        Marco:    entradaFinal.Marco,
        Presente: true,
    }
    json.NewEncoder(w).Encode(respuesta)
	/*
	respJson, err := json.Marshal(respuesta)
	if err != nil {
		slog.Error(fmt.Sprintf("Error al serializar respuesta de marco presente: %v", err))
		http.Error(w, "Error interno al codificar respuesta", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(respJson)
	*/
}

//nueva propuesta 2: tiene mas logs y mejor manejo de errores
func ObtenerMarco(w http.ResponseWriter, r *http.Request) {
    var req globals.SolicitudMarco

    // Decodificar la solicitud
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Solicitud inválida", http.StatusBadRequest)
        return
    }

    // Verificar que el proceso existe en Memoria
    globals.MutexProcesos.Lock()
    proceso, ok := globals.Procesos[req.PID]
    globals.MutexProcesos.Unlock()
    if !ok || proceso == nil {
        slog.Error(fmt.Sprintf("PID %d no encontrado en Memoria", req.PID))
        http.Error(w, fmt.Sprintf("PID %d no encontrado en Memoria", req.PID), http.StatusNotFound)
        return
    }

    // Intentar acceder a la tabla de páginas
    entradaFinal, err := AccederTablaPagina(req.PID, req.Entradas)
    if err != nil {
        slog.Error(fmt.Sprintf("Error en tabla de páginas para PID %d: %v", req.PID, err))
        json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: err.Error()})
        return
    }

    // Validar que la entrada final no sea nula
    if entradaFinal == nil {
        slog.Error(fmt.Sprintf("Tabla de páginas corrupta para PID %d", req.PID))
        json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: "Tabla de páginas corrupta"})
        return
    }

    // Asignar marco si la página no está presente
    if !entradaFinal.Presente {
        if proceso.MarcosAsignados == nil || len(proceso.MarcosAsignados) == 0 {
            slog.Warn(fmt.Sprintf("PID %d sin marcos disponibles para asignar", req.PID))
            json.NewEncoder(w).Encode(globals.RespuestaMarco{
                Error: "Sin marcos disponibles para asignar",
            })
            return
        }

        marco := proceso.MarcosAsignados[0]
        proceso.MarcosAsignados = proceso.MarcosAsignados[1:]

        entradaFinal.Marco = marco
        entradaFinal.Presente = true
        entradaFinal.Modificado = false

        slog.Debug(fmt.Sprintf("PID: %d - Página asignada - Marco: %d", req.PID, marco))
    } else {
        slog.Debug(fmt.Sprintf("PID: %d - Página ya presente - Marco: %d", req.PID, entradaFinal.Marco))
    }

    // Preparar y enviar la respuesta
    respuesta := globals.RespuestaMarco{
        Marco:    entradaFinal.Marco,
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
}

func EscribirEspacioUsuario(w http.ResponseWriter, r *http.Request) {
	var req globals.EscrituraMemoria

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn(fmt.Sprintf("Error al decodificar solicitud de escritura: %v", err))
		http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
		return
	}

	//Validar campos
	if req.PID < 0 || req.DireccionFisica < 0 || len(req.Datos) == 0 {
		http.Error(w, "Campos invalidos en la solicitud", http.StatusBadRequest)
		return
	}

	//Ejecutar la escritura en memoria principal
	if err := EscribirMemoria(req.PID, req.DireccionFisica, req.Datos); err != nil {
		slog.Error(fmt.Sprintf("Error al escribir en memoria: %v", err))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	respuesta := struct {
		Status string `json:"status"`
	}{Status: "OK"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(respuesta)
}

//fución anterior propuesto
func ObtenerMarco0(w http.ResponseWriter, r *http.Request) {
	var req globals.SolicitudMarco

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Solicitud Invalida", http.StatusBadRequest)
		return
	}

	entradaFinal, err := AccederTablaPagina(req.PID, req.Entradas)
	if err != nil {
		json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: err.Error()})
		return
	}

	globals.MutexProcesos.Lock()
	proceso := globals.Procesos[req.PID]
	globals.MutexProcesos.Unlock()

	// Último nivel
	if !entradaFinal.Presente {
		if len(proceso.MarcosAsignados) == 0 {
			json.NewEncoder(w).Encode(globals.RespuestaMarco{
				Error: "Sin marcos disponibles para asignar",
			})
			return
		}

		marco := proceso.MarcosAsignados[0]
		proceso.MarcosAsignados = proceso.MarcosAsignados[1:]

		entradaFinal.Marco = marco
		entradaFinal.Presente = true
		entradaFinal.Modificado = false

		slog.Debug(fmt.Sprintf("PID: %d - Obtener Marco - Pagina asignada - Marco: %d", req.PID, marco))

	} else {
		slog.Debug(fmt.Sprintf("PID: %d - Obtener Marco - Pagina ya presente - Marco: %d", req.PID, entradaFinal.Marco))
	}

	respuesta := globals.RespuestaMarco{
		Marco:    entradaFinal.Marco,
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
}