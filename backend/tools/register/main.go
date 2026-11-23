// register injects the registration code for a new CRUD module into the hand-written wiring
// files in one pass, replacing the old Wire-era "edit wire set + make wire" automation.
// Injection points are the register:* anchor comments in each file:
//
//	Domain service (BFF without a repo is also supported): cmd/server/wiring.go  repo (service client) line / service line / service argument
//	                                   internal/server/{grpc,rest}*.go  service parameter / route registration call
//
// Only the standard form is covered (data.New<Ent>Repo(ctx, entClient) /
// service.New<Ent>Service(ctx, <ent>Repo); the BFF form uses data/client's
// New<Ent>ServiceClient and the corresponding HTTP registration); modules with more
// dependencies need their injected lines adjusted manually.
//
// Usage:
//
//	go run ./tools/register -entity sprint -svc kanban          # repo + service + gRPC registration
//	go run ./tools/register -entity me -svc front               # BFF client + service + REST registration
//	go run ./tools/register -entity collection -svc app -pkg contentV1   # specify route package alias
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

type patch struct {
	path    string   // target file
	anchors []string // [anchor line, injected line] pairs; after the first anchor is hit, insert the corresponding line below it
	skipIf  string   // skip if the file already contains this fragment (multiple values separated by |) for idempotency
}

var reRouteAlias = regexp.MustCompile(`([A-Za-z0-9_]+)\.Register[A-Za-z0-9_]*Service(?:Server|HTTPServer)\(`)

func main() {
	entity := flag.String("entity", "", "Module name: sprint / dict_entry / dictEntry all work")
	svc := flag.String("svc", "", "Target service directory: kanban / front / dict ...")
	pkg := flag.String("pkg", "", "Route package alias; auto-detected from existing Register calls by default")
	flag.Parse()

	if *entity == "" || *svc == "" {
		flag.Usage()
		os.Exit(2)
	}
	base := filepath.Join("app", *svc, "service")
	if _, err := os.Stat(base); err != nil {
		fmt.Fprintf(os.Stderr, "register: service directory %s does not exist(-svc takes <name> from app/<name>)\n", base)
		os.Exit(2)
	}

	typ := pascal(*entity)
	name := lowerName(typ)
	wiringPath := filepath.Join(base, "cmd", "server", "wiring.go")

	// Server file: the one containing the register:{grpc,rest}-param anchor
	serverPath, flavor, err := findServerFile(base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "register:", err)
		os.Exit(1)
	}

	// Route package alias: prefer -pkg; otherwise detect it from existing Register calls
	routePkg := *pkg
	if routePkg == "" {
		routePkg, err = detectRoutePkg(serverPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "register:", err)
			os.Exit(1)
		}
	}

	registerFn := "Register" + typ + "ServiceServer"
	if flavor == "rest" {
		registerFn = "Register" + typ + "ServiceHTTPServer"
	}
	routeLine := "\t" + routePkg + "." + registerFn + "(srv, " + name + "Service)"
	argAnchor := "// register:grpc-arg ── append new module service arguments after this line(make register tool anchor; do not delete)"
	paramAnchor := "// register:grpc-param ── append new module service parameters after this line(make register tool anchor; do not delete)"
	if flavor == "rest" {
		argAnchor = "// register:rest-arg ── append new module service arguments after this line(make register tool anchor; do not delete)"
		paramAnchor = "// register:rest-param ── append new module service parameters after this line(make register tool anchor; do not delete)"
	}

	// Either the repo line (domain service) or the service client line (BFF), decided by the anchors in wiring.go
	repoAnchor := "// ── register:repo ── register new module repositories after this line(make register tool anchor; do not delete)"
	clientAnchor := "// ── register:client ── register new module service clients after this line(make register tool anchor; do not delete)"
	repoLine := "\t" + name + "Repo := data.New" + typ + "Repo(ctx, entClient)"
	repoSkip := "data.New" + typ + "Repo("
	clientLine := "\t" + name + "ServiceClient := data.New" + typ + "ServiceClient(ctx, discovery)"
	clientSkip := "data.New" + typ + "ServiceClient("

	if err := apply(
		// Repo (service client) construction line: injected at the end of the repo (client) section
		patch{
			path: wiringPath,
			anchors: []string{
				repoAnchor, repoLine, clientAnchor, clientLine,
			},
			skipIf: repoSkip + "|" + clientSkip,
		},
		// Service construction line: injected at the end of the service section
		patch{
			path: wiringPath,
			anchors: []string{
				"// ── register:service ── register new module services after this line(make register tool anchor; do not delete)",
				serviceLine(name, typ, hasAnchor(wiringPath, repoAnchor)),
			},
			skipIf: "service.New" + typ + "Service(",
		},
		// Service argument (inside the NewGrpcServer / NewRestServer call)
		patch{
			path: wiringPath,
			anchors: []string{
				argAnchor,
				"\t\t" + name + "Service,",
			},
			skipIf: "\t\t" + name + "Service,",
		},
		// Server file parameters
		patch{
			path: serverPath,
			anchors: []string{
				paramAnchor,
				"\t" + name + "Service *service." + typ + "Service,",
			},
			skipIf: name + "Service *service." + typ + "Service,",
		},
		// Server file route registration
		patch{
			path: serverPath,
			anchors: []string{
				routeAnchor(flavor),
				routeLine,
			},
			skipIf: registerFn + "(srv, " + name + "Service)",
		},
	); err != nil {
		fmt.Fprintln(os.Stderr, "register:", err)
		os.Exit(1)
	}

	fmt.Printf("Registered %s(%s):\n"+
		"  %s (repo|client / service / arguments)\n"+
		"  %s (param / route)\n"+
		"Next: implement internal/data/%s_repo.go and internal/service/%s_service.go, then run go build.\n",
		typ, *svc, wiringPath, serverPath, lowerName(typ), lowerName(typ))
}

