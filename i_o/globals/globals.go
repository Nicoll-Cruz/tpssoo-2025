package globals

type ConfigIO struct {
	Ip_kernel   string `json:"ip_kernel"`
	Port_kernel int    `json:"port_kernel"`
	Ip_io		string `json:"ip_io"`
	Port_io     int `json:"port_io"`
	Log_level   string `json:"log_level"`
	Mensaje     string `json:"mensaje"`
}


var ClientConfig *ConfigIO

type MensajeIO struct {
	Mensaje string `json:"mensaje"`
}

type PaqueteIO struct {
	PID      int `json:"pid"`
    TiempoIO int    `json:"tiempo_io"`

}
