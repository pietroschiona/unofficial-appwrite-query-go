// SPDX-License-Identifier: BSD-3-Clause
// SPDX-FileCopyrightText: 2026 Pietro Schiona

// Package query is an independent Go port of Appwrite's query builder.
// The public seam is a JSONL request/response protocol; see cmd/query.
package query

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Request is one line of the JSONL protocol.
type Request struct {
	Method string            `json:"m"`
	Args   []json.RawMessage `json:"args"`
}

type payload struct {
	Method    string          `json:"method"`
	Attribute *string         `json:"attribute,omitempty"`
	Values    json.RawMessage `json:"values,omitempty"`
}

// appendJSONString appends s as a JSON string without HTML escaping, matching
// PHP's JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE output.
func appendJSONString(dst []byte, s string) []byte {
	const hex = "0123456789abcdef"
	dst = append(dst, '"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"', '\\':
			dst = append(dst, '\\', c)
		case '\n':
			dst = append(dst, '\\', 'n')
		case '\r':
			dst = append(dst, '\\', 'r')
		case '\t':
			dst = append(dst, '\\', 't')
		default:
			if c < 0x20 {
				dst = append(dst, '\\', 'u', '0', '0', hex[c>>4], hex[c&0xf])
			} else {
				dst = append(dst, c)
			}
		}
	}
	return append(dst, '"')
}

func quoteString(s string) []byte {
	return appendJSONString(make([]byte, 0, len(s)+2), s)
}

func encodePayload(p payload) ([]byte, error) {
	if p.Attribute != nil && *p.Attribute == "" {
		p.Attribute = nil
	}
	if len(p.Values) == 0 || string(p.Values) == "null" || string(p.Values) == "[]" {
		p.Values = nil
	}
	buf := make([]byte, 0, 64+len(p.Values))
	buf = append(buf, `{"method":`...)
	buf = appendJSONString(buf, p.Method)
	if p.Attribute != nil {
		buf = append(buf, `,"attribute":`...)
		buf = appendJSONString(buf, *p.Attribute)
	}
	if p.Values != nil {
		buf = append(buf, `,"values":`...)
		buf = append(buf, p.Values...)
	}
	return append(buf, '}'), nil
}

func arg(args []json.RawMessage, i int) json.RawMessage {
	if i >= len(args) {
		return nil
	}
	return args[i]
}

func rawString(v string) json.RawMessage {
	return quoteString(v)
}

func asString(raw json.RawMessage) (string, error) {
	if raw == nil {
		return "", errors.New("missing string argument")
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", fmt.Errorf("expected string: %w", err)
	}
	return s, nil
}

func asInt(raw json.RawMessage, def int) (int, error) {
	if raw == nil {
		return def, nil
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, fmt.Errorf("expected integer: %w", err)
	}
	return n, nil
}

func asBool(raw json.RawMessage, def bool) (bool, error) {
	if raw == nil {
		return def, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false, fmt.Errorf("expected boolean: %w", err)
	}
	return b, nil
}

func isArray(raw json.RawMessage) bool {
	s := strings.TrimSpace(string(raw))
	return strings.HasPrefix(s, "[")
}

// norm re-encodes a raw JSON value with the same choices as PHP's
// json_encode(..., JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE):
// integral floats become integers, no HTML escaping, UTF-8 stays raw.
// Object key order is preserved. Plain scalar strings and integers are copied
// verbatim, which keeps the hot path allocation-free.
func norm(raw json.RawMessage) (json.RawMessage, error) {
	if raw == nil {
		return nil, errors.New("missing argument")
	}
	s := bytes.TrimSpace(raw)
	var buf bytes.Buffer
	buf.Grow(len(s))
	end, err := canonValue(&buf, s, 0)
	if err != nil {
		return nil, err
	}
	if skipSpace(s, end) != len(s) {
		return nil, errors.New("trailing bytes after JSON value")
	}
	return buf.Bytes(), nil
}

func skipSpace(s []byte, i int) int {
	for i < len(s) {
		switch s[i] {
		case ' ', '\t', '\n', '\r':
			i++
		default:
			return i
		}
	}
	return i
}

