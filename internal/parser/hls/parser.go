package hls

import (
	"errors"
	"mediaTool/internal/http"
	"mediaTool/internal/util"

	"github.com/etherlabsio/go-m3u8/m3u8"
	log "github.com/sirupsen/logrus"
)

type MediaItem struct {
	Variant    *Variant
	Media      *Media
	SegmentURL string
}

func (item *MediaItem) Rendition() bool {
	if item.Media != nil {
		return true
	}
	return false
}

type MediaCollection struct {
	MediaItems []*MediaItem
}

type Parser interface {
	Parse(target string) (mc *MediaCollection, err error)
}

type parser struct {
	client http.Client
}

type parserContext struct {
	currentVariant  *Variant
	currentMedia    *Media
	baseURL         string
	mediaCollection *MediaCollection
	scannedUrl      map[string]any
}

func newParserContext(url string) *parserContext {
	return &parserContext{
		currentVariant: nil,
		currentMedia:   nil,
		baseURL:        url,
		mediaCollection: &MediaCollection{
			MediaItems: []*MediaItem{},
		},
		scannedUrl: make(map[string]any),
	}
}

func NewParser(client http.Client) (p Parser, err error) {
	if client == nil {
		return nil, errors.New("http client is nil")
	}
	return &parser{
		client: client,
	}, nil
}

func (p *parser) Parse(target string) (*MediaCollection, error) {
	if !util.ValidHttpUrl(target) {
		log.Errorf("Invalid target URL: %s", target)
		return nil, errors.New("invalid target URL")
	}

	ctx := newParserContext(target)

	// Start the parsing process
	p.parse(ctx)

	return ctx.mediaCollection, nil
}

func (p *parser) parse(ctx *parserContext) {
	if _, scanned := ctx.scannedUrl[ctx.baseURL]; scanned {
		return
	}

	content, err := p.fetchContent(ctx.baseURL)

	ctx.scannedUrl[ctx.baseURL] = true

	if err != nil {
		return
	}

	parsed, err := m3u8.ReadString(content)
	if err != nil {
		log.Errorf("Failed to parse playlist at %s: %v", ctx.baseURL, err)
		return
	}

	if !parsed.IsValid() {
		log.Errorf("Invalid m3u8 file detected at %s", ctx.baseURL)
		return
	}

	if parsed.IsMaster() {
		p.parseMasterPlaylist(ctx, parsed)
	} else {
		p.parseMediaPlaylist(ctx)
	}
}

func (p *parser) parseMasterPlaylist(ctx *parserContext, playlist *m3u8.Playlist) {
	masterPlaylist, err := NewMasterPlaylist(playlist)

	if err != nil {
		log.Errorf("Failed to initialize master playlist at %s: %v", ctx.baseURL, err)
		return
	}

	for _, variant := range masterPlaylist.Variants {
		p.parseVariant(ctx, variant)
		for _, media := range variant.Medias {
			p.parseRendition(ctx, variant, media)
		}
	}
}

func (p *parser) parseMediaPlaylist(ctx *parserContext) {
	ctx.mediaCollection.MediaItems = append(ctx.mediaCollection.MediaItems, &MediaItem{
		Variant:    ctx.currentVariant,
		Media:      ctx.currentMedia,
		SegmentURL: ctx.baseURL,
	})
}

func (p *parser) parseVariant(ctx *parserContext, variant *Variant) {
	if variant == nil || variant.URL == "" {
		log.Info("Skipping variant with empty URL")
		return
	}

	resolvedURL := util.ResolveHttpUrl(ctx.baseURL, variant.URL)
	if resolvedURL == "" {
		log.Errorf("Failed to resolve URL for variant: %s", variant.URL)
		return
	}

	p.parse(&parserContext{
		currentMedia:    nil,
		currentVariant:  variant,
		baseURL:         resolvedURL,
		mediaCollection: ctx.mediaCollection,
		scannedUrl:      ctx.scannedUrl,
	})
}

func (p *parser) parseRendition(ctx *parserContext, variant *Variant, media *Media) {
	if media == nil || media.URL == nil || *media.URL == "" {
		log.Info("Skipping media with empty URL")
		return
	}

	resolvedURL := util.ResolveHttpUrl(ctx.baseURL, *media.URL)
	if resolvedURL == "" {
		log.Errorf("Failed to resolve URL for variant: %s", *media.URL)
		return
	}

	p.parse(&parserContext{
		currentVariant:  variant,
		currentMedia:    media,
		baseURL:         resolvedURL,
		mediaCollection: ctx.mediaCollection,
		scannedUrl:      ctx.scannedUrl,
	})
}

func (p *parser) fetchContent(url string) (string, error) {
	content, err := p.client.Get(url)
	if err != nil {
		log.Errorf("Failed to fetch content from %s: %v", url, err)
		return "", err
	}
	return content, nil
}
