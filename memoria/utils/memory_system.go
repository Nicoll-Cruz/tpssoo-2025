package utils

import (
	//"encoding/json"
	//"net/http"
	"memoria/globals"
	//"log/slog"
	"fmt"
	//"io"
	"os"
	//"strconv"
    "strings"
    "errors"
) 

func RegistrarProceso(proceso *globals.Proceso) {
    procesos[proceso.PID] = proceso
}

func crearEstructuraProceso(proceso globals.EspacioMemoriaProceso) error{
	instrucciones, err := CargarPseudocodigo(proceso.PID, proceso.NOMBREARCHIVO)
    if err != nil {
        return fmt.Errorf("Error al cargar pseudocodigo para PID %d: %v", proceso.PID, err)
    }

	newProceso := &globals.Proceso{
        PID:          proceso.PID,
        TablaPaginas: nil ,//GenerarTablaPaginas(pid),
        MemoriaUsada: nil, //make([]byte, tamanioMemoria),
        Instrucciones: instrucciones,
		//Estado:       "Activo", // Se agrega estado del proceso
    }

    RegistrarProceso(newProceso) // Guardamos el proceso en el sistema
    return nil
}

func CargarPseudocodigo(pid int, nombreArchivo string) ([]string, error) {
    
    //creamos ruta de archivo del proceso
    rutaArchivo := globals.ServerConfig.Scripts_path + nombreArchivo
    contenido, err := os.ReadFile(rutaArchivo)
    if err != nil {
        return nil, fmt.Errorf("Error al leer instrucciones para PID %d: %v", pid, err)
    }

    instrucciones := strings.Split(string(contenido), "\n") // Dividimos por linea
    return instrucciones, nil
}


func ObtenerProceso(pid int) (*globals.Proceso, bool) {
    proceso, existe := procesos[pid]
    return proceso, existe
}

//-------------------comunicacion CPU
func ObtenerInstruccion(pid int, pc int) (string, error) {
    proceso, existe := procesos[pid]
    if !existe {
        return "", fmt.Errorf("Proceso PID %d no encontrado", pid)
    }

    if pc < len(proceso.Instrucciones) {
        return proceso.Instrucciones[pc], nil
    }
    
    return "", errors.New("No hay mas instrucciones disponibles")
}

