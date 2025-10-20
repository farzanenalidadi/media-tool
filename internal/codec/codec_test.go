package codec

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCodecInfos_Success(t *testing.T) {

	codec := "avc1.42E01E,mp4a.40.2"
	codecs := SplitAndDetectCodecMetadata(&codec)

	assert.NotNil(t, codecs)
	assert.Equal(t, len(codecs), 2)
	assert.Equal(t, codecs[0].Type, "Video")
	assert.Equal(t, codecs[0].Codec, "avc1.42E01E")
	assert.Equal(t, codecs[1].Type, "Audio")
	assert.Equal(t, codecs[1].Codec, "mp4a.40.2")
}

func TestGetCodecInfos_Nil(t *testing.T) {
	codecs := SplitAndDetectCodecMetadata(nil)
	assert.NotNil(t, codecs)
	assert.Equal(t, len(codecs), 0)
}

func ExampleSplitAndDetectCodecMetadata() {
	codec := "avc1.42E01E,mp4a.40.2"
	codecs := SplitAndDetectCodecMetadata(&codec)
	for _, info := range codecs {
		fmt.Println(info.Codec)
	}
}
