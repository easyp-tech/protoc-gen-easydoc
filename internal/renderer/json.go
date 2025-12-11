// Package renderer provides documentation rendering capabilities.
package renderer

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/envoyproxy/protoc-gen-validate/validate"
	"google.golang.org/genproto/googleapis/api/annotations"
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"

	docv1 "github.com/easyp-tech/protoc-gen-easydoc/doc/v1"
)

// Documentation represents the complete documentation for a proto file.
type Documentation struct {
	File             string    `json:"file"`
	Package          string    `json:"package"`
	Services         []Service `json:"services,omitempty"`
	Messages         []Message `json:"messages,omitempty"`
	Enums            []Enum    `json:"enums,omitempty"`
	ImportedMessages []Message `json:"imported_messages,omitempty"`
}

// Service represents a gRPC service.
type Service struct {
	Name        string   `json:"name"`
	FullName    string   `json:"full_name"`
	Description string   `json:"description,omitempty"`
	Deprecated  bool     `json:"deprecated,omitempty"`
	Methods     []Method `json:"methods,omitempty"`
}

// Method represents an RPC method.
type Method struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	Deprecated  bool        `json:"deprecated,omitempty"`
	Input       TypeRef     `json:"input"`
	Output      TypeRef     `json:"output"`
	HTTP        *HTTPRule   `json:"http,omitempty"`
}

// HTTPRule represents grpc-gateway HTTP annotation.
type HTTPRule struct {
	Method       string       `json:"method"`                  // GET, POST, PUT, DELETE, PATCH
	Pattern      string       `json:"pattern"`                 // URL pattern e.g. /v1/users/{user_id}
	Body         string       `json:"body,omitempty"`          // Body field mapping ("*" or field name)
	ResponseBody string       `json:"response_body,omitempty"` // Response body field mapping
	PathParams   []string     `json:"path_params,omitempty"`   // Extracted path parameters
	Additional   []*HTTPRule  `json:"additional,omitempty"`    // Additional bindings
}

// TypeRef represents a reference to a message type.
type TypeRef struct {
	Name      string `json:"name"`
	FullName  string `json:"full_name"`
	Streaming bool   `json:"streaming,omitempty"`
}

// Message represents a protobuf message.
type Message struct {
	Name        string       `json:"name"`
	FullName    string       `json:"full_name"`
	Description string       `json:"description,omitempty"`
	Deprecated  bool         `json:"deprecated,omitempty"`
	Fields      []Field      `json:"fields,omitempty"`
	Oneofs      []OneofGroup `json:"oneofs,omitempty"`
	Reserved    *Reserved    `json:"reserved,omitempty"`
	Nested      []Message    `json:"nested,omitempty"`
	Enums       []Enum       `json:"enums,omitempty"`
}

// Field represents a message field.
type Field struct {
	Name        string         `json:"name"`
	Number      int32          `json:"number"`
	Type        string         `json:"type"`
	TypeRef     *TypeRef       `json:"type_ref,omitempty"`
	Label       string         `json:"label,omitempty"`
	Description string         `json:"description,omitempty"`
	JSONName    string         `json:"json_name,omitempty"`
	Deprecated  bool           `json:"deprecated,omitempty"`
	Behaviors   []string       `json:"behaviors,omitempty"`
	Oneof       string         `json:"oneof,omitempty"`
	MapKey      *Field         `json:"map_key,omitempty"`
	MapValue    *Field         `json:"map_value,omitempty"`
	Validation  *Validation    `json:"validation,omitempty"`
	Doc         *DocAnnotation `json:"doc,omitempty"`
}

// DocAnnotation represents doc.v1.field annotations.
type DocAnnotation struct {
	Required   bool   `json:"required,omitempty"`
	OutputOnly bool   `json:"output_only,omitempty"`
	Immutable  bool   `json:"immutable,omitempty"`
	Format     string `json:"format,omitempty"`
	Example    string `json:"example,omitempty"`
	Min        *float64 `json:"min,omitempty"`
	Max        *float64 `json:"max,omitempty"`
	MinLength  *int32 `json:"min_length,omitempty"`
	MaxLength  *int32 `json:"max_length,omitempty"`
	Pattern    string `json:"pattern,omitempty"`
}

// Validation represents field validation constraints from protoc-gen-validate.
type Validation struct {
	Required    bool     `json:"required,omitempty"`
	Constraints []string `json:"constraints,omitempty"`
}

// OneofGroup represents a oneof group.
type OneofGroup struct {
	Name   string  `json:"name"`
	Fields []Field `json:"fields,omitempty"`
}

// Reserved represents reserved fields/numbers.
type Reserved struct {
	Numbers []string `json:"numbers,omitempty"`
	Names   []string `json:"names,omitempty"`
}

// Enum represents an enumeration.
type Enum struct {
	Name        string      `json:"name"`
	FullName    string      `json:"full_name"`
	Description string      `json:"description,omitempty"`
	Deprecated  bool        `json:"deprecated,omitempty"`
	Values      []EnumValue `json:"values,omitempty"`
	Reserved    *Reserved   `json:"reserved,omitempty"`
}

// EnumValue represents an enum value.
type EnumValue struct {
	Name        string `json:"name"`
	Number      int32  `json:"number"`
	Description string `json:"description,omitempty"`
	Deprecated  bool   `json:"deprecated,omitempty"`
}

