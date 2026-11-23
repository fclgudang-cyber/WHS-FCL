package converter

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/jinzhu/inflection"
	"github.com/tx7do/go-utils/stringcase"
)

var (
	segVersionRe   = regexp.MustCompile(`(?i)^v[0-9]+(?:\.[0-9]+)?$`)
	rpcNameRe      = regexp.MustCompile(`^(?:([A-Za-z0-9]+)Service|([A-Za-z0-9]+))_([A-Za-z]+)([A-Za-z0-9_]*)$`)
	paramSegmentRe = regexp.MustCompile(`^\{\s*[^/{}]+\s*}$`)
)

type ApiPermissionConverter struct {
}

func NewApiPermissionConverter() *ApiPermissionConverter {
	return &ApiPermissionConverter{}
}

// ConvertCodeByOperationID generates a resource:action style code from an operationID (e.g., users:delete, users:list)
func (c *ApiPermissionConverter) ConvertCodeByOperationID(operationID string) string {
	service, action, name, ok := c.splitOperationID(operationID)
	if !ok {
		return ""
	}

	service = c.singularizeSegments(service)
	resource := stringcase.KebabCase(service)
	if name != "" {
		resource = resource + ":" + stringcase.KebabCase(name)
	}

	action = stringcase.KebabCase(action)
	switch action {
	case "list", "get", "retrieve", "query", "exist":
		action = "view"
	case "create", "add", "new":
		action = "create"
	case "update", "edit", "modify", "change":
		action = "edit"
	case "delete", "remove", "del":
		action = "delete"
	}

	return resource + ":" + action
}

// ConvertCodeByPath generates a resource:action style code from an HTTP method and path (e.g., users:delete, users:list)
func (c *ApiPermissionConverter) ConvertCodeByPath(method, path string) string {
	resource := c.pathToResource(path)
	action := c.methodToAction(method, path)
	return (resource) + ":" + action
}

// methodToAction converts an HTTP method to an action string
func (c *ApiPermissionConverter) methodToAction(method string, path string) string {
	// Handle special paths
	if strings.HasSuffix(path, "/list") {
		return "view"
	}

	// Map common methods to actions
	var mapMethods = map[string]string{
		"GET":    "view",
		"POST":   "create",
		"PUT":    "edit",
		"PATCH":  "edit",
		"DELETE": "delete",
	}
	if action, exists := mapMethods[strings.ToUpper(method)]; exists {
		return action
	}

	// Default to the lowercase method name as the action
	return strings.ToLower(method)
}

// pathToResource parses a resource identifier from a path
func (c *ApiPermissionConverter) pathToResource(path string) string {
	if path == "" {
		return ""
	}

	// Preprocess the path
	path = c.stripVersionPrefix(path)
	path = c.removePathParams(path)
	if path == "" {
		return ""
	}

	parts := strings.Split(path, "/")
	var segs []string

	// Collapse multi-level paths into a single resource identifier.
	// Keep only the main part of the first path segment.
	if len(parts) >= 1 {
		p := parts[0]
		raw := strings.TrimSpace(p)
		if raw == "" {
			return ""
		}

		raw = c.singularizeSegments(raw)

		rawParts := strings.Split(raw, ":")
		if len(rawParts) >= 1 {
			segs = append(segs, rawParts[0])
		}
	}

	if len(segs) == 0 {
		return ""
	}

	return strings.Join(segs, ":")
}

// splitOperationID splits an operationID into resource and action
func (c *ApiPermissionConverter) splitOperationID(operationID string) (service, action, name string, ok bool) {
	if operationID == "" {
		return "", "", "", false
	}
	m := rpcNameRe.FindStringSubmatch(operationID)
	if len(m) < 5 {
		return "", "", "", false
	}
	// Take the non-empty service capture group
	if m[1] != "" {
		service = m[1]
	} else if m[2] != "" {
		service = m[2]
	} else {
		return "", "", "", false
	}

	actionRaw := m[3]
	nameRaw := m[4]

	if nameRaw == "" {
		// Try to split out the name from actionRaw at camel-case boundaries
		a, n := c.splitCamelAfterFirstWord(actionRaw)
		action = a
		name = n
	} else {
		action = actionRaw
		name = nameRaw
	}
	return service, action, name, true
}

// splitCamelAfterFirstWord splits a camel-case string into the first capitalized word and the rest.
// For example, ListTaskTypeName -> ("List","TaskTypeName"), List -> ("List","")
func (c *ApiPermissionConverter) splitCamelAfterFirstWord(s string) (first, rest string) {
	if s == "" {
		return "", ""
	}
	for i := 1; i < len(s); i++ {
		ch := s[i]
		if ch >= 'A' && ch <= 'Z' {
			return s[:i], s[i:]
		}
	}
	return s, ""
}

// stripVersionPrefix removes leading /api/ and /vN/ segments from a path.
// For example:
//
//	/api/v1/admin/settings -> admin/settings
//	/admin/api/v1/settings -> settings
//	/v1/users             -> users
//	/v2                  -> ""
func (c *ApiPermissionConverter) stripVersionPrefix(p string) string {
	if strings.TrimSpace(p) == "" {
		return ""
	}
	p = strings.TrimSpace(p)
	p = strings.Trim(p, "/")
	if p == "" {
		return ""
	}

	parts := strings.Split(p, "/")

	// Remove the leading "api"
	if len(parts) > 0 && strings.EqualFold(parts[0], "api") {
		parts = parts[1:]
	}

	// Find the first version segment
	idx := -1
	for i, seg := range parts {
		if segVersionRe.MatchString(seg) {
			idx = i
			break
		}
	}

	// If found within the first two segments (index 0 or 1), remove everything up to and including it
	if idx != -1 && idx <= 1 {
		if idx+1 <= len(parts) {
			parts = parts[idx+1:]
		} else {
			parts = nil
		}
	}

	// Filter out empty segments and any remaining "api"
	var out []string
	for _, seg := range parts {
		seg = strings.TrimSpace(seg)
		if seg == "" || strings.EqualFold(seg, "api") {
			continue
		}
		out = append(out, seg)
	}

	return strings.Join(out, "/")
}

// removePathParams removes parameter segments from a path (e.g., /{id} or /{id}/).
// The result has no leading/trailing slashes; an empty string is returned when the path is empty
// or consists only of parameters.
func (c *ApiPermissionConverter) removePathParams(p string) string {
	if strings.TrimSpace(p) == "" {
		return ""
	}
	p = strings.TrimSpace(p)
	p = strings.Trim(p, "/")
	if p == "" {
		return ""
	}

	parts := strings.Split(p, "/")
	var out []string
	for _, seg := range parts {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		// Skip parameter segments
		if paramSegmentRe.MatchString(seg) {
			continue
		}
		out = append(out, seg)
	}

	return strings.Join(out, "/")
}

// singularizeSegments splits the input on non-alphanumeric characters, applies inflection.Singular
// to each segment, then reassembles them with the original separators.
// For example: `tasks:names` -> `task:name`, `tasks-users` -> `task-user`
func (c *ApiPermissionConverter) singularizeSegments(s string) string {
	if strings.TrimSpace(s) == "" {
		return s
	}

	var b strings.Builder
	var token []rune
	flush := func() {
		if len(token) > 0 {
			t := string(token)
			// Singularize a single token with inflection.Singular
			b.WriteString(inflection.Singular(t))
			token = token[:0]
		}
	}

	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			token = append(token, r)
			continue
		}
		// Non-alphanumeric characters are separators: flush the current token, then write the separator
		flush()
		b.WriteRune(r)
	}
	flush()
	return b.String()
}
