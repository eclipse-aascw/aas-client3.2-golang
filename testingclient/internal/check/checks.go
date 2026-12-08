// SPDX-FileCopyrightText: 2026 aas-client3.2-golang AUTHORS
//
// SPDX-License-Identifier: MIT

package check

import (
	"encoding/base64"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/eclipse-aascw/aas-client3.2-golang/internal/exchange"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/jsonbody"
	"github.com/eclipse-aascw/aas-client3.2-golang/internal/valueonly"
	"github.com/eclipse-aascw/aas-core3.2-golang/jsonization"
	"github.com/eclipse-aascw/aas-core3.2-golang/types"
	"github.com/eclipse-aascw/aas-core3.2-golang/verification"
)

// region Preconditions

// Identifier requires the identifier (or handle) to be non-empty.
func (c *Call) Identifier(name string, value string) {
	c.Require(value != "", "the argument %s must not be empty", name)
}

// IDShortPath requires an ID-short path which the client accepts (see
// [Call.PathSegment]).
func (c *Call) IDShortPath(idShortPath string) {
	c.PathSegment("idShortPath", idShortPath)
}

// PathSegment requires an argument which the client sends as a single path
// segment, such as the handle of an invocation: neither empty, nor "." or
// "..", which would address another resource once the URL is resolved.
func (c *Call) PathSegment(name string, value string) {
	_, err := exchange.PathSegment(name, value)
	c.Require(err == nil, "the argument %s must not be empty, \".\" or \"..\", but got %q", name, value)
}

// Limit requires the limit, if set, to be at least 1.
func (c *Call) Limit(limit *int) {
	c.Require(limit == nil || *limit >= 1, "the limit must be at least 1, but got %v", deref(limit))
}

// Valid requires the instance, if not nil, to pass the verification.
func (c *Call) Valid(name string, instance types.IClass) {
	if failure := Verify(instance); failure != "" {
		c.Require(false, "the argument %s must pass the verification: %s", name, failure)
	}
}

// Identifiers requires the identifiers to pass the verification.
func (c *Call) Identifiers(name string, identifiers ...string) {
	c.Require(AreIdentifiers(identifiers), "the argument %s must hold valid identifiers", name)
}

// IDShortOfPath requires the ID-short of the element to match the end of the
// ID-short path, unless the path ends with an index.
func (c *Call) IDShortOfPath(idShortPath string, element interface{ IDShort() *string }) {
	if isNil(element) {
		return
	}
	last, ok := LastIDShort(idShortPath)
	idShort := element.IDShort()
	c.Require(!ok || (idShort != nil && *idShort == last),
		"the ID-short of the element must match the end of the ID-short path %q", idShortPath)
}

// HasIDShort requires the element to have an ID-short, as Constraint
// AASd-117 requires for the elements of a submodel.
func (c *Call) HasIDShort(name string, element interface{ IDShort() *string }) {
	c.Require(isNil(element) || element.IDShort() != nil,
		"Constraint AASd-117: the elements of a submodel must have an ID-short, but %s has none", name)
}

// IdentifierOf requires the identifiable to have the identifier of the path.
func (c *Call) IdentifierOf(name string, identifiable interface{ ID() string }, identifier string) {
	c.Require(isNil(identifiable) || identifiable.ID() == identifier,
		"the identifier of the argument %s must be %q", name, identifier)
}

// ValueOnlySerializable requires that the client can serialize the instance
// in the ValueOnly format, which is not the case for operations and
// capabilities, and for values which JSON can not represent.
func (c *Call) ValueOnlySerializable(name string, instance types.IClass) {
	c.Require(isNil(instance) || ValueOnlySerializable(instance),
		"the argument %s must be serializable in the ValueOnly format", name)
}

// QuerySelect requires the query to select the identifiers if ids, and the
// whole objects otherwise.
func (c *Call) QuerySelect(aQuery types.IQuery, ids bool) {
	if isNil(aQuery) {
		return
	}
	selectsIDs := aQuery.Select() != nil && *aQuery.Select() == types.QuerySelectID
	if ids {
		c.Require(selectsIDs, "the query must select the identifiers")
	} else {
		c.Require(!selectsIDs, "the query must select the whole objects, not the identifiers")
	}
}

