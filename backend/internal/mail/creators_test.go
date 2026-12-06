package mail

import (
	"strings"
	"testing"
)

func TestCreatorInviteIsTranslated(t *testing.T) {
	in := CreatorInviteMail{FirstName: "Maya", Founding: true, Percent: "20%", WindowDays: 360, CreditMinutes: 60, ExistingAccount: true,
		AcceptURL: "https://staryield.net/en/partners/join?token=abc", AgreementURL: "https://staryield.net/en/creator-agreement",
		Contact: "partners@staryield.net", ExpiresDays: 14}
	en := CreatorInvite("en", in)
	if !strings.Contains(strings.Join(en.Paragraphs, " "), "20%") || !strings.Contains(strings.Join(en.Paragraphs, " "), "12 months") {
		t.Fatalf("english copy: %+v", en.Paragraphs)
	}
	if en.Action == nil || en.Action.URL != in.AcceptURL {
		t.Fatalf("the action opens the invitation: %+v", en.Action)
	}
	for _, loc := range []string{"fr", "es"} {
		c := CreatorInvite(loc, in)
		if c.Subject == en.Subject {
			t.Errorf("%s subject is not translated: %q", loc, c.Subject)
		}
		for i, p := range c.Paragraphs {
			if p == en.Paragraphs[i] {
				t.Errorf("%s paragraph %d is not translated: %q", loc, i, p)
			}
		}
	}
	if CreatorInvite("en", CreatorInviteMail{Percent: "20%", WindowDays: 90}).Subject == en.Subject {
		t.Error("the founding subject differs from the standard one")
	}
}

func TestCreatorMilestoneNotification(t *testing.T) {
	tr := func(s string) string { return s }
	c, ok := creatorNotification(tr, "creator.milestone_reached", map[string]any{"threshold": "$500", "bonus": "$25", "bonus_cents": 2500}, "/partners")
	if !ok || !strings.Contains(strings.Join(c.Paragraphs, " "), "$500") || !strings.Contains(strings.Join(c.Paragraphs, " "), "$25") {
		t.Fatalf("milestone with bonus: %+v %v", c, ok)
	}
	c, _ = creatorNotification(tr, "creator.milestone_reached", map[string]any{"threshold": "$500", "bonus_cents": 0}, "/partners")
	if strings.Contains(strings.Join(c.Paragraphs, " "), "bonus") {
		t.Fatalf("no bonus line without a bonus: %+v", c.Paragraphs)
	}
	if _, ok := creatorNotification(tr, "something.else", nil, ""); ok {
		t.Fatal("other kinds are not handled here")
	}
}
