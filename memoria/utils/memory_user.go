package utils

import (
	//"fmt"
	"memoria/globals"

    "math"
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

func CalcularCantFrame(tamanio int) (int){
    cantidadFrameNecesarias := int(math.Ceil(float64(tamanio) / float64(globals.ServerConfig.Page_size)))
    return cantidadFrameNecesarias
}

/* func LiberarMarco(marco int) {
	globals.MutexMarcos.Lock()
	defer globals.MutexMarcos.Unlock()

	globals.MarcosLibres = append(globals.MarcosLibres, marco)
} */
func LiberarMarcosBitmap(tabla []*globals.EntradaPagina) {
	for _, entrada := range tabla {
		if entrada == nil {
			continue
		}

		if entrada.Subtabla != nil {
			LiberarMarcosBitmap(entrada.Subtabla)
			continue
		}

		if entrada.Presente && entrada.Marco >= 0 {
			globals.MarcosLibres[entrada.Marco] = false //se marca como libre
		}
	}
}
