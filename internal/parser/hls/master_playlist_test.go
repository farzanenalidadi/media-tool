package hls

import (
	"mediaTool/internal/codec"
	"strings"
	"testing"

	"github.com/etherlabsio/go-m3u8/m3u8"
	"github.com/stretchr/testify/assert"
)

const m3u8MasterPlaylist = `#EXTM3U
#EXT-X-VERSION:6

###################################
# AUDIO GROUPS
###################################

# Two audio renditions with the same GROUP-ID ("audio-eng")
# Default English track
#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio-eng",NAME="English",LANGUAGE="en",AUTOSELECT=YES,DEFAULT=YES,URI="audio/eng/prog_index.m3u8"
# Alternate English Commentary
#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio-eng",NAME="English Commentary",LANGUAGE="en",AUTOSELECT=NO,DEFAULT=NO,URI="audio/eng_commentary/prog_index.m3u8"

# Spanish audio group
#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio-spa",NAME="Spanish",LANGUAGE="es",AUTOSELECT=YES,DEFAULT=NO,URI="audio/spa/prog_index.m3u8",CHANNELS="6"


###################################
# VIDEO RENDITIONS
###################################
# Define alternate video renditions (different camera angles, for example)
#EXT-X-MEDIA:TYPE=VIDEO,GROUP-ID="video-main",NAME="Main Camera",AUTOSELECT=YES,DEFAULT=YES,URI="video/main/prog_index.m3u8"
#EXT-X-MEDIA:TYPE=VIDEO,GROUP-ID="video-main",NAME="Director’s Cut",AUTOSELECT=NO,DEFAULT=NO,URI="video/directors/prog_index.m3u8"
#EXT-X-MEDIA:TYPE=VIDEO,GROUP-ID="video-main",NAME="Stadium View",AUTOSELECT=NO,DEFAULT=NO,URI="video/stadium/prog_index.m3u8"


###################################
# VARIANT STREAMS
###################################

# 1080p - uses English audio, subtitles, and video group
#EXT-X-STREAM-INF:BANDWIDTH=6000000,AVERAGE-BANDWIDTH=5800000,RESOLUTION=1920x1080,FRAME-RATE=30.0,CODECS="avc1.640028,mp4a.40.2",AUDIO="audio-eng",VIDEO="video-main"
video/1080p/prog_index.m3u8

# 720p - same audio/video/subtitles
#EXT-X-STREAM-INF:BANDWIDTH=3500000,AVERAGE-BANDWIDTH=3200000,RESOLUTION=1280x720,FRAME-RATE=30.0,CODECS="avc1.64001F,mp4a.40.2",AUDIO="audio-eng",VIDEO="video-main"
video/720p/prog_index.m3u8

# 480p - Spanish audio
#EXT-X-STREAM-INF:BANDWIDTH=1800000,AVERAGE-BANDWIDTH=1600000,RESOLUTION=854x480,FRAME-RATE=30.0,CODECS="avc1.64001E,mp4a.40.2",AUDIO="audio-spa",VIDEO="video-main"
video/480p/prog_index.m3u8

# 360p - Spanish audio only
#EXT-X-STREAM-INF:BANDWIDTH=900000,AVERAGE-BANDWIDTH=800000,RESOLUTION=640x360,FRAME-RATE=30.0,CODECS="avc1.4D401E,mp4a.40.2",AUDIO="audio-spa"
video/360p/prog_index.m3u8
`

func TestNewMasterPlaylist_Success(t *testing.T) {
	playlist, err := m3u8.Read(strings.NewReader(m3u8MasterPlaylist))

	masterPlayList, err := NewMasterPlaylist(playlist)

	assert.Nil(t, err)
	assert.NotNil(t, playlist)
	assert.True(t, playlist.IsMaster())
	assert.NotNil(t, masterPlayList)
	assert.Len(t, masterPlayList.Variants, 4)
	assert.Len(t, masterPlayList.Variants[0].Medias, 5)
	assert.Len(t, masterPlayList.Variants[1].Medias, 5)
	assert.Len(t, masterPlayList.Variants[2].Medias, 4)
	assert.Len(t, masterPlayList.Variants[3].Medias, 1)
	assert.Equal(t, 0, masterPlayList.Media[0].Channels)
	assert.Equal(t, 0, masterPlayList.Media[1].Channels)
	assert.Equal(t, 6, masterPlayList.Media[2].Channels)
	assert.Same(t, masterPlayList.Variants[0].Medias[0], masterPlayList.Media[0])
	assert.Same(t, masterPlayList.Variants[0].Medias[1], masterPlayList.Media[1])
	assert.Same(t, masterPlayList.Variants[0].Medias[2], masterPlayList.Media[3])
	assert.Same(t, masterPlayList.Variants[0].Medias[3], masterPlayList.Media[4])
	assert.Same(t, masterPlayList.Variants[0].Medias[4], masterPlayList.Media[5])
}

func TestVariant_GetResolution(t *testing.T) {
	variant := &Variant{
		Resolution: nil,
	}

	assert.Empty(t, variant.GetResolution())

	res := "1920x1080"
	variant.Resolution = &res

	assert.Equal(t, res, variant.GetResolution())

}

func TestVariant_GetCodecs(t *testing.T) {
	variant := &Variant{
		Codecs: nil,
	}

	assert.Empty(t, variant.GetCodec("audio"))

	variant.Codecs = []*codec.Metadata{
		&codec.Metadata{
			Type:  codec.AudioCodecType,
			Codec: "mp4a.40.29",
			Name:  "mp4a.40.29",
		},
		&codec.Metadata{
			Type:  codec.VideoCodecType,
			Codec: "av01.0.04M.08",
			Name:  "av01.0.04M.08",
		},
	}

	assert.Empty(t, variant.GetCodec("audio"))
	assert.Empty(t, variant.GetCodec("video"))
	assert.Equal(t, variant.Codecs[0].Codec, variant.GetCodec(codec.AudioCodecType))
	assert.Equal(t, variant.Codecs[1].Codec, variant.GetCodec(codec.VideoCodecType))
}

func TestNewMasterPlaylist(t *testing.T) {
	context, err := NewMasterPlaylist(nil)
	assert.NotNil(t, err)
	assert.Nil(t, context)
}
