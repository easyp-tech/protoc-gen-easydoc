// Package renderer provides documentation rendering capabilities.
package renderer

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// RenderMarkdown writes the documentation to the writer as Markdown.
func RenderMarkdown(w io.Writer, doc *Documentation) error {
	r := &markdownRenderer{
		doc:        doc,
		knownTypes: make(map[string]string),
	}
	r.collectTypes()
	return r.render(w)
}

type markdownRenderer struct {
	doc        *Documentation
	knownTypes map[string]string // fullName -> anchor
}

func (r *markdownRenderer) collectTypes() {
	for _, m := range r.doc.Messages {
		r.collectMessageTypes(m)
	}
	for _, e := range r.doc.Enums {
		r.knownTypes[e.FullName] = r.makeAnchor(e.FullName)
	}
	// Collect imported messages
	for _, m := range r.doc.ImportedMessages {
		r.collectMessageTypes(m)
	}
}

func (r *markdownRenderer) collectMessageTypes(m Message) {
	r.knownTypes[m.FullName] = r.makeAnchor(m.FullName)
	for _, nested := range m.Nested {
		r.collectMessageTypes(nested)
	}
	for _, e := range m.Enums {
		r.knownTypes[e.FullName] = r.makeAnchor(e.FullName)
	}
}

func (r *markdownRenderer) makeAnchor(name string) string {
	anchor := strings.ReplaceAll(name, ".", "-")
	anchor = strings.ReplaceAll(anchor, "/", "-")
	anchor = strings.ReplaceAll(anchor, "_", "-")
	return strings.ToLower(anchor)
}

func (r *markdownRenderer) render(w io.Writer) error {
	// File header
	fmt.Fprintf(w, "# Protocol Documentation\n")
	fmt.Fprintf(w, "<a name=\"top\"></a>\n\n")

	// Table of Contents
	r.renderTOC(w)

	// File section
	r.renderFileHeader(w)

	// Render services first (API-focused)
	for _, s := range r.doc.Services {
		r.renderService(w, s)
	}

	// Render messages
	for _, m := range r.doc.Messages {
		r.renderMessage(w, m)
	}

	// Render enums
	for _, e := range r.doc.Enums {
		r.renderEnum(w, e)
	}

	return nil
}

func (r *markdownRenderer) renderTOC(w io.Writer) {
	fmt.Fprintf(w, "## Table of Contents\n\n")

	// File entry
	fileAnchor := r.makeAnchor(r.doc.File)
	fmt.Fprintf(w, "- [%s](#%s)\n", r.doc.File, fileAnchor)

	// Services
	if len(r.doc.Services) > 0 {
		fmt.Fprintf(w, "  - **Services**\n")
		for _, s := range r.doc.Services {
			anchor := r.makeAnchor(s.FullName)
			fmt.Fprintf(w, "    - [%s](#%s)\n", s.Name, anchor)
		}
	}

	// Messages
	if len(r.doc.Messages) > 0 {
		fmt.Fprintf(w, "  - **Messages**\n")
		for _, m := range r.doc.Messages {
			r.renderTOCMessage(w, m, 2)
		}
	}

	// Enums
	if len(r.doc.Enums) > 0 {
		fmt.Fprintf(w, "  - **Enums**\n")
		for _, e := range r.doc.Enums {
			anchor := r.makeAnchor(e.FullName)
			fmt.Fprintf(w, "    - [%s](#%s)\n", e.Name, anchor)
		}
	}

	fmt.Fprintf(w, "\n")
}

func (r *markdownRenderer) renderTOCMessage(w io.Writer, m Message, depth int) {
	indent := strings.Repeat("  ", depth)
	anchor := r.makeAnchor(m.FullName)
	fmt.Fprintf(w, "%s- [%s](#%s)\n", indent, m.Name, anchor)

	// Nested messages
	for _, nested := range m.Nested {
		r.renderTOCMessage(w, nested, depth+1)
	}

	// Nested enums
	for _, e := range m.Enums {
		nestedIndent := strings.Repeat("  ", depth+1)
		enumAnchor := r.makeAnchor(e.FullName)
		fmt.Fprintf(w, "%s- [%s](#%s)\n", nestedIndent, e.Name, enumAnchor)
	}
}

