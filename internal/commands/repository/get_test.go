package repository_test

import (
	"context"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/repository"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// fakeRepos serves tags and channels in pages keyed by the After cursor ("" is
// the first page) and records every input it was called with.
type fakeRepos struct {
	tags     map[string]types.Page[types.OciRepoTag]
	channels map[string]types.Page[types.OciRepoReleaseChannel]
	err      error
	inputs   []ocirepos.GetInput
}

func (f *fakeRepos) Get(_ context.Context, id string, input ocirepos.GetInput) (*ocirepos.OciRepo, error) {
	f.inputs = append(f.inputs, input)
	if f.err != nil {
		return nil, f.err
	}
	return &ocirepos.OciRepo{
		ID:              id,
		Tags:            f.tags[input.TagsAfter],
		ReleaseChannels: f.channels[input.ChannelsAfter],
	}, nil
}

func tagPage(next string, tags ...string) types.Page[types.OciRepoTag] {
	p := types.Page[types.OciRepoTag]{Next: next}
	for _, t := range tags {
		p.Items = append(p.Items, types.OciRepoTag{Tag: t})
	}
	return p
}

func channelPage(next string, names ...string) types.Page[types.OciRepoReleaseChannel] {
	p := types.Page[types.OciRepoReleaseChannel]{Next: next}
	for _, n := range names {
		p.Items = append(p.Items, types.OciRepoReleaseChannel{Name: n})
	}
	return p
}

func TestRunGet(t *testing.T) {
	newRepos := func() *fakeRepos {
		return &fakeRepos{
			tags: map[string]types.Page[types.OciRepoTag]{
				"":   tagPage("t2", "0.3.0", "0.2.0"),
				"t2": tagPage("t3", "0.1.4"),
				"t3": tagPage("", "0.1.3"),
			},
			channels: map[string]types.Page[types.OciRepoReleaseChannel]{
				"":   channelPage("c2", "latest"),
				"c2": channelPage("", "~0.1"),
			},
		}
	}

	t.Run("one page of the requested size", func(t *testing.T) {
		repos := newRepos()
		got, err := repository.RunGet(t.Context(), repos, "aws-rds", 2, false)
		if err != nil {
			t.Fatalf("RunGet: %v", err)
		}
		if len(got.Tags.Items) != 2 || got.Tags.Next != "t2" {
			t.Errorf("Tags = %+v, want first page with Next t2", got.Tags)
		}
		if len(repos.inputs) != 1 || repos.inputs[0].TagsPageSize != 2 {
			t.Errorf("inputs = %+v, want one call with TagsPageSize 2", repos.inputs)
		}
	})

	t.Run("all walks every tag and channel page", func(t *testing.T) {
		repos := newRepos()
		got, err := repository.RunGet(t.Context(), repos, "aws-rds", 10, true)
		if err != nil {
			t.Fatalf("RunGet: %v", err)
		}
		var tags []string
		for _, tag := range got.Tags.Items {
			tags = append(tags, tag.Tag)
		}
		if strings.Join(tags, ",") != "0.3.0,0.2.0,0.1.4,0.1.3" || got.Tags.Next != "" {
			t.Errorf("tags = %v (Next %q), want all four and no Next", tags, got.Tags.Next)
		}
		if len(got.ReleaseChannels.Items) != 2 || got.ReleaseChannels.Next != "" {
			t.Errorf("ReleaseChannels = %+v, want both channels and no Next", got.ReleaseChannels)
		}
		if len(repos.inputs) != 3 {
			t.Fatalf("got %d calls, want 3", len(repos.inputs))
		}
		if in := repos.inputs[2]; in.TagsAfter != "t3" || in.ChannelsAfter != "" || in.ChannelsPageSize != 1 {
			t.Errorf("third call = %+v, want TagsAfter t3 and channels exhausted (no After, page size 1)", in)
		}
	})

	t.Run("tags out of range", func(t *testing.T) {
		for _, n := range []int{-1, 0, 101} {
			if _, err := repository.RunGet(t.Context(), newRepos(), "aws-rds", n, false); err == nil {
				t.Errorf("tags=%d: want an error", n)
			}
		}
	})

	t.Run("all stops on a cursor that does not advance", func(t *testing.T) {
		repos := &fakeRepos{tags: map[string]types.Page[types.OciRepoTag]{
			"":      tagPage("stuck", "0.2.0"),
			"stuck": tagPage("stuck", "0.1.0"),
		}}
		if _, err := repository.RunGet(t.Context(), repos, "aws-rds", 10, true); err == nil || !strings.Contains(err.Error(), "twice") {
			t.Fatalf("err = %v, want a repeated-cursor error", err)
		}
	})
}
