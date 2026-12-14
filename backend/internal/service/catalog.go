package service

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/clock"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

// Directory limits.
const (
	catalogTTL         = 10 * time.Second
	browseDefaultSize  = 24
	browseMaxSize      = 48
	featuredDefault    = 3
	featuredMax        = 6
	featuredSkillCount = 3
	// ratingPrior is how many virtual reviews at the platform mean an
	// advisor's rating is blended with, so one 5-star review does not beat
	// hundreds of 4.9s ("most rated" means rated well by many).
	ratingPrior = 20.0
)

// AdvisorCard is an advisor as shown in directory and home cards.
type AdvisorCard struct {
	Slug            string   `json:"slug"`
	Name            string   `json:"name"`
	Headline        string   `json:"headline"`
	ImageURL        string   `json:"image_url"`
	Zodiac          string   `json:"zodiac"`
	Skills          []string `json:"skills"`
	Rating          float64  `json:"rating"`
	ReviewsCount    int      `json:"reviews_count"`
	ReadingsCount   int      `json:"readings_count"`
	YearsExperience int      `json:"years_experience"`
	RatePerMinute   int64    `json:"rate_per_minute"`
	Status          string   `json:"status"`
	Featured        bool     `json:"featured"`
}

// BrowseQuery filters the directory.
type BrowseQuery struct {
	Page     int
	PageSize int
	Status   string
	Search   string
	Skill    string
	Sort     string
}

// DirectorySummary covers the complete filtered set, before pagination.
// Unreviewed listings carry a placeholder score and have no weight.
type DirectorySummary struct {
	Online        int     `json:"online"`
	Readings      int64   `json:"readings"`
	AverageRating float64 `json:"average_rating"`
}

