# Media Tool

A Go-based command-line tool that recursively parses HLS master playlists, discovers all quality variants and alternate media renditions, and extracts detailed technical metadata including video codecs, resolutions, audio bitrates, channels, and languages. Supports both fast metadata-only mode and deep ffprobe-based analysis with JSON output.


### Prerequisites

- Go
- (Optional) `ffprobe` - for deep playlist/segment analysis

### Build from Source

```bash
# Build the application
go build -o media-tool .
```

## Usage

### Basic Command

```bash
go run main.go -p <HLS_URL>
```

### Example

```bash
go run main.go -p https://demo.unified-streaming.com/k8s/features/stable/video/tears-of-steel/tears-of-steel.ism/.m3u8
```


When you run the tool, it will prompt you:

1. **Enable probe mode**: Choose whether to analyze HLS segments using ffprobe
   - If enabled and ffprobe is not found, the tool will offer to download it automatically
   - If disabled or ffprobe is unavailable, the tool performs metadata-only analysis

### Output

The tool outputs a JSON structure containing:

```json
{
  "audios": [
    {
      "codec": "mp4a.40.2",
      "bitrate": "128000",
      "channels": 2,
      "language": "en",
      "rendition": false
    }
  ],
  "videos": [
    {
      "codec": "avc1.640029",
      "bitrate": "5000000",
      "resolution": "1920x1080",
      "rendition": false
    }
  ]
}
```

## Components

### HLS Parser
- Parses master playlists
- Extracts variant streams and renditions
- Handles nested playlists recursively

### Analyzer
- Supports two analysis modes:
  - **Metadata-only**: Extracts information from HLS manifest created by HLS parser
  - **Probe mode**: Uses ffprobe to analyze actual media segments

### Codec Mapper
- Maps ffprobe codec names to HLS codec strings

### HTTP Client

## Dependencies

- **[go-m3u8](https://github.com/etherlabsio/go-m3u8)**: M3U8 playlist parser
- **[go-ffprobe](https://gopkg.in/vansante/go-ffprobe.v2)**: Go wrapper for ffprobe
- **[logrus](https://github.com/sirupsen/logrus)**: Structured logging
- **[uuid](https://github.com/google/uuid)**: UUID generation
- **[testify](https://github.com/stretchr/testify)**: Testing utilities

## Testing


```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

