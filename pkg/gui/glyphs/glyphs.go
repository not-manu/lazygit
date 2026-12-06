package glyphs

var (
	Expanded    string
	Collapsed   string
	RenamedTo   string
	RepoBranch  string
	UpToDate    string
	Ahead       string
	Behind      string
	Selected    string
	RadioOn     string
	Passing     string
	Failing     string
	Pending     string
	Expected    string
	PullRequest string
	Scrollbar   rune
	Commit      rune
	Merge       rune
)

var ascii bool

func init() {
	SetASCII(false)
}

func SetASCII(enabled bool) {
	ascii = enabled
	if enabled {
		Expanded, Collapsed = "-", "+"
		RenamedTo, RepoBranch = " -> ", "@"
		UpToDate, Ahead, Behind = "=", "^", "v"
		Selected, RadioOn = "x", "*"
		Passing, Failing, Pending, Expected, PullRequest = "+", "x", "*", "o", "#"
		Scrollbar, Commit, Merge = '#', '*', 'M'
		return
	}
	Expanded, Collapsed = "▼", "▶"
	RenamedTo, RepoBranch = " → ", " → "
	UpToDate, Ahead, Behind = "✓", "↑", "↓"
	Selected, RadioOn = "✓", "•"
	Passing, Failing, Pending, Expected, PullRequest = "✓", "✗", "●", "○", "●"
	Scrollbar, Commit, Merge = '▐', '○', '◎'
}

func IsASCII() bool {
	return ascii
}
