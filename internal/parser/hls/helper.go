package hls

import (
	"mediaTool/internal/codec"
	"strconv"

	"github.com/etherlabsio/go-m3u8/m3u8"
)

func resolutionPtrToStrPtr(res *m3u8.Resolution) *string {
	if res == nil {
		return nil
	}
	r := (*res).String()
	return &r
}

func m3u8ItemToVariant(item m3u8.Item) *Variant {
	if playlist, ok := item.(*m3u8.PlaylistItem); ok {
		return &Variant{
			Bandwidth:    strconv.Itoa(playlist.Bandwidth),
			URL:          playlist.URI,
			Resolution:   resolutionPtrToStrPtr(playlist.Resolution),
			Codecs:       codec.SplitAndDetectCodecMetadata(playlist.Codecs),
			VideoGroupId: playlist.Video,
			AudioGroupId: playlist.Audio,
			Medias:       make([]*Media, 0),
		}
	}
	return nil
}

func m3u8ItemTom3u8MediaItem(item m3u8.Item) *m3u8.MediaItem {
	if mediaItem, ok := item.(*m3u8.MediaItem); ok {
		return mediaItem
	}
	return nil
}