// RenderJSON renders documentation as JSON.
func RenderJSON(w io.Writer, doc *Documentation) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(doc)
}

// BuildDocumentation builds the Documentation structure from a proto file.
func BuildDocumentation(file *protogen.File, plugin *protogen.Plugin) *Documentation {
	doc := &Documentation{
		File:    file.Desc.Path(),
		Package: string(file.Desc.Package()),
	}

	// Track which message types are referenced but not defined in this file
	referencedTypes := make(map[string]bool)
	localTypes := make(map[string]bool)
	processedImports := make(map[string]bool)

	// First pass: collect local types
	for _, msg := range file.Messages {
		collectLocalTypes(msg, localTypes)
	}

	for _, svc := range file.Services {
		doc.Services = append(doc.Services, buildService(svc))
		// Collect referenced types from methods
		for _, m := range svc.Methods {
			referencedTypes[string(m.Input.Desc.FullName())] = true
			referencedTypes[string(m.Output.Desc.FullName())] = true
		}
	}

	for _, msg := range file.Messages {
		if msg.Desc.IsMapEntry() {
			continue
		}
		builtMsg := buildMessage(msg)
		doc.Messages = append(doc.Messages, builtMsg)
		// Collect referenced types from fields
		collectReferencedTypes(msg, referencedTypes)
	}

	for _, enum := range file.Enums {
		doc.Enums = append(doc.Enums, buildEnum(enum))
	}

	// Second pass: recursively find and build imported messages
	if plugin != nil {
		// Keep processing until no new types are found
		for {
			newTypesFound := false
			for typeName := range referencedTypes {
				if !localTypes[typeName] && !processedImports[typeName] {
					// This is an imported type, try to find it
					importedMsg := findImportedMessage(typeName, plugin)
					if importedMsg != nil {
						doc.ImportedMessages = append(doc.ImportedMessages, *importedMsg)
						processedImports[typeName] = true
						// Collect types referenced by this imported message
						collectReferencedTypesFromMessage(importedMsg, referencedTypes)
						newTypesFound = true
					} else {
						// Mark as processed even if not found to avoid infinite loop
						processedImports[typeName] = true
					}
				}
			}
			if !newTypesFound {
				break
			}
		}
	}

	return doc
}

// collectReferencedTypesFromMessage collects referenced types from an already-built Message
func collectReferencedTypesFromMessage(msg *Message, referencedTypes map[string]bool) {
	for _, f := range msg.Fields {
		if f.TypeRef != nil {
			referencedTypes[f.TypeRef.FullName] = true
		}
		if f.MapValue != nil && f.MapValue.TypeRef != nil {
			referencedTypes[f.MapValue.TypeRef.FullName] = true
		}
	}
	for _, o := range msg.Oneofs {
		for _, f := range o.Fields {
			if f.TypeRef != nil {
				referencedTypes[f.TypeRef.FullName] = true
			}
		}
	}
	for _, nested := range msg.Nested {
		collectReferencedTypesFromMessage(&nested, referencedTypes)
	}
}

// collectLocalTypes recursively collects all locally defined message types
func collectLocalTypes(msg *protogen.Message, localTypes map[string]bool) {
	localTypes[string(msg.Desc.FullName())] = true
	for _, nested := range msg.Messages {
		collectLocalTypes(nested, localTypes)
	}
}

// collectReferencedTypes recursively collects all referenced message types from fields
func collectReferencedTypes(msg *protogen.Message, referencedTypes map[string]bool) {
	for _, f := range msg.Fields {
		if f.Message != nil {
			referencedTypes[string(f.Message.Desc.FullName())] = true
		}
	}
	for _, nested := range msg.Messages {
		if !nested.Desc.IsMapEntry() {
			collectReferencedTypes(nested, referencedTypes)
		}
	}
}

// findImportedMessage finds a message in imported files and builds a minimal representation
func findImportedMessage(fullName string, plugin *protogen.Plugin) *Message {
	for _, f := range plugin.Files {
		msg := findMessageInFile(fullName, f.Messages)
		if msg != nil {
			return buildImportedMessage(msg)
		}
	}
	return nil
}

// findMessageInFile recursively searches for a message by full name
func findMessageInFile(fullName string, messages []*protogen.Message) *protogen.Message {
	for _, msg := range messages {
		if string(msg.Desc.FullName()) == fullName {
			return msg
		}
		// Check nested messages
		found := findMessageInFile(fullName, msg.Messages)
		if found != nil {
			return found
		}
	}
	return nil
}

