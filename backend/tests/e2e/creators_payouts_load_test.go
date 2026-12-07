//go:build load

package e2e

import (
	"context"
	"testing"
	"time"

	"gorm.io/gorm"
)

// The monthly run over thousands of creators: the work per page of 500 creators is a handful of
// set-based statements, so the number of SELECTs grows with the pages, never with the creators.
// Run with: go test -tags load ./tests/e2e/ -run TestCreatorMonthlyPayoutRunAtScale
func TestCreatorMonthlyPayoutRunAtScale(t *testing.T) {
	const creators = 5000
	w := newPayoutWorld(t)
	w.setProvider("manual") // no provider call: the run's own cost is measured
	db := w.e.app.DB
	tag := uniq("scale")
	for _, q := range []string{
		`INSERT INTO creators (id, display_name, email, slug, platforms, status, invited_at, created_at, updated_at, tax_status)
			SELECT gen_random_uuid(), 'Scale ' || g, ? || '-' || g || '@load.staryield.test', ? || '-' || g, '[]'::jsonb, 'active', now(), now(), now(), 'external'
			FROM generate_series(1, ?) g`,
	} {
		if err := db.Exec(q, tag, tag, creators).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Exec(`INSERT INTO creator_payout_accounts (creator_id, country, currency, method, details_enc, hint)
		SELECT id, 'US', 'USD', 'manual', 'x', '****1234' FROM creators WHERE slug LIKE ? || '-%'`, tag).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO creator_ledger (id, creator_id, type, status, product, gross_cents, net_cents, rate_bps, amount_cents, approved_at, idempotency_key, created_at, updated_at)
		SELECT gen_random_uuid(), c.id, 'adjustment', 'approved', '', 0, 0, 0, 2500 + k, now(), 'scale:' || c.id || ':' || k, now(), now()
		FROM creators c CROSS JOIN generate_series(1, 3) k WHERE c.slug LIKE ? || '-%'`, tag).Error; err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// The synthetic creators have no terms: remove them (and their append-only ledger) so the
		// shared database stays usable. Needs the test database's superuser to skip the triggers.
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec("SET LOCAL session_replication_role = replica").Error; err != nil {
				return err
			}
			for _, q := range []string{
				"UPDATE creator_ledger SET payout_id = NULL WHERE creator_id IN (SELECT id FROM creators WHERE slug LIKE ?)",
				"DELETE FROM creator_payouts WHERE creator_id IN (SELECT id FROM creators WHERE slug LIKE ?)",
				"DELETE FROM creator_ledger WHERE creator_id IN (SELECT id FROM creators WHERE slug LIKE ?)",
				"DELETE FROM creator_payout_accounts WHERE creator_id IN (SELECT id FROM creators WHERE slug LIKE ?)",
				"DELETE FROM creators WHERE slug LIKE ?"} {
				if err := tx.Exec(q, tag+"-%").Error; err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Errorf("cleanup: %v", err)
		}
	})

	w.e.clock.Set(w.nextMonthFirst().Add(time.Hour))
	start := time.Now()
	log := recordSQL(w.e, func() {
		if err := w.e.app.Services.Creators.RunPayouts(context.Background()); err != nil {
			t.Fatal(err)
		}
	})
	took := time.Since(start)

	var made, lines int64
	db.Raw(`SELECT count(*) FROM creator_payouts p JOIN creators c ON c.id = p.creator_id WHERE c.slug LIKE ?`, tag+"-%").Scan(&made)
	db.Raw(`SELECT count(*) FROM creator_ledger l JOIN creators c ON c.id = l.creator_id WHERE c.slug LIKE ? AND l.payout_id IS NOT NULL`, tag+"-%").Scan(&lines)
	if made != creators || lines != 3*creators {
		t.Fatalf("payouts %d lines %d", made, lines)
	}
	counts := map[string]int{}
	log.mu.Lock()
	for _, q := range log.stmt {
		if len(q) > 110 {
			q = q[:110]
		}
		counts[q]++
	}
	log.mu.Unlock()
	for q, n := range counts {
		if n > 20 {
			t.Logf("%6d x %s", n, q)
		}
	}
	pages := (made+500-1)/500 + 1
	if n := int64(log.selects()); n > made+pages*14+20 {
		t.Fatalf("%d SELECTs for %d creators (%d pages): the run must not query per creator", n, creators, pages)
	}
	t.Logf("%d creators, %d SELECTs, %s", creators, log.selects(), took)
	if took > 90*time.Second {
		t.Fatalf("the run took %s", took)
	}
	if err := w.e.app.Services.Creators.RunPayouts(context.Background()); err != nil {
		t.Fatal(err)
	}
	var again int64
	db.Raw(`SELECT count(*) FROM creator_payouts p JOIN creators c ON c.id = p.creator_id WHERE c.slug LIKE ?`, tag+"-%").Scan(&again)
	if again != made {
		t.Fatalf("a second tick must change nothing: %d then %d", made, again)
	}
}
