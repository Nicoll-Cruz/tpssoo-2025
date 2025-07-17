package utils

import (
	//"bytes"
	"cpu/globals"
	"encoding/json"
	"fmt"
	"general"
	"log/slog"
	//"net/http"
	//"strconv"
)

// configsque me envia memoria
func SolicitarConfiguracionMemoria() error {
	respBody, err := general.EnviarMensaje(globals.ClientConfig.Ip_memory, globals.ClientConfig.Port_memory, []byte("solicito configuracion de memoria"), "/configMemoria")
	if err != nil {
		slog.Info("Error al enviar mensaje a Memoria:", "Error", err.Error())
		return err
	}

	var configTmp struct {
		TAM_PAGINA          int `json:"tam_pagina"`
		CANT_NIVELES        int `json:"cant_niveles"`
		CANT_ENTRADAS_TABLA int `json:"cant_entredas_tabla"`
	}

	if err := json.Unmarshal(respBody, &configTmp); err != nil {
		slog.Info("Error al decodificar respuesta de Memoria:", "Error", err.Error())
		return err
	}

	//Asignamos directamente a las variables globales
	globals.TAM_PAGINA = configTmp.TAM_PAGINA
	globals.CANT_ENTRADAS_TABLA = configTmp.CANT_ENTRADAS_TABLA
	globals.CANT_NIVELES = configTmp.CANT_NIVELES

	slog.Info(fmt.Sprintf("Handshake completo - Tamanio Pagina: %d bytes - Entradas por tabla: %d",
		globals.TAM_PAGINA, globals.CANT_ENTRADAS_TABLA))

	return nil
}

//PEDIR A MEMORIA LECTURA DE DL - MEMORIA TIENE QUE DEVOLVER UN ARRAYS DE BYTES, la respuesta de la Lextura traducir a STRING

//MANDA A MEMORIA
/* type LecturaMemoria struct {
    PID             int json:"pid"
    DireccionFisica int json:"direccion_fisica"
    Tamanio         int json:"tamanio"
} */

/* type EscrituraMemoria struct {
    PID             int    json:"pid"
    DireccionFisica int    json:"direccion_fisica"
    Datos           string json:"datos"
} */
// Lee un valor entero desde la dirección lógica (con caché)
func LeerDeMemoria(pid int, dirLog int, tam int) []byte {
	// Paso 1: traducir dirección lógica a física
	dirFisica, err := TraducirDireccionLogica(pid, dirLog)
	if err != nil {
		slog.Error("Error al traducir dirección lógica", "PID", pid, "dirLog", dirLog, "error", err)
		return nil
	}

	// Paso 2: calcular número de página y desplazamiento
	pageSize := globals.TAM_PAGINA
	numPagina := dirFisica / pageSize
	desplazamiento := dirFisica % pageSize

	// Paso 3: leer la página desde caché (o memoria si no está)
	pagina := LeerPagina(pid, numPagina, dirFisica, tam)

	// Paso 4: obtener el valor
	if desplazamiento >= len(pagina) {
		slog.Warn("Desplazamiento fuera de rango", "desplazamiento", desplazamiento)
		return nil
	}
	valor := int(pagina[desplazamiento])

	// Paso 5: loguear
	slog.Info(fmt.Sprintf("PID: %d - Acción: LEER - Dirección Física: %d - Valor: %d", pid, dirFisica, valor))

	return pagina
}

// Escribe un valor entero en la dirección lógica (con caché)
func EscribirEnMemoria(pid int, dirLog int, valor int) {
	// Paso 1: traducir dirección lógica a física
	dirFisica, err := TraducirDireccionLogica(pid, dirLog)
	if err != nil {
		slog.Error("Error al traducir dirección lógica", "PID", pid, "dirLog", dirLog, "error", err)
		return
	}

	// Paso 2: calcular número de página y desplazamiento
	pageSize := globals.TAM_PAGINA
	numPagina := dirFisica / pageSize
	desplazamiento := dirFisica % pageSize

	// Paso 3: obtener página desde caché (o traerla desde memoria si no está)
	pagina := LeerPagina(pid, numPagina, dirFisica, valor)

	// Paso 4: escribir en el desplazamiento
	if desplazamiento >= len(pagina) {
		slog.Warn("Desplazamiento fuera de rango en escritura", "desplazamiento", desplazamiento)
		return
	}
	pagina[desplazamiento] = byte(valor)

	// Paso 5: guardar página modificada en caché
	EscribirPagina(pid, numPagina, pagina)

	// Paso 6: loguear
	slog.Info(fmt.Sprintf("PID: %d - Acción: ESCRIBIR - Dirección Física: %d - Valor: %d", pid, dirFisica, valor))
}
