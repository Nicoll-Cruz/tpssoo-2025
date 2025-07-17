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
)

// Traduce una dirección lógica a física simulando MMU + TLB
func TraducirDireccionLogica(pid int, dirLogica int) (int, error) {
	// Paso 1: obtener parámetros del sistema
	//esta dado por el handshake
	// Paso 2: calcular número de página y desplazamiento
	nroPagina := int(math.Floor(float64(dirLogica) / float64(globals.TAM_PAGINA))) //1)
	desplazamiento := dirLogica % globals.TAM_PAGINA                               //2)

	// Paso 3: buscar en la TLB
	if marco, ok := BuscarEnTLB(pid, nroPagina); ok {
		dirFisica := marco*globals.TAM_PAGINA + desplazamiento
		slog.Info(fmt.Sprintf("PID: %d - TLB HIT - Pagina: %d", pid, nroPagina))
		return dirFisica, nil
	}

	slog.Info(fmt.Sprintf("PID: %d - TLB MISS - Pagina: %d", pid, nroPagina))

	// Paso 4: calcular entrada por nivel
	entradas := make([]int, globals.CANT_NIVELES)
	for nivel := 1; nivel <= globals.CANT_NIVELES; nivel++ {
		exp := globals.CANT_NIVELES - nivel
		divisor := int(math.Pow(float64(globals.CANT_ENTRADAS_TABLA), float64(exp)))
		entradas[nivel-1] = (nroPagina / divisor) % globals.CANT_ENTRADAS_TABLA
	}

	// Paso 5: solicitar a Memoria el marco correspondiente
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
		Presente bool `json:"presente"` //por las dudas
	}
	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		slog.Error("Error al parsear marco de Memoria", "error", err)
		return 0, err
	}

	marco := res.Marco
	slog.Info(fmt.Sprintf("PID: %d - OBTENER MARCO - Página: %d - Marco: %d", pid, nroPagina, marco))

	// Paso 6: actualizar TLB
	ActualizarTLB(pid, nroPagina, marco)

	// Paso 7: devolver dirección física
	dirFisica := marco*globals.TAM_PAGINA + desplazamiento
	return dirFisica, nil
}
