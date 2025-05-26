package main
/* 
import (
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/io", func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			PID    int `json:"pid"`
			Tiempo int `json:"tiempo"`
		}

		err := json.NewDecoder(r.Body).Decode(&payload)
		if err != nil {
			http.Error(w, "Error al parsear JSON", http.StatusBadRequest)
			return
		}

		fmt.Printf("📥 Syscall IO recibida del proceso %d: %d ms\n", payload.PID, payload.Tiempo)
		w.WriteHeader(http.StatusOK)
	})

	fmt.Println("✅ Mock del Kernel escuchando en http://localhost:8001")
	http.ListenAndServe(":8001", nil)
}
 */