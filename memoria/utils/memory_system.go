package utils

import (
	//"encoding/json"
	//"net/http"
	"fmt"
	"log/slog"
	"memoria/globals"

	//"io"
	"os"
	//"strconv"
	"errors"
	"strings"
)

func RegistrarProceso(proceso *globals.Proceso) {
	globals.Procesos[proceso.PID] = proceso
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
	cantPaginas := calcularCantPaginas(proceso.TAMANIO)

	//Verificar si hay marcos suficientes disponibles y asiganarlos
	marcosAsignados, err := validarYasignarMarcos(cantPaginas)
	if err != nil {
		return err
	}

	// Crear tabla jerárquica de páginas
	tablaJerarquica := CrearTablaJerarquica(globals.ServerConfig.Number_of_levels, globals.ServerConfig.Entries_per_page)

	// Crear el proceso con toda la info necesaria
	newProceso := &globals.Proceso{
		PID:             proceso.PID,
		TablaPaginas:    tablaJerarquica,
		Instrucciones:   instrucciones,
		Estado:          "activo", //proceso suspendido o des-suspendido
		Metricas:        &globals.MetricasProceso{},
		MarcosAsignados: marcosAsignados,
		PaginasEnSwap:   make(map[int]int),
	}

	//Registrar el proceso en la memoria del sistema
	RegistrarProceso(newProceso)

	//Log de creacion de proceso
	slog.Info(fmt.Sprintf("## PID: %d - Proceso Creado - Tamanio: %d", proceso.PID, proceso.TAMANIO))

	return nil
}

// asigna y verifica los marcos para el proceso
func validarYasignarMarcos(cantPaginas int) ([]int, error) {
	if len(globals.MarcosLibres) < cantPaginas {
		return nil, fmt.Errorf("no hay marcos suficientes para alojar %d páginas", cantPaginas)
	}

	marcos := globals.MarcosLibres[:cantPaginas]
	globals.MarcosLibres = globals.MarcosLibres[cantPaginas:] // los retiro de la lista
	return marcos, nil
}

// Finalizar proceso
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
}

//Leer Memoria
func leerMemoria(pid int, direccionFisica int, tamanio int) ([]byte, error) {
	proceso, existe := globals.Procesos[pid]
	if !existe {
		return nil, fmt.Errorf("proceso PID %d no existe", pid)
	}

	pageSize := globals.ServerConfig.Page_size
	memoria := globals.EspacioDeMemoria

	//Validación de rangos
	if direccionFisica < 0 || tamanio <= 0 {
		return nil, fmt.Errorf("dirección o cantidad inválida")
	}
	if (direccionFisica + tamanio) > len(memoria) {
		return nil, fmt.Errorf("lectura excede tamaño de memoria")
	}

	//Validar que no cruza el límite de la página
	paginaInicio := direccionFisica / pageSize
	paginaFin := (direccionFisica + tamanio - 1) / pageSize
	if paginaInicio != paginaFin {
		return nil, fmt.Errorf("la lectura cruza el límite de una página")
	}

	//Realizar lectura
	datos := memoria[direccionFisica : (direccionFisica + tamanio)]

	//Actualizar métricas
	proceso.Metricas.Lecturas += tamanio

	return datos, nil
}

//Escribir Memoria
func escribirMemoria(pid int, direccionFisica int, datos []byte) error {
	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("proceso PID %d no existe", pid)
	}

	pageSize := globals.ServerConfig.Page_size
	memoria := globals.EspacioDeMemoria
	

	//Validar rango general
	if (direccionFisica < 0) || len(datos) == 0 {
		return fmt.Errorf("dirección o cantidad inválida")
	}
	if (direccionFisica + len(datos)) > len(memoria) {
		return fmt.Errorf("la escritura excede el tamaño de memoria")
	}

	//Validar que no cruce de página
	paginaInicio := direccionFisica / pageSize
	paginaFin := (direccionFisica + len(datos) - 1) / pageSize
	if paginaInicio != paginaFin {
		return fmt.Errorf("la escritura cruza el límite de una página")
	}

	//Escribir en memoria
	copy(memoria[direccionFisica: (direccionFisica + len(datos))], datos)

	//Actualizar métricas
	proceso.Metricas.Escrituras += len(datos)

	return nil
}

