package models

import (
	"time"

	"github.com/lib/pq"

	"github.com/google/uuid"
)

// Operator - entity
type Operator struct {
	OperatorID uuid.UUID      `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"operator_id"`
	Code       string         `gorm:"uniqueIndex;not null" json:"code"`
	Name       string         `gorm:"not null" json:"name"`
	Email      string         `gorm:"uniqueIndex;not null" json:"email"`
	Status     string         `gorm:"default:ACTIVE" json:"status"`
	EmailSent  bool           `gorm:"default:false" json:"email_sent"`
	Roles      pq.StringArray `gorm:"type:text[]" json:"roles" swaggertype:"array,string"`
	//CreatedBy  string    ` json:"created_by"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// Partner - entity
type Partner struct {
	PartnerID string    `gorm:"type:varchar(20);primaryKey" json:"partner_id"`
	Name      string    `gorm:"not null" json:"name"`
	Country   string    `gorm:"type:varchar(100);not null" json:"country"`
	City      string    `gorm:"type:varchar(100);not null" json:"city"`
	Timezone  string    `gorm:"type:varchar(100);not null" json:"timezone"`
	Status    string    `gorm:"type:varchar(50);default:ACTIVE" json:"status"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// CreatePartnerRequest - from UI
type CreatePartnerRequest struct {
	PartnerID string `gorm:"type:varchar(20);primaryKey" json:"partner_id"`
	Name      string `gorm:"not null" json:"name"`
	Country   string `gorm:"type:varchar(100);not null" json:"country"`
	City      string `gorm:"type:varchar(100);not null" json:"city"`
	Timezone  string `gorm:"type:varchar(100);not null" json:"timezone"`
}

// UpdatePartnerRequest - for PATCH
type UpdatePartnerRequest struct {
	Name     string `gorm:"not null" json:"name"`
	Country  string `gorm:"type:varchar(100);not null" json:"country"`
	City     string `gorm:"type:varchar(100);not null" json:"city"`
	Timezone string `gorm:"type:varchar(100);not null" json:"timezone"`
	Status   string `gorm:"type:varchar(50);default:ACTIVE" json:"status"`
}

// AuditLog - entity
type AuditLog struct {
	AuditID      uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"audit_id"`
	EntityType   string    `gorm:"not null" json:"entity_type"`
	EntityID     string    `gorm:"not null" json:"entity_id"`
	Endpoint     string    `gorm:"not null" json:"endpoint"`
	Actor        string    `gorm:"not null" json:"actor"`
	UserRole     string    `gorm:"not null" json:"user_role"`
	IPAddress    string    `gorm:"type:inet" json:"ip_address"` // maps to Postgres INET
	Payload      []byte    `gorm:"type:jsonb" json:"payload"`   // JSONB storage
	ResponseCode int       `json:"response_code"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// AppConfigReq - request struct for creating/updating app configs
type AppConfigReq struct {
	ConfigID    uuid.UUID `json:"config_id" swaggerignore:"true"`
	Timezone    string    `json:"timezone" binding:"required"` // required
	FeatureX    bool      `json:"feature_x"`
	FeatureY    bool      `json:"feature_y"`
	Description string    `json:"description"`
	Version     int       `json:"version"`
}

// AppConfig - entity
type AppConfig struct {
	ConfigID    uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"config_id"`
	Timezone    string    `gorm:"not null" json:"timezone"`
	FeatureX    bool      `gorm:"default:false" json:"feature_x"`
	FeatureY    bool      `gorm:"default:false" json:"feature_y"`
	Description string    `json:"description"`
	Version     int       `gorm:"default:1" json:"version"`
	Status      string    `gorm:"default:ACTIVE" json:"status"`
	CreatedBy   string    `gorm:"not null" json:"created_by"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// UserInfo - entity
type UserInfo struct {
	UserID   string `json:"user_id"`
	UserRole string `json:"user_role"`
	EmailID  string `json:"email_id"`
	UserName string `json:"user_name"`
	UserCode string `json:"user_code"`
}

// RoleReq - role request
type RoleReq struct {
	Name        string `gorm:"uniqueIndex;not null" json:"name"`
	Description string `json:"description"`
}

// Role - entity
type Role struct {
	RoleID      uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"role_id"`
	Name        string    `gorm:"uniqueIndex;not null" json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// UserCreateRequest - entity
type UserCreateRequest struct {
	Name  string   `json:"name" binding:"required"`
	Email string   `json:"email" binding:"required,email"`
	Roles []string `json:"roles" binding:"required"`
}

// UserUpdateRequest - entity
type UserUpdateRequest struct {
	Name   string   `json:"name" binding:"required"`
	Roles  []string `json:"roles" binding:"required"`
	Status string   `gorm:"default:ACTIVE" json:"status"`
}

// User - user struct
type User struct {
	UserID    uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"user_id"`
	Name      string     `gorm:"not null" json:"name"`
	Email     string     `gorm:"unique;not null" json:"email"`
	Roles     []Role     `gorm:"many2many:user_roles;" json:"roles"`
	Status    string     `gorm:"default:ACTIVE" json:"status"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

// CDRQueryRequest - cdr query request
type CDRQueryRequest struct {
	PageReq    PageReq `json:"pageReq"`
	UserRole   string  `json:"user_role" example:""`
	StartRange int     `json:"start_range,omitempty" example:"0"` // Row number start
	EndRange   int     `json:"end_range,omitempty" example:"0"`   // Row number end
}

// GenericQueryRequest - represents query payload
type GenericQueryRequest struct {
	PageReq  PageReq `json:"pageReq" `
	UserRole string  `json:"user_role" example:""`
}

// GetReconciliationRequest - get reconciliation request
type GetReconciliationRequest struct {
	RunID        string `json:"run_id" `
	OperatorType string `json:"operator_type"`
}

// GetReconciliationResponse - get reconciliation response
type GetReconciliationResponse struct {
	Status  string      `json:"Status"`
	Code    int         `json:"Code"`
	Message string      `json:"Message"`
	Data    interface{} `json:"Data"`
}

// PageReq - represents  pagination payload
type PageReq struct {
	IsEnabled       bool   `json:"isEnabled"`
	Page            int    `json:"page,omitempty" example:"1"`
	PageSize        int    `json:"pageSize,omitempty" example:"10"`
	Search          string `json:"search,omitempty" example:""`
	FromDate        string `json:"from_date,omitempty" example:""`
	ToDate          string `json:"to_date,omitempty" example:""`
	Sort            Sort   `json:"sort,omitempty" `
	Filter          Sort   `json:"filter,omitempty"`
	MultipleFilters []Sort `json:"multiple_filters,omitempty"`
}

// Sort - represents sorting payload
type Sort struct {
	Key   string `json:"key,omitempty" example:""`
	Value string `json:"value,omitempty" example:""`
}

// PaginationResponse holds paginated data
type PaginationResponse struct {
	Items      interface{} `json:"items"`
	TotalCount int64       `json:"total_count"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
}

// AuditQueryRequest - audit query request
type AuditQueryRequest struct {
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	FromDate   string `json:"from_date"`
	ToDate     string `json:"to_date"`
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
}

// CDRFiles - cdr files
type CDRFiles struct {
	FileID      string    `gorm:"type:varchar(255);not null" json:"file_id"`
	BatchID     string    `gorm:"type:varchar(255);not null" json:"batch_id"`
	FileName    string    `gorm:"type:varchar(255);not null" json:"file_name"`
	PartnerName string    `gorm:"type:varchar(255);not null" json:"partner_name"`
	Type        string    `gorm:"type:varchar(100);not null" json:"type"`
	UploadedOn  time.Time `gorm:"not null" json:"uploaded_on"`
	Records     int       `gorm:"not null" json:"records"`
	ErrorCount  int       `gorm:"not null" json:"error_count"`
	TableName   string    `gorm:"type:varchar(255);not null" json:"table_name"`
	Status      string    `gorm:"type:varchar(50);default:'ACTIVE';not null" json:"status"`

	Reason            string              `json:"reason" gorm:"reason"`
	Err               error               `json:"err" gorm:"-"`
	HeaderCheckPassed bool                `json:"header_check_passed" gorm:"header_check_passed"`
	HeaderMissingCols []string            `json:"header_missing_cols" gorm:"header_missing_cols;type:text"`
	TypeCheckPassed   bool                `json:"type_check_passed" gorm:"type_check_passed"`
	TypeCheckErrors   []string            `json:"type_check_errors" gorm:"type_check_errors;type:text"`
	FailedRows        []map[string]string `json:"failed_rows" gorm:"failed_rows;type:json"`
	SchemaVersion     float64             `json:"schema_version" gorm:"schema_version"`
	SampleCorrections map[string]string   `gorm:"type:jsonb;serializer:json" json:"sample_corrections"`

	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// type Batches struct {
// 	FileID      	  uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"file_id"`
// 	BatchID           uuid.UUID         `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"batch_id"`
// 	Cycle             time.Time         `gorm:"autoCreateTime;not null" json:"cycle"`
// 	PartnerName       string            `gorm:"type:varchar(255);not null" json:"partner_name"`
// 	Type              string            `gorm:"type:varchar(100);not null" json:"type"`
// 	Status            string            `gorm:"type:varchar(50);default:'ACTIVE';not null" json:"status"`
// 	Records           int               `gorm:"not null" json:"records"`
// 	Errors            int               `gorm:"not null" json:"errors"`
// 	UploadedBy        string            `gorm:"type:varchar(100);not null" json:"uploaded_by"`
// 	ValidationResults ValidationResults `gorm:"type:jsonb;serializer:json" json:"validation_results"`
// 	SampleCorrections map[string]string `gorm:"type:jsonb;serializer:json" json:"sample_corrections"`
// 	CreatedAt         time.Time         `gorm:"autoCreateTime" json:"created_at"`
// 	UpdatedAt         time.Time         `gorm:"autoUpdateTime" json:"updated_at"`
// }

// Batches - batches
type Batches struct {
	FileID            string            `gorm:"type:varchar(255);not null" json:"file_id"`
	FileName          string            `gorm:"type:varchar(255);not null" json:"file_name"`
	BatchID           string            `gorm:"type:varchar(255);not null;primaryKey" json:"batch_id"`
	Cycle             time.Time         `gorm:"autoCreateTime;not null" json:"cycle"`
	PartnerName       string            `gorm:"type:varchar(255);not null" json:"partner_name"`
	Type              string            `gorm:"type:varchar(100);not null" json:"type"`
	Status            string            `gorm:"type:varchar(50);default:'ACTIVE';not null" json:"status"`
	Records           int               `gorm:"not null" json:"records"`
	Errors            int               `gorm:"not null" json:"errors"`
	ErrorCount        int               `gorm:"not null" json:"error_count"`
	TableName         string            `gorm:"type:varchar(255);not null" json:"table_name"`
	UploadedBy        string            `gorm:"type:varchar(100);not null" json:"uploaded_by"`
	ValidationResults ValidationResults `gorm:"type:jsonb;serializer:json" json:"validation_results"`
	SampleCorrections map[string]string `gorm:"type:jsonb;serializer:json" json:"sample_corrections"`
	CreatedAt         time.Time         `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time         `gorm:"autoUpdateTime" json:"updated_at"`

	Reason            string              `json:"reason" gorm:"reason"`
	Err               error               `json:"err" gorm:"-"`
	HeaderCheckPassed bool                `json:"header_check_passed" gorm:"header_check_passed"`
	HeaderMissingCols []string            `json:"header_missing_cols" gorm:"header_missing_cols;type:text"`
	TypeCheckPassed   bool                `json:"type_check_passed" gorm:"type_check_passed"`
	TypeCheckErrors   []string            `json:"type_check_errors" gorm:"type_check_errors;type:text"`
	FailedRows        []map[string]string `json:"failed_rows" gorm:"failed_rows;type:json"`
	SchemaVersion     float64             `json:"schema_version" gorm:"schema_version"`
}

// InjectorResponse - injector response
type InjectorResponse struct {
	Status  string `json:"Status"`
	Code    int    `json:"Code"`
	Message string `json:"Message"`
	Data    struct {
		BatchID           string              `json:"batch_id"`
		ErrorCount        int                 `json:"error_count"`
		InsertedCount     int                 `json:"inserted_count"`
		TableName         string              `json:"table_name"`
		Status            string              `json:"status"`
		Reason            string              `json:"reason"`
		Err               error               `json:"err,omitempty"` // error message as string
		HeaderCheckPassed bool                `json:"header_check_passed"`
		HeaderMissingCols pq.StringArray      `gorm:"type:text[]" json:"header_missing_cols"`
		TypeCheckPassed   bool                `json:"type_check_passed"`
		TypeCheckErrors   pq.StringArray      `gorm:"type:text[]" json:"type_check_errors"`
		FailedRows        []map[string]string `json:"failed_rows"`
		SchemaVersion     float64             `json:"schema_version"`
	} `json:"Data"`
}

// ValidationResults - validation results
type ValidationResults struct {
	SchemaVersion  float64 `gorm:"not null" json:"schema_version"`
	HeaderChecks   string  `gorm:"type:varchar(20);not null" json:"header_checks"`
	TypeChecks     string  `gorm:"type:varchar(20);not null" json:"type_checks"`
	InvalidRecords int     `gorm:"not null" json:"invalid_records"`
}

// Reconciliation - reconciliation
type Reconciliation struct {
	RunID       string    `gorm:"type:varchar(20);primaryKey" json:"run_id"`
	Cycle       time.Time `gorm:"autoCreateTime;not null" json:"cycle"`
	PartnerName string    `gorm:"type:varchar(255);not null" json:"partner_name"`
	StartedAt   time.Time `gorm:"not null" json:"started_at"`
	Duration    string    `gorm:"type:varchar(50);not null" json:"duration"`
	MatchPct    float64   `gorm:"not null" json:"match_pct"`
	Status      string    `gorm:"type:varchar(50);not null" json:"status"`
	RunBy       string    `gorm:"type:varchar(100);not null" json:"run_by"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// ReconciliationRecord - reconciliation record
type ReconciliationRecord struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	RunID            string    `gorm:"type:varchar(20);index;not null" json:"run_id"`
	CDRKey           string    `gorm:"type:varchar(50);not null" json:"cdr_key"`
	LocalNumber      string    `gorm:"type:varchar(50);not null" json:"local_number"`
	PartnerNumber    string    `gorm:"type:varchar(50);not null" json:"partner_number"`
	LocalStart       time.Time `gorm:"not null" json:"local_start"`
	UTCStart         time.Time `gorm:"not null" json:"utc_start"`
	LocalDuration    int       `gorm:"not null" json:"local_duration"`
	PartnerDuration  int       `gorm:"not null" json:"partner_duration"`
	LocalAmountUSD   float64   `gorm:"not null" json:"local_amount_usd"`
	PartnerAmountUSD float64   `gorm:"not null" json:"partner_amount_usd"`
	Variance         string    `gorm:"type:varchar(50);not null" json:"variance"`
	RoutePrefix      string    `gorm:"type:varchar(50);not null" json:"route_prefix"`
	RateDeckVer      string    `gorm:"type:varchar(20)" json:"rate_deck_ver"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// ReconciliationAnalytics - reconciliation analytics
type ReconciliationAnalytics struct {
	TotalCalls    int `gorm:"not null" json:"total_calls"`
	MatchedCount  int `gorm:"not null" json:"matched_count"`
	MismatchCount int `gorm:"not null" json:"mismatch_count"`
	Disputes      int `gorm:"not null" json:"disputes"`
}

// Dispute - dispute
type Dispute struct {
	ID           string    `gorm:"primaryKey" json:"id" swaggerignore:"true"`
	DisputeTitle string    `gorm:"type:varchar(20);not null" json:"dispute_title"`
	DisputeType  string    `gorm:"type:varchar(20);not null" json:"dispute_type" `
	Comments     string    `gorm:"type:varchar(255);not null" json:"comments"`
	Status       string    `gorm:"type:varchar(50);not null" json:"status" swaggerignore:"true"`
	CreatedBy    string    `gorm:"type:varchar(100);not null" json:"created_by" swaggerignore:"true"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at" swaggerignore:"true"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at" swaggerignore:"true"`

	//CaseID        string    `gorm:"type:varchar(20);uniqueIndex;not null" json:"case_id"`
	PartnerName   string  `gorm:"type:varchar(255);not null" json:"partner_name" swaggerignore:"true"`
	Records       int     `gorm:"not null" json:"records" swaggerignore:"true"`
	TotalVariance float64 `gorm:"not null" json:"total_variance" swaggerignore:"true"`

	//Evidence []DisputeEvidence `gorm:"foreignKey:DisputeCaseID;references:CaseID" json:"evidence,omitempty"`
	//History  []DisputeHistory  `gorm:"foreignKey:DisputeID;references:ID" json:"history,omitempty"`
}

// DisputeUpdateRequest - dispute update request
type DisputeUpdateRequest struct {
	CreatedBy string `gorm:"type:varchar(100)" json:"created_by" swaggerignore:"true"`
	Comments  string `gorm:"type:varchar(255);not null" json:"comments"`
	Status    string `gorm:"type:varchar(50);not null" json:"status"`
}

// DisputeEvidence - dispute evidence
type DisputeEvidence struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	DisputeCaseID string    `gorm:"type:varchar(20);index;not null" json:"dispute_case_id"`
	FileName      string    `gorm:"type:varchar(255);not null" json:"file_name"`
	FileType      string    `gorm:"type:varchar(50);not null" json:"file_type"`
	FilePath      string    `gorm:"type:text;not null" json:"file_path"`
	Checksum      string    `gorm:"type:varchar(255)" json:"checksum,omitempty"`
	TxID          string    `gorm:"column:txid" json:"txid"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// DisputeHistory - dispute history
type DisputeHistory struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	DisputeID string    `gorm:"type:varchar(20);index;not null" json:"dispute_id"`
	Status    string    `gorm:"type:varchar(50);not null" json:"status"`
	Comments  string    `gorm:"type:varchar(255);not null" json:"comments"`
	CreatedBy string    `gorm:"type:varchar(100);not null" json:"created_by"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// Report - report
type Report struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Cycle          time.Time `gorm:"autoCreateTime;not null" json:"cycle"`
	PartnerName    string    `gorm:"type:varchar(255);not null" json:"partner_name"`
	GeneratedAt    time.Time `gorm:"not null" json:"generated_at"`
	MatchPct       float64   `gorm:"not null" json:"match_pct"`
	DisputesRaised int       `gorm:"not null;default:0" json:"disputes_raised"`
	VarianceUSD    float64   `gorm:"type:numeric(10,2);not null" json:"variance_usd"`
	CreatedBy      string    `gorm:"type:varchar(255);not null" json:"created_by"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// RateRequest - rate request struct
type RateRequest struct {
	RateName       string               `gorm:"rate_name:50" json:"rate_name"`
	Description    string               `gorm:"description" json:"description"`
	ApplicableFrom time.Time            `json:"applicable_from"`
	ApplicableTo   time.Time            `json:"applicable_to"`
	RateDetails    []RateRequestDetails `json:"rate_details"`
	OperatorType   string               `json:"operator_type"`
}

// RateRequestDetails - rate request details
type RateRequestDetails struct {
	FromPrefix       string      `gorm:"size:20" json:"from_prefix"`
	ToPrefix         string      `gorm:"size:20" json:"to_prefix"`
	Parameters       []Parameter `gorm:"type:jsonb" json:"parameters"`
	EnableTieredRate bool        `gorm:"default:false" json:"enable_tiered_rate"`
	Tiers            []Tier      `gorm:"type:jsonb" json:"tiers"`
	Rate             float64     `json:"rate"`
	Notes            string      `json:"notes,omitempty"`
}

// Parameter - parameter struct for rate
type Parameter struct {
	Metric         string  `gorm:"size:50" json:"metric"`
	Condition      string  `gorm:"size:50" json:"condition"`
	ThresholdValue float64 `json:"threshold_value"`
	Unit           string  `json:"unit"`
}

// Tier - tier struct for rate
type Tier struct {
	TotalVolumeFrom float64 `json:"total_volume_from"`
	TotalVolumeTo   float64 `json:"total_volume_to"`
	RatePerMin      float64 `json:"rate_per_min"`
}

// Rate - rate table structure
type Rate struct {
	RateID            string    `gorm:"primaryKey;size:20" json:"rate_id"`
	ExtRateRefID      string    `gorm:"size:20" json:"ext_rate_ref_id"`
	RateName          string    `json:"rate_name"`
	Description       string    `gorm:"size:100" json:"description"`
	Version           float64   `gorm:"type:numeric(10,2)" json:"version"`
	ApplicableFrom    time.Time `json:"applicable_from"`
	ApplicableTo      time.Time `json:"applicable_to"`
	Status            string    `gorm:"size:20" json:"status"`
	OperatorType      string    `json:"operator_type"`
	Notes             string    `json:"notes"`
	RateType          string    `gorm:"column:rate_type" json:"rate_type"`
	CreatedBy         string    `gorm:"size:100" json:"created_by"`
	CreatedUserRole   string    `gorm:"size:20" json:"created_user_role"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedBy         string    `gorm:"size:100" json:"updated_by"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	ApprovedBy1       string    `gorm:"column:approved_by_1" json:"approved_by_1"`
	Approver1Comments string    `json:"approver1_comments"`
	ApprovedBy2       string    `gorm:"column:approved_by_2" json:"approved_by_2"`
	Approver2Comments string    `json:"approver2_comments"`
}

// RateDetail - rate details table structure
type RateDetail struct {
	DetailID         string      `gorm:"primaryKey" json:"detail_id"`
	RateRefID        string      `gorm:"size:20;index" json:"rate_ref_id"`
	FromPrefix       string      `gorm:"size:20" json:"from_prefix"`
	ToPrefix         string      `gorm:"size:20" json:"to_prefix"`
	ApplicableFrom   time.Time   `json:"applicable_from"`
	ApplicableTo     time.Time   `json:"applicable_to"`
	Parameter        []Parameter `gorm:"type:jsonb;serializer:json" json:"parameter"`
	EnableTieredRate bool        `gorm:"default:false;column:enable_tiered_rate" json:"enable_tiered_rate"`
	Tier             []Tier      `gorm:"type:jsonb;serializer:json" json:"tier"`
	Rate             float64     `json:"rate"`
	Notes            string      `json:"notes"`
	Version          float64     `gorm:"type:numeric(10,2)" json:"version"`
	CurrentFlag      bool        `json:"current_flag"`
	CreatedAt        time.Time   `gorm:"autoCreateTime" json:"created_at"`
	CreatedBy        string      `gorm:"size:100" json:"created_by"`
	UpdatedAt        time.Time   `gorm:"autoUpdateTime" json:"updated_at"`
	UpdatedBy        string      `gorm:"size:100" json:"updated_by"`
}

// TableName - table name
type TableName struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	FileID           string    `gorm:"type:text" json:"file_id"`
	CDRID            string    `gorm:"type:text" json:"cdr_id"`
	CallType         string    `gorm:"type:text" json:"call_type"`
	ANumber          string    `gorm:"type:text" json:"a_number"`
	BNumber          string    `gorm:"type:text" json:"b_number"`
	AMasked          string    `gorm:"type:text" json:"a_masked"`
	BMasked          string    `gorm:"type:text" json:"b_masked"`
	AHash            string    `gorm:"type:text" json:"a_hash"`
	BHash            string    `gorm:"type:text" json:"b_hash"`
	StartTime        time.Time `gorm:"type:autoCreateTime" json:"start_time"`
	EndTime          time.Time `gorm:"type:autoCreateTime" json:"end_time"`
	DurationSec      int       `gorm:"type:integer" json:"duration_sec"`
	PulseRounded     int       `gorm:"type:integer" json:"pulse_rounded"`
	OrigCountryCode  string    `gorm:"type:text" json:"orig_country_code"`
	DestCountryCode  string    `gorm:"type:text" json:"dest_country_code"`
	RouteCode        string    `gorm:"type:text" json:"route_code"`
	RatePrefix       string    `gorm:"type:text" json:"rate_prefix"`
	AppliedRate      float64   `gorm:"type:numeric" json:"applied_rate"`
	Currency         string    `gorm:"type:text" json:"currency"`
	ChargeAmount     float64   `gorm:"type:numeric" json:"charge_amount"`
	RateDeckVersion  string    `gorm:"type:text" json:"rate_deck_version"`
	OperatorID       string    `gorm:"type:text" json:"operator_id"`
	CreatedAt        time.Time `gorm:"type:autoCreateTime;default:now()" json:"created_at"`
	UpdatedAt        time.Time `gorm:"type:autoCreateTime;default:now()" json:"updated_at"`
	Status           string    `gorm:"type:text" json:"status"`
	ProcessingStatus string    `gorm:"type:text" json:"processing_status"`
	MismatchType     string    `gorm:"type:text" json:"mismatch_type"`
	BDurationSec     int       `gorm:"type:integer" json:"b_duration_sec"`
}

// DynamicTableQueryRequest - dynamic table query request
type DynamicTableQueryRequest struct {
	TableName string  `json:"table_name"` // dynamic table
	PageReq   PageReq `json:"page_req"`   // same pagination struct you already use
}

// ReconciliationRequest - reconciliation request
type ReconciliationRequest struct {
	PageReq      PageReq `json:"pageReq" `
	UserRole     string  `json:"user_role" example:""`
	Supplier     string  `json:"supplier" example:"supplier123"`
	OperatorType string  `json:"operator_type" example:"Airtel"`
}

// APIResponse - api response
type APIResponse struct {
	Status  string             `json:"Status"`
	Code    int                `json:"Code"`
	Message string             `json:"Message"`
	Data    PaginationResponse `json:"Data"`
}

// CDRIDStatus - CDRID status
type CDRIDStatus struct {
	ID           string `json:"id" binding:"required"`
	CdrID        string `json:"cdr_id"`
	Status       string `json:"status" binding:"required"`
	BDurationSec int    `json:"b_duration_sec" binding:"required"`
	//DurationSec  int    `json:"duration_sec" binding:"required"`
	MismatchType string `json:"mismatch_type"`
}

// UpdateCDRStatusRequest - update cdr status request
type UpdateCDRStatusRequest struct {
	TableRegistryID   uuid.UUID     `json:"table_registry_id" binding:"required"`
	TableName         string        `json:"table_name" binding:"required"`
	Records           []CDRIDStatus `json:"records" binding:"required"`
	CDRMissingRecords []TableName   `json:"cdr_missing_records"`
}

// TableRegistry - table registry
type TableRegistry struct {
	ID               uuid.UUID `gorm:"type:uuid;not null;index" json:"id"`
	TableName        string    `gorm:"type:varchar(255);not null" json:"table_name"`
	StartRange       int       `gorm:"not null" json:"start_range"`
	EndRange         int       `gorm:"not null" json:"end_range"`
	IsReconciliation bool      `json:"is_reconciliation"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// UpdateRateDetailRequest - update rate detail request
type UpdateRateDetailRequest struct {
	RateID           string      `json:"rate_id"`
	RateRefID        string      `json:"rate_ref_id,omitempty"`
	DetailID         string      `json:"detail_id"`
	ApplicableFrom   time.Time   `json:"applicable_from"`
	ApplicableTo     time.Time   `json:"applicable_to"`
	FromPrefix       string      `json:"from_prefix"`
	ToPrefix         string      `json:"to_prefix"`
	Parameters       []Parameter `gorm:"type:jsonb" json:"parameters"`
	EnableTieredRate bool        `json:"enable_tiered_rate"`
	Tiers            []Tier      `gorm:"type:jsonb" json:"tiers"`
	Rate             float64     `json:"rate"`
	Notes            string      `json:"notes,omitempty"`
	OperatorType     string      `json:"operator_type"`
	UpdatedBy        string      `json:"updated_by,omitempty"` // to be removed
}

// UpdateRateDetailsResponse - update rate details response
type UpdateRateDetailsResponse struct {
	Rate        Rate         `json:"rate"`
	RateDetails []RateDetail `json:"rate_details"`
}

// RateResponse - rate response
type RateResponse struct {
	RateID         string    `json:"rate_id"`
	Version        float64   `json:"version"`
	RateName       string    `json:"rate_name"`
	ApplicableFrom time.Time `json:"applicable_from"`
	ApplicableTo   time.Time `json:"applicable_to"`
	CreatedBy      string    `json:"created_by"`
	OperatorType   string    `json:"operator_type"`
	Status         string    `json:"status"`
	RateType       string    `json:"rate_type"`
}

// ListRateRequest - list rates request
type ListRateRequest struct {
	PageReq      PageReq `json:"page_req"`
	OperatorType string  `json:"operator_type"`
	RateType     string  `json:"rate_type,omitempty"`
}

// Version - version struct
type Version struct {
	Version   float64   `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by"`
}

// VersionResponse - version response struct
type VersionResponse struct {
	RateID  string    `json:"rate_id"`
	Version []Version `json:"version"`
}

// ApproveOrRejectRequest - approve or reject rate struct
type ApproveOrRejectRequest struct {
	RateID        string `json:"rate_id"`
	ApproveStatus string `json:"approve_status"`
	RateType      string `json:"rate_type"`
	ApprovedBy    string `json:"approved_by"`
	Comments      string `json:"comments,omitempty"`
}

// RateApprovalRequest - send rate for approval request
type RateApprovalRequest struct {
	RateID   string `json:"rate_id"`
	RateType string `json:"rate_type"`
}

// CreateExternalRateReq - create external rate request
type CreateExternalRateReq struct {
	RateRefID      string               `json:"rate_ref_id"`
	RateName       string               `gorm:"rate_name:50" json:"rate_name"`
	Description    string               `gorm:"description" json:"description"`
	ApplicableFrom time.Time            `json:"applicable_from"`
	ApplicableTo   time.Time            `json:"applicable_to"`
	OperatorType   string               `json:"operator_type"`
	RateDetails    []RateRequestDetails `json:"rate_details"`
	CreatedBy      string               `json:"created_by"` // to be removed
	UserRole       string               `json:"user_role"`
}

// UpdateExternalRateStatusRequest - update external rate status request
type UpdateExternalRateStatusRequest struct {
	RateRefID  string `json:"rate_ref_id"`
	Status     string `json:"status"`
	ApprovedBy string `json:"approved_by"` // to be removed
	Comments   string `json:"comments"`
}
