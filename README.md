# gobl.tin

Verify the identifiers of GOBL parties against the registers that issue them, read what the register holds, and patch the party.

Copyright [Invopop Ltd.](https://invopop.com) 2026. Released publicly under the [Apache License Version 2.0](LICENSE). For commercial licenses please contact the [dev team at invopop](mailto:dev@invopop.com). In order to accept contributions to this library we will require transferring copyrights to Invopop Ltd.

## Vocabulary

- A **party** is a GOBL `org.Party`.
- An **identifier** is the party's `tax_id`, or an entry of `identities` with a type that a verifier covers, such as a French `SIREN`.
- A **verifier** is one register client. See [Registers](#registers) for the built-in ones.
- A **register** is the external authority a verifier asks, for example VIES or the AEAT census.
- A **check** is the outcome for one identifier.
- A **report** is the `Report` for one party: one check per identifier.
- A **record** is what the register holds for an identifier.
- A **mismatch** is one field where the party disagrees with the record.
- A **patch** writes what the register holds back into the party.

## Registers

Each register has its own package and README:

| Package | Register | Tax IDs |
|---|---|---|
| [`vies`](vies/README.md) | VIES, the European Commission | EU VAT numbers |
| [`aeat`](aeat/README.md) | AEAT census, Spain | Spanish NIFs |
| [`dgfip`](dgfip/README.md) | DGFiP open data, France | French VAT numbers |
| [`sirene`](sirene/README.md) | Sirene, France | `SIREN` identities |
| [`hmrc`](hmrc/README.md) | HMRC VAT register, UK | UK VAT numbers |

## Go package

### Verify a party

`tin.New` takes an ordered list of verifiers. For each identifier of a party, only the first verifier that supports it is asked. When it cannot answer, the check is `unverified` and has its failure; no other verifier is asked. `Client.Verify` returns an error only for a nil party.

```go
package main

import (
	"context"
	"fmt"

	tin "github.com/invopop/gobl.tin"
	"github.com/invopop/gobl.tin/vies"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/tax"
)

func main() {
	party := &org.Party{
		Name:  "Google Ireland",
		TaxID: &tax.Identity{Country: "IE", Code: "6388047V"},
	}

	c := tin.New(vies.New())
	report, err := c.Verify(context.Background(), party)
	if err != nil {
		panic(err)
	}

	for _, check := range report.Checks {
		fmt.Println(check.Path, check.Status, check.Source)
		for _, m := range check.Mismatches {
			fmt.Printf("  %s: document %q, register %q\n", m.Path, m.Document, m.Register)
		}
	}
	fmt.Println("valid:", report.Valid())
}
```

A client with no verifiers, `tin.New()`, is valid and marks every identifier `unsupported`. Nil verifiers are skipped. Two verifiers may share a `Source`; argument order still decides which one answers.

The client holds no cache, so every call reaches the register. The client is safe for concurrent use when its verifiers are.

A single tax ID has its own method. It returns a check with an empty `Path`, because there is no party document to point into; its mismatch paths are relative to the tax ID, `/code` and `/country`. A tax ID that no verifier covers is a check with status `unsupported`, not an error:

```go
check, err := c.VerifyTaxID(ctx, &tax.Identity{Country: "DE", Code: "282741168"})
```

Coverage is queryable without a request, over the client's verifiers:

```go
c.SupportsTaxID(&tax.Identity{Country: "ES", Code: "B85905495"}) // true with VIES
c.SupportsTaxID(&tax.Identity{Country: "US", Code: "123456789"}) // false with VIES
```

### Write a verifier

A verifier implements `tin.Verifier`:

```go
type Verifier interface {
	Source() cbc.Key
	Supports(id Identifier) bool
	Verify(ctx context.Context, req Request) (*Answer, error)
}
```

`Identifier` describes the identifier: its path in the party, its type, its country and its normalized code. The type is empty for a tax ID and holds the identity type, such as `SIREN`, for an entry of `identities`. `Supports` routes on it alone. `Request` is what `Verify` receives: the `Identifier` and the `Party` it belongs to, as read-only context for registers that need more than the code, such as a name. `Party` is nil for `VerifyTaxID`; a verifier that needs it returns `ErrInput`. Consumers never construct either; the client builds them from GOBL types. `NormalizeTaxID` and `NormalizeIdentity` return a copy of a tax ID or an identity as the client checks it, for a caller that compares identifiers before `Verify`.

A verifier that covers entries of `identities` also implements `tin.IdentityVerifier`. `IdentityTypes()` lists the identity types it covers, for example `SIREN`. The client offers an identity only to such a verifier, and only when it lists the identity's type, so a verifier that knows only tax IDs never sees an identity. A party may hold identities that no verifier covers; they get no check.

A verifier whose answer depends on party data, and not only on the identifier, also implements `tin.PartyKeyer`. `PartyKey(req)` returns that data, normalized, or `""` when the answer depends on the identifier only. An application that stores answers adds it to its key, so that two requests with one identifier and different party data never share an answer. For example, AEAT returns the name of a natural person.

`Answer` is only what the register knows: `Status` (`valid` or `invalid`), the `Record` when disclosed, the `TaxID` the register echoes, and `CheckedAt` (zero means now). The client builds the check around it: path, identifier, source, mismatches. A verifier returns an error only when the register cannot answer. An invalid identifier is an answer with status `invalid` and a nil error. Any other status, including empty, makes the check `unverified`.

Document a new verifier in a README in its package, and add it to [Registers](#registers).

To use a new verifier in the command line, add a `register` in its own file under `cmd/gobl.tin`, as `aeat.go` does, and list it in `defaultRegisters` in routing order. A register adds its own flags and builds its verifier, so the `verify` command needs no change.

## Report

A report has one check per identifier: the `tax_id` first, then each covered entry of `identities` in order. An identifier whose code is empty after normalization gets no check, and an identity without a type gets none either. The report is then empty when nothing is left. A check carries:

- `path`: the JSON Pointer ([RFC 6901](https://www.rfc-editor.org/rfc/rfc6901)) of the identifier in the party, `/tax_id` or `/identities/<index>`.
- `tax_id`: the normalized tax ID, as the register echoes it. Absent for an identity.
- `identity`: the normalized identity, for an entry of `identities`: its type and its code without separators.
- `status`: `valid`, `invalid`, `unsupported` or `unverified`.
- `source`: the verifier that answered, for example `vies`. Empty when unsupported.
- `checked_at`: when the register answered. Absent when unsupported or unverified.
- `record`: what the register holds, when disclosed: the `name`, and the `address` only when it is structured.
- `mismatches`: fields where the party disagrees with the record. Each carries a typed `field` (`name` or `tax_id`), the JSON Pointer `path` of the value (`/name`, `/tax_id/code`, `/tax_id/country`), the `document` value and the `register` value. The client compares the name with `NameMatches`, which folds case, accents, punctuation and whitespace. A record with `name_confirmed` gives no name mismatch: the register compared the name itself and accepted it, although it may write it differently. The patch still writes the register's name.
- `reason`: the register's reason for an `invalid` answer, when it gives one.
- `failure`: the register failure message, only when the status is `unverified`. The Go error is available through `Check.Err()`.

Every path is a JSON Pointer relative to the party document. A consumer that patches an invoice prefixes the party's location, `/customer` or `/supplier`. Go consumers match on the typed values, `Check.TaxID`, `Check.Identity` and `Mismatch.Field`, rather than parsing paths; the pointer is for JSON consumers.

```json
{"checks":[{"path":"/tax_id","tax_id":{"country":"IE","code":"6388047V"},"status":"valid","source":"vies","checked_at":"2026-09-25T09:06:48Z","record":{"name":"GOOGLE IRELAND LIMITED"},"mismatches":[{"field":"name","path":"/name","document":"Google Ireland","register":"GOOGLE IRELAND LIMITED"}]}]}
```

`Report.Valid()` is true when every check that a verifier answered is `valid`. A report with an `invalid` or `unverified` check is not valid. A report where every check is `unsupported` is not valid either: no identifier is verified.

### Record status

`Record.Status` is the standing of the party in its register: `active`, `inactive`, `dissolved` or `revoked`. `revoked` means that the authority that issued the identifier revoked it: the register still identifies the party, but the identifier has no legal effect. Verifiers map register values onto this vocabulary and leave it empty for values they do not know. It does not change the check status: a recognised but dissolved company is `valid` with `Record.Status` `dissolved`, and the consumer decides.

## Patch

`tin.Patch(party, report)` builds an [RFC 7396](https://www.rfc-editor.org/rfc/rfc7396) JSON merge patch on the party, with what the register holds and the party does not. It is a best effort for each field the register gives in a form GOBL can take as is. A patch with nothing to write is `{}`. A nil party or report is `ErrInput`.

```go
patch, err := tin.Patch(party, report)
```

| Field | Written when | Effect |
|---|---|---|
| `name` | The register gives a name that is not exactly the party's | The register's name replaces the party's. A masked name (`---`) is no name, so it is never written. The comparison is exact, so a name that differs only by case is written although the report has no name mismatch, which folds case. |
| `addresses` | The register gives a structured address that is not already the party's first | The registered address becomes the first address. When the party holds it further down, it moves to the front and nothing is dropped; otherwise it replaces the first address and the others stay. Addresses are compared by the fields that locate them, so a label alone is no address, and the same place under another label is not written again. A free-text address is never written. |
| `tax_id`, `identities` | Never | They are what was verified. |

Checks are read in report order, and the first valid record that has a value for a field wins. Records behind `invalid`, `unverified` or `unsupported` checks are never read. A record is read only when its check is about the party's own `tax_id` or one of its own identities, by type and code; a report for another party writes nothing. A merge patch replaces arrays whole, so `addresses` always appears as the full array. Applied once, a patch leaves nothing to write: a second patch from the same register is `{}`.

## Errors

An invalid identifier is a status, not an error. A register that cannot answer is a check with status `unverified` that carries the failure; `Verify` still returns a nil error. `Check.Err()` returns the Go error so that callers can match it:

- `ErrInput`: the input is malformed or incomplete. A nil party, an identifier without a code, or a request the register rejected as badly formed (HTTP 400). An `ErrInput` without a code comes from a verifier before any request, and its message says what the identifier or the party lacks, so an application can show it to its user.
- `ErrNetwork`: the request failed below HTTP. A dial error, a timeout, or a response that could not be decoded. It says nothing about the identifier.
- `ErrServer`: the register answered with an unexpected status, for example a 500. The HTTP status is available through the `Code()` accessor. A verifier that is configured wrong, for example with no credentials or an invalid base URL, is also `ErrServer`, without a code.
- `RateLimitedError`: the register's request budget is exhausted (HTTP 429). It carries a `RetryAfter` duration so the caller can requeue with a precise delay, and a `Reason` when the register names the limit.

Match the sentinels with `errors.Is` and `RateLimitedError` with `errors.As`:

```go
for _, check := range report.Checks {
	if check.Status != tin.StatusUnverified {
		continue
	}
	var rl *tin.RateLimitedError
	switch err := check.Err(); {
	case errors.As(err, &rl):
		// Retry after rl.RetryAfter.
	case errors.Is(err, tin.ErrInput):
		// The register rejected the identifier as badly formed.
	case errors.Is(err, tin.ErrServer), errors.Is(err, tin.ErrNetwork):
		// The register did not answer; try again later.
	}
}
```

## Command line

Install the command into your Go environment with:

```bash
go install ./cmd/gobl.tin
```

`verify` takes a GOBL envelope or document that holds an `org.Party` or a `bill.Invoice`, and verifies it with the configured registers. VIES needs no configuration; the flags of the other registers are in their READMEs. It prints one line per check, `<path>: <status> (<source>)`, and one indented line per mismatch.

```bash
gobl.tin verify ./test/data/party.json
```

```
/tax_id: valid (vies)
```

A member state that masks trader details gives the check no record and no name comparison; that is what this example shows. When the register discloses the name, a difference prints as an indented mismatch line:

```
/tax_id: valid (vies)
  /name: document "Google Ireland", register "GOOGLE IRELAND LIMITED"
```

Exit codes:

| Code | Meaning |
| --- | --- |
| 0 | Every printed report is valid. |
| 1 | A report is not valid: an `invalid` check, or a party with no identifiers (`no identifiers to verify` on stderr). |
| 2 | Some check is `unverified`: the register could not answer, or rejected the input. |
| 3 | Usage, file or parse error, including a certificate that cannot be read or a missing HMRC client secret. |

With `--party both`, code 2 wins over code 1: an `unverified` check in either report exits 2 even when the other report is invalid.

For an invoice, `--party` selects the customer (the default), the supplier, or both. With `both`, each report is headed by its label. On a party document the flag is ignored with a warning on stderr.

```bash
gobl.tin verify --party supplier ./test/data/invoice-valid.json
gobl.tin verify --party both ./test/data/invoice-valid.json
```

`--json` prints the report as JSON. With `--party both` the output is an object keyed by `customer` and `supplier`.

```bash
gobl.tin verify --json ./test/data/party.json
```

## Testing

Tests run offline. Register responses are served by `httptest` servers and the command tests inject a fake verifier, so no test dials a live register. Fuzz tests run their seed corpus under `go test`; run one longer with `go test -fuzz=FuzzNormalizeName -fuzztime=30s .`

```bash
go test -race ./...
```