// buildImportedMessage builds a simplified message for imported types (no validation parsing)
func buildImportedMessage(msg *protogen.Message) *Message {
	m := &Message{
		Name:        string(msg.Desc.Name()),
		FullName:    string(msg.Desc.FullName()),
		Description: cleanComment(msg.Comments.Leading.String()),
	}

	for _, f := range msg.Fields {
		if f.Desc.ContainingOneof() != nil && !f.Desc.ContainingOneof().IsSynthetic() {
			continue // Skip oneof fields, they'll be in oneofs
		}
		m.Fields = append(m.Fields, buildImportedField(f))
	}

	// Build oneofs
	oneofFields := make(map[string][]Field)
	for _, f := range msg.Fields {
		if f.Desc.ContainingOneof() != nil && !f.Desc.ContainingOneof().IsSynthetic() {
			oneofName := string(f.Desc.ContainingOneof().Name())
			oneofFields[oneofName] = append(oneofFields[oneofName], buildImportedField(f))
		}
	}
	for _, oneof := range msg.Oneofs {
		if oneof.Desc.IsSynthetic() {
			continue
		}
		name := string(oneof.Desc.Name())
		if fields, ok := oneofFields[name]; ok {
			m.Oneofs = append(m.Oneofs, OneofGroup{
				Name:   name,
				Fields: fields,
			})
		}
	}

	return m
}

// buildImportedField builds a simplified field for imported types
func buildImportedField(f *protogen.Field) Field {
	field := Field{
		Name:        string(f.Desc.Name()),
		Number:      int32(f.Desc.Number()),
		Type:        fieldTypeName(f),
		Label:       fieldLabel(f),
		Description: cleanComment(f.Comments.Leading.String()),
		JSONName:    f.Desc.JSONName(),
	}

	// Add type reference for message/enum types
	if f.Message != nil && !f.Desc.IsMap() {
		field.TypeRef = &TypeRef{
			Name:     string(f.Message.Desc.Name()),
			FullName: string(f.Message.Desc.FullName()),
		}
	} else if f.Enum != nil {
		field.TypeRef = &TypeRef{
			Name:     string(f.Enum.Desc.Name()),
			FullName: string(f.Enum.Desc.FullName()),
		}
	}

	// Handle map fields
	if f.Desc.IsMap() {
		field.MapKey = &Field{
			Name: "key",
			Type: f.Message.Fields[0].Desc.Kind().String(),
		}
		field.MapValue = &Field{
			Name: "value",
			Type: f.Message.Fields[1].Desc.Kind().String(),
		}
		if f.Message.Fields[1].Message != nil {
			field.MapValue.TypeRef = &TypeRef{
				Name:     string(f.Message.Fields[1].Message.Desc.Name()),
				FullName: string(f.Message.Fields[1].Message.Desc.FullName()),
			}
		}
	}

	return field
}

func buildService(svc *protogen.Service) Service {
	s := Service{
		Name:        string(svc.Desc.Name()),
		FullName:    string(svc.Desc.FullName()),
		Description: cleanComment(svc.Comments.Leading.String()),
		Deprecated:  isServiceDeprecated(svc),
	}

	for _, m := range svc.Methods {
		s.Methods = append(s.Methods, buildMethod(m))
	}

	return s
}

func buildMethod(m *protogen.Method) Method {
	method := Method{
		Name:        string(m.Desc.Name()),
		Description: cleanComment(m.Comments.Leading.String()),
		Deprecated:  isMethodDeprecated(m),
		Input: TypeRef{
			Name:      string(m.Input.Desc.Name()),
			FullName:  string(m.Input.Desc.FullName()),
			Streaming: m.Desc.IsStreamingClient(),
		},
		Output: TypeRef{
			Name:      string(m.Output.Desc.Name()),
			FullName:  string(m.Output.Desc.FullName()),
			Streaming: m.Desc.IsStreamingServer(),
		},
	}

	// Extract HTTP annotations (grpc-gateway)
	method.HTTP = extractHTTPRule(m)

	return method
}

// extractHTTPRule extracts google.api.http annotation from a method.
func extractHTTPRule(m *protogen.Method) *HTTPRule {
	opts := m.Desc.Options()
	if opts == nil {
		return nil
	}

	if !proto.HasExtension(opts, annotations.E_Http) {
		return nil
	}

	ext := proto.GetExtension(opts, annotations.E_Http)
	httpRule, ok := ext.(*annotations.HttpRule)
	if !ok || httpRule == nil {
		return nil
	}

	return buildHTTPRule(httpRule)
}

// buildHTTPRule converts google.api.HttpRule to our HTTPRule structure.
func buildHTTPRule(rule *annotations.HttpRule) *HTTPRule {
	if rule == nil {
		return nil
	}

	hr := &HTTPRule{
		Body:         rule.Body,
		ResponseBody: rule.ResponseBody,
	}

	// Extract HTTP method and pattern
	switch pattern := rule.Pattern.(type) {
	case *annotations.HttpRule_Get:
		hr.Method = "GET"
		hr.Pattern = pattern.Get
	case *annotations.HttpRule_Post:
		hr.Method = "POST"
		hr.Pattern = pattern.Post
	case *annotations.HttpRule_Put:
		hr.Method = "PUT"
		hr.Pattern = pattern.Put
	case *annotations.HttpRule_Delete:
		hr.Method = "DELETE"
		hr.Pattern = pattern.Delete
	case *annotations.HttpRule_Patch:
		hr.Method = "PATCH"
		hr.Pattern = pattern.Patch
	case *annotations.HttpRule_Custom:
		if pattern.Custom != nil {
			hr.Method = pattern.Custom.Kind
			hr.Pattern = pattern.Custom.Path
		}
	}

	// Extract path parameters from pattern
	hr.PathParams = extractPathParams(hr.Pattern)

	// Process additional bindings
	for _, additional := range rule.AdditionalBindings {
		if additionalRule := buildHTTPRule(additional); additionalRule != nil {
			hr.Additional = append(hr.Additional, additionalRule)
		}
	}

	return hr
}

