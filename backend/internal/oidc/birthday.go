package oidc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const birthdayScope = "https://www.googleapis.com/auth/user.birthday.read"

// A declined scope, unavailable API or incomplete birthday leaves the local
// age gate in charge. Do not retain the access token or log the response.
func (c *Client) birthday(ctx context.Context, token string) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://people.googleapis.com/v1/people/me?personFields=birthdays&sources=READ_SOURCE_TYPE_PROFILE", nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+token)
	status, _, body, err := c.do(req)
	if err != nil || status != http.StatusOK {
		return ""
	}
	return primaryBirthday(body)
}

func primaryBirthday(body []byte) string {
	var person struct {
		Birthdays []struct {
			Metadata struct{ Primary bool }
			Date     struct{ Year, Month, Day int }
		}
	}
	if json.Unmarshal(body, &person) != nil {
		return ""
	}
	for _, b := range person.Birthdays {
		d := b.Date
		if b.Metadata.Primary && d.Year >= 1900 {
			date := fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
			if _, err := time.Parse("2006-01-02", date); err == nil {
				return date
			}
		}
	}
	return ""
}
