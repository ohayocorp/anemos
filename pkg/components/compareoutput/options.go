package compareoutput

// Replacement normalizes unstable values in relative paths and file contents.
// Pattern uses Go's regular expression syntax; Replacement supports $1 captures.
type Replacement struct {
	Pattern     string
	Replacement string
}

type Options struct {
	// ExpectedPath is the baseline directory. It must not overlap the output directory.
	ExpectedPath string

	// UpdateExpected explicitly replaces the baseline with the current normalized output.
	UpdateExpected bool

	// Replacements are applied in order to actual relative paths and contents only.
	Replacements []Replacement
}

func NewOptions() *Options {
	return &Options{}
}
