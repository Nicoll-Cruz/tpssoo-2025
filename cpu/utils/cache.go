package utils

import (
	"bytes"
	"cpu/globals"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
)

// Estructuras y globals

type EntradaCache struct {
	PID        int
	Pagina     int
	Contenido  []byte
	Modificado bool
	Usado      bool // Bit de uso (CLOCK y CLOCK-M)
}

var (
	cache            []*EntradaCache
	entradasCache    int
	cacheReplacement string
	cacheMutex       sync.Mutex
	clockPointer     int
)

// Inicialización

func InicializarCache(entries int, algoritmo string) {
	entradasCache = entries
	cacheReplacement = algoritmo
	cache = []*EntradaCache{}
	clockPointer = 0
	slog.Info(fmt.Sprintf("Cache inicializada - Entradas: %d - Algoritmo: %s", entries, algoritmo))
}

// Operaciones públicas

// Leer una página desde la caché (si está). Si no, traerla desde Memoria.
func LeerPagina(pid int, pagina int, dirFisica int, tam int) []byte {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	if entradasCache == 0 {
		// Cache deshabilitada
		slog.Info(fmt.Sprintf("PID: %d - Cache deshabilitada - Leyendo directo Memoria", pid))
		return LeerPaginaDesdeMemoria(pid, dirFisica, tam)
	}

	// Buscar en caché
	for _, entrada := range cache {
		if entrada.PID == pid && entrada.Pagina == pagina {
			entrada.Usado = true
			slog.Info(fmt.Sprintf("PID: %d - Cache Hit - Pagina: %d", pid, pagina))
			return entrada.Contenido
		}
	}

	slog.Info(fmt.Sprintf("PID: %d - Cache Miss - Pagina: %d", pid, pagina))

	// Simular acceso a Memoria
	contenido := LeerPaginaDesdeMemoria(pid, dirFisica, tam)
	AgregarACache(pid, pagina, contenido, false)
	return contenido
}

// Escribir en una página (modificando el contenido en caché)
func EscribirPagina(pid int, pagina int, contenido []byte) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	if entradasCache == 0 {
		// Cache deshabilitada - escribir directo en Memoria
		slog.Info(fmt.Sprintf("PID: %d - Cache deshabilitada - Escribiendo directo Memoria", pid))
		EscribirPaginaEnMemoria(pid, pagina, contenido)
		return
	}

	for _, entrada := range cache {
		if entrada.PID == pid && entrada.Pagina == pagina {
			entrada.Contenido = contenido
			entrada.Modificado = true
			entrada.Usado = true
			slog.Info(fmt.Sprintf("PID: %d - Cache Hit - Pagina: %d (actualizada)", pid, pagina))
			return
		}
	}

	slog.Info(fmt.Sprintf("PID: %d - Cache Miss - Pagina: %d", pid, pagina))
	AgregarACache(pid, pagina, contenido, true)
}

// Limpia la caché de un proceso y escribe páginas modificadas en Memoria
func LimpiarCache(pid int) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	for i := 0; i < len(cache); {
		entrada := cache[i]
		if entrada.PID == pid {
			if entrada.Modificado {
				EscribirPaginaEnMemoria(entrada.PID, entrada.Pagina, entrada.Contenido)
				slog.Info(fmt.Sprintf("PID: %d - Memory Update - Página: %d", entrada.PID, entrada.Pagina))
			}
			cache = append(cache[:i], cache[i+1:]...)
		} else {
			i++
		}
	}
}

// Algoritmo de reemplazo

func AgregarACache(pid int, pagina int, contenido []byte, modificado bool) {
	if len(cache) < entradasCache {
		// Espacio disponible
		cache = append(cache, &EntradaCache{
			PID:        pid,
			Pagina:     pagina,
			Contenido:  contenido,
			Modificado: modificado,
			Usado:      true,
		})
		slog.Info(fmt.Sprintf("PID: %d - Cache Add - Pagina: %d", pid, pagina))
		return
	}

	// Selección de víctima según el algoritmo configurado
	switch cacheReplacement {
	case "CLOCK":
		reemplazoClock(pid, pagina, contenido, modificado)
	case "CLOCK-M":
		reemplazoClockM(pid, pagina, contenido, modificado)
	default:
		slog.Warn("Algoritmo de reemplazo desconocido, usando CLOCK por defecto")
		reemplazoClock(pid, pagina, contenido, modificado)
	}
}