// endregion

// region Postconditions

// JSON ensures that the response has the content type application/json.
func (c *Call) JSON(x *Exchange) {
	c.Ensure(exchange.HasMediaType(x.Header, "application/json"),
		"the response must have the Content-Type application/json, but got %q",
		x.Header.Get("Content-Type"))
}

// Text ensures that the response has the content type text/plain.
func (c *Call) Text(x *Exchange) {
	c.Ensure(exchange.HasMediaType(x.Header, "text/plain"),
		"the JWS must be given as plain text with the content type text/plain, but got %q",
		x.Header.Get("Content-Type"))
}

// Location ensures that the response has a non-empty header Location.
func (c *Call) Location(x *Exchange) {
	c.Ensure(strings.TrimSpace(x.Header.Get("Location")) != "",
		"the server must tell the location of the created resource in the header Location")
}

// Verifies ensures that the instance, if not nil, passes the verification.
func (c *Call) Verifies(what string, instance types.IClass) {
	if failure := Verify(instance); failure != "" {
		c.Ensure(false, "the %s does not pass the verification: %s", what, failure)
	}
}

// Same ensures that got is expected, regardless of the order of the elements
// named by their ID-shorts (see [Same]).
func (c *Call) Same(what string, expected types.IClass, got types.IClass) {
	c.Ensure(Same(expected, got), "the returned %s must be the same as the one sent", what)
}

// AtMost ensures that a page with count items has no more than the limit,
// if set.
func (c *Call) AtMost(count int, limit *int) {
	c.Ensure(limit == nil || count <= *limit,
		"the page has %d items, more than the limit %d", count, deref(limit))
}

// ID ensures that the returned identifiable has the requested identifier.
func (c *Call) ID(what string, got string, want string) {
	c.Ensure(got == want, "the server returned the %s %q instead of the requested %q", what, got, want)
}

// IDShort ensures that every ID-short equals the requested one, if set.
func (c *Call) IDShort(want *string, got ...*string) {
	if want == nil {
		return
	}
	for _, idShort := range got {
		c.Ensure(idShort != nil && *idShort == *want,
			"the server returned the ID-short %v, but the request selected %q", deref(idShort), *want)
	}
}

// BlobValuesOmitted ensures that no blob carries a value unless the extent
// requests them; the default extent is withoutBlobValue.
func (c *Call) BlobValuesOmitted(extent *types.Extent, instance types.IClass) {
	if extent != nil && *extent == types.ExtentWithBlobValue {
		return
	}
	c.Ensure(WithoutBlobValues(instance),
		"the blobs must come without their values, since the extent withBlobValue was not requested")
}

// RespectsLevel ensures that the instance is not deeper than the level
// allows (see [RespectsLevel]).
func (c *Call) RespectsLevel(level *types.Level, instance types.IClass) {
	c.Ensure(RespectsLevel(level, instance),
		"with the level core, the direct children must come without their own children")
}

// PathItems ensures that every path is a valid ID-short path.
func (c *Call) PathItems(paths []string) {
	for _, path := range paths {
		c.Ensure(verification.MatchesPathItem(path), "the path %q is not a valid ID-short path", path)
	}
}

// RespectsLevelOfPaths ensures that the paths go no deeper than the level
// allows (see [RespectsLevelOfPaths]).
func (c *Call) RespectsLevelOfPaths(level *types.Level, paths []string, idShortPath *string) {
	c.Ensure(RespectsLevelOfPaths(level, paths, idShortPath),
		"with the level core, the paths must not go below the direct children")
}

// Finished ensures that the execution state is final.
func (c *Call) Finished(state types.ExecutionState) {
	c.Ensure(IsFinished(state),
		"the result of an asynchronous invocation must be finished, neither initiated nor running")
}

// AreIdentifiers ensures that the returned identifiers pass the verification.
func (c *Call) AreIdentifiers(identifiers []string) {
	c.Ensure(AreIdentifiers(identifiers), "the server returned invalid identifiers: %q", identifiers)
}

// ModelReferenceTo ensures that the reference refers to exactly the
// identifiable of the key type with the identifier, if known.
func (c *Call) ModelReferenceTo(reference types.IReference, keyType types.KeyTypes, identifier *string) {
	c.Ensure(IsModelReferenceTo(reference, keyType, identifier),
		"the reference must be a model reference with a single key to the requested identifiable")
}

