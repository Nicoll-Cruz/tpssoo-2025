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
    cantidadFrameNecesarias := int(math.Ceil(float64(tamanio) / float64(globals.ServerConfig.Page_size)))
    return cantidadFrameNecesarias
}

/* func AsignarMarco() (int, error) {
	globals.MutexMarcos.Lock()
	defer globals.MutexMarcos.Unlock()

	if len(globals.MarcosLibres) == 0 {
		return -1, fmt.Errorf("no hay marcos disponibles")
	}
	marco := globals.MarcosLibres[0]
	globals.MarcosLibres = globals.MarcosLibres[1:]
	return marco, nil
} */
// asigna y verifica los marcos para el proceso
func AsignarFrame(cantPaginas int) ([]int, error) {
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

	return nil, fmt.Errorf("no hay marcos suficientes para alojar %d páginas", cantPaginas)
}

/* func LiberarMarco(marco int) {
	globals.MutexMarcos.Lock()
	defer globals.MutexMarcos.Unlock()

	globals.MarcosLibres = append(globals.MarcosLibres, marco)
} */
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
				Marco:    -1, // sin asignar aún
				Presente: false,
			}
		}
	}
	return tabla
}

func AccederJerarquia(pid int, entradas []int) (*globals.EntradaPagina, error) {
	proceso, ok := globals.Procesos[pid]
	if !ok {
		return nil, fmt.Errorf("PID %d no existe", pid)
	}

	actual := proceso.TablaPaginas
	var entrada *globals.EntradaPagina

	for i, indice := range entradas {
		if indice < 0 || indice >= len(actual) {
			return nil, fmt.Errorf("Índice %d fuera de rango en nivel %d", indice, i+1)
		}

		entrada = actual[indice]
		if entrada == nil {
			return nil, fmt.Errorf("Entrada no inicializada en nivel %d", i+1)
		}

		// conteo de acceso + retardo por cada nivel
		proceso.Metricas.AccesosATablaPaginas++
		time.Sleep(time.Millisecond * time.Duration(globals.ServerConfig.Memory_delay))

		slog.Debug(fmt.Sprintf("PID: %d - Acceso tabla - Nivel %d - Entrada %d", pid, i+1, indice))

		// Si no es el último nivel, seguir recorriendo
		if i < len(entradas)-1 {
			if entrada.Subtabla == nil {
				return nil, fmt.Errorf("Subtabla vacía en nivel %d", i+1)
			}
			actual = entrada.Subtabla
		}
	}

	return entrada, nil
}

func EspacioDisponible(tamanio int) bool {
    frameNecesarias := CalcularCantFrame(tamanio)
    
    libres := 0

    for _, ocupado := range globals.MarcosLibres {
        if !ocupado { // si está libre
            libres++
            if libres >= frameNecesarias {
                return true // alcanza con los disponibles
            }
        }
    }

    return false // no hay suficientes
}
