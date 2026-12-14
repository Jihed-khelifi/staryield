package service

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Jihed-khelifi/staryield/backend/internal/apperror"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
)

var articleSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Only reference raster artwork already hosted in the public R2 asset prefix.
var articleCover = regexp.MustCompile(`^https://assets[.]staryield[.]net/assets/([a-zA-Z0-9_-]+/)*[a-zA-Z0-9_-]+[.](jpg|jpeg|png|webp|avif)$`)

func articleCategory(category string) bool {
	switch category {
	case "", "tarot", "astrology", "numerology", "love", "moon":
		return true
	}
	return false
}

type ArticleInput struct {
	Category  string      `json:"category"`
	Author    string      `json:"author"`
	CoverURL  string      `json:"cover_url"`
	CoverAlt  domain.L10n `json:"cover_alt"`
	PublishAt *time.Time  `json:"publish_at"`

	Slug            string      `json:"slug"`
	Title           domain.L10n `json:"title"`
	Summary         domain.L10n `json:"summary"`
	Body            domain.L10n `json:"body"`
	Published       *bool       `json:"published"`
	ExpectedVersion int         `json:"expected_version"`
}

type ArticlePage[T any] struct {
	Items []T        `json:"items"`
	Next  *uuid.UUID `json:"next_cursor,omitempty"`
}

type PublicArticle struct {
	Category  string    `json:"category"`
	Author    string    `json:"author"`
	CoverURL  string    `json:"cover_url,omitempty"`
	CoverAlt  string    `json:"cover_alt,omitempty"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Body      string    `json:"body,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (in *ArticleInput) validate(create bool) error {
	fields := map[string]string{}
	if !articleCategory(in.Category) {
		fields["category"] = "Choose a valid category."
	}
	in.Author = strings.TrimSpace(in.Author)
	if CleanLine(in.Author) != in.Author || utf8.RuneCountInString(in.Author) > 80 {
		fields["author"] = "Use one line up to 80 characters."
	}
	if in.CoverURL != "" && (len(in.CoverURL) > 512 || !articleCover.MatchString(in.CoverURL)) {
		fields["cover_url"] = "Use a public Staryield R2 image."
	}
	if in.CoverURL == "" {
		in.CoverAlt = domain.L10n{}
	}
	if in.PublishAt != nil && (in.PublishAt.Year() < 2000 || in.PublishAt.Year() > 9999) {
		fields["publish_at"] = "Choose a valid publication date."
	}
	if !articleSlug.MatchString(in.Slug) || len(in.Slug) > 90 {
		fields["slug"] = "Use up to 90 lowercase letters, numbers and single hyphens."
	}
	if in.Published == nil {
		fields["published"] = "Choose a publication status."
	}
	if (create && in.ExpectedVersion != 0) || (!create && in.ExpectedVersion < 1) {
		fields["expected_version"] = "Reload the article and try again."
	}
	for _, field := range []struct {
		name string
		copy domain.L10n
		max  int
	}{{"title", in.Title, 120}, {"summary", in.Summary, 300}, {"body", in.Body, 8000}, {"cover_alt", in.CoverAlt, 200}} {
		if field.name == "cover_alt" && in.CoverURL == "" {
			continue
		}
		for lang := range field.copy {
			if lang != "en" && lang != "es" && lang != "fr" {
				fields[field.name] = "Use English, French and Spanish only."
			}
		}
		for _, lang := range []string{"en", "fr", "es"} {
			value := strings.TrimSpace(CleanText(field.copy[lang]))
			key := field.name + "." + lang
			switch {
			case value == "":
				fields[key] = "This field is required."
			case utf8.RuneCountInString(value) > field.max || len(value) > 15000:
				fields[key] = "Shorten this text."
			case field.name != "body" && strings.Contains(value, "\n"):
				fields[key] = "Use a single line."
			default:
				field.copy[lang] = value
			}
		}
	}
	if len(fields) > 0 {
		return apperror.Validation(fields)
	}
	return nil
}

func articleView(a *domain.SiteArticle, locale string) PublicArticle {
	return PublicArticle{Category: a.Category, Author: a.Author, CoverURL: a.CoverURL, CoverAlt: a.CoverAlt.Pick(locale), Slug: a.Slug, Title: a.Title.Pick(locale), Summary: a.Summary.Pick(locale), Body: a.Body.Pick(locale), UpdatedAt: a.UpdatedAt}
}

func (s *SiteService) listArticles(ctx context.Context, filter repository.ArticleFilter, before *uuid.UUID, limit int) (ArticlePage[domain.SiteArticle], error) {
	fields := map[string]string{}
	filter.Query = strings.TrimSpace(filter.Query)
	if utf8.RuneCountInString(filter.Query) > 100 || strings.ContainsAny(filter.Query, "\r\n\x00") {
		fields["q"] = "Use up to 100 characters."
	}
	if filter.Cover != "" && (len(filter.Cover) > 512 || !articleCover.MatchString(filter.Cover)) {
		fields["cover"] = "Choose a valid filter."
	}
	if !articleCategory(filter.Category) {
		fields["category"] = "Choose a valid category."
	}
	if utf8.RuneCountInString(filter.Author) > 80 || strings.ContainsAny(filter.Author, "\r\n\x00") {
		fields["author"] = "Use one line up to 80 characters."
	}
	switch filter.Status {
	case "", "published", "draft", "scheduled":
	default:
		fields["status"] = "Choose a valid publication status."
	}
	if len(fields) > 0 {
		return ArticlePage[domain.SiteArticle]{}, apperror.Validation(fields)
	}
	rows, err := s.d.Articles.ArticleList(ctx, filter, s.d.Clock.Now(), before, limit+1)
	if err != nil {
		return ArticlePage[domain.SiteArticle]{}, apperror.Internal(err)
	}
	page := ArticlePage[domain.SiteArticle]{Items: rows}
	if len(rows) > limit {
		page.Items = rows[:limit]
		page.Next = &rows[limit-1].ID
	}
	return page, nil
}

