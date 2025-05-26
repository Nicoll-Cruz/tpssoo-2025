package main
/* 
import (
	"encoding/json"
	"net/http"
)

func main() {
	http.HandleFunc("/instruccion", func(w http.ResponseWriter, r *http.Request) {
		pc := r.URL.Query().Get("pc")
		println("➡️ Pedido recibido - PC:", pc)

		instruccion := "NOOP"

		switch pc {
		case "2":
			instruccion = "IO 3000" // Instrucción de IO a los 3000 ms
		case "3":
			instruccion = "EXIT" // Para cortar el ciclo en la siguiente instrucción
		}

		resp := map[string]string{
			"instruccion": instruccion,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	println("✅ Mock de Memoria escuchando en http://localhost:8002")
	http.ListenAndServe(":8002", nil)
}
 */