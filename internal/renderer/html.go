// Package renderer provides documentation rendering capabilities.
package renderer

import (
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io"
	"strconv"
	"strings"
)

//go:embed templates/*.gohtml
var templatesFS embed.FS

// TemplateData holds all data needed for HTML template rendering.
type TemplateData struct {
	Doc *Documentation
	CSS template.CSS
	JS  template.JS
}

// templateFuncs returns the function map for templates.
func templateFuncs(doc *Documentation) template.FuncMap {
	return template.FuncMap{
		// String utilities
		"lower": strings.ToLower,
		"anchor": func(name string) string {
			s := strings.ReplaceAll(name, ".", "-")
			s = strings.ReplaceAll(s, "/", "-")
			s = strings.ReplaceAll(s, "_", "-")
			return strings.ToLower(s)
		},
		"truncate": func(s string, n int) string {
			if len(s) <= n {
				return s
			}
			return s[:n] + "..."
		},

		// Dict helper for passing multiple values to templates
		"dict": func(values ...interface{}) map[string]interface{} {
			if len(values)%2 != 0 {
				return nil
			}
			dict := make(map[string]interface{}, len(values)/2)
			for i := 0; i < len(values); i += 2 {
				key, ok := values[i].(string)
				if !ok {
					return nil
				}
				dict[key] = values[i+1]
			}
			return dict
		},

		// Math
		"add": func(a, b int) int {
			return a + b
		},

		// Markdown rendering
		"markdown": func(text string) template.HTML {
			return template.HTML(renderMarkdown(text))
		},

		// Method helpers
		"methodIcon": func(m Method) string {
			if m.Input.Streaming && m.Output.Streaming {
				return "sync_alt"
			} else if m.Output.Streaming {
				return "downloading"
			} else if m.Input.Streaming {
				return "upload"
			}
			return "arrow_forward"
		},
		"badgeClass": func(m Method) string {
			if m.Input.Streaming && m.Output.Streaming {
				return "badge-stream"
			} else if m.Output.Streaming || m.Input.Streaming {
				return "badge-stream"
			}
			return "badge-unary"
		},
		"badgeText": func(m Method) string {
			if m.Input.Streaming && m.Output.Streaming {
				return "BIDI STREAM"
			} else if m.Output.Streaming {
				return "SERVER STREAM"
			} else if m.Input.Streaming {
				return "CLIENT STREAM"
			}
			return "UNARY"
		},
		"isStreaming": func(m Method) bool {
			return m.Input.Streaming || m.Output.Streaming
		},
		"streamIcon": func(m Method) string {
			if m.Input.Streaming && m.Output.Streaming {
				return "sync_alt"
			} else if m.Input.Streaming {
				return "upload"
			}
			return "downloading"
		},
		"streamDescription": func(m Method) string {
			if m.Input.Streaming && m.Output.Streaming {
				return "Bidirectional streaming — requires WebSocket connection"
			} else if m.Input.Streaming {
				return "Client streaming — requires WebSocket connection"
			}
			return "Server streaming — requires WebSocket connection"
		},

		// Field helpers
		"fieldTypeHTML": func(f Field) template.HTML {
			return template.HTML(buildFieldTypeHTML(f, doc))
		},

		// Message lookup
		"findMessage": func(fullName string) *Message {
			return findMessageByName(doc, fullName)
		},
		"findField": func(msg *Message, name string) *Field {
			if msg == nil {
				return nil
			}
			for i := range msg.Fields {
				if msg.Fields[i].Name == name || msg.Fields[i].JSONName == name {
					return &msg.Fields[i]
				}
			}
			for i := range msg.Oneofs {
				for j := range msg.Oneofs[i].Fields {
					if msg.Oneofs[i].Fields[j].Name == name || msg.Oneofs[i].Fields[j].JSONName == name {
						return &msg.Oneofs[i].Fields[j]
					}
				}
			}
			return nil
		},
		"excludeFields": func(fields []Field, exclude []string) []Field {
			if len(exclude) == 0 {
				return fields
			}
			excludeMap := make(map[string]bool)
			for _, e := range exclude {
				excludeMap[e] = true
			}
			var result []Field
			for _, f := range fields {
				if !excludeMap[f.Name] {
					result = append(result, f)
				}
			}
			return result
		},

		// Reserved
		"reservedParts": func(r *Reserved) string {
			if r == nil {
				return ""
			}
			var parts []string
			parts = append(parts, r.Numbers...)
			for _, n := range r.Names {
				parts = append(parts, fmt.Sprintf(`"%s"`, n))
			}
			return strings.Join(parts, ", ")
		},

		// JSON example generation
		"generateExample": func(msgInterface interface{}, exclude interface{}, repeated interface{}) template.HTML {
			var msg *Message
			switch m := msgInterface.(type) {
			case *Message:
				msg = m
			case Message:
				msg = &m
			default:
				return ""
			}
			if msg == nil {
				return ""
			}
			var excludeSlice []string
			if exclude != nil {
				if es, ok := exclude.([]string); ok {
					excludeSlice = es
				}
			}
			example := generateMessageExampleJSON(doc, msg, excludeSlice, 0)
			if r, ok := repeated.(bool); ok && r {
				example = "[" + example + "]"
			}
			return template.HTML(example)
		},
		"highlightJSON": func(json template.HTML) template.HTML {
			return template.HTML(highlightJSONSyntax(string(json)))
		},
	}
}

