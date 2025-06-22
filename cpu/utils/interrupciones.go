package utils

import (
	//"net/http"
	"cpu/globals"
)

// Función que simula consultar al Kernel si hay una interrupción para este proceso
// Por ahora devuelve siempre false
func CheckInterrupt(p globals.Proceso) bool {
	return false
}
