package service

import (
	"fmt"
	"sort"
	"time"

	"github.com/robaa12/goorder-backend/internal/pkg/logger"
)

func LogPromotionEvent(event string, fields map[string]interface{}) {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	msg := event
	for _, k := range keys {
		msg += fmt.Sprintf(" %s=%v", k, fields[k])
	}
	logger.Info(msg)
}

func LogEvaluationLatency(start time.Time, campaignCount int, appliedCount int) {
	duration := time.Since(start)
	LogPromotionEvent("promotion_evaluation_completed", map[string]interface{}{
		"latency_ms":       duration.Milliseconds(),
		"campaign_count":   campaignCount,
		"applied_count":    appliedCount,
		"within_sla_300ms": duration <= 300*time.Millisecond,
	})
}

func LogRedemptionCommit(orderID string, committedCount int, idempotencyKey string) {
	LogPromotionEvent("promotion_redemption_committed", map[string]interface{}{
		"order_id":        orderID,
		"committed_count": committedCount,
		"idempotency_key": idempotencyKey,
	})
}
