package identity

import "runtime"

var (
	name      = "rdutil"
	version   = "unknown"
	commit    = "unknown"
	buildDate = "unknown"
	dirtyFlag = "unknown" // "true", "false" or "unknown"
)

var (
	goVersion = runtime.Version()
	platform  = runtime.GOOS + "/" + runtime.GOARCH
	dirty     = dirtyFlag == "true"
	summary   = name + " " + version + " " + commit + " " + buildDate + " (" + goVersion + " " + platform + ")"
	userAgent = name + "/" + version + " (" + runtime.GOOS + "; " + runtime.GOARCH + ") " + goVersion + " commit/" + commit
)

func Name() string { return name }

func Version() string { return version }

func Commit() string { return commit }

func BuildDate() string { return buildDate }

func Dirty() string { return dirtyFlag }

func IsDirty() bool { return dirty }

func GoVersion() string { return goVersion }

func Platform() string { return platform }

func Summary() string { return summary }

func UserAgent() string { return userAgent }
