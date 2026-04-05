package service

import "strings"

type VoucherService interface {
	NormalizeCode(code string) string
}

type voucherService struct{}

func NewVoucherService() VoucherService {
	return &voucherService{}
}

func (s *voucherService) NormalizeCode(code string) string {
	normalized := strings.TrimSpace(code)
	normalized = strings.Join(strings.Fields(normalized), " ")
	return strings.ToUpper(normalized)
}
