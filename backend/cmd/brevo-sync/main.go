// Command brevo-sync reconciles a dedicated Brevo list before a campaign.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Jihed-khelifi/staryield/backend/internal/astro"
	"github.com/Jihed-khelifi/staryield/backend/internal/config"
	"github.com/Jihed-khelifi/staryield/backend/internal/database"
	"github.com/Jihed-khelifi/staryield/backend/internal/security"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type profile struct {
	Email, DisplayName string
	BirthDate          *time.Time
}

// Short English adaptations of the calculator portraits for welcome #4.
var challenges = map[int]string{
	1:  "you like figuring things out yourself. sometimes that makes it hard to ask for help, even when you could use a hand.",
	2:  "you notice what everyone else needs. when you keep the peace, do you leave room for what you want?",
	3:  "you can make a whole room laugh. sometimes a joke slips out just when you want to say something difficult.",
	4:  "you like a plan you can count on. a sudden change can leave you holding on to a routine that no longer fits.",
	5:  "you love a fresh start. when things get familiar, it can be hard to tell boredom from a real need for change.",
	6:  "people count on you. sometimes you say yes before you check how much time and energy you have left.",
	7:  "you like to think things through. sometimes you keep turning a question over long after you know how you feel.",
	8:  "you know how to work toward a goal. on a slow day, it can be easy to forget how much you bring beyond what you get done.",
	9:  "you see the good in people. sometimes that makes it hard to let go of a chapter that has already ended.",
	11: "you pick up on small shifts in a room. with so much to take in, you may start to second-guess your first impression.",
	22: "you can picture the whole project. sometimes the distance between that vision and the first small step feels overwhelming.",
	33: "people turn to you for comfort. when you carry their worries home, it can be hard to find time to rest.",
}

func (p profile) attributes() map[string]any {
	a := map[string]any{"FIRSTNAME": "", "LIFE_PATH": nil, "LIFE_PATH_CHALLENGE": ""}
	if words := strings.Fields(p.DisplayName); len(words) > 0 {
		a["FIRSTNAME"] = words[0]
	}
	if d := p.BirthDate; d != nil {
		n := astro.LifePath(d.Year(), int(d.Month()), d.Day())
		a["LIFE_PATH"] = n
		a["LIFE_PATH_CHALLENGE"] = challenges[n]
	}
	return a
}

func audience(ctx context.Context, db *gorm.DB, key string) (map[string]profile, error) {
	var blocked []string
	if err := db.WithContext(ctx).Raw(`SELECT email_hash FROM email_suppressions WHERE expires_at IS NULL OR expires_at > now()
 UNION SELECT email_hash FROM email_leads WHERE marketing_status='unsubscribed'`).Scan(&blocked).Error; err != nil {
		return nil, err
	}
	excluded := make(map[string]bool, len(blocked))
	for _, h := range blocked {
		excluded[h] = true
	}
	var users []profile
	if err := db.WithContext(ctx).Raw(`SELECT u.email,u.display_name,p.birth_date FROM users u
 JOIN user_profiles p ON p.user_id=u.id
 WHERE u.status='active' AND u.role='client' AND u.email_verified_at IS NOT NULL
 AND u.deleted_at IS NULL AND u.closure_scheduled_at IS NULL
 AND u.adult_confirmed_at IS NOT NULL AND u.age_restricted_at IS NULL
 AND p.notify_email AND p.notify_marketing`).Scan(&users).Error; err != nil {
		return nil, err
	}
	out := make(map[string]profile)
	for _, p := range users {
		if !excluded[security.Keyed(key, p.Email, 0)] {
			out[p.Email] = p
		}
	}
	return out, nil
}

type client struct {
	base, key string
	list      int
	http      *http.Client
}

var missing = errors.New("Brevo resource missing")

func (c client) request(ctx context.Context, path string, body, out any) error {
	method := "GET"
	var buf bytes.Buffer
	if body != nil {
		method = "POST"
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, &buf)
	if err != nil {
		return errors.New("invalid Brevo request")
	}
	req.Header.Set("api-key", c.key)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return errors.New("Brevo request failed")
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return missing
	}
	if res.StatusCode/100 != 2 {
		return fmt.Errorf("Brevo returned HTTP %d", res.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(res.Body).Decode(out)
	}
	_, err = io.Copy(io.Discard, res.Body)
	return err
}

