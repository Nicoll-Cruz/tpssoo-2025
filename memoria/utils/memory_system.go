package utils

import (
	//"encoding/json"
	//"net/http"
	"memoria/globals"
    "memoria/utils"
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

//Iniciar proceso
func IniciarProceso(proceso globals.EspacioMemoriaProceso) error {
	//Leer el pseudocódigo desde el archivo
	ruta := globals.ServerConfig.Scripts_path + proceso.NOMBREARCHIVO
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		return fmt.Errorf("error al leer archivo de pseudocódigo: %v", err)
	}
	instrucciones := strings.Split(strings.TrimSpace(string(contenido)), "\n")

	//Calcular la cantidad de páginas que necesita el proceso
	pageSize := globals.ServerConfig.Page_size
	cantPaginas := (proceso.TAMANIO + pageSize - 1) / pageSize

	//Verificar si hay marcos suficientes disponibles
	marcosAsignados := []int{}
	for i := 0; i < len(memoryUser.MarcosLibres) && len(marcosAsignados) < cantPaginas; i++ {
		if memoryUser.MarcosLibres[i] {
			marcosAsignados = append(marcosAsignados, i)
		}
	}

	if len(marcosAsignados) < cantPaginas {
		return fmt.Errorf("no hay suficiente memoria para el proceso PID %d", proceso.PID)
	}

	//Asignar los marcos y crear la tabla de páginas
	tablaPaginas := []globals.Pagina{}
	for i, marco := range marcosAsignados {
		memoryUser.MarcosLibres[marco] = false // marcar el marco como ocupado
		tablaPaginas = append(tablaPaginas, globals.Pagina{
			Numero:   i,
			Marco:    marco,
			Presente: true,
		})
	}

	// Crear el proceso con toda la info necesaria
	nuevoProceso := &globals.Proceso{
		PID:           proceso.PID,
		TablaPaginas:  tablaPaginas,
		Instrucciones: instrucciones,
	}

	//Registrar el proceso en la memoria del sistema
	memoryUser.Procesos[proceso.PID] = nuevoProceso

	return nil
}

//Finalizar proceso 
func FinalizarProceso(pid int) error {
	proceso, existe := memoryUser.Procesos[pid]
	if !existe {
		return fmt.Errorf("no se encontró el proceso con PID %d", pid)
	}

	// Liberar marcos en memoria
	for _, pagina := range proceso.TablaPaginas {
		if pagina.Presente && pagina.Marco >= 0 && pagina.Marco < len(memoryUser.MarcosLibres) {
			memoryUser.MarcosLibres[pagina.Marco] = true
		}
	}

	// Eliminar el proceso del mapa
	delete(memoryUser.Procesos, pid)
	return nil
}
