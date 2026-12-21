package mercury_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/internal/apiquery"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/MercuryTechnologies/mercury-go/packages/param"
	"github.com/MercuryTechnologies/mercury-go/packages/respjson"
	"pgregory.net/rapid"
)

func genQueryValues(t *rapid.T, label string) []string {
	return rapid.SliceOfN(
		rapid.OneOf(
			rapid.String(),
			rapid.SampledFrom([]string{
				"", "a,b", "k=v&x=y", "100%25+ok", "with space", "café", "🚀", "pending",
			}),
		),
		0, 5,
	).Draw(t, label)
}

func assertRepeatedQueryRoundTrip(t *rapid.T, q apiquery.Queryer, want map[string][]string) {
	vals, err := q.URLQuery()
	if err != nil {
		t.Fatalf("URLQuery() error: %v", err)
	}
	parsed, err := url.ParseQuery(vals.Encode())
	if err != nil {
		t.Fatalf("url.ParseQuery(%q) error: %v", vals.Encode(), err)
	}
	for k, expected := range want {
		got, present := parsed[k]
		if len(expected) == 0 {
			if present {
				t.Fatalf("query[%q] = %#v, want absent", k, got)
			}
			continue
		}
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("query[%q] = %#v, want %#v (encoded: %s)", k, got, expected, vals.Encode())
		}
	}
}

func TestRepeatedArrayQueryRoundTripProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		accIDs := genQueryValues(t, "txAccountID")
		accStatuses := genQueryValues(t, "txAccountingStatus")
		cardIDs := genQueryValues(t, "txCardID")
		txStatuses := genQueryValues(t, "txStatus")

		assertRepeatedQueryRoundTrip(t, mercury.TransactionListParams{
			AccountID:        accIDs,
			AccountingStatus: accStatuses,
			CardID:           cardIDs,
			Status:           txStatuses,
		}, map[string][]string{
			"accountId":        accIDs,
			"accountingStatus": accStatuses,
			"cardId":           cardIDs,
			"status":           txStatuses,
		})

		cardAccIDs := genQueryValues(t, "cardAccountID")
		cardKinds := genQueryValues(t, "cardKind")
		cardStatuses := genQueryValues(t, "cardStatus")
		cardTypes := genQueryValues(t, "cardType")

		assertRepeatedQueryRoundTrip(t, mercury.CardListParams{
			AccountID: cardAccIDs,
			Kind:      cardKinds,
			Status:    cardStatuses,
			Type:      cardTypes,
		}, map[string][]string{
			"accountId": cardAccIDs,
			"kind":      cardKinds,
			"status":    cardStatuses,
			"type":      cardTypes,
		})

		whStatuses := genQueryValues(t, "webhookStatus")
		assertRepeatedQueryRoundTrip(t, mercury.WebhookListParams{
			Status: whStatuses,
		}, map[string][]string{
			"status": whStatuses,
		})
	})
}

