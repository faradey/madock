package all

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/faradey/madock/v4/src/command"
)

// The documentation is read in order: every page links to the one before it and
// the one after it, and docs/README.md lists them all. Nothing breaks when a page
// falls off that route. It is still there, and nobody finds it. So the route is
// tested like code.

const (
	docsDir   = "../../../docs"
	docsIndex = "README.md"
	docsFirst = "how_it_works.md"
	docsLast  = "testing.md"
)

// exampleCommands are commands the documentation defines itself, to show how a
// project gets one of its own.
var exampleCommands = map[string]bool{"c:i": true}

type docsPage struct {
	prose   []string // lines, the fenced code emptied
	code    []string // fenced lines and inline code spans, "line: text"
	anchors map[string]bool
}

type docsFooter struct{ back, next string }

var (
	docsLink    = regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
	docsHeading = regexp.MustCompile(`^#{1,6}\s+(.*)$`)
	docsFence   = regexp.MustCompile("^\\s*(```|~~~)")
	docsSpan    = regexp.MustCompile("`([^`]+)`")
	docsNotSlug = regexp.MustCompile(`[^\p{L}\p{N}_\- ]`)
	docsBack    = regexp.MustCompile(`\*\*Back:\*\* \[[^\]]+\]\(([^)#]+)\)`)
	docsNext    = regexp.MustCompile(`\*\*Next:\*\* \[[^\]]+\]\(([^)#]+)\)`)
	// Where a shell would take it for a command: at the start, or after what
	// separates commands. "A warning only: madock starts it" is not one.
	docsCommand   = regexp.MustCompile(`(?:^\s*|[;&|("]\s*|\$ )madock ([a-z][a-z0-9:_-]*)`)
	docsShComment = regexp.MustCompile(`(^|\s)#\s.*$`)
)

// githubSlug is the anchor GitHub gives a heading.
func githubSlug(heading string) string {
	heading = docsLink.ReplaceAllStringFunc(heading, func(link string) string {
		return link[1:strings.Index(link, "]")]
	})
	heading = strings.ToLower(strings.TrimSpace(heading))
	return strings.ReplaceAll(docsNotSlug.ReplaceAllString(heading, ""), " ", "-")
}

func parseDocsPage(body string) docsPage {
	page := docsPage{anchors: map[string]bool{}}
	fenced := false
	for i, line := range strings.Split(body, "\n") {
		if docsFence.MatchString(line) {
			fenced = !fenced
			page.prose = append(page.prose, "")
			continue
		}
		if fenced {
			page.prose = append(page.prose, "")
			page.code = append(page.code, fmt.Sprintf("%d: %s", i+1, docsShComment.ReplaceAllString(line, "")))
			continue
		}
		page.prose = append(page.prose, line)
		if m := docsHeading.FindStringSubmatch(line); m != nil {
			slug := githubSlug(m[1])
			for n, unique := 1, slug; ; n++ {
				if !page.anchors[unique] {
					page.anchors[unique] = true
					break
				}
				unique = fmt.Sprintf("%s-%d", slug, n)
			}
		}
		for _, m := range docsSpan.FindAllStringSubmatch(line, -1) {
			page.code = append(page.code, fmt.Sprintf("%d: %s", i+1, m[1]))
		}
	}
	return page
}

// readDocs returns docs/*.md by file name, and the repository's own README as
// "../README.md".
func readDocs(t *testing.T) map[string]docsPage {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(docsDir, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) < 40 {
		t.Fatalf("only %d pages in %s: the test is not looking where the docs are", len(files), docsDir)
	}
	pages := map[string]docsPage{}
	for _, file := range append(files, filepath.Join(docsDir, "..", "README.md")) {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		name, _ := filepath.Rel(docsDir, file)
		pages[filepath.ToSlash(name)] = parseDocsPage(string(body))
	}
	return pages
}

