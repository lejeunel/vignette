package ingest

import (
	"bytes"
	"context"
	"io"
	"testing"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	grp "github.com/lejeunel/vignette/entities/group"
	lbl "github.com/lejeunel/vignette/entities/label"
	m "github.com/lejeunel/vignette/entities/meta"
	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	ig "github.com/lejeunel/vignette/modules/image-store"
	e "github.com/lejeunel/vignette/shared/errors"
	st "github.com/lejeunel/vignette/shared/testing"
	"github.com/stretchr/testify/assert"
)

type Testing struct {
	Interactor
	Base ig.TestStore
	clc.Collection
	lbl.Label
	u.User
	context.Context
	Data []byte
}

func Setup(t *testing.T) Testing {
	base := ig.SetupTestStore()
	group := grp.NewGroup(grp.NewGroupId(), "a-group")
	sourceCollection := clc.NewCollection(
		clc.NewCollectionId(),
		"source",
		clc.WithGroup(group.Name),
	)
	base.CollectionRepo.Create(sourceCollection)

	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	base.LabelRepo.Create(label)

	user := u.NewUser("a-user")
	ctx := u.AppendUserToContext(t.Context(), user)

	return Testing{
		Interactor: *New(base.ImageStore, base.CollectionRepo),
		Base:       base,
		Collection: sourceCollection,
		Label:      label,
		User:       user, Context: ctx, Data: st.TestJPGImage,
	}
}

func TestHandleAuthError(t *testing.T) {
	s := Setup(t)
	s.Interactor.Auth = &fk.Auth{ErrOnAuth: e.ErrAuthorization}
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(), ig.IngestRequest{Collection: s.Collection.Name}, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}
	s := Setup(t)
	s.Interactor.Execute(t.Context(), ig.IngestRequest{Collection: "non-existing-collection"}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestIngestion(t *testing.T) {
	s := Setup(t)
	req := ig.IngestRequest{
		Collection: s.Collection.Name,
		Labels:     []string{s.Label.Name},
		BoundingBoxes: []an.BoundingBoxRequest{
			{Label: s.Label.Name, Xc: 1, Yc: 2, Width: 3, Height: 4},
		},
		Polygons: []an.PolygonRequest{
			{
				Label:  s.Label.Name,
				Points: an.Points{Coordinates: [][2]float32{{0, 0}, {1, 0}, {1, 1}}},
			},
		},
		Meta: []m.MetaData{
			{Key: "a-key", Value: "a-value"},
			{Key: "another-key", Value: 1.5},
		},
		Reader: bytes.NewBuffer(s.Data),
	}

	p := &FakePresenter{}
	s.Interactor.Execute(s.Context, req, p)

	assert.NoError(t, p.GotErr)
	assert.True(t, p.GotSuccess)
	r, err := s.Base.ImageStore.Find(p.Got.ImageId, p.Got.Collection)
	assert.NoError(t, err)

	assert.Equal(t, len(req.Labels), len(r.Labels))
	assert.Equal(t, len(req.BoundingBoxes), len(r.BoundingBoxes))
	assert.Equal(t, len(req.Polygons), len(r.Polygons))
	assert.Equal(t, len(req.Meta), len(r.Meta))
	assert.Equal(t, s.User.Id, *r.Labels[0].Author)

	rc, err := r.Open()
	assert.NoError(t, err)
	defer rc.Close()
	data, err := io.ReadAll(rc)
	assert.NoError(t, err)
	assert.Equal(t, s.Data, data)
}
