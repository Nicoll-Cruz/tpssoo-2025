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

type Mensaje struct {
	Mensaje string `json:"mensaje"`
}

type Paquete struct {
	Valores []string `json:"valores"`
}
 type Respuesta struct{
	Status string `json:"status"`
 }
 
//Struct para recibir proceso enviado por el Kernel
type EspacioMemoriaProceso struct{
	PID int `json:"pid"`
	TAMANIO int `json:"tamanio"`
	NOMBREARCHIVO string `json:"nombrearchivo"`
}

type PedidoDeInstruccion struct{
	PID int `json:"pid"`
	PC int `json:"pc"` 
}