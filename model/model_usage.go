package model

import (
	"gorm.io/gorm"
)

type ModelUsageTotal struct {
	ModelName string `json:"model_name"`
	Requests  int64  `json:"requests"`
	Tokens    int64  `json:"tokens"`
}

// GetModelUsageTotals sums requests and tokens per model, including models
// that used no tokens.
func GetModelUsageTotals(startTime int64, endTime int64) ([]ModelUsageTotal, error) {
	var rows []ModelUsageTotal
	query := DB.Table("quota_data").
		Select("model_name, sum(count) as requests, sum(token_used) as tokens").
		Where("model_name <> ''").
		Group("model_name")
	query = applyModelUsageTimeRange(query, startTime, endTime)
	err := query.Find(&rows).Error
	return rows, err
}

func applyModelUsageTimeRange(query *gorm.DB, startTime int64, endTime int64) *gorm.DB {
	if startTime > 0 {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime > 0 {
		query = query.Where("created_at <= ?", endTime)
	}
	return query
}
