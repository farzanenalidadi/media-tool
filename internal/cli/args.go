package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"mediaTool/internal/util"
	"os"

	log "github.com/sirupsen/logrus"
)

type Parameters struct {
	URL string
}

type Parser interface {

	// Parse processes the command-line arguments provided in `args` and returns the parsed parameters.
	// Example usage:
	//
	//     parser := cli.NewParser(os.Stderr)
	//     params, err := parser.Parse(os.Args[1:])
	Parse(args []string) (parameters *Parameters, err error)
}

type parser struct {
	output io.Writer
}

// NewParser creates a new commandline parser. The output parameter sets the target that should be used to print messages in
func NewParser(output io.Writer) Parser {
	return &parser{
		output: output,
	}
}

func (p *parser) Parse(args []string) (parameters *Parameters, err error) {
	fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)

	fs.SetOutput(p.output)

	urlParam := fs.String("p", "", "URL to process (e.g., https://sample.com/file.hls")

	err = fs.Parse(args)

	fs.Usage = func() {
		_, _ = fmt.Fprintf(p.output, "Usage:\n")
		_, _ = fmt.Fprintf(p.output, "  app -p <url>\n\n")
		_, _ = fmt.Fprintf(p.output, "Example:\n")
		_, _ = fmt.Fprintf(p.output, "  app -p https://sample.com/file.hls\n\n")
		fs.PrintDefaults()
	}

	if err != nil {
		log.Error("Parsing the command line argument failed: " + err.Error())
		fs.Usage()
		return nil, err
	}

	if *urlParam == "" || !util.ValidHttpUrl(*urlParam) {
		log.Error("Couldn't extract a valid URL from the input: " + *urlParam)
		fs.Usage()
		return nil, errors.New("missing/invalid required -p parameter")
	}

	return &Parameters{
		URL: *urlParam,
	}, nil
}