type contact struct {
	Email            string
	EmailBlacklisted bool
	ListUnsubscribed []int
}

func (p contact) blocked(id int) bool {
	if p.EmailBlacklisted {
		return true
	}
	for _, n := range p.ListUnsubscribed {
		if n == id {
			return true
		}
	}
	return false
}

func (c client) sync(ctx context.Context, want map[string]profile, apply bool) error {
	// Brevo may ignore unknown attributes on upsert. Validate before any writes.
	var schema struct {
		Attributes []struct{ Name, Category, Type string }
	}
	if err := c.request(ctx, "/contacts/attributes", nil, &schema); err != nil {
		return err
	}
	required := map[string]string{"FIRSTNAME": "text", "LIFE_PATH": "number", "LIFE_PATH_CHALLENGE": "text"}
	for _, attr := range schema.Attributes {
		kind := attr.Type
		if kind == "float" {
			kind = "number"
		}
		if attr.Category == "normal" && kind == required[attr.Name] {
			delete(required, attr.Name)
		}
	}
	for name, kind := range required {
		return fmt.Errorf("missing Brevo %s contact attribute %s", kind, name)
	}
	path := "/contacts/lists/" + strconv.Itoa(c.list) + "/contacts"
	current := map[string]contact{}
	for offset := 0; ; {
		var page struct {
			Contacts []contact
			Count    *int
		}
		if err := c.request(ctx, fmt.Sprintf("%s?limit=100&offset=%d", path, offset), nil, &page); err != nil {
			return err
		}
		for _, p := range page.Contacts {
			email := strings.ToLower(p.Email)
			if email == "" {
				return errors.New("dedicated list contains a contact without email")
			}
			current[email] = p
		}
		offset += len(page.Contacts)
		if page.Count == nil || len(current) != offset || offset > *page.Count {
			return errors.New("inconsistent Brevo list")
		}
		if offset == *page.Count {
			break
		}
		if len(page.Contacts) == 0 {
			return errors.New("incomplete Brevo list")
		}
	}
	removed, skipped, eligible := 0, 0, 0
	for email := range current {
		if _, ok := want[email]; ok {
			continue
		}
		removed++
		if apply {
			var result struct{ Contacts struct{ Success []string } }
			if err := c.request(ctx, path+"/remove", map[string]any{"emails": []string{email}}, &result); err != nil {
				return err
			}
			if len(result.Contacts.Success) != 1 || !strings.EqualFold(result.Contacts.Success[0], email) {
				return errors.New("Brevo did not confirm list removal")
			}
		}
	}
	for email, p := range want {
		remote, member := current[email]
		if !member {
			err := c.request(ctx, "/contacts/"+url.PathEscape(email), nil, &remote)
			if err != nil && !errors.Is(err, missing) {
				return err
			}
		}
		if remote.blocked(c.list) {
			skipped++
			continue
		}
		eligible++
		if apply {
			body := map[string]any{"email": email, "attributes": p.attributes(), "updateEnabled": true}
			if !member {
				body["listIds"] = []int{c.list}
			}
			if err := c.request(ctx, "/contacts", body, nil); err != nil {
				return err
			}
		}
	}
	fmt.Printf("apply=%t list=%d upserts=%d removals=%d blocked=%d\n", apply, c.list, eligible, removed, skipped)
	return nil
}

func run() error {
	apply := flag.Bool("apply", false, "update the dedicated list, including removing ineligible members")
	flag.Parse()
	cfg, err := config.Load("")
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(os.Getenv("STARYIELD_BREVO_LIST_ID"))
	token := os.Getenv("STARYIELD_BREVO_API_KEY")
	if err != nil || id <= 0 || token == "" {
		return errors.New("set STARYIELD_BREVO_LIST_ID and STARYIELD_BREVO_API_KEY")
	}
	key, err := cfg.EncryptionKey()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	db, err := database.Open(ctx, cfg.Database, zap.NewNop())
	if err != nil {
		return err
	}
	users, err := audience(ctx, db, security.Keyed(string(key), "staryield:address-hash:v1", 0))
	if err != nil {
		return err
	}
	c := client{"https://api.brevo.com/v3", token, id, &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	return c.sync(ctx, users, *apply)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
