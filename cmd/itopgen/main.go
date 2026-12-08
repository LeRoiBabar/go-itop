// Command itopgen generates <Entity>Patch structs and <Entity>Fields compile-time
// descriptors for Go structs implementing itop.Entity (ClassName() string).
//
// Usage with go:generate:
//
//	//go:generate go run github.com/LeRoiBabar/go-itop/cmd/itopgen
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var (
		dirFlag  = flag.String("dir", ".", "package directory to inspect")
		fileFlag = flag.String("file", os.Getenv("GOFILE"), "source file to generate descriptors for (defaults to $GOFILE)")
		typeFlag = flag.String("type", "", "comma-separated list of Entity struct names to generate")
		outFlag  = flag.String("out", "", "output file path (defaults to <file>_itop_gen.go)")
	)
	flag.Parse()

	var types []string
	if *typeFlag != "" {
		types = strings.Split(*typeFlag, ",")
	}

	outBytes, err := generateFromDir(*dirFlag, options{
		file:  *fileFlag,
		types: types,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "itopgen: %v\n", err)
		os.Exit(1)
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
		fmt.Fprintf(os.Stderr, "itopgen: write %s: %v\n", outPath, err)
		os.Exit(1)
	}
}