// RenderHTML writes the documentation to the writer as HTML using Go templates.
func RenderHTML(w io.Writer, doc *Documentation) error {
	tmpl, err := template.New("base.gohtml").
		Funcs(templateFuncs(doc)).
		ParseFS(templatesFS, "templates/*.gohtml")
	if err != nil {
		return fmt.Errorf("failed to parse templates: %w", err)
	}

	data := TemplateData{
		Doc: doc,
		CSS: template.CSS(cssStyles),
		JS:  template.JS(jsInteractive),
	}

	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		return fmt.Errorf("failed to execute template: %w", err)
	}

	return nil
}

// findMessageByName searches for a message by full name in the documentation.
func findMessageByName(doc *Documentation, fullName string) *Message {
	if fullName == "" {
		return nil
	}

	// Search in local messages
	if msg := searchMessages(doc.Messages, fullName); msg != nil {
		return msg
	}

	// Search in imported messages
	if msg := searchMessages(doc.ImportedMessages, fullName); msg != nil {
		return msg
	}

	return nil
}

func searchMessages(messages []Message, fullName string) *Message {
	for i := range messages {
		if messages[i].FullName == fullName {
			return &messages[i]
		}
		if found := searchMessages(messages[i].Nested, fullName); found != nil {
			return found
		}
	}
	return nil
}

// buildFieldTypeHTML generates HTML for field type with links.
func buildFieldTypeHTML(f Field, doc *Documentation) string {
	if f.MapKey != nil && f.MapValue != nil {
		keyType := f.MapKey.Type
		valueType := f.MapValue.Type
		if f.MapValue.TypeRef != nil {
			valueType = buildTypeLink(f.MapValue.TypeRef.Name, f.MapValue.TypeRef.FullName, doc)
		}
		return fmt.Sprintf("map&lt;%s, %s&gt;", html.EscapeString(keyType), valueType)
	} else if f.TypeRef != nil {
		return buildTypeLink(f.TypeRef.Name, f.TypeRef.FullName, doc)
	}
	return html.EscapeString(f.Type)
}

func buildTypeLink(name, fullName string, doc *Documentation) string {
	// Check if type exists in documentation
	if findMessageByName(doc, fullName) != nil {
		anchor := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(fullName, ".", "-"), "/", "-"), "_", "-"))
		return fmt.Sprintf(`<a href="#%s">%s</a>`, anchor, html.EscapeString(name))
	}
	// Check enums
	for _, e := range doc.Enums {
		if e.FullName == fullName {
			anchor := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(fullName, ".", "-"), "/", "-"), "_", "-"))
			return fmt.Sprintf(`<a href="#%s">%s</a>`, anchor, html.EscapeString(name))
		}
	}
	return html.EscapeString(name)
}