// extractPathParams extracts parameter names from URL pattern like /v1/users/{user_id}/posts/{post_id}
func extractPathParams(pattern string) []string {
	var params []string
	inBrace := false
	var current strings.Builder

	for _, ch := range pattern {
		if ch == '{' {
			inBrace = true
			current.Reset()
		} else if ch == '}' {
			if inBrace {
				param := current.String()
				// Handle path parameters with = (e.g., {name=projects/*/locations/*})
				if idx := strings.Index(param, "="); idx != -1 {
					param = param[:idx]
				}
				params = append(params, param)
			}
			inBrace = false
		} else if inBrace {
			current.WriteRune(ch)
		}
	}

	return params
}

func buildMessage(msg *protogen.Message) Message {
	m := Message{
		Name:        string(msg.Desc.Name()),
		FullName:    string(msg.Desc.FullName()),
		Description: cleanComment(msg.Comments.Leading.String()),
		Deprecated:  isMessageDeprecated(msg),
		Reserved:    buildReservedMessage(msg),
	}

	// Track fields that belong to oneofs
	oneofFields := make(map[string][]Field)

	for _, f := range msg.Fields {
		field := buildField(f)

		// Check if field belongs to a oneof
		if f.Oneof != nil && !f.Oneof.Desc.IsSynthetic() {
			oneofName := string(f.Oneof.Desc.Name())
			field.Oneof = oneofName
			oneofFields[oneofName] = append(oneofFields[oneofName], field)
		} else {
			m.Fields = append(m.Fields, field)
		}
	}

	// Build oneof groups
	for _, oneof := range msg.Oneofs {
		if oneof.Desc.IsSynthetic() {
			continue
		}
		name := string(oneof.Desc.Name())
		m.Oneofs = append(m.Oneofs, OneofGroup{
			Name:   name,
			Fields: oneofFields[name],
		})
	}

	// Nested messages
	for _, nested := range msg.Messages {
		if nested.Desc.IsMapEntry() {
			continue
		}
		m.Nested = append(m.Nested, buildMessage(nested))
	}

	// Nested enums
	for _, enum := range msg.Enums {
		m.Enums = append(m.Enums, buildEnum(enum))
	}

	return m
}

func buildField(f *protogen.Field) Field {
	field := Field{
		Name:        string(f.Desc.Name()),
		Number:      int32(f.Desc.Number()),
		Type:        fieldTypeName(f),
		Label:       fieldLabel(f),
		Description: cleanComment(f.Comments.Leading.String()),
		JSONName:    f.Desc.JSONName(),
		Deprecated:  isFieldDeprecated(f),
		Behaviors:   getFieldBehaviors(f),
		Validation:  getFieldValidation(f),
		Doc:         getDocAnnotation(f),
	}

	// Set type reference for message/enum types
	if f.Message != nil && !f.Desc.IsMap() {
		field.TypeRef = &TypeRef{
			Name:     string(f.Message.Desc.Name()),
			FullName: string(f.Message.Desc.FullName()),
		}
	} else if f.Enum != nil {
		field.TypeRef = &TypeRef{
			Name:     string(f.Enum.Desc.Name()),
			FullName: string(f.Enum.Desc.FullName()),
		}
	}

	// Handle map types
	if f.Desc.IsMap() {
		mapEntry := f.Message
		keyField := mapEntry.Fields[0]
		valueField := mapEntry.Fields[1]

		field.MapKey = &Field{
			Name: "key",
			Type: fieldKindName(keyField.Desc.Kind()),
		}
		field.MapValue = &Field{
			Name: "value",
			Type: fieldKindName(valueField.Desc.Kind()),
		}
		if valueField.Message != nil {
			field.MapValue.TypeRef = &TypeRef{
				Name:     string(valueField.Message.Desc.Name()),
				FullName: string(valueField.Message.Desc.FullName()),
			}
		} else if valueField.Enum != nil {
			field.MapValue.TypeRef = &TypeRef{
				Name:     string(valueField.Enum.Desc.Name()),
				FullName: string(valueField.Enum.Desc.FullName()),
			}
		}
	}

	return field
}

func fieldTypeName(f *protogen.Field) string {
	if f.Desc.IsMap() {
		return "map"
	}
	return fieldKindName(f.Desc.Kind())
}

func fieldKindName(k protoreflect.Kind) string {
	return k.String()
}

func fieldLabel(f *protogen.Field) string {
	if f.Desc.IsMap() {
		return ""
	}

	if f.Desc.IsList() {
		return "repeated"
	}

	// In proto3, only show "optional" if the field explicitly uses the optional keyword
	// (which enables presence tracking). Regular fields should have no label.
	if f.Desc.HasOptionalKeyword() {
		return "optional"
	}

	// Proto2 required fields
	if f.Desc.Cardinality() == protoreflect.Required {
		return "required"
	}

	return ""
}

