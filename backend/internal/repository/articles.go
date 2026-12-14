package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/domain"
)

type ArticleFilter struct {
	Query, Category, Author, Status, Locale, Cover string
}

func released(db *gorm.DB, now time.Time) *gorm.DB {
	return db.Where("published AND (publish_at IS NULL OR publish_at <= ?)", now)
}

type ArticleRepository interface {
	ArticleUsage(context.Context, string, string, string, time.Time, int) ([]ArticleUsage, error)
	ArticleList(context.Context, ArticleFilter, time.Time, *uuid.UUID, int) ([]domain.SiteArticle, error)
	PublishedArticle(context.Context, string, time.Time) (*domain.SiteArticle, error)
	ArticleByID(context.Context, uuid.UUID, bool) (*domain.SiteArticle, error)
	InsertArticle(context.Context, *domain.SiteArticle) (bool, error)
	UpdateArticle(context.Context, *domain.SiteArticle) error
	RemoveArticle(context.Context, *domain.SiteArticle) error
}

func (r *GormSiteRepository) ArticleList(ctx context.Context, filter ArticleFilter, now time.Time, before *uuid.UUID, limit int) ([]domain.SiteArticle, error) {
	var rows []domain.SiteArticle
	q := database.Conn(ctx, r.db).Omit("Body")
	switch filter.Status {
	case "published":
		q = released(q, now)
	case "draft":
		q = q.Where("NOT published")
	case "scheduled":
		q = q.Where("published AND publish_at > ?", now)
	}
	if filter.Category != "" {
		q = q.Where("category = ?", filter.Category)
	}
	if filter.Author != "" {
		q = q.Where("author = ?", filter.Author)
	}
	if filter.Cover != "" {
		q = q.Where("cover_url = ?", filter.Cover)
	}
	if filter.Query != "" {
		pattern := likeAny(filter.Query)
		if filter.Locale != "" {
			q = q.Where("lower(title ->> ?) LIKE ?", filter.Locale, pattern)
		} else {
			q = q.Where("(lower(title ->> 'en') LIKE ? OR lower(title ->> 'es') LIKE ? OR lower(title ->> 'fr') LIKE ?)", pattern, pattern, pattern)
		}
	}
	if before != nil {
		q = q.Where("id < ?", *before)
	}
	err := q.Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *GormSiteRepository) PublishedArticle(ctx context.Context, slug string, now time.Time) (*domain.SiteArticle, error) {
	var row domain.SiteArticle
	if err := released(database.Conn(ctx, r.db), now).Where("slug = ?", slug).Take(&row).Error; err != nil {
		return nil, notFound(err)
	}
	return &row, nil
}

func (r *GormSiteRepository) ArticleByID(ctx context.Context, id uuid.UUID, lock bool) (*domain.SiteArticle, error) {
	var row domain.SiteArticle
	q := database.Conn(ctx, r.db)
	if lock {
		q = q.Clauses(forUpdate)
	}
	if err := q.Where("id = ?", id).Take(&row).Error; err != nil {
		return nil, notFound(err)
	}
	return &row, nil
}

func (r *GormSiteRepository) InsertArticle(ctx context.Context, row *domain.SiteArticle) (bool, error) {
	result := database.Conn(ctx, r.db).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "slug"}}, DoNothing: true}).Create(row)
	return result.RowsAffected == 1, result.Error
}

func (r *GormSiteRepository) UpdateArticle(ctx context.Context, row *domain.SiteArticle) error {
	return database.Conn(ctx, r.db).Model(row).Select("Category", "Author", "CoverURL", "CoverAlt", "PublishAt", "Title", "Summary", "Body", "Published", "Version", "UpdatedAt").Updates(row).Error
}

func (r *GormSiteRepository) RemoveArticle(ctx context.Context, row *domain.SiteArticle) error {
	return database.Conn(ctx, r.db).Delete(row).Error
}

// ArticleUsage is an editorial index. A draft counts as a use, but never
// contributes to the public count before its publication date.
type ArticleUsage struct {
	Value      string `json:"value"`
	Articles   int64  `json:"articles"`
	Published  int64  `json:"published"`
	MissingAlt int64  `json:"missing_alt"`
}

func (r *GormSiteRepository) ArticleUsage(ctx context.Context, group, after, search string, now time.Time, limit int) ([]ArticleUsage, error) {
	var rows []ArticleUsage
	// Only these identifiers enter the SQL. Values are always bound separately.
	column, ok := map[string]string{"authors": "author", "categories": "category", "media": "cover_url"}[group]
	if !ok {
		return nil, gorm.ErrInvalidField
	}
	q := database.Conn(ctx, r.db).Model(&domain.SiteArticle{}).
		Select(column+` AS value, count(*) AS articles,
 count(*) FILTER (WHERE published AND (publish_at IS NULL OR publish_at <= ?)) AS published,
 count(*) FILTER (WHERE cover_url <> '' AND (coalesce(cover_alt->>'en','')='' OR coalesce(cover_alt->>'es','')='' OR coalesce(cover_alt->>'fr','')='')) AS missing_alt`, now).
		Where(column+" > ?", after)
	if search != "" {
		q = q.Where("lower("+column+") LIKE ?", likeAny(search))
	}
	err := q.Group(column).Order(column).Limit(limit).Scan(&rows).Error
	return rows, err
}
