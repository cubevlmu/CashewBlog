package service

import (
	"context"
	"time"

	"github.com/cubevlmu/CashewBlog/internal/model"
)

type SecurityAlertDto struct {
	Id             int64      `json:"id"`
	Category       string     `json:"category"`
	Severity       string     `json:"severity"`
	SourceIp       string     `json:"sourceIp"`
	Path           string     `json:"path"`
	Message        string     `json:"message"`
	Count          int        `json:"count"`
	FirstSeenAt    time.Time  `json:"firstSeenAt"`
	LastSeenAt     time.Time  `json:"lastSeenAt"`
	AcknowledgedAt *time.Time `json:"acknowledgedAt"`
}

type SecurityAlertPageDto struct {
	Items       []SecurityAlertDto `json:"items"`
	Offset      int                `json:"offset"`
	Limit       int                `json:"limit"`
	TotalCount  int64              `json:"totalCount"`
	ActiveCount int64              `json:"activeCount"`
}

func (r *SecurityAlertRecorder) List(ctx context.Context, includeAcknowledged bool, severity, category string, offset, limit int) (SecurityAlertPageDto, error) {
	gdb := r.dbm.Get()
	if gdb == nil {
		return SecurityAlertPageDto{}, ErrSetupRequired()
	}

	if limit < 1 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	q := gdb.WithContext(ctx).Model(&model.SecurityAlert{})
	if !includeAcknowledged {
		q = q.Where("\"AcknowledgedAt\" IS NULL")
	}
	if severity == "Critical" || severity == "Warning" {
		q = q.Where("\"Severity\" = ?", severity)
	}
	if category != "" {
		q = q.Where("\"Category\" = ?", category)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return SecurityAlertPageDto{}, err
	}

	var active int64
	if err := gdb.WithContext(ctx).Model(&model.SecurityAlert{}).Where("\"AcknowledgedAt\" IS NULL").Count(&active).Error; err != nil {
		return SecurityAlertPageDto{}, err
	}

	var rows []model.SecurityAlert
	if err := q.Order("\"LastSeenAt\" DESC, \"Id\" DESC").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return SecurityAlertPageDto{}, err
	}

	items := make([]SecurityAlertDto, len(rows))
	for i, row := range rows {
		items[i] = SecurityAlertDto{
			Id:             row.ID,
			Category:       row.Category,
			Severity:       row.Severity,
			SourceIp:       row.SourceIP,
			Path:           row.Path,
			Message:        row.Message,
			Count:          row.Count,
			FirstSeenAt:    row.FirstSeenAt,
			LastSeenAt:     row.LastSeenAt,
			AcknowledgedAt: row.AcknowledgedAt,
		}
	}

	return SecurityAlertPageDto{
		Items:       items,
		Offset:      offset,
		Limit:       limit,
		TotalCount:  total,
		ActiveCount: active,
	}, nil
}

func (r *SecurityAlertRecorder) Acknowledge(ctx context.Context, id int64) error {
	gdb := r.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	res := gdb.WithContext(ctx).Model(&model.SecurityAlert{}).Where("\"Id\" = ?", id).Update("AcknowledgedAt", time.Now().UTC())
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound("Security alert not found.")
	}
	return nil
}

func (r *SecurityAlertRecorder) AcknowledgeAll(ctx context.Context) error {
	gdb := r.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	return gdb.WithContext(ctx).Model(&model.SecurityAlert{}).
		Where("\"AcknowledgedAt\" IS NULL").
		Update("AcknowledgedAt", time.Now().UTC()).Error
}

func (r *SecurityAlertRecorder) Delete(ctx context.Context, id int64) error {
	gdb := r.dbm.Get()
	if gdb == nil {
		return ErrSetupRequired()
	}
	res := gdb.WithContext(ctx).Delete(&model.SecurityAlert{}, "\"Id\" = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound("Security alert not found.")
	}
	return nil
}