func (s *SiteService) PublishedArticles(ctx context.Context, locale string, filter repository.ArticleFilter, before *uuid.UUID, limit int) (ArticlePage[PublicArticle], error) {
	filter.Status, filter.Locale = "published", locale
	list, err := s.listArticles(ctx, filter, before, limit)
	page := ArticlePage[PublicArticle]{Items: make([]PublicArticle, 0, len(list.Items)), Next: list.Next}
	for i := range list.Items {
		page.Items = append(page.Items, articleView(&list.Items[i], locale))
	}
	return page, err
}

func (s *SiteService) PublishedArticle(ctx context.Context, locale, slug string) (PublicArticle, error) {
	if len(slug) > 90 || !articleSlug.MatchString(slug) {
		return PublicArticle{}, apperror.NotFound("Article")
	}
	row, err := s.d.Articles.PublishedArticle(ctx, slug, s.d.Clock.Now())
	if err != nil {
		return PublicArticle{}, mapRepoErr(err, "Article")
	}
	return articleView(row, locale), nil
}

func (s *SiteService) AdminArticles(ctx context.Context, filter repository.ArticleFilter, before *uuid.UUID, limit int) (ArticlePage[domain.SiteArticle], error) {
	return s.listArticles(ctx, filter, before, limit)
}

func (s *SiteService) AdminArticle(ctx context.Context, id uuid.UUID) (*domain.SiteArticle, error) {
	row, err := s.d.Articles.ArticleByID(ctx, id, false)
	if err != nil {
		return nil, mapRepoErr(err, "Article")
	}
	return row, nil
}

func (s *SiteService) SaveArticle(ctx context.Context, id *uuid.UUID, in ArticleInput) (*domain.SiteArticle, error) {
	if err := in.validate(id == nil); err != nil {
		return nil, err
	}
	now := s.d.Clock.Now()
	row := &domain.SiteArticle{Category: in.Category, Author: in.Author, CoverURL: in.CoverURL, CoverAlt: in.CoverAlt, PublishAt: in.PublishAt, Slug: in.Slug, Title: in.Title, Summary: in.Summary, Body: in.Body, Published: *in.Published, Version: in.ExpectedVersion + 1, UpdatedAt: now}
	action := "updated"
	if id == nil {
		action = "created"
		row.ID, row.CreatedAt = domain.NewID(), now
		ok, err := s.d.Articles.InsertArticle(ctx, row)
		if err != nil {
			return nil, apperror.Internal(err)
		}
		if !ok {
			return nil, apperror.Validation(map[string]string{"slug": "This article address is already in use."})
		}
	} else {
		err := s.editArticle(ctx, *id, in.ExpectedVersion, func(tx context.Context, current *domain.SiteArticle) error {
			if current.Slug != in.Slug {
				return apperror.Validation(map[string]string{"slug": "An existing article address cannot change."})
			}
			row.ID, row.CreatedAt = current.ID, current.CreatedAt
			return s.d.Articles.UpdateArticle(tx, row)
		})
		if err != nil {
			return nil, err
		}
	}
	s.record(ctx, "site_article."+action, "site_article", row.ID.String(), map[string]any{"version": row.Version, "published": row.Published})
	return row, nil
}

func (s *SiteService) editArticle(ctx context.Context, id uuid.UUID, version int, edit func(context.Context, *domain.SiteArticle) error) error {
	err := s.d.Tx.WithinTx(ctx, func(tx context.Context) error {
		current, err := s.d.Articles.ArticleByID(tx, id, true)
		if err != nil {
			return err
		}
		if current.Version != version {
			return apperror.VersionConflict(current.Version)
		}
		return edit(tx, current)
	})
	if err != nil {
		return mapRepoErr(err, "Article")
	}
	return nil
}

func (s *SiteService) DeleteArticle(ctx context.Context, id uuid.UUID, version int) error {
	if err := s.editArticle(ctx, id, version, s.d.Articles.RemoveArticle); err != nil {
		return err
	}
	s.record(ctx, "site_article.deleted", "site_article", id.String(), map[string]any{"version": version})
	return nil
}

type ArticleIndex struct {
	Items []repository.ArticleUsage `json:"items"`
	Next  string                    `json:"next_cursor,omitempty"`
}

func (s *SiteService) ArticleIndex(ctx context.Context, group, after, search string) (ArticleIndex, error) {
	if (group != "categories" && group != "authors" && group != "media") || len(after) > 512 || utf8.RuneCountInString(search) > 100 || strings.ContainsAny(after+search, "\r\n\x00") {
		return ArticleIndex{}, apperror.Validation(map[string]string{"filters": "Choose a valid filter."})
	}
	const size = 48
	rows, err := s.d.Articles.ArticleUsage(ctx, group, after, strings.TrimSpace(search), s.d.Clock.Now(), size+1)
	if err != nil {
		return ArticleIndex{}, apperror.Internal(err)
	}
	page := ArticleIndex{Items: rows}
	if len(rows) > size {
		page.Items = rows[:size]
		page.Next = rows[size-1].Value
	}
	return page, nil
}
