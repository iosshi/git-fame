package gitfame

type pacan struct {
	name    string
	lines   int
	commits map[string]struct{}
	files   map[string]struct{}
}

type authorResult struct {
	name    string
	lines   int
	commits int
	files   int
}

type jsonAuthor struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

type Options struct {
	Repo    string
	Rev     string
	Order   string
	UseCmtr bool
	Format  string
	Exts    []string
	Langs   []string
	Excls   []string
	Rests   []string
}

type langDef struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Extensions []string `json:"extensions"`
}
