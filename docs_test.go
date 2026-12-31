package plugins_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestPluginDocsComplete enforces the documentation and Agent Skill contract
// for every plugin listed in catalog.yaml:
//   - docs/<name>/README.md (English) and README.zh-CN.md (Chinese)
//   - skills/<name>/SKILL.md (bilingual Agent Skill)
//   - every option read by the plugin source is mentioned in both READMEs and
//     in the SKILL
//
// It runs with the normal `go test ./...` suite in CI and the release workflow.
func TestPluginDocsComplete(t *testing.T) {
	names := catalogPlugins(t)
	if len(names) == 0 {
		t.Fatal("catalog.yaml lists no plugins")
	}

	dirSet := pluginDirNames(t)
	if diff := setDiff(names, dirSet); diff != "" {
		t.Errorf("catalog.yaml plugins vs plugins/ directories mismatch: %s", diff)
	}
	skillSet := skillDirNames(t)
	if diff := setDiff(names, skillSet); diff != "" {
		t.Errorf("catalog.yaml plugins vs skills/ directories mismatch: %s", diff)
	}
	docSet := docDirNames(t)
	if diff := setDiff(names, docSet); diff != "" {
		t.Errorf("catalog.yaml plugins vs docs/ directories mismatch: %s", diff)
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			enPath := filepath.Join("docs", name, "README.md")
			zhPath := filepath.Join("docs", name, "README.zh-CN.md")
			skillPath := filepath.Join("skills", name, "SKILL.md")

			en := readRequiredFile(t, enPath)
			zh := readRequiredFile(t, zhPath)
			skill := readRequiredFile(t, skillPath)

			options := pluginOptions(t, name)

			checkReadme(t, name, enPath, en, "en")
			checkReadme(t, name, zhPath, zh, "zh")
			checkSkill(t, name, skillPath, skill)
			checkOptionsDocumented(t, name, options, enPath, en)
			checkOptionsDocumented(t, name, options, zhPath, zh)
			checkOptionsDocumented(t, name, options, skillPath, skill)
		})
	}
}

var catalogNameRe = regexp.MustCompile(`(?m)^  - name: ([a-z0-9][a-z0-9-]*)\s*$`)

func catalogPlugins(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("catalog.yaml")
	if err != nil {
		t.Fatalf("read catalog.yaml: %v", err)
	}
	var names []string
	for _, m := range catalogNameRe.FindAllStringSubmatch(string(data), -1) {
		names = append(names, m[1])
	}
	sort.Strings(names)
	return names
}

func pluginDirNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir("plugins")
	if err != nil {
		t.Fatalf("read plugins/: %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "internal" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

func skillDirNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir("skills")
	if err != nil {
		t.Fatalf("read skills/: %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

func docDirNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir("docs")
	if err != nil {
		t.Fatalf("read docs/: %v", err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

func setDiff(a, b []string) string {
	inB := map[string]bool{}
	for _, v := range b {
		inB[v] = true
	}
	inA := map[string]bool{}
	for _, v := range a {
		inA[v] = true
	}
	var left, right []string
	for _, v := range a {
		if !inB[v] {
			left = append(left, v)
		}
	}
	for _, v := range b {
		if !inA[v] {
			right = append(right, v)
		}
	}
	var parts []string
	if len(left) > 0 {
		parts = append(parts, "only in catalog: "+strings.Join(left, ", "))
	}
	if len(right) > 0 {
		parts = append(parts, "only in directory: "+strings.Join(right, ", "))
	}
	return strings.Join(parts, "; ")
}

func readRequiredFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("missing required documentation file %s: %v", path, err)
	}
	s := strings.TrimSpace(strings.ReplaceAll(string(data), "\r\n", "\n"))
	if s == "" {
		t.Fatalf("%s is empty", path)
	}
	return s
}

func checkReadme(t *testing.T, name, path, content, lang string) {
	t.Helper()
	lines := strings.Split(content, "\n")
	first := strings.TrimSpace(lines[0])

	var wantFirst string
	var headings []string
	switch lang {
	case "en":
		wantFirst = "English | [简体中文](README.zh-CN.md)"
		headings = []string{"## Checks and verdicts", "## Dependencies", "## Options", "## Usage examples", "## Notes"}
	case "zh":
		wantFirst = "[English](README.md) | 简体中文"
		headings = []string{"## 检查项与判定", "## 依赖", "## 参数", "## 使用示例", "## 注意事项"}
	default:
		t.Fatalf("unknown readme language %q", lang)
	}
	if first != wantFirst {
		t.Errorf("%s: first line must be %q, got %q", path, wantFirst, first)
	}
	if !regexp.MustCompile(`(?m)^# ` + regexp.QuoteMeta(name) + `\s*$`).MatchString(content) {
		t.Errorf("%s: missing level-1 heading '# %s'", path, name)
	}

	last := -1
	for _, h := range headings {
		idx := strings.Index(content, "\n"+h+"\n")
		if idx < 0 {
			t.Errorf("%s: missing required heading %q", path, h)
			continue
		}
		if idx < last {
			t.Errorf("%s: heading %q is out of order", path, h)
		}
		last = idx
	}
	if len([]rune(content)) < 900 {
		t.Errorf("%s: documentation is too short (%d characters); expected a complete plugin README", path, len([]rune(content)))
	}
	if !strings.Contains(content, "```") {
		t.Errorf("%s: must contain at least one fenced usage example", path)
	}
}

func checkSkill(t *testing.T, name, path, content string) {
	t.Helper()
	if !strings.HasPrefix(content, "---\n") {
		t.Fatalf("%s: must start with YAML frontmatter delimited by ---", path)
	}
	rest := content[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		t.Fatalf("%s: missing closing --- of YAML frontmatter", path)
	}
	front := rest[:end]
	body := rest[end+len("\n---\n"):]

	frontName := ""
	description := ""
	for _, line := range strings.Split(front, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "name:") {
			frontName = strings.TrimSpace(strings.TrimPrefix(line, "name:"))
			frontName = strings.Trim(frontName, `"'`)
		}
		if strings.HasPrefix(line, "description:") {
			description = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
			description = strings.Trim(description, `"'`)
		}
	}
	if frontName != name {
		t.Errorf("%s: frontmatter name must be %q, got %q", path, name, frontName)
	}
	if len([]rune(description)) < 10 {
		t.Errorf("%s: frontmatter description must be a non-empty one-line description", path)
	}

	enIdx := strings.Index(body, "\n## English\n")
	zhIdx := strings.Index(body, "\n## 中文\n")
	if enIdx < 0 {
		t.Errorf("%s: missing '## English' section", path)
	}
	if zhIdx < 0 {
		t.Errorf("%s: missing '## 中文' section", path)
	}
	if enIdx >= 0 && zhIdx >= 0 && zhIdx < enIdx {
		t.Errorf("%s: '## English' must come before '## 中文'", path)
	}
	if !regexp.MustCompile(`(?m)^# ` + regexp.QuoteMeta(name) + `\s*$`).MatchString(body[:max(enIdx, 0)]) {
		t.Errorf("%s: missing level-1 heading '# %s' before the language sections", path, name)
	}

	for _, link := range []string{"../../docs/" + name + "/README.md", "../../docs/" + name + "/README.zh-CN.md"} {
		if !strings.Contains(body, link) {
			t.Errorf("%s: must link to %s", path, link)
		}
	}

	if enIdx >= 0 {
		enBody := body[enIdx:]
		if zhIdx > enIdx {
			enBody = body[enIdx:zhIdx]
		}
		if len([]rune(strings.TrimSpace(enBody))) < 500 {
			t.Errorf("%s: '## English' section is too short", path)
		}
	}
	if zhIdx >= 0 {
		zhBody := body[zhIdx:]
		if len([]rune(strings.TrimSpace(zhBody))) < 500 {
			t.Errorf("%s: '## 中文' section is too short", path)
		}
	}
}

var (
	// check.IntOption(env.Options, "key", ...), plugin.OptionString(env.Options, "key"), ...
	optionCallRe = regexp.MustCompile(`(?:check\.|plugin\.)?(?:Int|Float|Bool|String|Strings|Map|Option(?:String|Strings|Int|Float))Option\(\s*(?:env\.)?Options\s*,\s*"([^"]+)"`)
	// plugin.OptionString(options, "key") (e.g. iperf2 planning helpers).
	sdkOptionRe = regexp.MustCompile(`(?:plugin\.)?Option(?:String|Strings|Int|Float)\(\s*(?:env\.)?[Oo]ptions\s*,\s*"([^"]+)"`)
	// Local wrappers such as intOpt(env.Options, "workers", 0) or optionInt(env.Options, "port", 5001).
	localOptionRe = regexp.MustCompile(`(?:intOpt|strOpt|floatOpt|boolOpt|option(?:Int|Str|Float|Bool))\(\s*(?:env\.)?[Oo]ptions\s*,\s*"([^"]+)"`)
	// Direct map reads such as env.Options["mountPoint"].
	optionIndexRe = regexp.MustCompile(`env\.Options\[\s*"([^"]+)"\s*\]`)
	// Key lists iterated by helpers such as iperf2's thresholdOrDefault.
	optionKeyListRe = regexp.MustCompile(`for _, key := range \[\]string\{([^}]*)\}`)
	quotedRe        = regexp.MustCompile(`"([^"]+)"`)
)

// pluginOptions extracts the option keys a plugin reads from its non-test
// sources so the docs gate catches an option that was added to code without
// being documented.
func pluginOptions(t *testing.T, name string) []string {
	t.Helper()
	dir := filepath.Join("plugins", name)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	found := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		src := string(data)
		for _, re := range []*regexp.Regexp{optionCallRe, sdkOptionRe, localOptionRe, optionIndexRe} {
			for _, m := range re.FindAllStringSubmatch(src, -1) {
				found[m[1]] = true
			}
		}
		for _, m := range optionKeyListRe.FindAllStringSubmatch(src, -1) {
			for _, q := range quotedRe.FindAllStringSubmatch(m[1], -1) {
				found[q[1]] = true
			}
		}
		if strings.Contains(src, "BaselineOverride(") {
			// The SDK helper reads baselineMbps or a per-NIC baseline map.
			found["baselineMbps"] = true
		}
	}
	keys := make([]string, 0, len(found))
	for k := range found {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func checkOptionsDocumented(t *testing.T, name string, options []string, path, content string) {
	t.Helper()
	for _, opt := range options {
		re := regexp.MustCompile(`(^|[^A-Za-z0-9_-])` + regexp.QuoteMeta(opt) + `([^A-Za-z0-9_-]|$)`)
		if !re.MatchString(content) {
			t.Errorf("%s: option %q is read by plugins/%s but is not documented", path, opt, name)
		}
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
