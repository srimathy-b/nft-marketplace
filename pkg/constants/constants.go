package constants

// Error codes
const (
	CodeBadRequest             = "BAD_REQUEST"
	CodeUnauthorized           = "UNAUTHORIZED"
	CodeForbidden              = "FORBIDDEN"
	CodeNotFound               = "NOT_FOUND"
	CodeInternalError          = "INTERNAL_ERROR"
	CodeValidationFailed       = "VALIDATION_FAILED"
	ASC                        = "ASC"
	DESC                       = "DESC"
	RequestIDKey               = "X-Request-ID"
	MinPageCount               = 1
	PageSize                   = 10
	MaxPageCount               = 100
	DateStringFormat           = "2006-01-02"
	DateTimeSecondStringFormat = "2006-01-02 15:04:05"
	DateTimeStringFormat       = "2006-01-02 15:04"
	EmailRegex                 = `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
)

const (
	StatusActive    = "ACTIVE"
	StatusInactive  = "INACTIVE"
	StatusSuccess   = "SUCCESS"
	StatusFailure   = "FAILURE"
	InProgress      = "PROCESSING"
	COMPLETED       = "COMPLETED"
	Pending         = "PENDING"
	Created         = "CREATED"
	FlagTrue        = true
	FlagFalse       = false
	StatusApproved  = "APPROVED"
	StatusRejected  = "REJECTED"
	StatusInProcess = "INPROGRESS"

	Open = "Open"
)

// Tables
const (
	AppConfigTable         = "app_configs"
	PartnerTable           = "partners"
	OperatorTable          = "operators"
	AuditLogsTable         = "audit_logs"
	RolesTable             = "roles"
	CDRFilesTable          = "cdr_files"
	BatchesTable           = "batches"
	UnProcessedBatches     = "un_processed_batches"
	ReconciliationTable    = "reconciliations"
	DisputesTable          = "disputes"
	DisputeEvidenceTable   = "dispute_evidences"
	DisputeHistoryTable    = "dispute_history"
	ReportTable            = "reports"
	RateTable              = "rates"
	TableRegistryTable     = "table_registry"
	CDRMissingRecordsTable = "cdr_missing_records"
	RateDetailsTable       = "rate_details"
)

const (
	API                     = "/api/v1"
	ListAppConfigEndpoint   = "/config"
	AddAppConfigEndpoint    = "/config/add"
	GetAppConfigEndpoint    = "/config/:config_id"
	CreateUserEndpoint      = "/users"
	GetUserByIdEndpoint     = "/users/:user_id"
	UpdateUserRolesEndpoint = "/users/:id"
	DeleteUserEndpoint      = "/users/:id"
	ListUsersEndpoint       = "/users/list"
	CreateRoleEndpoint      = "/roles"
	GetRoleEndpoint         = "/roles/:id"
	ListRolesEndpoint       = "/roles/list"
	UpdateRoleEndpoint      = "/roles/:id"
	DeleteRoleEndpoint      = "/roles/:id"
	ListAuditLogsEndpoint   = "/audit"

	//Partner Endpoints

	CreatePartnerEndpoint  = "/partners"
	GetPartnerByIdEndpoint = "/partners/:id"
	UpdatePartnerEndpoint  = "/partners/:id"
	DeletePartnerEndpoint  = "/partners/:id"
	ListPartnersEndpoint   = "/partners/list"

	GetCDRFilesByIdEndpoint = "/cdrFiles/:id"
	ListCDRFilesEndpoint    = "/cdrFiles/list"
	DownloadCDRFileEndpoint = "/cdrFiles/download"

	ListTableRegistryEndpoint    = "/tableRegistry/list"
	GetTableByNameEndpoint       = "/tableName/:name"
	CDRFilesUpdateStatusEndpoint = "/cdrFiles/status"

	GetBatchesByIdEndpoint = "/batches/:id"
	ListBatchesEndpoint    = "/batches/list"

	ListReconciliationsEndpoint        = "/reconciliation/list"
	GetReconciliationByNameEndpoint    = "/reconciliation_by_name"
	GetReconciliationAnalyticsEndpoint = "/reconciliation/:table_name/analytics"
	GetReconciliationDetailEndpoint    = "/reconciliation/detail"

	ListReconciliationRecordsEndpoint = "/reconciliations/:run_id/records/list"

	// Disputes endpoints
	CreateDisputeEndpoint           = "/disputes/create"
	GetDisputeByIDEndpoint          = "/disputes/:id"
	ListDisputesEndpoint            = "/disputes/list"
	UpdateDisputesEndpoint          = "/disputes/:id/update"
	GetDisputeHistoryByIDEndpoint   = "/disputes/:id/history"
	GetDisputeStatusSummaryEndpoint = "/disputes/status-summary"
	DownloadDisputesEndpoint        = "/disputes/evidence/:id/download"

	GetReportByIdEndpoint = "/reports/:id"
	ListReportsEndpoint   = "/reports/list"

	CreateRateEndpoint                = "/rates"
	UpdateRateEndpoint                = "/rates/update"
	ListRatesEndpoint                 = "/rates/list"
	GetRateByIDEndpoint               = "/rates/id/:rate_id"
	GetVersionHistoryByIDEndpoint     = "/rates/version/:rate_id"
	ApproveOrRejectRateEndpoint       = "/rate/approveOrReject"
	SendRateForApprovalEndpoint       = "rate/approval"
	CreateExternalRateEndpoint        = "/rates/external"
	UpdateExternalRateStatusEndpoint  = "/rates/external/update/status"
	UpdateExternalRateDetailsEndpoint = "/rates/external/update/details"
	// CDR process endpoints
	CDRFileProcess      = "/cdrFiles/process"
	FileDownloadAPIPath = "/file/download"

	Recon = "/recon"
)
const (
	UserInfoContextKey = "userInfo"
	Role               = "role"
)

const (
	Config       = "config"
	UserCreation = "user_creation"
	RoleCreation = "role_creation"
	RoleUpdate   = "role_update"
)
const (
	RoleAdmin              = "ADMIN"
	RoleAnalyst            = "ANALYST"
	RoleManager            = "MANAGER"
	RolePartner            = "PARTNER"
	VarianceMatched        = "Matched"
	VarianceMissingPartner = "MissingPartner"
	VarianceMissingLocal   = "MissingLocal"
	VarianceMismatch       = "Mismatch"

	MATCHED           = "MATCHED"
	MISMATCHED        = "MISMATCHED"
	DURATION_MISMATCH = "DURATION MISMATCH"
)

const MailTemplateBasePath = "mail/"

const (
	VerificationEmailSubject = "User Creation"
	VerificationTemplatePath = MailTemplateBasePath + "verification.html"
	UserBaseUrl              = "/self-register"
)

// Rate types
const (
	Internal = "INTERNAL"
	External = "EXTERNAL"
)

// AllowedCDRStatuses - allowed cdr status
var AllowedCDRStatuses = []string{
	"MATCHED",
	"MISSING",
	"MISMATCHED",
}

// AllowedDisputeStatuses - allowed dispute status
var AllowedDisputeStatuses = []string{
	"Open",
	"Sent",
	"Responded",
	"Resolved",
	"Closed",
}

// RateTypes - rate types
var RateTypes = []string{"INTERNAL", "EXTERNAL"}
