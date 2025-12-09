// Package renderer provides documentation rendering capabilities.
package renderer

import (
	"fmt"
	"io"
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

	// Render messages
	for _, m := range r.doc.Messages {
		r.renderMessage(w, m)
	}

	// Render enums
	for _, e := range r.doc.Enums {
		r.renderEnum(w, e)
	}

	// Render services
	for _, s := range r.doc.Services {
		r.renderService(w, s)
	}

	return nil
}

func (r *markdownRenderer) renderTOC(w io.Writer) {
	fmt.Fprintf(w, "## Table of Contents\n\n")

	// File entry
	fileAnchor := r.makeAnchor(r.doc.File)
	fmt.Fprintf(w, "- [%s](#%s)\n", r.doc.File, fileAnchor)

	// Messages
	for _, m := range r.doc.Messages {
		r.renderTOCMessage(w, m, 1)
	}

	// Enums
	for _, e := range r.doc.Enums {
		anchor := r.makeAnchor(e.FullName)
		fmt.Fprintf(w, "    - [%s](#%s)\n", e.Name, anchor)
	}

	// Services
	for _, s := range r.doc.Services {
		anchor := r.makeAnchor(s.FullName)
		fmt.Fprintf(w, "    - [%s](#%s)\n", s.Name, anchor)
	}

	fmt.Fprintf(w, "\n")
}

func (r *markdownRenderer) renderTOCMessage(w io.Writer, m Message, depth int) {
	indent := strings.Repeat("    ", depth)
	anchor := r.makeAnchor(m.FullName)
	fmt.Fprintf(w, "%s- [%s](#%s)\n", indent, m.Name, anchor)

	// Nested messages
	for _, nested := range m.Nested {
		r.renderTOCMessage(w, nested, depth+1)
	}

	// Nested enums
	for _, e := range m.Enums {
		nestedIndent := strings.Repeat("    ", depth+1)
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
	fmt.Fprintf(w, "### %s\n", s.Name)

	if s.Deprecated {
		fmt.Fprintf(w, "\n**Deprecated.** This service is deprecated.\n")
	}

	if s.Description != "" {
		fmt.Fprintf(w, "\n%s\n", s.Description)
	}

	fmt.Fprintf(w, "\n")

	if len(s.Methods) > 0 {
		fmt.Fprintf(w, "| Method Name | Request Type | Response Type | Description |\n")
		fmt.Fprintf(w, "| ----------- | ------------ | ------------- | ----------- |\n")

		for _, m := range s.Methods {
			desc := strings.ReplaceAll(m.Description, "\n", " ")
			if m.Deprecated {
				desc = "**Deprecated.** " + desc
			}

			inputType := r.typeLink(m.Input.FullName, m.Input.Name)
			outputType := r.typeLink(m.Output.FullName, m.Output.Name)

			if m.Input.Streaming {
				inputType = "stream " + inputType
			}
			if m.Output.Streaming {
				outputType = "stream " + outputType
			}

			fmt.Fprintf(w, "| %s | %s | %s | %s |\n",
				m.Name,
				inputType,
				outputType,
				desc,
			)
		}
		fmt.Fprintf(w, "\n")
	}
}

func (r *markdownRenderer) renderMessage(w io.Writer, m Message) {
	anchor := r.makeAnchor(m.FullName)
	fmt.Fprintf(w, "<a name=\"%s\"></a>\n\n", anchor)
	fmt.Fprintf(w, "### %s\n", m.Name)

	if m.Deprecated {
		fmt.Fprintf(w, "\n**Deprecated.** This message is deprecated.\n")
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
	desc := strings.ReplaceAll(f.Description, "\n", " ")
	if f.Deprecated {
		desc = "**Deprecated.** " + desc
	}

	// Add validation info
	if f.Validation != nil {
		if f.Validation.Required {
			desc = "**Required.** " + desc
		}
		if len(f.Validation.Constraints) > 0 {
			desc = desc + " *Constraints: " + strings.Join(f.Validation.Constraints, "; ") + "*"
		}
	}

	// Add field behavior annotations
	if len(f.Behaviors) > 0 {
		behaviorStr := strings.Join(f.Behaviors, ", ")
		desc = fmt.Sprintf("`%s` %s", behaviorStr, desc)
	}

	typeName := r.fieldTypeLink(f)
	label := f.Label
	if label == "" {
		label = "—"
	}

	fmt.Fprintf(w, "| %s | %s | %s | %s |\n",
		f.Name,
		typeName,
		label,
		desc,
	)
}

func (r *markdownRenderer) renderOneofGroup(w io.Writer, o OneofGroup) {
	fmt.Fprintf(w, "**oneof `%s`** — *only one of the following can be set:*\n\n", o.Name)
	fmt.Fprintf(w, "| Field | Type | Description |\n")
	fmt.Fprintf(w, "| ----- | ---- | ----------- |\n")

	for _, f := range o.Fields {
		desc := strings.ReplaceAll(f.Description, "\n", " ")
		if f.Deprecated {
			desc = "**Deprecated.** " + desc
		}

		// Add validation info
		if f.Validation != nil {
			if f.Validation.Required {
				desc = "**Required.** " + desc
			}
			if len(f.Validation.Constraints) > 0 {
				desc = desc + " *Constraints: " + strings.Join(f.Validation.Constraints, "; ") + "*"
			}
		}

		if len(f.Behaviors) > 0 {
			behaviorStr := strings.Join(f.Behaviors, ", ")
			desc = fmt.Sprintf("`%s` %s", behaviorStr, desc)
		}
		typeName := r.fieldTypeLink(f)
		fmt.Fprintf(w, "| ┃ %s | %s | %s |\n", f.Name, typeName, desc)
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
		fmt.Fprintf(w, "\n**Deprecated.** This enum is deprecated.\n")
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
				desc = "**Deprecated.** " + desc
			}

			fmt.Fprintf(w, "| %s | %d | %s |\n",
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
