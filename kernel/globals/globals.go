package globals

type ConfigKernel struct {
	Ip_memory          string `json:"ip_memory"`
	Port_memory        int    `json:"port_memory"`
	Sheduler_algorithm string `json:"sheduler_algorithm"`
	New_algorithm      string `json:"new_algorithm"`
	Alpha              int    `json:"alpha"`
	Suspension_time    int    `json:"suspension_time"`
	Log_level          string `json:"log_level"`
	Port_kernel        int    `json:"port_kernel"`
	Mensaje			   string `json:"mensaje"`
}

var ServerConfig *ConfigKernel
