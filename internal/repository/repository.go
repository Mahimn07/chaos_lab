package repository

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/chaos-lab/chaos-lab/internal/domain"
)

type UserRepository interface {
	UpsertDevUser(ctx context.Context, id uuid.UUID, email string, apiTokenHash []byte) (domain.User, error)
	GetByTokenHash(ctx context.Context, tokenHash []byte) (domain.User, error)
}

type ProjectRepository interface {
	Create(ctx context.Context, project domain.Project) (domain.Project, error)
	ListByOwner(ctx context.Context, ownerUserID uuid.UUID) ([]domain.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Project, error)
}

type TargetRepository interface {
	Create(ctx context.Context, target domain.Target) (domain.Target, error)
	ListByOwner(ctx context.Context, ownerUserID uuid.UUID, projectID *uuid.UUID) ([]domain.Target, error)
	GetByID(ctx context.Context, id uuid.UUID) (domain.Target, error)
	UpdateHealth(ctx context.Context, id uuid.UUID, status domain.HealthStatus, checkedAt time.Time) error
}

type ServiceRepository interface {
	Create(ctx context.Context, svc domain.TargetService) (domain.TargetService, error)
	ListByTarget(ctx context.Context, targetID uuid.UUID) ([]domain.TargetService, error)
	UpdateHealth(ctx context.Context, id uuid.UUID, status domain.HealthStatus, checkedAt time.Time) error
}

type AuditRepository interface {
	Record(ctx context.Context, event domain.AuditEvent) error
	ListByProject(ctx context.Context, projectID uuid.UUID, limit int) ([]domain.AuditEvent, error)
}