func buildReservedMessage(msg *protogen.Message) *Reserved {
	desc := msg.Desc
	reserved := &Reserved{}

	// Reserved ranges
	for i := 0; i < desc.ReservedRanges().Len(); i++ {
		r := desc.ReservedRanges().Get(i)
		start := r[0]
		end := r[1] - 1 // protobuf ranges are exclusive at end
		if start == end {
			reserved.Numbers = append(reserved.Numbers, itoa(int(start)))
		} else {
			reserved.Numbers = append(reserved.Numbers, fmt.Sprintf("%d to %d", start, end))
		}
	}

	// Reserved names
	for i := 0; i < desc.ReservedNames().Len(); i++ {
		reserved.Names = append(reserved.Names, string(desc.ReservedNames().Get(i)))
	}

	if len(reserved.Numbers) == 0 && len(reserved.Names) == 0 {
		return nil
	}

	return reserved
}

func buildEnum(enum *protogen.Enum) Enum {
	e := Enum{
		Name:        string(enum.Desc.Name()),
		FullName:    string(enum.Desc.FullName()),
		Description: cleanComment(enum.Comments.Leading.String()),
		Deprecated:  isEnumDeprecated(enum),
		Reserved:    buildReservedEnum(enum),
	}

	for _, v := range enum.Values {
		e.Values = append(e.Values, EnumValue{
			Name:        string(v.Desc.Name()),
			Number:      int32(v.Desc.Number()),
			Description: cleanComment(v.Comments.Leading.String()),
			Deprecated:  isEnumValueDeprecated(v),
		})
	}

	return e
}

func buildReservedEnum(enum *protogen.Enum) *Reserved {
	desc := enum.Desc
	reserved := &Reserved{}

	// Reserved ranges
	for i := 0; i < desc.ReservedRanges().Len(); i++ {
		r := desc.ReservedRanges().Get(i)
		start := r[0]
		end := r[1] - 1
		if start == end {
			reserved.Numbers = append(reserved.Numbers, itoa(int(start)))
		} else {
			reserved.Numbers = append(reserved.Numbers, fmt.Sprintf("%d to %d", start, end))
		}
	}

	// Reserved names
	for i := 0; i < desc.ReservedNames().Len(); i++ {
		reserved.Names = append(reserved.Names, string(desc.ReservedNames().Get(i)))
	}

	if len(reserved.Numbers) == 0 && len(reserved.Names) == 0 {
		return nil
	}

	return reserved
}

// Deprecation helpers

func isServiceDeprecated(svc *protogen.Service) bool {
	opts := svc.Desc.Options().(*descriptorpb.ServiceOptions)
	return opts != nil && opts.GetDeprecated()
}

func isMethodDeprecated(m *protogen.Method) bool {
	opts := m.Desc.Options().(*descriptorpb.MethodOptions)
	return opts != nil && opts.GetDeprecated()
}

func isMessageDeprecated(msg *protogen.Message) bool {
	opts := msg.Desc.Options().(*descriptorpb.MessageOptions)
	return opts != nil && opts.GetDeprecated()
}

func isFieldDeprecated(f *protogen.Field) bool {
	opts := f.Desc.Options().(*descriptorpb.FieldOptions)
	return opts != nil && opts.GetDeprecated()
}

func isEnumDeprecated(enum *protogen.Enum) bool {
	opts := enum.Desc.Options().(*descriptorpb.EnumOptions)
	return opts != nil && opts.GetDeprecated()
}

func isEnumValueDeprecated(v *protogen.EnumValue) bool {
	opts := v.Desc.Options().(*descriptorpb.EnumValueOptions)
	return opts != nil && opts.GetDeprecated()
}

// getFieldBehaviors extracts google.api.field_behavior annotations.
func getFieldBehaviors(f *protogen.Field) []string {
	opts := f.Desc.Options()
	if opts == nil {
		return nil
	}

	if !proto.HasExtension(opts, annotations.E_FieldBehavior) {
		return nil
	}

	ext := proto.GetExtension(opts, annotations.E_FieldBehavior)
	behaviors, ok := ext.([]annotations.FieldBehavior)
	if !ok {
		return nil
	}

	var result []string
	for _, b := range behaviors {
		switch b {
		case annotations.FieldBehavior_REQUIRED:
			result = append(result, "REQUIRED")
		case annotations.FieldBehavior_OPTIONAL:
			result = append(result, "OPTIONAL")
		case annotations.FieldBehavior_OUTPUT_ONLY:
			result = append(result, "OUTPUT_ONLY")
		case annotations.FieldBehavior_INPUT_ONLY:
			result = append(result, "INPUT_ONLY")
		case annotations.FieldBehavior_IMMUTABLE:
			result = append(result, "IMMUTABLE")
		case annotations.FieldBehavior_UNORDERED_LIST:
			result = append(result, "UNORDERED_LIST")
		case annotations.FieldBehavior_NON_EMPTY_DEFAULT:
			result = append(result, "NON_EMPTY_DEFAULT")
		}
	}

	return result
}