func (r *markdownRenderer) renderFileHeader(w io.Writer) {
	anchor := r.makeAnchor(r.doc.File)
	fmt.Fprintf(w, "<a name=\"%s\"></a>\n", anchor)
	fmt.Fprintf(w, "<p align=\"right\"><a href=\"#top\">Top</a></p>\n\n")

	fmt.Fprintf(w, "## %s\n\n", r.doc.File)
	fmt.Fprintf(w, "**Package:** `%s`\n\n", r.doc.Package)
}

func (r *markdownRenderer) renderService(w io.Writer, s Service) {
	anchor := r.makeAnchor(s.FullName)
	fmt.Fprintf(w, "<a name=\"%s\"></a>\n\n", anchor)
	fmt.Fprintf(w, "## %s\n", s.Name)

	if s.Deprecated {
		fmt.Fprintf(w, "\n> ⚠️ **Deprecated:** This service is deprecated.\n")
	}

	if s.Description != "" {
		fmt.Fprintf(w, "\n%s\n", s.Description)
	}

	fmt.Fprintf(w, "\n")

	// Methods summary table
	if len(s.Methods) > 0 {
		fmt.Fprintf(w, "### Methods Overview\n\n")
		fmt.Fprintf(w, "| Method | Type | HTTP | Description |\n")
		fmt.Fprintf(w, "| ------ | ---- | ---- | ----------- |\n")

		for _, m := range s.Methods {
			desc := truncateString(strings.ReplaceAll(m.Description, "\n", " "), 60)
			if m.Deprecated {
				desc = "~~" + desc + "~~"
			}

			methodType := r.getMethodType(m)
			httpInfo := r.getHTTPInfo(m)

			fmt.Fprintf(w, "| [%s](#%s) | %s | %s | %s |\n",
				m.Name,
				r.makeAnchor(s.FullName+"."+m.Name),
				methodType,
				httpInfo,
				desc,
			)
		}
		fmt.Fprintf(w, "\n")

		// Detailed method documentation
		for _, m := range s.Methods {
			r.renderMethod(w, s, m)
		}
	}
}

func (r *markdownRenderer) getMethodType(m Method) string {
	if m.Input.Streaming && m.Output.Streaming {
		return "🔄 Bidi Stream"
	} else if m.Output.Streaming {
		return "⬇️ Server Stream"
	} else if m.Input.Streaming {
		return "⬆️ Client Stream"
	}
	return "➡️ Unary"
}

func (r *markdownRenderer) getHTTPInfo(m Method) string {
	if m.HTTP == nil {
		return "—"
	}
	return fmt.Sprintf("`%s %s`", m.HTTP.Method, m.HTTP.Pattern)
}

func (r *markdownRenderer) renderMethod(w io.Writer, s Service, m Method) {
	anchor := r.makeAnchor(s.FullName + "." + m.Name)
	fmt.Fprintf(w, "<a name=\"%s\"></a>\n\n", anchor)
	fmt.Fprintf(w, "### %s\n", m.Name)

	if m.Deprecated {
		fmt.Fprintf(w, "\n> ⚠️ **Deprecated:** This method is deprecated.\n")
	}

	// Method signature
	inputType := r.typeLink(m.Input.FullName, m.Input.Name)
	outputType := r.typeLink(m.Output.FullName, m.Output.Name)

	if m.Input.Streaming {
		inputType = "stream " + inputType
	}
	if m.Output.Streaming {
		outputType = "stream " + outputType
	}

	fmt.Fprintf(w, "\n```protobuf\nrpc %s(%s) returns (%s)\n```\n", m.Name, inputType, outputType)

	if m.Description != "" {
		fmt.Fprintf(w, "\n%s\n", m.Description)
	}

	// HTTP endpoint info
	if m.HTTP != nil {
		r.renderHTTPInfo(w, m)
	}

	// Streaming info
	if m.Input.Streaming || m.Output.Streaming {
		r.renderStreamingInfo(w, m)
	}

	// Request/Response examples
	r.renderMethodExamples(w, m)

	fmt.Fprintf(w, "\n---\n\n")
}

