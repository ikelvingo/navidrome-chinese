package subsonic

import (
	"context"
	"sync/atomic"

	"github.com/navidrome/navidrome/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("searchWithVariants", func() {
	var ctx context.Context

	BeforeEach(func() {
		ctx = GinkgoT().Context()
	})

	paged := func(items model.MediaFiles, options model.QueryOptions) model.MediaFiles {
		start := min(max(options.Offset, 0), len(items))
		end := len(items)
		if options.Max > 0 {
			end = min(start+options.Max, len(items))
		}
		return items[start:end]
	}

	ids := func(items model.MediaFiles) []string {
		out := make([]string, len(items))
		for i, item := range items {
			out[i] = item.ID
		}
		return out
	}

	newSearch := func(lists map[string]model.MediaFiles) searchFunc[model.MediaFiles] {
		return func(_ context.Context, query string, options ...model.QueryOptions) (model.MediaFiles, error) {
			return paged(lists[query], options[0]), nil
		}
	}

	It("pages the merged result set instead of paging each variant", func() {
		search := newSearch(map[string]model.MediaFiles{
			"simplified":  {{ID: "mf-a"}, {ID: "mf-b"}, {ID: "mf-c"}},
			"traditional": {{ID: "mf-b"}, {ID: "mf-d"}, {ID: "mf-e"}},
		})

		got := searchWithVariants(ctx, search, []string{"simplified", "traditional"},
			model.QueryOptions{Max: 3, Offset: 2}, mergeMediaFiles)

		Expect(ids(got)).To(Equal([]string{"mf-c", "mf-d", "mf-e"}))
	})

	It("caps the merged result set at the requested maximum", func() {
		search := newSearch(map[string]model.MediaFiles{
			"simplified":  {{ID: "mf-a"}, {ID: "mf-b"}, {ID: "mf-c"}},
			"traditional": {{ID: "mf-d"}, {ID: "mf-e"}},
		})

		got := searchWithVariants(ctx, search, []string{"simplified", "traditional"},
			model.QueryOptions{Max: 2}, mergeMediaFiles)

		Expect(ids(got)).To(Equal([]string{"mf-a", "mf-b"}))
	})

	It("does not search when the requested maximum is zero", func() {
		var calls atomic.Int32
		search := func(_ context.Context, _ string, _ ...model.QueryOptions) (model.MediaFiles, error) {
			calls.Add(1)
			return model.MediaFiles{{ID: "mf-a"}}, nil
		}

		got := searchWithVariants(ctx, search, []string{"simplified", "traditional"},
			model.QueryOptions{Max: 0}, mergeMediaFiles)

		Expect(got).To(BeEmpty())
		Expect(calls.Load()).To(BeZero())
	})

	It("keeps direct repository paging for a single query", func() {
		search := newSearch(map[string]model.MediaFiles{
			"simplified": {{ID: "mf-a"}, {ID: "mf-b"}, {ID: "mf-c"}},
		})

		got := searchWithVariants(ctx, search, []string{"simplified"},
			model.QueryOptions{Max: 2, Offset: 1}, mergeMediaFiles)

		Expect(ids(got)).To(Equal([]string{"mf-b", "mf-c"}))
	})
})
