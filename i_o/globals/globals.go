package globals

type ConfigIO struct {
	Ip_kernel   string `json:"ip_kernel"`
	Port_kernel int    `json:"port_kernel"`
	Port_io     string `json:"port_io"`
	Log_level   string `json:"log_level"`
	Mensaje     string `json:"mensaje"`
}


var ClientConfig *ConfigIO