package utils

import (
	"fmt"
	"log/slog"
	"math"
	"memoria/globals"
	"os"
	"time"
)

//Inicializamos la swap
func InicializarSwap() error {
	swapPath := globals.ServerConfig.Swapfile_path

	// Si el archivo no existe, lo creamos vacio
	if _, err := os.Stat(swapPath); os.IsNotExist(err) {
		file, err := os.Create(swapPath)
		if err != nil {
			return fmt.Errorf("error al crear archivo de swap: %v", err)
		}
		file.Close()
	}

	// Lo abrimos para lectura/escritura
	file, err := os.OpenFile(swapPath, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("error al abrir archivo de swap: %v", err)
	}
	defer file.Close()

	// Obtenemos tamanio actual del archivo
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("error al obtener informacion del archivo swap: %v", err)
	}

	cantPaginas := int(info.Size()) / globals.ServerConfig.Page_size

	// Inicializamos el bitmap (todo libre por default (false si esta libre))
	globals.BitmapSwap = make([]bool, cantPaginas) // si el archivo esta vacio, arranca en 0 paginas

	slog.Debug(fmt.Sprintf("Swap inicializado - Paginas: %d ", cantPaginas))
	return nil
}

//Asignamos paginas
func AsignarPaginaSwap() int {
	globals.MutexSwap.Lock()
	defer globals.MutexSwap.Unlock()
	for i, ocupado := range globals.BitmapSwap {
		if !ocupado {
			//busca en el bitMapSwap uno libre y lo devuelve, cambia el flag a true
			globals.BitmapSwap[i] = true
			return i
		}
	}
	//Si no hay lugar, agregamos nueva pagina al bitmap y lo devolvemos
	globals.BitmapSwap = append(globals.BitmapSwap, true)
	return len(globals.BitmapSwap) - 1
}

//Liberar Paginas
func LiberarPaginaSwap(indice int) {
	globals.MutexSwap.Lock()
	defer globals.MutexSwap.Unlock()

	if indice >= 0 && indice < len(globals.BitmapSwap) {
		globals.BitmapSwap[indice] = false
	}
}

//Escribir Swap
func EscribirEnSwap(indice int, datos []byte) error {
	globals.MutexSwapFile.Lock()
	defer globals.MutexSwapFile.Unlock()

	file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	offset := int64(indice * globals.ServerConfig.Page_size)
	_, err = file.WriteAt(datos, offset)
	return err
}