func canonValue(buf *bytes.Buffer, s []byte, i int) (int, error) {
	i = skipSpace(s, i)
	if i >= len(s) {
		return i, errors.New("missing JSON value")
	}
	switch c := s[i]; {
	case c == '"':
		return canonString(buf, s, i)
	case c == '{':
		return canonObject(buf, s, i)
	case c == '[':
		return canonArray(buf, s, i)
	case c == 't' && bytes.HasPrefix(s[i:], []byte("true")):
		buf.WriteString("true")
		return i + 4, nil
	case c == 'f' && bytes.HasPrefix(s[i:], []byte("false")):
		buf.WriteString("false")
		return i + 5, nil
	case c == 'n' && bytes.HasPrefix(s[i:], []byte("null")):
		buf.WriteString("null")
		return i + 4, nil
	case c == '-' || (c >= '0' && c <= '9'):
		return canonNumber(buf, s, i)
	}
	return i, errors.New("unsupported JSON value")
}

func canonString(buf *bytes.Buffer, s []byte, i int) (int, error) {
	start := i
	i++
	escaped := false
	for i < len(s) {
		switch s[i] {
		case '\\':
			escaped = true
			i += 2
			continue
		case '"':
			i++
			if !escaped {
				buf.Write(s[start:i])
				return i, nil
			}
			var str string
			if err := json.Unmarshal(s[start:i], &str); err != nil {
				return i, err
			}
			buf.Write(quoteString(str))
			return i, nil
		}
		i++
	}
	return i, errors.New("unterminated JSON string")
}

func canonArray(buf *bytes.Buffer, s []byte, i int) (int, error) {
	buf.WriteByte('[')
	i = skipSpace(s, i+1)
	if i < len(s) && s[i] == ']' {
		buf.WriteByte(']')
		return i + 1, nil
	}
	for first := true; ; first = false {
		if !first {
			buf.WriteByte(',')
		}
		next, err := canonValue(buf, s, i)
		if err != nil {
			return next, err
		}
		i = skipSpace(s, next)
		if i >= len(s) {
			return i, errors.New("unterminated JSON array")
		}
		switch s[i] {
		case ',':
			i++
		case ']':
			buf.WriteByte(']')
			return i + 1, nil
		default:
			return i, errors.New("unsupported JSON array separator")
		}
	}
}

func canonObject(buf *bytes.Buffer, s []byte, i int) (int, error) {
	buf.WriteByte('{')
	i = skipSpace(s, i+1)
	if i < len(s) && s[i] == '}' {
		buf.WriteByte('}')
		return i + 1, nil
	}
	for first := true; ; first = false {
		if !first {
			buf.WriteByte(',')
		}
		i = skipSpace(s, i)
		if i >= len(s) || s[i] != '"' {
			return i, errors.New("JSON object key must be a string")
		}
		next, err := canonString(buf, s, i)
		if err != nil {
			return next, err
		}
		i = skipSpace(s, next)
		if i >= len(s) || s[i] != ':' {
			return i, errors.New("missing JSON object colon")
		}
		buf.WriteByte(':')
		next, err = canonValue(buf, s, i+1)
		if err != nil {
			return next, err
		}
		i = skipSpace(s, next)
		if i >= len(s) {
			return i, errors.New("unterminated JSON object")
		}
		switch s[i] {
		case ',':
			i++
		case '}':
			buf.WriteByte('}')
			return i + 1, nil
		default:
			return i, errors.New("unsupported JSON object separator")
		}
	}
}

func canonNumber(buf *bytes.Buffer, s []byte, i int) (int, error) {
	start := i
	if s[i] == '-' {
		i++
	}
	for i < len(s) {
		c := s[i]
		if (c >= '0' && c <= '9') || c == '.' || c == 'e' || c == 'E' || c == '+' || c == '-' {
			i++
			continue
		}
		break
	}
	tok := s[start:i]
	if !bytes.ContainsAny(tok, ".eE") {
		buf.Write(tok)
		return i, nil
	}
	f, err := strconv.ParseFloat(string(tok), 64)
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		buf.Write(tok)
		return i, nil
	}
	if f == 0 && math.Signbit(f) {
		buf.WriteString("-0")
		return i, nil
	}
	if f == math.Trunc(f) && math.Abs(f) < 1e21 {
		if f >= math.MinInt64 && f <= math.MaxInt64 {
			buf.WriteString(strconv.FormatInt(int64(f), 10))
			return i, nil
		}
	}
	buf.WriteString(phpFloat(f))
	return i, nil
}

