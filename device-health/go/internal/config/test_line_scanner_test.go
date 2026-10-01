package config

type testLineScanner struct {
	lines []string
	index int
}

func newTestLineScanner(lines []string) *testLineScanner {
	return &testLineScanner{lines, -1}
}

func (ts *testLineScanner) Scan() bool {
	if ts.index < len(ts.lines)-1 {
		ts.index = ts.index + 1
		return true
	} else {
		return false
	}
}

func (ts *testLineScanner) Text() string {
	if ts.index < len(ts.lines) && ts.index >= 0 {
		return ts.lines[ts.index]
	}
	return ""
}

func (ts *testLineScanner) LineNumber() int {
	return ts.index + 1
}

func (ts *testLineScanner) EOL() bool {
	return ts.index >= len(ts.lines)
}

func intersectCount(setA, setB map[string]struct{}) int {
	// Performance optimization: iterate over the smaller set
	if len(setA) > len(setB) {
		setA, setB = setB, setA
	}

	result := 0

	// Loop through the smaller set and check the larger set
	for key := range setA {
		if _, exists := setB[key]; exists {
			result++
		}
	}

	return result
}

func setFromList(items []string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}

func filterTags(configLines []namedConfigLine, tags map[string]struct{}) []namedConfigLine {
	filteredLines := make([]namedConfigLine, 0, len(configLines))
	for _, configLine := range configLines {
		if intersectCount(tags, configLine.tags) == 0 {
			filteredLines = append(filteredLines, configLine)
		}
	}
	return filteredLines
}

func buildConfig(skipList []string, filterList []string, replacements map[string]string, additions []string) []string {
	configLines := filterTags(testConfig, setFromList(filterList))
	skips := setFromList(skipList)
	lines := make([]string, 0, len(configLines))
	for _, configLine := range configLines {
		if _, ok := skips[configLine.name]; ok {
			continue
		} else {
			if replacement, found := replacements[configLine.name]; found {
				lines = append(lines, replacement)
			} else {
				lines = append(lines, configLine.line)
			}
		}
	}
	for _, addition := range additions {
		lines = append(lines, addition)
	}
	return lines
}