//Leer desde la swap
func LeerDesdeSwap(indice int) ([]byte, error) {
	globals.MutexSwapFile.Lock()
	defer globals.MutexSwapFile.Unlock()

	file, err := os.Open(globals.ServerConfig.Swapfile_path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	buffer := make([]byte, globals.ServerConfig.Page_size)
	offset := int64(indice * globals.ServerConfig.Page_size)
	_, err = file.ReadAt(buffer, offset)
	return buffer, err
}

func CalcularNumeroPagina(nivelActual, indiceEntrada, nivelesTotales, entradasPorNivel, baseLogica int) int {
	potencia := nivelesTotales - nivelActual
	return baseLogica*entradasPorNivel + indiceEntrada*int(math.Pow(float64(entradasPorNivel), float64(potencia)))
}

func SwappearTablaJerarquica(tabla globals.TablaPaginas, nivelActual, paginaBase, pid int, file *os.File) error {
	for i, entrada := range tabla {
		if entrada == nil {
			continue
		}

		// Calcular número de página lógica
		paginaLogica := CalcularNumeroPagina(
			nivelActual,
			i,
			globals.ServerConfig.Number_of_levels,
			globals.ServerConfig.Entries_per_page,
			paginaBase,
		)

		if nivelActual == globals.ServerConfig.Number_of_levels {
			if entrada.Presente && entrada.Marco >= 0 {
				// Obtener contenido de memoria
				globals.MutexMarcos.Lock()
				inicio := entrada.Marco * globals.ServerConfig.Page_size
				contenido := make([]byte, globals.ServerConfig.Page_size)
				copy(contenido, globals.EspacioDeMemoria[inicio:inicio+globals.ServerConfig.Page_size])
				globals.MutexMarcos.Unlock()

				swapIndex := AsignarPaginaSwap()
				err := EscribirEnSwap(swapIndex, contenido)
				if err != nil {
					LiberarPaginaSwap(swapIndex)
					return fmt.Errorf("error al escribir en SWAP: %v", err)
				}

				// Actualizar estado de página
				globals.MutexProcesos.Lock()
				globals.Procesos[pid].PaginasEnSwap[paginaLogica] = swapIndex
				globals.Procesos[pid].Metricas.CantidadBajadasSwap++
				globals.MutexProcesos.Unlock()

				globals.MutexMarcos.Lock()
				if entrada.Marco >= 0 && entrada.Marco < len(globals.MarcosLibres) {
					globals.MarcosLibres[entrada.Marco] = false
				}
				entrada.Marco = -1
				entrada.Presente = false
				globals.MutexMarcos.Unlock()

				slog.Debug(fmt.Sprintf("PID %d - Página lógica %d swappeada en bloque %d", pid, paginaLogica, swapIndex))
				time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Swap_delay))
			}
		} else if entrada.Subtabla != nil {
			err := SwappearTablaJerarquica(entrada.Subtabla, nivelActual+1, paginaLogica, pid, file)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

//Suspender
func Suspender(pid int) error {
	globals.MutexProcesos.Lock()
	defer globals.MutexProcesos.Unlock()

	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("proceso %d no encontrado", pid)
	}

	slog.Debug(fmt.Sprintf("Suspensión iniciada para PID %d", pid))

	// Abrimos archivo swap
	globals.MutexSwapFile.Lock()
	file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_RDWR, 0666)
	if err != nil {
		return fmt.Errorf("error al abrir archivo SWAP: %v", err)
	}
	defer func() {
		file.Close()
		globals.MutexSwapFile.Unlock()
	}()

	proceso.PaginasEnSwap = make(map[int]int) // direccion logica (indice SWAP)

	//proceso con tamanio 0
	if proceso.TAMANIO == 0 && len(proceso.MarcosAsignados) > 0 {
		marco := proceso.MarcosAsignados[0]

		// Obtener contenido de memoria
		globals.MutexMarcos.Lock()
		inicio := marco * globals.ServerConfig.Page_size
		contenido := make([]byte, globals.ServerConfig.Page_size)
		copy(contenido, globals.EspacioDeMemoria[inicio:inicio+globals.ServerConfig.Page_size])
		//liberamos el marco
		if marco >= 0 && marco < len(globals.MarcosLibres) {
			globals.MarcosLibres[marco] = false
		}
		globals.MutexMarcos.Unlock()

		swapIndex := AsignarPaginaSwap()
		err := EscribirEnSwap(swapIndex, contenido)
		if err != nil {
			LiberarPaginaSwap(swapIndex)
			return fmt.Errorf("error al escribir en SWAP: %v", err)
		}

		// Almacenar en PaginasEnSwap (pagina logica 0 para procesos tamanio 0)
		proceso.PaginasEnSwap[0] = swapIndex
		proceso.Metricas.CantidadBajadasSwap++

		// Liberar marco
		globals.MutexMarcos.Lock()
		globals.MarcosLibres[marco] = false
		globals.MutexMarcos.Unlock()

		slog.Debug(fmt.Sprintf("PID %d - Proceso tamaño 0 suspendido - Marco %d swappeado en bloque %d", pid, marco, swapIndex))
	} else {
		// Recorrer tabla jerárquica y swappear páginas con marco (procesos normales)
		err = SwappearTablaJerarquica(proceso.TablaPaginas, 1, 0, pid, file)
		if err != nil {
			return err
		}

		// Liberar marcos físicos marcados en la jerarquía
		globals.MutexMarcos.Lock()
		LiberarFramesBitmap(proceso.TablaPaginas)
		globals.MutexMarcos.Unlock()
	}

	proceso.MarcosAsignados = nil
	proceso.Estado = "SUSPENDIDO"

	slog.Debug(fmt.Sprintf("PID %d - Suspendido con %d páginas en swap", pid, len(proceso.PaginasEnSwap)))
	return nil
}

