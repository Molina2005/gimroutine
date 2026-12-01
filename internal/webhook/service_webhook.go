package webhook

import (
	"modulo/internal/webhook/models"
)

type ServiceWebHook struct {
	repo *RepoWebHook
}

func NewService(s *RepoWebHook) *ServiceWebHook {
	return &ServiceWebHook{repo: s}
}

func (s *ServiceWebHook) ServiceNotifyChangesVitals(id int) ([]models.ReturnVitalsIncidents, error) {
	return s.repo.GetIEventInformation(id)
}