// generateMessageExampleJSON generates a JSON example for a message.
func generateMessageExampleJSON(doc *Documentation, msg *Message, exclude []string, depth int) string {
	if msg == nil || depth > 4 {
		return "{}"
	}

	excludeMap := make(map[string]bool)
	for _, e := range exclude {
		excludeMap[e] = true
	}

	obj := make(map[string]interface{})

	// Regular fields
	for _, f := range msg.Fields {
		if excludeMap[f.Name] {
			continue
		}
		key := f.JSONName
		if key == "" {
			key = f.Name
		}
		obj[key] = generateFieldExample(doc, f, depth)
	}

	// Oneof fields (first option only)
	for _, o := range msg.Oneofs {
		if len(o.Fields) > 0 {
			f := o.Fields[0]
			if excludeMap[f.Name] {
				continue
			}
			key := f.JSONName
			if key == "" {
				key = f.Name
			}
			obj[key] = generateFieldExample(doc, f, depth)
		}
	}

	jsonBytes, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(jsonBytes)
}

func generateFieldExample(doc *Documentation, f Field, depth int) interface{} {
	if f.Label == "repeated" {
		if f.Type == "message" && f.TypeRef != nil {
			nestedMsg := findMessageByName(doc, f.TypeRef.FullName)
			if nestedMsg != nil && depth < 4 {
				return []interface{}{generateMessageExampleObj(doc, nestedMsg, depth+1)}
			}
			return []interface{}{fmt.Sprintf("<%s>", f.TypeRef.Name)}
		}
		return []interface{}{}
	}

	if f.MapKey != nil {
		return map[string]interface{}{"key": "value"}
	}

	if f.Type == "message" && f.TypeRef != nil {
		nestedMsg := findMessageByName(doc, f.TypeRef.FullName)
		if nestedMsg != nil && depth < 4 {
			return generateMessageExampleObj(doc, nestedMsg, depth+1)
		}
		return fmt.Sprintf("<%s>", f.TypeRef.Name)
	}

	return generateScalarExample(f)
}

func generateMessageExampleObj(doc *Documentation, msg *Message, depth int) map[string]interface{} {
	if msg == nil || depth > 4 {
		return map[string]interface{}{}
	}

	obj := make(map[string]interface{})

	for _, f := range msg.Fields {
		key := f.JSONName
		if key == "" {
			key = f.Name
		}
		obj[key] = generateFieldExample(doc, f, depth)
	}

	for _, o := range msg.Oneofs {
		if len(o.Fields) > 0 {
			f := o.Fields[0]
			key := f.JSONName
			if key == "" {
				key = f.Name
			}
			obj[key] = generateFieldExample(doc, f, depth)
		}
	}

	return obj
}

