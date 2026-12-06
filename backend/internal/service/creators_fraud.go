package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// Fraud checks of the maintenance job (docs/creator-program.md §1). Each check
// opens a flag (idempotent on its dedupe key) that holds the creator's payouts;
// nothing is deleted and nobody is e-mailed (the admin's Fraud warnings page
// lists open flags). Farming also marks the sign-ups suspect.

const (
	farmingWindow = 24 * time.Hour
	// leakWindow is how far back code sign-ups are checked each pass.
	leakWindow = 48 * time.Hour
)

// farmingGroup is the sign-ups of one creator that share an IP hash or browser.
type farmingGroup struct {
	creatorID uuid.UUID
	kind, key string
	customers []uuid.UUID
}

// groupFarming groups the repository's rows (ordered by creator, kind, key).
func groupFarming(rows []repository.FarmingRow) []farmingGroup {
	var out []farmingGroup
	idx := map[string]int{}
	for _, r := range rows {
		k := r.CreatorID.String() + "|" + r.Kind + "|" + r.Key
		i, ok := idx[k]
		if !ok {
			i = len(out)
			idx[k] = i
			out = append(out, farmingGroup{creatorID: r.CreatorID, kind: r.Kind, key: r.Key})
		}
		out[i].customers = append(out[i].customers, r.CustomerID)
	}
	return out
}

// spikeExceeded is the refund spike rule: more than percent of the month's
// attributed gross was taken back, with at least minPayments reversed payments.
func spikeExceeded(r repository.SpikeRow, percent, minPayments int) bool {
	return r.Reversed >= int64(minPayments) && r.GrossCents > 0 && r.ReversedCents*100 > int64(percent)*r.GrossCents
}

// CheckFarming flags creators whose sign-ups look like free-minute farming.
func (s *CreatorService) CheckFarming(ctx context.Context) error {
	rules := s.program(ctx).Fraud
	if rules.FarmingSignupsPerIP < 2 {
		return nil
	}
	now := s.d.Clock.Now()
	rows, err := s.d.Repo.FarmingRows(ctx, now.Add(-farmingWindow), rules.FarmingSignupsPerIP)
	if err != nil {
		return err
	}
	var suspects []uuid.UUID
	for _, g := range groupFarming(rows) {
		suspects = append(suspects, g.customers...)
		s.openFlag(ctx, &domain.CreatorFlag{ID: domain.NewID(), CreatorID: g.creatorID, Kind: domain.FlagFarming, Status: domain.FlagOpen,
			Details:   domain.JSONMap{"group": g.kind, "signups": len(g.customers), "window_hours": int(farmingWindow / time.Hour)},
			DedupeKey: fmt.Sprintf("free_minute_farming:%s:%s:%s", g.creatorID, g.kind, g.key), CreatedAt: now, UpdatedAt: now})
	}
	for start := 0; start < len(suspects); start += 500 {
		if err := s.d.Repo.MarkSuspect(ctx, suspects[start:min(start+500, len(suspects))]); err != nil {
			return err
		}
	}
	return nil
}

// CheckCodeLeak flags codes that sign-ups used after arriving from a coupon site.
func (s *CreatorService) CheckCodeLeak(ctx context.Context) error {
	rules := s.program(ctx).Fraud
	if !rules.CodeLeak || len(rules.CouponHosts) == 0 {
		return nil
	}
	hosts := make([]string, 0, len(rules.CouponHosts))
	for _, h := range rules.CouponHosts {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			hosts = append(hosts, h)
		}
	}
	now := s.d.Clock.Now()
	rows, err := s.d.Repo.CodeLeakRows(ctx, now.Add(-leakWindow), hosts)
	if err != nil {
		return err
	}
	type key struct {
		creator uuid.UUID
		code    string
		host    string
	}
	counts := map[key]int{}
	var order []key
	for _, r := range rows {
		k := key{r.CreatorID, r.Code, r.Host}
		if counts[k] == 0 {
			order = append(order, k)
		}
		counts[k]++
	}
	for _, k := range order {
		s.openFlag(ctx, &domain.CreatorFlag{ID: domain.NewID(), CreatorID: k.creator, Kind: domain.FlagCodeLeak, Status: domain.FlagOpen,
			Details:   domain.JSONMap{"code": k.code, "host": k.host, "signups": counts[k]},
			DedupeKey: fmt.Sprintf("code_leak:%s:%s:%s", k.creator, k.code, k.host), CreatedAt: now, UpdatedAt: now})
	}
	return nil
}

// CheckRefundSpikes flags creators whose month of attributed sales is taken
// back too often. Only creators with a reversal in the month are measured.
func (s *CreatorService) CheckRefundSpikes(ctx context.Context) error {
	rules := s.program(ctx).Fraud
	if rules.RefundSpikePercent <= 0 {
		return nil
	}
	now := s.d.Clock.Now()
	n := now.In(italyZone)
	from := time.Date(n.Year(), n.Month(), 1, 0, 0, 0, 0, italyZone)
	to := from.AddDate(0, 1, 0)
	ids, err := s.d.Repo.RefundActiveCreators(ctx, from)
	if err != nil || len(ids) == 0 {
		return err
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
	for start := 0; start < len(ids); start += 500 {
		rows, err := s.d.Repo.RefundSpikeRows(ctx, ids[start:min(start+500, len(ids))], from, to)
		if err != nil {
			return err
		}
		for _, r := range rows {
			if !spikeExceeded(r, rules.RefundSpikePercent, rules.RefundSpikeMinPays) {
				continue
			}
			s.openFlag(ctx, &domain.CreatorFlag{ID: domain.NewID(), CreatorID: r.CreatorID, Kind: domain.FlagRefundSpike, Status: domain.FlagOpen,
				Details: domain.JSONMap{"month": from.Format("2006-01"), "gross_cents": r.GrossCents, "reversed_cents": r.ReversedCents,
					"reversed_payments": r.Reversed, "payments": r.Payments},
				DedupeKey: fmt.Sprintf("refund_spike:%s:%s", r.CreatorID, from.Format("2006-01")), CreatedAt: now, UpdatedAt: now})
		}
	}
	return nil
}
