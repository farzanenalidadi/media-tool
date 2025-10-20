package hls

import (
	"errors"
	"mediaTool/internal/codec"
	"strconv"
	"strings"

	"github.com/etherlabsio/go-m3u8/m3u8"
)

type Media struct {
	URL      *string
	GroupId  string
	Type     *string
	Language *string
	Channels int
}

type Variant struct {
	Bandwidth    string
	URL          string
	Resolution   *string
	Codecs       []*codec.Metadata
	VideoGroupId *string
	AudioGroupId *string
	Medias       []*Media
}

func (v *Variant) GetResolution() string {
	if v.Resolution == nil {
		return ""
	}
	return *v.Resolution
}

func (v *Variant) GetVideoGroupId() string {
	if v.VideoGroupId == nil {
		return ""
	}
	return *v.VideoGroupId
}

func (v *Variant) GetAudioGroupId() string {
	if v.AudioGroupId == nil {
		return ""
	}
	return *v.AudioGroupId
}

func (v *Variant) GetCodec(codecType string) string {
	if v.Codecs == nil {
		return ""
	}
	for _, cdc := range v.Codecs {
		if cdc.Type == codecType {
			return cdc.Codec
		}
	}
	return ""
}

type MasterPlayList struct {
	Variants []*Variant
	Media    []*Media
}

func NewMasterPlaylist(playlist *m3u8.Playlist) (context *MasterPlayList, err error) {

	if playlist == nil {
		return nil, errors.New("playlist is nil")
	}

	context = &MasterPlayList{
		Variants: []*Variant{},
		Media:    []*Media{},
	}

	var variantPerAudioGroupId map[string][]*Variant = make(map[string][]*Variant)
	var variantPerVideoGroupId map[string][]*Variant = make(map[string][]*Variant)
	for _, item := range playlist.Items {
		variant := m3u8ItemToVariant(item)
		if variant != nil {
			addVariantToMasterPlaylist(variant, context, variantPerAudioGroupId, variantPerVideoGroupId)
			continue
		}
		mediaItem := m3u8ItemTom3u8MediaItem(item)
		if mediaItem != nil {
			addM3u8MediaItemToMasterPlaylist(mediaItem, context)
		}
	}

	linkMedia(variantPerAudioGroupId, context.Media)
	linkMedia(variantPerVideoGroupId, context.Media)

	return context, nil
}

func linkMedia(variantsPerGroupId map[string][]*Variant, medias []*Media) {
	for _, media := range medias {
		groupId := media.GroupId
		for _, variant := range variantsPerGroupId[groupId] {
			variant.Medias = append(variant.Medias, media)
		}
	}
}

func addVariantToMasterPlaylist(variant *Variant, master *MasterPlayList, varPerAudioGroup map[string][]*Variant, varPerVideoGroup map[string][]*Variant) {

	audioGroupId := variant.GetAudioGroupId()
	if audioGroupId != "" {
		varPerAudioGroup[audioGroupId] = append(varPerAudioGroup[audioGroupId], variant)
	}
	videoGroupId := variant.GetVideoGroupId()
	if videoGroupId != "" {
		varPerVideoGroup[videoGroupId] = append(varPerVideoGroup[videoGroupId], variant)
	}
	master.Variants = append(master.Variants, variant)

}

func addM3u8MediaItemToMasterPlaylist(mediaItem *m3u8.MediaItem, master *MasterPlayList) {
	mediaType := strings.ToLower(mediaItem.Type)
	channels := mediaItem.Channels
	var numberOfChannels int = 0
	if channels != nil {
		if num, err := strconv.Atoi(*channels); err == nil {
			numberOfChannels = num
		}
	}
	master.Media = append(master.Media, &Media{
		URL:      mediaItem.URI,
		GroupId:  mediaItem.GroupID,
		Type:     &mediaType,
		Language: mediaItem.Language,
		Channels: numberOfChannels,
	})
}
