package webhook

import (
	"encoding/json"
	"fmt"
	"log"
	"modulo/internal/webhook/models"

	"net/http"
)

func (h *HandlerWebHook) NotifyChangesVitals(w http.ResponseWriter, r *http.Request) {
	var data models.WebHookVitals
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		log.Println("Error al obtener json", err)
	}
	DataIncident, err := h.service.ServiceNotifyChangesVitals(data.Record.Id_incidencia_vital)
	fmt.Print(DataIncident, err)
	w.WriteHeader(200)
}
