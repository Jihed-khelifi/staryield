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
	case "creator.payout_sent":
		amount := truncateRunes(oneLine(str(data["amount"])), 40)
		paragraphs := []string{t(fmt.Sprintf("Your partner payout of %s was sent.", amount))}
		if cur := truncateRunes(oneLine(str(data["target_currency"])), 3); cur != "" && cur != "USD" && str(data["method"]) != "manual" {
			paragraphs = append(paragraphs, t(fmt.Sprintf("It arrives in %s at your bank's exchange rate.", cur)))
		}
		paragraphs = append(paragraphs, t("Bank transfers usually take a few business days."))
		return Content{Subject: t("Your partner payout was sent"), Paragraphs: paragraphs,
			Action: &Action{Label: t("Open your partner portal"), URL: link}}, true
	case "creator.monthly_report":
		month := t(monthNames[(intOf(data["month"])+11)%12])
		year := intOf(data["year"])
		details := []Detail{
			{Label: t("Clicks"), Value: fmt.Sprint(intOf(data["clicks"]))},
			{Label: t("Sign-ups"), Value: fmt.Sprint(intOf(data["signups"]))},
			{Label: t("Paying customers"), Value: fmt.Sprint(intOf(data["paying"]))},
			{Label: t("Earned"), Value: truncateRunes(oneLine(str(data["earned"])), 40)},
		}
		var status string
		switch str(data["payout_status"]) {
		case "sent":
			status = t(fmt.Sprintf("Your payout of %s was sent.", truncateRunes(oneLine(str(data["payout_amount"])), 40)))
			if str(data["payout_amount"]) == "" {
				status = t("Your payout is on its way.")
			}
		case "held":
			status = t("Your payout is on hold. Open your partner portal to see what is missing.")
		case "below_minimum":
			status = t("Your balance is below the minimum payout and rolls over to next month.")
		}
		paragraphs := []string{t(fmt.Sprintf("Here is how your partner link did in %s %d.", month, year))}
		if status != "" {
			paragraphs = append(paragraphs, status)
		}
		return Content{Subject: t(fmt.Sprintf("Your partner report for %s %d", month, year)), Paragraphs: paragraphs, Details: details,
			Action: &Action{Label: t("Open your partner portal"), URL: link}}, true
	case "creator.tax_form_reminder":
		return Content{Subject: t("Your tax form is missing"),
			Paragraphs: []string{t("You have earnings waiting, and we cannot pay them out before we have your tax form."),
				t("Upload your W-9 (United States) or W-8BEN (everywhere else) in your partner portal.")},
			Action: &Action{Label: t("Upload your tax form"), URL: link}}, true
	case "creator.tax_form_rejected":
		paragraphs := []string{t("We could not accept the tax form you uploaded.")}
		if reason := truncateRunes(oneLine(str(data["reason"])), 300); reason != "" {
			paragraphs = append(paragraphs, t(fmt.Sprintf("Reason: %s", reason)))
		}
		paragraphs = append(paragraphs, t("Please upload a corrected form in your partner portal."))
		return Content{Subject: t("Your tax form needs a change"), Paragraphs: paragraphs,
			Action: &Action{Label: t("Upload your tax form"), URL: link}}, true
	case "creator.payout_account_changed":
		method := t("ACH bank transfer")
		if str(data["method"]) == "international_wire" {
			method = t("International wire")
		}
		details := []Detail{
			{Label: t("Method"), Value: method},
			{Label: t("Country"), Value: truncateRunes(oneLine(str(data["country"])), 2)},
			{Label: t("Currency"), Value: truncateRunes(oneLine(str(data["currency"])), 3)},
			{Label: t("Account"), Value: truncateRunes(oneLine(str(data["hint"])), 12)},
		}
		paragraphs := []string{t("The payout details on your partner account were changed."),
			t(fmt.Sprintf("Payouts are paused for %d hours after a change.", intOf(data["hold_hours"]))),
			t("If this wasn't you, contact support right away.")}
		action := &Action{Label: t("Open your partner portal"), URL: link}
		if contact := truncateRunes(oneLine(str(data["contact"])), 254); contact != "" {
			action = &Action{Label: t("Contact support"), URL: "mailto:" + contact}
		}
		return Content{Subject: t("Your payout details were changed"), Paragraphs: paragraphs, Details: details, Action: action}, true
	case "creator_booking.created", "creator_booking.cancelled":
		who := truncateRunes(oneLine(str(data["creator"])), 40)
		if who == "" {
			who = t("A creator")
		}
		when := truncateRunes(oneLine(str(data["date"])), 10) + " " + truncateRunes(oneLine(str(data["time"])), 5)
		if kind == "creator_booking.cancelled" {
			return Content{Subject: t("A partner reading was cancelled"),
				Paragraphs: []string{t(fmt.Sprintf("%s cancelled the partner reading on %s (Italy time).", who, when))},
				Action:     &Action{Label: t("Open the chatroom"), URL: link}}, true
		}
		return Content{Subject: t("A partner reading was booked with you"),
			Paragraphs: []string{t(fmt.Sprintf("%s booked a %d-minute partner reading with you on %s (Italy time).", who, intOf(data["minutes"]), when)),
				t("The platform pays you for this reading at your usual rate.")},
			Action: &Action{Label: t("Open the chatroom"), URL: link}}, true
	}
	return Content{}, false
}

var monthNames = []string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
