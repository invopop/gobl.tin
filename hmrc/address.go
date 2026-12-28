package hmrc

import (
	"strings"

	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/l10n"
	"github.com/invopop/gobl/org"
)

// hmrcOffice is the first line of the HMRC office address that HMRC gives
// for a trader with a non-UK address.
const hmrcOffice = "HM REVENUE AND CUSTOMS"

// countryLines are the country names that some traders give as the last
// address line. The country code already says the country.
var countryLines = map[string]bool{
	"UNITED KINGDOM": true, "UK": true, "U.K.": true, "GREAT BRITAIN": true, "GB": true,
	"ENGLAND": true, "SCOTLAND": true, "WALES": true, "NORTHERN IRELAND": true,
}

// address is the address that HMRC holds. Only line1 and countryCode are
// always present.
type address struct {
	Line1       string `json:"line1"`
	Line2       string `json:"line2"`
	Line3       string `json:"line3"`
	Line4       string `json:"line4"`
	Line5       string `json:"line5"`
	Postcode    string `json:"postcode"`
	CountryCode string `json:"countryCode"`
}

// toOrg maps the HMRC address onto a GOBL address. HMRC gives the street
// part as free lines. The first line is the street. When there are more
// lines, the last one is the post town, which is the usual order of a UK
// address, and the lines between them are the extra street part. The HMRC
// office of a trader with a non-UK address is no address. A last line with
// the country or the postcode is dropped, because they have their own fields.
func (a *address) toOrg() *org.Address {
	if a == nil {
		return nil
	}
	var lines []string
	for _, l := range []string{a.Line1, a.Line2, a.Line3, a.Line4, a.Line5} {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) > 0 && strings.EqualFold(lines[0], hmrcOffice) {
		return nil
	}
	postcode := strings.TrimSpace(a.Postcode)
	for len(lines) > 1 {
		last := lines[len(lines)-1]
		if !countryLines[strings.ToUpper(last)] && !samePostcode(last, postcode) {
			break
		}
		lines = lines[:len(lines)-1]
	}
	out := &org.Address{
		Code:    cbc.Code(postcode),
		Country: l10n.ISOCountryCode(strings.ToUpper(strings.TrimSpace(a.CountryCode))),
	}
	switch len(lines) {
	case 0:
	case 1:
		out.Street = lines[0]
	default:
		out.Street = lines[0]
		out.StreetExtra = strings.Join(lines[1:len(lines)-1], ", ")
		out.Locality = lines[len(lines)-1]
	}
	if out.Street == "" && out.Code == "" {
		return nil
	}
	return out
}

// samePostcode reports whether a line is the postcode, ignoring spaces and
// case.
func samePostcode(line, postcode string) bool {
	squash := func(s string) string { return strings.ToUpper(strings.ReplaceAll(s, " ", "")) }
	return postcode != "" && squash(line) == squash(postcode)
}
