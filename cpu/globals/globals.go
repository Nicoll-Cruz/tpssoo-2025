package globals

type ConfigCpu struct {
	Port_cpu          int    `json:"port_cpu"`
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
	Mensaje           string `json:"mensaje"`
}

var ClientConfig *ConfigCpu

// Estructura que representa un proceso simulado para el ciclo de instrucción
type Proceso struct {
	PID int // Identificador del proceso
	PC  int // Program Counter: indica qué instrucción debe ejecutar
}
