package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"
)

const maxPageSize = 100

// RunGet fetches a repository with its newest tags (1..100 of them), or every
// tag and release channel when all is set, walking the pages Get returns.
func RunGet(ctx context.Context, repos RepoGetter, name string, tags int, all bool) (*ocirepos.OciRepo, error) {
	if tags < 1 || tags > maxPageSize {
		return nil, errors.New("--tags must be between 1 and 100; use --all for every tag")
	}
	input := ocirepos.GetInput{TagsPageSize: tags, ChannelsPageSize: maxPageSize}
	if all {
		input = ocirepos.GetInput{TagsPageSize: maxPageSize, ChannelsPageSize: maxPageSize}
	}
	repo, err := repos.Get(ctx, name, input)
	if err != nil {
		return nil, err
	}

	for all && (repo.Tags.Next != "" || repo.ReleaseChannels.Next != "") {
		tagsAfter, channelsAfter := repo.Tags.Next, repo.ReleaseChannels.Next
		// Get always returns a page of both; an exhausted side asks for one
		// item so its discarded first page costs almost nothing.
		page, pageErr := repos.Get(ctx, name, ocirepos.GetInput{
			TagsPageSize:     pageSizeFor(tagsAfter),
			TagsAfter:        tagsAfter,
			ChannelsPageSize: pageSizeFor(channelsAfter),
			ChannelsAfter:    channelsAfter,
		})
		if pageErr != nil {
			return nil, pageErr
		}
		if tagsAfter != "" {
			if page.Tags.Next == tagsAfter {
				return nil, fmt.Errorf("listing tags of %s: server returned cursor %q twice", name, tagsAfter)
			}
			repo.Tags.Items = append(repo.Tags.Items, page.Tags.Items...)
			repo.Tags.Next = page.Tags.Next
		}
		if channelsAfter != "" {
			if page.ReleaseChannels.Next == channelsAfter {
				return nil, fmt.Errorf("listing release channels of %s: server returned cursor %q twice", name, channelsAfter)
			}
			repo.ReleaseChannels.Items = append(repo.ReleaseChannels.Items, page.ReleaseChannels.Items...)
			repo.ReleaseChannels.Next = page.ReleaseChannels.Next
		}
	}
	return repo, nil
}

func pageSizeFor(after string) int {
	if after == "" {
		return 1
	}
	return maxPageSize
}
