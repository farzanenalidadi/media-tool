package media

import (
	"context"
	"encoding/json"
	"fmt"
	"mediaTool/internal/codec"
	ffprobeCodecMapper "mediaTool/internal/codec/ffprobe"
	"mediaTool/internal/parser/hls"
	"os/exec"
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"
	"gopkg.in/vansante/go-ffprobe.v2"
)

type AudioMetadata struct {
	Codec     string `json:"codec"`
	Bitrate   string `json:"bitrate"`
	Channels  int    `json:"channels"`
	Language  string `json:"language"`
	Rendition bool   `json:"rendition"`
}

type VideoMetadata struct {
	Codec      string `json:"codec"`
	Bitrate    string `json:"bitrate"`
	Resolution string `json:"resolution"`
	Rendition  bool   `json:"rendition"`
}

type Metadata struct {
	Audios []*AudioMetadata `json:"audios"`
	Videos []*VideoMetadata `json:"videos"`
}

func (m *Metadata) HasData() bool {
	return len(m.Audios) > 0 || len(m.Videos) > 0
}

func NewMetadata() *Metadata {
	return &Metadata{
		Audios: make([]*AudioMetadata, 0),
		Videos: make([]*VideoMetadata, 0),
	}
}

func (receiver *Metadata) ToJson() string {
	marshal, _ := json.MarshalIndent(receiver, "", " ")
	return string(marshal)
}

type ProbeClient interface {
	Probe(ctx context.Context, path string) (probeResult *ffprobe.ProbeData, err error)
	SetToolPath(toolPath string)
}

type probeClient struct {
}

func NewProbeClient() ProbeClient {
	return &probeClient{}
}

func (pc *probeClient) Probe(ctx context.Context, path string) (probeResult *ffprobe.ProbeData, err error) {
	return ffprobe.ProbeURL(ctx, path)
}

func (pc *probeClient) SetToolPath(toolPath string) {
	if toolPath != "" {
		ffprobe.SetFFProbeBinPath(toolPath)
	}
}

type Analyzer interface {
	CheckRequirements() (ok bool, err error)
	SetToolPath(path string)
	EnableProbe(enabled bool)
	Analyze(collection *hls.MediaCollection) (metadata *Metadata, err error)
}

type analyzer struct {
	ffProbePath  string
	probeEnabled bool
	probeClient  ProbeClient
}

func NewAnalyzer(client ProbeClient) Analyzer {
	if client == nil {
		client = NewProbeClient()
	}
	return &analyzer{
		ffProbePath:  "",
		probeEnabled: true,
		probeClient:  client,
	}
}

func (a *analyzer) EnableProbe(enabled bool) {
	a.probeEnabled = enabled
}

func (a *analyzer) SetToolPath(path string) {
	if path != "" {
		a.ffProbePath = path
	}
}

func (a *analyzer) CheckRequirements() (ok bool, err error) {
	_, err = exec.LookPath("ffprobe")
	return err == nil, err
}

func (a *analyzer) useProbe() bool {
	var result = a.probeEnabled
	reqOK, _ := a.CheckRequirements()
	if !reqOK && a.ffProbePath == "" {
		result = false
	}
	return result
}

func (a *analyzer) Analyze(collection *hls.MediaCollection) (metadata *Metadata, err error) {

	if collection == nil || len(collection.MediaItems) == 0 {
		return NewMetadata(), nil
	}

	var resultChannel = createResultChannel(len(collection.MediaItems))

	probeModeEnabled := a.useProbe()

	if probeModeEnabled {
		a.probeClient.SetToolPath(a.ffProbePath)
	}

	wg := sync.WaitGroup{}
	for _, item := range collection.MediaItems {
		item := item
		if item.SegmentURL != "" {
			wg.Add(1)
			go func(item *hls.MediaItem) {
				defer wg.Done()
				if probeModeEnabled {
					probeMediaItem(a.probeClient, item, resultChannel)
				} else {
					analyzeMediaItem(item, resultChannel)
				}
			}(item)
		}
	}
	wg.Wait()

	close(resultChannel)

	return collectResult(resultChannel), nil
}

func analyzeMediaItem(mediaItem *hls.MediaItem, result chan<- *Metadata) {
	var metadata = NewMetadata()

	isRendition := mediaItem.Rendition()

	if !isRendition {
		analyzeVariant(mediaItem.Variant, metadata)
	} else {
		analyzeRendition(mediaItem.Media, mediaItem.Variant, metadata)
	}

	publishMetadata(metadata, result)
}