func (r *markdownRenderer) renderHTTPInfo(w io.Writer, m Method) {
	fmt.Fprintf(w, "\n#### HTTP Endpoint\n\n")
	fmt.Fprintf(w, "```\n%s %s\n```\n", m.HTTP.Method, m.HTTP.Pattern)

	if m.HTTP.Body != "" && m.HTTP.Body != "*" {
		fmt.Fprintf(w, "\n**Body:** `%s`\n", m.HTTP.Body)
	}

	if m.HTTP.ResponseBody != "" {
		fmt.Fprintf(w, "\n**Response Body:** `%s`\n", m.HTTP.ResponseBody)
	}

	if len(m.HTTP.PathParams) > 0 {
		fmt.Fprintf(w, "\n**Path Parameters:**\n")
		for _, p := range m.HTTP.PathParams {
			fmt.Fprintf(w, "- `%s`\n", p)
		}
	}

	if len(m.HTTP.Additional) > 0 {
		fmt.Fprintf(w, "\n**Additional Bindings:**\n")
		for _, add := range m.HTTP.Additional {
			fmt.Fprintf(w, "- `%s %s`", add.Method, add.Pattern)
			if add.Body != "" && add.Body != "*" {
				fmt.Fprintf(w, " (body: `%s`)", add.Body)
			}
			fmt.Fprintf(w, "\n")
		}
	}
}

func (r *markdownRenderer) renderStreamingInfo(w io.Writer, m Method) {
	fmt.Fprintf(w, "\n#### Streaming\n\n")

	if m.Input.Streaming && m.Output.Streaming {
		fmt.Fprintf(w, "🔄 **Bidirectional Streaming** — Client and server can send messages independently.\n")
		fmt.Fprintf(w, "\n> Requires WebSocket or HTTP/2 connection.\n")
	} else if m.Output.Streaming {
		fmt.Fprintf(w, "⬇️ **Server Streaming** — Server sends multiple responses to a single request.\n")
		fmt.Fprintf(w, "\n> Requires Server-Sent Events (SSE) or HTTP/2 connection.\n")
	} else if m.Input.Streaming {
		fmt.Fprintf(w, "⬆️ **Client Streaming** — Client sends multiple requests, server responds once.\n")
		fmt.Fprintf(w, "\n> Requires WebSocket or HTTP/2 connection.\n")
	}
}

func (r *markdownRenderer) renderMethodExamples(w io.Writer, m Method) {
	// Request example
	inputMsg := r.findMessage(m.Input.FullName)
	if inputMsg != nil && (len(inputMsg.Fields) > 0 || len(inputMsg.Oneofs) > 0) {
		fmt.Fprintf(w, "\n#### Request Example\n\n")

		// For HTTP methods, exclude path params from body
		var exclude []string
		if m.HTTP != nil {
			exclude = m.HTTP.PathParams
		}

		example := r.generateMessageExample(inputMsg, exclude, 0)
		if m.Input.Streaming {
			fmt.Fprintf(w, "```json\n// Sent multiple times\n%s\n```\n", example)
		} else {
			fmt.Fprintf(w, "```json\n%s\n```\n", example)
		}
	}

	// Response example
	outputMsg := r.findMessage(m.Output.FullName)
	if outputMsg != nil && (len(outputMsg.Fields) > 0 || len(outputMsg.Oneofs) > 0) {
		fmt.Fprintf(w, "\n#### Response Example\n\n")

		example := r.generateMessageExample(outputMsg, nil, 0)
		if m.Output.Streaming {
			fmt.Fprintf(w, "```json\n// Received multiple times\n%s\n```\n", example)
		} else {
			fmt.Fprintf(w, "```json\n%s\n```\n", example)
		}
	}
}

