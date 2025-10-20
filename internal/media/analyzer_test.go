package media

import (
	"context"
	"errors"
	"mediaTool/internal/codec"
	"mediaTool/internal/parser/hls"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/vansante/go-ffprobe.v2"
)

func TestAnalyzer_ProbeEnabled_Success(t *testing.T) {
	mockClient := &mockProbeClient{}
	analyzer := NewAnalyzer(mockClient)

	language := "eng"
	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg1.m3u8",
				Variant: &hls.Variant{
					Bandwidth: "600000",
				},
				Media: &hls.Media{
					Language: &language,
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	require.NoError(t, err)
	require.NotNil(t, metadata)

	assert.Len(t, metadata.Videos, 1)
	assert.Len(t, metadata.Audios, 1)

	video := metadata.Videos[0]
	audio := metadata.Audios[0]

	assert.Equal(t, "avc1.4d001f", video.Codec)
	assert.Equal(t, "1280x720", video.Resolution)
	assert.Equal(t, "600000", video.Bitrate)
	assert.True(t, video.Rendition)
	assert.True(t, audio.Rendition)

	assert.Equal(t, "mp4a.40.2", audio.Codec)
	assert.Equal(t, "600000", audio.Bitrate)
	assert.Equal(t, "eng", audio.Language)
	assert.Equal(t, 2, audio.Channels)

	assert.Equal(t, "http://example.com/seg1.m3u8", mockClient.capturedURL)
}

func TestAnalyzer_ProbeFails_FallbackToAnalyzeMediaItem(t *testing.T) {
	mockClient := &mockProbeClient{shouldFail: true}
	analyzer := NewAnalyzer(mockClient)

	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg2.m3u8",
				Variant: &hls.Variant{
					Bandwidth: "700000",
					Codecs: []*codec.Metadata{
						{
							Type:  codec.VideoCodecType,
							Codec: "avc1",
						},
						{
							Type:  codec.AudioCodecType,
							Codec: "aac",
						},
					},
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	assert.NoError(t, err)
	assert.NotNil(t, metadata)

	assert.Len(t, metadata.Videos, 1)
	assert.Len(t, metadata.Audios, 1)

	assert.Equal(t, "avc1", metadata.Videos[0].Codec)
	assert.Equal(t, "aac", metadata.Audios[0].Codec)
	assert.False(t, metadata.Audios[0].Rendition)
	assert.False(t, metadata.Videos[0].Rendition)
}

func TestAnalyzer_StaticAnalysisOnly_VideoOnlyVariant(t *testing.T) {
	mockClient := &mockProbeClient{}
	analyzer := NewAnalyzer(mockClient)
	analyzer.EnableProbe(false)

	// Variant with video codecs only
	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg3.ts",
				Variant: &hls.Variant{
					Bandwidth: "800000",
					Codecs: []*codec.Metadata{
						{
							Type:  codec.VideoCodecType,
							Codec: "hevc",
						},
					},
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	assert.NoError(t, err)

	assert.Len(t, metadata.Videos, 1)
	assert.Len(t, metadata.Audios, 0)
	assert.Equal(t, "hevc", metadata.Videos[0].Codec)
	assert.Equal(t, "800000", metadata.Videos[0].Bitrate)
	assert.False(t, metadata.Videos[0].Rendition)
}

func TestAnalyzer_StaticAnalysisOnly_VideoAudioVariant(t *testing.T) {
	mockClient := &mockProbeClient{}
	analyzer := NewAnalyzer(mockClient)
	analyzer.EnableProbe(false)
	// Variant with video/audio codecs
	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg3.ts",
				Variant: &hls.Variant{
					Bandwidth: "800000",
					Codecs: []*codec.Metadata{
						{
							Type:  codec.AudioCodecType,
							Codec: "acc",
						},
						{
							Type:  codec.VideoCodecType,
							Codec: "avc1",
						},
					},
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	assert.NoError(t, err)

	assert.Len(t, metadata.Videos, 1)
	assert.Len(t, metadata.Audios, 1)
	assert.Equal(t, "avc1", metadata.Videos[0].Codec)
	assert.Equal(t, "acc", metadata.Audios[0].Codec)
	assert.Equal(t, "800000", metadata.Videos[0].Bitrate)
	assert.Equal(t, "800000", metadata.Audios[0].Bitrate)
	assert.False(t, metadata.Videos[0].Rendition)
	assert.False(t, metadata.Audios[0].Rendition)
}

func TestAnalyzer_StaticAnalysisOnly_AudioOnlyVariant(t *testing.T) {

	mockClient := &mockProbeClient{}
	analyzer := NewAnalyzer(mockClient)
	analyzer.EnableProbe(false)

	// Variant with audio codecs only
	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg3.ts",
				Variant: &hls.Variant{
					Bandwidth: "800000",
					Codecs: []*codec.Metadata{
						{
							Type:  codec.AudioCodecType,
							Codec: "acc",
						},
					},
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	assert.NoError(t, err)

	assert.Len(t, metadata.Videos, 0)
	assert.Len(t, metadata.Audios, 1)
	assert.Equal(t, "acc", metadata.Audios[0].Codec)
	assert.Equal(t, "800000", metadata.Audios[0].Bitrate)
	assert.False(t, metadata.Audios[0].Rendition)

}

func TestAnalyzer_StaticAnalysisOnly_WithNoCodecVariant(t *testing.T) {
	mockClient := &mockProbeClient{}
	analyzer := NewAnalyzer(mockClient)
	analyzer.EnableProbe(false)

	// Variant no codecs
	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg3.ts",
				Variant: &hls.Variant{
					Bandwidth: "800000",
					Codecs:    []*codec.Metadata{},
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	assert.NoError(t, err)

	assert.Len(t, metadata.Videos, 1)
	assert.Len(t, metadata.Audios, 0)
	assert.Equal(t, "", metadata.Videos[0].Codec)
	assert.Equal(t, "800000", metadata.Videos[0].Bitrate)
	assert.False(t, metadata.Videos[0].Rendition)
}

func TestAnalyzer_StaticAnalysisOnly_Rendition(t *testing.T) {
	mockClient := &mockProbeClient{}
	analyzer := NewAnalyzer(mockClient)
	analyzer.EnableProbe(false)

	// Rendition
	language := "eng"
	audio := codec.AudioCodecType
	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg3.ts",
				Variant: &hls.Variant{
					Bandwidth: "800000",
					Codecs:    []*codec.Metadata{},
				},
				Media: &hls.Media{
					Language: &language,
					Channels: 6,
					Type:     &audio,
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	assert.NoError(t, err)

	assert.Len(t, metadata.Videos, 0)
	assert.Len(t, metadata.Audios, 1)
	assert.Equal(t, "", metadata.Audios[0].Codec)
	assert.Equal(t, "800000", metadata.Audios[0].Bitrate)
	assert.True(t, metadata.Audios[0].Rendition)

}

func TestAnalyzer_StaticAnalysisOnly_RenditionWithNoVariants(t *testing.T) {
	mockClient := &mockProbeClient{}
	analyzer := NewAnalyzer(mockClient)
	analyzer.EnableProbe(false)

	// Rendition with no variants
	language := "eng"
	audio := codec.AudioCodecType
	url := "dangling_rendition"
	collection := &hls.MediaCollection{
		MediaItems: []*hls.MediaItem{
			{
				SegmentURL: "http://example.com/seg3.ts",
				Variant:    nil,
				Media: &hls.Media{
					URL:      &url,
					Language: &language,
					Channels: 6,
					Type:     &audio,
				},
			},
		},
	}

	metadata, err := analyzer.Analyze(collection)
	assert.NoError(t, err)

	assert.Len(t, metadata.Videos, 0)
	assert.Len(t, metadata.Audios, 0)
}

func TestAnalyzer_EmptyCollection(t *testing.T) {
	analyzer := NewAnalyzer(&mockProbeClient{})
	metadata, err := analyzer.Analyze(nil)
	assert.NoError(t, err)
	assert.False(t, metadata.HasData())
}

func TestNewAnalyzer_NoProbeClient(t *testing.T) {
	a := NewAnalyzer(nil)
	assert.NotNil(t, a.(*analyzer).probeClient)
}

type mockProbeClient struct {
	shouldFail  bool
	capturedURL string
}

func (m *mockProbeClient) Probe(ctx context.Context, path string) (*ffprobe.ProbeData, error) {
	m.capturedURL = path
	if m.shouldFail {
		return nil, errors.New("mock probe failure")
	}
	return &ffprobe.ProbeData{
		Streams: []*ffprobe.Stream{
			{
				CodecType: "video",
				CodecName: "h264",
				BitRate:   "500000",
				Width:     1280,
				Height:    720,
				Level:     31,
				Profile:   "Main",
			},
			{
				CodecType: "audio",
				CodecName: "aac",
				BitRate:   "64000",
				Channels:  2,
				Tags: ffprobe.StreamTags{
					Language: "eng",
				},
			},
		},
	}, nil
}

func (m *mockProbeClient) SetToolPath(toolPath string) {

}

func newMockProbeClient(shouldFail bool) ProbeClient {
	return &mockProbeClient{
		shouldFail: shouldFail,
	}
}
