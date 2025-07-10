package utils

import (
	"encoding/json"
	"net/http"
	"fmt"
	"log/slog"
	"memoria/globals"

	"os"
	"strconv"
	"errors"
	"strings"
)

func IniciarServer(port int, mux *http.ServeMux) {
	err := http.ListenAndServe(":"+strconv.Itoa(port), mux) // Levantamos el servidor.
	if err != nil {
		slog.Error("Error al Iniciar Servidor" + err.Error())
		return
	}
}

func IniciarConfiguracion(filePath string) *globals.MemoriaConfig {
	var config *globals.MemoriaConfig
	configFile, err := os.Open(filePath) // Abrimos el .json y lo guardamos en la variable "configFile".

	if err != nil {
		fmt.Println(err.Error())
	}
	defer configFile.Close() // Cerramos el archivo y liberamos los recursos.

	jsonParser := json.NewDecoder(configFile) // Leemos y decodificamos datos .json.
	jsonParser.Decode(&config)                // Decodifica y convierte los datos leidos del .json en la estructura definida para el manejo de configs.

	return config
}


func RegistrarProceso(proceso *globals.Proceso) {
	globals.Procesos[proceso.PID] = proceso
}

func ObtenerProceso(pid int) (*globals.Proceso, bool) {
	proceso, existe := globals.Procesos[pid]
	return proceso, existe
}

// -------------------comunicacion CPU
func BuscarInstruccion(pid int, pc int) (string, error) {
	proceso, existe := globals.Procesos[pid]
	if !existe {
		return "", fmt.Errorf("Proceso PID %d no encontrado", pid)
	}

	if pc < len(proceso.Instrucciones) {
		return proceso.Instrucciones[pc], nil
	}

	return "", errors.New("No hay mas instrucciones disponibles")
}

// Iniciar proceso
func IniciarProceso(proceso globals.EspacioMemoriaProceso) error {
	//Leer el pseudocódigo desde el archivo
	instrucciones, err := CargarPseudocodigo(proceso.PID, proceso.NOMBREARCHIVO)
	if err != nil {
		return fmt.Errorf("Error al cargar pseudocodigo para PID %d: %v", proceso.PID, err)
	}

	//Calcular la cantidad de páginas que necesita el proceso
	cantPaginas := CalcularCantFrame(proceso.TAMANIO)

	//Verificar si hay marcos suficientes disponibles y asiganarlos
	marcosAsignados, err := AsignarMarcos(cantPaginas)
	if err != nil {
		return fmt.Errorf("Error al asignar marcos para PID %d: %v", proceso.PID, err)
	}

	// Crear tabla jerárquica de páginas
	tablaJerarquica := CrearTablaJerarquica(globals.ServerConfig.Number_of_levels, globals.ServerConfig.Entries_per_page)

	// Crear el proceso con toda la info necesaria
	newProceso := &globals.Proceso{
		PID:             proceso.PID,
		TablaPaginas:    tablaJerarquica,
		Instrucciones:   instrucciones,
		Metricas:        &globals.MetricasProceso{},
		MarcosAsignados: marcosAsignados,
		Estado:          "activo", //proceso suspendido o des-suspendido
		PaginasEnSwap:   make(map[int]int), //usarlo para buscarlo en la swap
	}

	//Registrar el proceso en la memoria del sistema
	RegistrarProceso(newProceso)

	//Log de creacion de proceso
	slog.Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamanio: %d", proceso.PID, proceso.TAMANIO))

	return nil
}

//Leemos las instrucciones y las cargamos a un slide de string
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
func AsignarMarcos(cantPaginas int) ([]int, error) {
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

/* // Finalizar proceso
func FinalizarProceso(pid int) error {
	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("no se encontró el proceso con PID %d", pid)
	}

	//Liberamos todos los marcos
	for _, pagina := range proceso.TablaPaginas {
		if pagina.Presente && pagina.Marco >= 0 {
			// Volvemos a poner ese marco como libre
			globals.MarcosLibres = append(globals.MarcosLibres, pagina.Marco)
		}
	}

	slog.Info(fmt.Sprintf(
		"## PID: %d - Proceso Destruido - Métricas - Acc.T.Pag: %d; Inst.Sol.: %d; SWAP: %d; Mem.Prin.: %d; Lec.Mem.: %d; Esc.Mem.: %d",
		proceso.PID,
		proceso.Metricas.AccesosATablaPaginas,
		proceso.Metricas.CantidadInstrucciones,
		proceso.Metricas.CantidadBajadasSwap,
		proceso.Metricas.CantidadSubidadMP,
		proceso.Metricas.Lecturas,
		proceso.Metricas.Escrituras,
	))

	// Eliminar el proceso del mapa
	delete(globals.Procesos, pid)
	return nil
} */

func EliminarProceso(pid int) error {
	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("no se encontró el proceso con PID %d", pid)
	}

	//Liberar los marcos ocupados por el proceso
	LiberarMarcosBitmap(proceso.TablaPaginas)

	slog.Info(fmt.Sprintf(
		"## PID: %d - Proceso Destruido - Métricas - Acc.T.Pag: %d; Inst.Sol.: %d; SWAP: %d; Mem.Prin.: %d; Lec.Mem.: %d; Esc.Mem.: %d",
		proceso.PID,
		proceso.Metricas.AccesosATablaPaginas,
		proceso.Metricas.CantidadInstrucciones,
		proceso.Metricas.CantidadBajadasSwap,
		proceso.Metricas.CantidadSubidadMP,
		proceso.Metricas.Lecturas,
		proceso.Metricas.Escrituras,
	))

	// Eliminar el proceso del mapa
	delete(globals.Procesos, pid)
	return nil
}