func (r *markdownRenderer) renderMessage(w io.Writer, m Message) {
	anchor := r.makeAnchor(m.FullName)
	fmt.Fprintf(w, "<a name=\"%s\"></a>\n\n", anchor)
	fmt.Fprintf(w, "### %s\n", m.Name)

	if m.Deprecated {
		fmt.Fprintf(w, "\n> ⚠️ **Deprecated:** This message is deprecated.\n")
	}

	if m.Description != "" {
		fmt.Fprintf(w, "\n%s\n", m.Description)
	}

	fmt.Fprintf(w, "\n")

	// Regular fields (non-oneof)
	if len(m.Fields) > 0 {
		fmt.Fprintf(w, "| Field | Type | Label | Description |\n")
		fmt.Fprintf(w, "| ----- | ---- | ----- | ----------- |\n")

		for _, f := range m.Fields {
			r.renderField(w, f)
		}
		fmt.Fprintf(w, "\n")
	}

	// Oneof groups
	for _, o := range m.Oneofs {
		r.renderOneofGroup(w, o)
	}

	// Reserved info
	r.renderReserved(w, m.Reserved)

	// JSON Example
	if len(m.Fields) > 0 || len(m.Oneofs) > 0 {
		example := r.generateMessageExample(&m, nil, 0)
		fmt.Fprintf(w, "<details>\n<summary>JSON Example</summary>\n\n```json\n%s\n```\n\n</details>\n\n", example)
	}

	// Render nested enums first
	for _, e := range m.Enums {
		r.renderEnum(w, e)
	}

	// Render nested messages
	for _, nested := range m.Nested {
		r.renderMessage(w, nested)
	}
}

func (r *markdownRenderer) renderField(w io.Writer, f Field) {
	desc := r.buildFieldDescription(f)

	typeName := r.fieldTypeLink(f)
	label := f.Label
	if label == "" {
		label = "optional"
	}

	fmt.Fprintf(w, "| %s | %s | %s | %s |\n",
		f.Name,
		typeName,
		label,
		desc,
	)
}

func (r *markdownRenderer) buildFieldDescription(f Field) string {
	var parts []string

	// Behaviors and doc annotations
	var badges []string

	// Field behaviors (google.api.field_behavior)
	for _, b := range f.Behaviors {
		switch b {
		case "REQUIRED":
			badges = append(badges, "**Required**")
		case "OUTPUT_ONLY":
			badges = append(badges, "`Output Only`")
		case "INPUT_ONLY":
			badges = append(badges, "`Input Only`")
		case "IMMUTABLE":
			badges = append(badges, "`Immutable`")
		}
	}

	// doc.v1 annotations
	if f.Doc != nil {
		if f.Doc.Required && !contains(badges, "**Required**") {
			badges = append(badges, "**Required**")
		}
		if f.Doc.OutputOnly && !contains(badges, "`Output Only`") {
			badges = append(badges, "`Output Only`")
		}
		if f.Doc.Immutable && !contains(badges, "`Immutable`") {
			badges = append(badges, "`Immutable`")
		}
		if f.Doc.Format != "" {
			badges = append(badges, fmt.Sprintf("`%s`", f.Doc.Format))
		}
	}

	if len(badges) > 0 {
		parts = append(parts, strings.Join(badges, " "))
	}

	// Deprecated
	if f.Deprecated {
		parts = append(parts, "~~Deprecated~~")
	}

	// Description
	desc := strings.ReplaceAll(f.Description, "\n", " ")
	if desc != "" {
		parts = append(parts, desc)
	}

	// Validation constraints
	if f.Validation != nil && len(f.Validation.Constraints) > 0 {
		constraints := strings.Join(f.Validation.Constraints, ", ")
		parts = append(parts, fmt.Sprintf("*Constraints: %s*", constraints))
	}

	// doc.v1 constraints
	if f.Doc != nil {
		var docConstraints []string
		if f.Doc.Min != nil {
			docConstraints = append(docConstraints, fmt.Sprintf("min: %v", *f.Doc.Min))
		}
		if f.Doc.Max != nil {
			docConstraints = append(docConstraints, fmt.Sprintf("max: %v", *f.Doc.Max))
		}
		if f.Doc.MinLength != nil {
			docConstraints = append(docConstraints, fmt.Sprintf("min_length: %d", *f.Doc.MinLength))
		}
		if f.Doc.MaxLength != nil {
			docConstraints = append(docConstraints, fmt.Sprintf("max_length: %d", *f.Doc.MaxLength))
		}
		if f.Doc.Pattern != "" {
			docConstraints = append(docConstraints, fmt.Sprintf("pattern: `%s`", f.Doc.Pattern))
		}
		if len(docConstraints) > 0 {
			parts = append(parts, fmt.Sprintf("*%s*", strings.Join(docConstraints, ", ")))
		}
	}

	// Example
	if f.Doc != nil && f.Doc.Example != "" {
		parts = append(parts, fmt.Sprintf("Example: `%s`", f.Doc.Example))
	}

	return strings.Join(parts, " ")
}