// phpFloat formats a float the way PHP's json_encode does with the default
// serialize_precision=-1: shortest round-trip digits, plain notation for
// 1e-4 <= |x| < 1e17, exponent notation outside it, and -0 kept as "-0".
// Go's own 'g' switches format at different magnitudes, so this is spelled out.
func phpFloat(f float64) string {
	if f == 0 {
		if math.Signbit(f) {
			return "-0"
		}
		return "0"
	}
	abs := math.Abs(f)
	if abs >= 1e17 || abs < 1e-4 {
		mant, exp, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		digits := strings.TrimLeft(exp[1:], "0")
		if digits == "" {
			digits = "0"
		}
		return mant + "e" + exp[:1] + digits
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func scalarValues(raw json.RawMessage) (json.RawMessage, error) {
	if raw == nil {
		return nil, errors.New("missing value argument")
	}
	if strings.TrimSpace(string(raw)) == "null" {
		return nil, nil
	}
	if isArray(raw) {
		return norm(raw)
	}
	n, err := norm(raw)
	if err != nil {
		return nil, err
	}
	return arrayOf(n)
}

func arrayOf(parts ...json.RawMessage) (json.RawMessage, error) {
	buf := make([]byte, 0, 2+len(parts)*8)
	buf = append(buf, '[')
	for i, part := range parts {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, part...)
	}
	return append(buf, ']'), nil
}

func arrayValue(raw json.RawMessage) (json.RawMessage, error) {
	if raw == nil {
		return nil, errors.New("missing list argument")
	}
	if !isArray(raw) {
		return nil, errors.New("expected array argument")
	}
	return norm(raw)
}

func queries(raw json.RawMessage) (json.RawMessage, error) {
	if raw == nil {
		return nil, errors.New("missing query list")
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("expected list of query strings: %w", err)
	}
	items := make([]json.RawMessage, 0, len(list))
	for _, q := range list {
		n, err := norm(json.RawMessage(q))
		if err != nil {
			return nil, fmt.Errorf("bad nested query: %w", err)
		}
		items = append(items, n)
	}
	return arrayOf(items...)
}

func attrOnly(req Request, method string) ([]byte, error) {
	a, err := asString(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Attribute: &a})
}

func attrValues(req Request, method string, values json.RawMessage) ([]byte, error) {
	a, err := asString(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	var v json.RawMessage
	if values != nil {
		v, err = norm(values)
		if err != nil {
			return nil, err
		}
	}
	return encodePayload(payload{Method: method, Attribute: &a, Values: v})
}

func simple(req Request, method string) ([]byte, error) {
	v, err := scalarValues(arg(req.Args, 1))
	if err != nil {
		return nil, err
	}
	return attrValues(req, method, v)
}

func listValue(req Request, method string) ([]byte, error) {
	v, err := arrayValue(arg(req.Args, 1))
	if err != nil {
		return nil, err
	}
	return attrValues(req, method, v)
}

func topArray(req Request, method string) ([]byte, error) {
	v, err := arrayValue(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Values: v})
}

func pair(req Request, method string) ([]byte, error) {
	a, err := asString(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	x, err := norm(arg(req.Args, 1))
	if err != nil {
		return nil, err
	}
	y, err := norm(arg(req.Args, 2))
	if err != nil {
		return nil, err
	}
	v, err := arrayOf(x, y)
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Attribute: &a, Values: v})
}

func distance(req Request, method string) ([]byte, error) {
	a, err := asString(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	pt, err := norm(arg(req.Args, 1))
	if err != nil {
		return nil, err
	}
	d, err := norm(arg(req.Args, 2))
	if err != nil {
		return nil, err
	}
	meters, err := asBool(arg(req.Args, 3), true)
	if err != nil {
		return nil, err
	}
	mb := json.RawMessage("false")
	if meters {
		mb = json.RawMessage("true")
	}
	inner, err := arrayOf(pt, d, mb)
	if err != nil {
		return nil, err
	}
	v, err := arrayOf(inner)
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Attribute: &a, Values: v})
}

func wrapped(req Request, method string) ([]byte, error) {
	a, err := asString(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	x, err := norm(arg(req.Args, 1))
	if err != nil {
		return nil, err
	}
	v, err := arrayOf(x)
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Attribute: &a, Values: v})
}

