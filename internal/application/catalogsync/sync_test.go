package catalogsync_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"rf-deposit-monitor/internal/application/catalogsync"
	"rf-deposit-monitor/internal/domain/catalog"
)

type fakeScraper struct {
	name string
	out  []catalog.ScrapedOffer
	err  error
}

func (f *fakeScraper) Name() string { return f.name }

func (f *fakeScraper) Fetch(ctx context.Context) ([]catalog.ScrapedOffer, error) {
	_ = ctx
	if f.err != nil {
		return nil, f.err
	}
	return f.out, nil
}

type fakeWriter struct {
	got [][]catalog.ScrapedOffer
	err error
}

func (f *fakeWriter) UpsertScraped(ctx context.Context, offers []catalog.ScrapedOffer) error {
	_ = ctx
	if f.err != nil {
		return f.err
	}
	cp := make([]catalog.ScrapedOffer, len(offers))
	copy(cp, offers)
	f.got = append(f.got, cp)
	return nil
}

func TestSyncAll_partialFailureStillOK(t *testing.T) {
	t.Parallel()
	w := &fakeWriter{}
	svc := catalogsync.NewService(slog.Default(), w,
		&fakeScraper{name: "ok", out: []catalog.ScrapedOffer{{BankName: "A", ProductName: "P", RateAnnual: 10}}},
		&fakeScraper{name: "bad", err: errors.New("net down")},
	)
	err := svc.SyncAll(context.Background())
	if err != nil {
		t.Fatalf("expected nil when at least one source persisted: %v", err)
	}
	if len(w.got) != 1 || w.got[0][0].BankName != "A" {
		t.Fatalf("writer calls: %+v", w.got)
	}
}

func TestSyncAll_allSourcesFail(t *testing.T) {
	t.Parallel()
	w := &fakeWriter{}
	svc := catalogsync.NewService(slog.Default(), w,
		&fakeScraper{name: "a", err: errors.New("down")},
		&fakeScraper{name: "b", err: errors.New("timeout")},
	)
	err := svc.SyncAll(context.Background())
	if err == nil {
		t.Fatal("expected error when nothing persisted")
	}
	if len(w.got) != 0 {
		t.Fatalf("writer: %+v", w.got)
	}
}

func TestSyncAll_emptyOffersNoError(t *testing.T) {
	t.Parallel()
	w := &fakeWriter{}
	svc := catalogsync.NewService(slog.Default(), w,
		&fakeScraper{name: "empty", out: nil},
	)
	if err := svc.SyncAll(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(w.got) != 0 {
		t.Fatalf("writer: %+v", w.got)
	}
}
