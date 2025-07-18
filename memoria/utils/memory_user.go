package utils

import (
	"fmt"
	"memoria/globals"
	"time"
    "math"
	"log/slog"
)
//FALSE = LIBRE
//TRUE = OCUPADO
//Inicializa los marcos [false,false,false,3,4,5,....,n]
func InicializarFrame(){
    cantidadMarcos:= globals.ServerConfig.Memory_size / globals.ServerConfig.Page_size
    
    for i := 0; i < cantidadMarcos; i++ {
		globals.MarcosLibres = append(globals.MarcosLibres, false)
	}

}

func CalcularCantFrame(tamanio int) (int){

	if tamanio == 0 {
		slog.Debug("Proceso con tamanio 0 — no requiere marcos")
		return 1
	}
    cantidadFrameNecesarias := int(math.Ceil(float64(tamanio) / float64(globals.ServerConfig.Page_size)))

    return cantidadFrameNecesarias
}

// asigna y verifica los marcos para el proceso
func AsignarFrame(cantPaginas int) ([]int, error) {
	globals.MutexMarcos.Lock()
	defer globals.MutexMarcos.Unlock()

	marcos := []int{}
	contador := 0

	for i := 0; i < len(globals.MarcosLibres); i++ {
		if !globals.MarcosLibres[i] { // libre
			globals.MarcosLibres[i] = true // lo marco como ocupado
			marcos = append(marcos, i)
			contador++
			if contador == cantPaginas {
				return marcos, nil // listo, tenemos lo necesario
			}
		}
	}

	return nil, fmt.Errorf("no hay marcos suficientes para alojar %d paginas", cantPaginas)
}

func LiberarFramesBitmap(tabla []*globals.EntradaPagina) {
	for _, entrada := range tabla {
		if entrada == nil {
			continue
		}

		if entrada.Subtabla != nil {
			LiberarFramesBitmap(entrada.Subtabla)
			continue
		}

		if entrada.Presente && entrada.Marco >= 0 {
			globals.MarcosLibres[entrada.Marco] = false //se marca como libre
		}
	}
}

func CrearTablaJerarquica(cantNiveles, entradasPorNivel int) (globals.TablaPaginas){
	tabla := make(globals.TablaPaginas, entradasPorNivel)

	if cantNiveles > 1 {
		for i := 0; i < entradasPorNivel; i++ {
			tabla[i] = &globals.EntradaPagina{
				Subtabla: CrearTablaJerarquica(cantNiveles -1, entradasPorNivel),
			}
		}
	} else {
		// Último nivel: inicializar sin subtabla
		for i := 0; i < globals.ServerConfig.Entries_per_page; i++ {
			tabla[i] = &globals.EntradaPagina{
				Marco:    -1, // sin asignar aun
				Presente: false,
			}
		}
	}
	return tabla
}

func AccederTablaPagina(pid int, entradas []int) (*globals.EntradaPagina, error) {
	globals.MutexProcesos.RLock()
	proceso, ok := globals.Procesos[pid]
	globals.MutexProcesos.RUnlock()
	if !ok {
		return nil, fmt.Errorf("PID %d no existe", pid)
	}

	actual := proceso.TablaPaginas
	var entrada *globals.EntradaPagina

	for i, indice := range entradas {
		if indice < 0 || indice >= len(actual) {
			return nil, fmt.Errorf("indice %d fuera de rango en nivel %d", indice, i+1)
		}

		entrada = actual[indice]
		if entrada == nil {
			return nil, fmt.Errorf("entrada no inicializada en nivel %d", i+1)
		}

		// conteo de acceso + retardo por cada nivel
		globals.MutexProcesos.Lock()
		proceso.Metricas.AccesosATablaPaginas++
		globals.MutexProcesos.Unlock()
		time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Memory_delay))

		slog.Debug(fmt.Sprintf("PID: %d - Acceso tabla - Nivel %d - Entrada %d", pid, i+1, indice))

		// Si no es el Ultimo nivel, seguir recorriendo
		if i < len(entradas)-1 {
			if entrada.Subtabla == nil {
				return nil, fmt.Errorf("subtabla vacia en nivel %d", i+1)
			}
			actual = entrada.Subtabla
		}
	}

	return entrada, nil
}

func EspacioDisponible(tamanio int) bool {
    frameNecesarias := CalcularCantFrame(tamanio)
    if frameNecesarias == 0 {
		slog.Debug("Proceso con tamanio 0 — no requiere marcos")
		return true
	}

    libres := 0

	globals.MutexMarcos.Lock()
	defer globals.MutexMarcos.Unlock()

    for _, ocupado := range globals.MarcosLibres {
        if !ocupado { // si esta libre
            libres++
            if libres >= frameNecesarias {
				slog.Debug("hay espacio")
                return true // alcanza con los disponibles
            }
        }
    }
	slog.Debug("no hay marcos libres para asignar al proceso")
    return false // no hay suficientes
}