func sortedPages(pages map[string]docsPage) []string {
	var names []string
	for name := range pages {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// brokenDocsLinks checks links between files and to headings. Addresses on the
// web are left alone: a test must not fail because somebody's site is down.
func brokenDocsLinks(pages map[string]docsPage, exists func(string) bool) []string {
	var broken []string
	for _, name := range sortedPages(pages) {
		for i, line := range pages[name].prose {
			for _, m := range docsLink.FindAllStringSubmatch(docsSpan.ReplaceAllString(line, "x"), -1) {
				if strings.Contains(m[1], ":") {
					continue
				}
				path, anchor, _ := strings.Cut(m[1], "#")
				target := name
				if path != "" {
					target = filepath.ToSlash(filepath.Join(filepath.Dir(name), path))
				}
				page, isPage := pages[target]
				switch {
				case !isPage && !exists(target):
					broken = append(broken, fmt.Sprintf("%s:%d: %s: no such file", name, i+1, m[1]))
				case isPage && anchor != "" && !page.anchors[anchor]:
					broken = append(broken, fmt.Sprintf("%s:%d: %s: no such heading", name, i+1, m[1]))
				}
			}
		}
	}
	return broken
}

func footerOf(page docsPage) docsFooter {
	var footer docsFooter
	for _, line := range page.prose {
		if m := docsBack.FindStringSubmatch(line); m != nil {
			footer.back = m[1]
		}
		if m := docsNext.FindStringSubmatch(line); m != nil {
			footer.next = m[1]
		}
	}
	return footer
}

// docsRouteProblems follows the footers. A platform page is a side road: it comes
// back to the route by its own Next, and the route does not lead through it. So a
// page needs both links and a way to the last page, and only the pages on the
// route have to agree with each other.
func docsRouteProblems(pages map[string]docsPage) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	listed := map[string]bool{}
	for _, line := range pages[docsIndex].prose {
		for _, m := range docsLink.FindAllStringSubmatch(line, -1) {
			path, _, _ := strings.Cut(m[1], "#")
			listed[path] = true
		}
	}
	for _, name := range sortedPages(pages) {
		if name == docsIndex || strings.HasPrefix(name, "../") {
			continue
		}
		if !listed[name] {
			add("%s is not in docs/%s", name, docsIndex)
		}
		footer := footerOf(pages[name])
		if footer.back == "" && name != docsFirst {
			add("%s has no Back link", name)
		}
		if footer.next == "" && name != docsLast {
			add("%s has no Next link: a dead end", name)
		}
		seen := map[string]bool{}
		at := name
		for at != docsLast && at != "" {
			if seen[at] {
				add("%s: Next leads in a circle, through %s again", name, at)
				break
			}
			seen[at] = true
			at = footerOf(pages[at]).next
		}
	}
	for at, steps := docsFirst, 0; at != docsLast && steps < len(pages); steps++ {
		next := footerOf(pages[at]).next
		if next == "" {
			break
		}
		if back := footerOf(pages[next]).back; back != at {
			add("%s goes on to %s, whose Back is %q", at, next, back)
		}
		at = next
	}
	return problems
}

func unknownDocsCommands(pages map[string]docsPage, known func(string) bool) []string {
	var unknown []string
	for _, name := range sortedPages(pages) {
		for _, line := range pages[name].code {
			number, text, _ := strings.Cut(line, ": ")
			for _, m := range docsCommand.FindAllStringSubmatch(text, -1) {
				if !known(m[1]) && !exampleCommands[m[1]] {
					unknown = append(unknown, fmt.Sprintf("%s:%s: madock %s", name, number, m[1]))
				}
			}
		}
	}
	return unknown
}

func TestDocsLinksLeadSomewhere(t *testing.T) {
	exists := func(target string) bool {
		_, err := os.Stat(filepath.Join(docsDir, target))
		return err == nil
	}
	for _, problem := range brokenDocsLinks(readDocs(t), exists) {
		t.Error(problem)
	}
}

func TestDocsReadAsOneRoute(t *testing.T) {
	for _, problem := range docsRouteProblems(readDocs(t)) {
		t.Error(problem)
	}
}

func TestDocsNameOnlyCommandsThatExist(t *testing.T) {
	known := func(name string) bool {
		_, ok := command.Get(name)
		return ok
	}
	if !known("rebuild") {
		t.Fatal("rebuild is not in the registry: the test is not looking at it")
	}
	pages := readDocs(t)
	commands := 0
	for _, page := range pages {
		for _, line := range page.code {
			_, text, _ := strings.Cut(line, ": ")
			commands += len(docsCommand.FindAllString(text, -1))
		}
	}
	if commands < 300 {
		t.Fatalf("only %d commands found in the docs: the test does not see the code blocks", commands)
	}
	for _, problem := range unknownDocsCommands(pages, known) {
		t.Errorf("%s: no such command", problem)
	}
}