func generateScalarExample(f Field) interface{} {
	// Priority 1: Explicit example from doc.v1.field
	if f.Doc != nil && f.Doc.Example != "" {
		// Try to parse as number if it looks like one
		if f.Type == "int32" || f.Type == "int64" || f.Type == "sint32" || f.Type == "sint64" ||
			f.Type == "uint32" || f.Type == "uint64" || f.Type == "fixed32" || f.Type == "fixed64" ||
			f.Type == "sfixed32" || f.Type == "sfixed64" {
			if n, err := strconv.ParseInt(f.Doc.Example, 10, 64); err == nil {
				return n
			}
		}
		if f.Type == "float" || f.Type == "double" {
			if n, err := strconv.ParseFloat(f.Doc.Example, 64); err == nil {
				return n
			}
		}
		if f.Type == "bool" {
			if f.Doc.Example == "true" {
				return true
			}
			if f.Doc.Example == "false" {
				return false
			}
		}
		return f.Doc.Example
	}

	// Priority 2: Generate example from doc.v1.field format
	if f.Doc != nil && f.Doc.Format != "" {
		if example := generateExampleFromFormat(f.Doc.Format); example != nil {
			return example
		}
	}

	// Priority 3: Check validation constraints for better examples
	if f.Validation != nil && len(f.Validation.Constraints) > 0 {
		constraints := strings.Join(f.Validation.Constraints, " ")
		if strings.Contains(constraints, "UUID") {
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

// generateExampleFromFormat generates an example value based on doc.v1 format.
func generateExampleFromFormat(format string) interface{} {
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

// highlightJSONSyntax applies syntax highlighting to JSON string.
// Works with raw JSON (not HTML-escaped) and produces safe HTML output.
func highlightJSONSyntax(jsonStr string) string {
	var result strings.Builder
	i := 0
	n := len(jsonStr)

	for i < n {
		ch := jsonStr[i]

		switch ch {
		case '"':
			// Find the end of the string
			start := i
			i++ // skip opening quote
			for i < n {
				if jsonStr[i] == '\\' && i+1 < n {
					i += 2 // skip escaped char
					continue
				}
				if jsonStr[i] == '"' {
					i++ // skip closing quote
					break
				}
				i++
			}
			str := jsonStr[start:i]

			// Check if this is a key (followed by :)
			isKey := false
			for j := i; j < n; j++ {
				if jsonStr[j] == ' ' || jsonStr[j] == '\n' || jsonStr[j] == '\t' || jsonStr[j] == '\r' {
					continue
				}
				if jsonStr[j] == ':' {
					isKey = true
				}
				break
			}

			// Escape only dangerous HTML chars inside string, but keep quotes as-is
			// Quotes are safe inside <pre> tags and are needed for valid JSON display
			safeStr := escapeJSONStringForHTML(str)
			if isKey {
				result.WriteString(`<span class="json-key">`)
			} else {
				result.WriteString(`<span class="json-string">`)
			}
			result.WriteString(safeStr)
			result.WriteString(`</span>`)

		case 't': // true
			if i+4 <= n && jsonStr[i:i+4] == "true" {
				result.WriteString(`<span class="json-boolean">true</span>`)
				i += 4
			} else {
				result.WriteByte(ch)
				i++
			}

		case 'f': // false
			if i+5 <= n && jsonStr[i:i+5] == "false" {
				result.WriteString(`<span class="json-boolean">false</span>`)
				i += 5
			} else {
				result.WriteByte(ch)
				i++
			}

		case 'n': // null
			if i+4 <= n && jsonStr[i:i+4] == "null" {
				result.WriteString(`<span class="json-null">null</span>`)
				i += 4
			} else {
				result.WriteByte(ch)
				i++
			}

		case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			// Number
			start := i
			for i < n && (jsonStr[i] >= '0' && jsonStr[i] <= '9' || jsonStr[i] == '.' || jsonStr[i] == '-' || jsonStr[i] == '+' || jsonStr[i] == 'e' || jsonStr[i] == 'E') {
				i++
			}
			result.WriteString(`<span class="json-number">`)
			result.WriteString(jsonStr[start:i])
			result.WriteString(`</span>`)

		case '<':
			result.WriteString("&lt;")
			i++

		case '>':
			result.WriteString("&gt;")
			i++

		case '&':
			result.WriteString("&amp;")
			i++

		default:
			result.WriteByte(ch)
			i++
		}
	}

	return result.String()
}

// escapeJSONStringForHTML escapes only dangerous HTML characters in a JSON string,
// preserving quotes which are needed for valid JSON display.
func escapeJSONStringForHTML(s string) string {
	var result strings.Builder
	for _, ch := range s {
		switch ch {
		case '<':
			result.WriteString("&lt;")
		case '>':
			result.WriteString("&gt;")
		case '&':
			result.WriteString("&amp;")
		default:
			result.WriteRune(ch)
		}
	}
	return result.String()
}

// renderMarkdown converts markdown text to HTML.
func renderMarkdown(text string) string {
	if text == "" {
		return ""
	}

	// Split into lines for block-level processing
	lines := strings.Split(text, "\n")
	var result strings.Builder
	var i int

	for i < len(lines) {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		// Empty line
		if trimmed == "" {
			i++
			continue
		}

		// Code block (```)
		if strings.HasPrefix(trimmed, "```") {
			i++
			var codeLines []string
			for i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
				codeLines = append(codeLines, lines[i])
				i++
			}
			if i < len(lines) {
				i++ // skip closing ```
			}
			result.WriteString(`<pre class="md-code-block"><code>`)
			result.WriteString(html.EscapeString(strings.Join(codeLines, "\n")))
			result.WriteString(`</code></pre>`)
			continue
		}

		// Headers
		if strings.HasPrefix(trimmed, "###") {
			content := strings.TrimSpace(strings.TrimPrefix(trimmed, "###"))
			result.WriteString(`<h4 class="md-h4">`)
			result.WriteString(renderMarkdownInline(content))
			result.WriteString(`</h4>`)
			i++
			continue
		}
		if strings.HasPrefix(trimmed, "##") {
			content := strings.TrimSpace(strings.TrimPrefix(trimmed, "##"))
			result.WriteString(`<h3 class="md-h3">`)
			result.WriteString(renderMarkdownInline(content))
			result.WriteString(`</h3>`)
			i++
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			content := strings.TrimSpace(strings.TrimPrefix(trimmed, "#"))
			result.WriteString(`<h2 class="md-h2">`)
			result.WriteString(renderMarkdownInline(content))
			result.WriteString(`</h2>`)
			i++
			continue
		}

		// Table (starts with |)
		if strings.HasPrefix(trimmed, "|") {
			var tableLines []string
			for i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|") {
				tableLines = append(tableLines, strings.TrimSpace(lines[i]))
				i++
			}
			result.WriteString(renderMarkdownTable(tableLines))
			continue
		}

		// Ordered list (1. 2. 3.)
		if len(trimmed) >= 2 && trimmed[0] >= '0' && trimmed[0] <= '9' && (trimmed[1] == '.' || (len(trimmed) >= 3 && trimmed[1] >= '0' && trimmed[1] <= '9' && trimmed[2] == '.')) {
			result.WriteString(`<ol class="md-ol">`)
			for i < len(lines) {
				lt := strings.TrimSpace(lines[i])
				if lt == "" {
					break
				}
				// Check if it's a list item
				dotIdx := strings.Index(lt, ".")
				if dotIdx == -1 || dotIdx > 2 {
					break
				}
				numPart := lt[:dotIdx]
				isNum := true
				for _, c := range numPart {
					if c < '0' || c > '9' {
						isNum = false
						break
					}
				}
				if !isNum {
					break
				}
				content := strings.TrimSpace(lt[dotIdx+1:])
				result.WriteString(`<li>`)
				result.WriteString(renderMarkdownInline(content))
				result.WriteString(`</li>`)
				i++
			}
			result.WriteString(`</ol>`)
			continue
		}

		// Unordered list (- or *)
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			result.WriteString(`<ul class="md-ul">`)
			for i < len(lines) {
				lt := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(lt, "- ") && !strings.HasPrefix(lt, "* ") {
					break
				}
				content := strings.TrimSpace(lt[2:])
				result.WriteString(`<li>`)
				result.WriteString(renderMarkdownInline(content))
				result.WriteString(`</li>`)
				i++
			}
			result.WriteString(`</ul>`)
			continue
		}

		// Regular paragraph
		result.WriteString(`<p class="md-paragraph">`)
		result.WriteString(renderMarkdownInline(trimmed))
		result.WriteString(`</p>`)
		i++
	}

	return result.String()
}

// renderMarkdownTable renders a markdown table to HTML.
func renderMarkdownTable(lines []string) string {
	if len(lines) < 2 {
		return ""
	}

	var result strings.Builder
	result.WriteString(`<table class="md-table"><thead><tr>`)

	// Header row
	headerCells := parseTableRow(lines[0])
	for _, cell := range headerCells {
		result.WriteString(`<th>`)
		result.WriteString(renderMarkdownInline(cell))
		result.WriteString(`</th>`)
	}
	result.WriteString(`</tr></thead>`)

	// Skip separator row (|---|---|)
	startRow := 1
	if len(lines) > 1 && strings.Contains(lines[1], "---") {
		startRow = 2
	}

	// Body rows
	if startRow < len(lines) {
		result.WriteString(`<tbody>`)
		for _, line := range lines[startRow:] {
			cells := parseTableRow(line)
			result.WriteString(`<tr>`)
			for _, cell := range cells {
				result.WriteString(`<td>`)
				result.WriteString(renderMarkdownInline(cell))
				result.WriteString(`</td>`)
			}
			result.WriteString(`</tr>`)
		}
		result.WriteString(`</tbody>`)
	}

	result.WriteString(`</table>`)
	return result.String()
}

// parseTableRow parses a markdown table row into cells.
func parseTableRow(line string) []string {
	// Remove leading and trailing |
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "|") {
		line = line[1:]
	}
	if strings.HasSuffix(line, "|") {
		line = line[:len(line)-1]
	}

	parts := strings.Split(line, "|")
	var cells []string
	for _, p := range parts {
		cells = append(cells, strings.TrimSpace(p))
	}
	return cells
}

