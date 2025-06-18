package globals

type MemoriaConfig struct {
	Port_memory      int    `json:"port_memory"` 
	Memory_size      int    `json:"memory_size"`
	Page_size        int    `json:"page_size"`
	Entries_per_page int    `json:"entries_per_page"`
	Number_of_levels int    `json:"number_of_levels"`
	Memory_delay     int    `json:"memory_delay"`
	Swapfile_path    string `json:"swapfile_path"`
	Swap_delay       int    `json:"swap_delay"`
	Log_level        string `json:"log_level"`
	Dump_path        string `json:"dump_path"`	
	Scripts_path 	 string `json:"scripts_path"`
}

var ServerConfig *MemoriaConfig

type Respuesta struct{
	Status string `json:"status"`
}

//Struct para recibir proceso enviado por el Kernel
type EspacioMemoriaProceso struct{
	PID int `json:"pid"`
	TAMANIO int `json:"tamanio"`
	NOMBREARCHIVO string `json:"nombrearchivo"`
}

//para recibir de CPU
type PedidoDeInstruccion struct{
	PID int `json:"pid"`
	PC int `json:"pc"` 
}

//lista de procesos
var Procesos = make(map[int]*Proceso)

type Proceso struct {
    PID         int            // Identificador único del proceso
    TablaPaginas  []Pagina      // Tabla de páginas del proceso
    MemoriaUsada  []byte        // Segmento en memoria principal asignado
    Instrucciones []string 	// Guardamos todas las instrucciones aquí
}

type Pagina struct {
    Numero int        // Número de la página dentro del proceso
    Marco  int        // Ubicación en memoria física (-1 si está en SWAP)
    Presente bool     // Indica si está en memoria principal o en SWAP
}

// representará el espacio de usuario de la misma, donde los procesos podrán leer y/o escribir.
var EspacioDeMemoria []byte


//esquema de memoria jerárquica
type EntradaPagina struct {
	Presente  bool
	Marco     int           // Solo en el último nivel
	Subtabla  TablaPaginas  // Solo en niveles intermedios
}

type TablaPaginas []*EntradaPagina

