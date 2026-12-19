package find

import (
	"testing"

	"github.com/stretchr/testify/assert"

	grp "github.com/lejeunel/vignette/entities/group"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
)

func TestRead(t *testing.T) {
	group := grp.NewGroup(grp.NewGroupId(), "my-group")
	repo := &fk.GroupRepo{Existing: []grp.Group{group}}
	p := &FakePresenter{}
	itr := New(repo)
	itr.Execute(t.Context(), group.Name, p)
	assert.Equal(t, group, p.Got)
}

func TestHandleInternalError(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.GroupRepo{ErrOnFind: e.ErrInternal})
	itr.Execute(t.Context(), "", p)
	assert.True(t, p.GotInternalErr)
}
