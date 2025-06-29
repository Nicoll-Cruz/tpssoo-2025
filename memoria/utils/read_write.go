package utils

import (
	"fmt"
	"log/slog"
	"memoria/globals"
)

func InicializarMemoriaUsuario(){
    globals.EspacioDeMemoria = make([]byte, globals.ServerConfig.Memory_size)
	
}

//Leer Memoria
func LeerMemoria(pid int, direccionFisica int, tamanio int) ([]byte, error) {
	proceso, existe := globals.Procesos[pid]
	
	if !existe {
		return nil, fmt.Errorf("proceso PID %d no existe", pid)
	}

	pageSize := globals.ServerConfig.Page_size
	memoria := globals.EspacioDeMemoria

	//Validacion de rangos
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
func EscribirMemoria(pid int, direccionFisica int, datos string) error {
	proceso, existe := globals.Procesos[pid]
	if !existe {
		return fmt.Errorf("proceso PID %d no encontrado")
	}

	//pageSize := globals.ServerConfig.Page_size
	memoriaUsuario := globals.EspacioDeMemoria
	//retardo := globals.ServerConfig.Retardo_memoria

	bytesDatos := []byte(datos)
	tamanioDatos := len(bytesDatos)

	// Retardo de acceso
	//time.Sleep(time.Millisecond * time.Duration(retardo))

	// Validar que no se salga del rango de memoria
	if (direccionFisica + tamanioDatos ) > len(memoriaUsuario) {
		return fmt.Errorf("la escritura excede el limite de memoria")
	}

	/*
	// Validar limite de pagina 
	paginaInicio := direccionFisica / pageSize
	paginaFin := (direccionFisica + tamanioDatos - 1) / pageSize
	if paginaInicio != paginaFin {
		return fmt.Errorf("la escritura esta el limite de una pagina")
	}*/

	// Escribir en memoria
	copy(memoriaUsuario[direccionFisica:], bytesDatos)

	// Actualizar metrica
	proceso.Metricas.Escrituras += tamanioDatos

	slog.Info(fmt.Sprintf(
		"## PID: %d - Escritura - Dir. Física: %d - Tamaño: %d",
		pid,
		direccionFisica,
		tamanioDatos,
	))
	
	return nil
}

