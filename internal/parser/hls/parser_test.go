package hls

import (
	"errors"
	rest "mediaTool/internal/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

const masterPlaylist = `#EXTM3U
#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio",NAME="English",LANGUAGE="en",DEFAULT=YES,AUTOSELECT=YES,URI="eng_audio.m3u8"

#EXT-X-STREAM-INF:BANDWIDTH=1280000
low.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=2560000,RESOLUTION=640x360,CODECS="avc1.4d401f,mp4a.40.2",AUDIO="audio"
high.m3u8
`

const malformedMasterPlaylist = `#EXTM3U
#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio",NAME="English",LANGUAGE="en",DEFAULT=YES,AUTOSELECT=YES,URI="eng_audio.m3u8"

#EXT-X-STREAM-INF:BANDWIDTH=2560000,RESOLUTION=640x360,CODECS="avc1.4d401f,mp4a.40.2",AUDIO="audio"
master.m3u8
`

const corruptedMasterPlaylist = `#EXTM3U111
#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio",NAME="English",LANGUAGE="en",DEFAULT=YES,AUTOSELECT=YES,URI="eng_audio.m3u8"

#EXT-X-STREAM-INF:BANDWIDTH=1280000
low.m3u8
#EXT-X-STREAM-INF:BANDWIDTH=2560000,RESOLUTION=640x360,CODECS="avc1.4d401f,mp4a.40.2",AUDIO="audio"
high.m3u8
`

// Sample media playlists
const lowPlaylist = `#EXTM3U
#EXTINF:10,
segment1_low.ts
#EXTINF:10,
segment2_low.ts
`
const highPlaylist = `#EXTM3U
#EXTINF:10,
segment1_high.ts
#EXTINF:10,
segment2_high.ts`

const engAudioPlaylist = `#EXTM3U
#EXTINF:10,
segment1_en_high.ts
#EXTINF:10,
segment2_en_high.ts`

func TestNewParser_Failure(t *testing.T) {
	p, err := NewParser(nil)
	assert.Nil(t, p)
	assert.Error(t, err)
}

func TestParse_Success(t *testing.T) {
	client := newMockedHttpClient(masterPlaylist, lowPlaylist, highPlaylist, engAudioPlaylist)
	p, err := NewParser(client)
	assert.NoError(t, err)

	mc, err := p.Parse("http://example.com/master.m3u8")

	segmentUrls := make([]string, 0)
	variantsPerUrl := map[string][]*Variant{}
	medias := make([]*Media, 0)
	for _, mediaItem := range mc.MediaItems {
		medias = append(medias, mediaItem.Media)
		segmentUrls = append(segmentUrls, mediaItem.SegmentURL)
		variantsPerUrl[mediaItem.Variant.URL] = append(variantsPerUrl[mediaItem.Variant.URL], mediaItem.Variant)

	}

	assert.NoError(t, err)
	assert.NotNil(t, mc)
	assert.NotNil(t, mc.MediaItems)
	assert.Equal(t, 3, len(mc.MediaItems))
	assert.Contains(t, segmentUrls, "http://example.com/low.m3u8")
	assert.Contains(t, segmentUrls, "http://example.com/high.m3u8")
	assert.Contains(t, segmentUrls, "http://example.com/eng_audio.m3u8")
	assert.Contains(t, segmentUrls, "http://example.com/eng_audio.m3u8")
	assert.Contains(t, variantsPerUrl, "low.m3u8")
	assert.Contains(t, variantsPerUrl, "high.m3u8")
	assert.Equal(t, len(variantsPerUrl["low.m3u8"]), 1)
	assert.Equal(t, len(variantsPerUrl["high.m3u8"]), 2)
	assert.Equal(t, len(medias), 3)
	//assert.Equal(t, mediaItem, mc.MediaItems[0])
	//assert.Equal(t, "low.m3u8", mc.MediaItems[0].Variant.URL)
	//assert.Equal(t, "1280000", mc.MediaItems[0].Variant.Bandwidth)
	//assert.Equal(t, "2560000", mc.MediaItems[1].Variant.Bandwidth)
	//assert.Equal(t, "2560000", mc.MediaItems[2].Variant.Bandwidth)
	//assert.Equal(t, "en", *mc.MediaItems[2].Media.Language)
	//assert.Equal(t, "audio", mc.MediaItems[2].Media.GroupId)
	//assert.Equal(t, "eng_audio.m3u8", *mc.MediaItems[2].Media.URL)
	//assert.True(t, mc.MediaItems[2].Rendition())

}

func TestParse_Failure(t *testing.T) {
	client := newMockedHttpClient(masterPlaylist, "", "", "")
	p, err := NewParser(client)
	assert.NoError(t, err)

	mc, err := p.Parse("http://example.com/master.m3u8")

	assert.NoError(t, err)
	assert.NotNil(t, mc)
	assert.NotNil(t, mc.MediaItems)
	assert.Equal(t, 0, len(mc.MediaItems))
}

func TestParse_InvalidHLSContent(t *testing.T) {
	client := newMockedHttpClient(corruptedMasterPlaylist, lowPlaylist, highPlaylist, engAudioPlaylist)
	p, err := NewParser(client)
	assert.NoError(t, err)

	mc, err := p.Parse("http://example.com/master.m3u8")

	assert.NoError(t, err)
	assert.NotNil(t, mc)
	assert.NotNil(t, mc.MediaItems)
	assert.Equal(t, 0, len(mc.MediaItems))
}

func TestParse_HandleMalformedMasterPlaylist(t *testing.T) {
	client := newMockedHttpClient(masterPlaylist, malformedMasterPlaylist, highPlaylist, engAudioPlaylist)
	p, err := NewParser(client)
	assert.NoError(t, err)

	mc, err := p.Parse("http://example.com/master.m3u8")

	assert.NoError(t, err)
	assert.NotNil(t, mc)
	assert.NotNil(t, mc.MediaItems)
	assert.Len(t, mc.MediaItems, 2)
	assert.NotNil(t, mc.MediaItems[0].Media)
	assert.NotNil(t, mc.MediaItems[0].Variant)
	assert.True(t, mc.MediaItems[0].Rendition())
	assert.Nil(t, mc.MediaItems[1].Media)
	assert.NotNil(t, mc.MediaItems[1].Variant)
	//assert.False(t, mc.MediaItems[1].Rendition())
	//assert.Equal(t, "master.m3u8", mc.MediaItems[0].Variant.URL)
	//assert.Equal(t, "high.m3u8", mc.MediaItems[1].Variant.URL)
}

func TestParse_InvalidUrl(t *testing.T) {
	client := newMockedHttpClient(masterPlaylist, lowPlaylist, highPlaylist, engAudioPlaylist)
	p, err := NewParser(client)
	mc, err := p.Parse("ftp://example.com/master.m3u8")
	assert.Error(t, err)
	assert.Nil(t, mc)
}

func TestMediaItem_Rendition(t *testing.T) {
	mediaItem := MediaItem{
		Variant: &Variant{},
		Media:   &Media{},
	}

	assert.True(t, mediaItem.Rendition())

	mediaItem.Media = nil

	assert.False(t, mediaItem.Rendition())
}

type mockHttpClient struct {
	responses map[string]string
}

func (m *mockHttpClient) Download(url string, dest string, ignoreIfExists bool) error {
	return nil
}

func (m *mockHttpClient) Get(url string) (response string, err error) {
	if resp, ok := m.responses[url]; ok {
		if resp == "" {
			return "", errors.New("no response for " + url)
		}
		return resp, nil
	}
	return "", errors.New("resource not found")
}

func (m *mockHttpClient) GetAsync(url string) <-chan rest.RestResponse {
	ch := make(chan rest.RestResponse, 1)
	go func() {
		defer close(ch)
		response, err := m.Get(url)
		ch <- rest.RestResponse{
			Body:  response,
			Error: err,
		}
	}()
	return ch
}

func newMockedHttpClient(
	masterPlayListContent string,
	lowBandwidthContent string,
	highBandwidthContent string,
	englishAudioContent string,
) *mockHttpClient {

	return &mockHttpClient{
		responses: map[string]string{
			"http://example.com/master.m3u8":    masterPlayListContent,
			"http://example.com/low.m3u8":       lowBandwidthContent,
			"http://example.com/high.m3u8":      highBandwidthContent,
			"http://example.com/eng_audio.m3u8": englishAudioContent,
		},
	}
}
