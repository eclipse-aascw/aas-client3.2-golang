// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

// Package golden helps the unit tests to call the operations against a fake
// server, and to check the requests against the golden files in testdata/,
// which are shared with aas-client3.2-python.
//
// Set the environment variable
// GITHUB_COM_ECLIPSE_AASCW_AAS_CLIENT3_2_GOLANG_TEST_RECORD_MODE to 1 to
// re-record the golden files instead of comparing against them. Do not
// re-record the files which come from the Python client.
package golden

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/eclipse-aascw/aas-client3.2-golang/client"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/metadata"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
)

// BaseURL is the base URL of the fake servers.
const BaseURL = "https://example.com/api/v3.2"

// RecordModeVariable is the environment variable which turns the record mode
// on.
const RecordModeVariable = "GITHUB_COM_ECLIPSE_AASCW_AAS_CLIENT3_2_GOLANG_TEST_RECORD_MODE"

// modulePath is the path of the module, which identifies its go.mod.
const modulePath = "github.com/eclipse-aascw/aas-client3.2-golang"

// RecordMode tells whether the golden files are re-recorded.
func RecordMode() bool {
	switch strings.ToLower(os.Getenv(RecordModeVariable)) {
	case "1", "true", "on":
		return true
	default:
		return false
	}
}

// TestDataDir finds testdata/ of the module by walking up from the working
// directory of the test, which is the directory of its package, to go.mod.
func TestDataDir(t testing.TB) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil {
			firstLine, _, _ := strings.Cut(string(data), "\n")
			if strings.TrimSpace(firstLine) == "module "+modulePath {
				return filepath.Join(dir, "testdata")
			}
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("found no go.mod of %s above the working directory", modulePath)
		}
		dir = parent
	}
}

// Response is a response which the fake server gives.
type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// JSON prepares a response with a JSON body.
func JSON(statusCode int, body []byte) Response {
	return Response{
		StatusCode: statusCode,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       body,
	}
}

// NoContent prepares a response 204 No Content.
func NoContent() Response {
	return Response{StatusCode: http.StatusNoContent, Header: http.Header{}}
}

// Respond prepares a response with the instance serialized as the JSON body.
func Respond(t testing.TB, instance types.IClass, statusCode int) Response {
	t.Helper()

	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatal(err)
	}
	return RawJSON(t, statusCode, jsonable)
}

// RespondMetadata prepares a response with the metadata instance as sent
// over HTTP, with the model type of the normal class.
func RespondMetadata(t testing.TB, instance types.IClass) Response {
	t.Helper()

	body, err := metadata.Serialize(instance)
	if err != nil {
		t.Fatal(err)
	}
	return JSON(http.StatusOK, body)
}

// RespondMetadataPage prepares a response with the page of metadata as sent
// over HTTP.
func RespondMetadataPage(t testing.TB, page types.IClass) Response {
	t.Helper()

	jsonable, err := jsonization.ToJsonable(page)
	if err != nil {
		t.Fatal(err)
	}
	items, _ := jsonable["result"].([]any)
	for _, item := range items {
		metadata.StripSuffix(item)
	}
	return RawJSON(t, http.StatusOK, jsonable)
}

// RawJSON prepares a response with the JSON-able value as the body.
func RawJSON(t testing.TB, statusCode int, jsonable any) Response {
	t.Helper()

	body, err := jsonbody.Marshal(jsonable, false)
	if err != nil {
		t.Fatal(err)
	}
	return JSON(statusCode, body)
}

// Exchange is a request which the fake server received, with its body.
type Exchange struct {
	Request *http.Request
	Body    []byte
}

// Transport is a fake http.RoundTripper which records the requests, and
// gives the prepared responses in order.
//
// It checks that every body can be replayed with GetBody, and is as long as
// its ContentLength.
type Transport struct {
	mu        sync.Mutex
	responses []Response
	exchanges []Exchange
}

// NewServer gives a server whose *http.Client sends the requests to a fake
// transport with the prepared responses.
func NewServer(responses ...Response) (client.Server, *Transport) {
	transport := &Transport{responses: responses}
	return client.Server{
		HTTPClient: &http.Client{Transport: transport},
		BaseURL:    BaseURL,
	}, transport
}

// Exchanges gives the requests received so far.
func (t *Transport) Exchanges() []Exchange {
	t.mu.Lock()
	defer t.mu.Unlock()
	return slices.Clone(t.exchanges)
}

