package utils

import (
	"fmt"
	"os"
	"memoria/globals"
	"log/slog"
	"math"
	"time"
)

func InicializarSwap() error {
    swapPath := globals.ServerConfig.Swapfile_path

    // Verificar si el archivo ya existe
    _, err := os.Stat(swapPath)
	//sino no lo encuentra 
    if os.IsNotExist(err) {
        // Crear el archivo vacio para guardar las paginas del proceso suspendido
        file, err := os.Create(swapPath)
        if err != nil {
            return fmt.Errorf("error al crear archivo de swap: %v", err)
        }
        file.Close()
    }

    // Abrir el archivo para lectura/escritura
    file, err := os.OpenFile(swapPath, os.O_RDWR, 0666)
    if err != nil {
        return fmt.Errorf("error al abrir archivo de swap: %v", err)
    }
    defer file.Close()

    // Obtener el tamanio actual del archivo para saber desde donde escribir
    info, err := file.Stat()
    if err != nil {
        return fmt.Errorf("error al obtener info del archivo swap: %v", err)
    }

    // Inicializar el offset libre global
	//guarda el tamanio actual del archivo como el proximo offset libre
    globals.OffsetLibreSwap = int(info.Size())

    return nil
}

//suspender proceso
func Suspender(pid int) error {
    globals.MutexProcesos.Lock()
    defer globals.MutexProcesos.Unlock()

    // Buscar el proceso con el PID dado
    proceso, existePID := globals.Procesos[pid]
    if !existePID {
        return fmt.Errorf("proceso %d no encontrado", pid)
    }

    // Abrir el archivo de swap
    swapPath := globals.ServerConfig.Swapfile_path
    file, err := os.OpenFile(swapPath, os.O_RDWR, 0666)
    if err != nil {
        return fmt.Errorf("error al abrir archivo de swap: %v", err)
    }
    defer file.Close()

    // Recorrer la tabla de paginas y guardar en swap las paginas presentes
    err = recorrerTablaYSwappear(proceso.TablaPaginas, 1, 0, pid, file)
    if err != nil {
        return err
    }

    // Liberar marcos asignados
    LiberarFramesBitmap(proceso.TablaPaginas)

	//Limpiar lista de marcos asignados
    proceso.MarcosAsignados = nil

    // Cambiar el estado del proceso a "suspendido"
    proceso.Estado = "suspendido"

    // Log de suspension
    slog.Info(fmt.Sprintf("## PID: %d - Proceso suspendido - Paginas en swap: %d", pid, len(proceso.PaginasEnSwap)))
    return nil
}

// recorrerTablaYSwappear recorre recursivamente la tabla de paginas del proceso
// y escribe en swapfile las paginas que estan presentes en memoria.
func recorrerTablaYSwappear(tabla globals.TablaPaginas, nivel int, paginaBase int, pid int, file *os.File) error {
    entradasPorNivel := globals.ServerConfig.Entries_per_page
    nivelesTotales := globals.ServerConfig.Number_of_levels

    for i, entrada := range tabla {
        if entrada == nil {
            continue // Saltar entradas vacias
        }

        // Calcular numero de pagina logica actual
        paginaActual := calcularNumeroPagina(nivel, i, nivelesTotales, entradasPorNivel, paginaBase)

        if nivel == nivelesTotales {
            // ultimo nivel: procesamos la pagina fisica
            if entrada.Presente && entrada.Marco >= 0 {
                inicio := entrada.Marco * globals.ServerConfig.Page_size
                fin := inicio + globals.ServerConfig.Page_size

                // Copiar contenido del marco a un buffer temporal
                contenido := make([]byte, globals.ServerConfig.Page_size)
                copy(contenido, globals.EspacioDeMemoria[inicio:fin])

                // Escribir en posicion actual de swap
                offset := globals.OffsetLibreSwap
                _, err := file.WriteAt(contenido, int64(offset))
                if err != nil {
                    return fmt.Errorf("error al escribir en swap: %v", err)
                }

                // Actualizar estructuras administrativas
                entrada.Presente = false
                globals.MarcosLibres[entrada.Marco] = false // Liberar marco = FALSE
                entrada.Marco = -1                         // Marcar como no presente

                // Registrar posicion en swap
                globals.Procesos[pid].PaginasEnSwap[paginaActual] = offset
                globals.OffsetLibreSwap += globals.ServerConfig.Page_size

                // Actualizar metricas
                globals.Procesos[pid].Metricas.CantidadBajadasSwap++
                slog.Debug(fmt.Sprintf("PID: %d - Pagina %d swappeada al offset %d", pid, paginaActual, offset))
                time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Swap_delay))
            }
        } else {
            // Seguir profundizando en subtablas
            if entrada.Subtabla != nil {
                err := recorrerTablaYSwappear(entrada.Subtabla, nivel+1, paginaActual, pid, file)
                if err != nil {
                    return err
                }
            }
        }
    }

    return nil
}