// SemanticID ensures that every instance has the requested semantic ID, as
// its semantic ID or a supplemental one, if requested.
func (c *Call) SemanticID(wanted types.IReference, semanticID types.IReference, supplemental []types.IReference) {
	if isNil(wanted) {
		return
	}
	c.Ensure(HasSemanticID(wanted, semanticID, supplemental),
		"the server returned an instance without the requested semantic ID")
}

// ChangedFrom ensures that a recent change matches createdFrom or
// updatedFrom (see [ChangedFrom]).
func (c *Call) ChangedFrom(createdAt string, updatedAt string, createdFrom *time.Time, updatedFrom *time.Time) {
	c.Ensure(ChangedFrom(createdAt, updatedAt, createdFrom, updatedFrom),
		"the changes must match createdFrom or updatedFrom, but got one created at %q and updated at %q",
		createdAt, updatedAt)
}

// Signed ensures that the JWS is plain text, names the algorithm and the
// certificate in its header, and carries a valid identifiable with the
// identifier.
func Signed[T interface {
	types.IClass
	ID() string
}](c *Call, x *Exchange, jws string, fromJsonable func(any) (T, error), identifier string) {
	c.Text(x)
	c.Ensure(JWSHasHeaderParameters(jws),
		"the header of the JWS must name the algorithm in alg and the certificate in x5c")

	payload, err := jwsSegment(jws, 1)
	if err != nil {
		c.Ensure(false, "the payload of the JWS can not be decoded: %v", err)
		return
	}
	instance, err := fromJsonable(payload)
	if err != nil {
		c.Ensure(false, "the payload of the JWS is not the expected identifiable: %v", err)
		return
	}
	c.Verifies("payload of the JWS", instance)
	c.ID("payload of the JWS with the identifier", instance.ID(), identifier)
}

// BodySameOn201 ensures that a 201 to a PUT carries the instance as sent;
// [Do] checks its Location.
func BodySameOn201[T types.IClass](
	c *Call, x *Exchange, what string, fromJsonable func(any) (T, error), expected types.IClass,
) {
	if x.StatusCode != 201 {
		return
	}
	c.JSON(x)

	jsonable, err := jsonbody.Unmarshal(x.Body)
	if err != nil {
		c.Ensure(false, "the body of the 201 is not JSON: %v", err)
		return
	}
	got, err := fromJsonable(jsonable)
	if err != nil {
		c.Ensure(false, "the body of the 201 is not a %s: %v", what, err)
		return
	}
	c.Same(what, expected, got)
}

// DownloadOf ensures that the download names its content type, and that it
// is mediaType, if not empty.
func (c *Call) DownloadOf(contentType string, mediaType string) {
	c.Ensure(contentType != "", "the server must give the content type of the file")
	if mediaType != "" && contentType != "" {
		header := map[string][]string{"Content-Type": {contentType}}
		c.Ensure(exchange.HasMediaType(header, mediaType),
			"the server must give the content in the media type %s, but gave %q", mediaType, contentType)
	}
}

// endregion

// region Predicates

// Verify gives the first failure of the verification of instance, or "" if
// it passes or is nil.
func Verify(instance types.IClass) string {
	if isNil(instance) {
		return ""
	}
	failure := ""
	verification.Verify(instance, func(err *verification.VerificationError) bool {
		failure = err.Error()
		return true
	})
	return failure
}

// AreIdentifiers checks that the identifiers pass the verification.
func AreIdentifiers(identifiers []string) bool {
	for _, identifier := range identifiers {
		valid := true
		verification.VerifyIdentifier(identifier, func(*verification.VerificationError) bool {
			valid = false
			return true
		})
		if !valid {
			return false
		}
	}
	return true
}

// unordered lists, per model type, the property which holds the elements
// named by their ID-shorts.
//
// Part 1 does not order the elements of a submodel, of a submodel element
// collection, the statements of an entity and the annotations of
// a relationship; the elements of a submodel element list, in contrast, are
// ordered.
var unordered = map[string]string{
	"Submodel":                     "submodelElements",
	"SubmodelElementCollection":    "value",
	"Entity":                       "statements",
	"AnnotatedRelationshipElement": "annotations",
}