func TestAPIQueryMarshalRoundTripProp(t *testing.T) {
	t.Parallel()

	type nestedFilter struct {
		Tag param.Opt[string] `query:"tag,omitzero"`
	}
	type sampleQuery struct {
		Items  []string          `query:"items,omitzero"`
		Search param.Opt[string] `query:"search,omitzero"`
		Limit  param.Opt[int64]  `query:"limit,omitzero"`
		Flag   param.Opt[bool]   `query:"flag,omitzero"`
		Filter nestedFilter      `query:"filter,omitzero"`
	}

	settings := apiquery.QuerySettings{
		ArrayFormat:  apiquery.ArrayQueryFormatRepeat,
		NestedFormat: apiquery.NestedQueryFormatBrackets,
	}

	rapid.Check(t, func(t *rapid.T) {
		items := genQueryValues(t, "items")
		hasSearch := rapid.Bool().Draw(t, "hasSearch")
		searchVal := rapid.String().Draw(t, "searchVal")
		hasLimit := rapid.Bool().Draw(t, "hasLimit")
		limitVal := rapid.Int64Range(-1000, 10000).Draw(t, "limitVal")
		hasFlag := rapid.Bool().Draw(t, "hasFlag")
		flagVal := rapid.Bool().Draw(t, "flagVal")
		hasTag := rapid.Bool().Draw(t, "hasTag")
		tagVal := rapid.String().Draw(t, "tagVal")

		q := sampleQuery{Items: items}
		if hasSearch {
			q.Search = param.NewOpt(searchVal)
		}
		if hasLimit {
			q.Limit = param.NewOpt(limitVal)
		}
		if hasFlag {
			q.Flag = param.NewOpt(flagVal)
		}
		if hasTag {
			q.Filter.Tag = param.NewOpt(tagVal)
		}

		vals, err := apiquery.MarshalWithSettings(q, settings)
		if err != nil {
			t.Fatalf("MarshalWithSettings error: %v", err)
		}
		parsed, err := url.ParseQuery(vals.Encode())
		if err != nil {
			t.Fatalf("ParseQuery(%q) error: %v", vals.Encode(), err)
		}

		if len(items) == 0 {
			if _, ok := parsed["items"]; ok {
				t.Fatalf("empty items slice should be omitted, got %#v", parsed["items"])
			}
		} else if !reflect.DeepEqual(parsed["items"], items) {
			t.Fatalf("items = %#v, want %#v", parsed["items"], items)
		}

		if hasSearch {
			if !reflect.DeepEqual(parsed["search"], []string{searchVal}) {
				t.Fatalf("search = %#v, want [%q]", parsed["search"], searchVal)
			}
		} else if _, ok := parsed["search"]; ok {
			t.Fatalf("omitted search appeared as %#v", parsed["search"])
		}

		if hasLimit {
			want := strconv.FormatInt(limitVal, 10)
			if !reflect.DeepEqual(parsed["limit"], []string{want}) {
				t.Fatalf("limit = %#v, want [%q]", parsed["limit"], want)
			}
		} else if _, ok := parsed["limit"]; ok {
			t.Fatalf("omitted limit appeared as %#v", parsed["limit"])
		}

		if hasFlag {
			want := strconv.FormatBool(flagVal)
			if !reflect.DeepEqual(parsed["flag"], []string{want}) {
				t.Fatalf("flag = %#v, want [%q]", parsed["flag"], want)
			}
		} else if _, ok := parsed["flag"]; ok {
			t.Fatalf("omitted flag appeared as %#v", parsed["flag"])
		}

		if hasTag {
			if !reflect.DeepEqual(parsed["filter[tag]"], []string{tagVal}) {
				t.Fatalf("filter[tag] = %#v, want [%q]", parsed["filter[tag]"], tagVal)
			}
		} else if _, ok := parsed["filter[tag]"]; ok {
			t.Fatalf("omitted filter[tag] appeared as %#v", parsed["filter[tag]"])
		}
	})
}

