package entity

import (
	_ "reflect"
	"time"

	"git.verzth.work/go/crypt"
	"gitlab.com/dana-kripto-indonesia/go-sdk/datatype"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/app"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BaseEntity struct {
	ID uint `json:"id" gorm:"primary_key"`
	Timestamp
	BaseActor
}

type BaseEntityUint64 struct {
	ID uint64 `json:"id" gorm:"primary_key"`
	Timestamp
	BaseActor
}

type BaseEntityUuid struct {
	UID *uuid.UUID `gorm:"type:char(36);primary_key"`
	Timestamp
	BaseActor
}

type BaseEntitySF struct {
	ID int64 `json:"id" gorm:"primary_key;autoIncrement:false;type:bigint"`
	Timestamp
	BaseActor
}

type Timestamp struct {
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at;type:timestamp;not null;autoCreateTime;default:NOW();->"`
	UpdatedAt *time.Time `json:"updated_at" gorm:"column:updated_at;type:timestamp ON UPDATE CURRENT_TIMESTAMP;null;autoUpdateTime"`
}

type BaseActor struct {
	CreatedBy   string `json:"created_by" gorm:"column:created_by;type:varchar(100);index:idx_created_by"`
	CreatedByID string `json:"created_by_id" gorm:"column:created_by_id;type:varchar(100);index:idx_created_by;index:idx_created_by_id"`
	UpdatedBy   string `json:"updated_by" gorm:"column:updated_by;type:varchar(100);null;index:idx_updated_by"`
	UpdatedByID string `json:"updated_by_id" gorm:"column:updated_by_id;type:varchar(100);null;index:idx_updated_by;index:idx_updated_by_id"`
}

type SoftDelete struct {
	DeletedAt gorm.DeletedAt `json:"deleted_at" gorm:"column:deleted_at;type:timestamp;null"`
}

func (m *BaseEntityUuid) SetUUID() *BaseEntityUuid {
	m.UID = new(uuid.UUID)
	*m.UID = uuid.New()
	return m
}

func (m *BaseEntityUuid) BeforeCreate(tx *gorm.DB) error {
	m.SetUUID()
	return nil
}

func (m *BaseEntitySF) BeforeCreate(tx *gorm.DB) (err error) {
	m.SetID()
	return
}

func (m *BaseEntitySF) SetID() *BaseEntitySF {
	m.ID = app.GetSnowflakeNode(*m).Generate().Int64()
	return m
}

type Sign interface {
	GetSignKey() string
	GetSignData() string
}

type Signable struct {
	IsValid   int    `json:"is_valid" gorm:"-"`
	Signature string `json:"signature" gorm:"column:signature;type:varchar(100);not null"`
}

func (m *Signable) SetSignature(s Sign) {
	m.Signature = crypt.HmacSHA256(s.GetSignKey(), s.GetSignData())
	m.IsValid = 1
}

func (m *Signable) VerifySignature(s Sign) bool {
	return m.Signature == crypt.HmacSHA256(s.GetSignKey(), s.GetSignData())
}

func (m *Signable) SyncSignatureValidation(s Sign) {
	m.IsValid = 0
	if m.VerifySignature(s) {
		m.IsValid = 1
	}
}

type Activable struct {
	IsActive    int        `json:"is_active" gorm:"column:is_active;not null;default:0"`
	ActivatedAt *time.Time `json:"activated_at" gorm:"column:activated_at;type:timestamp;null"`
}

func (m *Activable) ActiveSyncDate() {
	if m.IsActive == 0 && m.ActivatedAt != nil {
		m.ActivatedAt = nil
	} else if m.IsActive == 1 && m.ActivatedAt == nil {
		nwTime := time.Now()
		m.ActivatedAt = &nwTime
	}
}

type Suspendable struct {
	IsSuspended int        `json:"is_suspended" gorm:"column:is_suspended;not null;default:0"`
	SuspendedAt *time.Time `json:"suspended_at" gorm:"column:suspended_at;type:timestamp;null"`
}

func (m *Suspendable) SuspendSyncDate() {
	if m.IsSuspended == 0 && m.SuspendedAt != nil {
		m.SuspendedAt = nil
	} else if m.IsSuspended == 1 && m.SuspendedAt == nil {
		nwTime := time.Now()
		m.SuspendedAt = &nwTime
	}
}

type Processable struct {
	IsProcessed int        `json:"is_processed" gorm:"column:is_processed;not null;default:0"`
	ProcessedAt *time.Time `json:"processed_at" gorm:"column:processed_at;type:timestamp;null"`
}

func (m *Processable) ProcessSyncDate() {
	if m.IsProcessed == 0 && m.ProcessedAt != nil {
		m.ProcessedAt = nil
	} else if m.IsProcessed == 1 && m.ProcessedAt == nil {
		nwTime := time.Now()
		m.ProcessedAt = &nwTime
	}
}

type Completable struct {
	IsCompleted int        `json:"is_completed" gorm:"column:is_completed;not null;default:0"`
	CompletedAt *time.Time `json:"completed_at" gorm:"column:completed_at;type:timestamp;null"`
}

func (m *Completable) CompleteSyncDate() {
	if m.IsCompleted == 0 && m.CompletedAt != nil {
		m.CompletedAt = nil
	} else if m.IsCompleted == 1 && m.CompletedAt == nil {
		nwTime := time.Now()
		m.CompletedAt = &nwTime
	}
}

type Failable struct {
	IsFailed int        `json:"is_failed" gorm:"column:is_failed;not null;default:0"`
	FailedAt *time.Time `json:"failed_at" gorm:"column:failed_at;type:timestamp;null"`
}