func (r *markdownRenderer) renderOneofGroup(w io.Writer, o OneofGroup) {
	fmt.Fprintf(w, "\n**oneof `%s`** — *only one of the following can be set:*\n\n", o.Name)
	fmt.Fprintf(w, "| Field | Type | Description |\n")
	fmt.Fprintf(w, "| ----- | ---- | ----------- |\n")

	for _, f := range o.Fields {
		desc := r.buildFieldDescription(f)
		typeName := r.fieldTypeLink(f)
		fmt.Fprintf(w, "| %s | %s | %s |\n", f.Name, typeName, desc)
	}
	fmt.Fprintf(w, "\n")
}

func (r *markdownRenderer) renderReserved(w io.Writer, reserved *Reserved) {
	if reserved == nil {
		return
	}

	var parts []string
	for _, n := range reserved.Numbers {
		parts = append(parts, n)
	}
	for _, name := range reserved.Names {
		parts = append(parts, fmt.Sprintf("`%s`", name))
	}

	if len(parts) > 0 {
		fmt.Fprintf(w, "> ⚠️ **Reserved:** %s\n\n", strings.Join(parts, ", "))
	}
}

func (r *markdownRenderer) renderEnum(w io.Writer, e Enum) {
	anchor := r.makeAnchor(e.FullName)
	fmt.Fprintf(w, "<a name=\"%s\"></a>\n\n", anchor)
	fmt.Fprintf(w, "### %s\n", e.Name)

	if e.Deprecated {
		fmt.Fprintf(w, "\n> ⚠️ **Deprecated:** This enum is deprecated.\n")
	}

	if e.Description != "" {
		fmt.Fprintf(w, "\n%s\n", e.Description)
	}

	fmt.Fprintf(w, "\n")

	if len(e.Values) > 0 {
		fmt.Fprintf(w, "| Name | Number | Description |\n")
		fmt.Fprintf(w, "| ---- | ------ | ----------- |\n")

		for _, v := range e.Values {
			desc := strings.ReplaceAll(v.Description, "\n", " ")
			if v.Deprecated {
				desc = "~~Deprecated~~ " + desc
			}

			fmt.Fprintf(w, "| `%s` | %d | %s |\n",
				v.Name,
				v.Number,
				desc,
			)
		}
		fmt.Fprintf(w, "\n")
	}

	// Reserved info
	r.renderReserved(w, e.Reserved)
}