// CLOCK tradicional
func reemplazoClock(pid int, pagina int, contenido []byte, modificado bool) {
	for {
		entrada := cache[clockPointer]

		if !entrada.Usado {
			if entrada.Modificado {
				EscribirPaginaEnMemoria(entrada.PID, entrada.Pagina, entrada.Contenido)
				slog.Info(fmt.Sprintf("PID: %d - Memory Update - Página: %d", entrada.PID, entrada.Pagina))
			}

			cache[clockPointer] = &EntradaCache{
				PID:        pid,
				Pagina:     pagina,
				Contenido:  contenido,
				Modificado: modificado,
				Usado:      true,
			}
			slog.Info(fmt.Sprintf("PID: %d - Cache Replace - Página: %d", pid, pagina))
			clockPointer = (clockPointer + 1) % entradasCache
			return
		}

		entrada.Usado = false
		clockPointer = (clockPointer + 1) % entradasCache
	}
}

// CLOCK Mejorado (CLOCK-M)
func reemplazoClockM(pid int, pagina int, contenido []byte, modificado bool) {
	// Dos vueltas como máximo
	for vueltas := 0; vueltas < 2; vueltas++ {
		for i := 0; i < entradasCache; i++ {
			entrada := cache[clockPointer]

			// Clase 1: U=0, M=0 → reemplazar directo
			if !entrada.Usado && !entrada.Modificado {
				reemplazarEntrada(entrada, pid, pagina, contenido, modificado)
				return
			}

			// Clase 2: U=0, M=1 → en segunda vuelta
			if !entrada.Usado && entrada.Modificado && vueltas == 1 {
				EscribirPaginaEnMemoria(entrada.PID, entrada.Pagina, entrada.Contenido)
				slog.Info(fmt.Sprintf("PID: %d - Memory Update - Página: %d", entrada.PID, entrada.Pagina))
				reemplazarEntrada(entrada, pid, pagina, contenido, modificado)
				return
			}

			// Clases 3 y 4: bajar bit de uso
			entrada.Usado = false
			clockPointer = (clockPointer + 1) % entradasCache
		}
	}
}

// Helper para reemplazo
func reemplazarEntrada(vieja *EntradaCache, pid int, pagina int, contenido []byte, modificado bool) {
	*vieja = EntradaCache{
		PID:        pid,
		Pagina:     pagina,
		Contenido:  contenido,
		Modificado: modificado,
		Usado:      true,
	}
	slog.Info(fmt.Sprintf("PID: %d - Cache Replace - Página: %d", pid, pagina))
	clockPointer = (clockPointer + 1) % entradasCache
}

// Comunicación con Memoria

func LeerPaginaDesdeMemoria(pid int, dirFisica int, tam int) []byte {
	ip := globals.ClientConfig.Ip_memory
	port := strconv.Itoa(globals.ClientConfig.Port_memory)
	url := fmt.Sprintf("http://%s:%s/leer", ip, port)

	payload := map[string]int{
		"pid":             pid,
		"direccionFisica": dirFisica,
		"tamanio":         tam,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al solicitar página a Memoria", "error", err)
		return make([]byte, globals.TAM_PAGINA)
	}
	defer resp.Body.Close()

	var res struct {
		Contenido []byte `json:"contenido"`
	}
	err = json.NewDecoder(resp.Body).Decode(&res)
	if err != nil {
		slog.Error("Error al decodificar contenido de página", "error", err)
		return make([]byte, globals.TAM_PAGINA)
	}

	return res.Contenido

}

func EscribirPaginaEnMemoria(pid int, dirFisica int, contenido []byte) {
	ip := globals.ClientConfig.Ip_memory
	port := strconv.Itoa(globals.ClientConfig.Port_memory)
	url := fmt.Sprintf("http://%s:%s/escribirPagina", ip, port)

	payload := map[string]interface{}{
		"pid":       pid,
		"pagina":    dirFisica,
		"contenido": contenido,
	}

	jsonData, _ := json.Marshal(payload)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		slog.Error("Error al enviar página a Memoria", "error", err)
		return
	}
	defer resp.Body.Close()

	slog.Info(fmt.Sprintf("Página actualizada en Memoria - PID: %d - DireccionFisica: %d", pid, dirFisica))
}