// BrowsePage is one numbered directory page.
type BrowsePage struct {
	Summary    DirectorySummary `json:"summary"`
	Items      []AdvisorCard    `json:"items"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	Total      int              `json:"total"`
	TotalPages int              `json:"total_pages"`
}

// FeaturedAdvisor is a home-page card with its call to action: "chat" when
// the advisor can take a session now, otherwise "waitlist".
type FeaturedAdvisor struct {
	AdvisorCard
	CTA string `json:"cta"`
}

// FeaturedList is the home page selection.
type FeaturedList struct {
	Summary     *PublicHighlights `json:"summary,omitempty"`
	Reviews     []ReviewExcerpt   `json:"reviews,omitempty"`
	Items       []FeaturedAdvisor `json:"items"`
	GeneratedAt time.Time         `json:"generated_at"`
}

// orderKey holds what the public order needs beyond the card itself
// (revisions 6.0, §26.3): the admin's tie-breakers, the last time the advisor
// was online and the review-weighted rating, computed once per snapshot.
type orderKey struct {
	weighted     float64
	featuredRank int
	sortOrder    int
	lastOnline   *time.Time
}

// PublicHighlights is computed with the advisor snapshot, never one query per card.
type PublicHighlights struct {
	Advisors      int     `json:"advisors"`
	Readings      int64   `json:"readings"`
	AverageRating float64 `json:"average_rating"`
	Reviews       int     `json:"reviews"`
}

type catalogSnap struct {
	highlights PublicHighlights
	cards      []AdvisorCard // as read; the public order is rank
	keys       []orderKey    // parallel to cards
	pos        map[uuid.UUID]int
	mean       float64 // mean rating of reviewed advisors
	builtAt    time.Time
	// rank is the public order (directory and home), computed once per
	// snapshot on first use (every status patch makes a new snapshot with a
	// fresh cache).
	rank *rankCache
}

type rankCache struct {
	once          sync.Once
	idx           []int
	price, rating sortedIndex
}

type sortedIndex struct {
	once sync.Once
	idx  []int
}

// Sorted views share the snapshot lifetime. Stable ties keep the public order.
func (snap *catalogSnap) directoryOrder(order string) []int {
	ranked := snap.ranked()
	var view *sortedIndex
	switch order {
	case "price":
		view = &snap.rank.price
	case "rating":
		view = &snap.rank.rating
	default:
		return ranked
	}
	view.once.Do(func() {
		view.idx = slices.Clone(ranked)
		sort.SliceStable(view.idx, func(i, j int) bool {
			a, b := snap.cards[view.idx[i]], snap.cards[view.idx[j]]
			if order == "price" {
				return a.RatePerMinute < b.RatePerMinute
			}
			if (a.ReviewsCount > 0) != (b.ReviewsCount > 0) {
				return a.ReviewsCount > 0
			}
			return a.ReviewsCount > 0 && a.Rating > b.Rating
		})
	})
	return view.idx
}

// AdvisorCatalog serves the public directory and the home selection from a
// short-lived in-memory snapshot, so traffic never fans out into per-request
// presence lookups or open-session scans. One rebuild runs at a time.
// Status changes published on this instance are patched into the snapshot
// in place (no rebuild); profile and listing edits mark it stale; anything
// else (other instances, ratings, expired presence) is picked up within the
// TTL.
type AdvisorCatalog struct {
	repo     repository.CatalogRepository
	statuses StatusLookup
	clock    clock.Clock
	ttl      time.Duration

	snap  atomic.Pointer[catalogSnap]
	stale atomic.Bool
	// gen counts in-place patches, so a rebuild that raced one is redone.
	gen   atomic.Uint64
	group singleflight.Group
}

// NewAdvisorCatalog wires the catalogue.
func NewAdvisorCatalog(repo repository.CatalogRepository, statuses StatusLookup, clk clock.Clock) *AdvisorCatalog {
	return &AdvisorCatalog{repo: repo, statuses: statuses, clock: clk, ttl: catalogTTL}
}

// MarkStale forces the next read to rebuild (directory data changed).
func (c *AdvisorCatalog) MarkStale() { c.stale.Store(true) }

// SetStatus patches one advisor's freshly published status into the
// snapshot without a rebuild. Advisors not in the snapshot (unlisted, or
// created since) are left to MarkStale and the TTL.
func (c *AdvisorCatalog) SetStatus(psychicID uuid.UUID, st domain.PresenceStatus) {
	c.gen.Add(1)
	now := c.clock.Now()
	for {
		cur := c.snap.Load()
		if cur == nil {
			return
		}
		i, ok := cur.pos[psychicID]
		if !ok || cur.cards[i].Status == string(st) {
			return
		}
		next := *cur
		next.cards = slices.Clone(cur.cards)
		next.keys = slices.Clone(cur.keys)
		// Same rule as the presence history: last online is the latest
		// moment the advisor was online or busy.
		if countsAsOnline(domain.PresenceStatus(cur.cards[i].Status)) || countsAsOnline(st) {
			next.keys[i].lastOnline = &now
		}
		next.cards[i].Status = string(st)
		next.rank = &rankCache{}
		if c.snap.CompareAndSwap(cur, &next) {
			return
		}
	}
}

func (c *AdvisorCatalog) fresh(snap *catalogSnap) bool {
	return snap != nil && !c.stale.Load() && c.clock.Now().Sub(snap.builtAt) < c.ttl
}

func (c *AdvisorCatalog) current(ctx context.Context) (*catalogSnap, error) {
	snap := c.snap.Load()
	if c.fresh(snap) {
		return snap, nil
	}
	v, err, _ := c.group.Do("catalog", func() (any, error) {
		// A concurrent build may have finished between the fast path and Do.
		if latest := c.snap.Load(); c.fresh(latest) {
			return latest, nil
		}
		// A request that is cancelled must not fail every caller waiting
		// on the shared rebuild.
		bctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		return c.build(bctx)
	})
	if err != nil {
		if snap != nil {
			warnErr(ctx, "catalog: rebuild failed, serving previous snapshot", err)
			return snap, nil
		}
		return nil, apperror.Internal(err)
	}
	return v.(*catalogSnap), nil
}

func (c *AdvisorCatalog) build(ctx context.Context) (*catalogSnap, error) {
	// Clear first: a change during the build marks it stale again.
	c.stale.Store(false)
	gen := c.gen.Load()
	rows, err := c.repo.ListedCards(ctx)
	if err != nil {
		c.stale.Store(true)
		return nil, err
	}
	list := make([]domain.Psychic, len(rows))
	for i, r := range rows {
		list[i] = domain.Psychic{UserID: r.UserID, Availability: r.Availability}
	}
	st, err := c.statuses(ctx, list)
	if err != nil {
		c.stale.Store(true)
		return nil, err
	}
	snap := &catalogSnap{cards: make([]AdvisorCard, len(rows)), keys: make([]orderKey, len(rows)),
		pos: make(map[uuid.UUID]int, len(rows)), builtAt: c.clock.Now(), rank: &rankCache{}}
	var sum float64
	var reviewed int
	snap.highlights.Advisors = len(rows)
	for i, r := range rows {
		skills := []string(r.Skills)
		if skills == nil {
			skills = []string{}
		}
		status := st[r.UserID]
		if status == "" {
			status = domain.PresenceOffline
		}
		snap.cards[i] = AdvisorCard{Slug: r.Slug, Name: r.Name, Headline: r.Headline, ImageURL: r.ImageURL, Zodiac: r.Zodiac,
			Skills: skills, Rating: r.Rating, ReviewsCount: r.ReviewsCount, ReadingsCount: r.ReadingsCount,
			YearsExperience: r.YearsExperience, RatePerMinute: r.RatePerMinute, Status: string(status), Featured: r.Featured}
		snap.keys[i] = orderKey{featuredRank: r.FeaturedRank, sortOrder: r.SortOrder, lastOnline: r.LastOnlineAt}
		snap.pos[r.UserID] = i
		snap.highlights.Readings += int64(r.ReadingsCount)
		snap.highlights.Reviews += r.ReviewsCount
		snap.highlights.AverageRating += r.Rating * float64(r.ReviewsCount)
		if r.ReviewsCount > 0 {
			sum += r.Rating
			reviewed++
		}
	}
	if snap.highlights.Reviews > 0 {
		snap.highlights.AverageRating /= float64(snap.highlights.Reviews)
	}
	snap.mean = 4.5
	if reviewed > 0 {
		snap.mean = sum / float64(reviewed)
	}
	for i := range snap.cards {
		snap.keys[i].weighted = weightedRating(snap.cards[i].Rating, snap.cards[i].ReviewsCount, snap.mean)
	}
	c.snap.Store(snap)
	if c.gen.Load() != gen {
		// A status was patched into the previous snapshot while this one
		// was read; it may predate that change.
		c.stale.Store(true)
	}
	return snap, nil
}

var browseStatuses = map[string]bool{"online": true, "busy": true, "away": true, "offline": true}

// fold lower-cases for case-insensitive matching.
func fold(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Browse returns a numbered page of the directory.
func (c *AdvisorCatalog) Browse(ctx context.Context, q BrowseQuery) (*BrowsePage, error) {
	fields := map[string]string{}
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = browseDefaultSize
	}
	if q.Page < 1 || q.Page > 10000 {
		fields["page"] = "Use a page number of 1 or more."
	}
	if q.PageSize < 1 || q.PageSize > browseMaxSize {
		fields["page_size"] = "Use a page size between 1 and 48."
	}
	if q.Sort != "" && q.Sort != "price" && q.Sort != "rating" {
		fields["sort"] = "Choose a sort order from the list."
	}
	q.Status = fold(q.Status)
	if q.Status != "" && !browseStatuses[q.Status] {
		fields["status"] = "Choose online, busy, away or offline."
	}
	q.Search = CleanLine(q.Search)
	if utf8.RuneCountInString(q.Search) > 60 {
		fields["q"] = "Use at most 60 characters."
	}
	q.Skill = CleanLine(q.Skill)
	if utf8.RuneCountInString(q.Skill) > 40 {
		fields["skill"] = "Use at most 40 characters."
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	snap, err := c.current(ctx)
	if err != nil {
		return nil, err
	}
	search, skill := fold(q.Search), fold(q.Skill)
	page := &BrowsePage{Page: q.Page, PageSize: q.PageSize, Items: make([]AdvisorCard, 0, min(q.PageSize, len(snap.cards)))}
	start := (q.Page - 1) * q.PageSize
	var stars, reviews float64
	for _, i := range snap.directoryOrder(q.Sort) {
		card := snap.cards[i]
		if q.Status != "" && card.Status != q.Status {
			continue
		}
		if search != "" && !strings.Contains(fold(card.Name), search) && !strings.Contains(fold(card.Headline), search) {
			continue
		}
		if skill != "" && !hasSkill(card.Skills, skill) {
			continue
		}
		if card.Status == "online" {
			page.Summary.Online++
		}
		page.Summary.Readings += int64(card.ReadingsCount)
		if card.ReviewsCount > 0 {
			stars += card.Rating * float64(card.ReviewsCount)
			reviews += float64(card.ReviewsCount)
		}
		if page.Total >= start && len(page.Items) < q.PageSize {
			page.Items = append(page.Items, card)
		}
		page.Total++
	}
	if reviews > 0 {
		page.Summary.AverageRating = stars / reviews
	}
	page.TotalPages = (page.Total + q.PageSize - 1) / q.PageSize
	return page, nil
}

// Alternatives reuses the ranked public snapshot. Prefer shared specialties,
// then fill the remaining places in the same order as the directory.
func (c *AdvisorCatalog) Alternatives(ctx context.Context, slug string, skills []string) ([]AdvisorCard, error) {
	snap, err := c.current(ctx)
	if err != nil {
		return nil, err
	}
	const limit = 2
	matches, other := make([]AdvisorCard, 0, limit), make([]AdvisorCard, 0, limit)
	for _, i := range snap.ranked() {
		advisor := snap.cards[i]
		if advisor.Slug == slug {
			continue
		}
		shared := false
		for _, skill := range skills {
			if hasSkill(advisor.Skills, fold(skill)) {
				shared = true
				break
			}
		}
		if shared {
			matches = append(matches, advisor)
			if len(matches) == limit {
				break
			}
		} else if len(other) < limit {
			other = append(other, advisor)
		}
	}
	return append(matches, other[:min(len(other), limit-len(matches))]...), nil
}

func hasSkill(skills []string, want string) bool {
	for _, s := range skills {
		if fold(s) == want {
			return true
		}
	}
	return false
}

// statusTier orders advisors by how soon a client can talk to them: online,
// away, busy, offline (revisions 6.0, §26.3).
func statusTier(status string) int {
	switch status {
	case string(domain.PresenceOnline):
		return 0
	case string(domain.PresenceAway):
		return 1
	case string(domain.PresenceBusy):
		return 2
	}
	return 3
}

// weightedRating blends an advisor's rating with the platform mean.
func weightedRating(rating float64, reviews int, mean float64) float64 {
	v := float64(reviews)
	return (v*rating + ratingPrior*mean) / (v + ratingPrior)
}

// publicOrderLess is the one order of the directory and the home selection
// (§26.3): status tier, review-weighted rating, review count, the admin's
// featured flag, featured rank, last time online, sort order and name. The
// admin's fields only break ties.
func publicOrderLess(x, y AdvisorCard, kx, ky orderKey) bool {
	if tx, ty := statusTier(x.Status), statusTier(y.Status); tx != ty {
		return tx < ty
	}
	if kx.weighted != ky.weighted {
		return kx.weighted > ky.weighted
	}
	if x.ReviewsCount != y.ReviewsCount {
		return x.ReviewsCount > y.ReviewsCount
	}
	if x.Featured != y.Featured {
		return x.Featured
	}
	if kx.featuredRank != ky.featuredRank {
		return kx.featuredRank < ky.featuredRank
	}
	switch lx, ly := kx.lastOnline, ky.lastOnline; {
	case lx != nil && ly == nil:
		return true
	case lx == nil && ly != nil:
		return false
	case lx != nil && ly != nil && !lx.Equal(*ly):
		return lx.After(*ly)
	}
	if kx.sortOrder != ky.sortOrder {
		return kx.sortOrder < ky.sortOrder
	}
	return x.Name < y.Name
}

// ranked returns the snapshot's advisors in the public order.
func (snap *catalogSnap) ranked() []int {
	snap.rank.once.Do(func() {
		idx := make([]int, len(snap.cards))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(a, b int) bool {
			return publicOrderLess(snap.cards[idx[a]], snap.cards[idx[b]], snap.keys[idx[a]], snap.keys[idx[b]])
		})
		snap.rank.idx = idx
	})
	return snap.rank.idx
}

// Featured returns the home page selection: the first cards of the public
// order (see publicOrderLess).
func (c *AdvisorCatalog) Featured(ctx context.Context, limit int) (*FeaturedList, error) {
	if limit == 0 {
		limit = featuredDefault
	}
	if limit < 1 || limit > featuredMax {
		return nil, apperror.Validation(map[string]string{"limit": "Use a number between 1 and 6."})
	}
	snap, err := c.current(ctx)
	if err != nil {
		return nil, err
	}
	idx := snap.ranked()
	summary := snap.highlights
	out := &FeaturedList{Summary: &summary, Items: make([]FeaturedAdvisor, 0, min(limit, len(idx))), GeneratedAt: snap.builtAt.UTC().Truncate(time.Second)}
	for _, i := range idx[:min(limit, len(idx))] {
		card := snap.cards[i]
		if len(card.Skills) > featuredSkillCount {
			card.Skills = card.Skills[:featuredSkillCount]
		}
		cta := "waitlist"
		if card.Status == string(domain.PresenceOnline) {
			cta = "chat"
		}
		out.Items = append(out.Items, FeaturedAdvisor{AdvisorCard: card, CTA: cta})
	}
	return out, nil
}

// OnlineCount is how many listed advisors a client can start a reading with
// now: "online" in the directory (available, connected, not in a session, an
// active account), read from the same snapshot, so a message that says "N
// advisors are online" agrees with the directory it links to.
func (c *AdvisorCatalog) OnlineCount(ctx context.Context) (int, error) {
	snap, err := c.current(ctx)
	if err != nil {
		return 0, err
	}
	n := 0
	for i := range snap.cards {
		if snap.cards[i].Status == string(domain.PresenceOnline) {
			n++
		}
	}
	return n, nil
}