// calcularNumeroPagina calcula el número de página lógica dado su posición en la estructura multinivel
func calcularNumeroPagina(nivel, indice, nivelesTotales, entradasPorNivel, paginaBase int) int {
    potencia := nivelesTotales - nivel
    factor := int(math.Pow(float64(entradasPorNivel), float64(potencia)))
    return paginaBase + indice*factor
}

//dessuspender proceso
func DesSuspender(pid int) error {
    globals.MutexProcesos.Lock()
    defer globals.MutexProcesos.Unlock()

    //Verificar si el proceso existe y esta suspendido
    proceso, existePID := globals.Procesos[pid]
    if !existePID {
        return fmt.Errorf("proceso %d no encontrado", pid)
    }

    if proceso.Estado != "suspendido" {
        return fmt.Errorf("proceso %d no esta suspendido", pid)
    }

	//Calcular cantidad de paginas necesarias
	cantPaginas := len(proceso.PaginasEnSwap)
    if cantPaginas == 0 {
		return fmt.Errorf("el proceso %d no tiene páginas en swap", pid)
	}

    if !EspacioDisponible(cantPaginas * globals.ServerConfig.Page_size) {
        return fmt.Errorf("no hay espacio suficiente en memoria para des-suspender el proceso %d", pid)
    }

	//Reservar Marcos
    marcos, err := AsignarFrame(cantPaginas)
    if err != nil {
        return fmt.Errorf("fallo al asignar marcos: %v", err)
    }

	//Abrir archivo de swap
	file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_RDWR, 0666)
    if err != nil {
        return fmt.Errorf("error al abrir archivo de swap: %v", err)
    }
    defer file.Close()
    
    i := 0
    for paginaLogica, offset := range proceso.PaginasEnSwap {
        contenido := make([]byte, globals.ServerConfig.Page_size)
        _, err := file.ReadAt(contenido, int64(offset))
        if err != nil {
            return fmt.Errorf("error al leer pagina desde swap: %v", err)
        }

        marco := marcos[i]
        inicio := marco * globals.ServerConfig.Page_size
        copy(globals.EspacioDeMemoria[inicio:], contenido)

        entradas := obtenerIndicesEntrada(paginaLogica)
        entrada, err := AccederTablaPagina(pid, entradas)
        if err != nil {
            return fmt.Errorf("error al acceder a tabla de paginas: %v", err)
        }

        entrada.Presente = true
        entrada.Marco = marco
        proceso.MarcosAsignados = append(proceso.MarcosAsignados, marco)
        proceso.Metricas.CantidadSubidadMP++
        delete(proceso.PaginasEnSwap, paginaLogica)
        slog.Debug(fmt.Sprintf("PID %d - Pagina logica %d restaurada en marco %d", pid, paginaLogica, marco))
        time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Swap_delay))
        i++
    }

    proceso.Estado = "desuspendido"
    slog.Info(fmt.Sprintf("## PID: %d - Proceso des-suspendido - Paginas restauradas: %d", pid, cantPaginas))
    return nil
}

