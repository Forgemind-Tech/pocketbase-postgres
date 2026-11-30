module github.com/pocketbase/pocketbase

// Patch-pinned rather than upstream's bare "1.27", which any 1.27.x toolchain
// satisfies. The minimum tracks the Go releases carrying security fixes that
// matter to a PocketBase server, so building with an older toolchain is a build
// error instead of a silently unpatched binary:
//
//   1.27.2 - net/http fixes, including a DoS
//   1.27.3 - certificate verification fix after the eMudhra CA compromise
//
// A separate "toolchain" directive is redundant once this line carries the
// patch version - "go mod tidy" removes it - so do not re-add one.
go 1.27.3

require (
	github.com/disintegration/imaging v1.6.2
	github.com/domodwyer/mailyak/v3 v3.6.2
	github.com/dop251/goja v0.0.0-20261021140635-64adc8bb4d51
	github.com/dop251/goja_nodejs v0.0.0-20260212111938-1f56ff5bcf14
	github.com/fatih/color v1.19.0
	github.com/fsnotify/fsnotify v1.10.1
	github.com/gabriel-vasile/mimetype v1.4.15
	github.com/ganigeorgiev/fexpr v0.6.0
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/jackc/pgx/v5 v5.10.0
	github.com/pocketbase/dbx v1.12.0
	github.com/pocketbase/ozzo-validation/v4 v4.3.0
	github.com/pocketbase/tygoja v0.1.0
	github.com/spf13/cast v1.10.0
	github.com/spf13/cobra v1.10.2
	golang.org/x/crypto v0.58.0
	golang.org/x/image v0.47.0
	// Ahead of upstream v0.40.6, which pins v0.61.0. v0.62.0 carries the fix
	// for CVE-2026-78661 (HIGH), a denial of service in the x/net/html parser.
	// It is reachable here: html.Parse runs over stored record content through
	// the excerpt() field modifier in tools/picker, so any user who can write a
	// text field can reach it, and over templates in tools/mailer.
	//
	// The same release fixes CVE-2026-97045, an XSS in the renderer, which is
	// NOT reachable here - html.Render is never called anywhere in the tree.
	//
	// This is the one place golang.org/x/* deliberately diverges from upstream;
	// see CHANGELOG_FORK.md. Do not "fix" it back to match upstream.
	golang.org/x/net v0.62.0
	golang.org/x/oauth2 v0.37.0
	golang.org/x/sync v0.24.0
)

require (
	github.com/asaskevich/govalidator v0.0.0-20230301143203-a9d515a09cc2 // indirect
	github.com/dlclark/regexp2/v2 v2.8.1 // indirect
	github.com/dop251/base64dec v0.0.0-20231022112746-c6c9f9a96217 // indirect
	github.com/go-sourcemap/sourcemap v2.1.4+incompatible // indirect
	github.com/google/pprof v0.0.0-20260709232956-b9395ee17fa0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20240606120523-5a60cdf6a761 // indirect
	github.com/jackc/puddle/v2 v2.2.2 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	golang.org/x/mod v0.42.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	golang.org/x/tools v0.52.0 // indirect
)
