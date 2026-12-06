package mail

import "fmt"

// The creator partner program's e-mails (docs/creator-program.md §8). Copy
// never includes a customer's name or any reading content: the portal shows
// amounts, never identities.

// CreatorInviteMail is what the invitation e-mail says.
type CreatorInviteMail struct {
	// FirstName greets the creator ("" greets without a name).
	FirstName string
	// Founding adds the founding partner line.
	Founding bool
	// Percent is the commission as shown ("20%"), WindowDays the attribution window.
	Percent    string
	WindowDays int
	// CreditMinutes are the partner reading minutes granted on acceptance.
	CreditMinutes int
	// ExistingAccount: the address already has an account (the e-mail says sign in).
	ExistingAccount bool
	// AcceptURL opens the invitation; AgreementURL the public partner agreement.
	AcceptURL    string
	AgreementURL string
	// Contact is the partner team's address.
	Contact string
	// ExpiresDays is how long the link works.
	ExpiresDays int
}

// CreatorInvite is the invitation e-mail (category account).
func CreatorInvite(locale string, in CreatorInviteMail) Content {
	t := tr(locale)
	window := t(fmt.Sprintf("%d days", in.WindowDays))
	if in.WindowDays >= 360 && in.WindowDays%30 == 0 {
		window = t(fmt.Sprintf("%d months", in.WindowDays/30))
	}
	subject := t("You are invited to the Staryield creator program")
	if in.Founding {
		subject = t("You are invited to be a Staryield founding partner")
	}
	greeting := t("Hello,")
	if in.FirstName != "" {
		greeting = t(fmt.Sprintf("Hello %s,", in.FirstName))
	}
	paragraphs := []string{
		greeting,
		t(fmt.Sprintf("You earn %s of the net sales of every customer who joins Staryield through your link or your code, for %s after they sign up.", in.Percent, window)),
	}
	if in.Founding {
		paragraphs = append(paragraphs, t("As a founding partner you also get a founding partner badge in your partner portal."))
	}
	if in.CreditMinutes > 0 {
		paragraphs = append(paragraphs, t(fmt.Sprintf("When you accept, you receive %d minutes of partner readings.", in.CreditMinutes)))
	}
	if in.ExistingAccount {
		paragraphs = append(paragraphs, t("Sign in with this email address to read and accept the partner agreement."))
	} else {
		paragraphs = append(paragraphs, t("Create your account with this email address to read and accept the partner agreement."))
	}
	return Content{
		Subject:    subject,
		Preheader:  t("Accept your invitation to start earning with Staryield."),
		Heading:    subject,
		Paragraphs: paragraphs,
		Action:     &Action{Label: t("Accept the invitation"), URL: in.AcceptURL},
		Links:      []Action{{Label: t("Read the partner agreement"), URL: in.AgreementURL}},
		Note:       t(fmt.Sprintf("This link works for %d days. Questions? Write to %s.", in.ExpiresDays, in.Contact)),
	}
}

// creatorNotification builds the e-mail (and push text) of the creator
// notification kinds; ok is false for any other kind.
func creatorNotification(t func(string) string, kind string, data map[string]any, link string) (Content, bool) {
	switch kind {
	case "creator.milestone_reached":
		threshold, bonus := truncateRunes(oneLine(str(data["threshold"])), 40), truncateRunes(oneLine(str(data["bonus"])), 40)
		paragraphs := []string{t(fmt.Sprintf("Your approved sales reached %s.", threshold))}
		if intOf(data["bonus_cents"]) > 0 && bonus != "" {
			paragraphs = append(paragraphs, t(fmt.Sprintf("A bonus of %s was added to your balance.", bonus)))
		}
		paragraphs = append(paragraphs, t("Thank you for sharing Staryield."))
		return Content{Subject: t("You reached a new milestone"), Paragraphs: paragraphs,
			Action: &Action{Label: t("Open your partner portal"), URL: link}}, true
	}
	return Content{}, false
}
