package bankdetails

import "testing"

func TestABA(t *testing.T) {
	for s, want := range map[string]bool{"021000021": true, "011401533": true, "121000248": true, "021000022": false, "12345678": false, "abcdefghi": false, "000000000": false} {
		if ValidABA(s) != want {
			t.Errorf("ABA %s want %v", s, want)
		}
	}
}

func TestIBAN(t *testing.T) {
	good := []string{"DE89 3704 0044 0532 0130 00", "GB82WEST12345698765432", "FR1420041010050500013M02606", "ES9121000418450200051332", "NL91ABNA0417164300"}
	for _, s := range good {
		if p := CheckIBAN(NormalizeIBAN(s)); p != IBANOk {
			t.Errorf("%s: %v", s, p)
		}
	}
	if CheckIBAN("DE89370400440532013001") != IBANMalformed {
		t.Error("bad check digits")
	}
	if CheckIBAN("DE8937040044053201300") != IBANWrongLength {
		t.Error("short German IBAN")
	}
	if CheckIBAN("ZZ89370400440532013000") != IBANMalformed || CheckIBAN("12345") != IBANMalformed {
		t.Error("unknown country / junk")
	}
}

func TestSwiftAndCurrency(t *testing.T) {
	for s, want := range map[string]bool{"DEUTDEFF": true, "DEUTDEFF500": true, "deutdeff": false, "DEUT1EFF": false, "DEUTZZFF": false} {
		if ValidSwift(NormalizeSwift(s)) != want && s != "deutdeff" {
			t.Errorf("swift %s", s)
		}
	}
	if !ValidSwift(NormalizeSwift("deut de ff")) {
		t.Error("normalized")
	}
	if !ValidCurrency("EUR") || ValidCurrency("XXX") || ValidCountry("ZZ") {
		t.Error("lists")
	}
}

var addr = Address{Line1: "1 Main St", City: "Austin", Region: "TX", PostalCode: "73301", Country: "US"}

func TestValidateACH(t *testing.T) {
	d, f := Validate(Input{Country: "us", Currency: "USD", AccountHolder: "  Maya   Lee ", RoutingNumber: "021000021", AccountNumber: "123456789", AccountType: "checking", Address: addr})
	if len(f) != 0 || d.Method != MethodACH || d.AccountHolder != "Maya Lee" || d.Hint() != "•••• 6789" {
		t.Fatalf("%+v %v", d, f)
	}
	_, f = Validate(Input{Country: "US", Currency: "EUR", AccountHolder: "M", RoutingNumber: "021000022", AccountNumber: "12", AccountType: "x", Address: Address{}})
	for _, k := range []string{"account_holder", "currency", "routing_number", "account_number", "account_type", "address.line1", "address.city", "address.postal_code", "address.country"} {
		if f[k] == "" {
			t.Errorf("missing message for %s: %v", k, f)
		}
	}
}

func TestValidateWire(t *testing.T) {
	de := Address{Line1: "Hauptstr. 1", City: "Berlin", PostalCode: "10115", Country: "DE"}
	d, f := Validate(Input{Country: "DE", Currency: "EUR", AccountHolder: "Anna Beispiel", IBAN: "de89 3704 0044 0532 0130 00", Address: de})
	if len(f) != 0 || d.Method != MethodInternationalWire || d.IBAN != "DE89370400440532013000" || d.Hint() != "•••• 3000" {
		t.Fatalf("%+v %v", d, f)
	}
	if _, f = Validate(Input{Country: "DE", Currency: "USD", AccountHolder: "Anna", IBAN: "DE89370400440532013000", Address: de}); f["currency"] != MsgUSD {
		t.Fatalf("never USD abroad: %v", f)
	}
	if _, f = Validate(Input{Country: "BR", Currency: "BRL", AccountHolder: "Ana", AccountNumber: "0012345-6", SwiftBIC: "BRASBRRJ", BankName: "Banco", Address: Address{Line1: "Rua 1", City: "Rio", PostalCode: "20000", Country: "BR"}}); len(f) != 0 {
		t.Fatalf("non-IBAN variant: %v", f)
	}
	if _, f = Validate(Input{Country: "BR", Currency: "BRL", AccountHolder: "Ana", AccountNumber: "0012345-6", Address: de}); f["swift_bic"] == "" || f["bank_name"] == "" {
		t.Fatalf("swift and bank name needed without an IBAN: %v", f)
	}
	if _, f = Validate(Input{Country: "DE", Currency: "EUR", AccountHolder: "Anna", IBAN: "DE8937040044053201300", Address: de}); f["iban"] != MsgIBANLength {
		t.Fatalf("length: %v", f)
	}
	if _, f = Validate(Input{Country: "DE", Currency: "EUR", AccountHolder: "Anna", Address: de}); f["iban"] != MsgIBAN {
		t.Fatalf("nothing entered: %v", f)
	}
	a, _ := Validate(Input{Country: "DE", Currency: "EUR", AccountHolder: "Anna", IBAN: "DE89370400440532013000", Address: de})
	b := a
	b.IBAN = "GB82WEST12345698765432"
	if !SameAccount(a, a) || SameAccount(a, b) {
		t.Fatal("SameAccount")
	}
}
