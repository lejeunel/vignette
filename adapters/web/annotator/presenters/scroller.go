package presenters

import (
	im "github.com/lejeunel/vignette/entities/image"
	v "github.com/lejeunel/vignette/modules/annotator/view"
)

func MakeScrollerButtons(adj im.AdjacentImages) v.ScrollerButtons {
	buttons := v.ScrollerButtons{}
	if adj.Next != nil {
		buttons.Next = v.ScrollerButton{
			IsActive:   true,
			Text:       "Next",
			ImageId:    adj.Next.Id.String(),
			Collection: adj.Next.Collection,
		}
	}
	if adj.Prev != nil {
		buttons.Prev = v.ScrollerButton{
			IsActive:   true,
			Text:       "Previous",
			ImageId:    adj.Prev.Id.String(),
			Collection: adj.Prev.Collection,
		}
	}
	return buttons
}