func (m *Failable) FailSyncDate() {
	if m.IsFailed == 0 && m.FailedAt != nil {
		m.FailedAt = nil
	} else if m.IsFailed == 1 && m.FailedAt == nil {
		nwTime := time.Now()
		m.FailedAt = &nwTime
	}
}

type Cancelable struct {
	IsCanceled int        `json:"is_canceled" gorm:"column:is_canceled;not null;default:0"`
	CanceledAt *time.Time `json:"canceled_at" gorm:"column:canceled_at;type:timestamp;null"`
}

func (m *Cancelable) CancelSyncDate() {
	if m.IsCanceled == 0 && m.CanceledAt != nil {
		m.CanceledAt = nil
	} else if m.IsCanceled == 1 && m.CanceledAt == nil {
		nwTime := time.Now()
		m.CanceledAt = &nwTime
	}
}

type Submittable struct {
	IsSubmitted int        `json:"is_submitted" gorm:"column:is_submitted;not null;default:0"`
	SubmittedAt *time.Time `json:"submitted_at" gorm:"column:submitted_at;type:timestamp;null"`
}

func (m *Submittable) SubmitSyncDate() {
	if m.IsSubmitted == 0 && m.SubmittedAt != nil {
		m.SubmittedAt = nil
	} else if m.IsSubmitted == 1 && m.SubmittedAt == nil {
		nwTime := time.Now()
		m.SubmittedAt = &nwTime
	}
}

type SubmitCompletable struct {
	IsSubmitCompleted int        `json:"is_submit_completed" gorm:"column:is_submit_completed;not null;default:0"`
	SubmitCompletedAt *time.Time `json:"submit_completed_at" gorm:"column:submit_completed_at;type:timestamp;null"`
}

func (m *SubmitCompletable) SubmitCompleteSyncDate() {
	if m.IsSubmitCompleted == 0 && m.SubmitCompletedAt != nil {
		m.SubmitCompletedAt = nil
	} else if m.IsSubmitCompleted == 1 && m.SubmitCompletedAt == nil {
		nwTime := time.Now()
		m.SubmitCompletedAt = &nwTime
	}
}

type Voidable struct {
	IsVoided int        `json:"is_voided" gorm:"column:is_voided;not null;default:0"`
	VoidedAt *time.Time `json:"voided_at" gorm:"column:voided_at;type:timestamp;null"`
}

func (m *Voidable) VoidSyncDate() {
	if m.IsVoided == 0 && m.VoidedAt != nil {
		m.VoidedAt = nil
	} else if m.IsVoided == 1 && m.VoidedAt == nil {
		nwTime := time.Now()
		m.VoidedAt = &nwTime
	}
}

type Trackable struct {
	IsTracked int        `json:"is_tracked" gorm:"column:is_tracked;not null;default:0"`
	TrackedAt *time.Time `json:"tracked_at" gorm:"column:tracked_at;type:timestamp;null"`
}

func (m *Trackable) TrackSyncDate() {
	if m.IsTracked == 0 && m.TrackedAt != nil {
		m.TrackedAt = nil
	} else if m.IsTracked == 1 && m.TrackedAt == nil {
		nwTime := time.Now()
		m.TrackedAt = &nwTime
	}
}

type Lockable struct {
	IsLocked int        `json:"is_locked" gorm:"column:is_locked;not null;default:0"`
	LockedAt *time.Time `json:"locked_at" gorm:"column:locked_at;type:timestamp;null"`
}

func (m *Lockable) LockSyncDate() {
	if m.IsLocked == 0 && m.LockedAt != nil {
		m.LockedAt = nil
	} else if m.IsLocked == 1 && m.LockedAt == nil {
		nwTime := time.Now()
		m.LockedAt = &nwTime
	}
}

type Approvable struct {
	IsApproved   int              `json:"is_approved" gorm:"column:is_approved;not null;default:0"`
	ApprovedAt   *time.Time       `json:"approved_at" gorm:"column:approved_at;type:timestamp;null"`
	ApprovedBy   datatype.MapJSON `json:"approved_by" gorm:"column:approved_by;type:JSON"`
	ApprovedNote string           `json:"approved_note" gorm:"column:approved_note;type:text"`
}

func (m *Approvable) ApprovedSyncDate() {
	if m.IsApproved == 0 && m.ApprovedAt != nil {
		m.ApprovedAt = nil
	} else if m.IsApproved == 1 && m.ApprovedAt == nil {
		nwTime := time.Now()
		m.ApprovedAt = &nwTime
	}
}

type Rejectable struct {
	IsRejected   int              `json:"is_rejected" gorm:"column:is_rejected;not null;default:0"`
	RejectedAt   *time.Time       `json:"rejected_at" gorm:"column:rejected_at;type:timestamp;null"`
	RejectedBy   datatype.MapJSON `json:"rejected_by" gorm:"column:rejected_by;type:JSON"`
	RejectedNote string           `json:"rejected_note" gorm:"column:rejected_note;type:text"`
}

func (m *Rejectable) RejectedSyncDate() {
	if m.IsRejected == 0 && m.RejectedAt != nil {
		m.RejectedAt = nil
	} else if m.IsRejected == 1 && m.RejectedAt == nil {
		nwTime := time.Now()
		m.RejectedAt = &nwTime
	}
}

type Scheduleable struct {
	ScheduleAt    *time.Time `json:"schedule_at" gorm:"column:schedule_at;type:timestamp;null"`
	ScheduleNote  string     `json:"schedule_note" gorm:"column:schedule_note;type:text"`
	ScheduleRunAt *time.Time `json:"schedule_run_at" gorm:"column:schedule_run_at;type:timestamp;null"`
}

func (m *Scheduleable) ScheduleRun() bool {
	return m.ScheduleAt == nil || (m.ScheduleAt != nil && m.ScheduleAt.UnixMilli() <= time.Now().UnixMilli())
}