// getFieldValidation extracts protoc-gen-validate constraints from a field.
func getFieldValidation(f *protogen.Field) *Validation {
	opts := f.Desc.Options()
	if opts == nil {
		return nil
	}

	if !proto.HasExtension(opts, validate.E_Rules) {
		return nil
	}

	ext := proto.GetExtension(opts, validate.E_Rules)
	rules, ok := ext.(*validate.FieldRules)
	if !ok || rules == nil {
		return nil
	}

	validation := &Validation{}
	var constraints []string

	// Extract type-specific constraints
	switch t := rules.Type.(type) {
	case *validate.FieldRules_String_:
		constraints = append(constraints, extractStringConstraints(t.String_)...)
	case *validate.FieldRules_Bytes:
		constraints = append(constraints, extractBytesConstraints(t.Bytes)...)
	case *validate.FieldRules_Int32:
		constraints = append(constraints, extractInt32Constraints(t.Int32)...)
	case *validate.FieldRules_Int64:
		constraints = append(constraints, extractInt64Constraints(t.Int64)...)
	case *validate.FieldRules_Uint32:
		constraints = append(constraints, extractUint32Constraints(t.Uint32)...)
	case *validate.FieldRules_Uint64:
		constraints = append(constraints, extractUint64Constraints(t.Uint64)...)
	case *validate.FieldRules_Sint32:
		constraints = append(constraints, extractSint32Constraints(t.Sint32)...)
	case *validate.FieldRules_Sint64:
		constraints = append(constraints, extractSint64Constraints(t.Sint64)...)
	case *validate.FieldRules_Fixed32:
		constraints = append(constraints, extractFixed32Constraints(t.Fixed32)...)
	case *validate.FieldRules_Fixed64:
		constraints = append(constraints, extractFixed64Constraints(t.Fixed64)...)
	case *validate.FieldRules_Sfixed32:
		constraints = append(constraints, extractSfixed32Constraints(t.Sfixed32)...)
	case *validate.FieldRules_Sfixed64:
		constraints = append(constraints, extractSfixed64Constraints(t.Sfixed64)...)
	case *validate.FieldRules_Float:
		constraints = append(constraints, extractFloatConstraints(t.Float)...)
	case *validate.FieldRules_Double:
		constraints = append(constraints, extractDoubleConstraints(t.Double)...)
	case *validate.FieldRules_Bool:
		constraints = append(constraints, extractBoolConstraints(t.Bool)...)
	case *validate.FieldRules_Enum:
		constraints = append(constraints, extractEnumConstraints(t.Enum)...)
	case *validate.FieldRules_Repeated:
		constraints = append(constraints, extractRepeatedConstraints(t.Repeated)...)
	case *validate.FieldRules_Map:
		constraints = append(constraints, extractMapConstraints(t.Map)...)
	case *validate.FieldRules_Timestamp:
		constraints = append(constraints, extractTimestampConstraints(t.Timestamp)...)
	case *validate.FieldRules_Duration:
		constraints = append(constraints, extractDurationConstraints(t.Duration)...)
	}

	// Check message rules for required
	if rules.GetMessage() != nil && rules.GetMessage().GetRequired() {
		validation.Required = true
	}
	if rules.GetMessage() != nil && rules.GetMessage().GetSkip() {
		constraints = append(constraints, "validation skipped")
	}

	if len(constraints) > 0 {
		validation.Constraints = constraints
	}

	if !validation.Required && len(validation.Constraints) == 0 {
		return nil
	}

	return validation
}

func extractStringConstraints(r *validate.StringRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be '%s'", *r.Const))
	}
	if r.Len != nil {
		constraints = append(constraints, fmt.Sprintf("length must be %d", *r.Len))
	}
	if r.MinLen != nil {
		constraints = append(constraints, fmt.Sprintf("min length: %d", *r.MinLen))
	}
	if r.MaxLen != nil {
		constraints = append(constraints, fmt.Sprintf("max length: %d", *r.MaxLen))
	}
	if r.LenBytes != nil {
		constraints = append(constraints, fmt.Sprintf("byte length must be %d", *r.LenBytes))
	}
	if r.MinBytes != nil {
		constraints = append(constraints, fmt.Sprintf("min bytes: %d", *r.MinBytes))
	}
	if r.MaxBytes != nil {
		constraints = append(constraints, fmt.Sprintf("max bytes: %d", *r.MaxBytes))
	}
	if r.Pattern != nil {
		constraints = append(constraints, fmt.Sprintf("pattern: %s", *r.Pattern))
	}
	if r.Prefix != nil {
		constraints = append(constraints, fmt.Sprintf("must start with '%s'", *r.Prefix))
	}
	if r.Suffix != nil {
		constraints = append(constraints, fmt.Sprintf("must end with '%s'", *r.Suffix))
	}
	if r.Contains != nil {
		constraints = append(constraints, fmt.Sprintf("must contain '%s'", *r.Contains))
	}
	if r.NotContains != nil {
		constraints = append(constraints, fmt.Sprintf("must not contain '%s'", *r.NotContains))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %s", strings.Join(r.In, ", ")))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %s", strings.Join(r.NotIn, ", ")))
	}

	// Well-known formats (booleans in old PGV)
	if r.GetEmail() {
		constraints = append(constraints, "must be a valid email")
	}
	if r.GetHostname() {
		constraints = append(constraints, "must be a valid hostname")
	}
	if r.GetIp() {
		constraints = append(constraints, "must be a valid IP address")
	}
	if r.GetIpv4() {
		constraints = append(constraints, "must be a valid IPv4 address")
	}
	if r.GetIpv6() {
		constraints = append(constraints, "must be a valid IPv6 address")
	}
	if r.GetUri() {
		constraints = append(constraints, "must be a valid URI")
	}
	if r.GetUriRef() {
		constraints = append(constraints, "must be a valid URI reference")
	}
	if r.GetAddress() {
		constraints = append(constraints, "must be a valid address (hostname or IP)")
	}
	if r.GetUuid() {
		constraints = append(constraints, "must be a valid UUID")
	}

	// WellKnownRegex
	if r.GetWellKnownRegex() != validate.KnownRegex_UNKNOWN {
		switch r.GetWellKnownRegex() {
		case validate.KnownRegex_HTTP_HEADER_NAME:
			constraints = append(constraints, "must be a valid HTTP header name")
		case validate.KnownRegex_HTTP_HEADER_VALUE:
			constraints = append(constraints, "must be a valid HTTP header value")
		}
	}

	return constraints
}

