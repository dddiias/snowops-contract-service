package model

import (
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	UserRoleAkimatAdmin     UserRole = "AKIMAT_ADMIN"
	UserRoleKguAdmin        UserRole = "KGU_ADMIN"
	UserRoleTooAdmin        UserRole = "TOO_ADMIN"
	UserRoleContractorAdmin UserRole = "CONTRACTOR_ADMIN"
	UserRoleDriver          UserRole = "DRIVER"
)

type WorkType string

const (
	WorkTypeRoad     WorkType = "road"
	WorkTypeSidewalk WorkType = "sidewalk"
	WorkTypeYard     WorkType = "yard"
)

type Contract struct {
	ID              uuid.UUID  `json:"id"`
	ContractorID    uuid.UUID  `json:"contractor_id"`
	CreatedByOrgID  uuid.UUID  `json:"created_by_org_id"`
	Name            string     `json:"name"`
	WorkType        WorkType   `json:"work_type"`
	PricePerM3      float64    `json:"price_per_m3"`
	BudgetTotal     float64    `json:"budget_total"`
	MinimalVolumeM3 float64    `json:"minimal_volume_m3"`
	StartAt         time.Time  `json:"start_at"`
	EndAt           time.Time  `json:"end_at"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`

	// Relations
	ContractorOrg  *OrganizationLookup `json:"contractor,omitempty"`
	CreatedByOrg   *OrganizationLookup `json:"created_by_org,omitempty"`
	Usage          *ContractUsage      `json:"usage,omitempty"`
	UIStatus       ContractUIStatus    `json:"ui_status"`
	Result         ContractResult      `json:"result"`
	PayableAmount  float64             `json:"payable_amount"`
	BudgetExceeded bool                `json:"budget_exceeded"`
	VolumeProgress float64             `json:"volume_progress"`
}

type ContractUsage struct {
	ID            uuid.UUID `json:"id"`
	ContractID    uuid.UUID `json:"contract_id"`
	TotalVolumeM3 float64   `json:"total_volume_m3"`
	TotalCost     float64   `json:"total_cost"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type OrganizationLookup struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type Principal struct {
	UserID         uuid.UUID
	OrganizationID uuid.UUID
	Role           UserRole
}

func (p Principal) IsAkimat() bool {
	return p.Role == UserRoleAkimatAdmin
}

func (p Principal) IsKgu() bool {
	return p.Role == UserRoleKguAdmin
}

func (p Principal) IsToo() bool {
	return p.Role == UserRoleTooAdmin
}

func (p Principal) IsContractor() bool {
	return p.Role == UserRoleContractorAdmin
}

func (p Principal) IsDriver() bool {
	return p.Role == UserRoleDriver
}

type ContractUIStatus string

const (
	ContractUIStatusPlanned  ContractUIStatus = "PLANNED"
	ContractUIStatusActive   ContractUIStatus = "ACTIVE"
	ContractUIStatusExpired  ContractUIStatus = "EXPIRED"
	ContractUIStatusArchived ContractUIStatus = "ARCHIVED"
)

type ContractResult string

const (
	ContractResultNone    ContractResult = "NONE"
	ContractResultSuccess ContractResult = "SUCCESS"
	ContractResultFail    ContractResult = "FAIL"
)