func TestParamTristateJSONProp(t *testing.T) {
	t.Parallel()

	const (
		stateOmit = iota
		stateNull
		stateValue
	)

	drawOptString := func(t *rapid.T, name string) (int, string, param.Opt[string]) {
		state := rapid.IntRange(stateOmit, stateValue).Draw(t, name+"State")
		switch state {
		case stateNull:
			return state, "", param.Null[string]()
		case stateValue:
			v := rapid.String().Draw(t, name+"Val")
			return state, v, param.NewOpt(v)
		default:
			return stateOmit, "", param.Opt[string]{}
		}
	}

	assertTristateField := func(t *rapid.T, fields map[string]json.RawMessage, key string, state int, wantVal string) {
		raw, present := fields[key]
		switch state {
		case stateOmit:
			if present {
				t.Fatalf("field %q should be omitted, got %s", key, raw)
			}
		case stateNull:
			if !present || string(raw) != "null" {
				t.Fatalf("field %q = (%v, %s), want (true, null)", key, present, raw)
			}
		case stateValue:
			if !present {
				t.Fatalf("field %q missing, want %q", key, wantVal)
			}
			var got *string
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("unmarshal %q (%s): %v", key, raw, err)
			}
			if got == nil {
				t.Fatalf("field %q decoded as null, want string %q", key, wantVal)
			}
			if *got != wantVal {
				t.Fatalf("field %q = %q, want %q", key, *got, wantVal)
			}
		}
	}

	rapid.Check(t, func(t *rapid.T) {
		catState, catVal, catOpt := drawOptString(t, "categoryId")
		noteState, noteVal, noteOpt := drawOptString(t, "note")

		txRaw, err := json.Marshal(mercury.TransactionUpdateParams{
			CategoryID: catOpt,
			Note:       noteOpt,
		})
		if err != nil {
			t.Fatalf("marshal TransactionUpdateParams: %v", err)
		}
		var txFields map[string]json.RawMessage
		if err := json.Unmarshal(txRaw, &txFields); err != nil {
			t.Fatalf("unmarshal TransactionUpdateParams JSON %s: %v", txRaw, err)
		}
		if txFields == nil {
			t.Fatalf("TransactionUpdateParams marshaled as null (%s), want JSON object", txRaw)
		}
		assertTristateField(t, txFields, "categoryId", catState, catVal)
		assertTristateField(t, txFields, "note", noteState, noteVal)

		urlState, urlVal, urlOpt := drawOptString(t, "url")
		evState := rapid.IntRange(stateOmit, stateValue).Draw(t, "eventTypesState")
		var evSlice []mercury.WebhookEventType
		if evState == stateNull {
			evSlice = param.NullSlice[[]mercury.WebhookEventType]()
		} else if evState == stateValue {
			evSlice = rapid.SliceOfN(
				rapid.SampledFrom([]mercury.WebhookEventType{
					mercury.WebhookEventTypeTransactionCreated,
					mercury.WebhookEventTypeTransactionUpdated,
					mercury.WebhookEventTypeCheckingAccountBalanceUpdated,
				}),
				0, 3,
			).Draw(t, "eventTypes")
			if evSlice == nil {
				evSlice = []mercury.WebhookEventType{}
			}
		}

		whRaw, err := json.Marshal(mercury.WebhookUpdateParams{
			URL:        urlOpt,
			EventTypes: evSlice,
		})
		if err != nil {
			t.Fatalf("marshal WebhookUpdateParams: %v", err)
		}
		var whFields map[string]json.RawMessage
		if err := json.Unmarshal(whRaw, &whFields); err != nil {
			t.Fatalf("unmarshal WebhookUpdateParams JSON %s: %v", whRaw, err)
		}
		if whFields == nil {
			t.Fatalf("WebhookUpdateParams marshaled as null (%s), want JSON object", whRaw)
		}
		assertTristateField(t, whFields, "url", urlState, urlVal)

		evRaw, evPresent := whFields["eventTypes"]
		switch evState {
		case stateOmit:
			if evPresent {
				t.Fatalf("eventTypes should be omitted, got %s", evRaw)
			}
		case stateNull:
			if !evPresent || string(evRaw) != "null" {
				t.Fatalf("eventTypes = (%v, %s), want (true, null)", evPresent, evRaw)
			}
		case stateValue:
			if !evPresent {
				t.Fatalf("eventTypes missing")
			}
			if string(evRaw) == "null" {
				t.Fatalf("eventTypes serialized as null, want JSON array %#v", evSlice)
			}
			if len(evSlice) == 0 && string(evRaw) != "[]" {
				t.Fatalf("non-nil empty eventTypes serialized as %s, want []", evRaw)
			}
			var gotEvents []mercury.WebhookEventType
			if err := json.Unmarshal(evRaw, &gotEvents); err != nil {
				t.Fatalf("unmarshal eventTypes (%s): %v", evRaw, err)
			}
			if gotEvents == nil || !slices.Equal(gotEvents, evSlice) {
				t.Fatalf("eventTypes = %#v, want %#v", gotEvents, evSlice)
			}
		}
	})
}

