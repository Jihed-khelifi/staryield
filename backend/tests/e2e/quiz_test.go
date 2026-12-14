package e2e

import (
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/google/uuid"
	"testing"
	"time"
)

func TestQuizReport(t *testing.T) {
	e := newEnv(t)
	e.calcStart()
	admin := e.createAdmin()
	guest := e.client()
	aid, attempt := uuid.NewString(), uuid.NewString()
	event := func(step, action string) map[string]any {
		return e.calcEvent("quiz_progress", aid, "/en/start?secret", "fr", map[string]any{"step": step, "action": action, "attempt": attempt, "device": "phone", "entry": "standard", "duration_ms": 420, "answer": "private"})
	}
	from := e.clock.Now().Add(-time.Hour)
	query := "/api/v1/admin/analytics/quiz?device=phone&locale=fr&from=" + from.Format(time.RFC3339) + "&to=" + from.Add(3*time.Hour).Format(time.RFC3339)
	guest.must(403, "GET", query, nil, nil)
	admin.must(422, "GET", query+"&entry=bad", nil, nil)
	var res struct {
		Items []repository.QuizRow `json:"items"`
	}
	read := func() repository.QuizRow {
		admin.must(200, "GET", query, nil, &res)
		for _, row := range res.Items {
			if row.Kind == "total" {
				return row
			}
		}
		t.Fatal("no summary")
		return repository.QuizRow{}
	}
	base := read()
	e.postEvents(guest, event("welcome", "view"), event("welcome", "view"), event("welcome", "advance"), event("topic", "view"), event("topic", "invalid"), event("topic", "advance"), event("result", "view"), event("signup", "view"), event("bogus", "view"))
	e.waitEvents("anonymous_id=?", 8, aid)
	e.clock.Advance(time.Minute)
	e.registerWith(guest, uniq("quiz")+"@example.com", map[string]any{"anonymous_id": aid}, "fr")
	out := read()
	if out.Reached != base.Reached+1 || out.Completed != base.Completed+1 || out.Signups != base.Signups+1 || out.Buyers != base.Buyers {
		t.Fatalf("totals before %+v, after %+v", base, out)
	}
	var n int64
	e.app.DB.Raw(`SELECT count(*) FROM analytics_events WHERE anonymous_id=? AND path='/start' AND properties->>'answer' IS NULL`, aid).Scan(&n)
	if n != 8 {
		t.Fatalf("expected only eight redacted events, got %d", n)
	}
	e.ensurePacks()
	guest.buyCredits(250)
	e.clock.Advance(time.Minute)
	e.postEvents(guest, event("matches", "view"), event("handoff", "view"))
	e.waitEvents("anonymous_id=?", 10, aid)
	settledChat(t, e, e.createPsychic(40), guest)
	if r := read(); r.Chats != base.Chats+1 || r.Buyers != base.Buyers {
		t.Fatalf("pre-chat purchase included or missing chat: %+v", r)
	}
	e.clock.Advance(time.Minute)
	guest.buyCredits(600)
	if r := read(); r.Buyers != base.Buyers+1 || r.Revenue <= base.Revenue {
		t.Fatalf("missing paid outcome: %+v", r)
	}
	for _, row := range res.Items {
		if row.Kind == "step" && row.Label == "topic" && row.Invalid >= 1 && row.MedianMS == 420 {
			return
		}
	}
	t.Fatalf("missing topic stats %+v", res.Items)
}

func TestQuizReportScale(t *testing.T) {
	e := newEnv(t)
	admin := e.createAdmin()
	stamp := e.clock.Now().Add(-48 * time.Hour)
	prefix := uuid.NewString()
	t.Cleanup(func() { e.app.DB.Exec("DELETE FROM analytics_events WHERE session_key = ?", prefix) })
	if err := e.app.DB.Exec(`INSERT INTO analytics_events(event_id,name,source,occurred_at,anonymous_id,session_key,locale,properties)
 SELECT gen_random_uuid(),'web.quiz_progress','client',?::timestamptz+s.ordinal*interval '1 second',?||n::text,?,'es',
 jsonb_build_object('attempt',md5(?||n::text)::uuid,'step',step,'action',action,'device','phone','entry','prefilled')
 FROM generate_series(1,5000)n CROSS JOIN (VALUES (1,'welcome','view'),(2,'welcome','advance'),(3,'result','view')) s(ordinal,step,action)
 WHERE ordinal<3 OR n%2=0`, stamp, prefix, prefix, prefix).Error; err != nil {
		t.Fatal(err)
	}
	var out struct{ Items []repository.QuizRow }
	start := time.Now()
	admin.must(200, "GET", "/api/v1/admin/analytics/quiz?entry=prefilled&locale=es&device=phone&from="+stamp.Add(-time.Minute).Format(time.RFC3339)+"&to="+stamp.Add(time.Minute).Format(time.RFC3339), nil, &out)
	for _, r := range out.Items {
		if r.Kind == "total" && r.Started == 5000 && r.Completed == 2500 && r.MedianMS == 1000 {
			t.Logf("5000 quiz attempts in %v", time.Since(start))
			return
		}
	}
	t.Fatal(out.Items)
}
