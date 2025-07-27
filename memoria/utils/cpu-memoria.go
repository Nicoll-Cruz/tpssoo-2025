package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"memoria/globals"
	"net/http"
	"time"
)

func ObtenerInstruccion(w http.ResponseWriter, r *http.Request) {
    var pedido globals.PedidoDeInstruccion

    // Decodificamos el JSON de CPU
    if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "Solicitud inválida"})
        return
    }

    // Buscamos las instrucciones del proceso en nuestra "memoria"
    instruccion, err := BuscarInstruccion(pedido.PID, pedido.PC)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode(map[string]string{"error": "PID o PC inválido"})
        return
    }

    // Actualizamos métricas
    globals.MutexProcesos.Lock()
    proceso := globals.Procesos[pedido.PID]
    proceso.Metricas.CantidadInstrucciones++
    globals.MutexProcesos.Unlock()

    // Codificar y enviar respuesta
    var resp struct {
        Instruccion string `json:"instruccion"`
    }
    resp.Instruccion = instruccion

	//Agregamos acá el delay para probar
    time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Memory_delay))

    // Devolvemos la instruccion como JSON
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(resp)

    //Log
    slog.Info(fmt.Sprintf(
        "Obtener instruccion: ## PID:%d - Obtener instruccion - PC:%d - Instruccion:%s",
        pedido.PID, pedido.PC, instruccion,
    ))
}


// Devuelve un slice de bytes
func LeerEspacioUsuario(w http.ResponseWriter, r *http.Request) {
    var lectura globals.LecturaMemoria

    if err := json.NewDecoder(r.Body).Decode(&lectura); err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{"error": "Solicitud inválida"})
        return
    }

    contenido, err := LeerMemoria(lectura.PID, lectura.DireccionFisica, lectura.Tamanio)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
        return
    }

    // Respuesta correcta
    respuesta := struct {
        Datos []byte `json:"datos"`
    }{Datos: contenido}

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(respuesta)
}


// nueva propuesta 2: tiene mas logs y mejor manejo de errores
func ObtenerMarco(w http.ResponseWriter, r *http.Request) {
	var req globals.SolicitudMarco

	// Decodificar solicitud
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: "Solicitud invalida"})
		return
	}

	// Verificar que el proceso existe
	globals.MutexProcesos.Lock()
	proceso, ok := globals.Procesos[req.PID]
	globals.MutexProcesos.Unlock()
	if !ok || proceso == nil {
		json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: fmt.Sprintf("PID %d no encontrado en Memoria", req.PID)})
		return
	}

	// Validar entradas
	if len(req.Entradas) == 0 {
		json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: "Entradas inválidas en la solicitud"})
		return
	}

	// Acceder a la tabla de páginas
	entradaFinal, err := AccederTablaPagina(req.PID, req.Entradas)
	if err != nil {
		json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: fmt.Sprintf("Error en tabla de páginas: %v", err)})
		return
	}

	if entradaFinal == nil {
		json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: "Tabla de páginas corrupta"})
		return
	}

	// Si la página no está presente, asignar marco
	if !entradaFinal.Presente {
		if len(proceso.MarcosAsignados) == 0 {
			json.NewEncoder(w).Encode(globals.RespuestaMarco{Error: "Sin marcos disponibles para asignar"})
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

	// Simular delay de memoria
	time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Memory_delay))

	// Siempre responder en JSON
	json.NewEncoder(w).Encode(globals.RespuestaMarco{
		Marco:    entradaFinal.Marco,
		Presente: true,
	})
}

func EscribirEspacioUsuario(w http.ResponseWriter, r *http.Request) {
    var req globals.EscrituraMemoria

    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        slog.Warn(fmt.Sprintf("Error al decodificar solicitud de escritura: %v", err))
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        resp, _ := json.Marshal(map[string]string{"error": "Solicitud inválida"})
        w.Write(resp)
        return
    }

    if req.PID < 0 || req.DireccionFisica < 0 || len(req.Datos) == 0 {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        resp, _ := json.Marshal(map[string]string{"error": "Campos inválidos en la solicitud"})
        w.Write(resp)
        return
    }

    if err := EscribirMemoria(req.PID, req.DireccionFisica, req.Datos); err != nil {
        slog.Error(fmt.Sprintf("Error al escribir en memoria: %v", err))
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusInternalServerError)
        resp, _ := json.Marshal(map[string]string{"error": err.Error()})
        w.Write(resp)
        return
    }

    respuesta := struct {
        Status string `json:"status"`
    }{Status: "OK"}

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)
    resp, _ := json.Marshal(respuesta)
    w.Write(resp)
}