func TestResponseUnmarshalMetadataProp(t *testing.T) {
	t.Parallel()

	const (
		stateOmit = iota
		stateNull
		stateValue
	)

	rapid.Check(t, func(t *rapid.T) {
		id := rapid.StringMatching(`[a-z0-9-]{4,16}`).Draw(t, "id")
		name := rapid.String().Draw(t, "name")
		nickState := rapid.IntRange(stateOmit, stateValue).Draw(t, "nickState")
		nickVal := rapid.String().Draw(t, "nickVal")
		extraKey := "x_extra_" + rapid.StringMatching(`[a-z0-9]{1,8}`).Draw(t, "extraKey")
		extraVal := rapid.String().Draw(t, "extraVal")

		accPayload := map[string]any{
			"id":                      id,
			"accountNumber":           "123456789",
			"availableBalance":        100.5,
			"canSendRealTimePayments": true,
			"createdAt":               "2026-01-01T00:00:00Z",
			"currentBalance":          100.5,
			"dashboardLink":           "https://app.mercury.com/accounts/" + id,
			"kind":                    "checking",
			"legalBusinessName":       "Acme Inc",
			"name":                    name,
			"routingNumber":           "021000021",
			"status":                  "active",
			"type":                    "mercury",
			extraKey:                  extraVal,
		}
		switch nickState {
		case stateNull:
			accPayload["nickname"] = nil
		case stateValue:
			accPayload["nickname"] = nickVal
		}

		accBytes, err := json.Marshal(accPayload)
		if err != nil {
			t.Fatalf("marshal account payload: %v", err)
		}
		var acc mercury.Account
		if err := json.Unmarshal(accBytes, &acc); err != nil {
			t.Fatalf("unmarshal Account: %v", err)
		}
		if acc.ID != id || acc.Name != name || !acc.JSON.ID.Valid() || !acc.JSON.Name.Valid() {
			t.Fatalf("Account required fields mismatch: %+v", acc)
		}
		switch nickState {
		case stateOmit:
			if acc.JSON.Nickname.Valid() || acc.JSON.Nickname.Raw() != respjson.Omitted {
				t.Fatalf("omitted nickname metadata = (valid=%v, raw=%q)", acc.JSON.Nickname.Valid(), acc.JSON.Nickname.Raw())
			}
		case stateNull:
			if acc.JSON.Nickname.Valid() || acc.JSON.Nickname.Raw() != respjson.Null {
				t.Fatalf("null nickname metadata = (valid=%v, raw=%q)", acc.JSON.Nickname.Valid(), acc.JSON.Nickname.Raw())
			}
		case stateValue:
			if !acc.JSON.Nickname.Valid() || acc.Nickname != nickVal {
				t.Fatalf("set nickname = (valid=%v, val=%q), want (true, %q)", acc.JSON.Nickname.Valid(), acc.Nickname, nickVal)
			}
		}

		extraField, ok := acc.JSON.ExtraFields[extraKey]
		if !ok {
			t.Fatalf("Account.JSON.ExtraFields[%q] missing: %+v", extraKey, acc.JSON.ExtraFields)
		}
		var gotExtra string
		if err := json.Unmarshal([]byte(extraField.Raw()), &gotExtra); err != nil || gotExtra != extraVal {
			t.Fatalf("Account ExtraFields[%q] = %q (err=%v), want %q", extraKey, gotExtra, err, extraVal)
		}

		noteState := rapid.IntRange(stateOmit, stateValue).Draw(t, "noteState")
		noteVal := rapid.String().Draw(t, "noteVal")
		txPayload := map[string]any{
			"id":               id,
			"accountId":        "acc-1",
			"amount":           42.25,
			"counterpartyId":   "cp-1",
			"counterpartyName": "Vendor",
			"createdAt":        "2026-01-01T00:00:00Z",
			"dashboardLink":    "https://app.mercury.com/tx/" + id,
			"kind":             "debitCardTransaction",
			"status":           "sent",
			extraKey:           extraVal,
		}
		switch noteState {
		case stateNull:
			txPayload["note"] = nil
		case stateValue:
			txPayload["note"] = noteVal
		}

		txBytes, err := json.Marshal(txPayload)
		if err != nil {
			t.Fatalf("marshal transaction payload: %v", err)
		}
		var tx mercury.Transaction
		if err := json.Unmarshal(txBytes, &tx); err != nil {
			t.Fatalf("unmarshal Transaction: %v", err)
		}
		if tx.ID != id || !tx.JSON.ID.Valid() {
			t.Fatalf("Transaction ID mismatch: %+v", tx)
		}
		switch noteState {
		case stateOmit:
			if tx.JSON.Note.Valid() || tx.JSON.Note.Raw() != respjson.Omitted {
				t.Fatalf("omitted note metadata = (valid=%v, raw=%q)", tx.JSON.Note.Valid(), tx.JSON.Note.Raw())
			}
		case stateNull:
			if tx.JSON.Note.Valid() || tx.JSON.Note.Raw() != respjson.Null {
				t.Fatalf("null note metadata = (valid=%v, raw=%q)", tx.JSON.Note.Valid(), tx.JSON.Note.Raw())
			}
		case stateValue:
			if !tx.JSON.Note.Valid() || tx.Note != noteVal {
				t.Fatalf("set note = (valid=%v, val=%q), want (true, %q)", tx.JSON.Note.Valid(), tx.Note, noteVal)
			}
		}
		txExtra, ok := tx.JSON.ExtraFields[extraKey]
		if !ok {
			t.Fatalf("Transaction.JSON.ExtraFields[%q] missing", extraKey)
		}
		var gotTxExtra string
		if err := json.Unmarshal([]byte(txExtra.Raw()), &gotTxExtra); err != nil || gotTxExtra != extraVal {
			t.Fatalf("Transaction ExtraFields[%q] = %q (err=%v), want %q", extraKey, gotTxExtra, err, extraVal)
		}
	})
}

func TestAutoPagerInvariantsProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		total := rapid.IntRange(0, 25).Draw(t, "total")
		pageSize := rapid.IntRange(1, 7).Draw(t, "pageSize")
		numNonEmptyPages := (total + pageSize - 1) / pageSize
		failPage := rapid.IntRange(-1, numNonEmptyPages).Draw(t, "failPage")

		allIDs := make([]string, total)
		for i := range total {
			allIDs[i] = fmt.Sprintf("acc-%03d", i)
		}

		var reqCount atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			pageIdx := int(reqCount.Add(1)) - 1
			if failPage >= 0 && pageIdx == failPage {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"boom"}`))
				return
			}

			start := 0
			if cursor := r.URL.Query().Get("start_after"); cursor != "" {
				idx := slices.Index(allIDs, cursor)
				if idx < 0 {
					start = len(allIDs)
				} else {
					start = idx + 1
				}
			}
			end := start + pageSize
			if end > len(allIDs) {
				end = len(allIDs)
			}

			accounts := make([]map[string]any, 0, end-start)
			for _, id := range allIDs[start:end] {
				accounts = append(accounts, map[string]any{
					"id":   id,
					"name": "Account " + id,
				})
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"accounts": accounts})
		}))
		defer srv.Close()

		client := mercury.NewClient(
			option.WithBaseURL(srv.URL),
			option.WithAPIKey("test-key"),
			option.WithMaxRetries(0),
		)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		pager := client.Accounts.ListAutoPaging(ctx, mercury.AccountListParams{
			Limit: param.NewOpt(int64(pageSize)),
		})
		var gotIDs []string
		for pager.Next() {
			gotIDs = append(gotIDs, pager.Current().ID)
			if len(gotIDs) > total {
				t.Fatalf("pager exceeded expected item count %d (got %d items, requests=%d)", total, len(gotIDs), reqCount.Load())
			}
		}

		if failPage < 0 {
			if err := pager.Err(); err != nil {
				t.Fatalf("unexpected pager error (total=%d, pageSize=%d): %v", total, pageSize, err)
			}
			if !slices.Equal(gotIDs, allIDs) {
				t.Fatalf("got IDs %v, want %v", gotIDs, allIDs)
			}
			if pager.Index() != total {
				t.Fatalf("pager.Index() = %d, want %d", pager.Index(), total)
			}
			if gotReqs, wantReqs := int(reqCount.Load()), numNonEmptyPages+1; gotReqs != wantReqs {
				t.Fatalf("successful list made %d requests, want %d (total=%d, pageSize=%d)", gotReqs, wantReqs, total, pageSize)
			}
		} else {
			var apiErr *mercury.Error
			if !errors.As(pager.Err(), &apiErr) {
				t.Fatalf("expected *mercury.Error for failPage=%d (total=%d, pageSize=%d), got %T (%v)", failPage, total, pageSize, pager.Err(), pager.Err())
			}
			if apiErr.StatusCode != http.StatusInternalServerError {
				t.Fatalf("apiErr.StatusCode = %d, want %d", apiErr.StatusCode, http.StatusInternalServerError)
			}
			if gotReqs, wantReqs := int(reqCount.Load()), failPage+1; gotReqs != wantReqs {
				t.Fatalf("failing list made %d requests, want %d", gotReqs, wantReqs)
			}
			wantCount := failPage * pageSize
			if wantCount > total {
				wantCount = total
			}
			if !slices.Equal(gotIDs, allIDs[:wantCount]) {
				t.Fatalf("before failure at page %d: got %v, want %v", failPage, gotIDs, allIDs[:wantCount])
			}
		}
	})
}