// RoundTrip records the request, and gives the next prepared response.
func (t *Transport) RoundTrip(request *http.Request) (*http.Response, error) {
	body, err := readBody(request)
	if err != nil {
		return nil, err
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	t.exchanges = append(t.exchanges, Exchange{Request: request, Body: body})

	if len(t.responses) == 0 {
		return nil, fmt.Errorf("unexpected request without a response: %s %s", request.Method, request.URL)
	}

	prepared := t.responses[0]
	t.responses = t.responses[1:]

	header := prepared.Header.Clone()
	if header == nil {
		header = http.Header{}
	}

	return &http.Response{
		StatusCode:    prepared.StatusCode,
		Status:        fmt.Sprintf("%d %s", prepared.StatusCode, http.StatusText(prepared.StatusCode)),
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        header,
		Body:          io.NopCloser(bytes.NewReader(prepared.Body)),
		ContentLength: int64(len(prepared.Body)),
		Request:       request,
	}, nil
}

// readBody reads the body of the request, and checks that GetBody replays
// the same bytes, as many as ContentLength.
func readBody(request *http.Request) ([]byte, error) {
	if request.Body == nil || request.Body == http.NoBody {
		if request.ContentLength != 0 {
			return nil, fmt.Errorf("expected no Content-Length without a body, but got %d", request.ContentLength)
		}
		return nil, nil
	}
	defer func() {
		_ = request.Body.Close()
	}()

	first, err := io.ReadAll(request.Body)
	if err != nil {
		return nil, err
	}

	if request.GetBody == nil {
		return nil, errors.New("expected GetBody for every body, but got none")
	}

	replay, err := request.GetBody()
	if err != nil {
		return nil, err
	}
	second, err := io.ReadAll(replay)
	if err != nil {
		return nil, err
	}

	if !bytes.Equal(first, second) || int64(len(first)) != request.ContentLength {
		return nil, fmt.Errorf(
			"expected a body of %d bytes which gives the same bytes on every replay, "+
				"but got %q and %q", request.ContentLength, first, second,
		)
	}

	if len(first) == 0 {
		return nil, nil
	}
	return first, nil
}

// Option changes how a request is rendered.
type Option int

const (
	// NotFollowingRedirects marks a request whose redirects are not followed,
	// which the golden file states in a line of its own.
	NotFollowingRedirects Option = iota
)

// Render renders the request as text for the golden files, exactly as the
// Python client does: the method and the URL, the headers sorted by name,
// and the body, if any, pretty-printed if it is JSON, and as the repr of
// bytes in Python otherwise.
func Render(exchange Exchange, options ...Option) (string, error) {
	request := exchange.Request

	var buffer strings.Builder
	fmt.Fprintf(&buffer, "%s %s\n", request.Method, request.URL.String())

	names := make([]string, 0, len(request.Header))
	for name := range request.Header {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		fmt.Fprintf(&buffer, "%s: %s\n", name, strings.Join(request.Header[name], ", "))
	}

	if slices.Contains(options, NotFollowingRedirects) {
		buffer.WriteString("(the redirects are not followed)\n")
	}

	if exchange.Body != nil {
		buffer.WriteString("\n")
		if request.Header.Get("Content-Type") == "application/json" {
			pretty, err := prettyJSON(exchange.Body)
			if err != nil {
				return "", err
			}
			buffer.WriteString(pretty)
		} else {
			buffer.WriteString(reprBytes(exchange.Body))
		}
		buffer.WriteString("\n")
	}

	return buffer.String(), nil
}

// Assert compares got against the golden file at path, relative to
// testdata/. In the record mode, it writes got to the file instead.
func Assert(t testing.TB, got string, path string) {
	t.Helper()

	fullPath := filepath.Join(TestDataDir(t), filepath.FromSlash(path))

	if RecordMode() {
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	expected, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("failed to read the golden file %s: %v; re-record it in the record mode", fullPath, err)
	}

	if string(expected) != got {
		t.Fatalf("the request differs from the golden file %s:\nexpected:\n%s\ngot:\n%s", fullPath, expected, got)
	}
}

// Call calls the operation against a fake server which gives the response,
// and checks the single request against the golden file
// <path>/request.txt relative to testdata/, such as
// "submodel_repository/get_submodel_by_id".
func Call[T any](
	t testing.TB,
	path string,
	response Response,
	operation func(server client.Server) (T, error),
	options ...Option,
) T {
	t.Helper()

	server, transport := NewServer(response)
	result, err := operation(server)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	exchanges := transport.Exchanges()
	if len(exchanges) != 1 {
		t.Fatalf("expected a single request, but got %d", len(exchanges))
	}

	rendered, err := Render(exchanges[0], options...)
	if err != nil {
		t.Fatal(err)
	}
	Assert(t, rendered, path+"/request.txt")

	return result
}

// Jsonable serializes the instance with aas-core3.2, for comparisons.
func Jsonable(t testing.TB, instance types.IClass) map[string]any {
	t.Helper()

	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		t.Fatal(err)
	}
	return jsonable
}

