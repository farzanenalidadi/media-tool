package ffprobe

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var audioCodecTestCases = []struct {
	codec                 string
	profile               string
	expectedCodec         string
	expectedMappingResult bool
}{
	// --- AAC Family ---
	{"aac", "LC", "mp4a.40.2", true},
	{"aac", "HE-AAC", "mp4a.40.5", true},
	{"aac", "HE-AACv2", "mp4a.40.29", true},
	{"aac", "LLC", "mp4a.40.2", true},
	{"aac", "ld", "mp4a.40.2", false},
	{"aac", "", "mp4a.40.2", false},

	// --- Dolby ---
	{"ac3", "", "ac-3", true},
	{"eac3", "", "ec-3", true},
	{"e-ac-3", "", "ec-3", true},

	// --- Modern Codecs ---
	{"opus", "", "opus", true},
	{"flac", "", "flac", true},
	{"alac", "", "alac", true},
	{"vorbis", "", "vorbis", true},

	// --- PCM ---
	{"pcm_s16le", "", "lpcm", true},
	{"pcm_f32le", "", "lpcm", true},
	{"lpcm", "", "lpcm", true},

	// --- Unknown ---
	{"randomcodec", "", "randomcodec", false},
}

var videoCodecTestCases = []struct {
	codec                 string
	profile               string
	level                 int
	expectedCodec         string
	expectedMappingResult bool
}{
	// --- H.264 / AVC ---
	{"h264", "High", 41, "avc1.644029", true},
	{"h264", "Main", 31, "avc1.4d001f", true},
	{"h264", "Baseline", 30, "avc1.42001e", true},
	{"avc1", "", 31, "avc1.4d001f", true},
	{"avc1", "", -31, "avc1.4d001f", true},

	// --- H.265 / HEVC ---
	{"hevc", "Main", 41, "hvc1.1.6.L123.B0", true},
	{"hevc", "", 41, "hvc1.1.6.L123.B0", true},
	{"h265", "Main 10", 51, "hvc1.2.6.L153.B0", true},
	{"hevc", "Main Still", 40, "hvc1.3.6.L120.B0", true},
	{"hevc", "Main Still", 240, "hvc1.3.6.L120.B0", true},

	// --- AV1 / VPx ---
	{"av1", "", 0, "av01.0.04M.08", true},
	{"vp8", "", 0, "vp08.00.10.08", true},
	{"vp9", "", 0, "vp09.00.51.08", true},

	// --- MPEG family ---
	{"mpeg2video", "", 0, "mp2v.00", true},
	{"mpeg-2video", "", 0, "mp2v.00", true},
	{"mpeg2v", "", 0, "mp2v.00", true},

	// --- Theora ---
	{"theora", "", 0, "theora", true},

	// --- Unknown ---
	{"weirdcodec", "", 0, "weirdcodec", false},
}

func TestMapToHLSAudioCodec_Cases(t *testing.T) {
	for _, testCase := range audioCodecTestCases {
		result, success := MapToHLSAudioCodec(testCase.codec, testCase.profile)
		assert.Equal(t, testCase.expectedCodec, result)
		assert.Equal(t, testCase.expectedMappingResult, success)
	}
}

func TestMapToHLSVideoCodec_Cases(t *testing.T) {
	for _, testCase := range videoCodecTestCases {
		result, success := MapToHLSVideoCodec(testCase.codec, testCase.profile, testCase.level)
		assert.Equal(t, testCase.expectedCodec, result)
		assert.Equal(t, testCase.expectedMappingResult, success)
	}
}
