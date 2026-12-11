package models

// Font styles an organizer can pick for a community or event page. Only the slug is stored
// (communities.font_style, calendar_events.font_style); the heading/body fonts behind each slug
// live in the web app. NULL means "use the default for that kind of page" (an event inherits its
// community's style first).
const (
	FontStyleMetro    = "metro"
	FontStyleGrid     = "grid"
	FontStyleClean    = "clean"
	FontStyleStudio   = "studio"
	FontStyleGazette  = "gazette"
	FontStyleHearth   = "hearth"
	FontStyleSignal   = "signal"
	FontStyleTerminal = "terminal"
	FontStyleSunny    = "sunny"
)

// FontStyles lists every valid font style slug, in picker order.
var FontStyles = []string{
	FontStyleMetro,
	FontStyleGrid,
	FontStyleClean,
	FontStyleStudio,
	FontStyleGazette,
	FontStyleHearth,
	FontStyleSignal,
	FontStyleTerminal,
	FontStyleSunny,
}

// IsValidFontStyle reports whether slug is one of FontStyles.
func IsValidFontStyle(slug string) bool {
	for _, s := range FontStyles {
		if s == slug {
			return true
		}
	}
	return false
}
