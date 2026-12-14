package repository

import (
	"context"
	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"time"
)

type QuizFilter struct{ Device, Locale, Entry string }

type QuizRow struct {
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	Reached     int64  `json:"reached"`
	Advanced    int64  `json:"advanced"`
	Back        int64  `json:"back"`
	Invalid     int64  `json:"invalid"`
	Exits       int64  `json:"exits"`
	MedianMS    int64  `json:"median_ms"`
	Started     int64  `json:"started"`
	Completed   int64  `json:"completed"`
	Signups     int64  `json:"signups"`
	Matches     int64  `json:"matches"`
	Unavailable int64  `json:"unavailable"`
	Chats       int64  `json:"chats"`
	Buyers      int64  `json:"buyers"`
	Revenue     int64  `json:"revenue_usd_cents"`
}

// One snapshot for steps, cohorts and verified outcomes. Postgres grouping sets
// avoid a separate scan for every breakdown. Never return an individual journey.
func (r *GormAnalyticsRepository) Quiz(ctx context.Context, from, to time.Time, f QuizFilter) ([]QuizRow, error) {
	var rows []QuizRow
	err := database.Conn(ctx, r.db).Raw(`
 WITH events AS (
   SELECT anonymous_id aid, properties->>'attempt' attempt, properties->>'step' step,
     properties->>'action' action, properties->>'entry' entry, properties->>'device' device,
     locale, user_id, occurred_at ts, id,
     CASE WHEN properties->>'duration_ms' ~ '^[0-9]{1,7}$' THEN (properties->>'duration_ms')::int END duration
   FROM analytics_events WHERE name='web.quiz_progress' AND source='client'
     AND occurred_at >= ? AND occurred_at < ? AND anonymous_id <> ''
 ), visits AS (
   SELECT aid,attempt,ts,step,action,id,user_id,duration,
     min(ts) FILTER (WHERE step='welcome' AND action='view') OVER (PARTITION BY aid,attempt) landing,
     first_value(locale) OVER visit AS locale, first_value(device) OVER visit AS device,
     first_value(entry) OVER visit AS entry
   FROM events WINDOW visit AS (PARTITION BY aid,attempt ORDER BY
     (step='welcome' AND action='view') DESC, ts,id)
 ), steps AS MATERIALIZED (
   SELECT aid,attempt,step,landing,locale,device,entry,min(ts) FILTER(WHERE action='view') seen,
     min(ts) FILTER(WHERE action='advance') advanced,
     bool_or(action='invalid') invalid, bool_or(action='exit') exited, bool_or(action='back') back,
     min(duration) FILTER(WHERE action='advance') duration,
     (array_agg(user_id ORDER BY ts,id) FILTER (WHERE user_id IS NOT NULL))[1] uid
   FROM visits WHERE ts>=landing
   GROUP BY aid,attempt,step,landing,locale,device,entry HAVING bool_or(action='view')
 ), attempts AS (
   SELECT aid,attempt,landing,locale,device,entry,min(advanced) FILTER(WHERE step='welcome') started,
      min(seen) FILTER(WHERE step='result') result_at,
      min(seen) FILTER(WHERE step='signup') gate,
      min(seen) FILTER(WHERE step='matches') matches,
      min(seen) FILTER(WHERE step='unavailable') unavailable,
      min(seen) FILTER(WHERE step='handoff') handoff,
      (array_agg(uid ORDER BY seen) FILTER(WHERE uid IS NOT NULL AND step IN ('matches','unavailable','handoff')))[1] uid
   FROM steps GROUP BY aid,attempt,landing,locale,device,entry
 ), cohort AS (
   SELECT a.aid,a.attempt,a.landing,a.locale,a.device,a.entry,a.started,a.result_at,a.matches,a.unavailable,a.handoff, a.gate,
     coalesce(a.uid,w.user_id) uid,
     CASE WHEN w.utm_source ~ '^[a-zA-Z0-9_-]{1,40}$' THEN lower(w.utm_source) ELSE 'direct / unknown' END channel
   FROM attempts a
   LEFT JOIN web_visitors w ON w.anonymous_id=a.aid AND (a.uid IS NULL OR a.uid=w.user_id)
 ), windows AS (
   SELECT *, least(?,landing+interval '24 hours',
     CASE WHEN uid IS NOT NULL THEN lead(landing) OVER(PARTITION BY uid ORDER BY landing,attempt) END) deadline
   FROM cohort
 ), filtered AS MATERIALIZED (
   SELECT * FROM windows WHERE (''=? OR device=?) AND (''=? OR locale=?) AND (''=? OR entry=?)
 ), outcomes AS (
   SELECT f.*, u.created_at signup, c.chat, p.buyer, p.revenue
   FROM filtered f
   LEFT JOIN users u ON u.id=f.uid AND u.role='client' AND u.created_at>=f.gate AND u.created_at<f.deadline
   LEFT JOIN LATERAL (
     SELECT min(started_at) chat FROM chat_sessions
     WHERE f.handoff>=f.result_at AND f.result_at>=f.started AND client_id=f.uid AND started_at>=f.handoff AND started_at<f.deadline
   ) c ON TRUE
   LEFT JOIN LATERAL (
     SELECT min(completed_at) buyer, sum(price_cents) FILTER(WHERE currency='USD') revenue
     FROM credit_purchases WHERE user_id=f.uid AND status='succeeded'
       AND completed_at>=c.chat AND completed_at<f.deadline
   ) p ON TRUE
 ), totals AS (
   SELECT CASE WHEN grouping(day)=0 THEN 'day' WHEN grouping(device)=0 THEN 'device'
      WHEN grouping(locale)=0 THEN 'locale' WHEN grouping(entry)=0 THEN 'entry'
      WHEN grouping(channel)=0 THEN 'source' ELSE 'total' END kind,
      coalesce(day,device,locale,entry,channel,'all') label,count(*) reached,
      0 advanced,0 back,0 invalid,0 exits,
      coalesce(percentile_cont(.5) WITHIN GROUP(ORDER BY extract(epoch FROM result_at-started)*1000)
        FILTER(WHERE result_at>=started),0)::bigint median_ms,
      count(started) started,count(*) FILTER(WHERE result_at>=started) completed,
      count(signup) FILTER(WHERE gate>=result_at AND result_at>=started) signups,
      count(matches) matches,count(unavailable) unavailable,count(chat) chats,count(buyer) buyers,
      coalesce(sum(revenue),0)::bigint revenue
   FROM (SELECT *,to_char(landing AT TIME ZONE 'Europe/Rome','YYYY-MM-DD') AS day FROM outcomes) dated
   GROUP BY GROUPING SETS ((),(day),(device),(locale),(entry),(channel))
 )
 SELECT * FROM totals
 UNION ALL
 SELECT 'step',s.step,count(*),count(*) FILTER(WHERE s.advanced>=s.seen),
   count(*) FILTER(WHERE s.back),count(*) FILTER(WHERE s.invalid),count(*) FILTER(WHERE s.exited),
   coalesce(percentile_cont(.5) WITHIN GROUP(ORDER BY s.duration),0)::bigint,
   0,0,0,0,0,0,0,0
 FROM steps s WHERE (''=? OR device=?) AND (''=? OR locale=?) AND (''=? OR entry=?) GROUP BY s.step
 ORDER BY kind,label`, from, to, to, f.Device, f.Device, f.Locale, f.Locale, f.Entry, f.Entry, f.Device, f.Device, f.Locale, f.Locale, f.Entry, f.Entry).Scan(&rows).Error
	return rows, err
}