// Canonical serializes the instance to JSON in a form which compares by
// meaning: the optional attributes with a default in Part 1 are set to it,
// and the elements named by their ID-shorts are sorted by them.
func Canonical(instance types.IClass) (any, error) {
	jsonable, err := jsonization.ToJsonable(instance)
	if err != nil {
		return nil, err
	}
	return canonical(jsonable, ""), nil
}

// canonical makes the jsonable canonical; key is the property which holds
// it, so that the extensions and the qualifiers, which have no model type,
// get their defaults.
func canonical(jsonable any, key string) any {
	switch value := jsonable.(type) {
	case []any:
		result := make([]any, len(value))
		for i, item := range value {
			result[i] = canonical(item, key)
		}
		return result

	case map[string]any:
		result := make(map[string]any, len(value)+1)
		for k, v := range value {
			result[k] = canonical(v, k)
		}

		modelType, _ := result["modelType"].(string)
		setDefault := func(property string, defaultValue any) {
			if _, ok := result[property]; !ok {
				result[property] = defaultValue
			}
		}
		switch {
		case modelType == "Submodel" || modelType == "SubmodelMetadata":
			setDefault("kind", "Instance")
		case modelType == "SubmodelElementList":
			setDefault("orderRelevant", true)
		case modelType == "" && key == "qualifiers":
			setDefault("kind", "ConceptQualifier")
		case modelType == "" && key == "extensions":
			setDefault("valueType", "xs:string")
		}

		if property, ok := unordered[modelType]; ok {
			if items, ok := result[property].([]any); ok {
				slices.SortStableFunc(items, func(a, b any) int {
					return strings.Compare(idShortOf(a), idShortOf(b))
				})
			}
		}
		return result

	default:
		return jsonable
	}
}

func idShortOf(jsonable any) string {
	object, _ := jsonable.(map[string]any)
	idShort, _ := object["idShort"].(string)
	return idShort
}

// Same checks that got is expected, regardless of the order of the elements
// named by their ID-shorts and of the defaults (see [Canonical]).
func Same(expected types.IClass, got types.IClass) bool {
	if isNil(expected) || isNil(got) {
		return isNil(expected) && isNil(got)
	}
	a, errA := Canonical(expected)
	b, errB := Canonical(got)
	return errA == nil && errB == nil && reflect.DeepEqual(a, b)
}

// IsModelReferenceTo checks that the reference refers to exactly the
// identifiable of the key type with the identifier; the identifier is nil if
// the client does not know it, as at the endpoints of the Asset
// Administration Shell API and the Submodel API.
func IsModelReferenceTo(reference types.IReference, keyType types.KeyTypes, identifier *string) bool {
	if isNil(reference) || reference.Type() != types.ReferenceTypesModelReference {
		return false
	}
	keys := reference.Keys()
	return len(keys) == 1 && keys[0].Type() == keyType &&
		(identifier == nil || keys[0].Value() == *identifier)
}

// IsModelReferenceToElement checks that the reference refers to the element
// at the ID-short path: the first key to the submodel, the following keys
// hold the ID-shorts and the indices along the path. The submodel identifier
// is nil if the client does not know it.
func IsModelReferenceToElement(reference types.IReference, submodelIdentifier *string, idShortPath string) bool {
	if isNil(reference) || reference.Type() != types.ReferenceTypesModelReference {
		return false
	}
	keys := reference.Keys()
	if len(keys) < 2 || keys[0].Type() != types.KeyTypesSubmodel ||
		(submodelIdentifier != nil && keys[0].Value() != *submodelIdentifier) {
		return false
	}
	values := make([]string, 0, len(keys)-1)
	for _, key := range keys[1:] {
		values = append(values, key.Value())
	}
	return slices.Equal(values, Segments(idShortPath))
}

// HasSemanticID checks that wanted is the semantic ID or one of the
// supplemental semantic IDs; the query parameter semanticId targets both.
func HasSemanticID(wanted types.IReference, semanticID types.IReference, supplemental []types.IReference) bool {
	if !isNil(semanticID) && Same(wanted, semanticID) {
		return true
	}
	return slices.ContainsFunc(supplemental, func(reference types.IReference) bool {
		return Same(wanted, reference)
	})
}

