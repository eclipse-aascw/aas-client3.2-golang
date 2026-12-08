// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package query builds the query parameters shared among the operations.
package query

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/stringification"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// Param is a query parameter with its value, not yet URL-encoded.
type Param struct {
	Name  string
	Value string
}

// Query is a list of query parameters in the order in which they are sent.
type Query []Param

// Add appends the parameter.
func (q *Query) Add(name string, value string) {
	*q = append(*q, Param{Name: name, Value: value})
}

// Encode encodes the query for a URL, in the order of the parameters, the
// same as urllib.parse.urlencode(query, quote_via=quote) in Python.
func (q Query) Encode() string {
	parts := make([]string, len(q))
	for i, param := range q {
		parts[i] = exchange.EncodeSegment(param.Name) + "=" + exchange.EncodeSegment(param.Value)
	}
	return strings.Join(parts, "&")
}

// EncodeInstance serializes the instance to JSON, and encodes it in
// base64url, as the specification requires for the references (such as
// semanticId) and the specific asset IDs (such as assetIds) in the query.
//
// The JSON is written as json.dumps of Python does by default, so that both
// clients send the same query.
func EncodeInstance(instance types.IClass) (string, error) {
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		return "", exchange.InvalidArgument("the instance can not be serialized to JSON: %v", err)
	}

	text, err := jsonbody.Marshal(jsonable, true)
	if err != nil {
		return "", exchange.InvalidArgument("the instance can not be serialized to JSON: %v", err)
	}

	return base64.RawURLEncoding.EncodeToString(text), nil
}

// FormatTime writes value in ISO 8601 for a query parameter, with the
// offset of its location, the same as datetime.isoformat in Python: the
// fraction of a second in microseconds if there is one, or in nanoseconds if
// microseconds do not suffice.
//
// For example, 2026-11-02T12:30:15.250000+00:00.
//
// An offset with seconds, such as the local mean time of the time zones
// before about 1900, has no form in RFC 3339, so such a time is written in
// UTC instead.
func FormatTime(value time.Time) string {
	if _, seconds := value.Zone(); seconds%60 != 0 {
		value = value.UTC()
	}

	fraction := ""
	if nanoseconds := value.Nanosecond(); nanoseconds != 0 {
		if nanoseconds%1000 == 0 {
			fraction = fmt.Sprintf(".%06d", nanoseconds/1000)
		} else {
			fraction = fmt.Sprintf(".%09d", nanoseconds)
		}
	}

	return value.Format("2006-01-02T15:04:05") + fraction + value.Format("-07:00")
}

// Page builds the query to page a listing.
func Page(limit *int, cursor *string) Query {
	var q Query
	if limit != nil {
		q.Add("limit", strconv.Itoa(*limit))
	}
	if cursor != nil {
		q.Add("cursor", *cursor)
	}
	return q
}

// Modifiers builds the query of the serialization modifiers level and
// extent, spelled as in the OpenAPI (such as core and withBlobValue).
func Modifiers(level *types.Level, extent *types.Extent) (Query, error) {
	var q Query
	if level != nil {
		text, ok := stringification.LevelToString(*level)
		if !ok {
			return nil, exchange.InvalidArgument("unexpected level: %d", *level)
		}
		q.Add("level", text)
	}
	if extent != nil {
		text, ok := stringification.ExtentToString(*extent)
		if !ok {
			return nil, exchange.InvalidArgument("unexpected extent: %d", *extent)
		}
		q.Add("extent", text)
	}
	return q, nil
}

// TimeRange builds the query to filter by the time of creation and update.
func TimeRange(createdFrom *time.Time, updatedFrom *time.Time) Query {
	var q Query
	if createdFrom != nil {
		q.Add("createdFrom", FormatTime(*createdFrom))
	}
	if updatedFrom != nil {
		q.Add("updatedFrom", FormatTime(*updatedFrom))
	}
	return q
}

// Date builds the query of the point in time of the requested version.
func Date(date *time.Time) Query {
	var q Query
	if date != nil {
		q.Add("date", FormatTime(*date))
	}
	return q
}
