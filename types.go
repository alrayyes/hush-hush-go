package hushhush

import "github.com/alrayyes/hush-hush-go/v5/internal/genclient"

// These are aliased from the generated package so a caller never needs to
// import internal/genclient directly — it's internal precisely so nothing
// outside this module depends on its shape. See CONTRIBUTING.md's "How it
// fits together".
type (
	// ObjectMetadata is returned by CreateObject, UpdateObject, PatchObject
	// and GetObjectUsedBy.
	ObjectMetadata = genclient.ObjectMetadata
	// CreateObjectRequest is the payload for CreateObject.
	CreateObjectRequest = genclient.CreateObjectRequest
	// UpdateObjectRequest is the payload for UpdateObject.
	UpdateObjectRequest = genclient.UpdateObjectRequest
	// PatchObjectRequest is the payload for PatchObject. Its fields are
	// pointers: nil leaves a field alone, and an empty description or tag list
	// clears it.
	PatchObjectRequest = genclient.PatchObjectRequest
	// UsedBy is returned by GetObjectUsedBy.
	UsedBy = genclient.UsedBy
	// ConsumerEntry is one directory entry returned by ListConsumers (its
	// paginated ConsumersResult.Page shape), AddConsumer, and
	// UpdateConsumer.
	ConsumerEntry = genclient.ConsumerEntry
	// ConsumersPage is ListConsumers's paginated response shape, returned
	// via ConsumersResult.Page when its filter has any field set.
	ConsumersPage = genclient.ConsumersPage
	// AddConsumerRequest is the payload for AddConsumer.
	AddConsumerRequest = genclient.AddConsumerRequest
	// UpdateConsumerRequest is the payload for UpdateConsumer.
	UpdateConsumerRequest = genclient.UpdateConsumerRequest
	// ConsumerTokenMetadata is one issued consumer token's metadata,
	// returned by ListConsumerTokens and embedded in ConsumerTokenWithValue
	// — never the raw token value, which no longer exists anywhere to
	// return once a token is created.
	ConsumerTokenMetadata = genclient.ConsumerTokenMetadata
	// ConsumerTokenWithValue is returned by CreateConsumerToken and
	// RotateConsumerToken — the only two calls that ever see the raw token
	// value.
	ConsumerTokenWithValue = genclient.ConsumerTokenWithValue
	// CreateConsumerTokenRequest is the payload for CreateConsumerToken.
	CreateConsumerTokenRequest = genclient.CreateConsumerTokenRequest
	// RotateConsumerTokenRequest is the payload for RotateConsumerToken.
	RotateConsumerTokenRequest = genclient.RotateConsumerTokenRequest
	// Health is returned by Client.Health.
	Health = genclient.Health
	// Ready is returned by Client.Ready.
	Ready = genclient.Ready
	// AuthStatus is returned by Client.AuthStatus.
	AuthStatus = genclient.AuthStatus
	// OwnerIdentity is returned by Client.GetOwnerIdentity.
	OwnerIdentity = genclient.OwnerIdentity
	// AuditLogEntry is one entry returned by QueryAuditLog.
	AuditLogEntry = genclient.AuditLogEntry
	// AuditAction is an audit log action: what an AuditLogEntry records, and
	// what AuditLogFilter.Action and NotAction filter on. See the Action*
	// constants below.
	AuditAction = genclient.AuditAction
	// AuditLogEntryAction is the old name of AuditAction, kept so existing
	// callers still compile.
	AuditLogEntryAction = genclient.AuditAction
	// AuditLogEntryActorType is an AuditLogEntry's verified actor kind —
	// see the ActorType* constants below.
	AuditLogEntryActorType = genclient.AuditLogEntryActorType
	// AuditSort is the column QueryAuditLog orders by — see the AuditSort*
	// constants below.
	AuditSort = genclient.QueryAuditLogParamsSort
	// AuditOrder is QueryAuditLog's sort direction.
	AuditOrder = genclient.QueryAuditLogParamsOrder
	// AuditLogFilterOptions is returned by Client.AuditLogFilterOptions.
	AuditLogFilterOptions = genclient.AuditLogFilterOptions
	// AuditActorOption is one selectable actor in AuditLogFilterOptions.
	AuditActorOption = genclient.AuditActorOption
	// Error is hush-hush's JSON error body shape, also embedded in APIError.
	Error = genclient.Error
)

// Audit log entry actions, for comparing against AuditLogEntry.Action.
const (
	ActionCreate = genclient.Create
	ActionRead   = genclient.Read
	ActionUpdate = genclient.Update
	ActionDelete = genclient.Delete

	ActionTokenCreate            = genclient.TokenCreate
	ActionTokenRotate            = genclient.TokenRotate
	ActionTokenExtend            = genclient.TokenExtend
	ActionTokenRevoke            = genclient.TokenRevoke
	ActionTokenPurge             = genclient.TokenPurge
	ActionRecoveryUsed           = genclient.RecoveryUsed
	ActionRecoveryPhraseReplaced = genclient.RecoveryPhraseReplaced
)

// Audit log entry actor types, for comparing against AuditLogEntry.ActorType.
const (
	ActorTypeSession = genclient.Session
	ActorTypeToken   = genclient.Token
)

// Audit log sort columns, for AuditLogFilter.Sort.
const (
	AuditSortObjectID = genclient.QueryAuditLogParamsSortObjectId
	AuditSortAction   = genclient.QueryAuditLogParamsSortAction
	AuditSortActor    = genclient.QueryAuditLogParamsSortActor
)

// Audit log sort directions, for AuditLogFilter.Order.
const (
	AuditOrderAsc  = genclient.Asc
	AuditOrderDesc = genclient.Desc
)
