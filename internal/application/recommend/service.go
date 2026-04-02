package recommendapp

import (
	"context"
	"fmt"
	"strings"

	"rf-deposit-monitor/internal/domain/recommend"
	"rf-deposit-monitor/internal/ports"
)

// Service — тонкая обвязка: тянем ListActiveByCurrency и отдаём в recommend.Rank.
type Service struct {
	catalog ports.CatalogReader
}

func NewService(catalog ports.CatalogReader) *Service {
	return &Service{catalog: catalog}
}

// Recommend — по сути Rank(products, req), валюта из req (дефолт RUB).
func (s *Service) Recommend(ctx context.Context, req recommend.Request) ([]recommend.ScoredOffer, error) {
	cur := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if cur == "" {
		cur = "RUB"
	}
	req.CurrencyCode = cur

	products, err := s.catalog.ListActiveByCurrency(ctx, cur)
	if err != nil {
		return nil, err
	}
	return recommend.Rank(products, req), nil
}

// ParseRisk — принимаем и латиницу, и пару русских синонимов.
func ParseRisk(s string) (recommend.RiskProfile, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "low", "низкий":
		return recommend.RiskLow, nil
	case "medium", "med", "средний", "средне":
		return recommend.RiskMedium, nil
	default:
		return "", fmt.Errorf("risk must be low or medium")
	}
}
