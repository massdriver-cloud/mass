package repository

import (
	"context"
	"errors"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"
)

const maxPageSize = 100

// RunGet fetches a repository with its newest tags: tags of them (1..100, zero
// for the server default), or every tag and release channel when all is set,
// walking the pages Get returns.
func RunGet(ctx context.Context, repos RepoGetter, name string, tags int, all bool) (*ocirepos.OciRepo, error) {
	if tags < 0 || tags > maxPageSize {
		return nil, errors.New("--tags must be between 1 and 100; use --all for every tag")
	}
	input := ocirepos.GetInput{TagsPageSize: tags}
	if all {
		input = ocirepos.GetInput{TagsPageSize: maxPageSize, ChannelsPageSize: maxPageSize}
	}
	repo, err := repos.Get(ctx, name, input)
	if err != nil {
		return nil, err
	}

	for all && (repo.Tags.Next != "" || repo.ReleaseChannels.Next != "") {
		tagsAfter, channelsAfter := repo.Tags.Next, repo.ReleaseChannels.Next
		page, pageErr := repos.Get(ctx, name, ocirepos.GetInput{
			TagsPageSize:     maxPageSize,
			TagsAfter:        tagsAfter,
			ChannelsPageSize: maxPageSize,
			ChannelsAfter:    channelsAfter,
		})
		if pageErr != nil {
			return nil, pageErr
		}
		if tagsAfter != "" {
			repo.Tags.Items = append(repo.Tags.Items, page.Tags.Items...)
			repo.Tags.Next = page.Tags.Next
		}
		if channelsAfter != "" {
			repo.ReleaseChannels.Items = append(repo.ReleaseChannels.Items, page.ReleaseChannels.Items...)
			repo.ReleaseChannels.Next = page.ReleaseChannels.Next
		}
	}
	return repo, nil
}
