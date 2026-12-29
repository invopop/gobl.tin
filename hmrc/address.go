package hmrc

import (
	"regexp"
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

// counties are the UK county names, current and former, that traders give
// after the post town, with their usual short forms. They are compared
// without dots, so "CO. ANTRIM" is "CO ANTRIM". Names that are also towns,
// such as Durham or Armagh, are left out.
var counties = upperSet(
	// England
	"AVON", "BEDFORDSHIRE", "BEDS", "BERKSHIRE", "BERKS", "BUCKINGHAMSHIRE", "BUCKS",
	"CAMBRIDGESHIRE", "CAMBS", "CHESHIRE", "CLEVELAND", "CORNWALL", "COUNTY DURHAM",
	"CO DURHAM", "CUMBERLAND", "CUMBRIA", "DERBYSHIRE", "DEVON", "DORSET",
	"EAST RIDING OF YORKSHIRE", "EAST YORKSHIRE", "EAST SUSSEX", "E SUSSEX", "ESSEX",
	"GLOUCESTERSHIRE", "GLOS", "GREATER LONDON", "GREATER MANCHESTER", "HAMPSHIRE",
	"HANTS", "HEREFORDSHIRE", "HERTFORDSHIRE", "HERTS", "HUMBERSIDE", "NORTH HUMBERSIDE",
	"SOUTH HUMBERSIDE", "HUNTINGDONSHIRE", "ISLE OF WIGHT", "KENT", "LANCASHIRE", "LANCS",
	"LEICESTERSHIRE", "LEICS", "LINCOLNSHIRE", "LINCS", "MERSEYSIDE", "MIDDLESEX", "MIDDX",
	"NORFOLK", "NORTH YORKSHIRE", "N YORKS", "NORTH SOMERSET", "NORTHAMPTONSHIRE",
	"NORTHANTS", "NORTHUMBERLAND", "NOTTINGHAMSHIRE", "NOTTS", "OXFORDSHIRE", "OXON",
	"RUTLAND", "SHROPSHIRE", "SALOP", "SOMERSET", "SOUTH YORKSHIRE", "S YORKS",
	"STAFFORDSHIRE", "STAFFS", "SUFFOLK", "SURREY", "SUSSEX", "TYNE AND WEAR", "TYNE & WEAR",
	"WARWICKSHIRE", "WEST MIDLANDS", "W MIDLANDS", "WEST SUSSEX", "W SUSSEX",
	"WEST YORKSHIRE", "W YORKS", "WESTMORLAND", "WILTSHIRE", "WILTS", "WORCESTERSHIRE",
	"WORCS", "YORKSHIRE",
	// Wales
	"ANGLESEY", "ISLE OF ANGLESEY", "CARMARTHENSHIRE", "CEREDIGION", "CLWYD",
	"DENBIGHSHIRE", "DYFED", "FLINTSHIRE", "GLAMORGAN", "MID GLAMORGAN", "SOUTH GLAMORGAN",
	"WEST GLAMORGAN", "VALE OF GLAMORGAN", "GWENT", "GWYNEDD", "MONMOUTHSHIRE",
	"PEMBROKESHIRE", "POWYS",
	// Scotland
	"ABERDEENSHIRE", "ANGUS", "ARGYLL", "ARGYLL AND BUTE", "AYRSHIRE", "NORTH AYRSHIRE",
	"SOUTH AYRSHIRE", "EAST AYRSHIRE", "BANFFSHIRE", "BERWICKSHIRE", "BORDERS",
	"SCOTTISH BORDERS", "CAITHNESS", "CLACKMANNANSHIRE", "DUMFRIES AND GALLOWAY",
	"DUMFRIESSHIRE", "DUNBARTONSHIRE", "EAST DUNBARTONSHIRE", "WEST DUNBARTONSHIRE",
	"EAST LOTHIAN", "FIFE", "HIGHLAND", "INVERNESS-SHIRE", "KINCARDINESHIRE",
	"LANARKSHIRE", "NORTH LANARKSHIRE", "SOUTH LANARKSHIRE", "LOTHIAN", "MIDLOTHIAN",
	"MORAY", "MORAYSHIRE", "ORKNEY", "PERTH AND KINROSS", "PERTHSHIRE", "RENFREWSHIRE",
	"EAST RENFREWSHIRE", "ROSS-SHIRE", "ROXBURGHSHIRE", "SHETLAND", "STIRLINGSHIRE",
	"SUTHERLAND", "WEST LOTHIAN",
	// Northern Ireland
	"COUNTY ANTRIM", "CO ANTRIM", "COUNTY ARMAGH", "CO ARMAGH", "COUNTY DOWN", "CO DOWN",
	"COUNTY FERMANAGH", "CO FERMANAGH", "COUNTY LONDONDERRY", "CO LONDONDERRY",
	"COUNTY DERRY", "CO DERRY", "COUNTY TYRONE", "CO TYRONE",
)

// bareNumber matches a line with only a house number or a range, such as
// "20" or "29A-30".
var bareNumber = regexp.MustCompile(`^\d+[A-Za-z]?(-\d+[A-Za-z]?)?$`)

// attentionLine matches a line that names the person or team that receives
// HMRC's letters, such as "FAO ..." or "C/O ...". It is not part of the
// trader's address.
var attentionLine = regexp.MustCompile(`(?i)^(FAO|F\.A\.O|ATTN|ATTENTION|C/O|CARE OF)\b`)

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
// A county after the post town is the region. A line with only a house
// number joins the street line after it. A line for the attention of a
// person or a team is dropped.
func (a *address) toOrg() *org.Address {
	if a == nil {
		return nil
	}
	var lines []string
	for _, l := range []string{a.Line1, a.Line2, a.Line3, a.Line4, a.Line5} {
		if l = strings.TrimSpace(l); l != "" && !attentionLine.MatchString(l) {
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
	if len(lines) > 2 && counties[strings.ToUpper(strings.ReplaceAll(lines[len(lines)-1], ".", ""))] {
		out.Region = lines[len(lines)-1]
		lines = lines[:len(lines)-1]
	}
	lines = joinNumbers(lines)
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

// joinNumbers joins a line with only a house number to the next line, when
// that line is not the post town.
func joinNumbers(lines []string) []string {
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		if bareNumber.MatchString(lines[i]) && i+1 < len(lines)-1 {
			out = append(out, lines[i]+" "+lines[i+1])
			i++
			continue
		}
		out = append(out, lines[i])
	}
	return out
}

func upperSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, n := range names {
		set[strings.ToUpper(n)] = true
	}
	return set
}
