package hmrc

import (
	"testing"

	"github.com/invopop/gobl/org"
	"github.com/stretchr/testify/assert"
)

func TestAddress(t *testing.T) {
	tests := []struct {
		name string
		in   *address
		want *org.Address
	}{
		{"no address", nil, nil},
		{
			"one line",
			&address{Line1: "131B Barton Hamlet", Postcode: "SW97 5CK", CountryCode: "GB"},
			&org.Address{Street: "131B Barton Hamlet", Code: "SW97 5CK", Country: "GB"},
		},
		{
			"two lines: the last one is the post town",
			&address{Line1: "1 High Street", Line2: "Guildford", Postcode: "GU1 1AA", CountryCode: "GB"},
			&org.Address{Street: "1 High Street", Locality: "Guildford", Code: "GU1 1AA", Country: "GB"},
		},
		{
			"the lines between are the extra street part",
			&address{Line1: "Unit 4", Line2: "Riverside Park", Line3: " ", Line4: "Old Road", Line5: "Leeds", Postcode: "LS1 1AA", CountryCode: "gb"},
			&org.Address{Street: "Unit 4", StreetExtra: "Riverside Park, Old Road", Locality: "Leeds", Code: "LS1 1AA", Country: "GB"},
		},
		{
			"the HMRC office of a trader with a non-UK address is no address",
			&address{Line1: "HM REVENUE AND CUSTOMS", Line2: "RUBY HOUSE", Line3: "8 RUBY PLACE", Line4: "ABERDEEN", Postcode: "AB10 1ZP", CountryCode: "GB"},
			nil,
		},
		{
			"a last line with the country is dropped",
			&address{Line1: "1 VICTORIA STREET", Line2: "LONDON", Line3: "UNITED KINGDOM", Postcode: "SW1H 0ET", CountryCode: "GB"},
			&org.Address{Street: "1 VICTORIA STREET", Locality: "LONDON", Code: "SW1H 0ET", Country: "GB"},
		},
		{
			"a last line with the postcode is dropped",
			&address{Line1: "BUSINESS INNOVATION CENTRE", Line2: "BINLEY BUSINESS PARK", Line3: "COVENTRY", Line4: "CV3 2TX", Postcode: "CV3 2TX", CountryCode: "GB"},
			&org.Address{Street: "BUSINESS INNOVATION CENTRE", StreetExtra: "BINLEY BUSINESS PARK", Locality: "COVENTRY", Code: "CV3 2TX", Country: "GB"},
		},
		{
			"a single line with the country stays",
			&address{Line1: "ENGLAND", CountryCode: "GB"},
			&org.Address{Street: "ENGLAND", Country: "GB"},
		},
		{
			"a county after the post town is the region",
			&address{Line1: "CARNIVAL HOUSE", Line2: "100 HARBOUR PARADE", Line3: "SOUTHAMPTON", Line4: "HAMPSHIRE", Postcode: "SO15 1ST", CountryCode: "GB"},
			&org.Address{Street: "CARNIVAL HOUSE", StreetExtra: "100 HARBOUR PARADE", Locality: "SOUTHAMPTON", Region: "HAMPSHIRE", Code: "SO15 1ST", Country: "GB"},
		},
		{
			"the county comes before a dropped country line",
			&address{Line1: "BRADFORD ROYAL INFIRMARY", Line2: "DUCKWORTH LANE", Line3: "BRADFORD", Line4: "WEST YORKSHIRE", Line5: "UNITED KINGDOM", Postcode: "BD9 6RJ", CountryCode: "GB"},
			&org.Address{Street: "BRADFORD ROYAL INFIRMARY", StreetExtra: "DUCKWORTH LANE", Locality: "BRADFORD", Region: "WEST YORKSHIRE", Code: "BD9 6RJ", Country: "GB"},
		},
		{
			"a county with a dot is a county",
			&address{Line1: "1 MAIN STREET", Line2: "OMAGH", Line3: "CO. TYRONE", Postcode: "BT78 1AA", CountryCode: "GB"},
			&org.Address{Street: "1 MAIN STREET", Locality: "OMAGH", Region: "CO. TYRONE", Code: "BT78 1AA", Country: "GB"},
		},
		{
			"a county after the street alone stays the locality",
			&address{Line1: "1 HIGH STREET", Line2: "Kent", Postcode: "CT1 1AA", CountryCode: "GB"},
			&org.Address{Street: "1 HIGH STREET", Locality: "Kent", Code: "CT1 1AA", Country: "GB"},
		},
		{
			"a town with a county name stays the locality",
			&address{Line1: "TOWN HALL", Line2: "1 MARKET PLACE", Line3: "DURHAM", Postcode: "DH1 3NJ", CountryCode: "GB"},
			&org.Address{Street: "TOWN HALL", StreetExtra: "1 MARKET PLACE", Locality: "DURHAM", Code: "DH1 3NJ", Country: "GB"},
		},
		{
			"a line with only a house number joins the street",
			&address{Line1: "20", Line2: "ROPEMAKER STREET", Line3: "LONDON", Postcode: "EC2Y 9AR", CountryCode: "GB"},
			&org.Address{Street: "20 ROPEMAKER STREET", Locality: "LONDON", Code: "EC2Y 9AR", Country: "GB"},
		},
		{
			"a range of house numbers joins the street",
			&address{Line1: "29A-30", Line2: "MONMOUTH STREET", Line3: "BATH", Postcode: "BA1 2AP", CountryCode: "GB"},
			&org.Address{Street: "29A-30 MONMOUTH STREET", Locality: "BATH", Code: "BA1 2AP", Country: "GB"},
		},
		{
			"a house number never joins the post town",
			&address{Line1: "20", Line2: "LONDON", Postcode: "EC2Y 9AR", CountryCode: "GB"},
			&org.Address{Street: "20", Locality: "LONDON", Code: "EC2Y 9AR", Country: "GB"},
		},
		{
			"a line for the attention of a person is dropped",
			&address{Line1: "FAO JANE DOE", Line2: "VODAFONE HOUSE", Line3: "THE CONNECTION", Line4: "NEWBURY", Postcode: "RG14 2FN", CountryCode: "GB"},
			&org.Address{Street: "VODAFONE HOUSE", StreetExtra: "THE CONNECTION", Locality: "NEWBURY", Code: "RG14 2FN", Country: "GB"},
		},
		{
			"a care of line is dropped",
			&address{Line1: "C/O FINANCE & PLANNING", Line2: "NEWCASTLE UNIVERSITY", Line3: "NEWCASTLE UPON TYNE", Postcode: "NE1 7RU", CountryCode: "GB"},
			&org.Address{Street: "NEWCASTLE UNIVERSITY", Locality: "NEWCASTLE UPON TYNE", Code: "NE1 7RU", Country: "GB"},
		},
		{
			"a word that starts like an attention line stays",
			&address{Line1: "FAOLAN HOUSE", Line2: "LEEDS", Postcode: "LS1 1AA", CountryCode: "GB"},
			&org.Address{Street: "FAOLAN HOUSE", Locality: "LEEDS", Code: "LS1 1AA", Country: "GB"},
		},
		{
			"no street and no postcode is no address",
			&address{CountryCode: "GB"},
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.in.toOrg())
		})
	}
}
