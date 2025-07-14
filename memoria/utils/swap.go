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

	// Inicializamos el bitmap - todo libre por default (false)
	globals.BitmapSwap = make([]bool, cantPaginas) // si el archivo esta vacio, arranca en 0 paginas

	slog.Info(fmt.Sprintf("Swap inicializado - Paginas: %d ", cantPaginas))
	return nil
}

func AsignarPaginaSwap() int {
	for i, ocupado := range globals.BitmapSwap {
		if !ocupado {
            //busca en el bitMapSwap uno libre y lo devuelve, cambia el flag a true
			globals.BitmapSwap[i] = true
			return i
		}
	}
	globals.BitmapSwap = append(globals.BitmapSwap, true)
	return len(globals.BitmapSwap) - 1
}

func LiberarPaginaSwap(indice int) {
	if indice >= 0 && indice < len(globals.BitmapSwap) {
		globals.BitmapSwap[indice] = false
	}
}

func EscribirEnSwap(indice int, datos []byte) error {
	file, err := os.OpenFile(globals.ServerConfig.Swapfile_path, os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	offset := int64(indice * globals.ServerConfig.Page_size)
	_, err = file.WriteAt(datos, offset)
	return err
}

func LeerDesdeSwap(indice int) ([]byte, error) {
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

func Suspender(pid int) error {
	globals.MutexProcesos.Lock()
	defer globals.MutexProcesos.Unlock()

	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("Proceso %d no encontrado", pid)
	}

	proceso.PaginasEnSwap = make(map[int]int) // [direccion logica ] indice swap

	// Swappear cada marco asignado
	for i, marco := range proceso.MarcosAsignados {
		inicio := marco * globals.ServerConfig.Page_size
		contenido := make([]byte, globals.ServerConfig.Page_size)
		copy(contenido, globals.EspacioDeMemoria[inicio:inicio + globals.ServerConfig.Page_size])

		swapIndex := AsignarPaginaSwap()
		err := EscribirEnSwap(swapIndex, contenido)
		if err != nil {
			LiberarPaginaSwap(swapIndex)
			return fmt.Errorf("Error al escribir pagina %d en SWAP: %v", i, err)
		}

		proceso.PaginasEnSwap[i] = swapIndex
		globals.MarcosLibres[marco] = false
		slog.Debug(fmt.Sprintf("PID %d - Pagina lagica %d - SWAP bloque %d", pid, i, swapIndex))
		time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Swap_delay))
	}

	LiberarFramesBitmap(proceso.TablaPaginas) // liberacion fisica
    
	proceso.MarcosAsignados = nil
	proceso.Estado = "SUSPENDIDO"
	proceso.Metricas.CantidadBajadasSwap += len(proceso.PaginasEnSwap)

	slog.Info(fmt.Sprintf("Proceso %d suspendido - %d paginas movidas a SWAP", pid, len(proceso.PaginasEnSwap)))
	return nil
}