func (r *markdownRenderer) fieldTypeLink(f Field) string {
	if f.MapKey != nil && f.MapValue != nil {
		keyType := f.MapKey.Type
		valueType := f.MapValue.Type

		// Link value type if it's a known type
		if f.MapValue.TypeRef != nil {
			if anchor, ok := r.knownTypes[f.MapValue.TypeRef.FullName]; ok {
				valueType = fmt.Sprintf("[%s](#%s)", f.MapValue.TypeRef.Name, anchor)
			} else {
				valueType = f.MapValue.TypeRef.Name
			}
		}
		return fmt.Sprintf("map<%s, %s>", keyType, valueType)
	}

	if f.TypeRef != nil {
		if anchor, ok := r.knownTypes[f.TypeRef.FullName]; ok {
			return fmt.Sprintf("[%s](#%s)", f.TypeRef.Name, anchor)
		}
		return f.TypeRef.Name
	}

	return f.Type
}

func (r *markdownRenderer) typeLink(fullName, displayName string) string {
	if anchor, ok := r.knownTypes[fullName]; ok {
		return fmt.Sprintf("[%s](#%s)", displayName, anchor)
	}
	return displayName
}

// findMessage searches for a message by full name
func (r *markdownRenderer) findMessage(fullName string) *Message {
	if fullName == "" {
		return nil
	}

	// Search in local messages
	if msg := r.searchMessages(r.doc.Messages, fullName); msg != nil {
		return msg
	}

	// Search in imported messages
	if msg := r.searchMessages(r.doc.ImportedMessages, fullName); msg != nil {
		return msg
	}

	return nil
}

func (r *markdownRenderer) searchMessages(messages []Message, fullName string) *Message {
	for i := range messages {
		if messages[i].FullName == fullName {
			return &messages[i]
		}
		if found := r.searchMessages(messages[i].Nested, fullName); found != nil {
			return found
		}
	}
	return nil
}

// generateMessageExample generates a JSON example for a message
func (r *markdownRenderer) generateMessageExample(msg *Message, exclude []string, depth int) string {
	if msg == nil || depth > 4 {
		return "{}"
	}

	obj := r.generateMessageExampleObj(msg, exclude, depth)

	jsonBytes, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(jsonBytes)
}

func (r *markdownRenderer) generateMessageExampleObj(msg *Message, exclude []string, depth int) map[string]interface{} {
	if msg == nil || depth > 4 {
		return map[string]interface{}{}
	}

	excludeMap := make(map[string]bool)
	for _, e := range exclude {
		excludeMap[e] = true
	}

	obj := make(map[string]interface{})

	// Regular fields
	for _, f := range msg.Fields {
		if excludeMap[f.Name] || excludeMap[f.JSONName] {
			continue
		}
		key := f.JSONName
		if key == "" {
			key = f.Name
		}
		obj[key] = r.generateFieldExample(f, depth)
	}

	// Oneof fields (first option only)
	for _, o := range msg.Oneofs {
		if len(o.Fields) > 0 {
			f := o.Fields[0]
			if excludeMap[f.Name] || excludeMap[f.JSONName] {
				continue
			}
			key := f.JSONName
			if key == "" {
				key = f.Name
			}
			obj[key] = r.generateFieldExample(f, depth)
		}
	}

	return obj
}

func (r *markdownRenderer) generateFieldExample(f Field, depth int) interface{} {
	// Repeated fields
	if f.Label == "repeated" {
		if f.Type == "message" && f.TypeRef != nil {
			nestedMsg := r.findMessage(f.TypeRef.FullName)
			if nestedMsg != nil && depth < 4 {
				return []interface{}{r.generateMessageExampleObj(nestedMsg, nil, depth+1)}
			}
			return []interface{}{}
		}
		// Return array with single scalar example
		return []interface{}{r.generateScalarExample(f)}
	}

	// Map fields
	if f.MapKey != nil && f.MapValue != nil {
		if f.MapValue.TypeRef != nil {
			nestedMsg := r.findMessage(f.MapValue.TypeRef.FullName)
			if nestedMsg != nil && depth < 4 {
				return map[string]interface{}{
					"key": r.generateMessageExampleObj(nestedMsg, nil, depth+1),
				}
			}
		}
		return map[string]interface{}{"key": "value"}
	}

	// Message fields
	if f.Type == "message" && f.TypeRef != nil {
		nestedMsg := r.findMessage(f.TypeRef.FullName)
		if nestedMsg != nil && depth < 4 {
			return r.generateMessageExampleObj(nestedMsg, nil, depth+1)
		}
		return map[string]interface{}{}
	}

	return r.generateScalarExample(f)
}

