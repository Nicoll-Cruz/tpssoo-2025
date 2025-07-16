package utils

import (
	"fmt"
	//"general"
	"log/slog"
	"memoria/globals"
	"os"
	"time"
)

func crearArchivoMemoryDump(pid int) error {
	// Proteger acceso al mapa de procesos
	globals.MutexProcesos.RLock()
	proceso, ok := globals.Procesos[pid]
	globals.MutexProcesos.RUnlock()

	if !ok {
		return fmt.Errorf("proceso PID %d no encontrado", pid)
	}

	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("%s/%d-%s.dmp", globals.ServerConfig.Dump_path, pid, timestamp)

	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("error creando archivo dump: %v", err)
	}
	defer file.Close()

	entradas := ObtenerUltimosNivel(proceso.TablaPaginas)
	pageSize := globals.ServerConfig.Page_size

	for _, entrada := range entradas {
		if entrada.Presente {
			offset := entrada.Marco * pageSize
			globals.MutexMemoria.RLock()
			contenido := globals.EspacioDeMemoria[offset : offset+pageSize]
			globals.MutexMemoria.RUnlock()
			//recomiendan
			/* globals.MutexMemoria.RLock()
			contenido := make([]byte, pageSize)
			copy(contenido, globals.EspacioDeMemoria[offset:offset+pageSize])
			globals.MutexMemoria.RUnlock() */

			if _, err := file.Write(contenido); err != nil {
				return fmt.Errorf("error escribiendo marco %d en dump: %v", entrada.Marco, err)
			}
		}
	}

	slog.Info(fmt.Sprintf("Dump exitoso para PID %d en %s", pid, filename))
	return nil
}

func ObtenerUltimosNivel(tabla globals.TablaPaginas) []*globals.EntradaPagina {
	var ultimasPag []*globals.EntradaPagina

	for _, entrada := range tabla {
		if entrada.Subtabla == nil {
			//ultimo nivel
			ultimasPag = append(ultimasPag, entrada)
		} else {
			//subTablas, seguir recorriendo
			subTablas := ObtenerUltimosNivel(entrada.Subtabla)
			ultimasPag = append(ultimasPag, subTablas...)
		}
	}

	return ultimasPag
}