# HMRC

The `hmrc` verifier checks UK VAT numbers in the VAT register of HMRC, the UK tax authority, through its "Check a UK VAT number" API, version 2. It needs the credentials of an application on the [HMRC Developer Hub](https://developer.service.hmrc.gov.uk) subscribed to that API:

```go
c := tin.New(
	hmrc.New(clientID, clientSecret),
	vies.New(),
)
```

- `hmrc.WithSandbox()`: sends requests to `test-api.service.hmrc.gov.uk`, which needs a sandbox application and holds only [HMRC's mock VAT numbers](https://github.com/hmrc/vat-registered-companies-api/tree/main/public/api/conf/2.0/test-data). Without it, requests go to `api.service.hmrc.gov.uk`.
- `hmrc.WithTimeout(d)` (default 15 seconds), `hmrc.WithBaseURL(url)` and `hmrc.WithHTTPClient(c)`.
- Missing credentials or an invalid base URL are `ErrServer` on the first call.

The verifier gets an OAuth token (`client_credentials`, scope `read:vat`), reuses it for its 4 hours, renews it one minute before it expires, and gets a new one once on a 401.

HMRC checks VAT numbers of 9 or 12 digits. The `GD` and `HA` codes of government departments and health authorities are `unsupported`. Northern Ireland (`XI`) VAT numbers are in VIES.

The verifier uses the simple check, which takes only the VAT number, not the requester's own UK VAT number.

## Results

| HMRC answer | Status | Record |
|---|---|---|
| 200 | `valid` | registered name and address (see [Address](#address)) |
| 404 with the code `NOT_FOUND` | `invalid` | none |
| a `GD` or `HA` code | `unsupported`, without a request | none |

- The tax ID is the VAT number that HMRC echoes.
- `CheckedAt` is HMRC's `processingDate`.

## Address

HMRC gives up to five free-text address lines, a postcode and a country code. The lines are upper case, and HMRC cuts them at 27 or 30 characters. The verifier maps them in this order:

1. A line for the attention of a person or a team (`FAO`, `ATTN`, `C/O`) is dropped. It is not part of the trader's address.
2. When the first line is `HM REVENUE AND CUSTOMS`, there is no address. HMRC gives its own office for a trader with a non-UK address ([GOV.UK](https://www.gov.uk/government/publications/check-a-uk-vat-number-service-availability-and-issues/check-a-uk-vat-number-service-availability-and-issues)).
3. A last line with the country (`UNITED KINGDOM`, `ENGLAND`) or the postcode is dropped, because they have their own fields.
4. A county after the post town is the `region`. County names that are also towns, such as Durham, are not in the county list.
5. A line with only a house number, such as `20`, joins the next line, unless that line is the post town.
6. The first line is the `street`. When there are more lines, the last one is the `locality` (the post town), and the lines between are the `street_extra`, joined with commas.
7. The postcode is the `code`, and the country code is the `country`.

Empty lines are skipped. An address with no street and no postcode is no address.

Measured on 318 valid production answers on 2026-12-28: the `locality` is the post town in 313 of 315 addresses. The `street` is a building or a unit in 151 of them, because a UK address starts with the building name, and a department, such as `FINANCE DEPARTMENT`, in 28. Both stay as HMRC gives them. A list of department words was rejected: it also matches building names such as `FINANCE HOUSE`.

## Errors

- A 400 is `ErrInput`.
- A 404 with a code other than `NOT_FOUND` is `ErrServer`.
- A 401 or 403 from the API is `ErrServer`: it is a configuration problem. The verifier first gets a new token once on a 401.
- A failure status from the token endpoint, such as a 400 or 401 for wrong credentials, is `ErrServer`.
- A 429, from the API or the token endpoint, is a `RateLimitedError` with the delay of `Retry-After`, or one minute without it. HMRC allows 3 requests per second per application ([reference guide](https://www.tax.service.gov.uk/api-documentation/docs/reference-guide)).
- Any other status is `ErrServer`.
- No answer, or an answer that cannot be decoded, is `ErrNetwork`.

## Command line

`--hmrc-client-id` takes the client ID, and `--hmrc-sandbox` marks a sandbox application. The secret comes from `HMRC_CLIENT_SECRET` or a `.env` file.

```bash
HMRC_CLIENT_SECRET=... gobl.tin verify --hmrc-sandbox --hmrc-client-id ... ./party.json
```

## Links

- [HMRC Check a UK VAT number API](https://developer.service.hmrc.gov.uk/api-documentation/docs/api/service/vat-registered-companies-api/2.0/oas/page), version 2.0