func (r *markdownRenderer) generateScalarExample(f Field) interface{} {
	// Priority 1: Explicit example from doc.v1.field
	if f.Doc != nil && f.Doc.Example != "" {
		return r.parseExampleValue(f.Doc.Example, f.Type)
	}

	// Priority 2: Generate example from doc.v1.field format
	if f.Doc != nil && f.Doc.Format != "" {
		if example := r.generateExampleFromFormat(f.Doc.Format); example != nil {
			return example
		}
	}

	// Priority 3: Check validation constraints for better examples
	if f.Validation != nil && len(f.Validation.Constraints) > 0 {
		constraints := strings.Join(f.Validation.Constraints, " ")
		if strings.Contains(constraints, "UUID") || strings.Contains(constraints, "uuid") {
			return "550e8400-e29b-41d4-a716-446655440000"
		}
		if strings.Contains(constraints, "email") {
			return "user@example.com"
		}
		if strings.Contains(constraints, "URI") || strings.Contains(constraints, "uri") {
			return "https://example.com"
		}
	}

	// Priority 4: Default examples by type
	switch f.Type {
	case "string":
		return "string"
	case "int32", "int64", "sint32", "sint64", "sfixed32", "sfixed64":
		return 0
	case "uint32", "uint64", "fixed32", "fixed64":
		return 0
	case "float", "double":
		return 0.0
	case "bool":
		return true
	case "bytes":
		return "base64..."
	case "enum":
		if f.TypeRef != nil {
			return f.TypeRef.Name + "_VALUE"
		}
		return "ENUM_VALUE"
	default:
		return nil
	}
}

func (r *markdownRenderer) parseExampleValue(example, fieldType string) interface{} {
	switch fieldType {
	case "int32", "int64", "sint32", "sint64", "sfixed32", "sfixed64":
		if n, err := strconv.ParseInt(example, 10, 64); err == nil {
			return n
		}
	case "uint32", "uint64", "fixed32", "fixed64":
		if n, err := strconv.ParseUint(example, 10, 64); err == nil {
			return n
		}
	case "float", "double":
		if n, err := strconv.ParseFloat(example, 64); err == nil {
			return n
		}
	case "bool":
		if example == "true" {
			return true
		}
		if example == "false" {
			return false
		}
	}
	return example
}

func (r *markdownRenderer) generateExampleFromFormat(format string) interface{} {
	switch format {
	// String formats
	case "uuid":
		return "550e8400-e29b-41d4-a716-446655440000"
	case "email":
		return "user@example.com"
	case "uri":
		return "https://example.com/path"
	case "hostname":
		return "example.com"
	case "slug":
		return "my-example-slug"

	// Date/Time formats
	case "date":
		return "1996-04-10"
	case "date-time":
		return "1996-04-10T10:30:00Z"
	case "time":
		return "10:30:00"
	case "duration":
		return "3600s"

	// Network formats
	case "ipv4":
		return "192.168.1.1"
	case "ipv6":
		return "2001:db8::1"
	case "mac":
		return "00:1B:44:11:3A:B7"
	case "cidr":
		return "192.168.1.0/24"

	// Identifiers
	case "phone":
		return "+14155552671"
	case "credit-card":
		return "4111111111111111"
	case "iban":
		return "DE89370400440532013000"
	case "bic":
		return "COBADEFFXXX"

	// Encoding
	case "byte":
		return "SGVsbG8gV29ybGQ="
	case "hex":
		return "48656c6c6f"

	default:
		return nil
	}
}

// Helper functions

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