func extractBytesConstraints(r *validate.BytesRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, "must be a specific byte sequence")
	}
	if r.Len != nil {
		constraints = append(constraints, fmt.Sprintf("length must be %d bytes", *r.Len))
	}
	if r.MinLen != nil {
		constraints = append(constraints, fmt.Sprintf("min length: %d bytes", *r.MinLen))
	}
	if r.MaxLen != nil {
		constraints = append(constraints, fmt.Sprintf("max length: %d bytes", *r.MaxLen))
	}
	if r.Pattern != nil {
		constraints = append(constraints, fmt.Sprintf("pattern: %s", *r.Pattern))
	}
	if r.Prefix != nil {
		constraints = append(constraints, "must start with specific bytes")
	}
	if r.Suffix != nil {
		constraints = append(constraints, "must end with specific bytes")
	}
	if r.Contains != nil {
		constraints = append(constraints, "must contain specific bytes")
	}

	// Well-known formats
	if r.GetIp() {
		constraints = append(constraints, "must be a valid IP address")
	}
	if r.GetIpv4() {
		constraints = append(constraints, "must be a valid IPv4 address")
	}
	if r.GetIpv6() {
		constraints = append(constraints, "must be a valid IPv6 address")
	}

	return constraints
}

func extractInt32Constraints(r *validate.Int32Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractInt64Constraints(r *validate.Int64Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractUint32Constraints(r *validate.UInt32Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractUint64Constraints(r *validate.UInt64Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractSint32Constraints(r *validate.SInt32Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractSint64Constraints(r *validate.SInt64Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractFixed32Constraints(r *validate.Fixed32Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractFixed64Constraints(r *validate.Fixed64Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractSfixed32Constraints(r *validate.SFixed32Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractSfixed64Constraints(r *validate.SFixed64Rules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %d", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %d", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %d", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %d", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractFloatConstraints(r *validate.FloatRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %g", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %g", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %g", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %g", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %g", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractDoubleConstraints(r *validate.DoubleRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %g", *r.Const))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %g", *r.Lt))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %g", *r.Lte))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %g", *r.Gt))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %g", *r.Gte))
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractBoolConstraints(r *validate.BoolRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %t", *r.Const))
	}

	return constraints
}

func extractEnumConstraints(r *validate.EnumRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %d", *r.Const))
	}
	if r.DefinedOnly != nil && *r.DefinedOnly {
		constraints = append(constraints, "must be a defined enum value")
	}
	if len(r.In) > 0 {
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", r.In))
	}
	if len(r.NotIn) > 0 {
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", r.NotIn))
	}

	return constraints
}

func extractRepeatedConstraints(r *validate.RepeatedRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.MinItems != nil {
		constraints = append(constraints, fmt.Sprintf("min items: %d", *r.MinItems))
	}
	if r.MaxItems != nil {
		constraints = append(constraints, fmt.Sprintf("max items: %d", *r.MaxItems))
	}
	if r.Unique != nil && *r.Unique {
		constraints = append(constraints, "items must be unique")
	}

	return constraints
}

func extractMapConstraints(r *validate.MapRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.MinPairs != nil {
		constraints = append(constraints, fmt.Sprintf("min pairs: %d", *r.MinPairs))
	}
	if r.MaxPairs != nil {
		constraints = append(constraints, fmt.Sprintf("max pairs: %d", *r.MaxPairs))
	}

	return constraints
}

func extractTimestampConstraints(r *validate.TimestampRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %v", r.Const.AsTime()))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be before %v", r.Lt.AsTime()))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be at or before %v", r.Lte.AsTime()))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be after %v", r.Gt.AsTime()))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be at or after %v", r.Gte.AsTime()))
	}
	if r.LtNow != nil && *r.LtNow {
		constraints = append(constraints, "must be in the past")
	}
	if r.GtNow != nil && *r.GtNow {
		constraints = append(constraints, "must be in the future")
	}
	if r.Within != nil {
		constraints = append(constraints, fmt.Sprintf("must be within %v of now", r.Within.AsDuration()))
	}

	return constraints
}

