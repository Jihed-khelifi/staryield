package handler

import (
	"github.com/Jihed-khelifi/staryield/backend/internal/repository"
	"github.com/Jihed-khelifi/staryield/backend/internal/service"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func articleFilter(c echo.Context) repository.ArticleFilter {
	return repository.ArticleFilter{Query: c.QueryParam("q"), Category: c.QueryParam("category"), Author: c.QueryParam("author"), Status: c.QueryParam("status")}
}

func articleLocale(c echo.Context) string {
	if lang := c.QueryParam("locale"); lang == "en" || lang == "fr" || lang == "es" {
		return lang
	}
	return locale(c)
}

func (h *Handler) PublishedArticles(c echo.Context) error {
	cursor, err := optionalUUID(c, "cursor")
	if err != nil {
		return err
	}
	limit, err := limitParam(c, 12, 100)
	if err != nil {
		return err
	}
	out, err := h.svc.Site.PublishedArticles(c.Request().Context(), articleLocale(c), articleFilter(c), cursor, limit)
	if err != nil {
		return err
	}
	return ok(c, out)
}

func (h *Handler) PublishedArticle(c echo.Context) error {
	out, err := h.svc.Site.PublishedArticle(c.Request().Context(), articleLocale(c), c.Param("slug"))
	if err != nil {
		return err
	}
	return ok(c, out)
}

func (h *Handler) AdminArticles(c echo.Context) error {
	cursor, err := optionalUUID(c, "cursor")
	if err != nil {
		return err
	}
	limit, err := limitParam(c, 20, 100)
	if err != nil {
		return err
	}
	filter := articleFilter(c)
	filter.Cover = c.QueryParam("cover")
	out, err := h.svc.Site.AdminArticles(c.Request().Context(), filter, cursor, limit)
	if err != nil {
		return err
	}
	return ok(c, out)
}

func (h *Handler) AdminArticle(c echo.Context) error {
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	out, err := h.svc.Site.AdminArticle(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return ok(c, out)
}

func (h *Handler) AdminSaveArticle(c echo.Context) error {
	var id *uuid.UUID
	if c.Param("id") != "" {
		key, err := uuidParam(c, "id")
		if err != nil {
			return err
		}
		id = &key
	}
	var input service.ArticleInput
	if err := bind(c, &input); err != nil {
		return err
	}
	out, err := h.svc.Site.SaveArticle(c.Request().Context(), id, input)
	if err != nil {
		return err
	}
	if id == nil {
		return created(c, out)
	}
	return ok(c, out)
}

func (h *Handler) AdminDeleteArticle(c echo.Context) error {
	id, err := uuidParam(c, "id")
	if err != nil {
		return err
	}
	var in struct {
		ExpectedVersion int `json:"expected_version"`
	}
	if err := bind(c, &in); err != nil {
		return err
	}
	if err := h.svc.Site.DeleteArticle(c.Request().Context(), id, in.ExpectedVersion); err != nil {
		return err
	}
	return noContent(c)
}

func (h *Handler) AdminArticleIndex(c echo.Context) error {
	out, err := h.svc.Site.ArticleIndex(c.Request().Context(), c.Param("group"), c.QueryParam("after"), c.QueryParam("q"))
	if err != nil {
		return err
	}
	return ok(c, out)
}
