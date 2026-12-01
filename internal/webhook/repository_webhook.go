package webhook

import (
	"context"
	"modulo/internal/webhook/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RepoWebHook struct {
	db *pgxpool.Pool
}

func NewRepository(r *pgxpool.Pool) *RepoWebHook {
	return &RepoWebHook{db: r}
}

// Consulta obtener datos reales segun el evento
func (r *RepoWebHook) GetIEventInformation(id int) ([]models.ReturnVitalsIncidents, error) {
	ctx := context.Background()
	query := `SELECT ps.nombre AS punto_servicio , u.nombre AS tecnico, iv.incidencia, iv.equipo, iv.descripcion, iv.oc, 
	iv.pendientes, iv.fecha_registro, iv.fecha_ejecucion,ei.nombre AS estado_incidencia 
	FROM incidencias_vitales iv
	JOIN puntos_servicios ps ON ps.id_punto_servicio = iv.id_punto_servicio
	JOIN usuarios u ON u.id_usuarios = iv.id_usuarios
	JOIN status_incidencias ei ON ei.id_status_incidencia = iv.id_status_incidencia
	WHERE iv.id_incidencia_vital = $1`
	data, err := r.db.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	var DataIncident []models.ReturnVitalsIncidents
	for data.Next() {
		var modelsVitalIncidents models.ReturnVitalsIncidents
		if err := data.Scan(&modelsVitalIncidents.Id_punto_servicio, &modelsVitalIncidents.Id_usuarios,
			&modelsVitalIncidents.Incidencia, &modelsVitalIncidents.Equipo, &modelsVitalIncidents.Descripcion,
			&modelsVitalIncidents.Oc, &modelsVitalIncidents.Pendientes, &modelsVitalIncidents.Fecha_registro, &modelsVitalIncidents.Fecha_ejecucion,
			&modelsVitalIncidents.Id_status_incidencia,
		); err != nil {
			return nil, err
		}
		DataIncident = append(DataIncident, modelsVitalIncidents)
	}
	return DataIncident, nil
}