func extractDurationConstraints(r *validate.DurationRules) []string {
	if r == nil {
		return nil
	}

	var constraints []string

	if r.Const != nil {
		constraints = append(constraints, fmt.Sprintf("must be %v", r.Const.AsDuration()))
	}
	if r.Lt != nil {
		constraints = append(constraints, fmt.Sprintf("must be < %v", r.Lt.AsDuration()))
	}
	if r.Lte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≤ %v", r.Lte.AsDuration()))
	}
	if r.Gt != nil {
		constraints = append(constraints, fmt.Sprintf("must be > %v", r.Gt.AsDuration()))
	}
	if r.Gte != nil {
		constraints = append(constraints, fmt.Sprintf("must be ≥ %v", r.Gte.AsDuration()))
	}
	if len(r.In) > 0 {
		var durations []string
		for _, d := range r.In {
			durations = append(durations, d.AsDuration().String())
		}
		constraints = append(constraints, fmt.Sprintf("must be one of: %v", durations))
	}
	if len(r.NotIn) > 0 {
		var durations []string
		for _, d := range r.NotIn {
			durations = append(durations, d.AsDuration().String())
		}
		constraints = append(constraints, fmt.Sprintf("must not be one of: %v", durations))
	}

	return constraints
}

// itoa converts int to string without importing strconv.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}

	neg := i < 0
	if neg {
		i = -i
	}

	var buf [20]byte
	pos := len(buf)

	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}

	if neg {
		pos--
		buf[pos] = '-'
	}

	return string(buf[pos:])
}

// cleanComment removes leading slashes and spaces from proto comments.
// Preserves newlines for Markdown parsing.
// getDocAnnotation extracts doc.v1.field annotations from a field.
func getDocAnnotation(f *protogen.Field) *DocAnnotation {
	opts := f.Desc.Options()
	if opts == nil {
		return nil
	}

	if !proto.HasExtension(opts, docv1.E_Field) {
		return nil
	}

	ext := proto.GetExtension(opts, docv1.E_Field)
	fieldOpts, ok := ext.(*docv1.FieldOptions)
	if !ok || fieldOpts == nil {
		return nil
	}

	doc := &DocAnnotation{
		Required:   fieldOpts.Required,
		OutputOnly: fieldOpts.OutputOnly,
		Immutable:  fieldOpts.Immutable,
		Pattern:    fieldOpts.Pattern,
		Example:    fieldOpts.Example,
	}

	// Extract format
	switch f := fieldOpts.FormatSpec.(type) {
	case *docv1.FieldOptions_Format:
		if f.Format != docv1.Format_FORMAT_UNSPECIFIED {
			doc.Format = formatToString(f.Format)
		}
	case *docv1.FieldOptions_CustomFormat:
		doc.Format = f.CustomFormat
	}

	// Extract numeric constraints
	if fieldOpts.Min != nil {
		min := *fieldOpts.Min
		doc.Min = &min
	}
	if fieldOpts.Max != nil {
		max := *fieldOpts.Max
		doc.Max = &max
	}
	if fieldOpts.MinLength != nil {
		minLen := *fieldOpts.MinLength
		doc.MinLength = &minLen
	}
	if fieldOpts.MaxLength != nil {
		maxLen := *fieldOpts.MaxLength
		doc.MaxLength = &maxLen
	}

	// Return nil if nothing is set
	if !doc.Required && !doc.OutputOnly && !doc.Immutable &&
		doc.Format == "" && doc.Example == "" && doc.Pattern == "" &&
		doc.Min == nil && doc.Max == nil && doc.MinLength == nil && doc.MaxLength == nil {
		return nil
	}

	return doc
}

// formatToString converts a doc.v1.Format enum to a human-readable string.
func formatToString(f docv1.Format) string {
	switch f {
	case docv1.Format_FORMAT_UUID:
		return "uuid"
	case docv1.Format_FORMAT_EMAIL:
		return "email"
	case docv1.Format_FORMAT_URI:
		return "uri"
	case docv1.Format_FORMAT_HOSTNAME:
		return "hostname"
	case docv1.Format_FORMAT_SLUG:
		return "slug"
	case docv1.Format_FORMAT_DATE:
		return "date"
	case docv1.Format_FORMAT_DATE_TIME:
		return "date-time"
	case docv1.Format_FORMAT_TIME:
		return "time"
	case docv1.Format_FORMAT_DURATION:
		return "duration"
	case docv1.Format_FORMAT_IPV4:
		return "ipv4"
	case docv1.Format_FORMAT_IPV6:
		return "ipv6"
	case docv1.Format_FORMAT_MAC:
		return "mac"
	case docv1.Format_FORMAT_CIDR:
		return "cidr"
	case docv1.Format_FORMAT_PHONE:
		return "phone"
	case docv1.Format_FORMAT_CREDIT_CARD:
		return "credit-card"
	case docv1.Format_FORMAT_IBAN:
		return "iban"
	case docv1.Format_FORMAT_BIC:
		return "bic"
	case docv1.Format_FORMAT_BYTE:
		return "byte"
	case docv1.Format_FORMAT_HEX:
		return "hex"
	default:
		return ""
	}
}

func cleanComment(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	lines := strings.Split(s, "\n")
	var cleaned []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "//")
		line = strings.TrimPrefix(line, "/*")
		line = strings.TrimSuffix(line, "*/")
		line = strings.TrimSpace(line)
		cleaned = append(cleaned, line)
	}

	// Preserve newlines for Markdown parsing
	return strings.Join(cleaned, "\n")
}
