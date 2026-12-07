package choice

import (
	"github.com/egoist/mygo/ui"
)

// RatingOptions tunes a Rating; the native MyGo name for StarRating.
type RatingOptions = StarRatingOptions

// Rating is StarRating under MyGo's native name; both stay in sync.
func Rating(label string, value *int, o RatingOptions) ui.Element {
	return StarRating(label, value, o)
}