func obtenerIndicesEntrada(paginaLogica int) []int {
    niveles := globals.ServerConfig.Number_of_levels
    entradasPorNivel := globals.ServerConfig.Entries_per_page
    indices := make([]int, niveles)

    for nivel := 0; nivel < niveles; nivel++ {
        factor := int(math.Pow(float64(entradasPorNivel), float64(niveles-nivel-1)))
        indices[nivel] = (paginaLogica / factor) % entradasPorNivel
    }

    return indices
}



/*// DesSuspender carga un proceso desde swapfile a memoria y lo pasa a estado READY.
func DesSuspender(pid int) error {
    globals.MutexProcesos.Lock()
    defer globals.MutexProcesos.Unlock()

    // 1. Verificar si el proceso existe y está suspendido
    proceso, existe := globals.Procesos[pid]
    if !existe {
        return fmt.Errorf("proceso %d no encontrado", pid)
    }

    if proceso.Estado != "suspendido" {
        return fmt.Errorf("proceso %d no está suspendido", pid)
    }

    // 2. Abrir archivo de swap
    swapPath := globals.ServerConfig.Swapfile_path
    file, err := os.OpenFile(swapPath, os.O_RDONLY, 0666)
    if err != nil {
        return fmt.Errorf("error abriendo swapfile: %v", err)
    }
    defer file.Close()

    // 3. Calcular cantidad de páginas necesarias
    cantidadPaginas := len(proceso.PaginasEnSwap)

    // 4. Reservar marcos en memoria física
    marcosAsignados, err := asignarMarcos(cantidadPaginas)
    if err != nil {
        return fmt.Errorf("no se pudo asignar memoria para des-suspender proceso %d: %v", pid, err)
    }

    // 5. Leer cada página desde swap y cargar en memoria
    for paginaLogica, offset := range proceso.PaginasEnSwap {
        marco := marcosAsignados[paginaLogica]

        inicio := marco * globals.ServerConfig.Page_size
        fin := inicio + globals.ServerConfig.Page_size

        // Crear buffer temporal
        contenido := make([]byte, globals.ServerConfig.Page_size)

        // Leer desde posición en swapfile
        _, err := file.ReadAt(contenido, int64(offset))
        if err != nil {
            liberarMarcos(marcosAsignados)
            return fmt.Errorf("error leyendo swap para proceso %d: %v", pid, err)
        }

        // Copiar contenido a memoria física
        copy(globals.EspacioDeMemoria[inicio:fin], contenido)
    }

    // 6. Recorrer tablas de páginas y actualizar marcos asignados
    err = recorrerTablaYRecargar(proceso.TablaPaginas, 1, 0, pid, marcosAsignados)
    if err != nil {
        liberarMarcos(marcosAsignados)
        return err
    }

    // 7. Actualizar estado del proceso
    proceso.MarcosAsignados = marcosAsignados
    proceso.Estado = "ready"
    proceso.Metricas.CantidadSubidasSwap++

    slog.Info(fmt.Sprintf("## PID: %d - Proceso des-suspendido - Páginas recuperadas: %d", pid, cantidadPaginas))

    return nil
}*/

/*func recorrerTablaYRecargar(tabla globals.TablaPaginas, nivel int, paginaBase int, pid int, marcos []int) error {
    entradasPorNivel := globals.ServerConfig.Entries_per_page
    nivelesTotales := globals.ServerConfig.Number_of_levels

    for i, entrada := range tabla {
        if entrada == nil {
            continue
        }

        paginaActual := calcularNumeroPagina(nivel, i, nivelesTotales, entradasPorNivel, paginaBase)

        if nivel == nivelesTotales {
            if marcoIndex := paginaActual; marcoIndex < len(marcos) {
                marco := marcos[marcoIndex]
                if marco >= 0 {
                    entrada.Presente = true
                    entrada.Marco = marco
                }
            }
        } else {
            if entrada.Subtabla != nil {
                err := recorrerTablaYRecargar(*entrada.Subtabla, nivel+1, paginaActual, pid, marcos)
                if err != nil {
                    return err
                }
            }
        }
    }

    return nil
}*/