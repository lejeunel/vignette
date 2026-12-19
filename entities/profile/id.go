package profile

import (
	"github.com/google/uuid"
	uuidw "github.com/lejeunel/vignette/shared/uuid"
)

type ProfileId struct {
	uuidw.UUIDWrapper[ProfileId]
}

func NewProfileId() ProfileId {
	return ProfileId{uuidw.UUIDWrapper[ProfileId]{UUID: uuid.New()}}
}
