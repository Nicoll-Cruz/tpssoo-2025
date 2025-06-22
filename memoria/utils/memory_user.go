package utils

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"memoria/globals"
	"net/http"
	//"fmt"
	//"io"
	//"os"
	//"strconv"
    "math"
)

func InicializarMemoriaUsuario(){
    globals.EspacioDeMemoria = make([]byte, globals.ServerConfig.Memory_size)
}

//Inicializa los marcos [0,1,2,3,4,5,....,n]
func InicializarMemoria(){
    cantidadMarcos:= globals.ServerConfig.Memory_size / globals.ServerConfig.Page_size
    
    for i := 0; i < cantidadMarcos; i++ {
		globals.MarcosLibres = append(globals.MarcosLibres, i)
	}

}

func CrearTablaJerarquica(cantNiveles, entradasPorNivel int) globals.TablaPaginas {
	tabla := make(globals.TablaPaginas, entradasPorNivel)

	if cantNiveles > 1 {
		for i := 0; i < entradasPorNivel; i++ {
			tabla[i] = &globals.EntradaPagina{
				Presente: true, // creamos todo como presente por ahora (podés ajustar luego)
				Subtabla: CrearTablaJerarquica(cantNiveles -1, entradasPorNivel),
			}
		}
	} else {
		// Último nivel: inicializar sin subtabla
		for i := 0; i < globals.ServerConfig.Entries_per_page; i++ {
			tabla[i] = &globals.EntradaPagina{
				Presente: false,
				Marco:    -1, // sin asignar aún
			}
		}
	}

	return tabla
}

//------------Conexion con Kernel ---------

//funcion donde kernel envia json y verifica si hay espacio libre o no 
func VerificarMemoria(peticion http.ResponseWriter, solicitud *http.Request) {
    var proceso globals.EspacioMemoriaProceso

    // Decodificar el JSON recibido
    err := json.NewDecoder(solicitud.Body).Decode(&proceso)
    if err != nil {
        slog.Error("Error al decodificar solicitud de memoria:" ,"error",err.Error())
        http.Error(peticion, "Error al procesar solicitud", http.StatusBadRequest)
        return
    }

    
	//falta crear las estructuras del proceso que llegó de kernel.
    if(EspacioDisponible(proceso.TAMANIO)) {

        err := IniciarProceso(proceso)

        if err != nil {
            slog.Error("Error al crear estructura del proceso", "error",err.Error())
            http.Error(peticion, "Error interno al asignar memoria", http.StatusInternalServerError)
            return
        }

        // Simulación de respuesta de memoria disponible
        respuesta := globals.Respuesta{
            Status: "OK", // Simulación de memoria siempre disponible
        }
        // Codificar y enviar respuesta
        respJson, err := json.Marshal(respuesta)
        if err != nil {
            slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
            http.Error(peticion, "Error al generar respuesta", http.StatusInternalServerError)
            return
        }

        peticion.Header().Set("Content-Type", "application/json")
        peticion.WriteHeader(http.StatusOK)
        peticion.Write(respJson)

        // Log obligatorio 
        slog.Info(fmt.Sprintf("Creacion de Proceso: ## PID: %d - Proceso Creado - Tamanio: %d", proceso.PID, proceso.TAMANIO))
    } else{
        respuesta := globals.Respuesta{
            Status: "ERROR", // Simulación de memoria siempre disponible
        }
        // Codificar y enviar respuesta
        respJson, err := json.Marshal(respuesta)
        if err != nil {
            slog.Error("Error al codificar respuesta de memoria para PID:", "pid", proceso.PID)
            http.Error(peticion, "Error al generar respuesta", http.StatusInternalServerError)
            return
        }

        peticion.Header().Set("Content-Type", "application/json")
        peticion.WriteHeader(http.StatusOK)
        peticion.Write(respJson)

        slog.Debug("No se pudo Asignar Memoria al proceso PID:", "pid", proceso.PID)
    }
}

func EspacioDisponible(tamanio int) (bool){
    //TODO: calcular el tamaño del proceso para alojarse en memoria
    return calcularCantPaginas(tamanio) <= len(globals.MarcosLibres)
    //return true
}

func calcularCantPaginas(tamanio int) (int){
    cantidadPaginasNecesarias := int(math.Ceil(float64(tamanio) / float64(globals.ServerConfig.Page_size)))
    //Calcular la cantidad de páginas que necesita el proceso
	//pageSize := globals.ServerConfig.Page_size
	//cantPaginas := (proceso.TAMANIO + pageSize - 1) / pageSize
    return cantidadPaginasNecesarias
}


func AsignarMarco() (int, error) {
	globals.MutexMarcos.Lock()
	defer globals.MutexMarcos.Unlock()

	if len(globals.MarcosLibres) == 0 {
		return -1, fmt.Errorf("no hay marcos disponibles")
	}
	marco := globals.MarcosLibres[0]
	globals.MarcosLibres = globals.MarcosLibres[1:]
	return marco, nil
}

func LiberarMarco(marco int) {
	globals.MutexMarcos.Lock()
	defer globals.MutexMarcos.Unlock()

	globals.MarcosLibres = append(globals.MarcosLibres, marco)
}