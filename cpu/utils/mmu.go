package utils

import (
	"bytes"
	"cpu/globals"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"
)

// Traduce una dirección lógica a física simulando MMU + TLB
func TraducirDireccionLogica(pid int, dirLogica int) (int, error) {
	// Paso 1: calcular número de página y desplazamiento
	nroPagina := int(math.Floor(float64(dirLogica) / float64(globals.TAM_PAGINA))) //1)
	desplazamiento := dirLogica % globals.TAM_PAGINA                               //2)

	// Paso 2: buscar en la TLB solo si está habilitada
	if globals.ClientConfig.Tlb_entries > 0 {
		if marco, ok := BuscarEnTLB(pid, nroPagina); ok {
			dirFisica := marco*globals.TAM_PAGINA + desplazamiento
			slog.Info(fmt.Sprintf("PID: %d - TLB HIT - Pagina: %d", pid, nroPagina))
			return dirFisica, nil
		}
	}

	slog.Info(fmt.Sprintf("PID: %d - TLB MISS - Pagina: %d", pid, nroPagina))

	// Paso 3: calcular entradas por nivel (paginación multinivel)
	entradas := make([]int, globals.CANT_NIVELES)
	for nivel := 1; nivel <= globals.CANT_NIVELES; nivel++ {
		exp := globals.CANT_NIVELES - nivel
		divisor := int(math.Pow(float64(globals.CANT_ENTRADAS_TABLA), float64(exp)))
		entradas[nivel-1] = (nroPagina / divisor) % globals.CANT_ENTRADAS_TABLA
	}

	// Paso 4: solicitar a Memoria el marco correspondiente
	ip := globals.ClientConfig.Ip_memory
	port := strconv.Itoa(globals.ClientConfig.Port_memory)
	url := fmt.Sprintf("http://%s:%s/obtenerMarco", ip, port)

	payload := map[string]interface{}{
		"pid":     pid,
		"niveles": entradas,
	}
	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al obtener marco desde Memoria", "error", err)
		return 0, err
	}
	defer resp.Body.Close()

	var res struct {
		Marco    int  `json:"marco"`
		Presente bool `json:"presente"`
	}
	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		slog.Error("Error al parsear marco de Memoria", "error", err)
		return 0, err
	}

	marco := res.Marco
	slog.Info(fmt.Sprintf("PID: %d - OBTENER MARCO - Página: %d - Marco: %d", pid, nroPagina, marco))

	// Paso 5: actualizar TLB si está habilitada
	if globals.ClientConfig.Tlb_entries > 0 {
		ActualizarTLB(pid, nroPagina, marco)
	}

	// Paso 6: simular delay por acceso a Memoria
	time.Sleep(time.Duration(globals.ClientConfig.Cache_delay) * time.Millisecond)

	// Paso 7: devolver dirección física
	dirFisica := marco*globals.TAM_PAGINA + desplazamiento
	return dirFisica, nil
}