// AssertSameInstance checks that got serializes to the same JSON as
// expected.
func AssertSameInstance(t testing.TB, expected types.IClass, got types.IClass) {
	t.Helper()

	if got == nil || reflect.ValueOf(got).IsNil() {
		t.Fatalf("expected an instance, but got nil")
	}

	if !reflect.DeepEqual(Jsonable(t, expected), Jsonable(t, got)) {
		t.Fatalf("expected %v, but got %v", Jsonable(t, expected), Jsonable(t, got))
	}
}

// prettyJSON pretty-prints the JSON as json.dumps(json.loads(data),
// indent=2, ensure_ascii=False) of Python does, keeping the order of the
// members and the spelling of the integers.
func prettyJSON(data []byte) (string, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	value, err := decodeOrdered(decoder)
	if err != nil {
		return "", err
	}

	var buffer strings.Builder
	if err := writePretty(&buffer, value, ""); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

// decodeOrdered decodes the next JSON value with the members of the objects
// in their order.
func decodeOrdered(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}

	switch casted := token.(type) {
	case json.Delim:
		switch casted {
		case '{':
			object := jsonbody.Object{}
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				value, err := decodeOrdered(decoder)
				if err != nil {
					return nil, err
				}
				object = append(object, jsonbody.Member{Key: keyToken.(string), Value: value})
			}
			_, err := decoder.Token()
			return object, err

		case '[':
			items := []any{}
			for decoder.More() {
				item, err := decodeOrdered(decoder)
				if err != nil {
					return nil, err
				}
				items = append(items, item)
			}
			_, err := decoder.Token()
			return items, err
		}
		return nil, fmt.Errorf("unexpected delimiter %v", casted)

	default:
		return token, nil
	}
}

func writePretty(buffer *strings.Builder, value any, indent string) error {
	inner := indent + "  "

	switch casted := value.(type) {
	case jsonbody.Object:
		if len(casted) == 0 {
			buffer.WriteString("{}")
			return nil
		}
		buffer.WriteString("{\n")
		for i, member := range casted {
			if i > 0 {
				buffer.WriteString(",\n")
			}
			key, err := jsonbody.Marshal(member.Key, false)
			if err != nil {
				return err
			}
			buffer.WriteString(inner)
			buffer.Write(key)
			buffer.WriteString(": ")
			if err := writePretty(buffer, member.Value, inner); err != nil {
				return err
			}
		}
		buffer.WriteString("\n" + indent + "}")

	case []any:
		if len(casted) == 0 {
			buffer.WriteString("[]")
			return nil
		}
		buffer.WriteString("[\n")
		for i, item := range casted {
			if i > 0 {
				buffer.WriteString(",\n")
			}
			buffer.WriteString(inner)
			if err := writePretty(buffer, item, inner); err != nil {
				return err
			}
		}
		buffer.WriteString("\n" + indent + "]")

	case json.Number:
		text := string(casted)
		if strings.ContainsAny(text, ".eE") {
			number, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return err
			}
			buffer.WriteString(jsonbody.ReprFloat(number))
		} else {
			integer, ok := new(big.Int).SetString(text, 10)
			if !ok {
				return fmt.Errorf("invalid integer: %s", text)
			}
			buffer.WriteString(integer.String())
		}

	default:
		encoded, err := jsonbody.Marshal(casted, false)
		if err != nil {
			return err
		}
		buffer.Write(encoded)
	}

	return nil
}

// reprBytes renders the bytes as repr of bytes in Python does, such as
// b'--boundary\r\n'.
func reprBytes(data []byte) string {
	quote := byte('\'')
	if bytes.IndexByte(data, '\'') >= 0 && bytes.IndexByte(data, '"') < 0 {
		quote = '"'
	}

	var buffer strings.Builder
	buffer.WriteByte('b')
	buffer.WriteByte(quote)
	for _, b := range data {
		switch {
		case b == quote || b == '\\':
			buffer.WriteByte('\\')
			buffer.WriteByte(b)
		case b == '\t':
			buffer.WriteString(`\t`)
		case b == '\n':
			buffer.WriteString(`\n`)
		case b == '\r':
			buffer.WriteString(`\r`)
		case b < 0x20 || b >= 0x7f:
			fmt.Fprintf(&buffer, `\x%02x`, b)
		default:
			buffer.WriteByte(b)
		}
	}
	buffer.WriteByte(quote)
	return buffer.String()
}
