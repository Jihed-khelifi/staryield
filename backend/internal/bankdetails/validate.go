// Package bankdetails validates and normalizes a creator's bank details (docs/creator-program.md §5).
// The checks live here once: the portal's form, the API and the payout
// providers all rely on the same rules (ABA checksum, IBAN mod-97 and the
// country's length, SWIFT/BIC shape, account numbers, the currency list, and
// never US dollars outside the United States).
package bankdetails

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// ValidABA reports whether s is a 9-digit routing number with a valid checksum
// (3·(d1+d4+d7) + 7·(d2+d5+d8) + (d3+d6+d9) divisible by 10).
func ValidABA(s string) bool {
	if len(s) != 9 {
		return false
	}
	var d [9]int
	for i := 0; i < 9; i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		d[i] = int(s[i] - '0')
	}
	sum := 3*(d[0]+d[3]+d[6]) + 7*(d[1]+d[4]+d[7]) + (d[2] + d[5] + d[8])
	return sum%10 == 0 && sum > 0
}

var usAccountPattern = regexp.MustCompile(`^[0-9]{4,17}$`)

// ValidUSAccount reports whether s is a US account number (4 to 17 digits).
func ValidUSAccount(s string) bool { return usAccountPattern.MatchString(s) }

// NormalizeIBAN removes spaces and upper-cases an IBAN as typed or pasted.
func NormalizeIBAN(s string) string {
	return strings.ToUpper(strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || r == ' ' {
			return -1
		}
		return r
	}, s))
}

// IBANProblem says what is wrong with a normalized IBAN.
type IBANProblem int

// IBAN problems.
const (
	IBANOk IBANProblem = iota
	IBANMalformed
	IBANWrongLength
)

// CheckIBAN validates a normalized IBAN: shape, the country's length and the
// mod-97 check digits.
func CheckIBAN(iban string) IBANProblem {
	if len(iban) < 15 || len(iban) > 34 {
		return IBANMalformed
	}
	for i := 0; i < len(iban); i++ {
		c := iban[i]
		isLetter, isDigit := c >= 'A' && c <= 'Z', c >= '0' && c <= '9'
		if i < 2 && !isLetter || i >= 2 && i < 4 && !isDigit || !isLetter && !isDigit {
			return IBANMalformed
		}
	}
	want := IBANLength(iban[:2])
	if want == 0 {
		return IBANMalformed
	}
	if len(iban) != want {
		return IBANWrongLength
	}
	if mod97(iban[4:]+iban[:4]) != 1 {
		return IBANMalformed
	}
	return IBANOk
}

// mod97 computes the ISO 7064 remainder of an IBAN rearranged for checking
// (letters count as 10..35), digit by digit so the number never overflows.
func mod97(s string) int {
	rem := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9':
			rem = (rem*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			rem = (rem*100 + int(c-'A') + 10) % 97
		default:
			return -1
		}
	}
	return rem
}

var swiftPattern = regexp.MustCompile(`^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$`)

// NormalizeSwift upper-cases a SWIFT/BIC code and removes spaces.
func NormalizeSwift(s string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
}

// ValidSwift reports whether s (normalized) is a SWIFT/BIC code with a known country in positions 5-6.
func ValidSwift(s string) bool { return swiftPattern.MatchString(s) && (ValidCountry(s[4:6])) }

var otherAccountPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 /.-]{3,33}$`)

// ValidOtherAccount reports whether s is a plausible non-IBAN account number (4 to 34 characters).
func ValidOtherAccount(s string) bool { return otherAccountPattern.MatchString(s) }

// Messages (English; the API translates them like every server message).
const (
	MsgHolder         = "Enter the account holder's name (2 to 120 characters)."
	MsgCountry        = "Choose a supported country."
	MsgCurrency       = "Choose a supported currency."
	MsgUSD            = "Payouts outside the United States are never made in US dollars. Choose the currency of your bank account."
	MsgUSOnlyUSD      = "Accounts in the United States are paid in US dollars."
	MsgRouting        = "Enter the 9-digit routing number."
	MsgRoutingInvalid = "This routing number is not valid. Check it against your checks or your bank's app."
	MsgUSAccount      = "Enter your account number (4 to 17 digits)."
	MsgAccountType    = "Choose checking or savings."
	MsgIBAN           = "Enter your IBAN."
	MsgIBANInvalid    = "This IBAN is not valid. Check the number."
	MsgIBANLength     = "This IBAN does not have the length used in its country."
	MsgSwift          = "Enter the bank's SWIFT/BIC code, for example DEUTDEFF."
	MsgOtherAccount   = "Enter your account number or IBAN (4 to 34 letters and digits)."
	MsgBankName       = "Enter the bank's name (up to 120 characters)."
	MsgBankAddress    = "Use up to 200 characters for the bank's address."
	MsgAddressLine    = "Enter the street address (up to 120 characters)."
	MsgAddressLine2   = "Use up to 120 characters."
	MsgAddressCity    = "Enter the city (up to 80 characters)."
	MsgAddressRegion  = "Enter the state or region (up to 80 characters)."
	MsgAddressPostal  = "Enter the postal code (up to 20 characters)."
	MsgAddressCountry = "Choose the country of the address."
	MsgOnlyOneVariant = "Enter either an IBAN or an account number, not both."
	MsgUnknownMethod  = "These bank details are not complete."
)

// Address is a postal address.
type Address struct {
	Line1      string `json:"line1"`
	Line2      string `json:"line2,omitempty"`
	City       string `json:"city"`
	Region     string `json:"region,omitempty"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// Input is a bank account as the creator enters it (PUT /me/creator/payout-account).
type Input struct {
	Country       string  `json:"country"`
	Currency      string  `json:"currency"`
	AccountHolder string  `json:"account_holder"`
	RoutingNumber string  `json:"routing_number,omitempty"`
	AccountNumber string  `json:"account_number,omitempty"`
	AccountType   string  `json:"account_type,omitempty"`
	IBAN          string  `json:"iban,omitempty"`
	SwiftBIC      string  `json:"swift_bic,omitempty"`
	BankName      string  `json:"bank_name,omitempty"`
	BankAddress   string  `json:"bank_address,omitempty"`
	Address       Address `json:"address"`
}

// Methods of a validated account.
const (
	MethodACH               = "ach"
	MethodInternationalWire = "international_wire"
)

// Details are the normalized bank details (what is sealed) with the payment
// method they imply.
type Details struct {
	Input
	Method string `json:"method"`
}

// Hint is the only part of the account ever shown again: the last four
// characters of the IBAN or the account number.
func (d Details) Hint() string {
	id := d.AccountNumber
	if d.IBAN != "" {
		id = d.IBAN
	}
	if n := len(id); n > 4 {
		id = id[n-4:]
	}
	return "•••• " + id
}

// SameAccount reports whether two sets of details point at the same bank account.
func SameAccount(a, b Details) bool {
	return a.Method == b.Method && a.Country == b.Country && a.Currency == b.Currency && a.RoutingNumber == b.RoutingNumber &&
		a.AccountNumber == b.AccountNumber && a.IBAN == b.IBAN && a.SwiftBIC == b.SwiftBIC && a.AccountType == b.AccountType &&
		a.AccountHolder == b.AccountHolder
}

func cleanLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func runes(s string) int { return utf8.RuneCountInString(s) }

// Validate normalizes and checks the input. The returned fields map has one
// message per invalid field, keyed by JSON path ("address.city"); when it is
// empty the details are valid.
func Validate(in Input) (Details, map[string]string) {
	fields := map[string]string{}
	d := Details{Input: Input{Country: strings.ToUpper(strings.TrimSpace(in.Country)), Currency: strings.ToUpper(strings.TrimSpace(in.Currency)),
		AccountHolder: cleanLine(in.AccountHolder)}}
	if n := runes(d.AccountHolder); n < 2 || n > 120 {
		fields["account_holder"] = MsgHolder
	}
	if !ValidCountry(d.Country) {
		fields["country"] = MsgCountry
	}
	switch {
	case d.Country == "US" && d.Currency != "USD":
		fields["currency"] = MsgUSOnlyUSD
	case d.Country != "US" && d.Currency == "USD":
		fields["currency"] = MsgUSD
	case !ValidCurrency(d.Currency):
		fields["currency"] = MsgCurrency
	}
	if d.Country == "US" {
		validateACH(&d, in, fields)
	} else if d.Country != "" {
		validateWire(&d, in, fields)
	}
	validateAddress(&d, in.Address, fields)
	if len(fields) > 0 {
		return Details{}, fields
	}
	return d, fields
}

