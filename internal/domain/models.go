package domain

import (
	"time"

	"github.com/google/uuid"
)

// Principal represents the authenticated caller attached to request contexts.
type Principal struct {
	UserID uuid.UUID
	Email  string
}

type User struct {
	ID           uuid.UUID
	Email        string
	APITokenHash []byte
	CreatedAt    time.Time
}

type Environment string

const (
	EnvLocal   Environment = "local"
	EnvTest    Environment = "test"
	EnvStaging Environment = "staging"
)

func (e Environment) Valid() bool {
	return e == EnvLocal || e == EnvTest || e == EnvStaging
}

type IntegrationMode string

const (
	IntegrationDockerCompose IntegrationMode = "docker_compose"
	IntegrationDirectURL     IntegrationMode = "direct_url"
	IntegrationHealthOnly    IntegrationMode = "health_only"
)

func (m IntegrationMode) ValidForTarget() bool {
	return m == IntegrationDockerCompose || m == IntegrationDirectURL
}

func (m IntegrationMode) ValidForService() bool {
	return m == IntegrationDockerCompose || m == IntegrationDirectURL || m == IntegrationHealthOnly
}

type ServiceType string

const (
	ServiceAPI      ServiceType = "api"
	ServiceDatabase ServiceType = "database"
	ServiceCache    ServiceType = "cache"
	ServicePayment  ServiceType = "payment"
	ServiceOther    ServiceType = "other"
)

func (t ServiceType) Valid() bool {
	switch t {
	case ServiceAPI, ServiceDatabase, ServiceCache, ServicePayment, ServiceOther:
		return true
	default:
		return false
	}
}

type Protocol string

const (
	ProtocolHTTP  Protocol = "http"
	ProtocolHTTPS Protocol = "https"
	ProtocolTCP   Protocol = "tcp"
)

func (p Protocol) Valid() bool {
	return p == ProtocolHTTP || p == ProtocolHTTPS || p == ProtocolTCP
}

type HealthStatus string

const (
	HealthUnknown   HealthStatus = "unknown"
	HealthHealthy   HealthStatus = "healthy"
	HealthDegraded  HealthStatus = "degraded"
	HealthUnhealthy HealthStatus = "unhealthy"
)

type Project struct {
	ID          uuid.UUID
	OwnerUserID uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Target struct {
	ID               uuid.UUID
	ProjectID        uuid.UUID
	Name             string
	Environment      Environment
	IntegrationMode  IntegrationMode
	BaseURL          string
	HealthPath       string
	Description      string
	LastHealthStatus HealthStatus
	LastCheckedAt    *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type TargetService struct {
	ID               uuid.UUID
	TargetID         uuid.UUID
	Name             string
	ServiceType      ServiceType
	Protocol         Protocol
	Host             string
	Port             int
	HealthPath       string
	IntegrationMode  IntegrationMode
	Capabilities     map[string]any
	LastHealthStatus HealthStatus
	LastCheckedAt    *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type ProbeResult struct {
	ServiceID  *uuid.UUID
	Name       string
	Protocol   string
	Status     HealthStatus
	CheckType  string
	Endpoint   string
	StatusCode int
	LatencyMS  int64
	Message    string
}

type TargetHealthReport struct {
	TargetID      uuid.UUID
	OverallStatus HealthStatus
	CheckedAt     time.Time
	TargetProbe   ProbeResult
	Services      []ProbeResult
}

type AuditOutcome string

const (
	AuditAllowed AuditOutcome = "allowed"
	AuditDenied  AuditOutcome = "denied"
	AuditFailed  AuditOutcome = "failed"
)

type AuditEvent struct {
	ID           uuid.UUID
	ProjectID    uuid.UUID
	ActorUserID  *uuid.UUID
	Action       string
	ResourceType string
	ResourceID   *uuid.UUID
	Outcome      AuditOutcome
	RequestID    string
	Metadata     map[string]any
	CreatedAt    time.Time
}
