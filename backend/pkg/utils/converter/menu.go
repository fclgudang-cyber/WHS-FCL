package converter

import (
	"github.com/Mikdad-Force/Ghost/pkg/constants"
	"strings"
	"unicode"

	"github.com/jinzhu/inflection"
	"github.com/tx7do/go-utils/trans"

	permissionV1 "github.com/Mikdad-Force/Ghost/api/gen/go/permission/service/v1"
)

type MenuPermissionConverter struct {
}

func NewMenuPermissionConverter() *MenuPermissionConverter {
	return &MenuPermissionConverter{}
}

// ConvertCode converts a menu's full path and type into a permission code
func (c *MenuPermissionConverter) ConvertCode(path, title string, typ permissionV1.Menu_Type) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}

	// Remove leading and trailing slashes from the path
	path = strings.Trim(path, "/")
	if path == "" {
		return ""
	}

	paths := strings.Split(path, "/")
	if len(paths) == 0 {
		return ""
	}

	if len(paths) > 1 {
		paths = paths[1:]
	}

	newPaths := paths[:0]
	for _, p := range paths {
		p = strings.TrimSpace(p)
		p = inflection.Singular(p)
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, ":") {
			continue
		}
		newPaths = append(newPaths, p)
	}
	paths = newPaths

	// Join path segments with ':' as the permission subject
	permBase := strings.Join(paths, ":")

	// Decide whether to add an action suffix based on the menu type
	action := c.typeToAction(title, typ)
	if action == "" {
		return permBase
	}

	return permBase + ":" + action
}

// ComposeMenuPaths recursively composes the path of each menu in menus and writes it back to
// the menu's Path field (*string).
// - menus: the slice of menus to process (modified in place)
// Behavior:
// 1. Use an id->menu map for quick parent lookups.
// 2. Compute each node's full path using recursion + memoization (trim slashes and join with '/').
// 3. If the parent id is 0 or the parent does not exist, treat it as a root path (use only its own path part).
// 4. If a self-reference or cycle occurs, treat the node as using only its own path.
func (c *MenuPermissionConverter) ComposeMenuPaths(menus []*permissionV1.Menu) {
	// Build the id -> menu map
	m := make(map[uint32]*permissionV1.Menu, len(menus))
	for _, mi := range menus {
		m[mi.GetId()] = mi
	}

	// Memoized results: id -> fullPath
	memo := make(map[uint32]string, len(menus))

	var compute func(id uint32, seen map[uint32]bool) string
	compute = func(id uint32, seen map[uint32]bool) string {
		// Already computed
		if v, ok := memo[id]; ok {
			return v
		}
		// Cycle detection
		if seen[id] {
			memo[id] = strings.Trim(m[id].GetPath(), "/")
			return memo[id]
		}
		menu, ok := m[id]
		if !ok {
			memo[id] = ""
			return ""
		}

		seen[id] = true
		defer delete(seen, id)

		part := menu.GetPath()
		parentId := menu.GetParentId()
		// Root node or no parent
		if parentId == 0 || parentId == id {
			memo[id] = part
			return memo[id]
		}
		parent, ok := m[parentId]
		if !ok {
			memo[id] = part
			return memo[id]
		}

		parentFull := compute(parent.GetId(), seen)
		var fullPath string
		switch {
		case parentFull == "":
			fullPath = part
		case part == "":
			fullPath = parentFull
		default:
			fullPath = parentFull + "/" + part
		}
		memo[id] = fullPath
		return fullPath
	}

	// Compute and write back the Path field for each menu
	for _, menu := range menus {
		id := menu.GetId()
		fullPath := compute(id, map[uint32]bool{})
		//log.Infof("Menu ID %d full path: %s", id, fullPath)
		// Write back as a pointer to a string
		menu.Path = trans.Ptr(fullPath)
	}
}

// typeToAction converts a Menu_Type to an action string
func (c *MenuPermissionConverter) typeToAction(title string, typ permissionV1.Menu_Type) string {

	switch typ {
	case permissionV1.Menu_CATALOG:
		return "dir"
	case permissionV1.Menu_MENU:
		return "view"
	case permissionV1.Menu_BUTTON:
		return c.buttonAction(title)
	case permissionV1.Menu_EMBEDDED:
		return "view"
	case permissionV1.Menu_LINK:
		return "jump"
	default:
		return ""
	}
}

// buttonAction generates an action identifier from a button's title and type
func (c *MenuPermissionConverter) buttonAction(title string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return "act"
	}

	title = strings.ToLower(title)

	addKeys := []string{
		"add",
		"addto",
		"add+",
		"create",
		"new",
		"plus",
		"append",
		"Add",
		"Add",
		"Create",
	}
	editKeys := []string{
		"edit",
		"update",
		"modify",
		"save",
		"patch",
		"Save",
		"Modify",
		"Update",
		"Edit",
	}
	deleteKeys := []string{
		"delete",
		"del",
		"remove",
		"destroy",
		"drop",
		"discard",
		"trash",
		"Delete",
		"Remove",
		"Deprecate",
		"Clear",
	}
	exportKeys := []string{
		"export",
		"download",
		"exportcsv",
		"exportexcel",
		"Export",
		"Download",
		"Export as",
	}
	importKeys := []string{
		"import",
		"importcsv",
		"importexcel",
		"Import",
		"Import as",
	}

	if matchAnyKeyword(title, addKeys) {
		return "create"
	}
	if matchAnyKeyword(title, editKeys) {
		return "edit"
	}
	if matchAnyKeyword(title, deleteKeys) {
		return "delete"
	}
	if matchAnyKeyword(title, importKeys) {
		return "import"
	}
	if matchAnyKeyword(title, exportKeys) {
		return "export"
	}

	return "act"
}

// matchAnyKeyword first matches tokens exactly/by prefix, then falls back to substring matching
func matchAnyKeyword(title string, keys []string) bool {
	tokens := tokenize(title)

	for _, k := range keys {
		k = strings.ToLower(k)
		for _, tk := range tokens {
			if tk == k || strings.HasPrefix(tk, k) {
				return true
			}
		}
	}
	// Fallback: the whole string contains the keyword
	for _, k := range keys {
		if strings.Contains(title, strings.ToLower(k)) {
			return true
		}
	}
	return false
}

// tokenize splits on non-alphanumeric characters and returns lowercase tokens
func tokenize(s string) []string {
	var buf []rune
	var out []string
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			buf = append(buf, unicode.ToLower(r))
			continue
		}
		if len(buf) > 0 {
			out = append(out, string(buf))
			buf = buf[:0]
		}
	}
	if len(buf) > 0 {
		out = append(out, string(buf))
	}
	return out
}

// MenuPathToModuleName extracts the module name from a menu path
func (c *MenuPermissionConverter) MenuPathToModuleName(menuPath string) string {
	var module string
	pathParts := strings.Split(menuPath, "/")
	if len(pathParts) > 1 {
		module = strings.TrimSpace(pathParts[1])
	}
	if module == "" {
		module = constants.DefaultBizPermissionModule
	}
	return module
}