// WithoutBlobValues checks that no blob in the instance, nor the instance
// itself, carries a value.
func WithoutBlobValues(instance types.IClass) bool {
	if isNil(instance) {
		return true
	}
	hasValue := func(something types.IClass) bool {
		blob, ok := something.(types.IBlob)
		return ok && something.ModelType() == types.ModelTypeBlob && blob.Value() != nil
	}
	if hasValue(instance) {
		return false
	}
	return !instance.Descend(hasValue)
}

// children gives the children in the sense of the modifier Level: the
// submodel elements of a submodel, the value of a collection or a list, the
// statements of an entity and the annotations of an annotated relationship
// element; ok is false if the instance has none, not even an empty list.
func children(instance types.IClass) (result []types.IClass, ok bool) {
	appendAll := func(items any) ([]types.IClass, bool) {
		v := reflect.ValueOf(items)
		if v.Kind() != reflect.Slice || v.IsNil() {
			return nil, false
		}
		for i := range v.Len() {
			result = append(result, v.Index(i).Interface().(types.IClass))
		}
		return result, true
	}

	switch instance.ModelType() {
	case types.ModelTypeSubmodel:
		return appendAll(instance.(types.ISubmodel).SubmodelElements())
	case types.ModelTypeSubmodelElementCollection:
		return appendAll(instance.(types.ISubmodelElementCollection).Value())
	case types.ModelTypeSubmodelElementList:
		return appendAll(instance.(types.ISubmodelElementList).Value())
	case types.ModelTypeEntity:
		return appendAll(instance.(types.IEntity).Statements())
	case types.ModelTypeAnnotatedRelationshipElement:
		return appendAll(instance.(types.IAnnotatedRelationshipElement).Annotations())
	default:
		return nil, false
	}
}

// Children gives the children in the sense of the modifier Level (see
// [RespectsLevel]), or nil if the instance has none.
func Children(instance types.IClass) []types.IClass {
	result, _ := children(instance)
	return result
}

// RespectsLevel checks that the instance is not deeper than the level allows.
//
// With core, Part 2 returns "only elements of a requested hierarchy level as
// well as direct children", so no direct child has children of its own. With
// deep (the default), nothing can be checked without the stored content.
func RespectsLevel(level *types.Level, instance types.IClass) bool {
	if level == nil || *level != types.LevelCore || isNil(instance) {
		return true
	}
	items, ok := children(instance)
	if !ok {
		return true
	}
	for _, child := range items {
		if _, ok := children(child); ok {
			return false
		}
	}
	return true
}

// segmentPattern matches a single segment of an ID-short path.
var segmentPattern = regexp.MustCompile(`\[([0-9]+)\]|([^.\[\]]+)`)

// Segments splits an ID-short path into its ID-shorts and indices, such as
// "motor.readings[1].value" into motor, readings, 1 and value.
func Segments(idShortPath string) []string {
	var result []string
	for _, match := range segmentPattern.FindAllStringSubmatch(idShortPath, -1) {
		result = append(result, match[1]+match[2])
	}
	return result
}

// LastIDShort gives the ID-short at the end of the path; ok is false if the
// path ends with an index such as [0].
func LastIDShort(idShortPath string) (idShort string, ok bool) {
	if strings.HasSuffix(idShortPath, "]") {
		return "", false
	}
	return idShortPath[strings.LastIndex(idShortPath, ".")+1:], true
}

// IsWithin checks that path is idShortPath or one of its descendants.
func IsWithin(path string, idShortPath string) bool {
	return path == idShortPath ||
		strings.HasPrefix(path, idShortPath+".") || strings.HasPrefix(path, idShortPath+"[")
}

// RespectsLevelOfPaths checks that the paths go no deeper than the level
// allows: with core, the paths of a submodel (idShortPath is nil) are those
// of its top-level elements, and the paths of an element are its own and
// those of its direct children.
func RespectsLevelOfPaths(level *types.Level, paths []string, idShortPath *string) bool {
	if level == nil || *level != types.LevelCore {
		return true
	}
	depth := 0
	if idShortPath != nil {
		depth = len(Segments(*idShortPath))
	}
	for _, path := range paths {
		if len(Segments(path)) > depth+1 {
			return false
		}
	}
	return true
}