func aggregate(req Request, method string) ([]byte, error) {
	a := "*"
	if raw := arg(req.Args, 0); raw != nil {
		s, err := asString(raw)
		if err != nil {
			return nil, err
		}
		a = s
	} else if method == "sum" {
		// PHP Query::sum requires the attribute; count does not. Inventing "*"
		// here would answer a question the caller never asked.
		return nil, errors.New("missing attribute argument")
	}
	alias := ""
	if raw := arg(req.Args, 1); raw != nil {
		s, err := asString(raw)
		if err != nil {
			return nil, err
		}
		alias = s
	}
	var v json.RawMessage
	if alias != "" {
		vv, err := scalarValues(rawString(alias))
		if err != nil {
			return nil, err
		}
		v = vv
	}
	return encodePayload(payload{Method: method, Attribute: &a, Values: v})
}

func nested(req Request, method string) ([]byte, error) {
	a, err := asString(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	v, err := queries(arg(req.Args, 1))
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Attribute: &a, Values: v})
}

func topQueries(req Request, method string) ([]byte, error) {
	v, err := queries(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Values: v})
}

func join(req Request, method string) ([]byte, error) {
	table, err := asString(arg(req.Args, 0))
	if err != nil {
		return nil, err
	}
	leftRaw := arg(req.Args, 1)
	rightRaw := arg(req.Args, 2)
	if leftRaw != nil && isArray(leftRaw) {
		return nestedJoin(method, table, "", leftRaw)
	}
	if rightRaw != nil && isArray(rightRaw) {
		left, err := asString(leftRaw)
		if err != nil {
			return nil, err
		}
		return nestedJoin(method, table, left, rightRaw)
	}
	left, err := asString(leftRaw)
	if err != nil {
		return nil, err
	}
	right, err := asString(rightRaw)
	if err != nil {
		return nil, err
	}
	op := "="
	if r := arg(req.Args, 3); r != nil {
		op, err = asString(r)
		if err != nil {
			return nil, err
		}
	}
	alias := ""
	if r := arg(req.Args, 4); r != nil {
		alias, err = asString(r)
		if err != nil {
			return nil, err
		}
	}
	values := []json.RawMessage{rawString(left), rawString(op), rawString(right)}
	if alias != "" {
		values = append(values, rawString(alias))
	}
	v, err := arrayOf(values...)
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Attribute: &table, Values: v})
}