func ObtenerIndicesEntrada(direccionLogica int) []int {
	indices := []int{}
	niveles := globals.ServerConfig.Number_of_levels
	entradas := globals.ServerConfig.Entries_per_page

	for i := 0; i < niveles; i++ {
		potencia := int(math.Pow(float64(entradas), float64(niveles-i-1)))
		indice := direccionLogica / potencia
		indices = append(indices, indice)
		direccionLogica %= potencia
	}
	return indices
}

//DesSuspender
func DesSuspender(pid int) error {
	globals.MutexProcesos.Lock()
	defer globals.MutexProcesos.Unlock()

	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("proceso %d no encontrado", pid)
	}
	if proceso.Estado != "SUSPENDIDO" {
		return fmt.Errorf("proceso %d no está suspendido", pid)
	}

	slog.Debug(fmt.Sprintf("Des-suspensión iniciada para PID %d", pid))

	cantPaginas := len(proceso.PaginasEnSwap)

	if cantPaginas == 0 && proceso.TAMANIO == 0 {
		return fmt.Errorf("proceso %d de tamaño 0 no tiene páginas en swap", pid)
	}

	//reservar marcos directamente y manejar error
	marcos, err := AsignarFrame(cantPaginas)
	if err != nil {
		return fmt.Errorf("memoria insuficiente para des-suspender proceso %d: %v", pid, err)
	}

	globals.MutexSwapFile.Lock()
	file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_RDWR, 0666)
	if err != nil {
		globals.MutexSwapFile.Unlock()
		return fmt.Errorf("error al abrir archivo SWAP: %v", err)
	}
	defer func() {
		file.Close()
		globals.MutexSwapFile.Unlock()
	}()
	
	proceso.MarcosAsignados = []int{} //limpiar lista antes de cargar los nuevos marcos 

	i := 0
	for paginaLogica, swapIndex := range proceso.PaginasEnSwap {
		buffer, err := LeerDesdeSwap(swapIndex)
		if err != nil {
			return fmt.Errorf("error leyendo página lógica %d desde SWAP: %v", paginaLogica, err)
		}

		// Escribir en marco
		globals.MutexMemoria.Lock()
		marco := marcos[i]
		inicio := marco * globals.ServerConfig.Page_size
		copy(globals.EspacioDeMemoria[inicio:], buffer)
		globals.MutexMemoria.Unlock()

		proceso.MarcosAsignados = append(proceso.MarcosAsignados, marco)

		// Acceder a entrada jerárquica y actualizar
		indices := ObtenerIndicesEntrada(paginaLogica)
		entrada, err := AccederTablaPagina(pid, indices)
		if err != nil {
			return fmt.Errorf("error accediendo a entrada de página lógica %d: %v", paginaLogica, err)
		}
		entrada.Presente = true
		entrada.Marco = marco

		// Liberar swap y loguear
		LiberarPaginaSwap(swapIndex)
		slog.Debug(fmt.Sprintf("PID %d - Página lógica %d restaurada en marco %d", pid, paginaLogica, marco))
		time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Swap_delay))
		i++
	}

	proceso.PaginasEnSwap = make(map[int]int)
	proceso.Estado = "DESUSPENDIDO"
	proceso.Metricas.CantidadSubidadMP += cantPaginas

	slog.Debug(fmt.Sprintf("PID %d des-suspendido - %d páginas restauradas", pid, cantPaginas))
	return nil
}