// SingleEntryObjects checks that each item maps exactly one ID-short to its
// value.
func SingleEntryObjects(items []types.JsonObject) bool {
	for _, item := range items {
		if len(item) != 1 {
			return false
		}
	}
	return true
}

// ValueOnlySerializable checks that the client can serialize the instance
// in the ValueOnly format.
func ValueOnlySerializable(instance types.IClass) bool {
	jsonable, err := valueonly.Serialize(instance)
	if err != nil {
		return false
	}
	_, err = jsonbody.Marshal(jsonable, false)
	return err == nil
}

// IsFinished checks that the execution state is neither initiated nor
// running; Part 2 gives the result of an asynchronous invocation only then.
func IsFinished(state types.ExecutionState) bool {
	return state != types.ExecutionStateInitiated && state != types.ExecutionStateRunning
}

// jwsSegment decodes the segment of the compact JWS to JSON.
func jwsSegment(jws string, index int) (any, error) {
	segments := strings.Split(jws, ".")
	if index >= len(segments) {
		return nil, fmt.Errorf("the JWS has no segment %d", index)
	}
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(segments[index], "="))
	if err != nil {
		return nil, err
	}
	return jsonbody.Unmarshal(data)
}

// JWSHasHeaderParameters checks that the header of the JWS names the
// algorithm (alg) and the certificate (x5c), which Part 2 lists. The
// signature itself is not checked, since that needs the trusted root
// certificate.
func JWSHasHeaderParameters(jws string) bool {
	header, err := jwsSegment(jws, 0)
	if err != nil {
		return false
	}
	object, _ := header.(map[string]any)
	_, hasAlgorithm := object["alg"].(string)
	certificates, _ := object["x5c"].([]any)
	return hasAlgorithm && len(certificates) > 0
}

// dateTimeUTCPattern matches a DateTimeUtc of Part 1.
var dateTimeUTCPattern = regexp.MustCompile(
	`^([0-9]{4}-[0-9]{2}-[0-9]{2})T([0-9]{2}:[0-9]{2}:[0-9]{2})(?:\.([0-9]+))?(?:Z|[+-]00:00)$`,
)

// ParseDateTimeUTC parses a DateTimeUtc of Part 1, whose time zone is
// always Z, +00:00 or -00:00; 24:00:00 is the start of the next day.
func ParseDateTimeUTC(text string) (time.Time, bool) {
	if !verification.IsXsDateTimeUTC(text) {
		return time.Time{}, false
	}
	match := dateTimeUTCPattern.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, false
	}

	clock := match[2]
	endOfDay := clock == "24:00:00"
	if endOfDay {
		clock = "00:00:00"
	}
	fraction := (match[3] + "000000000")[:9]

	parsed, err := time.Parse("2006-01-02T15:04:05.000000000Z", match[1]+"T"+clock+"."+fraction+"Z")
	if err != nil {
		return time.Time{}, false
	}
	if endOfDay {
		parsed = parsed.AddDate(0, 0, 1)
	}
	return parsed, true
}

// ChangedFrom checks that a recent change matches the filters of the time,
// which Part 2 combines with "or": created at or after createdFrom, or
// updated at or after updatedFrom. Without either filter, every change
// matches.
func ChangedFrom(createdAt string, updatedAt string, createdFrom *time.Time, updatedFrom *time.Time) bool {
	if createdFrom == nil && updatedFrom == nil {
		return true
	}
	created, createdOK := ParseDateTimeUTC(createdAt)
	updated, updatedOK := ParseDateTimeUTC(updatedAt)
	return (createdFrom != nil && createdOK && !created.Before(*createdFrom)) ||
		(updatedFrom != nil && updatedOK && !updated.Before(*updatedFrom))
}

// endregion

// deref gives the value of the pointer for the messages, or nil.
func deref[T any](pointer *T) any {
	if pointer == nil {
		return nil
	}
	return *pointer
}

// SameItems checks that a and b hold the same items, regardless of the order.
func SameItems(a []string, b []string) bool {
	return slices.Equal(slices.Sorted(slices.Values(a)), slices.Sorted(slices.Values(b)))
}
