package globals

import "sync"

type MemoriaConfig struct {
	Port_memory      int    `json:"port_memory"`
	IP_memory        int    `json:"ip_memory"`
	Memory_size      int    `json:"memory_size"`
	Page_size        int    `json:"page_size"`
	Entries_per_page int    `json:"entries_per_page"`
	Number_of_levels int    `json:"number_of_levels"`
	Memory_delay     int    `json:"memory_delay"`
	Swapfile_path    string `json:"swapfile_path"`
	Swap_delay       int    `json:"swap_delay"`
	Log_level        string `json:"log_level"`
	Dump_path        string `json:"dump_path"`
	Scripts_path     string `json:"scripts_path"`
}

var ServerConfig *MemoriaConfig

// representa el proximo espacio libre en swap
var OffsetLibreSwap int

type Respuesta struct {
	Status string `json:"status"`
}

// Struct para recibir proceso enviado por el Kernel
type EspacioMemoriaProceso struct {
	PID           int    `json:"pid"`
	TAMANIO       int    `json:"tamanio"`
	NOMBREARCHIVO string `json:"nombrearchivo"`
}

// para finalizar un proceso y liberar memoria
type SolicitudFinalizarProceso struct {
	PID     int `json:"pid"`
	TAMANIO int `json:"tamanio"`
}

// para recibir de CPU
type PedidoDeInstruccion struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}

type SolicitudMarco struct {
	PID      int   `json:"pid"`
	Entradas []int `json:"entradas"` // índices por nivel
}

type RespuestaMarco struct {
	Marco    int    `json:"marco"`
	Presente bool   `json:"presente"`
	Error    string `json:"error"`
}

// lista de procesos
var Procesos = make(map[int]*Proceso)

type Proceso struct {
	PID             int              // Identificador único del proceso
	TablaPaginas    TablaPaginas     // Tabla de páginas del proceso
	MarcosAsignados []int            // lista de marcos ocupados por este proceso
	Instrucciones   []string         // Guardamos todas las instrucciones aquí
	Estado          string           //marcar suspendido, desuspendido
	Metricas        *MetricasProceso // accesos, swap, etc.
	PaginasEnSwap   map[int]int      //llevar el control de página → offset en el archivo
}
type MetricasProceso struct {
	AccesosATablaPaginas  int // Total de accesos a entradas en la jerarquía
	CantidadInstrucciones int // Cuántas veces la CPU pidió instrucciones desde Memoria
	CantidadBajadasSwap   int //
	CantidadSubidadMP     int // Cantidad total de lecturas/escrituras exitosas
	Escrituras            int // Cantidad de escrituras en memoria
	Lecturas              int // Cantidad de lecturas
	PageFaults            int // Veces que se pidió una página no presente
}

/* type Pagina struct {
    Numero int        // Número de la página dentro del proceso
    Marco  int        // Ubicación en memoria física (-1 si está en SWAP)
    Presente bool     // Indica si está en memoria principal o en SWAP
} */

// representará el espacio de usuario de la misma, donde los procesos podrán leer y/o escribir.
var EspacioDeMemoria []byte

// esquema de memoria jerárquica
type EntradaPagina struct {
	Marco      int          // Solo en el último nivel, ubicación en memoria física (-1 si está en SWAP)
	Presente   bool         // Indica si está en memoria principal o en SWAP
	Modificado bool         // Indica si la página fue escrita (modificada) mientras estuvo cargada en la CPU
	Subtabla   TablaPaginas // Solo en niveles intermedios
}

type TablaPaginas []*EntradaPagina

// Lista para saber los marcos libres u ocupadas
var MarcosLibres []bool // lista de índices de marcos libres bitmap

// semaforos
var MutexMarcos sync.Mutex
var MutexProcesos sync.RWMutex
var MutexMemoria sync.RWMutex

// Para el acceso a espacio de usuario
type EscrituraMemoria struct {
	PID             int    `json:"pid"`
	DireccionFisica int    `json:"direccion_fisica"`
	Datos           string `json:"datos"`
}

type LecturaMemoria struct {
	PID             int `json:"pid"`
	DireccionFisica int `json:"direccion_fisica"`
	Tamanio         int `json:"tamanio"`
}

type SolicitudSuspenderProceso struct {
	PID             int    `json:"pid"`
}