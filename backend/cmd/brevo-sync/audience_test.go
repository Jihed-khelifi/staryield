package main

import (
	"os"
	"testing"

	"github.com/Jihed-khelifi/staryield/backend/internal/security"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestAudience(t *testing.T) {
	dsn := os.Getenv("STARYIELD_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("needs migrated test Postgres")
	}
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	tx := db.Begin()
	defer tx.Rollback()
	for _, table := range []string{"users", "user_profiles", "email_suppressions", "email_leads"} {
		if err := tx.Exec("CREATE TEMP TABLE " + table + " AS SELECT * FROM public." + table + " WITH NO DATA").Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{
		`INSERT INTO users(id,email,display_name,role,status,email_verified_at,adult_confirmed_at)
 SELECT gen_random_uuid(),i||'@example.org','Jo','client','active',CASE WHEN i<>2 THEN now() END,now() FROM generate_series(1,6) i`,
		`INSERT INTO user_profiles(user_id,notify_email,notify_marketing) SELECT id,true,email<>'3@example.org' FROM users`,
		`UPDATE users SET age_restricted_at=now() WHERE email='6@example.org'`,
	} {
		if err := tx.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Exec("INSERT INTO email_suppressions(email_hash) VALUES (?)", security.Keyed("key", "4@example.org", 0)).Error; err != nil {
		t.Fatal(err)
	}
	if err := tx.Exec("INSERT INTO email_leads(email_hash,marketing_status) VALUES (?,'unsubscribed')", security.Keyed("key", "5@example.org", 0)).Error; err != nil {
		t.Fatal(err)
	}
	got, err := audience(t.Context(), tx, "key")
	if err != nil || len(got) != 1 || got["1@example.org"].DisplayName != "Jo" {
		t.Fatal(got, err)
	}
}