// renderMarkdownInline renders inline markdown elements (bold, italic, code, links).
func renderMarkdownInline(text string) string {
	if text == "" {
		return ""
	}

	// Process inline code first (before escaping)
	var codeBlocks []string
	result := text

	// Extract inline code to protect from escaping
	for {
		start := strings.Index(result, "`")
		if start == -1 {
			break
		}
		end := strings.Index(result[start+1:], "`")
		if end == -1 {
			break
		}
		end += start + 1
		code := result[start+1 : end]
		placeholder := fmt.Sprintf("___CODE_%d___", len(codeBlocks))
		codeBlocks = append(codeBlocks, code)
		result = result[:start] + placeholder + result[end+1:]
	}

	// Escape HTML
	result = html.EscapeString(result)

	// Restore inline code with proper tags
	for i, code := range codeBlocks {
		placeholder := fmt.Sprintf("___CODE_%d___", i)
		result = strings.ReplaceAll(result, placeholder, `<code class="md-inline-code">`+html.EscapeString(code)+`</code>`)
	}

	// Bold (**text**)
	for {
		start := strings.Index(result, "**")
		if start == -1 {
			break
		}
		end := strings.Index(result[start+2:], "**")
		if end == -1 {
			break
		}
		end += start + 2
		content := result[start+2 : end]
		result = result[:start] + "<strong>" + content + "</strong>" + result[end+2:]
	}

	// Italic (*text* but not ** or _text_)
	for {
		start := strings.Index(result, "*")
		if start == -1 {
			break
		}
		// Skip if part of ** (already processed)
		if start > 0 && result[start-1] == '*' {
			result = result[:start] + "\x00" + result[start+1:]
			continue
		}
		end := strings.Index(result[start+1:], "*")
		if end == -1 {
			break
		}
		end += start + 1
		// Skip if this is **
		if end+1 < len(result) && result[end+1] == '*' {
			result = result[:start] + "\x00" + result[start+1:]
			continue
		}
		content := result[start+1 : end]
		result = result[:start] + "<em>" + content + "</em>" + result[end+1:]
	}
	result = strings.ReplaceAll(result, "\x00", "*")

	// Italic with underscores (_text_)
	for {
		start := strings.Index(result, "_")
		if start == -1 {
			break
		}
		end := strings.Index(result[start+1:], "_")
		if end == -1 {
			break
		}
		end += start + 1
		content := result[start+1 : end]
		if content != "" && !strings.Contains(content, " ") {
			result = result[:start] + "<em>" + content + "</em>" + result[end+1:]
		} else {
			break
		}
	}

	// Links [text](url)
	for {
		start := strings.Index(result, "[")
		if start == -1 {
			break
		}
		end := strings.Index(result[start:], "](")
		if end == -1 {
			break
		}
		end += start
		urlEnd := strings.Index(result[end+2:], ")")
		if urlEnd == -1 {
			break
		}
		urlEnd += end + 2
		linkText := result[start+1 : end]
		linkURL := result[end+2 : urlEnd]
		result = result[:start] + `<a href="` + linkURL + `" class="md-link">` + linkText + `</a>` + result[urlEnd+1:]
	}

	return result
}
