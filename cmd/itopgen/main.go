// Command itopgen generates <Entity>Patch structs and <Entity>Fields compile-time
// descriptors for Go structs implementing itop.Entity (ClassName() string).
//
// When -url is provided, itopgen can also introspect classes from a live Combodo
// iTop server via core/get (output_fields="*+") and generate the Entity structs
// alongside their *Patch and *Fields descriptors.
//
// Usage with go:generate:
//
//	//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/LeRoiBabar/go-itop"
)

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "itopgen: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, errOut io.Writer) error {
	fs := flag.NewFlagSet("itopgen", flag.ContinueOnError)
	fs.SetOutput(errOut)

	var (
		dirFlag         = fs.String("dir", ".", "package directory to inspect or write to")
		fileFlag        = fs.String("file", os.Getenv("GOFILE"), "source file to generate descriptors for (defaults to $GOFILE)")
		typeFlag        = fs.String("type", "", "comma-separated list of Entity struct names to generate")
		outFlag         = fs.String("out", "", "output file path (defaults to <file>_itop_gen.go, or itop_entities.go with -url)")
		urlFlag         = fs.String("url", "", "iTop base URL for remote entity generation (e.g. https://itop.example.com)")
		tokenFlag       = fs.String("token", "", "iTop REST auth token (falls back to ITOP_TOKEN env var)")
		userFlag        = fs.String("user", "", "iTop REST username (falls back to ITOP_USER env var)")
		pwdFlag         = fs.String("pwd", "", "iTop REST password (falls back to ITOP_PASSWORD env var)")
		apiVersionFlag  = fs.String("api-version", "1.3", "iTop REST API version")
		classesFlag     = fs.String("classes", "", "comma-separated iTop class names to introspect when -url is set")
		pkgFlag         = fs.String("pkg", "", "Go package name for remotely generated entities (auto-detected if empty)")
		sampleLimitFlag = fs.Int("sample-limit", defaultSampleLimit, "maximum records sampled per class via core/get")
		discoverFlag    = fs.Bool("discover", false, "group sampled objects by concrete subclass (useful for abstract classes like FunctionalCI)")
	)
	if err := fs.Parse(args); err != nil {
		return err
	}

	if strings.TrimSpace(*urlFlag) != "" {
		return runRemote(remoteCLIParams{
			dir:         *dirFlag,
			out:         *outFlag,
			baseURL:     *urlFlag,
			token:       firstNonEmpty(*tokenFlag, os.Getenv("ITOP_TOKEN")),
			user:        firstNonEmpty(*userFlag, os.Getenv("ITOP_USER")),
			pwd:         firstNonEmpty(*pwdFlag, os.Getenv("ITOP_PASSWORD")),
			apiVersion:  *apiVersionFlag,
			classesRaw:  *classesFlag,
			pkgName:     *pkgFlag,
			sampleLimit: *sampleLimitFlag,
			discover:    *discoverFlag,
		})
	}

	types := splitCSV(*typeFlag)
	outBytes, err := generateFromDir(*dirFlag, options{
		file:  *fileFlag,
		types: types,
	})
	if err != nil {
		return err
	}

	outPath := *outFlag
	if outPath == "" {
		if *fileFlag != "" {
			base := strings.TrimSuffix(*fileFlag, ".go")
			outPath = filepath.Join(*dirFlag, base+"_itop_gen.go")
		} else {
			outPath = filepath.Join(*dirFlag, "itop_gen.go")
		}
	}

	if err := os.WriteFile(outPath, outBytes, 0o600); err != nil {
		return fmt.Errorf("write %s: %w", outPath, err)
	}
	return nil
}

type remoteCLIParams struct {
	dir         string
	out         string
	baseURL     string
	token       string
	user        string
	pwd         string
	apiVersion  string
	classesRaw  string
	pkgName     string
	sampleLimit int
	discover    bool
}

func runRemote(p remoteCLIParams) error {
	classes := splitCSV(p.classesRaw)
	if len(classes) == 0 {
		return errors.New("-classes is required when -url is set")
	}
	if p.sampleLimit < 1 {
		return errors.New("-sample-limit must be >= 1")
	}

	clientOpts := []itop.ClientOption{
		itop.WithVersion(p.apiVersion),
	}
	switch {
	case p.token != "":
		clientOpts = append(clientOpts, itop.WithToken(p.token))
	case p.user != "" || p.pwd != "":
		clientOpts = append(clientOpts, itop.WithCredentials(p.user, p.pwd))
	default:
		return errors.New("authentication is required when -url is set (use -token or -user/-pwd)")
	}

	client, err := itop.NewClient(p.baseURL, clientOpts...)
	if err != nil {
		return err
	}

	outPath := resolveRemoteOutPath(p.dir, p.out)
	introspector := NewRESTIntrospector(client, RESTIntrospectConfig{
		SampleLimit:        p.sampleLimit,
		DiscoverSubclasses: p.discover,
	})

	return generateRemote(context.Background(), remoteGenerateConfig{
		dir:          p.dir,
		outPath:      outPath,
		pkgName:      p.pkgName,
		classes:      classes,
		introspector: introspector,
	})
}

func resolveRemoteOutPath(dir, out string) string {
	out = strings.TrimSpace(out)
	if out == "" {
		return filepath.Join(dir, "itop_entities.go")
	}
	if !strings.HasSuffix(out, ".go") {
		out += ".go"
	}
	if !filepath.IsAbs(out) && filepath.Dir(out) == "." && dir != "." && dir != "" {
		return filepath.Join(dir, out)
	}
	return out
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
