package models

// Background textures an organizer can lay over a community or event page. Only the slug is stored
// (communities.background_texture, calendar_events.background_texture); the web app draws each one
// in the page's own colors, on top of the theme color and any background image. NULL means no
// texture (an event inherits its community's texture first).
const (
	BackgroundTextureGrain = "grain"
	BackgroundTextureDots  = "dots"
	BackgroundTextureGrid  = "grid"
	BackgroundTextureLines = "lines"
	BackgroundTextureGlow  = "glow"
)

// BackgroundTextures lists every valid background texture slug, in picker order.
var BackgroundTextures = []string{
	BackgroundTextureGrain,
	BackgroundTextureDots,
	BackgroundTextureGrid,
	BackgroundTextureLines,
	BackgroundTextureGlow,
}

// IsValidBackgroundTexture reports whether slug is one of BackgroundTextures.
func IsValidBackgroundTexture(slug string) bool {
	for _, s := range BackgroundTextures {
		if s == slug {
			return true
		}
	}
	return false
}