func validateACH(d *Details, in Input, fields map[string]string) {
	d.Method = MethodACH
	d.RoutingNumber = strings.TrimSpace(in.RoutingNumber)
	d.AccountNumber = strings.TrimSpace(in.AccountNumber)
	d.AccountType = strings.TrimSpace(in.AccountType)
	switch {
	case len(d.RoutingNumber) != 9 || strings.Trim(d.RoutingNumber, "0123456789") != "":
		fields["routing_number"] = MsgRouting
	case !ValidABA(d.RoutingNumber):
		fields["routing_number"] = MsgRoutingInvalid
	}
	if !ValidUSAccount(d.AccountNumber) {
		fields["account_number"] = MsgUSAccount
	}
	if d.AccountType != "checking" && d.AccountType != "savings" {
		fields["account_type"] = MsgAccountType
	}
}

func validateWire(d *Details, in Input, fields map[string]string) {
	d.Method = MethodInternationalWire
	d.IBAN = NormalizeIBAN(in.IBAN)
	d.AccountNumber = strings.TrimSpace(in.AccountNumber)
	d.SwiftBIC = NormalizeSwift(in.SwiftBIC)
	d.BankName = cleanLine(in.BankName)
	d.BankAddress = cleanLine(in.BankAddress)
	switch {
	case d.IBAN != "" && d.AccountNumber != "":
		fields["iban"] = MsgOnlyOneVariant
	case d.IBAN != "":
		switch CheckIBAN(d.IBAN) {
		case IBANMalformed:
			fields["iban"] = MsgIBANInvalid
		case IBANWrongLength:
			fields["iban"] = MsgIBANLength
		}
		// The SWIFT/BIC is optional with an IBAN (the bank is derived from it).
		if d.SwiftBIC != "" && !ValidSwift(d.SwiftBIC) {
			fields["swift_bic"] = MsgSwift
		}
	case d.AccountNumber != "":
		if !ValidOtherAccount(d.AccountNumber) {
			fields["account_number"] = MsgOtherAccount
		}
		if !ValidSwift(d.SwiftBIC) {
			fields["swift_bic"] = MsgSwift
		}
		if n := runes(d.BankName); n < 2 || n > 120 {
			fields["bank_name"] = MsgBankName
		}
	default:
		fields["iban"] = MsgIBAN
	}
	if runes(d.BankAddress) > 200 {
		fields["bank_address"] = MsgBankAddress
	}
}

func validateAddress(d *Details, in Address, fields map[string]string) {
	a := Address{Line1: cleanLine(in.Line1), Line2: cleanLine(in.Line2), City: cleanLine(in.City), Region: cleanLine(in.Region),
		PostalCode: cleanLine(in.PostalCode), Country: strings.ToUpper(strings.TrimSpace(in.Country))}
	if n := runes(a.Line1); n < 2 || n > 120 {
		fields["address.line1"] = MsgAddressLine
	}
	if runes(a.Line2) > 120 {
		fields["address.line2"] = MsgAddressLine2
	}
	if n := runes(a.City); n < 1 || n > 80 {
		fields["address.city"] = MsgAddressCity
	}
	// A state is required for US addresses (Mercury needs it), optional elsewhere.
	if n := runes(a.Region); n > 80 || (a.Country == "US" && n < 2) {
		fields["address.region"] = MsgAddressRegion
	}
	if n := runes(a.PostalCode); n < 2 || n > 20 {
		fields["address.postal_code"] = MsgAddressPostal
	}
	if !ValidCountry(a.Country) {
		fields["address.country"] = MsgAddressCountry
	}
	d.Address = a
}