// serviceLine generates the service construction line: domain services depend on a repo, BFFs on a service client.
// Both forms are injected at their respective section anchors in wiring.go; here we decide based on anchor presence.
func serviceLine(name, typ string, hasRepo bool) string {
	if hasRepo {
		return "\t" + name + "Service := service.New" + typ + "Service(ctx, " + name + "Repo)"
	}
	return "\t" + name + "Service := service.New" + typ + "Service(ctx, " + name + "ServiceClient)"
}

func routeAnchor(flavor string) string {
	if flavor == "rest" {
		return "// register:rest-route ── register new module service routes after this line(make register tool anchor; do not delete)"
	}
	return "// register:grpc-route ── register new module service routes after this line(make register tool anchor; do not delete)"
}

// findServerFile finds the server file under internal/server that contains the register:param anchor,
// and determines the registration flavor (grpc / rest) from the anchor.
func findServerFile(base string) (path, flavor string, err error) {
	dir := filepath.Join(base, "internal", "server")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", err
	}
	var grpcHits, restHits []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", "", err
		}
		s := string(content)
		if strings.Contains(s, "// register:grpc-param") {
			grpcHits = append(grpcHits, filepath.Join(dir, name))
		}
		if strings.Contains(s, "// register:rest-param") {
			restHits = append(restHits, filepath.Join(dir, name))
		}
	}
	hits := grpcHits
	flavor = "grpc"
	if len(hits) == 0 {
		hits, flavor = restHits, "rest"
	}
	if len(hits) == 0 {
		return "", "", fmt.Errorf("register:param anchor file not found under %s", dir)
	}
	if len(hits) > 1 {
		fmt.Fprintf(os.Stderr, "register: multiple candidate files %v,using the first\n", hits)
	}
	return hits[0], flavor, nil
}

// detectRoutePkg detects the route package alias from existing Register calls in the server file.
func detectRoutePkg(serverPath string) (string, error) {
	raw, err := os.ReadFile(serverPath)
	if err != nil {
		return "", err
	}
	m := reRouteAlias.FindStringSubmatch(string(raw))
	if m == nil {
		return "", fmt.Errorf("%s: route package alias not detected; specify it with -pkg", serverPath)
	}
	return m[1], nil
}

func hasAnchor(path, anchor string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(string(raw), anchor)
}

// apply applies each patch in order; multiple patches on the same file take effect sequentially, with idempotency guaranteed by skipIf.
func apply(patches ...patch) error {
	for _, p := range patches {
		if err := applyOne(p); err != nil {
			return err
		}
	}
	return nil
}

func applyOne(p patch) error {
	raw, err := os.ReadFile(p.path)
	if err != nil {
		return err
	}
	content := string(raw)
	for _, skip := range strings.Split(p.skipIf, "|") {
		if skip != "" && strings.Contains(content, skip) {
			return nil // already registered, skip for idempotency
		}
	}

	eol := "\n"
	if strings.Contains(content, "\r\n") {
		eol = "\r\n"
	}
	lines := strings.Split(content, eol)

	for i := 0; i+1 < len(p.anchors); i += 2 {
		anchor, line := p.anchors[i], p.anchors[i+1]
		at := indexOfAnchor(lines, anchor)
		if at < 0 {
			continue
		}
		out := make([]string, 0, len(lines)+1)
		out = append(out, lines[:at+1]...)
		out = append(out, line)
		out = append(out, lines[at+1:]...)
		return os.WriteFile(p.path, []byte(strings.Join(out, eol)), 0o644)
	}
	return fmt.Errorf("%s: registration anchor not found %q,check whether the anchor comment was moved or deleted", p.path, p.anchors[0])
}

func indexOfAnchor(lines []string, anchor string) int {
	for i, line := range lines {
		if strings.TrimSpace(line) == anchor {
			return i
		}
	}
	return -1
}

// pascal normalizes sprint / dict_entry / dictEntry into a PascalCase entity name.
func pascal(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	var b strings.Builder
	for _, p := range parts {
		r := []rune(p)
		b.WriteRune(unicode.ToUpper(r[0]))
		b.WriteString(string(r[1:]))
	}
	out := b.String()
	if out == "" {
		return s
	}
	return out
}

func lowerName(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return string(unicode.ToLower(r[0])) + string(r[1:])
}