func analyzeRendition(media *hls.Media, variant *hls.Variant, metadata *Metadata) {
	if media == nil || media.Type == nil {
		return
	}
	if variant == nil {
		var renditionUrl = ""
		if media.URL != nil {
			renditionUrl = *media.URL
		}
		log.Warnf("The rendition variant is nil. The media type is %s, URL: %s", *media.Type, renditionUrl)
		return
	}
	switch strings.ToLower(*media.Type) {
	case "video":
		addVideoMetadata(metadata, variant.GetCodec(codec.VideoCodecType), variant.Bandwidth, variant.GetResolution(), true)
	case "audio":
		var language = ""
		if media.Language != nil {
			language = *media.Language
		}
		addAudioMetadata(metadata, variant.GetCodec(codec.AudioCodecType), variant.Bandwidth, language, media.Channels, true)
	default:
		log.Warnf("The media type %s is not supported", *media.Type)
	}
}

func analyzeVariant(variant *hls.Variant, metadata *Metadata) {
	if variant == nil {
		return
	}

	if len(variant.Codecs) == 0 {
		addVideoMetadata(metadata, "", variant.Bandwidth, variant.GetResolution(), false)
		return
	}

	for _, c := range variant.Codecs {
		var resolution = variant.GetResolution()
		switch c.Type {
		case codec.AudioCodecType:
			addAudioMetadata(metadata, c.Codec, variant.Bandwidth, "", 0, false)
		case codec.VideoCodecType:
			addVideoMetadata(metadata, c.Codec, variant.Bandwidth, resolution, false)
		default:
			log.Warnf("The codec type %s is not supported", c.Type)
		}
	}

}

func probeMediaItem(client ProbeClient, mediaItem *hls.MediaItem, result chan<- *Metadata) {

	data, err := client.Probe(context.Background(), mediaItem.SegmentURL)

	if err != nil {
		log.Error("failed to analyze media item, error occurred during probe/analyze the data for it's segment file: ", mediaItem.SegmentURL, ", fallback to perform metadata analysis on it")
		analyzeMediaItem(mediaItem, result)
		return
	}

	var metadata = NewMetadata()

	for _, stream := range data.Streams {
		switch strings.ToLower(stream.CodecType) {
		case "video":
			cdc, _ := ffprobeCodecMapper.MapToHLSVideoCodec(stream.CodecName, stream.Profile, stream.Level)
			addVideoMetadata(metadata,
				toCodec(cdc, mediaItem.Variant.GetCodec(codec.VideoCodecType), mediaItem.Rendition()),
				toBitRate(stream.BitRate, mediaItem.Variant.Bandwidth),
				fmt.Sprintf("%dx%d", stream.Width, stream.Height),
				mediaItem.Rendition())
		case "audio":
			cdc, _ := ffprobeCodecMapper.MapToHLSAudioCodec(stream.CodecName, stream.Profile)
			addAudioMetadata(metadata,
				toCodec(cdc, mediaItem.Variant.GetCodec(codec.AudioCodecType), mediaItem.Rendition()),
				toBitRate(stream.BitRate, mediaItem.Variant.Bandwidth),
				toLanguage(stream.Tags.Language, mediaItem.Media),
				stream.Channels,
				mediaItem.Rendition())
		default:

		}
	}

	publishMetadata(metadata, result)
}

func addAudioMetadata(meta *Metadata, codec, bitrate, language string, channels int, rendition bool) {
	meta.Audios = append(meta.Audios, &AudioMetadata{
		Codec:     codec,
		Bitrate:   bitrate,
		Language:  language,
		Channels:  channels,
		Rendition: rendition,
	})
}

func addVideoMetadata(meta *Metadata, codec, bitrate, resolution string, rendition bool) {
	meta.Videos = append(meta.Videos, &VideoMetadata{
		Codec:      codec,
		Bitrate:    bitrate,
		Resolution: resolution,
		Rendition:  rendition,
	})
}

func createResultChannel(len int) chan *Metadata {
	return make(chan *Metadata, len)
}

func collectResult(channel <-chan *Metadata) *Metadata {
	metadata := NewMetadata()
	for m := range channel {
		metadata.Videos = append(metadata.Videos, m.Videos...)
		metadata.Audios = append(metadata.Audios, m.Audios...)
	}
	return metadata
}

func publishMetadata(metadata *Metadata, result chan<- *Metadata) {
	if metadata == nil || !metadata.HasData() {
		return
	}
	result <- metadata
}

func toBitRate(probedBitrate string, variantBitrate string) string {
	if variantBitrate != "" {
		return variantBitrate
	}
	return probedBitrate
}

func toCodec(probedCodec string, variantCodec string, rendition bool) string {
	if rendition {
		return probedCodec
	}

	if variantCodec != "" {
		return variantCodec
	}

	return probedCodec

}

func toLanguage(probedLanguage string, media *hls.Media) string {
	if media == nil || media.Language == nil {
		return probedLanguage
	}

	if probedLanguage == "" {
		return *media.Language
	}

	return probedLanguage
}
