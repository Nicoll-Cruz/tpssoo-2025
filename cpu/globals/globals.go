package globals

type ConfigCpu struct {
	Port_cpu          int    `json:"port_cpu"`
	Ip_cpu            string `json:"ip_cpu"`
	Ip_memory         string `json:"ip_memory"`
	Port_memory       int    `json:"port_memory"`
	Ip_kernel         string `json:"ip_kernel"`
	Port_kernel       int    `json:"port_kernel"`
	Tlb_entries       int    `json:"tlb_entries"`
	Tlb_replacement   string `json:"tlb_replacement"`
	Cache_entries     int    `json:"cache_entries"`
	Cache_replacement string `json:"cache_replacement"`
	Cache_delay       int    `json:"cache_delay"`
	Log_level         string `json:"log_level"`
}

var ClientConfig *ConfigCpu

var CPUID int
// config memoria
var TAM_PAGINA int
var CANT_NIVELES int
var CANT_ENTRADAS_TABLA int

// Estructura que espera la memoria
type PedidoDeInstruccion struct {
	PID int `json:"pid"`
	PC  int `json:"pc"`
}

// Estructura que devuelve decode
type InstruccionDecodificada struct {
	Operacion       string
	Parametros      []string
	DireccionFisica int // solo para instrucciones que acceden a memoria
}

// Estructura que representa un proceso simulado para el ciclo de instrucción
type Proceso struct {
	PID int // Identificador del proceso
	PC  int // Program Counter: indica qué instrucción debe ejecutar
}

/*type PCB struct {
	PID                 int
	PC                  int
	MEyMT               [7]MetEstadoYTiempo
	EstadoActual        Estado
	Tamanio             int
	TiempoEntradaEstado int64 // Tiempo en el que entró al estado actual
}*/
