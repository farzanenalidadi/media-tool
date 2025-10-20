package ffprobe

import (
	"fmt"
	"mediaTool/internal/util"
	"strings"
)

var AudioCodecLookup = map[string]string{

	// Dolby
	"ac3":    "ac-3",
	"ac-3":   "ac-3",
	"eac3":   "ec-3",
	"ec3":    "ec-3",
	"e-ac3":  "ec-3",
	"e-ac-3": "ec-3",

	// MPEG Audio
	"mp3":        "mp3",
	"libmp3lame": "mp3",

	// Modern audio
	"opus":   "opus",
	"vorbis": "vorbis",
	"flac":   "flac",
	"alac":   "alac",

	// PCM (Linear PCM family)
	"pcm":        "lpcm",
	"lpcm":       "lpcm",
	"pcm_s16le":  "lpcm",
	"pcm_s24le":  "lpcm",
	"pcm_s32le":  "lpcm",
	"pcm_f32le":  "lpcm",
	"pcm_bluray": "lpcm",
	"pcm_dvd":    "lpcm",
	"pcm_s16be":  "lpcm",
	"pcm_s24be":  "lpcm",
	"pcm_s32be":  "lpcm",
}

var VideoCodecLookup = map[string]string{
	// AV1
	"av1": "av01.0.04M.08", // Main@L4 8-bit

	// VPx
	"vp8": "vp08.00.10.08", // VP8 Profile 0
	"vp9": "vp09.00.51.08", // VP9 Profile 0 Level 5.1 8-bit

	// MPEG family
	"mpeg2video":  "mp2v.00",
	"mpeg-2video": "mp2v.00",
	"mpeg2v":      "mp2v.00",

	// Theora
	"theora": "theora",
}

var H264ProfileIDCLookup = map[string]string{
	"high":     "64",
	"main":     "4d",
	"baseline": "42",
}

var H264ProfileCompatibilityLookup = map[string]string{
	"high":     "40",
	"main":     "00",
	"baseline": "00",
}

var H265ProfileLookup = map[string]string{
	"main still": "3",
	"main 10":    "2",
	"main":       "1",
}

var H265LevelLookup = map[int]string{
	31: "93",
	40: "120",
	41: "123",
	50: "150",
	51: "153",
	52: "156",
	60: "180",
	61: "183",
	62: "186",
}

func MapToHLSAudioCodec(codec string, profile string) (name string, mapped bool) {
	cn := strings.TrimSpace(strings.ToLower(codec))
	pf := strings.TrimSpace(strings.ToLower(profile))

	// Quick lookups for direct codec name → HLS codec string
	if c, ok := AudioCodecLookup[cn]; ok {
		return c, true
	}

	// AAC family
	if strings.Contains(cn, "aac") {
		switch {
		case util.ContainsAny(pf, "he-aacv2", "he-aac v2", "v2", "ps", "parametric"):
			return "mp4a.40.29", true // HE-AAC v2 (AAC+ v2)
		case util.ContainsAny(pf, "he-aac", "he", "sbr", "aac+"):
			return "mp4a.40.5", true // HE-AAC (AAC+)
		case util.ContainsAny(pf, "lc", "llc", "low", "aac-lc"):
			return "mp4a.40.2", true // AAC-LC
		case util.ContainsAny(pf, "eld", "ld"):
			return "mp4a.40.2", false // low delay – fallback to LC for HLS compat
		default:
			return "mp4a.40.2", false // fallback to AAC-LC
		}
	}

	return cn, false

}

func MapToHLSVideoCodec(codec string, profile string, level int) (name string, mapped bool) {
	cn := strings.TrimSpace(strings.ToLower(codec))
	pf := strings.TrimSpace(strings.ToLower(profile))

	// --- Direct mappings ---
	if mapped, ok := VideoCodecLookup[cn]; ok {
		return mapped, true
	}

	// --- H.264 family ---
	if util.ContainsAny(cn, "h264", "avc") {
		return mapH264Profile(pf, level)
	}

	// --- H.265 family ---
	if util.ContainsAny(cn, "hevc", "h265") {
		return mapH265Profile(pf, level)
	}

	// --- Fallback ---
	return codec, false

}

// --- H264 ---
func mapH264Profile(profile string, level int) (string, bool) {
	profileIDC := mapToH264IDC(profile)
	profileCompatibility := mapToH264CompatibilityCode(profile)
	levelIDC := levelToHex(level)

	codec := fmt.Sprintf("avc1.%s%s%s", profileIDC, profileCompatibility, levelIDC)
	return codec, true
}

func mapToH264IDC(profile string) string {

	idc, exists := H264ProfileIDCLookup[profile]
	if !exists {
		return "4d"
	}
	return idc
}

func mapToH264CompatibilityCode(profile string) string {
	compatibility, exists := H264ProfileCompatibilityLookup[profile]
	if !exists {
		return "00"
	}
	return compatibility
}

// --- H265 ---

func mapH265Profile(profile string, level int) (string, bool) {
	profileIDC := mapToH265IDC(profile)
	levelStr := mapToH265Level(level)
	return fmt.Sprintf("hvc1.%s.6.L%s.B0", profileIDC, levelStr), true
}

func mapToH265IDC(profile string) string {

	idc, exists := H265ProfileLookup[profile]
	if !exists {
		return "1"
	}
	return idc
}

func mapToH265Level(level int) string {
	if h265Level, exists := H265LevelLookup[level]; exists {
		return h265Level
	}
	// Fallback
	return "120"
}

func levelToHex(level int) string {
	if level <= 0 {
		level = 31
	}
	return fmt.Sprintf("%02x", level)
}