func nestedJoin(method, table, alias string, on json.RawMessage) ([]byte, error) {
	itemsRaw, err := queries(on)
	if err != nil {
		return nil, err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(itemsRaw, &items); err != nil {
		return nil, err
	}
	values := make([]json.RawMessage, 0, len(items)+1)
	if alias != "" {
		values = append(values, rawString(alias))
	}
	values = append(values, items...)
	v, err := arrayOf(values...)
	if err != nil {
		return nil, err
	}
	return encodePayload(payload{Method: method, Attribute: &table, Values: v})
}

func page(req Request) ([]byte, error) {
	p, err := asInt(arg(req.Args, 0), 1)
	if err != nil {
		return nil, err
	}
	per, err := asInt(arg(req.Args, 1), 25)
	if err != nil {
		return nil, err
	}
	if p < 1 {
		return nil, fmt.Errorf("Page must be >= 1, got %d", p)
	}
	if per < 1 {
		return nil, fmt.Errorf("Per page must be >= 1, got %d", per)
	}
	limitVal, err := scalarValues(rawInt(per))
	if err != nil {
		return nil, err
	}
	offsetVal, err := scalarValues(rawInt((p - 1) * per))
	if err != nil {
		return nil, err
	}
	limit, err := encodePayload(payload{Method: "limit", Values: limitVal})
	if err != nil {
		return nil, err
	}
	offset, err := encodePayload(payload{Method: "offset", Values: offsetVal})
	if err != nil {
		return nil, err
	}
	return arrayOf(quoteString(string(limit)), quoteString(string(offset)))
}

func rawInt(n int) json.RawMessage {
	b, _ := json.Marshal(n)
	return b
}

// Handle executes one request.
func Handle(req Request) ([]byte, error) {
	switch req.Method {
	case "equal", "notEqual", "lessThan", "lessThanEqual", "greaterThan", "greaterThanEqual",
		"search", "startsWith", "endsWith", "contains", "notContains", "notSearch",
		"notStartsWith", "notEndsWith", "regex":
		return simple(req, req.Method)
	case "isNull", "isNotNull", "orderAsc", "orderDesc":
		return attrOnly(req, req.Method)
	case "between", "notBetween":
		return pair(req, req.Method)
	case "select", "exists", "notExists", "groupBy":
		return topArray(req, req.Method)
	case "containsAny", "containsAll":
		return listValue(req, req.Method)
	case "cursorAfter", "cursorBefore":
		v, err := scalarValues(arg(req.Args, 0))
		if err != nil {
			return nil, err
		}
		return encodePayload(payload{Method: req.Method, Values: v})
	case "orderRandom", "distinct":
		return encodePayload(payload{Method: req.Method})
	case "limit", "offset":
		v, err := scalarValues(arg(req.Args, 0))
		if err != nil {
			return nil, err
		}
		return encodePayload(payload{Method: req.Method, Values: v})
	case "createdBefore":
		return simple(Request{Args: []json.RawMessage{rawString("$createdAt"), arg(req.Args, 0)}}, "lessThan")
	case "createdAfter":
		return simple(Request{Args: []json.RawMessage{rawString("$createdAt"), arg(req.Args, 0)}}, "greaterThan")
	case "createdBetween":
		return pair(Request{Args: []json.RawMessage{rawString("$createdAt"), arg(req.Args, 0), arg(req.Args, 1)}}, "between")
	case "updatedBefore":
		return simple(Request{Args: []json.RawMessage{rawString("$updatedAt"), arg(req.Args, 0)}}, "lessThan")
	case "updatedAfter":
		return simple(Request{Args: []json.RawMessage{rawString("$updatedAt"), arg(req.Args, 0)}}, "greaterThan")
	case "updatedBetween":
		return pair(Request{Args: []json.RawMessage{rawString("$updatedAt"), arg(req.Args, 0), arg(req.Args, 1)}}, "between")
	case "or", "and":
		return topQueries(req, req.Method)
	case "elemMatch", "relationship":
		return nested(req, req.Method)
	case "distanceEqual", "distanceNotEqual", "distanceGreaterThan", "distanceLessThan":
		return distance(req, req.Method)
	case "vectorDot", "vectorCosine", "vectorEuclidean":
		return wrapped(req, req.Method)
	case "intersects", "notIntersects", "crosses", "notCrosses", "overlaps", "notOverlaps",
		"touches", "notTouches", "covers", "notCovers", "spatialEquals", "notSpatialEquals":
		return wrapped(req, req.Method)
	case "count", "countDistinct", "sum", "avg", "min", "max", "stddev", "stddevPop",
		"stddevSamp", "variance", "varPop", "varSamp", "bitAnd", "bitOr", "bitXor":
		return aggregate(req, req.Method)
	case "having":
		return topQueries(req, req.Method)
	case "on":
		left, err := asString(arg(req.Args, 0))
		if err != nil {
			return nil, err
		}
		right, err := asString(arg(req.Args, 1))
		if err != nil {
			return nil, err
		}
		op := "="
		if r := arg(req.Args, 2); r != nil {
			op, err = asString(r)
			if err != nil {
				return nil, err
			}
		}
		v, err := arrayOf(rawString(left), rawString(op), rawString(right))
		if err != nil {
			return nil, err
		}
		return encodePayload(payload{Method: "on", Values: v})
	case "join", "leftJoin", "rightJoin", "fullOuterJoin":
		return join(req, req.Method)
	case "crossJoin":
		table, err := asString(arg(req.Args, 0))
		if err != nil {
			return nil, err
		}
		alias := ""
		if r := arg(req.Args, 1); r != nil {
			alias, err = asString(r)
			if err != nil {
				return nil, err
			}
		}
		var v json.RawMessage
		if alias != "" {
			v, err = scalarValues(rawString(alias))
			if err != nil {
				return nil, err
			}
		}
		return encodePayload(payload{Method: "crossJoin", Attribute: &table, Values: v})
	case "page":
		return page(req)
	default:
		return nil, fmt.Errorf("unknown method %q", req.Method)
	}
}
