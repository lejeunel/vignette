package globals

var (
	Version     = "dev"
	Commit      = "unknown"
	Date        = "unknown"
	RepoURL     = "https://github.com/lejeunel/vignette"
	DocsURL     = "https://lejeunel.github.io/vignette/"
	PackageName = "vignette"
	AppName     = "ImageAnnotator"
)

type Info struct {
	Version string
	Date    string
}
