package main

import (
	"fmt"
	"mediaTool/internal/cli"
	"mediaTool/internal/http"
	"mediaTool/internal/media"
	"mediaTool/internal/parser/hls"
	"mediaTool/internal/util"
	"os"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

func main() {
	parser := initCLI()

	parameters, err := parser.Parse(os.Args[1:])
	if err != nil {
		log.Fatalf("Error parsing command-line arguments: %v", err)
	}
	fmt.Printf("Parameters: %+v\n", parameters)

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		runAnalysis(parameters.URL)
	}()

	wg.Wait()

}

func initCLI() cli.Parser {
	parser := cli.NewParser(os.Stderr)
	if parser == nil {
		log.Fatal("CLI parser initialization failed. Exiting...")
	}
	return parser
}

func runAnalysis(url string) {
	client := http.NewClient(10 * time.Second)

	log.Info("Initializing HLS parser...")
	hlsParser, err := hls.NewParser(client)
	if err != nil {
		log.Errorf("Failed to initialize HLS parser: %v", err)
		return
	}

	log.Info("Parsing HLS manifest...")
	mediaCollection, err := hlsParser.Parse(url)
	if err != nil {
		log.Errorf("Failed to parse HLS manifest: %v", err)
		return
	}
	log.Info("HLS parsing completed successfully.")

	analyzeMedia(mediaCollection, client)
}

func setAnalyzeMode(analyzer media.Analyzer, client http.Client) {
	result := cli.Ask(os.Stdin, "Enable probe mode to analyze HLS segments? [using ffprobe to analyze segment files] ", false)
	analyzer.EnableProbe(result)
	if result == false {
		log.Info("Probe mode disabled for HLS segment analysis; continuing with metadata-only analysis")
	} else {
		log.Info("Checking the requirements...")
		ok, err := analyzer.CheckRequirements()
		if !ok {
			log.Warnf("Requirements check failed (ffprobe is not available in your system PATH.): %v", err)
			log.Info("Attempting to download ffprobe...")
			result := downloadFFProbe(client, analyzer)
			analyzer.EnableProbe(result)
			if !result {
				log.Info("Failed to download ffprobe; falling back to metadata-only analysis.")
			}
		}
	}
}

func analyzeMedia(mediaCollection *hls.MediaCollection, client http.Client) {
	log.Info("Initializing media analyzer...")
	analyzer := media.NewAnalyzer(media.NewProbeClient())

	setAnalyzeMode(analyzer, client)

	log.Info("Running media analysis...")
	metadata, err := analyzer.Analyze(mediaCollection)
	if err != nil {
		log.Errorf("Media analysis failed: %v", err)
		return
	}

	log.Info("Media analysis completed successfully.")
	fmt.Println(metadata.ToJson())
}

func downloadFFProbe(client http.Client, analyzer media.Analyzer) bool {
	url, filename := util.FFProbeDownloadInfo()
	if !cli.Ask(os.Stdin, "Start downloading ffprobe from "+url+"?", true) {
		return false
	}

	log.Infof("Downloading ffprobe from %s...", url)
	if err := client.Download(url, filename, true); err != nil {
		log.Errorf("Failed to download ffprobe: %v", err)
		return false
	}

	if err := util.MakeFileExecutable(filename); err != nil {
		log.Errorf("Failed to set execution permission on ffprobe: %v", err)
		return false
	}

	analyzer.SetToolPath(filename)
	log.Infof("Setup for ffprobe is completed successfully, location: %s", filename)
	return true
}
