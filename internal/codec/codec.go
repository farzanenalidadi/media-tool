package codec

import (
	"mediaTool/internal/util"
	"strings"
)

type Metadata struct {
	Codec string `json:"codec"`
	Name  string `json:"name"`
	Type  string `json:"type"`
}

const AudioCodecType = "Audio"
const VideoCodecType = "Video"

func DetectCodecMetadata(codec string) *Metadata {
	var codecType = VideoCodecType
	if IsAudioCodec(codec) {
		codecType = AudioCodecType
	}
	return &Metadata{
		Codec: codec,
		Name:  codec,
		Type:  codecType,
	}
}

// SplitAndDetectCodecMetadata Parse and split the input using comma, and return a list of codec metadata.
func SplitAndDetectCodecMetadata(codec *string) []*Metadata {
	infos := make([]*Metadata, 0)
	if codec == nil {
		return infos
	}
	parts := strings.Split(*codec, ",")
	for _, part := range parts {
		infos = append(infos, DetectCodecMetadata(part))
	}
	return infos
}

func IsAudioCodec(codec string) bool {
	audioPrefixes := []string{"mp4a", "mp3", "aac", "opus", "vorbis", "lpcm", "alac"}
	return util.HasAnyPrefix(codec, audioPrefixes...)
}
