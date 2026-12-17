package student

import (
	"context"

	"edu.unap.comedor/internal/domain/entities"
	"edu.unap.comedor/internal/domain/repository"
)

// Service contains student lookup use cases.
type Service struct{ students repository.StudentRepository }

// NewService creates the student application service.
func NewService(students repository.StudentRepository) *Service {
	return &Service{students: students}
}

// SearchByIdentifier finds a student by DNI or university code.
func (s *Service) SearchByIdentifier(ctx context.Context, identifier string) (entities.Student, error) {
	return s.students.FindByIdentifier(ctx, identifier)
}
