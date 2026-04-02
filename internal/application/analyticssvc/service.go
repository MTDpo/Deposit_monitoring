package analyticssvc

import (
	"context"

	"rf-deposit-monitor/internal/domain/analytics"
	"rf-deposit-monitor/internal/ports"
)

// Service тянет факты из SQL, остальное считаем в домене analytics (плюс опционально инфляция из конфига).
type Service struct {
	reader                      ports.DepositAnalyticsReader
	inflationAnnualByCurrency   map[string]float64
}

func NewService(reader ports.DepositAnalyticsReader, inflationAnnualByCurrency map[string]float64) *Service {
	if inflationAnnualByCurrency == nil {
		inflationAnnualByCurrency = map[string]float64{}
	}
	return &Service{reader: reader, inflationAnnualByCurrency: inflationAnnualByCurrency}
}

// UserReport — то, что отдаём на GET /analytics.
func (s *Service) UserReport(ctx context.Context, userID string) (analytics.Report, error) {
	facts, err := s.reader.ListDepositFacts(ctx, userID)
	if err != nil {
		return analytics.Report{}, err
	}
	return analytics.BuildReport(facts, s.inflationAnnualByCurrency), nil
}
